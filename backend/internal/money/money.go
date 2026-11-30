// Package money tiene las cuentas de dinero que no dependen de un dominio: hoy, el desglose de un importe con IVA
// incluido (ADR-0012).
//
// Todo importe es un entero en centavos (int64) y toda tasa, un entero en puntos base (1600 = 16 %). Aquí no hay
// float64: con decimales binarios, $0.10 + $0.20 no da exactamente $0.30, y en una caja eso es un descuadre.
package money

// TaxBreakdown separa un importe con IVA incluido en su base y su impuesto.
//
// Regla (propuesta en el ADR-0022; se confirma con la validación del PAC en la sesión 3.1, P-041):
//
//	base     = total × 10 000 / (10 000 + tasa), redondeada al centavo con «mitad hacia arriba»
//	impuesto = total − base
//
// Así base + impuesto es SIEMPRE el total (la suma de las partes es el total) y todo es aritmética entera.
//
// El redondeo «mitad hacia arriba» con enteros: para n / d redondeado, se calcula (2n + d) / (2d) con división entera
// (que en Go trunca hacia cero; con números positivos es lo mismo que hacia abajo). Ejemplo: $1.00 con 16 %:
// n = 100 × 10 000 = 1 000 000, d = 11 600 → (2 000 000 + 11 600) / 23 200 = 86 (86.7 trunca a 86). Base $0.86,
// IVA $0.14.
//
// Recibe importes positivos y tasas de 0 a 10 000; con un total de hasta 10¹¹ centavos (mil millones de pesos) las
// multiplicaciones caben de sobra en un int64.
func TaxBreakdown(totalCents int64, rateBps int64) (baseCents, taxCents int64) {
	numerator := totalCents * 10_000
	denominator := 10_000 + rateBps
	base := (2*numerator + denominator) / (2 * denominator)
	return base, totalCents - base
}
