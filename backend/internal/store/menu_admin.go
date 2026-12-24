package store

import (
	"context"       // Cancelación.
	"encoding/json" // La versión guardada del menú (menu_snapshots.data).
	"errors"        // errors.Is y errors.As.
	"fmt"           // Mensajes con contexto.
	"strconv"       // Índices en los JSON Pointer.
	"strings"       // Nombres de las restricciones.
	"time"          // If-Match y fechas.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgconn" // pgconn.PgError: el código y la restricción de un error de PostgreSQL.
	"github.com/jackc/pgx/v5/pgtype" // Valores que pueden ser nulos.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// El editor del menú (sesión 1.3.2, contrato 0.6.0, CU-022): leer el menú y los productos completos, guardar un
// producto, las secciones, archivar y regresar, y el historial con restaurar. «Guardar es publicar»: cada cambio corre
// en una transacción que toma el candado del menú de la empresa (P-059) y termina guardando una versión umami.menu/1.

// ---------------------------------------------------------------------------------------------------------------
// Errores de PostgreSQL → errores del editor
// ---------------------------------------------------------------------------------------------------------------

// pgError devuelve el código SQLSTATE y la restricción de un error de PostgreSQL ("", "" si no lo es).
func pgError(err error) (code, constraint string) {
	var pe *pgconn.PgError
	// errors.As busca en la cadena de errores uno del tipo *pgconn.PgError y lo pone en pe.
	if errors.As(err, &pe) {
		return pe.Code, pe.ConstraintName
	}
	return "", ""
}

// pieceConflict traduce el error de guardar una pieza con id (presentación, grupo, opción o regla):
//   - sin fila (el upsert no la tomó porque el id es de otro producto o grupo), una llave primaria repetida (23505
//     en *_pkey) o una fila de otra empresa que RLS no deja tocar (42501): ID_IN_USE en idPointer;
//   - un nombre repetido (23505 en *_name_key): NAME_IN_USE en namePointer.
//
// Cualquier otro error se devuelve tal cual (500).
func pieceConflict(err error, idPointer, namePointer string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return &catalog.FieldConflictError{Pointer: idPointer, Code: catalog.IDInUse}
	}
	code, constraint := pgError(err)
	switch {
	case code == "23505" && strings.HasSuffix(constraint, "_name_key"):
		return &catalog.FieldConflictError{Pointer: namePointer, Code: catalog.NameInUse}
	case code == "23505" && strings.HasSuffix(constraint, "_pkey"), code == "42501":
		return &catalog.FieldConflictError{Pointer: idPointer, Code: catalog.IDInUse}
	}
	return err
}

// productConflict traduce el error de guardar los datos de un producto: nombre repetido (NAME_IN_USE) o una sección o
// perfil de impuestos que no existe en la empresa (llave foránea, 23503).
func productConflict(err error) error {
	code, constraint := pgError(err)
	switch {
	case code == "23505" && strings.HasSuffix(constraint, "_name_key"):
		return &catalog.FieldConflictError{Pointer: "/name", Code: catalog.NameInUse}
	case code == "23503" && strings.Contains(constraint, "category"):
		return &catalog.FieldConflictError{Pointer: "/category_id", Code: catalog.Invalid}
	case code == "23503" && strings.Contains(constraint, "tax_profile"):
		return &catalog.FieldConflictError{Pointer: "/tax_profile_id", Code: catalog.Invalid}
	}
	return err
}

// ---------------------------------------------------------------------------------------------------------------
// Leer
// ---------------------------------------------------------------------------------------------------------------

// optText convierte un texto opcional a uno de PostgreSQL: "" se guarda como nulo.
func optText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// utcTimePtr convierte una fecha que puede ser nula de PostgreSQL a un puntero en UTC (nil si es nula): el contrato
// pide «Z».
func utcTimePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	u := t.Time.UTC()
	return &u
}

// idPtr convierte un id a uno que puede ser nulo: uuid.Nil() se guarda como nulo. Sirve para el autor de un cambio
// (created_by, published_by: nulo si lo hizo el sistema), la presentación de una regla y la opción de una condición.
func idPtr(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil() {
		return nil
	}
	return &id
}

// adminProduct convierte una fila de products al producto del editor, sin sus piezas.
func adminProduct(id, category uuid.UUID, name string, description pgtype.Text, station string, tax uuid.UUID,
	image pgtype.Text, active bool, sort int32, archived, updated pgtype.Timestamptz) catalog.Product {
	return catalog.Product{ID: id, CategoryID: category, Name: name, Description: description.String, StationKind: station,
		TaxProfileID: tax, ImageURL: image.String, Active: active, Sort: int(sort), ArchivedAt: utcTimePtr(archived),
		UpdatedAt: updated.Time.UTC()}
}

