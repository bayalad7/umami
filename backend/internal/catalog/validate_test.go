// Pruebas de Validate: cada problema del menú se detecta con su código, y los catálogos de ejemplo (que están bien
// armados) no tienen errores.
package catalog

import (
	"slices"  // slices.ContainsFunc.
	"testing" // Pruebas de Go.
	"uuid"    // Ids.
)

// TestExampleCatalogsHaveNoErrors: los dos negocios de ejemplo están bien armados. Sus combinaciones sin precio a
// propósito («no hay aguachile mariposa de pulpo solo», «no hay torta chica de milanesa») salen como avisos.
func TestExampleCatalogsHaveNoErrors(t *testing.T) {
	cases := []struct {
		business string
		product  string // Un producto que debe tener el aviso de combinaciones sin precio.
	}{
		{"el-machin", "aguachile_mariposa"},
		{"taqueria", "torta"},
	}
	for _, tc := range cases {
		t.Run(tc.business, func(t *testing.T) {
			e := loadExample(t, examplesDir+"/"+tc.business)
			problems := e.menu.Validate()
			for _, p := range problems {
				if p.Severity == SeverityError {
					t.Errorf("error inesperado %s: %s", p.Code, p.Message)
				}
			}
			productID := e.ids["p:"+tc.product]
			if !slices.ContainsFunc(problems, func(p Problem) bool {
				return p.Code == ProblemUnpricedCombinations && p.ProductID == productID
			}) {
				t.Errorf("se esperaba el aviso %s para %s", ProblemUnpricedCombinations, tc.product)
			}
		})
	}
}

