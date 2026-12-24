package httpapi

import (
	"context"  // Firma de MenuEditor.
	"errors"   // errors.Is y errors.As.
	"net/http" // Handlers.
	"net/url"  // Validar la dirección de la foto.
	"strconv"  // El ETag y el número de versión.
	"strings"  // El ETag entre comillas.
	"time"     // El último guardado (ETag).

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/text" // Limpiar y revisar los nombres y la descripción (P-083).
)

// Rutas del editor del menú de la empresa (contrato 0.6.0, sesión 1.3.2, CU-022). Todas piden ManageMenu en todas las
// sucursales de la persona (AllBranches) y las que escriben, Idempotency-Key. «Guardar es publicar»: cada cambio
// responde la versión del menú que creó.

// MenuEditor es lo que el editor necesita del store (*store.Store la cumple).
type MenuEditor interface {
	LoadAdminMenu(ctx context.Context, companyID uuid.UUID, includeArchived bool) (catalog.Menu, error)
	LoadAdminProduct(ctx context.Context, companyID, productID uuid.UUID) (catalog.Product, error)
	SaveProduct(ctx context.Context, p catalog.SaveProductParams) (catalog.SavedProduct, error)
	SetProductArchived(ctx context.Context, companyID, actor, productID uuid.UUID, archived bool) (catalog.SavedProduct, error)
	CreateCategory(ctx context.Context, companyID, actor uuid.UUID, name string) (catalog.Category, int, error)
	RenameCategory(ctx context.Context, companyID, actor, categoryID uuid.UUID, name string) (catalog.Category, int, error)
	ReorderCategories(ctx context.Context, companyID, actor uuid.UUID, ids []uuid.UUID) ([]catalog.Category, int, error)
	SetCategoryArchived(ctx context.Context, companyID, actor, categoryID uuid.UUID, archived bool) (catalog.Category, int, error)
	ListMenuVersions(ctx context.Context, companyID uuid.UUID) ([]catalog.VersionSummary, error)
	GetMenuVersion(ctx context.Context, companyID uuid.UUID, version int) (catalog.VersionSummary, *catalog.MenuDocument, error)
	RestoreMenuVersion(ctx context.Context, companyID, actor uuid.UUID, version int) (catalog.MenuChange, error)
}

