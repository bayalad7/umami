package catalog_test

import (
	"testing" // Pruebas de Go.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
)

// TestFromPriceFollowsWhatCanBeOrdered comprueba el «precio desde» en lo que los casos compartidos no alcanzan a cubrir
// (en los catálogos de ejemplo, lo agotado nunca es lo más barato y ninguna opción obligatoria tiene recargo). Prueba
// de tabla sobre la taquería, con lo agotado que pone cada caso en la sucursal centro:
//   - si se acaba la opción más barata, el precio sube a la siguiente que se puede pedir;
//   - un recargo obligatorio se suma: sin pastor ni suadero, el combo solo se arma con 3 de bistec (+$30.00);
//   - si lo agotado no deja ninguna combinación, no hay «precio desde» (nulo), aunque el producto no esté agotado.
func TestFromPriceFollowsWhatCanBeOrdered(t *testing.T) {
	cases := []struct {
		name    string
		options [][3]string // Opciones agotadas en el centro: {producto, grupo, opción}.
		product string
		want    int64
		wantOK  bool
	}{
		{"nada agotado: taco de pastor", nil, "taco", 2500, true},
		{"sin pastor, el siguiente más barato es suadero", [][3]string{{"taco", "protein", "pastor"}}, "taco", 3000, true},
		{"sin pastor ni suadero, el combo lleva bistec con recargo",
			[][3]string{{"combo_taquero", "tacos", "pastor"}, {"combo_taquero", "tacos", "suadero"}}, "combo_taquero", 12000 + 3*1000, true},
		{"sin refresco, la bebida es agua fresca (+$10.00)", [][3]string{{"combo_taquero", "drink", "refresco"}}, "combo_taquero", 13000, true},
		{"sin pastor ni bistec la torta chica no se vende: queda la grande de milanesa",
			[][3]string{{"torta", "protein", "pastor"}, {"torta", "protein", "bistec"}}, "torta", 9500, true},
		{"sin ninguna proteína, el taco no tiene precio desde",
			[][3]string{{"taco", "protein", "pastor"}, {"taco", "protein", "bistec"}, {"taco", "protein", "suadero"}}, "taco", 0, false},
	}
	for _, tc := range cases {
		e, centro := soldOutTaqueria(t, nil, tc.options)
		got, ok, err := e.menu.FromPrice(centro, e.keys.ID(catalogfile.ProductKey(tc.product)))
		if err != nil {
			t.Fatalf("%s: error inesperado %v", tc.name, err)
		}
		if ok != tc.wantOK || got != tc.want {
			t.Errorf("%s: FromPrice = (%d, %v), se esperaba (%d, %v)", tc.name, got, ok, tc.want, tc.wantOK)
		}
	}
}

// TestFromPriceSkipsAmbiguousAndTooManyCombinations comprueba dos bordes con productos armados a mano:
//   - una combinación con dos reglas a la vez no se puede pedir (Quote responde AMBIGUOUS_RULES), así que su precio no
//     cuenta aunque sea el más bajo;
//   - un producto con más combinaciones de las que se revisan (MaxCombinations) no tiene «precio desde», en lugar de
//     mostrar uno que podría ser falso.
func TestFromPriceSkipsAmbiguousAndTooManyCombinations(t *testing.T) {
	newID := uuid.NewV7 // En Go 1.27, uuid.NewV7 no devuelve error: siempre da un id nuevo.
	variant, group := newID(), newID()
	cheap, pricey := newID(), newID()
	// Elegir «barata» cumple dos reglas (la de $10.00 y la que no pide nada, de $50.00): es ambigua y no se vende.
	// Elegir «cara» solo cumple la de $50.00.
	ambiguous := catalog.Product{ID: newID(), Name: "Ambiguo", Active: true,
		Variants: []catalog.Variant{{ID: variant, Name: "Única"}},
		Groups: []catalog.OptionGroup{{ID: group, Name: "Opción", Min: 1, Max: 1,
			Options: []catalog.Option{{ID: cheap, Name: "barata"}, {ID: pricey, Name: "cara"}}}},
		Rules: []catalog.PriceRule{
			{ID: newID(), PriceCents: 1000, Conditions: []catalog.Condition{{Kind: catalog.Includes, GroupID: group, OptionID: cheap}}},
			{ID: newID(), PriceCents: 5000},
		},
	}

	// 25 opciones que se pueden repetir hasta 6 veces: más de 200 000 formas de terminar el grupo.
	bigGroup := catalog.OptionGroup{ID: newID(), Name: "Muchas", Min: 1, Max: 6, AllowRepeats: true}
	for range 25 {
		bigGroup.Options = append(bigGroup.Options, catalog.Option{ID: newID(), Name: "opción"})
	}
	huge := catalog.Product{ID: newID(), Name: "Enorme", Active: true,
		Variants: []catalog.Variant{{ID: newID(), Name: "Única"}},
		Groups:   []catalog.OptionGroup{bigGroup},
		Rules:    []catalog.PriceRule{{ID: newID(), PriceCents: 1000}},
	}

	menu := catalog.Menu{Products: []catalog.Product{ambiguous, huge}}
	if got, ok, err := menu.FromPrice(uuid.Nil(), ambiguous.ID); err != nil || !ok || got != 5000 {
		t.Errorf("ambigua: FromPrice = (%d, %v, %v), se esperaba (5000, true, nil)", got, ok, err)
	}
	if got, ok, err := menu.FromPrice(uuid.Nil(), huge.ID); err != nil || ok {
		t.Errorf("demasiadas combinaciones: FromPrice = (%d, %v, %v), se esperaba (0, false, nil)", got, ok, err)
	}
}