// loadAdminMenu lee el menú de la empresa para el editor: las secciones y los productos completos (con sus piezas
// vigentes y reglas activas), en su orden; con includeArchived, también lo archivado.
func loadAdminMenu(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID, includeArchived bool) (catalog.Menu, error) {
	menu := catalog.Menu{Branches: map[uuid.UUID]catalog.BranchAdjustments{}}
	cats, err := q.ListAdminCategories(ctx, sqlcgen.ListAdminCategoriesParams{CompanyID: companyID, IncludeArchived: includeArchived})
	if err != nil {
		return catalog.Menu{}, err
	}
	for _, c := range cats {
		menu.Categories = append(menu.Categories, catalog.Category{ID: c.ID, Name: c.Name, Sort: int(c.Sort), ArchivedAt: utcTimePtr(c.ArchivedAt)})
	}
	rows, err := q.ListAdminProducts(ctx, sqlcgen.ListAdminProductsParams{CompanyID: companyID, IncludeArchived: includeArchived})
	if err != nil {
		return catalog.Menu{}, err
	}
	productAt := map[uuid.UUID]int{}
	for _, r := range rows {
		productAt[r.ID] = len(menu.Products)
		menu.Products = append(menu.Products, adminProduct(r.ID, r.CategoryID, r.Name, r.Description, r.StationKind,
			r.TaxProfileID, r.ImageUrl, r.Active, r.Sort, r.ArchivedAt, r.UpdatedAt))
	}
	if err := attachPieces(ctx, q, companyID, &menu, productAt); err != nil {
		return catalog.Menu{}, err
	}
	version, err := q.LatestMenuVersion(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}
	menu.Version = int(version)
	return menu, nil
}

// loadAdminProduct lee un producto completo (archivado o no) con sus piezas vigentes; catalog.ErrNotFound si no existe
// en la empresa.
func loadAdminProduct(ctx context.Context, q *sqlcgen.Queries, companyID, productID uuid.UUID) (catalog.Product, error) {
	r, err := q.GetAdminProduct(ctx, sqlcgen.GetAdminProductParams{CompanyID: companyID, ID: productID})
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.Product{}, catalog.ErrNotFound
	}
	if err != nil {
		return catalog.Product{}, err
	}
	menu := catalog.Menu{Products: []catalog.Product{adminProduct(r.ID, r.CategoryID, r.Name, r.Description, r.StationKind,
		r.TaxProfileID, r.ImageUrl, r.Active, r.Sort, r.ArchivedAt, r.UpdatedAt)}}
	if err := attachPieces(ctx, q, companyID, &menu, map[uuid.UUID]int{productID: 0}); err != nil {
		return catalog.Product{}, err
	}
	return menu.Products[0], nil
}

// loadHistory lee lo que el plan de un guardado necesita de un producto guardado: sus piezas vigentes y todas sus
// reglas, activas e inactivas, con sus condiciones.
func loadHistory(ctx context.Context, q *sqlcgen.Queries, companyID, productID uuid.UUID) (catalog.ProductHistory, error) {
	current, err := loadAdminProduct(ctx, q, companyID, productID)
	if err != nil {
		return catalog.ProductHistory{}, err
	}
	h := catalog.ProductHistory{Current: current, Rules: map[uuid.UUID]catalog.RuleRecord{}}
	rules, err := q.ListProductRules(ctx, sqlcgen.ListProductRulesParams{CompanyID: companyID, ProductID: productID})
	if err != nil {
		return catalog.ProductHistory{}, err
	}
	for _, r := range rules {
		rec := catalog.RuleRecord{Rule: catalog.PriceRule{ID: r.ID, PriceCents: r.PriceCents}, Active: r.Active}
		if r.VariantID != nil {
			rec.Rule.VariantID = *r.VariantID
		}
		h.Rules[r.ID] = rec
	}
	conds, err := q.ListProductConditions(ctx, sqlcgen.ListProductConditionsParams{CompanyID: companyID, ProductID: productID})
	if err != nil {
		return catalog.ProductHistory{}, err
	}
	for _, c := range conds {
		rec := h.Rules[c.RuleID]
		cond := catalog.Condition{Kind: catalog.ConditionKind(c.Kind), GroupID: c.GroupID, N: int(c.N.Int32)}
		if c.OptionID != nil {
			cond.OptionID = *c.OptionID
		}
		rec.Rule.Conditions = append(rec.Rule.Conditions, cond)
		h.Rules[c.RuleID] = rec
	}
	return h, nil
}

// LoadAdminMenu lee el menú de la empresa para el editor (GET /v1/menu).
func (s *Store) LoadAdminMenu(ctx context.Context, companyID uuid.UUID, includeArchived bool) (catalog.Menu, error) {
	var menu catalog.Menu
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		menu, err = loadAdminMenu(ctx, q, companyID, includeArchived)
		return err
	})
	if err != nil {
		return catalog.Menu{}, fmt.Errorf("store: no se pudo leer el menú: %w", err)
	}
	return menu, nil
}

// LoadAdminProduct lee un producto completo para el editor (GET /v1/menu/products/{product_id}); catalog.ErrNotFound
// si no existe en la empresa.
func (s *Store) LoadAdminProduct(ctx context.Context, companyID, productID uuid.UUID) (catalog.Product, error) {
	var p catalog.Product
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		p, err = loadAdminProduct(ctx, q, companyID, productID)
		return err
	})
	if err != nil {
		return catalog.Product{}, fmt.Errorf("store: leer el producto: %w", err)
	}
	return p, nil
}

// ---------------------------------------------------------------------------------------------------------------
// Cada cambio del menú: candado, cambio y versión
// ---------------------------------------------------------------------------------------------------------------

