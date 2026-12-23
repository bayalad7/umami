package store

import (
	"context" // Cancelación.
	"errors"  // errors.Is para pgx.ErrNoRows.
	"fmt"     // fmt.Errorf con %w.
	"time"    // El día de entrega y la hora de inicio del día.
	"uuid"    // Ids.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgtype" // El día de entrega como date de PostgreSQL.

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Esta línea no hace nada al correr: le pide al compilador que revise que *Store cumple la interfaz
// catalog.MenuSource. Si alguien cambia la firma de LoadMenu, el error aparece aquí y no en otro lado.
var _ catalog.MenuSource = (*Store)(nil)

// LoadMenu lee el menú vigente de la empresa y los ajustes de la sucursal, y lo arma como un catalog.Menu.
//
// Cómo funciona: en una sola transacción de la empresa (InCompany) lee cada tabla del catálogo con una consulta (no
// una por producto) y las une en memoria con mapas por id. Deja fuera lo archivado y las reglas inactivas.
//
// Por qué una consulta por tabla: un menú de 16 productos con 77 reglas serían cientos de consultas si se leyera
// producto por producto; así son nueve, sin importar el tamaño del menú.
func (s *Store) LoadMenu(ctx context.Context, companyID, branchID uuid.UUID) (catalog.Menu, error) {
	var menu catalog.Menu
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		menu, err = loadMenu(ctx, q, companyID, branchID)
		return err
	})
	if err != nil {
		return catalog.Menu{}, fmt.Errorf("store: no se pudo cargar el menú: %w", err)
	}
	return menu, nil
}

// loadMenu hace la lectura dentro de la transacción de InCompany.
func loadMenu(ctx context.Context, q *sqlcgen.Queries, companyID, branchID uuid.UUID) (catalog.Menu, error) {
	products, err := q.ListMenuProducts(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}
	// Primero, los productos en orden; luego cada pieza se cuelga de su producto (o de su grupo, o de su regla) usando
	// mapas que dan la posición por id. Guardamos posiciones (índices) y no punteros: un puntero a un elemento de un
	// slice deja de servir si el slice crece con append.
	menu := catalog.Menu{Branches: map[uuid.UUID]catalog.BranchAdjustments{}}
	categories, err := q.ListMenuCategories(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}
	for _, c := range categories {
		menu.Categories = append(menu.Categories, catalog.Category{ID: c.ID, Name: c.Name})
	}
	version, err := q.LatestMenuVersion(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}
	menu.Version = int(version)
	productAt := map[uuid.UUID]int{}
	for _, p := range products {
		productAt[p.ID] = len(menu.Products)
		// .String de un pgtype.Text nulo es "": el producto sin descripción ni foto los deja vacíos.
		menu.Products = append(menu.Products, catalog.Product{ID: p.ID, Name: p.Name, Active: p.Active,
			CategoryID: p.CategoryID, Description: p.Description.String, ImageURL: p.ImageUrl.String, Sort: int(p.Sort)})
	}
	if err := attachPieces(ctx, q, companyID, &menu, productAt); err != nil {
		return catalog.Menu{}, err
	}

	// Ajustes de la sucursal, si es de esta empresa y sigue abierta. GetBranch filtra por empresa (y RLS también): una
	// sucursal de otra empresa da pgx.ErrNoRows y se queda fuera de Branches. Una sucursal archivada (cerrada) también
	// se queda fuera: Quote da UNKNOWN_BRANCH y una dirección vieja de esa sucursal ya no acepta pedidos.
	if branchID != uuid.Nil() {
		branch, err := q.GetBranch(ctx, sqlcgen.GetBranchParams{CompanyID: companyID, ID: branchID})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return menu, nil
		case err != nil:
			return catalog.Menu{}, err
		case branch.ArchivedAt.Valid:
			return menu, nil
		}
		adj := catalog.BranchAdjustments{DisabledProducts: map[uuid.UUID]bool{}, PriceOverrides: map[uuid.UUID]int64{},
			ProductSort: map[uuid.UUID]int{}}
		disabled, err := q.ListBranchDisabledProducts(ctx, sqlcgen.ListBranchDisabledProductsParams{CompanyID: companyID, BranchID: branchID})
		if err != nil {
			return catalog.Menu{}, err
		}
		for _, id := range disabled {
			adj.DisabledProducts[id] = true
		}
		overrides, err := q.ListBranchPriceOverrides(ctx, sqlcgen.ListBranchPriceOverridesParams{CompanyID: companyID, BranchID: branchID})
		if err != nil {
			return catalog.Menu{}, err
		}
		for _, o := range overrides {
			adj.PriceOverrides[o.RuleID] = o.PriceCents
		}
		sorts, err := q.ListBranchProductSorts(ctx, sqlcgen.ListBranchProductSortsParams{CompanyID: companyID, BranchID: branchID})
		if err != nil {
			return catalog.Menu{}, err
		}
		for _, s := range sorts {
			adj.ProductSort[s.ProductID] = int(s.Sort.Int32)
		}
		menu.Branches[branchID] = adj
	}
	return menu, nil
}