// TestValidateFindsEachProblem: cada cambio que rompe el menú chico se detecta con su código y su gravedad.
func TestValidateFindsEachProblem(t *testing.T) {
	cases := []struct {
		name     string
		breakIt  func(m *Menu, ids map[string]uuid.UUID)
		code     ProblemCode
		severity Severity
	}{
		{"producto sin presentaciones", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Variants = nil
		}, ProblemProductWithoutVariants, SeverityError},
		{"mínimo mayor que el máximo", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Groups[0].Min = 3
		}, ProblemGroupInvalidRange, SeverityError},
		{"grupo obligatorio sin respuestas", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Groups[0].Options = nil
		}, ProblemGroupWithoutOptions, SeverityError},
		{"pide más respuestas distintas de las que hay", func(m *Menu, _ map[string]uuid.UUID) {
			g := &m.Products[0].Groups[0]
			g.Min, g.Max = 3, 3
		}, ProblemGroupNotEnoughOptions, SeverityError},
		{"opción por omisión de otro grupo", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Groups[0].DefaultOptionID = uuid.NewV7()
		}, ProblemDefaultOptionNotInGroup, SeverityError},
		{"grupo que aplica a una presentación de otro producto", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Groups[0].AppliesTo = []uuid.UUID{uuid.NewV7()}
		}, ProblemGroupUnknownVariant, SeverityError},
		{"regla con precio cero", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].PriceCents = 0
		}, ProblemRuleInvalidPrice, SeverityError},
		{"regla de una presentación de otro producto", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].VariantID = uuid.NewV7()
		}, ProblemRuleUnknownVariant, SeverityError},
		{"condición sobre un grupo de otro producto", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].Conditions[0].GroupID = uuid.NewV7()
		}, ProblemConditionUnknownGroup, SeverityError},
		{"condición sobre una opción de otro grupo", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].Conditions[0].OptionID = uuid.NewV7()
		}, ProblemConditionUnknownOption, SeverityError},
		{"condición de tipo desconocido", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].Conditions[0].Kind = "between"
		}, ProblemConditionInvalid, SeverityError},
		{"dos reglas para la misma combinación", func(m *Menu, ids map[string]uuid.UUID) {
			m.Products[0].Rules = append(m.Products[0].Rules, PriceRule{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 1})
		}, ProblemAmbiguousRules, SeverityError},
		{"ninguna combinación con precio", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules = nil
		}, ProblemProductNotOffered, SeverityError},
		{"una presentación sin ningún precio (el kilo)", func(_ *Menu, _ map[string]uuid.UUID) {
			// El menú chico ya está así: el kilo no tiene reglas.
		}, ProblemVariantNotOffered, SeverityWarning},
		{"combinaciones sin precio en una presentación", func(m *Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules = m.Products[0].Rules[:2] // Sin la regla de «dos mariscos».
		}, ProblemUnpricedCombinations, SeverityWarning},
		{"regla que nunca coincide", func(m *Menu, ids map[string]uuid.UUID) {
			m.Products[0].Rules = append(m.Products[0].Rules, PriceRule{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 100,
				Conditions: []Condition{{Kind: Count, GroupID: ids["seafood"], N: 5}}}) // Nunca hay 5 (el máximo es 2).
		}, ProblemRuleNeverMatches, SeverityWarning},
		{"sucursal que deja de vender un producto inexistente", func(m *Menu, _ map[string]uuid.UUID) {
			m.Branches[uuid.NewV7()] = BranchAdjustments{DisabledProducts: map[uuid.UUID]bool{uuid.NewV7(): true}}
		}, ProblemBranchUnknownProduct, SeverityError},
		{"sucursal que cambia el precio de una regla inexistente", func(m *Menu, _ map[string]uuid.UUID) {
			m.Branches[uuid.NewV7()] = BranchAdjustments{PriceOverrides: map[uuid.UUID]int64{uuid.NewV7(): 100}}
		}, ProblemBranchOverrideUnknown, SeverityError},
		{"sucursal con un precio negativo", func(m *Menu, _ map[string]uuid.UUID) {
			m.Branches[uuid.NewV7()] = BranchAdjustments{PriceOverrides: map[uuid.UUID]int64{m.Products[0].Rules[0].ID: -5}}
		}, ProblemBranchOverrideBadPrice, SeverityError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			menu, ids := smallMenu()
			tc.breakIt(&menu, ids)
			problems := menu.Validate()
			if !slices.ContainsFunc(problems, func(p Problem) bool { return p.Code == tc.code && p.Severity == tc.severity }) {
				t.Errorf("no se encontró %s (%s); problemas: %+v", tc.code, tc.severity, problems)
			}
		})
	}
}

// TestValidSmallMenuHasOnlyTheKiloWarning: el menú chico sin cambios solo tiene un aviso (el kilo no se ofrece) y
// ningún error: Validate no inventa problemas.
func TestValidSmallMenuHasOnlyTheKiloWarning(t *testing.T) {
	menu, ids := smallMenu()
	problems := menu.Validate()
	if len(problems) != 1 || problems[0].Code != ProblemVariantNotOffered || problems[0].VariantID != ids["kilo"] {
		t.Fatalf("problemas = %+v; se esperaba solo %s del kilo", problems, ProblemVariantNotOffered)
	}
	if HasErrors(problems) {
		t.Error("un aviso no debe contar como error")
	}
}

// TestTooManyCombinationsIsAWarningNotAHang: un grupo enorme (20 opciones repetibles hasta 10 veces) no deja a
// Validate calculando: se detiene en MaxCombinations y avisa.
func TestTooManyCombinationsIsAWarningNotAHang(t *testing.T) {
	menu, ids := smallMenu()
	g := &menu.Products[0].Groups[0]
	g.AllowRepeats, g.Max = true, 10
	for range 18 {
		g.Options = append(g.Options, Option{ID: uuid.NewV7(), Name: "Extra"})
	}
	_ = ids
	problems := menu.Validate()
	if !slices.ContainsFunc(problems, func(p Problem) bool { return p.Code == ProblemTooManyCombinations }) {
		t.Fatalf("se esperaba %s; problemas: %+v", ProblemTooManyCombinations, problems)
	}
}