// menuChange corre un cambio del menú en una transacción de la empresa: toma el candado del menú (P-059), hace el
// cambio (fn) y guarda la versión que resulta con la etiqueta que fn devuelve. Si fn falla, no queda nada.
func (s *Store) menuChange(ctx context.Context, companyID, actor uuid.UUID, fn func(q *sqlcgen.Queries) (label string, err error)) (int, error) {
	var version int
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		if err := q.LockCompanyMenu(ctx, companyID); err != nil {
			return err
		}
		label, err := fn(q)
		if err != nil {
			return err
		}
		version, err = writeSnapshot(ctx, q, companyID, actor, label)
		return err
	})
	return version, err
}

// writeSnapshot guarda la versión umami.menu/1 del menú como está ahora (dentro de la transacción, después del
// cambio): las secciones y productos no archivados y los ajustes de cada sucursal abierta. Devuelve su número.
func writeSnapshot(ctx context.Context, q *sqlcgen.Queries, companyID, actor uuid.UUID, label string) (int, error) {
	menu, err := loadAdminMenu(ctx, q, companyID, false)
	if err != nil {
		return 0, err
	}
	doc := catalog.MenuDocument{Format: catalog.FormatMenuV1, Categories: make([]catalog.CategoryDoc, 0, len(menu.Categories)),
		Products: make([]catalog.ProductDoc, 0, len(menu.Products))}
	for _, c := range menu.Categories {
		doc.Categories = append(doc.Categories, catalog.DocOfCategory(c))
	}
	for _, p := range menu.Products {
		doc.Products = append(doc.Products, catalog.DocOfProduct(p))
	}
	doc.Branches, err = loadAllBranchSettings(ctx, q, companyID)
	if err != nil {
		return 0, err
	}
	data, err := json.Marshal(doc)
	if err != nil {
		return 0, err
	}
	row, err := q.CreateMenuSnapshot(ctx, sqlcgen.CreateMenuSnapshotParams{CompanyID: companyID, Format: catalog.FormatMenuV1,
		Data: data, Label: optText(label), PublishedBy: idPtr(actor)})
	if err != nil {
		return 0, fmt.Errorf("guardar la versión del menú: %w", err)
	}
	return int(row.Version), nil
}

// loadAllBranchSettings lee los ajustes del menú de cada sucursal abierta de la empresa (también las que no tienen
// ninguno: al restaurar, quedan sin ajustes).
func loadAllBranchSettings(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID) ([]catalog.BranchSettings, error) {
	ids, err := q.ListOpenBranchIDs(ctx, companyID)
	if err != nil {
		return nil, err
	}
	out := make([]catalog.BranchSettings, 0, len(ids))
	at := map[uuid.UUID]int{}
	for _, id := range ids {
		at[id] = len(out)
		out = append(out, catalog.BranchSettings{BranchID: id, Products: []catalog.BranchProductDoc{}, PriceOverrides: []catalog.PriceOverrideDoc{}})
	}
	products, err := q.ListAllBranchProducts(ctx, companyID)
	if err != nil {
		return nil, err
	}
	for _, p := range products {
		d := catalog.BranchProductDoc{ProductID: p.ProductID, Enabled: p.Enabled, StationID: p.StationID}
		if p.Sort.Valid {
			n := int(p.Sort.Int32)
			d.Sort = &n
		}
		out[at[p.BranchID]].Products = append(out[at[p.BranchID]].Products, d)
	}
	overrides, err := q.ListAllBranchOverrides(ctx, companyID)
	if err != nil {
		return nil, err
	}
	for _, o := range overrides {
		out[at[o.BranchID]].PriceOverrides = append(out[at[o.BranchID]].PriceOverrides, catalog.PriceOverrideDoc{RuleID: o.RuleID, PriceCents: o.PriceCents})
	}
	return out, nil
}

// ---------------------------------------------------------------------------------------------------------------
// Productos
// ---------------------------------------------------------------------------------------------------------------

// SaveProduct guarda un producto completo (POST y PUT /v1/menu/products): valida el documento con las reglas del menú
// (catalog.ValidateProduct; un error es *catalog.InvalidMenuError), planea qué hacer con cada pieza
// (catalog.PlanProductSave), lo aplica y guarda la versión del menú, todo en una transacción.
//
// Errores: catalog.ErrNotFound (el producto no existe), catalog.ErrEditConflict (If-Match ya no coincide),
// *catalog.InvalidMenuError y *catalog.FieldConflictError (un nombre o un id que choca).
func (s *Store) SaveProduct(ctx context.Context, p catalog.SaveProductParams) (catalog.SavedProduct, error) {
	var out catalog.SavedProduct
	isNew := p.ProductID == uuid.Nil()
	productID := p.ProductID
	if isNew {
		productID = uuid.NewV7()
	}
	input := p.Product
	input.ID = productID
	problems := catalog.ValidateProduct(input)
	if catalog.HasErrors(problems) {
		return catalog.SavedProduct{}, &catalog.InvalidMenuError{Problems: problems}
	}
	version, err := s.menuChange(ctx, p.CompanyID, p.ActorID, func(q *sqlcgen.Queries) (string, error) {
		history := catalog.ProductHistory{}
		if !isNew {
			row, err := q.LockAdminProduct(ctx, sqlcgen.LockAdminProductParams{CompanyID: p.CompanyID, ID: productID})
			if errors.Is(err, pgx.ErrNoRows) {
				return "", catalog.ErrNotFound
			}
			if err != nil {
				return "", err
			}
			if p.IfMatch != nil && !row.UpdatedAt.Time.Equal(*p.IfMatch) {
				return "", catalog.ErrEditConflict
			}
			if history, err = loadHistory(ctx, q, p.CompanyID, productID); err != nil {
				return "", err
			}
		}
		plan := catalog.PlanProductSave(history, input)
		if err := applyProductPlan(ctx, q, p.CompanyID, p.ActorID, isNew, false, plan); err != nil {
			return "", err
		}
		saved, err := loadAdminProduct(ctx, q, p.CompanyID, productID)
		if err != nil {
			return "", err
		}
		out.Product = saved
		return "Se guardó «" + saved.Name + "»", nil
	})
	if err != nil {
		return catalog.SavedProduct{}, err
	}
	out.Version = version
	for _, pr := range problems {
		out.Warnings = append(out.Warnings, pr) // Sin errores (ya se revisó): todos son avisos.
	}
	return out, nil
}