// LoadMenuOn es LoadMenu con lo agotado en la sucursal el día de entrega day (P-058, CU-011): los bloqueos vigentes que
// cubren ese día quedan en Menu.Branches[branchID] (SoldOutProducts y SoldOutOptions). Lo usan el menú público y la
// cotización. Si la sucursal no es de la empresa o está cerrada, el menú no la trae, igual que LoadMenu.
func (s *Store) LoadMenuOn(ctx context.Context, companyID, branchID uuid.UUID, day time.Time) (catalog.Menu, error) {
	var menu catalog.Menu
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		menu, err = loadMenu(ctx, q, companyID, branchID)
		if err != nil {
			return err
		}
		adj, ok := menu.Branches[branchID]
		if !ok {
			return nil
		}
		blocks, err := q.ListAvailabilityBlocksOn(ctx, sqlcgen.ListAvailabilityBlocksOnParams{
			CompanyID: companyID, BranchID: branchID, Day: pgtype.Date{Time: day, Valid: true}})
		if err != nil {
			return err
		}
		adj.SoldOutProducts, adj.SoldOutOptions = map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
		for _, b := range blocks {
			// Un bloqueo trae uno de los dos (CHECK de la tabla): un producto o una opción.
			if b.ProductID != nil {
				adj.SoldOutProducts[*b.ProductID] = true
			}
			if b.OptionID != nil {
				adj.SoldOutOptions[*b.OptionID] = true
			}
		}
		menu.Branches[branchID] = adj
		return nil
	})
	if err != nil {
		return catalog.Menu{}, fmt.Errorf("store: no se pudo cargar el menú del día: %w", err)
	}
	return menu, nil
}

// FindOpenBranch busca una sucursal abierta sin saber de qué empresa es: para las rutas públicas del menú, que no
// tienen sesión. Primero pregunta su empresa con la única función que lo permite (open_branch_company) y después lee
// la sucursal dentro de esa empresa, con RLS. Devuelve catalog.ErrBranchNotFound si no existe o está cerrada.
func (s *Store) FindOpenBranch(ctx context.Context, branchID uuid.UUID) (catalog.Branch, error) {
	var companyID uuid.UUID
	err := s.Global(func(q *sqlcgen.Queries) error {
		var err error
		companyID, err = q.OpenBranchCompany(ctx, branchID)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.Branch{}, catalog.ErrBranchNotFound
	}
	if err != nil {
		return catalog.Branch{}, fmt.Errorf("store: buscar la sucursal: %w", err)
	}
	var b catalog.Branch
	err = s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		row, err := q.GetBranch(ctx, sqlcgen.GetBranchParams{CompanyID: companyID, ID: branchID})
		if err != nil {
			return err
		}
		// business_day_starts_at es un time de PostgreSQL: microsegundos desde la medianoche.
		b = catalog.Branch{ID: row.ID, CompanyID: row.CompanyID, Currency: row.Currency, Timezone: row.Timezone,
			DayStart: time.Duration(row.BusinessDayStartsAt.Microseconds) * time.Microsecond}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.Branch{}, catalog.ErrBranchNotFound // Se cerró entre las dos consultas.
	}
	if err != nil {
		return catalog.Branch{}, fmt.Errorf("store: leer la sucursal: %w", err)
	}
	return b, nil
}

// ListTaxProfiles devuelve los perfiles de impuestos vigentes de la empresa, con sus impuestos en orden de cálculo.
func (s *Store) ListTaxProfiles(ctx context.Context, companyID uuid.UUID) ([]catalog.TaxProfile, error) {
	var out []catalog.TaxProfile
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		profiles, err := q.ListTaxProfiles(ctx, companyID)
		if err != nil {
			return err
		}
		lines, err := q.ListTaxProfileLines(ctx, companyID)
		if err != nil {
			return err
		}
		at := map[uuid.UUID]int{}
		for _, p := range profiles {
			at[p.ID] = len(out)
			out = append(out, catalog.TaxProfile{ID: p.ID, Name: p.Name, ObjectCode: p.TaxObjectCode, IncludedInPrice: p.IncludedInPrice})
		}
		for _, l := range lines {
			i, ok := at[l.ProfileID]
			if !ok {
				continue // Línea de un perfil archivado.
			}
			line := catalog.TaxLine{TaxCode: l.TaxCode, FactorType: catalog.FactorType(l.FactorType), RateMicros: l.RateMicros.Int64}
			if l.TaxRateID.Valid {
				line.RateID = l.TaxRateID.Int32
			}
			out[i].Lines = append(out[i].Lines, line)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("store: no se pudieron leer los perfiles de impuestos: %w", err)
	}
	return out, nil
}

