package store

import (
	"context" // Cancelación.
	"errors"  // errors.Is para pgx.ErrNoRows.
	"fmt"     // fmt.Errorf con %w.
	"uuid"    // Ids.

	"github.com/jackc/pgx/v5" // pgx.ErrNoRows.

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
	variants, err := q.ListMenuVariants(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}
	groups, err := q.ListMenuGroups(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}
	options, err := q.ListMenuOptions(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}
	groupVariants, err := q.ListMenuGroupVariants(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}
	rules, err := q.ListMenuRules(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}
	conditions, err := q.ListMenuConditions(ctx, companyID)
	if err != nil {
		return catalog.Menu{}, err
	}

	// Primero, los productos en orden; luego cada pieza se cuelga de su producto (o de su grupo, o de su regla) usando
	// mapas que dan la posición por id. Guardamos posiciones (índices) y no punteros: un puntero a un elemento de un
	// slice deja de servir si el slice crece con append.
	menu := catalog.Menu{Branches: map[uuid.UUID]catalog.BranchAdjustments{}}
	productAt := map[uuid.UUID]int{}
	for _, p := range products {
		productAt[p.ID] = len(menu.Products)
		menu.Products = append(menu.Products, catalog.Product{ID: p.ID, Name: p.Name, Active: p.Active})
	}
	for _, v := range variants {
		if i, ok := productAt[v.ProductID]; ok {
			menu.Products[i].Variants = append(menu.Products[i].Variants, catalog.Variant{ID: v.ID, Name: v.Name})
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
		adj := catalog.BranchAdjustments{DisabledProducts: map[uuid.UUID]bool{}, PriceOverrides: map[uuid.UUID]int64{}}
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
		menu.Branches[branchID] = adj
	}
	return menu, nil
}
