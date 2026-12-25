package catalog

import (
	"encoding/json" // json.Number: la cantidad tal como llega en el JSON de una petición.
	"strconv"       // strconv.Atoi: convertir esa cantidad a entero.
	"uuid"          // Ids.
)

// MaxQuantity es la cantidad máxima de un artículo en un pedido (MAX_QUANTITY en price-calculator.mjs). Más que
// eso es un error de captura o un abuso. Con el tope, el total (precio × cantidad) cabe siempre en un int64: el precio
// más caro imaginable, un millón de pesos (10⁸ centavos), por 999 da menos de 10¹¹.
const MaxQuantity = 999

// QuoteRequest es lo que se pide cotizar: un producto, en una presentación y sucursal, con sus respuestas y cuántos.
type QuoteRequest struct {
	ProductID uuid.UUID
	// BranchID es la sucursal (para sus ajustes); uuid.Nil() = el menú de la empresa sin ajustes.
	BranchID uuid.UUID
	// VariantID es la presentación; uuid.Nil() = la única que tenga el producto (si tiene varias, es un error).
	VariantID uuid.UUID
	// Selections son las respuestas por grupo: id del grupo → ids de las opciones elegidas (pueden repetirse si el
	// grupo lo permite). Un grupo sin entrada (o con la lista vacía) toma su opción por omisión, si la tiene.
	Selections map[uuid.UUID][]uuid.UUID
	// Quantity es cuántos: de 1 a MaxQuantity.
	Quantity int
}

// Quote es el precio de un artículo.
type Quote struct {
	// UnitPriceCents es el precio de uno: el de la regla (o el de la sucursal) más los recargos de las opciones.
	UnitPriceCents int64
	// LineTotalCents es UnitPriceCents por la cantidad.
	LineTotalCents int64
	// RuleID es la regla con la que se calculó; el artículo del pedido la guarda.
	RuleID uuid.UUID
}

// Line es un artículo ya cotizado con lo que hay que copiar en la orden: los nombres que vio el cliente y las opciones
// que lleva, también las que se ponen solas (la opción por omisión de un grupo).
type Line struct {
	Quote
	ProductID, VariantID     uuid.UUID
	ProductName, VariantName string
	Quantity                 int
	// Options van en el orden del menú: el de las preguntas y, en cada una, el de las respuestas.
	Options []ChosenOption
}

// ChosenOption es una opción de un artículo y cuántas veces se eligió (más de una solo si el grupo permite repetir).
type ChosenOption struct {
	GroupID, OptionID     uuid.UUID
	GroupName, OptionName string
	Quantity              int
	// PriceDeltaCents es el recargo de una vez; ya está sumado en Quote.UnitPriceCents.
	PriceDeltaCents int64
}

// resolved es lo que queda de una petición después de revisarla: el producto, la presentación y la selección
// efectiva de cada grupo que aplica (con la opción por omisión ya puesta).
type resolved struct {
	product   *Product
	branch    BranchAdjustments
	hasBranch bool
	variantID uuid.UUID
	// groups son los grupos que aplican a la presentación, en orden.
	groups []OptionGroup
	// asked son las opciones que mandó el cliente por grupo (sin la opción por omisión).
	asked map[uuid.UUID][]uuid.UUID
}

