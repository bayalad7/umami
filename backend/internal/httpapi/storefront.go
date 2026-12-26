package httpapi

import (
	"context"                 // Firma de StorefrontStore y de lo que arma la página.
	"encoding/json/jsontext"  // El lector del cuerpo, que recuerda en qué campo va.
	jsonv2 "encoding/json/v2" // Leer un campo que puede venir, no venir o venir en null.
	"errors"                  // errors.Is.
	"net/http"                // Handlers.
	"time"                    // El día de entrega de la página.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/delivery"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

// Rutas de la página de pedidos (contrato 0.7.0, sesión 1.4.1, ADR-0029): la página pública de una sucursal por su
// dirección, la marca del restaurante y la dirección de cada sucursal. Las reglas (qué dirección sirve, qué color) son
// de internal/storefront; leer y guardar, del store.

// StorefrontStore es lo que las rutas de la página de pedidos necesitan del store (*store.Store la cumple).
type StorefrontStore interface {
	// FindStorefront busca la página de una dirección pública ya en minúsculas; storefront.ErrNotFound si no hay.
	FindStorefront(ctx context.Context, slug string) (storefront.Page, error)
	// StorefrontSettings devuelve la marca de la empresa y la dirección de cada sucursal.
	StorefrontSettings(ctx context.Context, companyID uuid.UUID) (storefront.Settings, error)
	// UpdateBrand cambia el logo, el color o los dos, y devuelve cómo quedó todo.
	UpdateBrand(ctx context.Context, companyID uuid.UUID, u storefront.BrandUpdate) (storefront.Settings, error)
	// SetBranchSlug pone, cambia o quita la dirección de una sucursal; storefront.ErrBranchNotFound o ErrSlugInUse.
	SetBranchSlug(ctx context.Context, companyID, branchID uuid.UUID, slug *string) error
}

// withStorefront devuelve el handler solo si hay StorefrontStore; si no, nil (la ruta no se registra).
func withStorefront(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.storefront == nil {
			return nil
		}
		return f(h)
	}
}

// withPublicStorefront es como withStorefront, pero la página pública también necesita el menú (MenuStore).
func withPublicStorefront(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.storefront == nil || h.menu == nil {
			return nil
		}
		return f(h)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos (los del contrato)
// ---------------------------------------------------------------------------------------------------------------

type storefrontRestaurantJSON struct {
	Name       string  `json:"name"`
	LogoURL    *string `json:"logo_url"`
	BrandColor *string `json:"brand_color"`
}

type storefrontBranchJSON struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Address *string   `json:"address"`
	Phone   *string   `json:"phone"`
	// Location abre el mapa del envío en la sucursal (ADR-0032).
	Location *delivery.Point `json:"location"`
}

type storefrontLinkJSON struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type storefrontJSON struct {
	Slug          string                   `json:"slug"`
	Restaurant    storefrontRestaurantJSON `json:"restaurant"`
	Branch        storefrontBranchJSON     `json:"branch"`
	OtherBranches []storefrontLinkJSON     `json:"other_branches"`
	Menu          publicMenuJSON           `json:"menu"`
}

type storefrontBranchSettingJSON struct {
	BranchID uuid.UUID `json:"branch_id"`
	Name     string    `json:"name"`
	Slug     *string   `json:"slug"`
}

type storefrontSettingsJSON struct {
	Restaurant storefrontRestaurantJSON      `json:"restaurant"`
	Branches   []storefrontBranchSettingJSON `json:"branches"`
}

type branchStorefrontJSON struct {
	BranchID uuid.UUID `json:"branch_id"`
	Slug     *string   `json:"slug"`
}

// nullable es un campo que puede no venir, venir en null o traer un valor. Un *T solo no alcanza: «no vino» y «vino null»
// quedarían iguales, en nil. En un PATCH, no venir es «no cambia» y null es «se quita»; en un documento completo, no venir
// es un error (el contrato lo pide) y null es «sin».
//
// Cómo funciona: encoding/json llama a UnmarshalJSONFrom solo con los campos que vienen en el cuerpo, también cuando
// vienen en null; si el campo no viene, Set se queda en false (el valor cero).
//
// Concepto de Go — tipo genérico: [T any] deja un hueco para un tipo. nullable[int] y nullable[string] son dos tipos
// distintos que comparten este código; el compilador llena el hueco.
type nullable[T any] struct {
	// Set dice si el campo vino en el cuerpo.
	Set bool
	// Value es el valor; nil si vino null.
	Value *T
}