// attachPieces lee las piezas vigentes de todos los productos de la empresa (presentaciones, grupos, opciones, a qué
// presentaciones aplica cada grupo, reglas activas y sus condiciones) y las cuelga de los productos de menu que están
// en productAt (id → posición). Las piezas de otros productos se ignoran. Lo usan loadMenu y loadAdminMenu.
func attachPieces(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID, menu *catalog.Menu, productAt map[uuid.UUID]int) error {
	variants, err := q.ListMenuVariants(ctx, companyID)
	if err != nil {
		return err
	}
	groups, err := q.ListMenuGroups(ctx, companyID)
	if err != nil {
		return err
	}
	options, err := q.ListMenuOptions(ctx, companyID)
	if err != nil {
		return err
	}
	groupVariants, err := q.ListMenuGroupVariants(ctx, companyID)
	if err != nil {
		return err
	}
	rules, err := q.ListMenuRules(ctx, companyID)
	if err != nil {
		return err
	}
	conditions, err := q.ListMenuConditions(ctx, companyID)
	if err != nil {
		return err
	}

	for _, v := range variants {
		if i, ok := productAt[v.ProductID]; ok {
			menu.Products[i].Variants = append(menu.Products[i].Variants, catalog.Variant{ID: v.ID, Name: v.Name, Unit: v.Unit})
		}
	}
	type at struct{ product, group int } // La posición de un grupo: su producto y su lugar en el producto.
	groupAt := map[uuid.UUID]at{}
	for _, g := range groups {
		i, ok := productAt[g.ProductID]
		if !ok {
			continue // Producto archivado: su grupo no se usa.
		}
		og := catalog.OptionGroup{ID: g.ID, Name: g.Name, Min: int(g.Min), Max: int(g.Max), AllowRepeats: g.AllowRepeats}
		if g.DefaultOptionID != nil {
			og.DefaultOptionID = *g.DefaultOptionID
		}
		groupAt[g.ID] = at{i, len(menu.Products[i].Groups)}
		menu.Products[i].Groups = append(menu.Products[i].Groups, og)
	}
	for _, o := range options {
		if pos, ok := groupAt[o.GroupID]; ok {
			g := &menu.Products[pos.product].Groups[pos.group]
			g.Options = append(g.Options, catalog.Option{ID: o.ID, Name: o.Name, PriceDeltaCents: o.PriceDeltaCents})
		}
	}
	// Una opción por omisión que ya no está vigente (se archivó la opción) no se usa: el grupo se queda sin opción
	// por omisión y el cliente tiene que elegir. Si no, Quote cobraría una opción que ya no existe.
	for i := range menu.Products {
		for j := range menu.Products[i].Groups {
			g := &menu.Products[i].Groups[j]
			if g.DefaultOptionID == uuid.Nil() {
				continue
			}
			vigente := false
			for _, o := range g.Options {
				if o.ID == g.DefaultOptionID {
					vigente = true
					break
				}
			}
			if !vigente {
				g.DefaultOptionID = uuid.Nil()
			}
		}
	}
	for _, gv := range groupVariants {
		if pos, ok := groupAt[gv.GroupID]; ok {
			g := &menu.Products[pos.product].Groups[pos.group]
			g.AppliesTo = append(g.AppliesTo, gv.VariantID)
		}
	}
	ruleAt := map[uuid.UUID]at{} // Aquí «group» es el lugar de la regla en el producto.
	for _, r := range rules {
		i, ok := productAt[r.ProductID]
		if !ok {
			continue
		}
		pr := catalog.PriceRule{ID: r.ID, PriceCents: r.PriceCents}
		if r.VariantID != nil {
			pr.VariantID = *r.VariantID
		}
		ruleAt[r.ID] = at{i, len(menu.Products[i].Rules)}
		menu.Products[i].Rules = append(menu.Products[i].Rules, pr)
	}
	for _, c := range conditions {
		pos, ok := ruleAt[c.RuleID]
		if !ok {
			continue
		}
		cond := catalog.Condition{Kind: catalog.ConditionKind(c.Kind), GroupID: c.GroupID, N: int(c.N.Int32)}
		if c.OptionID != nil {
			cond.OptionID = *c.OptionID
		}
		r := &menu.Products[pos.product].Rules[pos.group]
		r.Conditions = append(r.Conditions, cond)
	}

	return nil
}
