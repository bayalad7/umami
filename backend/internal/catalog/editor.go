package catalog

import (
	"errors" // errors.New para los errores del editor.
	"fmt"    // Mensajes.
	"time"   // If-Match.
	"uuid"   // Ids.
)

// Errores del editor del menú (contrato 0.6.0, sesión 1.3.2). Son centinelas: quien llama los reconoce con errors.Is y
// httpapi los traduce a su código.
var (
	// ErrNotFound: lo que se pide (producto, categoría, versión) no existe o es de otra empresa.
	ErrNotFound = errors.New("catalog: no existe")
	// ErrEditConflict: alguien guardó el producto después de que el editor lo leyó (If-Match ya no coincide).
	ErrEditConflict = errors.New("catalog: alguien guardó antes")
	// ErrCategoryNotEmpty: la categoría todavía tiene productos sin archivar.
	ErrCategoryNotEmpty = errors.New("catalog: la categoría tiene productos activos")
	// ErrInvalidState: la acción no se puede en el estado actual (archivar algo ya archivado…).
	ErrInvalidState = errors.New("catalog: la acción no se puede en el estado actual")
	// ErrNotRestorable: la versión es de la semilla o es la actual.
	ErrNotRestorable = errors.New("catalog: esa versión no se puede restaurar")
)

// InvalidMenuError es el error de guardar un menú con algún problema de gravedad «error»: trae todos los problemas
// (errores y avisos) para mostrarlos (422 MENU_INVALID).
type InvalidMenuError struct {
	Problems []Problem
}

// Error cumple la interfaz error.
func (e *InvalidMenuError) Error() string {
	return fmt.Sprintf("catalog: el menú tiene errores (%d problemas)", len(e.Problems))
}

// FieldCode es el código de un dato que choca con lo guardado.
type FieldCode string

// Los dos choques posibles (van en errors de 400 VALIDATION_FAILED).
const (
	// NameInUse: el nombre ya lo usa otra cosa vigente del mismo nivel.
	NameInUse FieldCode = "NAME_IN_USE"
	// IDInUse: el id ya es de otra parte del menú (otro producto, otro grupo u otra empresa).
	IDInUse FieldCode = "ID_IN_USE"
	// Invalid: el dato no sirve por otra razón (una sección o un perfil que no existe, una lista incompleta).
	Invalid FieldCode = "VALIDATION_FAILED"
)

// FieldConflictError es un dato del documento que choca con lo guardado: el campo (JSON Pointer) y por qué.
type FieldConflictError struct {
	Pointer string
	Code    FieldCode
}

// Error cumple la interfaz error.
func (e *FieldConflictError) Error() string {
	return "catalog: " + string(e.Code) + " en " + e.Pointer
}

// RuleRecord es una regla de un producto como está guardada, activa o no (las inactivas son historia: un artículo ya
// pedido las nombra).
type RuleRecord struct {
	Rule   PriceRule
	Active bool
}

// ProductHistory es lo que el editor necesita saber de un producto guardado para planear un guardado: sus piezas
// vigentes (Current) y todas sus reglas, activas e inactivas, por id.
type ProductHistory struct {
	// Current es el producto con sus piezas vigentes (sin lo archivado ni las reglas inactivas).
	Current Product
	// Rules son todas sus reglas guardadas, por id.
	Rules map[uuid.UUID]RuleRecord
}

// RuleReplacement es una regla que cambió de condiciones o de presentación: la vieja se desactiva y la nueva (con otro
// id) recibe sus precios propios de cada sucursal.
type RuleReplacement struct {
	Old, New uuid.UUID
}

// SavePlan es lo que hay que hacer en la base para que el producto quede como el documento del editor.
type SavePlan struct {
	// Product es el producto final, con los ids finales (las reglas reemplazadas ya traen su id nuevo).
	Product Product
	// ArchiveVariants, ArchiveGroups y ArchiveOptions son las piezas vigentes que ya no vienen en el documento.
	ArchiveVariants, ArchiveGroups, ArchiveOptions []uuid.UUID
	// RenameVariants, RenameGroups y RenameOptions son las piezas vigentes que siguen pero cambian de nombre. El store
	// les pone primero un nombre provisional y después el definitivo: así dos piezas pueden intercambiar sus nombres
	// («Chico» ↔ «Grande») en un solo guardado sin chocar con los nombres únicos (P-080).
	RenameVariants, RenameGroups, RenameOptions []uuid.UUID
	// NewRules son las reglas que hay que insertar (con sus condiciones): las nuevas y las que reemplazan a otra.
	NewRules []PriceRule
	// KeptRules son las reglas guardadas que siguen igual de forma: se les pone el precio del documento y quedan activas.
	KeptRules []PriceRule
	// Replacements son las reglas reemplazadas (la vieja se desactiva y sus precios propios pasan a la nueva).
	Replacements []RuleReplacement
	// DeactivateRules son las reglas activas que ya no vienen en el documento: se desactivan y se llevan sus precios
	// propios de cada sucursal.
	DeactivateRules []uuid.UUID
}

