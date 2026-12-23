package catalog

import (
	"fmt"     // fmt.Sprintf para los mensajes.
	"strings" // strings.TrimRight para quitar los ceros de más de un porcentaje.
	"uuid"    // El id de un perfil.
)

// FactorType es el tipo de factor de un impuesto: clave del catálogo c_TipoFactor del SAT.
type FactorType string

// Los tres tipos de factor del SAT, escritos como van en el CFDI.
const (
	FactorRate   FactorType = "Tasa"   // Un porcentaje del importe (IVA 16 %).
	FactorQuota  FactorType = "Cuota"  // Una cantidad por unidad (IEPS por litro).
	FactorExempt FactorType = "Exento" // No se cobra el impuesto.
)

// Claves de c_Impuesto que usa Umami por su nombre.
const (
	TaxISR  = "001"
	TaxIVA  = "002"
	TaxIEPS = "003"
)

// TaxObjectNotSubject y TaxObjectSubject son las dos claves de c_ObjetoImp que valida ValidateTaxProfile: 01 «no
// objeto de impuesto» y 02 «sí objeto de impuesto». Las demás (03 a 08) son casos especiales que se revisan al
// facturar (sesión 3.1).
const (
	TaxObjectNotSubject = "01"
	TaxObjectSubject    = "02"
)

// TaxRate es un renglón del catálogo c_TasaOCuota del SAT: un valor fijo o un rango permitido para un impuesto y un
// tipo de factor. Los valores van en millonésimas enteras (0.160000 = 160000), sin decimales (ADR-0012).
type TaxRate struct {
	ID         int32
	TaxCode    string
	FactorType FactorType
	// IsRange: si es verdadero, se permite cualquier valor de MinMicros a MaxMicros; si es falso, solo MaxMicros.
	IsRange              bool
	MinMicros, MaxMicros int64
	// AllowsTransfer dice si el valor sirve para trasladar el impuesto (el perfil de un producto solo traslada).
	AllowsTransfer bool
}

// allows dice si el renglón permite ese valor.
func (r TaxRate) allows(micros int64) bool {
	if r.IsRange {
		return micros >= r.MinMicros && micros <= r.MaxMicros
	}
	return micros == r.MaxMicros
}

// TaxLine es un impuesto que traslada un perfil: impuesto, tipo de factor y, si no es Exento, el renglón del
// catálogo y el valor.
type TaxLine struct {
	TaxCode    string
	FactorType FactorType
	// RateID es el renglón de c_TasaOCuota (0 si es Exento).
	RateID int32
	// RateMicros es la tasa o cuota en millonésimas (0 si es Exento).
	RateMicros int64
}

// TaxProfile es un perfil de impuestos de la empresa (tax_profiles): si es objeto de impuesto (c_ObjetoImp) y qué
// impuestos traslada, en su orden de cálculo.
type TaxProfile struct {
	ID              uuid.UUID
	Name            string
	ObjectCode      string // Clave de c_ObjetoImp: 01, 02…
	IncludedInPrice bool
	Lines           []TaxLine
}

// FindTaxRate busca en el catálogo el renglón que permite trasladar ese impuesto, con ese factor y ese valor: primero
// un valor fijo igual y, si no hay, un rango que lo contenga. Lo usan la semilla y el editor para llenar RateID a
// partir de lo que escribe el administrador («IVA, Tasa, 16 %»).
func FindTaxRate(rates []TaxRate, taxCode string, factor FactorType, micros int64) (TaxRate, bool) {
	for _, wantRange := range []bool{false, true} {
		for _, r := range rates {
			if r.TaxCode == taxCode && r.FactorType == factor && r.AllowsTransfer && r.IsRange == wantRange && r.allows(micros) {
				return r, true
			}
		}
	}
	return TaxRate{}, false
}

// Problemas de un perfil de impuesto, además de los de Validate.
const (
	ProblemTaxProfileWithoutTaxes    ProblemCode = "TAX_PROFILE_WITHOUT_TAXES"     // «Sí objeto de impuesto» sin impuestos.
	ProblemTaxProfileNotSubjectTaxed ProblemCode = "TAX_PROFILE_NOT_SUBJECT_TAXED" // «No objeto de impuesto» con impuestos.
	ProblemTaxLineDuplicate          ProblemCode = "TAX_LINE_DUPLICATE"            // El mismo impuesto dos veces.
	ProblemTaxLineInvalid            ProblemCode = "TAX_LINE_INVALID"              // Exento con valor, o Tasa/Cuota sin valor.
	ProblemTaxRateNotInCatalog       ProblemCode = "TAX_RATE_NOT_IN_CATALOG"       // El valor no está en c_TasaOCuota.
)

