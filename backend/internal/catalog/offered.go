package catalog

import (
	"errors" // errors.New para el error de demasiadas combinaciones.
	"uuid"   // Ids.
)

// MaxCombinations es cuántas combinaciones completas se revisan como máximo al buscar qué opciones se ofrecen o al
// validar un menú. Un menú real tiene cientos (la tostiaguachile de El Machín: 15 combinaciones de mariscos × 3 sabores × 2 chips × 4 picores = 360); el límite existe para
// que un grupo enorme (por ejemplo, 20 opciones repetibles hasta 10 veces) no deje al servidor calculando.
const MaxCombinations = 200_000

// ErrTooManyCombinations se devuelve si un producto tiene más combinaciones que MaxCombinations. No es un error del
// cliente: el menú está armado de una forma que no se puede revisar completa (Validate lo reporta como aviso).
var ErrTooManyCombinations = errors.New("catalog: el producto tiene demasiadas combinaciones para revisarlas todas")

// Offered es la respuesta de OfferedOptions.
type Offered struct {
	// Options son, por grupo que aplica a la presentación, las opciones que se pueden elegir, en el orden del menú.
	Options map[uuid.UUID][]uuid.UUID
	// Complete dice si lo elegido hasta ahora (con las opciones por omisión) ya tiene precio.
	Complete bool
}

// OfferedOptions dice qué opciones se le ofrecen al cliente con una selección a medias: «solo se ofrece lo que tiene
// precio» (ADR-0022). Es la misma regla que offeredOptions de price-calculator.mjs:
//
//   - Una opción se ofrece si, al elegirla, todavía hay al menos UNA forma de completar el pedido con precio
//     (exactamente una regla coincide).
//   - «Al elegirla»: en un grupo de una sola respuesta (Max 1), elegir otra REEMPLAZA a la elegida; en uno de varias,
//     se AGREGA si cabe (si el grupo ya está lleno y no la tiene, no se ofrece); una ya elegida se ofrece si lo
//     elegido hasta ahora se puede completar.
//   - «Completar» = agregar respuestas a cualquier grupo hasta su máximo, o tomar la opción por omisión de un grupo
//     vacío.
//
// Revisa la petición como Quote (mismos códigos de error), salvo el mínimo de cada grupo y la cantidad.
func (m Menu) OfferedOptions(req QuoteRequest) (Offered, error) {
	r, err := check(m, req, false)
	if err != nil {
		return Offered{}, err
	}
	budget := MaxCombinations

	out := Offered{Options: make(map[uuid.UUID][]uuid.UUID, len(r.groups))}
	for _, g := range r.groups {
		chosen := r.asked[g.ID]
		// make con largo 0: una lista vacía (no nula), para que «ninguna opción» se distinga de «grupo sin revisar».
		offered := make([]uuid.UUID, 0, len(g.Options))
		for _, o := range g.Options {
			var next []uuid.UUID
			switch {
			case contains(chosen, o.ID) && !g.AllowRepeats:
				next = chosen
			case g.Max == 1:
				next = []uuid.UUID{o.ID}
			case len(chosen) < g.Max:
				next = append(append([]uuid.UUID(nil), chosen...), o.ID) // Copia: no tocar la lista del cliente.
			default:
				continue // El grupo está lleno y no tiene esta opción.
			}
			ok, err := completable(r, g.ID, next, &budget)
			if err != nil {
				return Offered{}, err
			}
			if ok {
				offered = append(offered, o.ID)
			}
		}
		out.Options[g.ID] = offered
	}

	// ¿Lo elegido hasta ahora ya tiene precio? Con las mismas reglas que Quote: mínimo y opción por omisión.
	selection := make(map[uuid.UUID][]uuid.UUID, len(r.groups))
	complete := true
	for _, g := range r.groups {
		chosen := effective(g, r.asked[g.ID])
		if len(chosen) < g.Min {
			complete = false
		}
		selection[g.ID] = chosen
	}
	out.Complete = complete && len(matchingRules(r.product, r.variantID, selection)) == 1
	return out, nil
}