// withMenuEditor devuelve el handler solo si hay MenuEditor; si no, nil (la ruta no se registra).
func withMenuEditor(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.editor == nil {
			return nil
		}
		return f(h)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos (los del contrato; los documentos del menú son los de catalog, con sus etiquetas JSON)
// ---------------------------------------------------------------------------------------------------------------

type adminMenuJSON struct {
	MenuVersion *int                  `json:"menu_version"`
	Categories  []catalog.CategoryDoc `json:"categories"`
	Products    []catalog.ProductDoc  `json:"products"`
}

type categoryInput struct {
	Name string `json:"name"`
}

type categoryOrderInput struct {
	CategoryIDs []uuid.UUID `json:"category_ids"`
}

type categorySavedJSON struct {
	MenuVersion int                 `json:"menu_version"`
	Category    catalog.CategoryDoc `json:"category"`
}

type categoryListJSON struct {
	MenuVersion int                   `json:"menu_version"`
	Data        []catalog.CategoryDoc `json:"data"`
}

// productInput es el documento que manda el editor (ProductInput del contrato): como MenuProduct, sin id, archivado
// ni último guardado.
type productInput struct {
	CategoryID   uuid.UUID            `json:"category_id"`
	Name         string               `json:"name"`
	Description  *string              `json:"description"`
	StationKind  string               `json:"station_kind"`
	TaxProfileID uuid.UUID            `json:"tax_profile_id"`
	ImageURL     *string              `json:"image_url"`
	Active       bool                 `json:"active"`
	Sort         int                  `json:"sort"`
	Variants     []catalog.VariantDoc `json:"variants"`
	OptionGroups []catalog.GroupDoc   `json:"option_groups"`
	PriceRules   []catalog.RuleDoc    `json:"price_rules"`
}

type menuProblemJSON struct {
	Severity  string      `json:"severity"`
	Code      string      `json:"code"`
	Message   string      `json:"message"`
	ProductID *uuid.UUID  `json:"product_id"`
	VariantID *uuid.UUID  `json:"variant_id"`
	GroupID   *uuid.UUID  `json:"group_id"`
	OptionID  *uuid.UUID  `json:"option_id"`
	BranchID  *uuid.UUID  `json:"branch_id"`
	RuleIDs   []uuid.UUID `json:"rule_ids"`
}

type productSavedJSON struct {
	MenuVersion int                `json:"menu_version"`
	Product     catalog.ProductDoc `json:"product"`
	Problems    []menuProblemJSON  `json:"problems"`
}

type menuValidationJSON struct {
	Valid    bool              `json:"valid"`
	Problems []menuProblemJSON `json:"problems"`
}

type menuVersionJSON struct {
	catalog.VersionSummary
	Data *catalog.MenuDocument `json:"data"`
}

type menuRestoredJSON struct {
	MenuVersion  int               `json:"menu_version"`
	RestoredFrom int               `json:"restored_from"`
	Problems     []menuProblemJSON `json:"problems"`
}

// toProblemsJSON convierte los problemas de catalog.Validate a la forma del contrato (MenuProblem).
func toProblemsJSON(problems []catalog.Problem) []menuProblemJSON {
	out := make([]menuProblemJSON, 0, len(problems))
	for _, p := range problems {
		pj := menuProblemJSON{Severity: string(p.Severity), Code: string(p.Code), Message: p.Message,
			ProductID: optionalID(p.ProductID), VariantID: optionalID(p.VariantID), GroupID: optionalID(p.GroupID),
			OptionID: optionalID(p.OptionID), BranchID: optionalID(p.BranchID), RuleIDs: p.RuleIDs}
		if pj.RuleIDs == nil {
			pj.RuleIDs = []uuid.UUID{}
		}
		out = append(out, pj)
	}
	return out
}

// etagOf es el ETag de un producto: el instante de su último guardado en microsegundos (lo que guarda PostgreSQL).
func etagOf(p catalog.Product) string {
	return `"` + strconv.FormatInt(p.UpdatedAt.UnixMicro(), 10) + `"`
}

// parseETag lee un ETag de etagOf; false si no tiene esa forma.
func parseETag(s string) (time.Time, bool) {
	micros, err := strconv.ParseInt(strings.Trim(strings.TrimPrefix(s, "W/"), `"`), 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	return time.UnixMicro(micros), true
}

// ---------------------------------------------------------------------------------------------------------------
// Validación de lo que manda el editor (la forma; las reglas del menú son de catalog.Validate)
// ---------------------------------------------------------------------------------------------------------------

var (
	stationKinds   = map[string]bool{"cold": true, "hot": true, "bar": true}
	variantUnits   = map[string]bool{"size": true, "piece": true, "unit": true}
	conditionKinds = map[string]bool{"includes": true, "count": true, "count_at_least": true}
)

// Los mensajes de los nombres: los mismos en el producto, sus piezas, las categorías y las estaciones.
const (
	nameMessage80  = "El nombre lleva de 1 a 80 caracteres, sin caracteres de control."
	nameMessage120 = "El nombre lleva de 1 a 120 caracteres, sin caracteres de control."
)

// checkProductInput revisa la forma del documento (lo mismo que ProductInput en el contrato) y lo convierte en un
// producto. Devuelve los datos inválidos; ninguno si sirve.
//
// Los nombres y la descripción se guardan limpios (text.CleanName y CleanText): sin espacios en las orillas, y una
// descripción que queda vacía se guarda como «sin descripción» (null). Por eso cada nombre limpio se escribe de vuelta
// en in antes de armar el producto.
//
// Concepto de Go — modificar un elemento de un slice: `for i, v := range s` da una copia de cada elemento en v; para
// cambiar el elemento de verdad se escribe s[i].Campo. Los slices de in comparten memoria con los del documento
// leído, que nadie más usa después.
func checkProductInput(in productInput) (catalog.Product, []FieldError) {
	var errs []FieldError
	bad := func(pointer, message string) {
		errs = append(errs, FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: message})
	}
	// cleanName limpia un nombre y anota el error en pointer si no sirve. Concepto de Go — closure: la función se
	// define aquí adentro y usa bad, que es de checkProductInput.
	cleanName := func(name string, maxChars int, pointer, message string) string {
		cleaned, ok := text.CleanName(name, maxChars)
		if !ok {
			bad(pointer, message)
		}
		return cleaned
	}
	in.Name = cleanName(in.Name, 120, "/name", nameMessage120)
	if in.Description != nil {
		d, ok := text.CleanText(*in.Description, 500)
		switch {
		case !ok:
			bad("/description", "La descripción lleva hasta 500 caracteres, sin caracteres de control (salvo saltos de línea).")
		case d == "":
			in.Description = nil // Vacía o solo espacios: sin descripción.
		default:
			in.Description = &d
		}
	}
	if !stationKinds[in.StationKind] {
		bad("/station_kind", "La estación es cold, hot o bar.")
	}
	if in.ImageURL != nil {
		u, err := url.Parse(*in.ImageURL)
		if err != nil || u.Scheme != "https" || u.Host == "" || len(*in.ImageURL) > 2048 {
			bad("/image_url", "La foto tiene que ser una dirección https.")
		}
	}
	if in.Sort < 0 {
		bad("/sort", "La posición no puede ser negativa.")
	}
	if len(in.Variants) < 1 || len(in.Variants) > 20 {
		bad("/variants", "Un producto lleva de 1 a 20 presentaciones.")
	}
	for i, v := range in.Variants {
		at := "/variants/" + strconv.Itoa(i)
		if v.ID == uuid.Nil() {
			bad(at+"/id", "Falta el id (un UUIDv7 que genera el editor).")
		}
		in.Variants[i].Name = cleanName(v.Name, 80, at+"/name", nameMessage80)
		if !variantUnits[v.Unit] {
			bad(at+"/unit", "La unidad es size, piece o unit.")
		}
	}
	if len(in.OptionGroups) > 20 {
		bad("/option_groups", "Un producto lleva hasta 20 grupos.")
	}
	for i, g := range in.OptionGroups {
		at := "/option_groups/" + strconv.Itoa(i)
		if g.ID == uuid.Nil() {
			bad(at+"/id", "Falta el id.")
		}
		in.OptionGroups[i].Name = cleanName(g.Name, 80, at+"/name", nameMessage80)
		if g.Min < 0 || g.Min > 50 || g.Max < 0 || g.Max > 50 {
			bad(at, "El mínimo y el máximo van de 0 a 50.")
		}
		if len(g.Options) > 100 {
			bad(at+"/options", "Un grupo lleva hasta 100 opciones.")
		}
		for j, o := range g.Options {
			oat := at + "/options/" + strconv.Itoa(j)
			if o.ID == uuid.Nil() {
				bad(oat+"/id", "Falta el id.")
			}
			in.OptionGroups[i].Options[j].Name = cleanName(o.Name, 80, oat+"/name", nameMessage80)
			if o.PriceDeltaCents < 0 {
				bad(oat+"/price_delta_cents", "El recargo no puede ser negativo.")
			}
		}
	}
	if len(in.PriceRules) > 500 {
		bad("/price_rules", "Un producto lleva hasta 500 reglas.")
	}
	for i, r := range in.PriceRules {
		at := "/price_rules/" + strconv.Itoa(i)
		if r.ID == uuid.Nil() {
			bad(at+"/id", "Falta el id.")
		}
		if r.PriceCents < 1 {
			bad(at+"/price_cents", "El precio tiene que ser mayor que cero.")
		}
		for j, c := range r.Conditions {
			cat := at + "/conditions/" + strconv.Itoa(j)
			switch {
			case !conditionKinds[c.Kind]:
				bad(cat+"/kind", "El tipo es includes, count o count_at_least.")
			case c.Kind == "includes" && (c.OptionID == nil || c.N != nil):
				bad(cat, "Una condición includes lleva option_id y no n.")
			case c.Kind != "includes" && (c.N == nil || c.OptionID != nil || *c.N < 0 || *c.N > 99):
				bad(cat, "Una condición de conteo lleva n (de 0 a 99) y no option_id.")
			}
		}
	}
	doc := catalog.ProductDoc{CategoryID: in.CategoryID, Name: in.Name, Description: in.Description, StationKind: in.StationKind,
		TaxProfileID: in.TaxProfileID, ImageURL: in.ImageURL, Active: in.Active, Sort: in.Sort, Variants: in.Variants,
		OptionGroups: in.OptionGroups, PriceRules: in.PriceRules}
	return doc.Product(), errs
}

// readProduct lee y revisa el documento del producto; responde 400 y devuelve false si no sirve.
func (h *handlers) readProduct(w http.ResponseWriter, r *http.Request) (catalog.Product, bool) {
	var in productInput
	if !h.decodeJSON(w, r, &in) {
		return catalog.Product{}, false
	}
	p, errs := checkProductInput(in)
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return catalog.Product{}, false
	}
	return p, true
}