// applyProductPlan escribe un plan de guardado (dentro de la transacción del cambio). El orden importa: primero se
// archiva lo que sale (libera los nombres), después se guardan las piezas, las opciones por omisión al final (cuando
// sus opciones ya existen) y las reglas nuevas antes de pasarles los precios propios de las que reemplazan.
//
// restoring es true solo al restaurar una versión: entonces un producto archivado vuelve (un guardado normal no lo
// saca del archivo).
func applyProductPlan(ctx context.Context, q *sqlcgen.Queries, companyID, actor uuid.UUID, isNew, restoring bool, plan catalog.SavePlan) error {
	p := plan.Product
	by := idPtr(actor)
	if isNew {
		_, err := q.InsertProduct(ctx, sqlcgen.InsertProductParams{ID: p.ID, CompanyID: companyID, CategoryID: p.CategoryID,
			Name: p.Name, Description: optText(p.Description), StationKind: p.StationKind, TaxProfileID: p.TaxProfileID,
			ImageUrl: optText(p.ImageURL), Active: p.Active, Sort: int32(p.Sort), CreatedBy: by})
		if err != nil {
			return productConflict(err)
		}
	} else {
		_, err := q.UpdateProduct(ctx, sqlcgen.UpdateProductParams{CategoryID: p.CategoryID, Name: p.Name,
			Description: optText(p.Description), StationKind: p.StationKind, TaxProfileID: p.TaxProfileID,
			ImageUrl: optText(p.ImageURL), Active: p.Active, Sort: int32(p.Sort), Unarchive: restoring, CompanyID: companyID, ID: p.ID})
		if err != nil {
			return productConflict(err)
		}
		// Si cambió el tipo de estación, la estación que una sucursal había elegido de otro tipo ya no sirve: vuelve a la
		// de siempre (revisión de la 1.3.5). Si no cambió, la consulta no encuentra nada que tocar.
		if err := q.ClearOtherKindBranchStations(ctx, sqlcgen.ClearOtherKindBranchStationsParams{CompanyID: companyID,
			ProductID: p.ID, StationKind: p.StationKind}); err != nil {
			return err
		}
	}

	if len(plan.ArchiveOptions) > 0 {
		if err := q.ArchiveOptions(ctx, sqlcgen.ArchiveOptionsParams{CompanyID: companyID, Ids: plan.ArchiveOptions}); err != nil {
			return err
		}
	}
	if len(plan.ArchiveGroups) > 0 {
		if err := q.ArchiveOptionGroups(ctx, sqlcgen.ArchiveOptionGroupsParams{CompanyID: companyID, Ids: plan.ArchiveGroups}); err != nil {
			return err
		}
	}
	if len(plan.ArchiveVariants) > 0 {
		if err := q.ArchiveVariants(ctx, sqlcgen.ArchiveVariantsParams{CompanyID: companyID, Ids: plan.ArchiveVariants}); err != nil {
			return err
		}
	}
	if err := q.ArchiveProductGroupVariants(ctx, sqlcgen.ArchiveProductGroupVariantsParams{CompanyID: companyID, ProductID: p.ID}); err != nil {
		return err
	}
	// Las piezas que cambian de nombre llevan primero uno provisional: si dos intercambian sus nombres, la primera ya no
	// choca con el nombre viejo de la segunda (P-080). Cada una toma su nombre definitivo en los Upsert de abajo.
	if len(plan.RenameVariants) > 0 {
		if err := q.TempRenameVariants(ctx, sqlcgen.TempRenameVariantsParams{CompanyID: companyID, Ids: plan.RenameVariants}); err != nil {
			return err
		}
	}
	if len(plan.RenameGroups) > 0 {
		if err := q.TempRenameOptionGroups(ctx, sqlcgen.TempRenameOptionGroupsParams{CompanyID: companyID, Ids: plan.RenameGroups}); err != nil {
			return err
		}
	}
	if len(plan.RenameOptions) > 0 {
		if err := q.TempRenameOptions(ctx, sqlcgen.TempRenameOptionsParams{CompanyID: companyID, Ids: plan.RenameOptions}); err != nil {
			return err
		}
	}

	for i, v := range p.Variants {
		at := "/variants/" + strconv.Itoa(i)
		_, err := q.UpsertVariant(ctx, sqlcgen.UpsertVariantParams{ID: v.ID, CompanyID: companyID, ProductID: p.ID, Name: v.Name,
			Unit: v.Unit, Sort: int32(i), CreatedBy: by})
		if err != nil {
			return pieceConflict(err, at+"/id", at+"/name")
		}
	}
	for gi, g := range p.Groups {
		at := "/option_groups/" + strconv.Itoa(gi)
		_, err := q.UpsertOptionGroup(ctx, sqlcgen.UpsertOptionGroupParams{ID: g.ID, CompanyID: companyID, ProductID: p.ID,
			Name: g.Name, Min: int32(g.Min), Max: int32(g.Max), AllowRepeats: g.AllowRepeats, Sort: int32(gi), CreatedBy: by})
		if err != nil {
			return pieceConflict(err, at+"/id", at+"/name")
		}
		for oi, o := range g.Options {
			oat := at + "/options/" + strconv.Itoa(oi)
			_, err := q.UpsertOption(ctx, sqlcgen.UpsertOptionParams{ID: o.ID, CompanyID: companyID, GroupID: g.ID, Name: o.Name,
				PriceDeltaCents: o.PriceDeltaCents, Sort: int32(oi), CreatedBy: by})
			if err != nil {
				return pieceConflict(err, oat+"/id", oat+"/name")
			}
		}
		for _, vid := range g.AppliesTo {
			if err := q.ApplyGroupToVariant(ctx, sqlcgen.ApplyGroupToVariantParams{CompanyID: companyID, ProductID: p.ID,
				GroupID: g.ID, VariantID: vid, CreatedBy: by}); err != nil {
				return err
			}
		}
		if g.DefaultOptionID != uuid.Nil() {
			if _, err := q.SetGroupDefault(ctx, sqlcgen.SetGroupDefaultParams{CompanyID: companyID, ID: g.ID,
				DefaultOptionID: &g.DefaultOptionID}); err != nil {
				return err
			}
		}
	}

	// Reglas: las que salen se desactivan (con sus precios propios); las que siguen toman su precio; las nuevas se
	// crean con sus condiciones; las reemplazadas pasan sus precios propios a la nueva y se desactivan.
	for _, id := range plan.DeactivateRules {
		if err := deactivateRule(ctx, q, companyID, id); err != nil {
			return err
		}
	}
	for _, r := range plan.KeptRules {
		if _, err := q.KeepPriceRule(ctx, sqlcgen.KeepPriceRuleParams{CompanyID: companyID, ID: r.ID, PriceCents: r.PriceCents}); err != nil {
			return err
		}
	}
	ruleAt := map[uuid.UUID]int{}
	for i, r := range p.Rules {
		ruleAt[r.ID] = i
	}
	for _, r := range plan.NewRules {
		at := "/price_rules/" + strconv.Itoa(ruleAt[r.ID])
		err := q.InsertPriceRule(ctx, sqlcgen.InsertPriceRuleParams{ID: r.ID, CompanyID: companyID, ProductID: p.ID,
			VariantID: idPtr(r.VariantID), PriceCents: r.PriceCents, CreatedBy: by})
		if err != nil {
			return pieceConflict(err, at+"/id", at)
		}
		for _, c := range r.Conditions {
			params := sqlcgen.AddRuleConditionParams{CompanyID: companyID, ProductID: p.ID, RuleID: r.ID, GroupID: c.GroupID,
				Kind: string(c.Kind), CreatedBy: by}
			if c.Kind == catalog.Includes {
				params.OptionID = idPtr(c.OptionID)
			} else {
				params.N = pgtype.Int4{Int32: int32(c.N), Valid: true}
			}
			if err := q.AddRuleCondition(ctx, params); err != nil {
				return err
			}
		}
	}
	for _, rep := range plan.Replacements {
		if err := q.MoveRuleOverrides(ctx, sqlcgen.MoveRuleOverridesParams{NewRuleID: rep.New, CreatedBy: by,
			CompanyID: companyID, OldRuleID: rep.Old}); err != nil {
			return err
		}
		if err := deactivateRule(ctx, q, companyID, rep.Old); err != nil {
			return err
		}
	}
	return nil
}

