package catalog

import (
	"testing"

	"uuid"
)

// TestPlanProductSaveKeepsReplacesAndArchives comprueba el plan de un guardado con una tabla de reglas: el mismo id y
// la misma forma conserva la regla (solo el precio); el mismo id con otras condiciones crea una regla nueva y reemplaza a
// la activa; un id nuevo es una regla nueva; una regla activa que no viene se desactiva; y una inactiva con el mismo id
// y la misma forma vuelve (así restaurar una versión reactiva las reglas por id). También que lo vigente que no viene se
// archiva.
func TestPlanProductSaveKeepsReplacesAndArchives(t *testing.T) {
	liter, kilo := uuid.NewV7(), uuid.NewV7()
	seafood, pescado, pulpo, camaron := uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	heat := uuid.NewV7()
	inc := func(o uuid.UUID) Condition { return Condition{Kind: Includes, GroupID: seafood, OptionID: o} }
	one := Condition{Kind: Count, GroupID: seafood, N: 1}
	fish := PriceRule{ID: uuid.NewV7(), VariantID: liter, PriceCents: 23000, Conditions: []Condition{inc(pescado), one}}
	octopus := PriceRule{ID: uuid.NewV7(), VariantID: liter, PriceCents: 30000, Conditions: []Condition{inc(pulpo), one}}
	mixed := PriceRule{ID: uuid.NewV7(), VariantID: liter, PriceCents: 32000, Conditions: []Condition{{Kind: CountAtLeast, GroupID: seafood, N: 2}}}
	oldKilo := PriceRule{ID: uuid.NewV7(), VariantID: kilo, PriceCents: 69000, Conditions: []Condition{inc(pescado), one}}

	current := Product{ID: uuid.NewV7(), Name: "Ceviche",
		Variants: []Variant{{ID: liter, Name: "Litro"}, {ID: kilo, Name: "Kilo"}},
		Groups: []OptionGroup{
			{ID: seafood, Options: []Option{{ID: pescado}, {ID: pulpo}, {ID: camaron}}},
			{ID: heat, Options: []Option{{ID: uuid.NewV7()}}},
		},
		Rules: []PriceRule{fish, octopus, mixed}}
	history := ProductHistory{Current: current, Rules: map[uuid.UUID]RuleRecord{
		fish.ID: {fish, true}, octopus.ID: {octopus, true}, mixed.ID: {mixed, true}, oldKilo.ID: {oldKilo, false}}}

	// El documento: sin el kilo, sin el camarón y sin el grupo de picor; el pescado sube de precio y con las condiciones
	// en otro orden; el pulpo cambia de condiciones; la regla del mixto no viene; regresa la regla vieja del kilo (que
	// quedaría huérfana sin el kilo, pero eso lo dice Validate, no el plan); y hay una regla nueva.
	fishUp := fish
	fishUp.PriceCents, fishUp.Conditions = 24000, []Condition{one, inc(pescado)}
	octopusChanged := octopus
	octopusChanged.Conditions = []Condition{inc(pulpo)}
	brandNew := PriceRule{ID: uuid.NewV7(), VariantID: liter, PriceCents: 35000, Conditions: []Condition{{Kind: Count, GroupID: seafood, N: 3}}}
	input := Product{ID: current.ID, Name: "Ceviche",
		Variants: []Variant{{ID: liter, Name: "Litro"}},
		Groups:   []OptionGroup{{ID: seafood, Options: []Option{{ID: pescado}, {ID: pulpo}}}},
		Rules:    []PriceRule{fishUp, octopusChanged, oldKilo, brandNew}}

	plan := PlanProductSave(history, input)
	if len(plan.ArchiveVariants) != 1 || plan.ArchiveVariants[0] != kilo {
		t.Errorf("presentaciones archivadas = %v, se esperaba el kilo", plan.ArchiveVariants)
	}
	if len(plan.ArchiveGroups) != 1 || plan.ArchiveGroups[0] != heat {
		t.Errorf("grupos archivados = %v, se esperaba el picor", plan.ArchiveGroups)
	}
	// El camarón y la opción del picor (el grupo se archiva, sus opciones también salen del documento).
	if len(plan.ArchiveOptions) != 2 || plan.ArchiveOptions[0] != camaron {
		t.Errorf("opciones archivadas = %v", plan.ArchiveOptions)
	}
	if len(plan.KeptRules) != 2 || plan.KeptRules[0].ID != fish.ID || plan.KeptRules[0].PriceCents != 24000 || plan.KeptRules[1].ID != oldKilo.ID {
		t.Errorf("reglas conservadas = %+v; se esperaban el pescado (a $240.00) y la del kilo", plan.KeptRules)
	}
	if len(plan.Replacements) != 1 || plan.Replacements[0].Old != octopus.ID || plan.Replacements[0].New == octopus.ID {
		t.Fatalf("reemplazos = %+v; se esperaba el pulpo con un id nuevo", plan.Replacements)
	}
	if len(plan.NewRules) != 2 || plan.NewRules[0].ID != plan.Replacements[0].New || plan.NewRules[1].ID != brandNew.ID {
		t.Errorf("reglas nuevas = %+v", plan.NewRules)
	}
	if plan.Product.Rules[1].ID != plan.Replacements[0].New || input.Rules[1].ID != octopus.ID {
		t.Error("el producto final no trae el id nuevo del pulpo, o se cambió el documento del editor")
	}
	if len(plan.DeactivateRules) != 1 || plan.DeactivateRules[0] != mixed.ID {
		t.Errorf("reglas desactivadas = %v, se esperaba el mixto", plan.DeactivateRules)
	}
}

