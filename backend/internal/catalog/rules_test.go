// Pruebas con nombre de las reglas de precio: cada una dice qué regla de negocio demuestra (ADR-0022). Usan los
// catálogos de ejemplo y, donde hace falta un menú mal armado, uno chico escrito aquí.
package catalog_test

import (
	"encoding/json" // json.Number para catalog.QuantityFromJSON.
	"errors"        // errors.As.
	"testing"
	"time" // El límite de tiempo de un cálculo grande.       // Pruebas de Go.
	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/catalog"
)

// codeOf devuelve el código de un *Error, o "" si el error es de otro tipo o es nil.
func codeOf(err error) catalog.ErrorCode {
	var perr *catalog.Error
	if errors.As(err, &perr) {
		return perr.Code
	}
	return ""
}

// TestMixedSeafoodUsesMixtoPrice: en El Machín, dos o más mariscos cuestan lo de la fila «Mixto», sin importar
// cuáles; uno solo cuesta lo de su fila.
func TestMixedSeafoodUsesMixtoPrice(t *testing.T) {
	e := loadExample(t, examplesDir+"/el-machin")
	cases := []struct {
		name    string
		seafood []string
		want    int64
	}{
		{"pescado solo: su fila", []string{"pescado"}, 23000},
		{"pescado y pulpo: Mixto", []string{"pescado", "pulpo"}, 32000},
		{"tres mariscos: también Mixto", []string{"pescado", "pulpo", "camaron_cocido_en_agua"}, 32000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := e.quote(t, "ceviche", "", "liter", map[string][]string{"seafood": tc.seafood}, 1)
			if err != nil || got.UnitPriceCents != tc.want {
				t.Fatalf("= %d, %v; se esperaba %d", got.UnitPriceCents, err, tc.want)
			}
		})
	}
}

