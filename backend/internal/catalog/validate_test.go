// Pruebas de Validate: cada problema del menú se detecta con su código, y los catálogos de ejemplo (que están bien
// armados) no tienen errores.
package catalog_test

import (
	"slices"  // slices.ContainsFunc.
	"testing" // Pruebas de Go.
	"uuid"    // Ids.

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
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
				if p.Severity == catalog.SeverityError {
					t.Errorf("error inesperado %s: %s", p.Code, p.Message)
				}
			}
			productID := e.keys.ID(catalogfile.ProductKey(tc.product))
			if !slices.ContainsFunc(problems, func(p catalog.Problem) bool {
				return p.Code == catalog.ProblemUnpricedCombinations && p.ProductID == productID
			}) {
				t.Errorf("se esperaba el aviso %s para %s", catalog.ProblemUnpricedCombinations, tc.product)
			}
		})
	}
}

// TestValidateFindsEachProblem: cada cambio que rompe el menú chico se detecta con su código y su gravedad.
func TestValidateFindsEachProblem(t *testing.T) {
	cases := []struct {
		name     string
		breakIt  func(m *catalog.Menu, ids map[string]uuid.UUID)
		code     catalog.ProblemCode
		severity catalog.Severity
	}{
		{"producto sin presentaciones", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Variants = nil
		}, catalog.ProblemProductWithoutVariants, catalog.SeverityError},
		{"mínimo mayor que el máximo", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Groups[0].Min = 3
		}, catalog.ProblemGroupInvalidRange, catalog.SeverityError},
		{"grupo obligatorio sin respuestas", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Groups[0].Options = nil
		}, catalog.ProblemGroupWithoutOptions, catalog.SeverityError},
		{"pide más respuestas distintas de las que hay", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			g := &m.Products[0].Groups[0]
			g.Min, g.Max = 3, 3
		}, catalog.ProblemGroupNotEnoughOptions, catalog.SeverityError},
		{"opción por omisión de otro grupo", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Groups[0].DefaultOptionID = uuid.NewV7()
		}, catalog.ProblemDefaultOptionNotInGroup, catalog.SeverityError},
		{"grupo que aplica a una presentación de otro producto", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Groups[0].AppliesTo = []uuid.UUID{uuid.NewV7()}
		}, catalog.ProblemGroupUnknownVariant, catalog.SeverityError},
		{"regla con precio cero", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].PriceCents = 0
		}, catalog.ProblemRuleInvalidPrice, catalog.SeverityError},
		{"regla de una presentación de otro producto", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].VariantID = uuid.NewV7()
		}, catalog.ProblemRuleUnknownVariant, catalog.SeverityError},
		{"condición sobre un grupo de otro producto", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].Conditions[0].GroupID = uuid.NewV7()
		}, catalog.ProblemConditionUnknownGroup, catalog.SeverityError},
		{"condición sobre una opción de otro grupo", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].Conditions[0].OptionID = uuid.NewV7()
		}, catalog.ProblemConditionUnknownOption, catalog.SeverityError},
		{"condición de tipo desconocido", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules[0].Conditions[0].Kind = "between"
		}, catalog.ProblemConditionInvalid, catalog.SeverityError},
		{"dos reglas para la misma combinación", func(m *catalog.Menu, ids map[string]uuid.UUID) {
			m.Products[0].Rules = append(m.Products[0].Rules, catalog.PriceRule{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 1})
		}, catalog.ProblemAmbiguousRules, catalog.SeverityError},
		{"ninguna combinación con precio", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules = nil
		}, catalog.ProblemProductNotOffered, catalog.SeverityError},
		{"una presentación sin ningún precio (el kilo)", func(_ *catalog.Menu, _ map[string]uuid.UUID) {
			// El menú chico ya está así: el kilo no tiene reglas.
		}, catalog.ProblemVariantNotOffered, catalog.SeverityWarning},
		{"combinaciones sin precio en una presentación", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Products[0].Rules = m.Products[0].Rules[:2] // Sin la regla de «dos mariscos».
		}, catalog.ProblemUnpricedCombinations, catalog.SeverityWarning},
		{"regla que nunca coincide", func(m *catalog.Menu, ids map[string]uuid.UUID) {
			m.Products[0].Rules = append(m.Products[0].Rules, catalog.PriceRule{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 100,
				Conditions: []catalog.Condition{{Kind: catalog.Count, GroupID: ids["seafood"], N: 5}}}) // Nunca hay 5 (el máximo es 2).
		}, catalog.ProblemRuleNeverMatches, catalog.SeverityWarning},
		{"sucursal que deja de vender un producto inexistente", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Branches[uuid.NewV7()] = catalog.BranchAdjustments{DisabledProducts: map[uuid.UUID]bool{uuid.NewV7(): true}}
		}, catalog.ProblemBranchUnknownProduct, catalog.SeverityError},
		{"sucursal que cambia el precio de una regla inexistente", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Branches[uuid.NewV7()] = catalog.BranchAdjustments{PriceOverrides: map[uuid.UUID]int64{uuid.NewV7(): 100}}
		}, catalog.ProblemBranchOverrideUnknown, catalog.SeverityError},
		{"sucursal con un precio negativo", func(m *catalog.Menu, _ map[string]uuid.UUID) {
			m.Branches[uuid.NewV7()] = catalog.BranchAdjustments{PriceOverrides: map[uuid.UUID]int64{m.Products[0].Rules[0].ID: -5}}
		}, catalog.ProblemBranchOverrideBadPrice, catalog.SeverityError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			menu, ids := smallMenu()
			tc.breakIt(&menu, ids)
			problems := menu.Validate()
			if !slices.ContainsFunc(problems, func(p catalog.Problem) bool { return p.Code == tc.code && p.Severity == tc.severity }) {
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
	if len(problems) != 1 || problems[0].Code != catalog.ProblemVariantNotOffered || problems[0].VariantID != ids["kilo"] {
		t.Fatalf("problemas = %+v; se esperaba solo %s del kilo", problems, catalog.ProblemVariantNotOffered)
	}
	if catalog.HasErrors(problems) {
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
		g.Options = append(g.Options, catalog.Option{ID: uuid.NewV7(), Name: "Extra"})
	}
	_ = ids
	problems := menu.Validate()
	if !slices.ContainsFunc(problems, func(p catalog.Problem) bool { return p.Code == catalog.ProblemTooManyCombinations }) {
		t.Fatalf("se esperaba %s; problemas: %+v", catalog.ProblemTooManyCombinations, problems)
	}
}
