package money

import (
	"math"    // math.MinInt64: el borde del desborde.
	"testing" // Pruebas de Go.
)

// TestFormatWritesPesosLikeTheScreens comprueba que Format escribe cada importe igual que formatMoney de
// @umami/domain: son los mismos casos que packages/domain/src/money.test.ts (si uno cambia, cambian los dos).
func TestFormatWritesPesosLikeTheScreens(t *testing.T) {
	const s = "\u00a0" // El espacio que no se parte, para escribir los casos de forma legible.
	tests := []struct {
		cents int64
		want  string
		why   string
	}{
		{0, "$0.00", "cero"},
		{1, "$0.01", "un centavo lleva cero a la izquierda"},
		{5, "$0.05", "centavos de una cifra"},
		{100, "$1.00", "un peso"},
		{18500, "$185.00", "un platillo"},
		{99999, "$999.99", "justo antes de los miles"},
		{100000, "$1" + s + "000.00", "mil pesos lleva separador"},
		{125000, "$1" + s + "250.00", "el ejemplo del sistema de diseño"},
		{123456789, "$1" + s + "234" + s + "567.89", "millones: un separador por grupo"},
		{-35000, "\u2212$350.00", "negativo con signo menos tipográfico (reembolso)"},
		// Solo en Go: el int64 más negativo no desborda al quitarle el signo.
		{math.MinInt64, "\u2212$92" + s + "233" + s + "720" + s + "368" + s + "547" + s + "758.08", "el más negativo posible"},
	}
	for _, tc := range tests {
		t.Run(tc.why, func(t *testing.T) {
			if got := Format(tc.cents); got != tc.want {
				t.Errorf("Format(%d) = %q, se esperaba %q", tc.cents, got, tc.want)
			}
		})
	}
}