// TestBranchOverrideChangesOnlyTheAmount: una sucursal puede cambiar el precio de una regla, pero la regla que se
// aplica es la misma (las condiciones no cambian) y los recargos se suman igual.
func TestBranchOverrideChangesOnlyTheAmount(t *testing.T) {
	e := loadExample(t, examplesDir+"/taqueria")
	center, err := e.quote(t, "taco", "centro", "", map[string][]string{"protein": {"pastor"}, "extras": {"queso"}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	north, err := e.quote(t, "taco", "norte", "", map[string][]string{"protein": {"pastor"}, "extras": {"queso"}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if center.RuleID != north.RuleID {
		t.Error("el ajuste de la sucursal cambió la regla aplicada; solo debe cambiar el importe")
	}
	// Centro: 25.00 + 10.00 de queso. Norte: 28.00 (su precio) + 10.00.
	if center.UnitPriceCents != 3500 || north.UnitPriceCents != 3800 {
		t.Errorf("centro = %d, norte = %d; se esperaba 3500 y 3800", center.UnitPriceCents, north.UnitPriceCents)
	}
}

// TestRepeatedOptionsAllowedOnlyWhenGroupSaysSo: «3 tacos de pastor» vale en el combo (allow_repeats), pero el
// mismo marisco dos veces en un ceviche no.
func TestRepeatedOptionsAllowedOnlyWhenGroupSaysSo(t *testing.T) {
	taqueria := loadExample(t, examplesDir+"/taqueria")
	got, err := taqueria.quote(t, "combo_taquero", "", "",
		map[string][]string{"tacos": {"bistec", "bistec", "bistec"}, "drink": {"refresco"}}, 1)
	// Combo $120.00 + 3 × $10.00 de recargo del bistec: los recargos de una opción repetida se suman cada vez.
	if err != nil || got.UnitPriceCents != 15000 {
		t.Fatalf("combo con tres de bistec = %d, %v; se esperaba 15000", got.UnitPriceCents, err)
	}
	machin := loadExample(t, examplesDir+"/el-machin")
	_, err = machin.quote(t, "ceviche", "", "liter", map[string][]string{"seafood": {"pescado", "pescado"}}, 1)
	if codeOf(err) != catalog.ErrDuplicateOption {
		t.Fatalf("pescado dos veces en el ceviche: err = %v, se esperaba %s", err, catalog.ErrDuplicateOption)
	}
}

// TestUnpricedCombinationIsNotOffered: «solo se ofrece lo que tiene precio». El aguachile mariposa no tiene fila de
// pulpo solo: no se vende así (NOT_OFFERED), aunque el pulpo sí entra en el «Mixto».
func TestUnpricedCombinationIsNotOffered(t *testing.T) {
	e := loadExample(t, examplesDir+"/el-machin")
	options := map[string][]string{"flavor": {"rojo"}, "heat": {"1"}}
	options["seafood"] = []string{"pulpo"}
	if _, err := e.quote(t, "aguachile_mariposa", "", "liter", options, 1); codeOf(err) != catalog.ErrNotOffered {
		t.Fatalf("pulpo solo: err = %v, se esperaba %s", err, catalog.ErrNotOffered)
	}
	options["seafood"] = []string{"pulpo", "pescado"}
	if got, err := e.quote(t, "aguachile_mariposa", "", "liter", options, 1); err != nil || got.UnitPriceCents != 32000 {
		t.Fatalf("pulpo con pescado = %d, %v; se esperaba 32000 (Mixto)", got.UnitPriceCents, err)
	}
}

// TestErrorsFollowReferenceOrder: si una petición tiene varios problemas, se devuelve el primero en el orden de la
// calculadora de referencia (producto → sucursal → cantidad → presentación → grupos y opciones → regla). Así el
// servidor y la vista previa de las apps dan el mismo error.
func TestErrorsFollowReferenceOrder(t *testing.T) {
	e := loadExample(t, examplesDir+"/taqueria")
	cases := []struct {
		name     string
		product  string
		branch   string
		variant  string
		quantity int
		want     catalog.ErrorCode
	}{
		{"sucursal desconocida antes que cantidad inválida", "taco", "sur", "", 0, catalog.ErrUnknownBranch},
		{"producto que la sucursal no vende antes que cantidad inválida", "combo_taquero", "norte", "", 0, catalog.ErrNotOffered},
		{"cantidad inválida antes que presentación faltante", "agua_fresca", "", "", 0, catalog.ErrInvalidQuantity},
		{"presentación faltante antes que la opción obligatoria", "agua_fresca", "", "", 1, catalog.ErrMissingVariant},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := e.quote(t, tc.product, tc.branch, tc.variant, nil, tc.quantity)
			if codeOf(err) != tc.want {
				t.Fatalf("err = %v, se esperaba %s", err, tc.want)
			}
		})
	}
}

// TestAmbiguousRulesAreReported: si dos reglas coinciden con la misma combinación, el menú está mal armado. Quote no
// elige una (el precio dependería del orden en que se escribieron): da AMBIGUOUS_RULES con las dos reglas.
func TestAmbiguousRulesAreReported(t *testing.T) {
	menu, ids := smallMenu()
	// Una segunda regla que también coincide con «pescado» en el litro.
	p := &menu.Products[0]
	p.Rules = append(p.Rules, catalog.PriceRule{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 99900})
	_, err := menu.Quote(catalog.QuoteRequest{ProductID: p.ID, VariantID: ids["liter"], Quantity: 1,
		Selections: map[uuid.UUID][]uuid.UUID{ids["seafood"]: {ids["pescado"]}}})
	var perr *catalog.Error
	if !errors.As(err, &perr) || perr.Code != catalog.ErrAmbiguousRules || len(perr.RuleIDs) != 2 {
		t.Fatalf("err = %v, se esperaba %s con dos reglas", err, catalog.ErrAmbiguousRules)
	}
}

// TestInactiveProductIsNotOffered: un producto que se quitó del menú por ahora no se vende.
func TestInactiveProductIsNotOffered(t *testing.T) {
	menu, ids := smallMenu()
	menu.Products[0].Active = false
	_, err := menu.Quote(catalog.QuoteRequest{ProductID: menu.Products[0].ID, VariantID: ids["liter"], Quantity: 1,
		Selections: map[uuid.UUID][]uuid.UUID{ids["seafood"]: {ids["pescado"]}}})
	if codeOf(err) != catalog.ErrNotOffered {
		t.Fatalf("err = %v, se esperaba %s", err, catalog.ErrNotOffered)
	}
}

// TestQuantityFromJSONAcceptsOnlyPositiveIntegers: la cantidad que llega en una petición tiene que ser un entero de 1
// a MaxQuantity; «1.5», «0», un texto o una cantidad enorme (que desbordaría el total) son INVALID_QUANTITY.
func TestQuantityFromJSONAcceptsOnlyPositiveIntegers(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"1", 1, true}, {"12", 12, true}, {"999", 999, true}, {"0", 0, false}, {"-1", 0, false}, {"1.5", 0, false},
		{"1e2", 0, false}, {"1000", 0, false}, {"9223372036854775807", 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got, err := catalog.QuantityFromJSON(json.Number(tc.in))
			if tc.ok != (err == nil) || got != tc.want {
				t.Fatalf("QuantityFromJSON(%q) = %d, %v", tc.in, got, err)
			}
			if !tc.ok && codeOf(err) != catalog.ErrInvalidQuantity {
				t.Fatalf("err = %v, se esperaba %s", err, catalog.ErrInvalidQuantity)
			}
		})
	}
}

