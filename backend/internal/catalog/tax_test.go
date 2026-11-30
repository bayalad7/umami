// Pruebas de los perfiles de impuesto contra el catálogo c_TasaOCuota. Usan una parte del catálogo escrita aquí, con
// los mismos valores que la migración 00004 (que viene del archivo del SAT); la prueba de store
// TestTaxProfilesUseTheSATCatalogs hace lo mismo contra el catálogo completo en PostgreSQL.
package catalog

import (
	"slices"  // slices.ContainsFunc.
	"testing" // Pruebas de Go.
)

// satRates es una parte de c_TasaOCuota (catCFDI_V_4_20261120): IVA 0 % y 16 % fijos para traslado, IVA retenido
// de 0 a 16 % (solo retención), IEPS 26.5 % fijo, IEPS por cuota de 0 a 72.1605 e ISR retenido de 0 a 35 %.
var satRates = []TaxRate{
	{ID: 1, TaxCode: TaxIVA, FactorType: FactorRate, MaxMicros: 0, AllowsTransfer: true},
	{ID: 2, TaxCode: TaxIVA, FactorType: FactorRate, MaxMicros: 160000, AllowsTransfer: true},
	{ID: 3, TaxCode: TaxIVA, FactorType: FactorRate, IsRange: true, MinMicros: 0, MaxMicros: 160000, AllowsTransfer: false},
	{ID: 5, TaxCode: TaxIEPS, FactorType: FactorRate, MaxMicros: 265000, AllowsTransfer: true},
	{ID: 18, TaxCode: TaxIEPS, FactorType: FactorQuota, IsRange: true, MinMicros: 0, MaxMicros: 72160500, AllowsTransfer: true},
	{ID: 19, TaxCode: TaxISR, FactorType: FactorRate, IsRange: true, MinMicros: 0, MaxMicros: 350000, AllowsTransfer: false},
}

// line arma un renglón buscando su valor en el catálogo, como lo hará el editor; si no lo encuentra, deja RateID en 0.
func line(tax string, factor FactorType, micros int64) TaxLine {
	l := TaxLine{TaxCode: tax, FactorType: factor, RateMicros: micros}
	if r, ok := FindTaxRate(satRates, tax, factor, micros); ok {
		l.RateID = r.ID
	}
	return l
}