// ---------------------------------------------------------------------------------------------------------------
// Errores del editor
// ---------------------------------------------------------------------------------------------------------------

// menuError traduce los errores del editor a su respuesta (contracts/README.md §El menú).
func (h *handlers) menuError(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *catalog.InvalidMenuError
	var conflict *catalog.FieldConflictError
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		h.notFound(w, r)
	case errors.Is(err, catalog.ErrEditConflict):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusPreconditionFailed, Code: CodeEditConflict, Title: "Alguien guardó antes",
			Detail: "Otra persona guardó este producto mientras lo editabas. Vuelve a abrirlo para ver sus cambios."})
	case errors.Is(err, catalog.ErrCategoryNotEmpty):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusConflict, Code: CodeCategoryNotEmpty, Title: "La sección tiene productos",
			Detail: "Mueve o archiva sus productos antes de archivar la sección."})
	case errors.Is(err, catalog.ErrStationInUse):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusConflict, Code: CodeStationInUse, Title: "La estación todavía se usa",
			Detail: "Un producto la tiene elegida, una pantalla la muestra o es la única de su tipo con productos a la venta."})
	case errors.Is(err, catalog.ErrInvalidState):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusConflict, Code: CodeInvalidStateTransition, Title: "Ya estaba así",
			Detail: "Esto ya está en el estado que pides."})
	case errors.Is(err, catalog.ErrNotRestorable):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusUnprocessableEntity, Code: CodeMenuVersionNotRestorable,
			Title: "Esa versión no se puede restaurar", Detail: "Es la versión actual o la que cargó la semilla con otro formato."})
	case errors.As(err, &invalid):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusUnprocessableEntity, Code: CodeMenuInvalid, Title: "El menú tiene errores",
			Detail: "Corrige los errores marcados para guardar.", Problems: toProblemsJSON(invalid.Problems)})
	case errors.As(err, &conflict):
		messages := map[catalog.FieldCode]string{
			catalog.NameInUse: "Ese nombre ya lo usa otra cosa del menú.",
			catalog.IDInUse:   "Ese id ya es de otra parte del menú: genera uno nuevo.",
			catalog.Invalid:   "Este dato no sirve: revisa que exista y que la lista esté completa.",
		}
		h.badRequest(w, r, FieldError{Pointer: conflict.Pointer, Code: ErrorCode(conflict.Code), Message: messages[conflict.Code]})
	default:
		h.internalError(w, r, err)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------------------------------------------