// deactivateRule desactiva una regla y quita sus precios propios de cada sucursal.
func deactivateRule(ctx context.Context, q *sqlcgen.Queries, companyID, ruleID uuid.UUID) error {
	if _, err := q.DeactivateRule(ctx, sqlcgen.DeactivateRuleParams{CompanyID: companyID, ID: ruleID}); err != nil {
		return err
	}
	return q.ArchiveRuleOverrides(ctx, sqlcgen.ArchiveRuleOverridesParams{CompanyID: companyID, RuleID: ruleID})
}

// SetProductArchived archiva un producto (archived = true) o lo regresa (POST …/archive y …/unarchive). Regresarlo
// lo valida otra vez (*catalog.InvalidMenuError si ya no está bien armado). catalog.ErrInvalidState si ya estaba así;
// catalog.ErrNotFound si no existe.
func (s *Store) SetProductArchived(ctx context.Context, companyID, actor, productID uuid.UUID, archived bool) (catalog.SavedProduct, error) {
	var out catalog.SavedProduct
	version, err := s.menuChange(ctx, companyID, actor, func(q *sqlcgen.Queries) (string, error) {
		_, err := q.SetProductArchived(ctx, sqlcgen.SetProductArchivedParams{Archived: archived, CompanyID: companyID, ID: productID})
		if errors.Is(err, pgx.ErrNoRows) {
			if _, err := loadAdminProduct(ctx, q, companyID, productID); err != nil {
				return "", err // catalog.ErrNotFound
			}
			return "", catalog.ErrInvalidState
		}
		if err != nil {
			return "", productConflict(err) // Regresar un nombre que ya usa otro producto vigente.
		}
		p, err := loadAdminProduct(ctx, q, companyID, productID)
		if err != nil {
			return "", err
		}
		if !archived {
			problems := catalog.ValidateProduct(p)
			if catalog.HasErrors(problems) {
				return "", &catalog.InvalidMenuError{Problems: problems}
			}
			out.Warnings = problems
		}
		out.Product = p
		if archived {
			return "Se archivó «" + p.Name + "»", nil
		}
		return "Regresó «" + p.Name + "»", nil
	})
	if err != nil {
		return catalog.SavedProduct{}, err
	}
	out.Version = version
	return out, nil
}