// check revisa la petición en el mismo orden que la calculadora de referencia (price-calculator.mjs) y devuelve el
// primer error que encuentra. Con complete en false (OfferedOptions) no exige el mínimo de cada grupo, porque la
// selección puede estar a medias, ni revisa la cantidad.
func check(menu Menu, req QuoteRequest, complete bool) (*resolved, error) {
	product := menu.product(req.ProductID)
	if product == nil {
		return nil, fail(ErrUnknownProduct, uuid.Nil(), uuid.Nil())
	}
	r := &resolved{product: product, asked: req.Selections}

	// Sucursal: puede no vender el producto. Un producto inactivo tampoco se vende en ninguna.
	if req.BranchID != uuid.Nil() {
		b, ok := menu.Branches[req.BranchID]
		if !ok {
			return nil, fail(ErrUnknownBranch, uuid.Nil(), uuid.Nil())
		}
		r.branch, r.hasBranch = b, true
		if b.DisabledProducts[product.ID] {
			return nil, fail(ErrNotOffered, uuid.Nil(), uuid.Nil())
		}
	}
	if !product.Active {
		return nil, fail(ErrNotOffered, uuid.Nil(), uuid.Nil())
	}
	// Agotado ese día en la sucursal (P-058): después de «no se vende» y antes de la cantidad, como la referencia.
	// Leer un mapa nil en Go no falla: devuelve el valor cero (false), así que una sucursal sin agotados pasa.
	if r.branch.SoldOutProducts[product.ID] {
		return nil, fail(ErrProductUnavailable, uuid.Nil(), uuid.Nil())
	}

	if complete && (req.Quantity < 1 || req.Quantity > MaxQuantity) {
		return nil, fail(ErrInvalidQuantity, uuid.Nil(), uuid.Nil())
	}

	// Presentación: si el producto tiene una sola, se toma sola.
	r.variantID = req.VariantID
	if r.variantID == uuid.Nil() && len(product.Variants) == 1 {
		r.variantID = product.Variants[0].ID
	}
	if r.variantID == uuid.Nil() {
		return nil, fail(ErrMissingVariant, uuid.Nil(), uuid.Nil())
	}
	if !hasVariant(product, r.variantID) {
		return nil, fail(ErrUnknownVariant, uuid.Nil(), uuid.Nil())
	}

	// Grupos que el producto no tiene. Recorremos el mapa: si hubiera varios desconocidos, se reporta uno de ellos
	// (Go no define el orden de un mapa); el código es el mismo.
	for groupID := range req.Selections {
		if !hasGroup(product, groupID) {
			return nil, fail(ErrUnknownGroup, groupID, uuid.Nil())
		}
	}

	for _, g := range product.Groups {
		asked := req.Selections[g.ID]
		if !g.appliesTo(r.variantID) {
			if len(asked) > 0 {
				return nil, fail(ErrOptionNotApplicable, g.ID, uuid.Nil())
			}
			continue // El grupo no existe para esta presentación: ni se pide ni se valida.
		}
		for _, o := range asked {
			if _, ok := g.option(o); !ok {
				return nil, fail(ErrUnknownOption, g.ID, o)
			}
		}
		if !g.AllowRepeats && hasDuplicates(asked) {
			return nil, fail(ErrDuplicateOption, g.ID, uuid.Nil())
		}
		for _, o := range asked {
			if r.branch.SoldOutOptions[o] {
				return nil, fail(ErrProductUnavailable, g.ID, o)
			}
		}
		// De aquí en adelante, el grupo sin lo agotado: no se ofrece, no sirve para completar y una opción por omisión
		// agotada no se pone sola (así el mínimo se revisa con lo que de verdad se puede servir).
		g = available(g, r.branch.SoldOutOptions)
		if complete && len(effective(g, asked)) < g.Min {
			return nil, fail(ErrMissingRequiredOption, g.ID, uuid.Nil())
		}
		if len(asked) > g.Max {
			return nil, fail(ErrTooManyOptions, g.ID, uuid.Nil())
		}
		r.groups = append(r.groups, g)
	}
	return r, nil
}

// Quote calcula el precio de un artículo (ADR-0022).
//
// Cómo funciona, en el orden de la calculadora de referencia (el primer error es el que se devuelve):
// producto → sucursal → cantidad → presentación → respuestas (grupos conocidos, que apliquen a la presentación,
// opciones conocidas, sin repetir si el grupo no lo permite, mínimo y máximo) → regla de precio (exactamente UNA
// debe coincidir) → precio = regla (o el de la sucursal) + recargos de las opciones, por la cantidad.
//
// Devuelve un *Error con su ErrorCode si algo no cuadra.
func (m Menu) Quote(req QuoteRequest) (Quote, error) {
	line, err := m.QuoteLine(req)
	return line.Quote, err
}

// QuoteLine es Quote con el artículo completo, para copiarlo en una orden. Es el único cálculo de precio de Umami: la
// cotización y la orden pasan por aquí, así que no pueden dar precios distintos.
func (m Menu) QuoteLine(req QuoteRequest) (Line, error) {
	r, err := check(m, req, true)
	if err != nil {
		return Line{}, err
	}

	line := Line{ProductID: r.product.ID, ProductName: r.product.Name, VariantID: r.variantID, Quantity: req.Quantity}
	for _, v := range r.product.Variants {
		if v.ID == r.variantID {
			line.VariantName = v.Name
		}
	}
	selection := make(map[uuid.UUID][]uuid.UUID, len(r.groups))
	var surcharge int64
	for _, g := range r.groups {
		chosen := effective(g, r.asked[g.ID])
		selection[g.ID] = chosen
		for _, id := range chosen {
			o, _ := g.option(id) // Ya revisado en check: existe.
			surcharge += o.PriceDeltaCents
		}
		// Las mismas opciones, juntas y en el orden del menú: «pastor, pastor, bistec» son 2 de pastor y 1 de bistec.
		for _, o := range g.Options {
			n := 0
			for _, id := range chosen {
				if id == o.ID {
					n++
				}
			}
			if n > 0 {
				line.Options = append(line.Options, ChosenOption{GroupID: g.ID, GroupName: g.Name, OptionID: o.ID,
					OptionName: o.Name, Quantity: n, PriceDeltaCents: o.PriceDeltaCents})
			}
		}
	}

	matching := matchingRules(r.product, r.variantID, selection)
	switch len(matching) {
	case 0:
		return Line{}, fail(ErrNotOffered, uuid.Nil(), uuid.Nil())
	case 1:
		// Sigue abajo.
	default:
		ids := make([]uuid.UUID, len(matching))
		for i, rule := range matching {
			ids[i] = rule.ID
		}
		return Line{}, &Error{Code: ErrAmbiguousRules, RuleIDs: ids}
	}

	rule := matching[0]
	base := rule.PriceCents
	if r.hasBranch {
		// Leer un mapa con dos valores: el precio y si la llave existía.
		if override, ok := r.branch.PriceOverrides[rule.ID]; ok {
			base = override
		}
	}
	unit := base + surcharge
	line.Quote = Quote{UnitPriceCents: unit, LineTotalCents: unit * int64(req.Quantity), RuleID: rule.ID}
	return line, nil
}