// PlanProductSave planea el guardado de un producto completo (PUT /v1/menu/products/{product_id}): compara el
// documento del editor con lo guardado y dice qué crear, actualizar, archivar, desactivar y reemplazar (ADR-0022).
//
// Cómo funciona:
//   - Presentaciones, grupos y opciones se guardan con su id (insertar o actualizar, y regresar si estaban archivadas);
//     las vigentes que no vienen se archivan.
//   - Una regla con un id guardado y la misma forma (presentación y condiciones) conserva su id y toma el precio del
//     documento. Con otra forma, se crea una regla nueva con otro id: las condiciones no se editan, para que un
//     artículo ya pedido conserve la regla con la que se cobró. Una regla con un id que el producto no tiene es nueva.
//   - Las reglas activas que no vienen se desactivan.
//   - Las piezas que siguen con otro nombre se anotan en Rename… (ver SavePlan).
//
// history.Current vacío (sin id) es un producto nuevo. No revisa si el producto quedó bien armado: eso es Validate.
func PlanProductSave(history ProductHistory, input Product) SavePlan {
	plan := SavePlan{Product: input}
	plan.Product.Rules = make([]PriceRule, len(input.Rules))
	copy(plan.Product.Rules, input.Rules)

	// Lo vigente que ya no viene se archiva; lo que sigue con otro nombre se renombra en dos pasos. Cada mapa guarda el
	// nombre que trae el documento para cada id.
	//
	// Concepto de Go — leer un mapa con dos valores: `name, ok := m[id]` da ok = false si el id no está, en lugar de
	// confundir «no está» con «está con el nombre vacío».
	variantNames, groupNames, optionNames := map[uuid.UUID]string{}, map[uuid.UUID]string{}, map[uuid.UUID]string{}
	for _, v := range input.Variants {
		variantNames[v.ID] = v.Name
	}
	for _, g := range input.Groups {
		groupNames[g.ID] = g.Name
		for _, o := range g.Options {
			optionNames[o.ID] = o.Name
		}
	}
	for _, v := range history.Current.Variants {
		switch name, ok := variantNames[v.ID]; {
		case !ok:
			plan.ArchiveVariants = append(plan.ArchiveVariants, v.ID)
		case name != v.Name:
			plan.RenameVariants = append(plan.RenameVariants, v.ID)
		}
	}
	for _, g := range history.Current.Groups {
		switch name, ok := groupNames[g.ID]; {
		case !ok:
			plan.ArchiveGroups = append(plan.ArchiveGroups, g.ID)
		case name != g.Name:
			plan.RenameGroups = append(plan.RenameGroups, g.ID)
		}
		for _, o := range g.Options {
			switch name, ok := optionNames[o.ID]; {
			case !ok:
				plan.ArchiveOptions = append(plan.ArchiveOptions, o.ID)
			case name != o.Name:
				plan.RenameOptions = append(plan.RenameOptions, o.ID)
			}
		}
	}

	// Reglas.
	mentioned := map[uuid.UUID]bool{}
	for i, r := range input.Rules {
		mentioned[r.ID] = true
		saved, ok := history.Rules[r.ID]
		switch {
		case !ok:
			plan.NewRules = append(plan.NewRules, r) // Regla nueva con el id que puso el cliente.
		case sameShape(saved.Rule, r):
			plan.KeptRules = append(plan.KeptRules, r) // Mismo id y misma forma: solo el precio (y reactivarla).
		default:
			// Otra forma: regla nueva con otro id. Si la vieja estaba activa, se desactiva y le pasa sus precios propios.
			fresh := r
			fresh.ID = uuid.NewV7()
			plan.NewRules = append(plan.NewRules, fresh)
			plan.Product.Rules[i] = fresh
			if saved.Active {
				plan.Replacements = append(plan.Replacements, RuleReplacement{Old: r.ID, New: fresh.ID})
			}
		}
	}
	for _, r := range history.Current.Rules {
		if !mentioned[r.ID] {
			plan.DeactivateRules = append(plan.DeactivateRules, r.ID)
		}
	}
	return plan
}

// sameShape dice si dos reglas tienen la misma presentación y las mismas condiciones (en cualquier orden): solo
// entonces una regla guardada puede cambiar de precio sin dejar de ser la misma.
//
// Cómo compara: cuenta cuántas veces aparece cada condición en a y descuenta las de b. Condition es un struct de
// valores comparables (ids, texto y un número), así que sirve como llave de un mapa.
func sameShape(a, b PriceRule) bool {
	if a.VariantID != b.VariantID || len(a.Conditions) != len(b.Conditions) {
		return false
	}
	count := map[Condition]int{}
	for _, c := range a.Conditions {
		count[c]++
	}
	for _, c := range b.Conditions {
		count[c]--
		if count[c] < 0 {
			return false
		}
	}
	return true
}

// ValidateProduct revisa un producto solo (sin el resto del menú) con las reglas de Validate: estructura y
// combinaciones. Lo usan revisar sin guardar (POST /v1/menu/products/validate) y cada guardado.
func ValidateProduct(p Product) []Problem {
	return Menu{Products: []Product{p}}.Validate()
}

// MenuChange es lo que deja un cambio del menú: la versión nueva y los avisos (problemas que no impidieron guardar).
type MenuChange struct {
	Version  int
	Warnings []Problem
}

// SaveProductParams es un guardado de un producto completo (store.SaveProduct).
type SaveProductParams struct {
	CompanyID, ActorID uuid.UUID
	// ProductID es el producto que se guarda; uuid.Nil() = un producto nuevo (el servidor le pone id).
	ProductID uuid.UUID
	// Product es el documento del editor (su ID se ignora: manda ProductID).
	Product Product
	// IfMatch es el último guardado que vio el editor (el ETag); nil = no comparar (crear).
	IfMatch *time.Time
}

// SavedProduct es el producto como quedó, con la versión del menú y los avisos.
type SavedProduct struct {
	Product Product
	MenuChange
}