// companyAndActor son la empresa y la persona de la sesión (las rutas del editor siempre las tienen).
func companyAndActor(r *http.Request) (uuid.UUID, uuid.UUID) {
	p, _ := principalFrom(r.Context())
	return *p.CompanyID, p.UserID
}

// getMenu atiende GET /v1/menu: el menú completo de la empresa para el editor.
func (h *handlers) getMenu(w http.ResponseWriter, r *http.Request) {
	company, _ := companyAndActor(r)
	include := false
	switch r.URL.Query().Get("include_archived") {
	case "", "false":
	case "true":
		include = true
	default:
		h.badRequest(w, r, FieldError{Pointer: "include_archived", Code: CodeValidationFailed, Message: "Es true o false."})
		return
	}
	menu, err := h.editor.LoadAdminMenu(r.Context(), company, include)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	out := adminMenuJSON{MenuVersion: versionJSON(menu.Version), Categories: make([]catalog.CategoryDoc, 0, len(menu.Categories)),
		Products: make([]catalog.ProductDoc, 0, len(menu.Products))}
	for _, c := range menu.Categories {
		out.Categories = append(out.Categories, catalog.DocOfCategory(c))
	}
	for _, p := range menu.Products {
		out.Products = append(out.Products, catalog.DocOfProduct(p))
	}
	writeJSON(w, h.logger, http.StatusOK, out)
}