// ---------------------------------------------------------------------------------------------------------------
// Secciones
// ---------------------------------------------------------------------------------------------------------------

// categoryOf convierte una fila de categories a la sección del editor.
func categoryOf(id uuid.UUID, name string, sort int32, archived pgtype.Timestamptz) catalog.Category {
	return catalog.Category{ID: id, Name: name, Sort: int(sort), ArchivedAt: utcTimePtr(archived)}
}

// nameConflict traduce un nombre repetido de una sección a NAME_IN_USE.
func nameConflict(err error) error {
	if code, constraint := pgError(err); code == "23505" && strings.HasSuffix(constraint, "_name_key") {
		return &catalog.FieldConflictError{Pointer: "/name", Code: catalog.NameInUse}
	}
	return err
}

// CreateCategory crea una sección al final del orden (POST /v1/menu/categories).
func (s *Store) CreateCategory(ctx context.Context, companyID, actor uuid.UUID, name string) (catalog.Category, int, error) {
	var c catalog.Category
	version, err := s.menuChange(ctx, companyID, actor, func(q *sqlcgen.Queries) (string, error) {
		row, err := q.InsertCategoryAtEnd(ctx, sqlcgen.InsertCategoryAtEndParams{CompanyID: companyID, Name: name, CreatedBy: idPtr(actor)})
		if err != nil {
			return "", nameConflict(err)
		}
		c = categoryOf(row.ID, row.Name, row.Sort, row.ArchivedAt)
		return "Nueva sección «" + name + "»", nil
	})
	return c, version, err
}

// RenameCategory cambia el nombre de una sección (PATCH /v1/menu/categories/{category_id}).
func (s *Store) RenameCategory(ctx context.Context, companyID, actor, categoryID uuid.UUID, name string) (catalog.Category, int, error) {
	var c catalog.Category
	version, err := s.menuChange(ctx, companyID, actor, func(q *sqlcgen.Queries) (string, error) {
		row, err := q.RenameCategory(ctx, sqlcgen.RenameCategoryParams{CompanyID: companyID, ID: categoryID, Name: name})
		if errors.Is(err, pgx.ErrNoRows) {
			return "", catalog.ErrNotFound
		}
		if err != nil {
			return "", nameConflict(err)
		}
		c = categoryOf(row.ID, row.Name, row.Sort, row.ArchivedAt)
		return "La sección ahora se llama «" + name + "»", nil
	})
	return c, version, err
}

// ReorderCategories pone las secciones vigentes en el orden de ids (PUT /v1/menu/categories/order). ids tiene que traer
// exactamente las secciones vigentes: si falta, sobra o se repite alguna, *catalog.FieldConflictError en /category_ids.
func (s *Store) ReorderCategories(ctx context.Context, companyID, actor uuid.UUID, ids []uuid.UUID) ([]catalog.Category, int, error) {
	var out []catalog.Category
	version, err := s.menuChange(ctx, companyID, actor, func(q *sqlcgen.Queries) (string, error) {
		current, err := q.ListAdminCategories(ctx, sqlcgen.ListAdminCategoriesParams{CompanyID: companyID})
		if err != nil {
			return "", err
		}
		want := map[uuid.UUID]bool{}
		for _, c := range current {
			want[c.ID] = true
		}
		seen := map[uuid.UUID]bool{}
		for _, id := range ids {
			if !want[id] || seen[id] {
				return "", &catalog.FieldConflictError{Pointer: "/category_ids", Code: catalog.Invalid}
			}
			seen[id] = true
		}
		if len(seen) != len(want) {
			return "", &catalog.FieldConflictError{Pointer: "/category_ids", Code: catalog.Invalid}
		}
		for i, id := range ids {
			if _, err := q.SetCategorySort(ctx, sqlcgen.SetCategorySortParams{CompanyID: companyID, ID: id, Sort: int32(i)}); err != nil {
				return "", err
			}
		}
		rows, err := q.ListAdminCategories(ctx, sqlcgen.ListAdminCategoriesParams{CompanyID: companyID})
		if err != nil {
			return "", err
		}
		for _, r := range rows {
			out = append(out, categoryOf(r.ID, r.Name, r.Sort, r.ArchivedAt))
		}
		return "Nuevo orden de las secciones", nil
	})
	return out, version, err
}