// UnmarshalJSONFrom cumple jsonv2.UnmarshalerFrom: marca el campo como presente y lee null (deja Value en nil) o un valor.
//
// Por qué no UnmarshalJSON: ese recibe solo el pedazo del campo, sin saber en qué parte del cuerpo está, y un error dentro
// de «delivery.location.lat» llegaba como «lat». Este sigue con el mismo lector del cuerpo, que sabe dónde va y conserva las
// opciones de decodeJSON (rechazar los campos que el contrato no declara).
func (n *nullable[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	n.Set, n.Value = true, nil
	return jsonv2.UnmarshalDecode(dec, &n.Value)
}

// patchString es un texto que puede no venir o venir en null (alias: otro nombre del mismo tipo).
type patchString = nullable[string]

type storefrontBrandInput struct {
	LogoURL    patchString `json:"logo_url"`
	BrandColor patchString `json:"brand_color"`
}

// branchStorefrontInput lleva Slug como patchString para distinguir «null» (quitar la página) de un cuerpo sin slug,
// que el contrato no acepta (required).
type branchStorefrontInput struct {
	Slug patchString `json:"slug"`
}

// toRestaurantJSON convierte la marca a la forma del contrato.
func toRestaurantJSON(b storefront.Brand) storefrontRestaurantJSON {
	return storefrontRestaurantJSON{Name: b.Name, LogoURL: b.LogoURL, BrandColor: b.BrandColor}
}

// toSettingsJSON convierte la marca y las direcciones a la forma del contrato.
func toSettingsJSON(s storefront.Settings) storefrontSettingsJSON {
	out := storefrontSettingsJSON{Restaurant: toRestaurantJSON(s.Brand), Branches: make([]storefrontBranchSettingJSON, 0, len(s.Branches))}
	for _, b := range s.Branches {
		out.Branches = append(out.Branches, storefrontBranchSettingJSON{BranchID: b.BranchID, Name: b.Name, Slug: b.Slug})
	}
	return out
}

// ---------------------------------------------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------------------------------------------

// getStorefront atiende GET /v1/storefronts/{slug}: la página de una sucursal por su dirección pública, con el menú del
// día de entrega. Una dirección que no puede existir responde 404 sin preguntarle a la base.
func (h *handlers) getStorefront(w http.ResponseWriter, r *http.Request) {
	page, branch, err := h.openStorefront(r.Context(), r.PathValue("slug"))
	if errors.Is(err, storefront.ErrNotFound) {
		h.notFound(w, r)
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	day, ok := h.deliveryDay(w, r, branch, r.URL.Query().Get("date"), "date")
	if !ok {
		return
	}
	out, err := h.storefrontBody(r.Context(), page, branch, day)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeCacheable(w, r, out)
}

// openStorefront busca la sucursal de una dirección pública: su página (marca, sucursal y las otras sucursales) y la
// sucursal abierta. Devuelve storefront.ErrNotFound si la dirección no puede existir (sin preguntarle a la base), si
// no existe o si la sucursal se archivó entre las dos consultas. La usan la ruta JSON y la página HTML
// (storefront_page.go).
func (h *handlers) openStorefront(ctx context.Context, raw string) (storefront.Page, catalog.Branch, error) {
	slug, ok := storefront.LookupSlug(raw)
	if !ok {
		return storefront.Page{}, catalog.Branch{}, storefront.ErrNotFound
	}
	page, err := h.storefront.FindStorefront(ctx, slug)
	if err != nil {
		return storefront.Page{}, catalog.Branch{}, err
	}
	branch, err := h.menu.FindOpenBranch(ctx, page.BranchID)
	if errors.Is(err, catalog.ErrBranchNotFound) {
		return storefront.Page{}, catalog.Branch{}, storefront.ErrNotFound // Se archivó entre las dos consultas.
	}
	if err != nil {
		return storefront.Page{}, catalog.Branch{}, err
	}
	return page, branch, nil
}

// storefrontBody arma la respuesta de la página de una sucursal con el menú del día de entrega day.
func (h *handlers) storefrontBody(ctx context.Context, page storefront.Page, branch catalog.Branch, day time.Time) (storefrontJSON, error) {
	menu, err := h.menu.LoadMenuOn(ctx, branch.CompanyID, branch.ID, day)
	if err != nil {
		return storefrontJSON{}, err
	}
	menuJSON, err := toPublicMenuJSON(branch, day.Format(businessday.Layout), menu)
	if err != nil {
		return storefrontJSON{}, err
	}
	out := storefrontJSON{Slug: page.Slug, Restaurant: toRestaurantJSON(page.Brand),
		Branch:        storefrontBranchJSON{ID: page.BranchID, Name: page.BranchName, Address: optional(page.Address), Phone: optional(page.Phone), Location: page.Location},
		OtherBranches: make([]storefrontLinkJSON, 0, len(page.Others)), Menu: menuJSON}
	for _, o := range page.Others {
		out.OtherBranches = append(out.OtherBranches, storefrontLinkJSON{Slug: *o.Slug, Name: o.Name})
	}
	return out, nil
}

// getStorefrontSettings atiende GET /v1/storefront: la marca de la empresa y la dirección de cada sucursal.
func (h *handlers) getStorefrontSettings(w http.ResponseWriter, r *http.Request) {
	company, _ := companyAndActor(r)
	settings, err := h.storefront.StorefrontSettings(r.Context(), company)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, toSettingsJSON(settings))
}

// updateStorefrontBrand atiende PATCH /v1/storefront: cambia el logo, el color o los dos. Solo cambia lo que viene;
// null lo quita.
func (h *handlers) updateStorefrontBrand(w http.ResponseWriter, r *http.Request) {
	var in storefrontBrandInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	u := storefront.BrandUpdate{SetLogoURL: in.LogoURL.Set, LogoURL: in.LogoURL.Value,
		SetBrandColor: in.BrandColor.Set, BrandColor: in.BrandColor.Value}
	var errs []FieldError
	if !u.SetLogoURL && !u.SetBrandColor {
		errs = append(errs, FieldError{Pointer: "", Code: CodeValidationFailed, Message: "Manda el logo, el color o los dos."})
	}
	if u.LogoURL != nil && !storefront.ValidLogoURL(*u.LogoURL) {
		errs = append(errs, FieldError{Pointer: "/logo_url", Code: CodeValidationFailed, Message: "El logo tiene que ser una dirección https."})
	}
	if u.BrandColor != nil {
		color, ok := storefront.NormalizeColor(*u.BrandColor)
		if !ok {
			errs = append(errs, FieldError{Pointer: "/brand_color", Code: CodeValidationFailed, Message: "El color se escribe como #0e7490."})
		}
		u.BrandColor = &color
	}
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return
	}
	company, _ := companyAndActor(r)
	settings, err := h.storefront.UpdateBrand(r.Context(), company, u)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, toSettingsJSON(settings))
}