// ValidateTaxProfile revisa un perfil de impuesto contra los catálogos del SAT y devuelve sus problemas (todos son
// errores: un perfil así no se puede facturar).
//
// Reglas:
//   - Con c_ObjetoImp 02 («sí objeto») el perfil tiene que trasladar al menos un impuesto; con 01 («no objeto»), ninguno.
//   - Cada impuesto aparece una sola vez.
//   - Exento no lleva valor; Tasa y Cuota sí.
//   - El valor tiene que estar en c_TasaOCuota para ese impuesto y factor, y permitir el traslado: el renglón RateID,
//     del mismo impuesto y factor, con un valor fijo igual o un rango que lo contenga. Así un IVA de 17 % o un ISR
//     trasladado (el ISR solo se retiene) no se pueden guardar.
//
// Las retenciones no van en el perfil: dependen de quién recibe la factura y se resuelven al facturar (sesión 3.1).
func ValidateTaxProfile(objectCode string, lines []TaxLine, rates []TaxRate) []Problem {
	problems := []Problem{}
	add := func(code ProblemCode, msg string) {
		problems = append(problems, Problem{Severity: SeverityError, Code: code, Message: msg})
	}

	switch {
	case objectCode == TaxObjectSubject && len(lines) == 0:
		add(ProblemTaxProfileWithoutTaxes, "El perfil dice «sí objeto de impuesto» (02) pero no traslada ningún impuesto.")
	case objectCode == TaxObjectNotSubject && len(lines) > 0:
		add(ProblemTaxProfileNotSubjectTaxed, "El perfil dice «no objeto de impuesto» (01) pero traslada impuestos.")
	}

	byID := make(map[int32]TaxRate, len(rates))
	for _, r := range rates {
		byID[r.ID] = r
	}
	seen := map[string]bool{}
	for _, l := range lines {
		if seen[l.TaxCode] {
			add(ProblemTaxLineDuplicate, fmt.Sprintf("El impuesto %s aparece más de una vez en el perfil.", l.TaxCode))
		}
		seen[l.TaxCode] = true

		if l.FactorType == FactorExempt {
			if l.RateID != 0 || l.RateMicros != 0 {
				add(ProblemTaxLineInvalid, fmt.Sprintf("El impuesto %s es Exento: no lleva tasa ni cuota.", l.TaxCode))
			}
			// Exento también es un traslado: el impuesto tiene que poder trasladarse. El ISR, que solo se retiene, no
			// tiene ningún renglón de traslado en el catálogo.
			if !canTransfer(rates, l.TaxCode) {
				add(ProblemTaxRateNotInCatalog, fmt.Sprintf("El impuesto %s no se puede trasladar (el SAT solo permite retenerlo), ni siquiera exento.", l.TaxCode))
			}
			continue
		}
		if l.RateID == 0 {
			if l.RateMicros > 0 {
				// Escribieron un valor pero no hay renglón del catálogo que lo permita (FindTaxRate no lo encontró).
				add(ProblemTaxRateNotInCatalog, fmt.Sprintf("El impuesto %s con %s de %s no está en el catálogo c_TasaOCuota del SAT para traslado.",
					l.TaxCode, l.FactorType, formatMicros(l.RateMicros)))
			} else {
				add(ProblemTaxLineInvalid, fmt.Sprintf("El impuesto %s con factor %s necesita su valor del catálogo c_TasaOCuota.", l.TaxCode, l.FactorType))
			}
			continue
		}
		r, ok := byID[l.RateID]
		if !ok || r.TaxCode != l.TaxCode || r.FactorType != l.FactorType || !r.AllowsTransfer || !r.allows(l.RateMicros) {
			add(ProblemTaxRateNotInCatalog, fmt.Sprintf("El impuesto %s con %s de %s no está en el catálogo c_TasaOCuota del SAT para traslado.",
				l.TaxCode, l.FactorType, formatMicros(l.RateMicros)))
		}
	}
	return problems
}

// canTransfer dice si el catálogo tiene algún renglón que permita trasladar ese impuesto.
func canTransfer(rates []TaxRate, taxCode string) bool {
	for _, r := range rates {
		if r.TaxCode == taxCode && r.AllowsTransfer {
			return true
		}
	}
	return false
}

// FormatPercent escribe una tasa en millonésimas como porcentaje, sin ceros de más: 160000 → «16 %», 155000 →
// «15.5 %», 265000 → «26.5 %». Para nombres y mensajes; el CFDI usa el formato de seis decimales del SAT.
func FormatPercent(micros int64) string {
	// Una millonésima es 0.0001 %: el porcentaje con cuatro decimales es micros / 10 000.
	whole, frac := micros/10_000, micros%10_000
	if frac == 0 {
		return fmt.Sprintf("%d %%", whole)
	}
	return strings.TrimRight(fmt.Sprintf("%d.%04d", whole, frac), "0") + " %"
}

// formatMicros escribe un valor en millonésimas como lo escribe el SAT, con seis decimales: 160000 → «0.160000».
func formatMicros(m int64) string {
	return fmt.Sprintf("%d.%06d", m/1_000_000, m%1_000_000)
}
