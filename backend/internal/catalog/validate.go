package catalog

import (
	"fmt"    // fmt.Sprintf para los mensajes.
	"slices" // slices.SortFunc, slices.Equal.
	"uuid"   // Ids.
)

// Severity dice qué tan grave es un problema del menú.
type Severity string

const (
	// SeverityError: el menú no se puede guardar así (se venderían cosas sin precio, con dos precios o rotas).
	SeverityError Severity = "error"
	// SeverityWarning: se puede guardar, pero el administrador debe saberlo (por ejemplo, combinaciones sin precio,
	// que no se ofrecen; a veces es a propósito: «no hay aguachile mariposa de pulpo solo»).
	SeverityWarning Severity = "warning"
)

// ProblemCode es el código estable de un problema del menú. Lo usará el editor del menú (1.3, P-042) para mostrar
// cada problema junto a lo que hay que corregir.
type ProblemCode string

// Los problemas que encuentra Validate.
const (
	ProblemProductWithoutVariants  ProblemCode = "PRODUCT_WITHOUT_VARIANTS"      // Un producto sin presentaciones.
	ProblemGroupInvalidRange       ProblemCode = "GROUP_INVALID_RANGE"           // min mayor que max, o max menor que 1.
	ProblemGroupWithoutOptions     ProblemCode = "GROUP_WITHOUT_OPTIONS"         // Un grupo sin respuestas.
	ProblemGroupNotEnoughOptions   ProblemCode = "GROUP_NOT_ENOUGH_OPTIONS"      // Pide más respuestas distintas de las que hay.
	ProblemDefaultOptionNotInGroup ProblemCode = "DEFAULT_OPTION_NOT_IN_GROUP"   // La opción por omisión es de otro grupo.
	ProblemGroupUnknownVariant     ProblemCode = "GROUP_UNKNOWN_VARIANT"         // El grupo aplica a una presentación de otro producto.
	ProblemRuleInvalidPrice        ProblemCode = "RULE_INVALID_PRICE"            // Un precio de cero o negativo.
	ProblemRuleUnknownVariant      ProblemCode = "RULE_UNKNOWN_VARIANT"          // La regla es de una presentación de otro producto.
	ProblemConditionUnknownGroup   ProblemCode = "CONDITION_UNKNOWN_GROUP"       // La condición mira un grupo de otro producto.
	ProblemConditionUnknownOption  ProblemCode = "CONDITION_UNKNOWN_OPTION"      // La condición mira una opción de otro grupo.
	ProblemConditionInvalid        ProblemCode = "CONDITION_INVALID"             // Tipo desconocido o número negativo.
	ProblemAmbiguousRules          ProblemCode = "AMBIGUOUS_RULES"               // Dos reglas coinciden con la misma combinación.
	ProblemProductNotOffered       ProblemCode = "PRODUCT_NOT_OFFERED"           // Ninguna combinación del producto tiene precio.
	ProblemVariantNotOffered       ProblemCode = "VARIANT_NOT_OFFERED"           // Ninguna combinación de una presentación tiene precio.
	ProblemUnpricedCombinations    ProblemCode = "UNPRICED_COMBINATIONS"         // Algunas combinaciones no tienen precio.
	ProblemRuleNeverMatches        ProblemCode = "RULE_NEVER_MATCHES"            // Una regla no coincide con ninguna combinación.
	ProblemTooManyCombinations     ProblemCode = "TOO_MANY_COMBINATIONS"         // No se pudieron revisar todas las combinaciones.
	ProblemBranchUnknownProduct    ProblemCode = "BRANCH_UNKNOWN_PRODUCT"        // Una sucursal deshabilita un producto que no existe.
	ProblemBranchOverrideUnknown   ProblemCode = "BRANCH_OVERRIDE_UNKNOWN_RULE"  // Una sucursal cambia el precio de una regla que no existe.
	ProblemBranchOverrideBadPrice  ProblemCode = "BRANCH_OVERRIDE_INVALID_PRICE" // Ese precio es de cero o negativo.
)