// TestPlanProductSaveForANewProduct comprueba que un producto nuevo (sin historia) no archiva ni reemplaza nada: todas
// sus reglas son nuevas con los ids que puso el cliente.
func TestPlanProductSaveForANewProduct(t *testing.T) {
	v := uuid.NewV7()
	r := PriceRule{ID: uuid.NewV7(), VariantID: v, PriceCents: 3500}
	plan := PlanProductSave(ProductHistory{}, Product{Name: "Refresco", Variants: []Variant{{ID: v}}, Rules: []PriceRule{r}})
	if len(plan.NewRules) != 1 || plan.NewRules[0].ID != r.ID || len(plan.KeptRules)+len(plan.Replacements)+len(plan.DeactivateRules)+
		len(plan.ArchiveVariants)+len(plan.ArchiveGroups)+len(plan.ArchiveOptions) != 0 {
		t.Errorf("plan = %+v", plan)
	}
}

// TestPlanProductSaveMarksRenamedPieces comprueba que el plan anota las piezas que siguen con otro nombre (P-080): las
// dos presentaciones que intercambian sus nombres y la opción renombrada, y no las que conservan el suyo ni las que se
// archivan.
func TestPlanProductSaveMarksRenamedPieces(t *testing.T) {
	small, large, gone := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	flavor, jamaica, horchata := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	current := Product{ID: uuid.NewV7(), Name: "Agua fresca",
		Variants: []Variant{{ID: small, Name: "Chica"}, {ID: large, Name: "Grande"}, {ID: gone, Name: "Jarra"}},
		Groups:   []OptionGroup{{ID: flavor, Name: "Sabor", Options: []Option{{ID: jamaica, Name: "Jamaica"}, {ID: horchata, Name: "Horchata"}}}}}
	input := Product{ID: current.ID, Name: "Agua fresca",
		Variants: []Variant{{ID: small, Name: "Grande"}, {ID: large, Name: "Chica"}},
		Groups:   []OptionGroup{{ID: flavor, Name: "Sabor", Options: []Option{{ID: jamaica, Name: "Jamaica"}, {ID: horchata, Name: "Horchata de arroz"}}}}}

	plan := PlanProductSave(ProductHistory{Current: current}, input)
	if len(plan.RenameVariants) != 2 || plan.RenameVariants[0] != small || plan.RenameVariants[1] != large {
		t.Errorf("presentaciones renombradas = %v; se esperaban la chica y la grande", plan.RenameVariants)
	}
	if len(plan.RenameGroups) != 0 {
		t.Errorf("grupos renombrados = %v; el sabor conserva su nombre", plan.RenameGroups)
	}
	if len(plan.RenameOptions) != 1 || plan.RenameOptions[0] != horchata {
		t.Errorf("opciones renombradas = %v; se esperaba la horchata", plan.RenameOptions)
	}
	if len(plan.ArchiveVariants) != 1 || plan.ArchiveVariants[0] != gone {
		t.Errorf("presentaciones archivadas = %v; se esperaba la jarra", plan.ArchiveVariants)
	}
}