// readCategoryName lee {name}, lo limpia y revisa que sirva (text.CleanName).
func (h *handlers) readCategoryName(w http.ResponseWriter, r *http.Request) (string, bool) {
	var in categoryInput
	if !h.decodeJSON(w, r, &in) {
		return "", false
	}
	name, ok := text.CleanName(in.Name, 80)
	if !ok {
		h.badRequest(w, r, FieldError{Pointer: "/name", Code: CodeValidationFailed, Message: nameMessage80})
		return "", false
	}
	return name, true
}

// pathID lee un id de la ruta; responde 404 si no es un id.
func (h *handlers) pathID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		h.notFound(w, r)
		return uuid.UUID{}, false
	}
	return id, true
}

// createCategory atiende POST /v1/menu/categories.
func (h *handlers) createCategory(w http.ResponseWriter, r *http.Request) {
	name, ok := h.readCategoryName(w, r)
	if !ok {
		return
	}
	company, actor := companyAndActor(r)
	c, version, err := h.editor.CreateCategory(r.Context(), company, actor, name)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, categorySavedJSON{MenuVersion: version, Category: catalog.DocOfCategory(c)})
}

// updateCategory atiende PATCH /v1/menu/categories/{category_id}.
func (h *handlers) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := h.pathID(w, r, "category_id")
	if !ok {
		return
	}
	name, ok := h.readCategoryName(w, r)
	if !ok {
		return
	}
	company, actor := companyAndActor(r)
	c, version, err := h.editor.RenameCategory(r.Context(), company, actor, id, name)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, categorySavedJSON{MenuVersion: version, Category: catalog.DocOfCategory(c)})
}

// reorderCategories atiende PUT /v1/menu/categories/order.
func (h *handlers) reorderCategories(w http.ResponseWriter, r *http.Request) {
	var in categoryOrderInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	if len(in.CategoryIDs) < 1 || len(in.CategoryIDs) > 200 {
		h.badRequest(w, r, FieldError{Pointer: "/category_ids", Code: CodeValidationFailed, Message: "Van de 1 a 200 secciones."})
		return
	}
	company, actor := companyAndActor(r)
	cats, version, err := h.editor.ReorderCategories(r.Context(), company, actor, in.CategoryIDs)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	out := categoryListJSON{MenuVersion: version, Data: make([]catalog.CategoryDoc, 0, len(cats))}
	for _, c := range cats {
		out.Data = append(out.Data, catalog.DocOfCategory(c))
	}
	writeJSON(w, h.logger, http.StatusOK, out)
}

// setCategoryArchived arma el handler de …/archive (archived = true) y …/unarchive.
func (h *handlers) setCategoryArchived(archived bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := h.pathID(w, r, "category_id")
		if !ok {
			return
		}
		company, actor := companyAndActor(r)
		c, version, err := h.editor.SetCategoryArchived(r.Context(), company, actor, id, archived)
		if err != nil {
			h.menuError(w, r, err)
			return
		}
		writeJSON(w, h.logger, http.StatusOK, categorySavedJSON{MenuVersion: version, Category: catalog.DocOfCategory(c)})
	}
}

// writeProductSaved responde un producto guardado con su ETag.
func (h *handlers) writeProductSaved(w http.ResponseWriter, status int, saved catalog.SavedProduct) {
	w.Header().Set("ETag", etagOf(saved.Product))
	writeJSON(w, h.logger, status, productSavedJSON{MenuVersion: saved.Version, Product: catalog.DocOfProduct(saved.Product),
		Problems: toProblemsJSON(saved.Warnings)})
}

// createProduct atiende POST /v1/menu/products: un producto completo nuevo.
func (h *handlers) createProduct(w http.ResponseWriter, r *http.Request) {
	p, ok := h.readProduct(w, r)
	if !ok {
		return
	}
	company, actor := companyAndActor(r)
	saved, err := h.editor.SaveProduct(r.Context(), catalog.SaveProductParams{CompanyID: company, ActorID: actor, Product: p})
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	h.writeProductSaved(w, http.StatusCreated, saved)
}

// validateProduct atiende POST /v1/menu/products/validate: revisa un producto sin guardarlo (P-042).
func (h *handlers) validateProduct(w http.ResponseWriter, r *http.Request) {
	p, ok := h.readProduct(w, r)
	if !ok {
		return
	}
	problems := catalog.ValidateProduct(p)
	writeJSON(w, h.logger, http.StatusOK, menuValidationJSON{Valid: !catalog.HasErrors(problems), Problems: toProblemsJSON(problems)})
}