// Problem es un problema que encontró Validate, con lo necesario para mostrarlo junto a lo que hay que corregir.
type Problem struct {
	Severity Severity
	Code     ProblemCode
	// Los ids de lo involucrado; uuid.Nil() si no aplica.
	ProductID, VariantID, GroupID, OptionID, BranchID uuid.UUID
	// RuleIDs son las reglas involucradas (AMBIGUOUS_RULES, RULE_NEVER_MATCHES…).
	RuleIDs []uuid.UUID
	// Message explica el problema en español, para el administrador.
	Message string
}

// HasErrors dice si alguno de los problemas es un error (el menú no se puede guardar).
func HasErrors(problems []Problem) bool {
	for _, p := range problems {
		if p.Severity == SeverityError {
			return true
		}
	}
	return false
}

// Validate revisa que el menú esté bien armado y devuelve todos los problemas que encuentra (lista vacía si no hay).
//
// Cómo funciona: primero revisa la estructura de cada producto (presentaciones, grupos, opciones, reglas y
// condiciones que apunten a lo que existe). Si la estructura de un producto está bien, recorre TODAS sus combinaciones
// completas, presentación por presentación, y cuenta con cuántas reglas coincide cada una:
//   - con dos o más: AMBIGUOUS_RULES (error): el precio dependería del orden de las reglas;
//   - con ninguna: no se ofrece. Es un aviso (UNPRICED_COMBINATIONS), salvo que el producto entero se quede sin
//     ninguna combinación con precio (PRODUCT_NOT_OFFERED, error).
//
// También avisa de reglas que nunca coinciden y revisa los ajustes de cada sucursal.
func (m Menu) Validate() []Problem {
	problems := []Problem{}
	for i := range m.Products {
		p := &m.Products[i]
		structural := validateStructure(p)
		problems = append(problems, structural...)
		if HasErrors(structural) {
			continue // Con la estructura rota, recorrer combinaciones no tendría sentido.
		}
		problems = append(problems, validateCombinations(p)...)
	}
	return append(problems, m.validateBranches()...)
}

