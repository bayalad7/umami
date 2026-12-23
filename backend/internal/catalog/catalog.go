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
	"errors" // errors.New para ErrBranchNotFound.
	"time"   // La hora de inicio del día de operación de una sucursal.
	"uuid"   // uuid.UUID: los ids de productos, presentaciones, grupos, opciones y reglas.
)

// ErrBranchNotFound es el error de quien busca una sucursal abierta (store.FindOpenBranch) y no la encuentra: no
// existe, está cerrada (archivada) o, dentro de una empresa, es de otra. Las tres se ven igual desde fuera.
var ErrBranchNotFound = errors.New("catalog: la sucursal no existe o está cerrada")

// Branch es lo que el menú necesita saber de una sucursal abierta: de qué empresa es, su moneda y su reloj (para saber
// qué día de operación es hoy, businessday).
type Branch struct {
	ID, CompanyID uuid.UUID
	Currency      string
	Timezone      string
	// DayStart es la hora local a la que empieza su día de operación, desde la medianoche.
	DayStart time.Duration
}

// Menu es el menú vigente de una empresa con los ajustes de sus sucursales.
//
// «Vigente» quiere decir que quien lo arma ya dejó fuera lo archivado y las reglas inactivas: aquí solo está lo que
// se puede vender.
type Menu struct {
	// Version es la versión guardada del menú de la que sale (menu_snapshots.version); 0 si la empresa todavía no
	// guarda ninguna.
	Version int
	// Categories son las secciones vigentes del menú, en su orden.
	Categories []Category
	// Products son los productos del menú de la empresa, en el orden del menú.
	Products []Product
	// Branches son los ajustes de cada sucursal, por id de sucursal. Una sucursal sin ajustes está con un
	// BranchAdjustments vacío; una sucursal que no está aquí es desconocida (UNKNOWN_BRANCH).
	Branches map[uuid.UUID]BranchAdjustments
}

// Category es una sección del menú (Ceviches, Micheladas…).
type Category struct {
	ID   uuid.UUID
	Name string
	// Sort es su posición en el menú; ArchivedAt, cuándo se archivó (nil si está vigente). Solo los llena la carga
	// del editor (store.LoadAdminMenu).
	Sort       int
	ArchivedAt *time.Time
}

// Product es algo que se vende: ceviche, michelada, Coca Cola.
type Product struct {
	ID   uuid.UUID
	Name string
	// CategoryID es su sección del menú; Description e ImageURL, lo que ve el cliente ("" si no hay).
	CategoryID  uuid.UUID
	Description string
	ImageURL    string
	// Sort es su posición dentro de su sección (products.sort).
	Sort int
	// StationKind es el tipo de estación donde se prepara ("cold", "hot" o "bar") y TaxProfileID su perfil de
	// impuestos. UpdatedAt es el último guardado (el ETag del editor) y ArchivedAt, cuándo se archivó (nil si está
	// vigente). Los usa el editor del menú.
	StationKind  string
	TaxProfileID uuid.UUID
	UpdatedAt    time.Time
	ArchivedAt   *time.Time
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
	// Unit es cómo se vende: "size" (un tamaño), "piece" (una pieza) o "unit" (de uno en uno).
	Unit string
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
//
// También trae lo agotado del día de entrega para el que se cargó el menú (P-058, CU-011). Eso no es menú sino
// operación del día: quien carga el menú decide de qué día (store.LoadMenuOn); sin día, no hay nada agotado.
type BranchAdjustments struct {
	// DisabledProducts son los productos que la sucursal no vende (el valor true marca que está deshabilitado).
	DisabledProducts map[uuid.UUID]bool
	// PriceOverrides son los precios propios de la sucursal, por id de regla.
	PriceOverrides map[uuid.UUID]int64
	// ProductSort es otra posición de un producto en el menú de la sucursal (branch_products.sort); un producto sin
	// entrada va en la posición del menú de la empresa.
	ProductSort map[uuid.UUID]int
	// SoldOutProducts son los productos agotados ese día: no se venden (PRODUCT_UNAVAILABLE).
	SoldOutProducts map[uuid.UUID]bool
	// SoldOutOptions son las opciones agotadas ese día, por id (cada opción es de un solo grupo): pedirlas es
	// PRODUCT_UNAVAILABLE y no se ofrecen; si una es la opción por omisión de su grupo, no se pone sola.
	SoldOutOptions map[uuid.UUID]bool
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