// TestTaxProfilesFollowTheSATCatalog: un perfil solo se puede guardar si cada impuesto que traslada está en
// c_TasaOCuota con ese factor y ese valor.
func TestTaxProfilesFollowTheSATCatalog(t *testing.T) {
	cases := []struct {
		name   string
		object string
		lines  []TaxLine
		want   ProblemCode // "" = sin problemas
	}{
		{"IVA 16 %: lo normal en un restaurante", TaxObjectSubject, []TaxLine{line(TaxIVA, FactorRate, 160000)}, ""},
		{"IVA 0 %", TaxObjectSubject, []TaxLine{line(TaxIVA, FactorRate, 0)}, ""},
		{"cerveza: IEPS 26.5 % e IVA 16 %", TaxObjectSubject, []TaxLine{line(TaxIEPS, FactorRate, 265000), line(TaxIVA, FactorRate, 160000)}, ""},
		{"IEPS por cuota dentro del rango", TaxObjectSubject, []TaxLine{line(TaxIEPS, FactorQuota, 1500000)}, ""},
		{"IVA exento, sin valor", TaxObjectSubject, []TaxLine{{TaxCode: TaxIVA, FactorType: FactorExempt}}, ""},
		{"no objeto de impuesto, sin impuestos", TaxObjectNotSubject, nil, ""},
		{"IVA 17 %: no existe", TaxObjectSubject, []TaxLine{line(TaxIVA, FactorRate, 170000)}, ProblemTaxRateNotInCatalog},
		{"tasa sin valor ni renglón", TaxObjectSubject, []TaxLine{{TaxCode: TaxIVA, FactorType: FactorRate}}, ProblemTaxLineInvalid},
		{"ISR exento: el ISR no se traslada ni exento", TaxObjectSubject, []TaxLine{{TaxCode: TaxISR, FactorType: FactorExempt}}, ProblemTaxRateNotInCatalog},
		{"IVA 8 % elegido con el renglón de 16 %", TaxObjectSubject, []TaxLine{{TaxCode: TaxIVA, FactorType: FactorRate, RateID: 2, RateMicros: 80000}}, ProblemTaxRateNotInCatalog},
		{"IVA 10 % con el renglón de IVA retenido: ese solo es para retener", TaxObjectSubject, []TaxLine{{TaxCode: TaxIVA, FactorType: FactorRate, RateID: 3, RateMicros: 100000}}, ProblemTaxRateNotInCatalog},
		{"ISR trasladado: el ISR solo se retiene", TaxObjectSubject, []TaxLine{{TaxCode: TaxISR, FactorType: FactorRate, RateID: 19, RateMicros: 100000}}, ProblemTaxRateNotInCatalog},
		{"IEPS por cuota fuera del rango", TaxObjectSubject, []TaxLine{{TaxCode: TaxIEPS, FactorType: FactorQuota, RateID: 18, RateMicros: 80000000}}, ProblemTaxRateNotInCatalog},
		{"exento con valor", TaxObjectSubject, []TaxLine{{TaxCode: TaxIVA, FactorType: FactorExempt, RateID: 2, RateMicros: 160000}}, ProblemTaxLineInvalid},
		{"el mismo impuesto dos veces", TaxObjectSubject, []TaxLine{line(TaxIVA, FactorRate, 160000), line(TaxIVA, FactorRate, 0)}, ProblemTaxLineDuplicate},
		{"«sí objeto» sin impuestos", TaxObjectSubject, nil, ProblemTaxProfileWithoutTaxes},
		{"«no objeto» con impuestos", TaxObjectNotSubject, []TaxLine{line(TaxIVA, FactorRate, 160000)}, ProblemTaxProfileNotSubjectTaxed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problems := ValidateTaxProfile(tc.object, tc.lines, satRates)
			if tc.want == "" {
				if len(problems) != 0 {
					t.Fatalf("problemas inesperados: %+v", problems)
				}
				return
			}
			if !slices.ContainsFunc(problems, func(p Problem) bool { return p.Code == tc.want }) {
				t.Fatalf("no se encontró %s; problemas: %+v", tc.want, problems)
			}
		})
	}
}

// TestFindTaxRatePrefersAFixedValue: si un valor está como fijo y también dentro de un rango, se elige el fijo (el
// renglón exacto del catálogo).
func TestFindTaxRatePrefersAFixedValue(t *testing.T) {
	rates := []TaxRate{
		{ID: 10, TaxCode: TaxIEPS, FactorType: FactorRate, IsRange: true, MinMicros: 0, MaxMicros: 300000, AllowsTransfer: true},
		{ID: 11, TaxCode: TaxIEPS, FactorType: FactorRate, MaxMicros: 265000, AllowsTransfer: true},
	}
	r, ok := FindTaxRate(rates, TaxIEPS, FactorRate, 265000)
	if !ok || r.ID != 11 {
		t.Fatalf("FindTaxRate = %+v, %v; se esperaba el renglón fijo 11", r, ok)
	}
	if got := formatMicros(265000); got != "0.265000" {
		t.Errorf("formatMicros(265000) = %q, se esperaba 0.265000", got)
	}
}

// TestFormatPercentWritesExactRates: el nombre de un perfil lleva la tasa exacta, sin redondear ni ceros de más.
func TestFormatPercentWritesExactRates(t *testing.T) {
	cases := map[int64]string{160000: "16 %", 0: "0 %", 155000: "15.5 %", 265000: "26.5 %", 1600000: "160 %", 304000: "30.4 %", 125: "0.0125 %"}
	for micros, want := range cases {
		if got := FormatPercent(micros); got != want {
			t.Errorf("FormatPercent(%d) = %q, se esperaba %q", micros, got, want)
		}
	}
}
