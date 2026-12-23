package catalog

import (
	"cmp"    // cmp.Compare para ordenar.
	"slices" // slices.SortStableFunc.
	"uuid"   // Ids.
)

// BranchCategory es una sección del menú de una sucursal, con sus productos a la venta.
type BranchCategory struct {
	Category
	Products []BranchProduct
}

// BranchProduct es un producto a la venta en una sucursal: el producto con los precios de la sucursal ya puestos en
// sus reglas, si está agotado ese día y cuáles de sus opciones lo están.
type BranchProduct struct {
	Product
	// SoldOut: el producto está agotado, o sus opciones agotadas no dejan ninguna combinación con precio (SoldOut).
	SoldOut bool
	// SoldOutOptions son sus opciones agotadas ese día.
	SoldOutOptions map[uuid.UUID]bool
}

// ForBranch arma el menú de una sucursal como lo ve el cliente (GET /v1/branches/{branch_id}/menu): solo los productos
// activos que la sucursal vende, agrupados por sección en el orden del menú (con el orden propio de la sucursal, si lo
// tiene), las reglas con el precio de la sucursal y lo agotado del día con que se cargó el menú. Las secciones sin
// ningún producto a la venta no aparecen. Una sucursal que no está en el menú da una lista vacía.
//
// Por qué aquí y no en httpapi: qué se vende y a qué precio es regla de negocio (ADR-0004). httpapi solo lo convierte
// a JSON.
func (m Menu) ForBranch(branchID uuid.UUID) []BranchCategory {
	adj, ok := m.Branches[branchID]
	if !ok {
		return nil
	}
	byCategory := map[uuid.UUID][]BranchProduct{}
	position := map[uuid.UUID]int{} // La posición de cada producto en el menú de la empresa.
	for i, p := range m.Products {
		position[p.ID] = i
		if !p.Active || adj.DisabledProducts[p.ID] {
			continue
		}
		bp := BranchProduct{Product: p, SoldOut: m.SoldOut(branchID, p.ID), SoldOutOptions: map[uuid.UUID]bool{}}
		// Las reglas con el precio de la sucursal: una copia, para no cambiar el menú (que se comparte).
		bp.Rules = slices.Clone(p.Rules)
		for j, r := range bp.Rules {
			if price, ok := adj.PriceOverrides[r.ID]; ok {
				bp.Rules[j].PriceCents = price
			}
		}
		for _, g := range p.Groups {
			for _, o := range g.Options {
				if adj.SoldOutOptions[o.ID] {
					bp.SoldOutOptions[o.ID] = true
				}
			}
		}
		byCategory[p.CategoryID] = append(byCategory[p.CategoryID], bp)
	}
	var out []BranchCategory
	for _, c := range m.Categories {
		products := byCategory[c.ID]
		if len(products) == 0 {
			continue
		}
		// La posición de un producto en su sección es la propia de la sucursal si la tiene; si no, la de la empresa. Si
		// dos empatan, quedan en el orden del menú de la empresa.
		at := func(p BranchProduct) int {
			if s, ok := adj.ProductSort[p.ID]; ok {
				return s
			}
			return p.Sort
		}
		slices.SortFunc(products, func(a, b BranchProduct) int {
			// cmp.Or devuelve el primer valor que no es cero: si la posición empata, decide el orden del menú.
			return cmp.Or(cmp.Compare(at(a), at(b)), cmp.Compare(position[a.ID], position[b.ID]))
		})
		out = append(out, BranchCategory{Category: c, Products: products})
	}
	return out
}