// getProduct atiende GET /v1/menu/products/{product_id}, con el ETag que va en If-Match al guardarlo.
func (h *handlers) getProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := h.pathID(w, r, "product_id")
	if !ok {
		return
	}
	company, _ := companyAndActor(r)
	p, err := h.editor.LoadAdminProduct(r.Context(), company, id)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	w.Header().Set("ETag", etagOf(p))
	writeJSON(w, h.logger, http.StatusOK, catalog.DocOfProduct(p))
}

// saveProduct atiende PUT /v1/menu/products/{product_id}: guarda el producto completo si nadie lo guardó después de
// que el editor lo leyó (If-Match).
func (h *handlers) saveProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := h.pathID(w, r, "product_id")
	if !ok {
		return
	}
	match := r.Header.Get("If-Match")
	if match == "" {
		writeProblem(w, r, h.logger, Problem{Status: http.StatusPreconditionRequired, Code: CodeIfMatchRequired, Title: "Falta If-Match",
			Detail: "Manda en If-Match el ETag del producto como lo leíste, para no pisar los cambios de otra persona."})
		return
	}
	p, ok := h.readProduct(w, r)
	if !ok {
		return
	}
	at, valid := parseETag(match)
	if !valid {
		h.menuError(w, r, catalog.ErrEditConflict) // Un ETag que no es nuestro nunca coincide.
		return
	}
	company, actor := companyAndActor(r)
	saved, err := h.editor.SaveProduct(r.Context(), catalog.SaveProductParams{CompanyID: company, ActorID: actor, ProductID: id, Product: p, IfMatch: &at})
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	h.writeProductSaved(w, http.StatusOK, saved)
}

// setProductArchived arma el handler de …/archive (archived = true) y …/unarchive.
func (h *handlers) setProductArchived(archived bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := h.pathID(w, r, "product_id")
		if !ok {
			return
		}
		company, actor := companyAndActor(r)
		saved, err := h.editor.SetProductArchived(r.Context(), company, actor, id, archived)
		if err != nil {
			h.menuError(w, r, err)
			return
		}
		h.writeProductSaved(w, http.StatusOK, saved)
	}
}

// listMenuVersions atiende GET /v1/menu/versions: el historial, de la más nueva a la más vieja.
func (h *handlers) listMenuVersions(w http.ResponseWriter, r *http.Request) {
	company, _ := companyAndActor(r)
	versions, err := h.editor.ListMenuVersions(r.Context(), company)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	out, ok := paginate(h, w, r, versions)
	if !ok {
		return
	}
	writeJSON(w, h.logger, http.StatusOK, out)
}

// versionNumber lee el número de versión de la ruta; responde 400 si no es un entero de 1 en adelante.
func (h *handlers) versionNumber(w http.ResponseWriter, r *http.Request) (int, bool) {
	n, err := strconv.Atoi(r.PathValue("version"))
	if err != nil || n < 1 {
		h.badRequest(w, r, FieldError{Pointer: "version", Code: CodeValidationFailed, Message: "La versión es un número de 1 en adelante."})
		return 0, false
	}
	return n, true
}

// getMenuVersion atiende GET /v1/menu/versions/{version}.
func (h *handlers) getMenuVersion(w http.ResponseWriter, r *http.Request) {
	n, ok := h.versionNumber(w, r)
	if !ok {
		return
	}
	company, _ := companyAndActor(r)
	sum, doc, err := h.editor.GetMenuVersion(r.Context(), company, n)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, menuVersionJSON{VersionSummary: sum, Data: doc})
}

// restoreMenuVersion atiende POST /v1/menu/versions/{version}/restore.
func (h *handlers) restoreMenuVersion(w http.ResponseWriter, r *http.Request) {
	n, ok := h.versionNumber(w, r)
	if !ok {
		return
	}
	company, actor := companyAndActor(r)
	change, err := h.editor.RestoreMenuVersion(r.Context(), company, actor, n)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, menuRestoredJSON{MenuVersion: change.Version, RestoredFrom: n, Problems: toProblemsJSON(change.Warnings)})
}