// completable dice si la selección del cliente, con el grupo groupID cambiado a next, se puede completar hasta tener
// precio. Recorre las combinaciones con recursión (walk se llama a sí misma, un grupo por nivel) y se detiene en la
// primera que tiene precio. budget es un puntero para que todas las llamadas descuenten del mismo límite.
func completable(r *resolved, groupID uuid.UUID, next []uuid.UUID, budget *int) (bool, error) {
	choices := make([][][]uuid.UUID, len(r.groups))
	for i, g := range r.groups {
		chosen := r.asked[g.ID]
		if g.ID == groupID {
			chosen = next
		}
		f, err := finishes(g, chosen)
		if err != nil {
			return false, err
		}
		choices[i] = f
	}
	selection := make(map[uuid.UUID][]uuid.UUID, len(r.groups))

	// Declaramos walk antes de asignarla para que la función pueda llamarse a sí misma.
	var walk func(i int) (bool, error)
	walk = func(i int) (bool, error) {
		if i == len(r.groups) {
			*budget--
			if *budget < 0 {
				return false, ErrTooManyCombinations
			}
			return len(matchingRules(r.product, r.variantID, selection)) == 1, nil
		}
		for _, finish := range choices[i] {
			selection[r.groups[i].ID] = finish
			ok, err := walk(i + 1)
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	}
	return walk(0)
}

// finishes son las formas de terminar un grupo a partir de lo ya elegido, respetando su mínimo y su máximo: lo
// elegido más cero o más opciones, sin volver atrás en la lista (así no sale dos veces la misma combinación). Con
// AllowRepeats se puede volver a tomar la misma opción. Un grupo que se queda vacío toma su opción por omisión:
// «vacío» no es otra posibilidad.
//
// Si un solo grupo tiene más de MaxCombinations formas, se detiene y devuelve ErrTooManyCombinations: generarlas
// todas antes de contar ya sería demasiado trabajo (20 opciones repetibles hasta 10 veces son unos 20 millones).
//
// Ese límite cuenta RESULTADOS; para que también acote el trabajo, una rama se abandona en cuanto ya no puede llegar al
// mínimo. Sin eso, un grupo de 30 opciones donde hay que elegir las 30 da un solo resultado, pero obliga
// a recorrer 2³⁰ ramas: el servidor se quedaba calculando (revisión de la 1.3.3).
func finishes(g OptionGroup, chosen []uuid.UUID) ([][]uuid.UUID, error) {
	if g.Min > g.Max {
		return nil, nil // Grupo mal armado (Validate lo reporta): ninguna cantidad de respuestas sirve.
	}
	// pool son las opciones que todavía se pueden agregar. Sin repetir, se quitan una sola vez las que ya eligió el
	// cliente; como el recorrido solo avanza, ninguna otra puede salir dos veces.
	pool := make([]uuid.UUID, 0, len(g.Options))
	for _, o := range g.Options {
		if g.AllowRepeats || !contains(chosen, o.ID) {
			pool = append(pool, o.ID)
		}
	}
	var out [][]uuid.UUID
	tooMany := false
	var extend func(start int, current []uuid.UUID)
	extend = func(start int, current []uuid.UUID) {
		// Con lo que queda en pool ya no se llega al mínimo: esta rama no da ningún resultado. (Con AllowRepeats basta
		// que quede una opción, porque se puede repetir, y siempre queda.)
		if tooMany || (!g.AllowRepeats && len(current)+len(pool)-start < g.Min) {
			return
		}
		if len(current) >= g.Min {
			if len(out) == MaxCombinations {
				tooMany = true
				return
			}
			out = append(out, current)
		}
		if len(current) >= g.Max {
			return
		}
		for i := start; i < len(pool); i++ {
			nextStart := i + 1
			if g.AllowRepeats {
				nextStart = i
			}
			// Copia de current más la opción nueva: cada rama de la recursión tiene su propia lista.
			extend(nextStart, append(append([]uuid.UUID(nil), current...), pool[i]))
		}
	}
	extend(0, chosen)
	if tooMany {
		return nil, ErrTooManyCombinations
	}
	if len(chosen) == 0 && g.DefaultOptionID != uuid.Nil() {
		kept := out[:0]
		for _, f := range out {
			if len(f) > 0 {
				kept = append(kept, f)
			}
		}
		return append(kept, []uuid.UUID{g.DefaultOptionID}), nil
	}
	return out, nil
}

// SoldOut dice si un producto está agotado en la sucursal el día con que se cargó el menú (P-058, CU-011): si el
// producto mismo está agotado, o si sus opciones agotadas no dejan ninguna combinación con precio en ninguna de sus
// presentaciones («una opción agotada que deja un producto sin combinaciones con precio deja agotado el producto»).
//
// Cómo funciona: para cada presentación revisa la petición vacía como OfferedOptions (check, sin mínimo) y busca una
// combinación completa con precio (completable), ya sin lo agotado. Basta una para que el producto se pueda pedir.
//
// Un producto que no existe, que la sucursal no vende o inactivo no está «agotado» (es otra cosa: el menú público ni
// lo muestra), así que da false. Si un producto tiene demasiadas combinaciones para revisarlas (ErrTooManyCombinations),
// también da false: mejor mostrarlo y que la cotización decida, que esconder algo que sí se vende.
func (m Menu) SoldOut(branchID, productID uuid.UUID) bool {
	p := m.product(productID)
	if p == nil {
		return false
	}
	budget := MaxCombinations
	for _, v := range p.Variants {
		r, err := check(m, QuoteRequest{ProductID: productID, BranchID: branchID, VariantID: v.ID}, false)
		if err != nil {
			// errors.As busca en la cadena de errores uno del tipo *Error y lo pone en perr.
			var perr *Error
			if errors.As(err, &perr) && perr.Code == ErrProductUnavailable {
				return true // El producto completo está agotado.
			}
			return false // No se vende aquí por otra razón: no es «agotado».
		}
		// uuid.Nil() como grupo: no se cambia ninguno, se completa la selección vacía tal cual.
		ok, err := completable(r, uuid.Nil(), nil, &budget)
		if err != nil || ok {
			return false
		}
	}
	return true
}