// SetCategoryArchived archiva una sección (archived = true) o la regresa al final del orden. Archivar una con productos
// sin archivar es catalog.ErrCategoryNotEmpty; si ya estaba así, catalog.ErrInvalidState; si no existe,
// catalog.ErrNotFound.
func (s *Store) SetCategoryArchived(ctx context.Context, companyID, actor, categoryID uuid.UUID, archived bool) (catalog.Category, int, error) {
	var c catalog.Category
	version, err := s.menuChange(ctx, companyID, actor, func(q *sqlcgen.Queries) (string, error) {
		exists, err := q.CategoryExists(ctx, sqlcgen.CategoryExistsParams{CompanyID: companyID, ID: categoryID})
		if err != nil {
			return "", err
		}
		if !exists {
			return "", catalog.ErrNotFound
		}
		if archived {
			n, err := q.CountActiveProductsInCategory(ctx, sqlcgen.CountActiveProductsInCategoryParams{CompanyID: companyID, CategoryID: categoryID})
			if err != nil {
				return "", err
			}
			if n > 0 {
				return "", catalog.ErrCategoryNotEmpty
			}
		}
		row, err := q.SetCategoryArchived(ctx, sqlcgen.SetCategoryArchivedParams{Archived: archived, CompanyID: companyID, ID: categoryID})
		if errors.Is(err, pgx.ErrNoRows) {
			return "", catalog.ErrInvalidState
		}
		if err != nil {
			return "", nameConflict(err)
		}
		c = categoryOf(row.ID, row.Name, row.Sort, row.ArchivedAt)
		if archived {
			return "Se archivó la sección «" + c.Name + "»", nil
		}
		return "Regresó la sección «" + c.Name + "»", nil
	})
	return c, version, err
}

// ---------------------------------------------------------------------------------------------------------------
// Versiones
// ---------------------------------------------------------------------------------------------------------------

// versionSummary arma el resumen de una versión; latest es la versión actual (no se puede restaurar).
func versionSummary(version int32, label pgtype.Text, format string, by *uuid.UUID, byName pgtype.Text, created pgtype.Timestamptz, latest int32) catalog.VersionSummary {
	v := catalog.VersionSummary{Version: int(version), Format: format, CreatedAt: created.Time.UTC(),
		Restorable: format == catalog.FormatMenuV1 && version != latest}
	if label.Valid {
		v.Label = &label.String
	}
	if by != nil {
		v.PublishedBy = &catalog.PersonRef{ID: *by, Name: byName.String}
	}
	return v
}

// ListMenuVersions devuelve el historial del menú, de la versión más nueva a la más vieja (GET /v1/menu/versions).
func (s *Store) ListMenuVersions(ctx context.Context, companyID uuid.UUID) ([]catalog.VersionSummary, error) {
	var out []catalog.VersionSummary
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListMenuVersions(ctx, companyID)
		if err != nil {
			return err
		}
		var latest int32
		if len(rows) > 0 {
			latest = rows[0].Version
		}
		for _, r := range rows {
			out = append(out, versionSummary(r.Version, r.Label, r.Format, r.PublishedBy, r.PublishedByName, r.CreatedAt, latest))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("store: leer el historial del menú: %w", err)
	}
	return out, nil
}

// GetMenuVersion devuelve una versión con su contenido (GET /v1/menu/versions/{version}); el documento es nil si es de
// la semilla (otro formato). catalog.ErrNotFound si no existe.
func (s *Store) GetMenuVersion(ctx context.Context, companyID uuid.UUID, version int) (catalog.VersionSummary, *catalog.MenuDocument, error) {
	var sum catalog.VersionSummary
	var doc *catalog.MenuDocument
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		r, err := q.GetMenuVersion(ctx, sqlcgen.GetMenuVersionParams{CompanyID: companyID, Version: int32(version)})
		if errors.Is(err, pgx.ErrNoRows) {
			return catalog.ErrNotFound
		}
		if err != nil {
			return err
		}
		latest, err := q.LatestMenuVersion(ctx, companyID)
		if err != nil {
			return err
		}
		sum = versionSummary(r.Version, r.Label, r.Format, r.PublishedBy, r.PublishedByName, r.CreatedAt, latest)
		if r.Format == catalog.FormatMenuV1 {
			doc = &catalog.MenuDocument{}
			if err := json.Unmarshal(r.Data, doc); err != nil {
				return fmt.Errorf("leer la versión %d: %w", version, err)
			}
		}
		return nil
	})
	if err != nil {
		return catalog.VersionSummary{}, nil, err
	}
	return sum, doc, nil
}

