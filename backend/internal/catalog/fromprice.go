package catalog

import (
	"errors" // errors.As, para saber si el producto está agotado.
	"uuid"   // Ids.
)

// FromPrice es el «precio desde» de un producto en una sucursal (ADR-0029): el precio de uno más bajo entre todas las
// combinaciones completas que se pueden pedir ese día, igual que fromPrice de price-calculator.mjs. Es lo que la web de
// pedidos muestra junto a cada producto («desde $150.00»), sin calcular precios en la pantalla.
//
// Devuelve:
//   - (precio, true, nil) si hay al menos una combinación con precio;
//   - (0, false, nil) si no hay ninguna que se pueda pedir: el producto está agotado, sus opciones agotadas no dejan
//     ninguna combinación con precio, o tiene más combinaciones de las que se revisan (MaxCombinations). El contrato
//     lo manda como null;
//   - un *Error si la petición no tiene sentido: UNKNOWN_PRODUCT, UNKNOWN_BRANCH o NOT_OFFERED (la sucursal no lo
//     vende o está inactivo). El menú público no llega a estos casos porque solo incluye lo que la sucursal vende.
//
// Cómo funciona: para cada presentación revisa la petición vacía como OfferedOptions (check, sin mínimo), que deja
// los grupos que aplican ya sin lo agotado. Después recorre todas las combinaciones completas (finishes de cada grupo,
// una por nivel de la recursión) y, en cada una con exactamente una regla, calcula el precio igual que Quote: la regla
// (o el precio de la sucursal) más los recargos de las opciones. Se queda con el más bajo de todas las presentaciones.
//
// Por qué recorrer y no tomar la regla más barata: una regla barata puede no poder cumplirse (sus opciones están
// agotadas, o pide una combinación que también cumple otra regla y entonces es ambigua) y los recargos de las
// opciones obligatorias suben el precio. Recorrer es lo único que da exactamente lo mismo que cotizar.
func (m Menu) FromPrice(branchID, productID uuid.UUID) (int64, bool, error) {
	p := m.product(productID)
	if p == nil {
		return 0, false, fail(ErrUnknownProduct, uuid.Nil(), uuid.Nil())
	}
	best, found := int64(0), false
	// El límite es para todo el producto (no por presentación): el menú público arma el «precio desde» de cada
	// producto en cada petición, y cada uno tiene que terminar rápido.
	budget := MaxCombinations
	for _, v := range p.Variants {
		r, err := check(m, QuoteRequest{ProductID: productID, BranchID: branchID, VariantID: v.ID}, false)
		if err != nil {
			var perr *Error
			if errors.As(err, &perr) && perr.Code == ErrProductUnavailable {
				return 0, false, nil // Agotado ese día: sin «precio desde».
			}
			return 0, false, err
		}
		cents, ok, err := cheapest(r, &budget)
		if errors.Is(err, ErrTooManyCombinations) {
			return 0, false, nil // No se pudieron revisar todas: mejor no mostrar un precio que podría ser falso.
		}
		if err != nil {
			return 0, false, err
		}
		if ok && (!found || cents < best) {
			best, found = cents, true
		}
	}
	return best, found, nil
}

// cheapest recorre las combinaciones completas de una presentación ya revisada (r) y devuelve el precio de uno más
// bajo entre las que tienen exactamente una regla. budget es un puntero para que todas las presentaciones descuenten
// del mismo límite.
func cheapest(r *resolved, budget *int) (int64, bool, error) {
	choices := make([][][]uuid.UUID, len(r.groups))
	for i, g := range r.groups {
		f, err := finishes(g, nil) // nil: nada elegido todavía, todas las formas de terminar el grupo.
		if err != nil {
			return 0, false, err
		}
		choices[i] = f
	}
	selection := make(map[uuid.UUID][]uuid.UUID, len(r.groups))
	best, found := int64(0), false

	// surcharge lleva la suma de los recargos de lo elegido en los niveles anteriores de la recursión.
	var walk func(i int, surcharge int64) error
	walk = func(i int, surcharge int64) error {
		if i == len(r.groups) {
			*budget--
			if *budget < 0 {
				return ErrTooManyCombinations
			}
			matching := matchingRules(r.product, r.variantID, selection)
			if len(matching) != 1 {
				return nil // Sin precio, o ambigua: no se puede pedir así.
			}
			base := matching[0].PriceCents
			if override, ok := r.branch.PriceOverrides[matching[0].ID]; ok {
				base = override // El precio propio de la sucursal, como en Quote.
			}
			if price := base + surcharge; !found || price < best {
				best, found = price, true
			}
			return nil
		}
		g := r.groups[i]
		for _, finish := range choices[i] {
			selection[g.ID] = finish
			var extra int64
			for _, id := range finish {
				o, _ := g.option(id) // Sale de las opciones del mismo grupo: existe.
				extra += o.PriceDeltaCents
			}
			if err := walk(i+1, surcharge+extra); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(0, 0); err != nil {
		return 0, false, err
	}
	return best, found, nil
}