// validateStructure revisa que todo lo de un producto apunte a lo que existe y tenga valores posibles.
func validateStructure(p *Product) []Problem {
	var out []Problem
	add := func(code ProblemCode, msg string, set func(*Problem)) {
		pr := Problem{Severity: SeverityError, Code: code, ProductID: p.ID, Message: msg}
		if set != nil {
			set(&pr)
		}
		out = append(out, pr)
	}

	if len(p.Variants) == 0 {
		add(ProblemProductWithoutVariants, fmt.Sprintf("«%s» no tiene presentaciones: agrega al menos una.", p.Name), nil)
	}
	for _, g := range p.Groups {
		setGroup := func(pr *Problem) { pr.GroupID = g.ID }
		if g.Max < 1 || g.Min < 0 || g.Min > g.Max {
			add(ProblemGroupInvalidRange, fmt.Sprintf("«%s» de «%s»: el mínimo (%d) y el máximo (%d) no tienen sentido.", g.Name, p.Name, g.Min, g.Max), setGroup)
		}
		if len(g.Options) == 0 {
			add(ProblemGroupWithoutOptions, fmt.Sprintf("«%s» de «%s» no tiene respuestas.", g.Name, p.Name), setGroup)
		} else if !g.AllowRepeats && len(g.Options) < g.Min {
			add(ProblemGroupNotEnoughOptions, fmt.Sprintf("«%s» de «%s» pide %d respuestas distintas y solo tiene %d.", g.Name, p.Name, g.Min, len(g.Options)), setGroup)
		}
		if g.DefaultOptionID != uuid.Nil() {
			if _, ok := g.option(g.DefaultOptionID); !ok {
				add(ProblemDefaultOptionNotInGroup, fmt.Sprintf("La respuesta por omisión de «%s» en «%s» no es de ese grupo.", g.Name, p.Name), setGroup)
			}
		}
		for _, v := range g.AppliesTo {
			if !hasVariant(p, v) {
				add(ProblemGroupUnknownVariant, fmt.Sprintf("«%s» de «%s» aplica a una presentación que no es de ese producto.", g.Name, p.Name), setGroup)
			}
		}
	}
	for _, r := range p.Rules {
		setRule := func(pr *Problem) { pr.RuleIDs = []uuid.UUID{r.ID} }
		if r.PriceCents <= 0 {
			add(ProblemRuleInvalidPrice, fmt.Sprintf("Una regla de «%s» tiene un precio de cero o negativo.", p.Name), setRule)
		}
		if r.VariantID != uuid.Nil() && !hasVariant(p, r.VariantID) {
			add(ProblemRuleUnknownVariant, fmt.Sprintf("Una regla de «%s» es de una presentación que no es de ese producto.", p.Name), setRule)
		}
		for _, c := range r.Conditions {
			g, ok := groupOf(p, c.GroupID)
			if !ok {
				add(ProblemConditionUnknownGroup, fmt.Sprintf("Una regla de «%s» mira una pregunta que no es de ese producto.", p.Name), setRule)
				continue
			}
			switch c.Kind {
			case Includes:
				if _, ok := g.option(c.OptionID); !ok {
					add(ProblemConditionUnknownOption, fmt.Sprintf("Una regla de «%s» mira una respuesta que no es de «%s».", p.Name, g.Name), setRule)
				}
			case Count, CountAtLeast:
				if c.N < 0 {
					add(ProblemConditionInvalid, fmt.Sprintf("Una regla de «%s» cuenta un número negativo de respuestas.", p.Name), setRule)
				}
			default:
				add(ProblemConditionInvalid, fmt.Sprintf("Una regla de «%s» tiene una condición de tipo desconocido %q.", p.Name, c.Kind), setRule)
			}
		}
	}
	return out
}