// QuantityFromJSON convierte la cantidad tal como llega en el JSON de una petición en un entero de Quote. Una
// fracción («1.5»), un texto o más de MaxQuantity no son una cantidad válida: INVALID_QUANTITY. En Go, QuoteRequest.Quantity ya es un entero,
// así que la fracción se rechaza aquí, al leer la petición (la API lo usa desde la sesión 1.3).
func QuantityFromJSON(n json.Number) (int, error) {
	q, err := strconv.Atoi(n.String())
	if err != nil || q < 1 || q > MaxQuantity {
		return 0, fail(ErrInvalidQuantity, uuid.Nil(), uuid.Nil())
	}
	return q, nil
}

// available devuelve el grupo sin sus opciones agotadas. Si no hay nada agotado devuelve el mismo grupo; si no, una
// copia con su propia lista de opciones (no toca el menú, que se comparte entre peticiones) y, si la opción por omisión
// está agotada, sin opción por omisión.
func available(g OptionGroup, soldOut map[uuid.UUID]bool) OptionGroup {
	if len(soldOut) == 0 {
		return g
	}
	kept := make([]Option, 0, len(g.Options))
	for _, o := range g.Options {
		if !soldOut[o.ID] {
			kept = append(kept, o)
		}
	}
	g.Options = kept // g es una copia (Go pasa los structs por valor): el grupo del menú no cambia.
	if soldOut[g.DefaultOptionID] {
		g.DefaultOptionID = uuid.Nil()
	}
	return g
}

// effective es la selección efectiva de un grupo: lo que eligió el cliente o, si no eligió nada, la opción por omisión.
func effective(g OptionGroup, asked []uuid.UUID) []uuid.UUID {
	if len(asked) == 0 && g.DefaultOptionID != uuid.Nil() {
		return []uuid.UUID{g.DefaultOptionID}
	}
	return asked
}

// matchingRules son las reglas de la presentación cuyas condiciones se cumplen todas con la selección.
func matchingRules(p *Product, variantID uuid.UUID, selection map[uuid.UUID][]uuid.UUID) []PriceRule {
	var out []PriceRule
	for _, rule := range p.Rules {
		if rule.VariantID != uuid.Nil() && rule.VariantID != variantID {
			continue
		}
		if holdsAll(rule.Conditions, selection) {
			out = append(out, rule)
		}
	}
	return out
}

// holdsAll dice si se cumplen todas las condiciones. Sin condiciones, se cumplen (una regla sin condiciones
// coincide siempre).
func holdsAll(conditions []Condition, selection map[uuid.UUID][]uuid.UUID) bool {
	for _, c := range conditions {
		chosen := selection[c.GroupID] // Un grupo que no aplica no está: lista vacía.
		switch c.Kind {
		case Includes:
			if !contains(chosen, c.OptionID) {
				return false
			}
		case Count:
			if len(chosen) != c.N {
				return false
			}
		case CountAtLeast:
			if len(chosen) < c.N {
				return false
			}
		default:
			// Un tipo desconocido nunca se cumple: Validate lo reporta y el menú no se puede guardar.
			return false
		}
	}
	return true
}

// hasVariant dice si la presentación es del producto.
func hasVariant(p *Product, id uuid.UUID) bool {
	for _, v := range p.Variants {
		if v.ID == id {
			return true
		}
	}
	return false
}

// hasGroup dice si el grupo es del producto.
func hasGroup(p *Product, id uuid.UUID) bool {
	for _, g := range p.Groups {
		if g.ID == id {
			return true
		}
	}
	return false
}

// contains dice si un id está en la lista.
func contains(ids []uuid.UUID, id uuid.UUID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// hasDuplicates dice si una lista repite algún id. Usa un mapa como conjunto: la llave es el id y el valor vacío
// struct{}{} no ocupa memoria.
func hasDuplicates(ids []uuid.UUID) bool {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			return true
		}
		seen[id] = struct{}{}
	}
	return false
}
