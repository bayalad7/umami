// Package catalog tiene el menú de una empresa y las reglas de su precio: cuánto cuesta un artículo (Quote), qué
// opciones se le ofrecen al cliente con una selección a medias (OfferedOptions) y si un menú está bien armado
// (Validate). Reglas: ADR-0022; casos que tiene que pasar: contracts/examples/pricing/.
//
// Cómo funciona: no habla con la base de datos. Recibe un Menu ya cargado (lo arma store con LoadMenu, o una prueba
// a partir de los catálogos de ejemplo) y responde. Todo importe es un entero en centavos (ADR-0012).
//
// Por qué así: el precio es la regla de negocio más delicada de Umami y se calcula solo en el servidor (CLAUDE.md).
// Separarla de la base hace que se pruebe con los mismos casos JSON que la vista previa de las apps (1.3.3), sin
// levantar PostgreSQL, y que la calculadora de referencia (price-calculator.mjs) sea la especificación.
package catalog

import (
	"uuid" // uuid.UUID: los ids de productos, presentaciones, grupos, opciones y reglas.
)

// Menu es el menú vigente de una empresa con los ajustes de sus sucursales.
//
// «Vigente» quiere decir que quien lo arma ya dejó fuera lo archivado y las reglas inactivas: aquí solo está lo que
// se puede vender.
type Menu struct {
	// Products son los productos del menú de la empresa, en el orden del menú.
	Products []Product
	// Branches son los ajustes de cada sucursal, por id de sucursal. Una sucursal sin ajustes está con un
	// BranchAdjustments vacío; una sucursal que no está aquí es desconocida (UNKNOWN_BRANCH).
	Branches map[uuid.UUID]BranchAdjustments
}

// Product es algo que se vende: ceviche, michelada, Coca Cola.
type Product struct {
	ID   uuid.UUID
	Name string
	// Active es falso si el producto se quitó del menú por ahora: no se ofrece (NOT_OFFERED).
	Active bool
	// Variants son sus presentaciones (½ litro, litro…). Todo producto tiene al menos una.
	Variants []Variant
	// Groups son sus preguntas (marisco, sabor, picor), en el orden en que se hacen.
	Groups []OptionGroup
	// Rules son sus reglas de precio activas: con cada combinación completa debe coincidir exactamente una.
	Rules []PriceRule
}

// Variant es una presentación de un producto con nombre propio.
type Variant struct {
	ID   uuid.UUID
	Name string
}

// OptionGroup es una pregunta al pedir: cuántas respuestas pide (Min a Max) y cuáles hay.
type OptionGroup struct {
	ID   uuid.UUID
	Name string
	// Min es cuántas respuestas hay que elegir como mínimo (0 = opcional); Max, como máximo.
	Min, Max int
	// DefaultOptionID es la respuesta que ya viene elegida si el cliente no elige ninguna («sin picante»).
	// uuid.Nil() si no hay.
	DefaultOptionID uuid.UUID
	// AllowRepeats permite elegir la misma respuesta varias veces («3 tacos de pastor»).
	AllowRepeats bool
	// AppliesTo son las presentaciones en las que se hace la pregunta. Vacío = en todas.
	AppliesTo []uuid.UUID
	// Options son las respuestas posibles, en orden.
	Options []Option
}

// Option es una respuesta posible de un grupo.
type Option struct {
	ID   uuid.UUID
	Name string
	// PriceDeltaCents es el recargo que suma al precio de la regla (0 si no cambia el precio).
	PriceDeltaCents int64
}

// PriceRule dice cuánto cuesta una combinación: si se cumplen todas sus condiciones, cuesta PriceCents.
type PriceRule struct {
	ID uuid.UUID
	// VariantID es la presentación a la que aplica; uuid.Nil() = cualquiera.
	VariantID uuid.UUID
	// PriceCents es el precio con IVA incluido, antes de los recargos de las opciones.
	PriceCents int64
	// Conditions tienen que cumplirse todas. Sin condiciones, la regla coincide siempre (para su presentación).
	Conditions []Condition
}

// ConditionKind es el tipo de una condición de regla.
type ConditionKind string

// Los tres tipos de condición (los mismos que el CHECK de price_rule_conditions.kind).
const (
	// Includes: se eligió la opción OptionID del grupo.
	Includes ConditionKind = "includes"
	// Count: se eligieron exactamente N opciones del grupo.
	Count ConditionKind = "count"
	// CountAtLeast: se eligieron N o más opciones del grupo.
	CountAtLeast ConditionKind = "count_at_least"
)

// Condition es una condición de una regla sobre un grupo.
type Condition struct {
	Kind    ConditionKind
	GroupID uuid.UUID
	// OptionID solo se usa con Includes.
	OptionID uuid.UUID
	// N solo se usa con Count y CountAtLeast.
	N int
}

// BranchAdjustments son los ajustes del menú en una sucursal (ADR-0022): qué productos no vende y qué reglas tienen
// otro precio. Las condiciones de las reglas no cambian: sigue coincidiendo exactamente una.
type BranchAdjustments struct {
	// DisabledProducts son los productos que la sucursal no vende (el valor true marca que está deshabilitado).
	DisabledProducts map[uuid.UUID]bool
	// PriceOverrides son los precios propios de la sucursal, por id de regla.
	PriceOverrides map[uuid.UUID]int64
}

// product busca un producto por id. Devuelve un puntero (para no copiar el producto entero) o nil si no existe.
func (m Menu) product(id uuid.UUID) *Product {
	// range sobre un slice con índice: &m.Products[i] es la dirección del elemento dentro del slice, no de una copia.
	for i := range m.Products {
		if m.Products[i].ID == id {
			return &m.Products[i]
		}
	}
	return nil
}

// appliesTo dice si el grupo se pregunta en esa presentación.
func (g OptionGroup) appliesTo(variantID uuid.UUID) bool {
	if len(g.AppliesTo) == 0 {
		return true
	}
	for _, v := range g.AppliesTo {
		if v == variantID {
			return true
		}
	}
	return false
}

// option busca una opción del grupo por id.
func (g OptionGroup) option(id uuid.UUID) (Option, bool) {
	for _, o := range g.Options {
		if o.ID == id {
			return o, true
		}
	}
	return Option{}, false
}