// smallMenu arma un menú chico de un ceviche con litro y kilo, un grupo de mariscos (pescado o pulpo, 1 a 2) y tres
// reglas: litro con pescado, litro con pulpo y litro con dos mariscos. El kilo no tiene precio. Devuelve los ids por
// nombre para usarlos en las pruebas.
func smallMenu() (catalog.Menu, map[string]uuid.UUID) {
	ids := map[string]uuid.UUID{}
	for _, k := range []string{"product", "liter", "kilo", "seafood", "pescado", "pulpo"} {
		ids[k] = uuid.NewV7()
	}
	group := catalog.OptionGroup{ID: ids["seafood"], Name: "Marisco", Min: 1, Max: 2, Options: []catalog.Option{
		{ID: ids["pescado"], Name: "Pescado"}, {ID: ids["pulpo"], Name: "Pulpo"},
	}}
	product := catalog.Product{ID: ids["product"], Name: "Ceviche", Active: true,
		Variants: []catalog.Variant{{ID: ids["liter"], Name: "Litro"}, {ID: ids["kilo"], Name: "Kilo"}},
		Groups:   []catalog.OptionGroup{group},
		Rules: []catalog.PriceRule{
			{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 23000, Conditions: []catalog.Condition{
				{Kind: catalog.Includes, GroupID: ids["seafood"], OptionID: ids["pescado"]}, {Kind: catalog.Count, GroupID: ids["seafood"], N: 1}}},
			{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 30000, Conditions: []catalog.Condition{
				{Kind: catalog.Includes, GroupID: ids["seafood"], OptionID: ids["pulpo"]}, {Kind: catalog.Count, GroupID: ids["seafood"], N: 1}}},
			{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 32000, Conditions: []catalog.Condition{
				{Kind: catalog.CountAtLeast, GroupID: ids["seafood"], N: 2}}},
		},
	}
	return catalog.Menu{Products: []catalog.Product{product}, Branches: map[uuid.UUID]catalog.BranchAdjustments{}}, ids
}

// TestOfferedOptionsStopsOnTooManyCombinations: con un grupo enorme, OfferedOptions no deja al servidor calculando:
// devuelve ErrTooManyCombinations.
func TestOfferedOptionsStopsOnTooManyCombinations(t *testing.T) {
	menu, ids := smallMenu()
	g := &menu.Products[0].Groups[0]
	g.AllowRepeats, g.Max = true, 10
	for range 18 {
		g.Options = append(g.Options, catalog.Option{ID: uuid.NewV7(), Name: "Extra"})
	}
	_, err := menu.OfferedOptions(catalog.QuoteRequest{ProductID: ids["product"], VariantID: ids["kilo"]})
	if !errors.Is(err, catalog.ErrTooManyCombinations) {
		t.Fatalf("err = %v, se esperaba ErrTooManyCombinations", err)
	}
}

// TestChooseAllGroupIsNotAHang: un grupo donde hay que elegir TODAS las opciones tiene una sola forma de completarse,
// pero sin abandonar las ramas que ya no llegan al mínimo obligaba a recorrer 2^n (con 50 opciones no terminaba nunca, y
// lo llama el menú público con SoldOut). Se revisa también el mínimo de 49, donde sobra una.
func TestChooseAllGroupIsNotAHang(t *testing.T) {
	for _, tc := range []struct{ options, min int }{{50, 50}, {50, 49}} {
		group := catalog.OptionGroup{ID: uuid.NewV7(), Name: "Todo", Min: tc.min, Max: 50}
		for range tc.options {
			group.Options = append(group.Options, catalog.Option{ID: uuid.NewV7()})
		}
		variant := catalog.Variant{ID: uuid.NewV7(), Name: "Única"}
		p := catalog.Product{ID: uuid.NewV7(), Name: "Paquete", Active: true, Variants: []catalog.Variant{variant},
			Groups: []catalog.OptionGroup{group}, Rules: []catalog.PriceRule{{ID: uuid.NewV7(), PriceCents: 10000}}}
		menu := catalog.Menu{Products: []catalog.Product{p}}

		// En otra goroutine y con límite de tiempo: si vuelve el error, la prueba falla en 10 segundos en vez de
		// quedarse calculando. El canal lleva capacidad 1 para que la goroutine no se quede esperando a nadie.
		type result struct {
			offered int
			err     error
			soldOut bool
		}
		done := make(chan result, 1)
		go func() {
			o, err := menu.OfferedOptions(catalog.QuoteRequest{ProductID: p.ID})
			done <- result{len(o.Options[group.ID]), err, menu.SoldOut(uuid.Nil(), p.ID)}
		}()
		select {
		case r := <-done:
			if r.err != nil || r.offered != tc.options || r.soldOut {
				t.Errorf("elegir %d de %d: ofrecidas %d, agotado %v, err %v", tc.min, tc.options, r.offered, r.soldOut, r.err)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("elegir %d de %d: sigue calculando después de 10 segundos", tc.min, tc.options)
		}
	}
}
