// Pruebas con nombre de las reglas de precio: cada una dice qué regla de negocio demuestra (ADR-0022). Usan los
// catálogos de ejemplo y, donde hace falta un menú mal armado, uno chico escrito aquí.
package catalog

import (
	"encoding/json" // json.Number para QuantityFromJSON.
	"errors"        // errors.As.
	"testing"       // Pruebas de Go.
	"uuid"          // Ids.
)

// quote es un atajo de las pruebas: cotiza con las llaves del JSON en lugar de ids.
func (e *example) quote(t *testing.T, product, branch, variant string, options map[string][]string, quantity int) (Quote, error) {
	t.Helper()
	c := jsonCase{}
	c.Input.Product, c.Input.Options = product, options
	if branch != "" {
		c.Input.Branch = &branch
	}
	if variant != "" {
		c.Input.Variant = &variant
	}
	req, err := e.request(c)
	if err != nil {
		t.Fatal(err)
	}
	req.Quantity = quantity
	return e.menu.Quote(req)
}

// codeOf devuelve el código de un *Error, o "" si el error es de otro tipo o es nil.
func codeOf(err error) ErrorCode {
	var perr *Error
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
	if codeOf(err) != ErrDuplicateOption {
		t.Fatalf("pescado dos veces en el ceviche: err = %v, se esperaba %s", err, ErrDuplicateOption)
	}
}

// TestUnpricedCombinationIsNotOffered: «solo se ofrece lo que tiene precio». El aguachile mariposa no tiene fila de
// pulpo solo: no se vende así (NOT_OFFERED), aunque el pulpo sí entra en el «Mixto».
func TestUnpricedCombinationIsNotOffered(t *testing.T) {
	e := loadExample(t, examplesDir+"/el-machin")
	options := map[string][]string{"flavor": {"rojo"}, "heat": {"1"}}
	options["seafood"] = []string{"pulpo"}
	if _, err := e.quote(t, "aguachile_mariposa", "", "liter", options, 1); codeOf(err) != ErrNotOffered {
		t.Fatalf("pulpo solo: err = %v, se esperaba %s", err, ErrNotOffered)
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
		want     ErrorCode
	}{
		{"sucursal desconocida antes que cantidad inválida", "taco", "sur", "", 0, ErrUnknownBranch},
		{"producto que la sucursal no vende antes que cantidad inválida", "combo_taquero", "norte", "", 0, ErrNotOffered},
		{"cantidad inválida antes que presentación faltante", "agua_fresca", "", "", 0, ErrInvalidQuantity},
		{"presentación faltante antes que la opción obligatoria", "agua_fresca", "", "", 1, ErrMissingVariant},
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
	p.Rules = append(p.Rules, PriceRule{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 99900})
	_, err := menu.Quote(QuoteRequest{ProductID: p.ID, VariantID: ids["liter"], Quantity: 1,
		Selections: map[uuid.UUID][]uuid.UUID{ids["seafood"]: {ids["pescado"]}}})
	var perr *Error
	if !errors.As(err, &perr) || perr.Code != ErrAmbiguousRules || len(perr.RuleIDs) != 2 {
		t.Fatalf("err = %v, se esperaba %s con dos reglas", err, ErrAmbiguousRules)
	}
}

// TestInactiveProductIsNotOffered: un producto que se quitó del menú por ahora no se vende.
func TestInactiveProductIsNotOffered(t *testing.T) {
	menu, ids := smallMenu()
	menu.Products[0].Active = false
	_, err := menu.Quote(QuoteRequest{ProductID: menu.Products[0].ID, VariantID: ids["liter"], Quantity: 1,
		Selections: map[uuid.UUID][]uuid.UUID{ids["seafood"]: {ids["pescado"]}}})
	if codeOf(err) != ErrNotOffered {
		t.Fatalf("err = %v, se esperaba %s", err, ErrNotOffered)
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
			got, err := QuantityFromJSON(json.Number(tc.in))
			if tc.ok != (err == nil) || got != tc.want {
				t.Fatalf("QuantityFromJSON(%q) = %d, %v", tc.in, got, err)
			}
			if !tc.ok && codeOf(err) != ErrInvalidQuantity {
				t.Fatalf("err = %v, se esperaba %s", err, ErrInvalidQuantity)
			}
		})
	}
}

// smallMenu arma un menú chico de un ceviche con litro y kilo, un grupo de mariscos (pescado o pulpo, 1 a 2) y tres
// reglas: litro con pescado, litro con pulpo y litro con dos mariscos. El kilo no tiene precio. Devuelve los ids por
// nombre para usarlos en las pruebas.
func smallMenu() (Menu, map[string]uuid.UUID) {
	ids := map[string]uuid.UUID{}
	for _, k := range []string{"product", "liter", "kilo", "seafood", "pescado", "pulpo"} {
		ids[k] = uuid.NewV7()
	}
	group := OptionGroup{ID: ids["seafood"], Name: "Marisco", Min: 1, Max: 2, Options: []Option{
		{ID: ids["pescado"], Name: "Pescado"}, {ID: ids["pulpo"], Name: "Pulpo"},
	}}
	product := Product{ID: ids["product"], Name: "Ceviche", Active: true,
		Variants: []Variant{{ID: ids["liter"], Name: "Litro"}, {ID: ids["kilo"], Name: "Kilo"}},
		Groups:   []OptionGroup{group},
		Rules: []PriceRule{
			{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 23000, Conditions: []Condition{
				{Kind: Includes, GroupID: ids["seafood"], OptionID: ids["pescado"]}, {Kind: Count, GroupID: ids["seafood"], N: 1}}},
			{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 30000, Conditions: []Condition{
				{Kind: Includes, GroupID: ids["seafood"], OptionID: ids["pulpo"]}, {Kind: Count, GroupID: ids["seafood"], N: 1}}},
			{ID: uuid.NewV7(), VariantID: ids["liter"], PriceCents: 32000, Conditions: []Condition{
				{Kind: CountAtLeast, GroupID: ids["seafood"], N: 2}}},
		},
	}
	return Menu{Products: []Product{product}, Branches: map[uuid.UUID]BranchAdjustments{}}, ids
}

// TestOfferedOptionsStopsOnTooManyCombinations: con un grupo enorme, OfferedOptions no deja al servidor calculando:
// devuelve ErrTooManyCombinations.
func TestOfferedOptionsStopsOnTooManyCombinations(t *testing.T) {
	menu, ids := smallMenu()
	g := &menu.Products[0].Groups[0]
	g.AllowRepeats, g.Max = true, 10
	for range 18 {
		g.Options = append(g.Options, Option{ID: uuid.NewV7(), Name: "Extra"})
	}
	_, err := menu.OfferedOptions(QuoteRequest{ProductID: ids["product"], VariantID: ids["kilo"]})
	if !errors.Is(err, ErrTooManyCombinations) {
		t.Fatalf("err = %v, se esperaba ErrTooManyCombinations", err)
	}
}