// slugMessages son los mensajes en español de cada problema de una dirección, para el administrador (guía de voz).
var slugMessages = map[storefront.SlugProblem]string{
	storefront.SlugInvalid:  "Usa de 3 a 40 letras sin acentos, números y guiones, como el-machin.",
	storefront.SlugReserved: "Esa dirección está reservada; elige otra.",
}

// setBranchStorefront atiende PUT /v1/branches/{branch_id}/storefront: pone, cambia o quita (null) la dirección
// pública de la sucursal.
func (h *handlers) setBranchStorefront(w http.ResponseWriter, r *http.Request) {
	var in branchStorefrontInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	if !in.Slug.Set {
		h.badRequest(w, r, FieldError{Pointer: "/slug", Code: CodeValidationFailed, Message: "Manda la dirección, o null para quitar la página."})
		return
	}
	slug := in.Slug.Value
	if slug != nil {
		normalized, problem := storefront.NormalizeSlug(*slug)
		if problem != storefront.SlugOK {
			h.badRequest(w, r, FieldError{Pointer: "/slug", Code: ErrorCode(problem), Message: slugMessages[problem]})
			return
		}
		slug = &normalized
	}
	company, _ := companyAndActor(r)
	err := h.storefront.SetBranchSlug(r.Context(), company, branchOf(r), slug)
	switch {
	case errors.Is(err, storefront.ErrBranchNotFound):
		h.notFound(w, r)
	case errors.Is(err, storefront.ErrSlugInUse):
		h.badRequest(w, r, FieldError{Pointer: "/slug", Code: CodeSlugInUse, Message: "Otra sucursal ya usa esa dirección; elige otra."})
	case err != nil:
		h.internalError(w, r, err)
	default:
		writeJSON(w, h.logger, http.StatusOK, branchStorefrontJSON{BranchID: branchOf(r), Slug: slug})
	}
}