// validateCombinations recorre todas las combinaciones completas de un producto y revisa con cuántas reglas coincide
// cada una.
func validateCombinations(p *Product) []Problem {
	var out []Problem
	matchedOnce := map[uuid.UUID]bool{} // Reglas que coincidieron al menos una vez.
	var ambiguous [][]uuid.UUID         // Grupos de reglas que coincidieron juntas (sin repetir).
	pricedInProduct := 0

	for _, v := range p.Variants {
		// El límite es por presentación: un producto con tres presentaciones grandes que caben cada una no debe dar
		// TOO_MANY_COMBINATIONS por la suma.
		budget := MaxCombinations
		var groups []OptionGroup
		for _, g := range p.Groups {
			if g.appliesTo(v.ID) {
				groups = append(groups, g)
			}
		}
		choices := make([][][]uuid.UUID, len(groups))
		tooMany := false
		for i, g := range groups {
			f, err := finishes(g, nil)
			if err != nil {
				tooMany = true
				break
			}
			choices[i] = f
		}
		priced, unpriced := 0, 0
		selection := map[uuid.UUID][]uuid.UUID{}

		var walk func(i int)
		walk = func(i int) {
			if tooMany {
				return
			}
			if i == len(groups) {
				budget--
				if budget < 0 {
					tooMany = true
					return
				}
				matching := matchingRules(p, v.ID, selection)
				switch len(matching) {
				case 0:
					unpriced++
				case 1:
					priced++
					matchedOnce[matching[0].ID] = true
				default:
					priced++ // Tiene precio, aunque ambiguo: no cuenta como «sin precio».
					ids := make([]uuid.UUID, len(matching))
					for k, r := range matching {
						ids[k] = r.ID
						matchedOnce[r.ID] = true
					}
					slices.SortFunc(ids, uuid.UUID.Compare)
					if !slices.ContainsFunc(ambiguous, func(seen []uuid.UUID) bool { return slices.Equal(seen, ids) }) {
						ambiguous = append(ambiguous, ids)
					}
				}
				return
			}
			for _, f := range choices[i] {
				selection[groups[i].ID] = f
				walk(i + 1)
			}
		}
		walk(0)

		if tooMany {
			out = append(out, Problem{Severity: SeverityWarning, Code: ProblemTooManyCombinations, ProductID: p.ID,
				Message: fmt.Sprintf("«%s» tiene más de %d combinaciones: no se pudieron revisar todas.", p.Name, MaxCombinations)})
			return out // Sin la revisión completa, los demás avisos del producto no serían ciertos.
		}
		pricedInProduct += priced
		switch {
		case priced == 0:
			out = append(out, Problem{Severity: SeverityWarning, Code: ProblemVariantNotOffered, ProductID: p.ID, VariantID: v.ID,
				Message: fmt.Sprintf("«%s» en %s no tiene ninguna combinación con precio: no se ofrece.", p.Name, v.Name)})
		case unpriced > 0:
			out = append(out, Problem{Severity: SeverityWarning, Code: ProblemUnpricedCombinations, ProductID: p.ID, VariantID: v.ID,
				Message: fmt.Sprintf("«%s» en %s: %d de %d combinaciones no tienen precio y no se ofrecen.", p.Name, v.Name, unpriced, priced+unpriced)})
		}
	}

	for _, ids := range ambiguous {
		out = append(out, Problem{Severity: SeverityError, Code: ProblemAmbiguousRules, ProductID: p.ID, RuleIDs: ids,
			Message: fmt.Sprintf("En «%s», %d reglas coinciden con la misma combinación: el precio sería ambiguo.", p.Name, len(ids))})
	}
	if pricedInProduct == 0 && len(p.Variants) > 0 {
		out = append(out, Problem{Severity: SeverityError, Code: ProblemProductNotOffered, ProductID: p.ID,
			Message: fmt.Sprintf("Ninguna combinación de «%s» tiene precio: no se podría vender.", p.Name)})
	}
	for _, r := range p.Rules {
		if !matchedOnce[r.ID] {
			out = append(out, Problem{Severity: SeverityWarning, Code: ProblemRuleNeverMatches, ProductID: p.ID, RuleIDs: []uuid.UUID{r.ID},
				Message: fmt.Sprintf("Una regla de «%s» no coincide con ninguna combinación: nunca se usa.", p.Name)})
		}
	}
	return out
}

// validateBranches revisa que los ajustes de cada sucursal apunten a productos y reglas que existen.
func (m Menu) validateBranches() []Problem {
	rules := map[uuid.UUID]bool{}
	for _, p := range m.Products {
		for _, r := range p.Rules {
			rules[r.ID] = true
		}
	}
	var out []Problem
	for branchID, adj := range m.Branches {
		for productID := range adj.DisabledProducts {
			if m.product(productID) == nil {
				out = append(out, Problem{Severity: SeverityError, Code: ProblemBranchUnknownProduct, BranchID: branchID, ProductID: productID,
					Message: "Una sucursal deja de vender un producto que no está en el menú."})
			}
		}
		for ruleID, cents := range adj.PriceOverrides {
			if !rules[ruleID] {
				out = append(out, Problem{Severity: SeverityError, Code: ProblemBranchOverrideUnknown, BranchID: branchID, RuleIDs: []uuid.UUID{ruleID},
					Message: "Una sucursal cambia el precio de una regla que no está en el menú."})
			}
			if cents <= 0 {
				out = append(out, Problem{Severity: SeverityError, Code: ProblemBranchOverrideBadPrice, BranchID: branchID, RuleIDs: []uuid.UUID{ruleID},
					Message: "Una sucursal tiene un precio de cero o negativo."})
			}
		}
	}
	return out
}

// groupOf busca un grupo del producto por id.
func groupOf(p *Product, id uuid.UUID) (OptionGroup, bool) {
	for _, g := range p.Groups {
		if g.ID == id {
			return g, true
		}
	}
	return OptionGroup{}, false
}