// RestoreMenuVersion deja el menú y los ajustes de las sucursales como en una versión (POST
// /v1/menu/versions/{version}/restore), con los mismos ids, y guarda una versión nueva: no reescribe la historia.
//
// Cómo funciona, dentro de una sola transacción con el candado del menú:
//  1. Lo vigente que la versión no tiene se archiva (productos y secciones), para liberar sus nombres.
//  2. Cada sección de la versión vuelve con su nombre y su posición; cada producto se guarda como un PUT sin If-Match
//     (catalog.PlanProductSave reactiva por id las piezas archivadas y las reglas desactivadas).
//  3. Los ajustes de cada sucursal abierta se reemplazan por los de la versión (una sucursal que ya cerró se salta).
//  4. El menú que resulta se valida completo; con un error, *catalog.InvalidMenuError y no queda nada.
//
// catalog.ErrNotRestorable si la versión es de la semilla o es la actual; catalog.ErrNotFound si no existe.
func (s *Store) RestoreMenuVersion(ctx context.Context, companyID, actor uuid.UUID, version int) (catalog.MenuChange, error) {
	var warnings []catalog.Problem
	newVersion, err := s.menuChange(ctx, companyID, actor, func(q *sqlcgen.Queries) (string, error) {
		row, err := q.GetMenuVersion(ctx, sqlcgen.GetMenuVersionParams{CompanyID: companyID, Version: int32(version)})
		if errors.Is(err, pgx.ErrNoRows) {
			return "", catalog.ErrNotFound
		}
		if err != nil {
			return "", err
		}
		latest, err := q.LatestMenuVersion(ctx, companyID)
		if err != nil {
			return "", err
		}
		if row.Format != catalog.FormatMenuV1 || row.Version == latest {
			return "", catalog.ErrNotRestorable
		}
		var doc catalog.MenuDocument
		if err := json.Unmarshal(row.Data, &doc); err != nil {
			return "", fmt.Errorf("leer la versión %d: %w", version, err)
		}

		// 1. Archivar lo vigente que la versión no tiene.
		inDoc := map[uuid.UUID]bool{}
		for _, p := range doc.Products {
			inDoc[p.ID] = true
		}
		for _, c := range doc.Categories {
			inDoc[c.ID] = true
		}
		current, err := loadAdminMenu(ctx, q, companyID, false)
		if err != nil {
			return "", err
		}
		for _, p := range current.Products {
			if !inDoc[p.ID] {
				if _, err := q.SetProductArchived(ctx, sqlcgen.SetProductArchivedParams{Archived: true, CompanyID: companyID, ID: p.ID}); err != nil {
					return "", err
				}
			}
		}
		for _, c := range current.Categories {
			if !inDoc[c.ID] {
				if _, err := q.SetCategoryArchived(ctx, sqlcgen.SetCategoryArchivedParams{Archived: true, CompanyID: companyID, ID: c.ID}); err != nil {
					return "", err
				}
			}
		}

		// 2. Secciones y productos de la versión.
		for _, c := range doc.Categories {
			if _, err := q.RestoreCategory(ctx, sqlcgen.RestoreCategoryParams{CompanyID: companyID, ID: c.ID, Name: c.Name, Sort: int32(c.Sort)}); err != nil {
				return "", nameConflict(err)
			}
		}
		for _, pd := range doc.Products {
			history, err := loadHistory(ctx, q, companyID, pd.ID)
			if err != nil {
				return "", err
			}
			if err := applyProductPlan(ctx, q, companyID, actor, false, true, catalog.PlanProductSave(history, pd.Product())); err != nil {
				return "", err
			}
		}

		// 3. Ajustes de las sucursales abiertas.
		open, err := q.ListOpenBranchIDs(ctx, companyID)
		if err != nil {
			return "", err
		}
		isOpen := map[uuid.UUID]bool{}
		for _, id := range open {
			isOpen[id] = true
			if err := q.ResetBranchProducts(ctx, sqlcgen.ResetBranchProductsParams{CompanyID: companyID, BranchID: id}); err != nil {
				return "", err
			}
			if err := q.ArchiveBranchOverrides(ctx, sqlcgen.ArchiveBranchOverridesParams{CompanyID: companyID, BranchID: id}); err != nil {
				return "", err
			}
		}
		for _, b := range doc.Branches {
			if !isOpen[b.BranchID] {
				continue // La sucursal cerró después de esa versión: no vende nada.
			}
			for _, bp := range b.Products {
				params := sqlcgen.SetBranchProductFullParams{CompanyID: companyID, BranchID: b.BranchID, ProductID: bp.ProductID,
					Enabled: bp.Enabled, StationID: bp.StationID, CreatedBy: idPtr(actor)}
				if bp.Sort != nil {
					params.Sort = pgtype.Int4{Int32: int32(*bp.Sort), Valid: true}
				}
				if err := q.SetBranchProductFull(ctx, params); err != nil {
					return "", err
				}
			}
			for _, o := range b.PriceOverrides {
				if err := q.SetBranchPriceOverride(ctx, sqlcgen.SetBranchPriceOverrideParams{CompanyID: companyID, BranchID: b.BranchID,
					RuleID: o.RuleID, PriceCents: o.PriceCents, CreatedBy: idPtr(actor)}); err != nil {
					return "", err
				}
			}
		}

		// 4. El menú que resulta, completo y con los ajustes de cada sucursal, tiene que pasar la validación.
		menu, err := loadMenu(ctx, q, companyID, uuid.Nil())
		if err != nil {
			return "", err
		}
		for _, id := range open {
			withBranch, err := loadMenu(ctx, q, companyID, id)
			if err != nil {
				return "", err
			}
			menu.Branches[id] = withBranch.Branches[id]
		}
		problems := menu.Validate()
		if catalog.HasErrors(problems) {
			return "", &catalog.InvalidMenuError{Problems: problems}
		}
		warnings = problems
		return "Restaurada de la versión " + strconv.Itoa(version), nil
	})
	if err != nil {
		return catalog.MenuChange{}, err
	}
	return catalog.MenuChange{Version: newVersion, Warnings: warnings}, nil
}
