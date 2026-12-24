package httpapi

import (
	"testing" // Pruebas de Go.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/catalog"
)

// TestMenuNamesAreTrimmedAndControlCharactersRejected comprueba que el editor guarda los nombres del menú limpios
// (P-083): los espacios de las orillas se quitan en el producto, sus presentaciones, grupos y opciones; un nombre de
// solo espacios o con un carácter de control es un dato inválido con su JSON Pointer (no un 500 de PostgreSQL); y una
// descripción de solo espacios queda «sin descripción».
func TestMenuNamesAreTrimmedAndControlCharactersRejected(t *testing.T) {
	// input arma un producto válido de una presentación, un grupo y una opción; edit lo cambia antes de revisarlo.
	input := func(edit func(in *productInput)) productInput {
		blank := "   "
		in := productInput{CategoryID: uuid.NewV7(), Name: " Taco ", Description: &blank, StationKind: "hot",
			TaxProfileID: uuid.NewV7(), Active: true,
			Variants: []catalog.VariantDoc{{ID: uuid.NewV7(), Name: "\u00a0Pieza ", Unit: "piece"}},
			OptionGroups: []catalog.GroupDoc{{ID: uuid.NewV7(), Name: " Proteína", Min: 1, Max: 1,
				Options: []catalog.OptionDoc{{ID: uuid.NewV7(), Name: "Pastor\t"}}}},
			PriceRules: []catalog.RuleDoc{{ID: uuid.NewV7(), PriceCents: 2500}}}
		if edit != nil {
			edit(&in)
		}
		return in
	}

	t.Run("los nombres se guardan sin espacios en las orillas", func(t *testing.T) {
		p, errs := checkProductInput(input(nil))
		if len(errs) > 0 {
			t.Fatalf("errores inesperados: %+v", errs)
		}
		got := []string{p.Name, p.Description, p.Variants[0].Name, p.Groups[0].Name, p.Groups[0].Options[0].Name}
		want := []string{"Taco", "", "Pieza", "Proteína", "Pastor"}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("nombre %d = %q; se esperaba %q", i, got[i], want[i])
			}
		}
	})

	cases := []struct {
		name    string
		edit    func(in *productInput)
		pointer string
	}{
		{"producto de solo espacios", func(in *productInput) { in.Name = " \t " }, "/name"},
		{"presentación con un nulo", func(in *productInput) { in.Variants[0].Name = "Pie\x00za" }, "/variants/0/name"},
		{"grupo con un salto de línea", func(in *productInput) { in.OptionGroups[0].Name = "Pro\nteína" }, "/option_groups/0/name"},
		{"opción vacía", func(in *productInput) { in.OptionGroups[0].Options[0].Name = "" }, "/option_groups/0/options/0/name"},
		{"descripción con un nulo", func(in *productInput) { d := "Con\x00limón"; in.Description = &d }, "/description"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := checkProductInput(input(tc.edit))
			if len(errs) != 1 || errs[0].Pointer != tc.pointer {
				t.Fatalf("errores = %+v; se esperaba uno en %s", errs, tc.pointer)
			}
		})
	}
}
