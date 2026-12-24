package text

import (
	"strings" // Armar textos muy largos.
	"testing" // Pruebas de Go.
)

// TestCleanNameTrimsAndRejectsWhatCannotBeShown comprueba CleanName con los bordes: vacío, solo espacios, el máximo
// exacto, uno de más y caracteres de control. Cuenta caracteres, no bytes: «ñ» ocupa dos bytes y cuenta como uno.
func TestCleanNameTrimsAndRejectsWhatCannotBeShown(t *testing.T) {
	cases := []struct {
		name, in, want string
		ok             bool
	}{
		{"se queda igual", "Lupe Ñúñez", "Lupe Ñúñez", true},
		{"quita los espacios de las orillas", "  Lupe\u00a0 ", "Lupe", true},
		{"el máximo exacto, con acentos", strings.Repeat("ñ", 10), strings.Repeat("ñ", 10), true},
		{"uno más que el máximo", strings.Repeat("ñ", 11), strings.Repeat("ñ", 11), false},
		{"vacío", "", "", false},
		{"solo espacios", " \t ", "", false},
		{"un nulo en medio", "Lu\x00pe", "Lu\x00pe", false},
		{"un salto de línea en medio", "Lu\npe", "Lu\npe", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := CleanName(tc.in, 10)
			if got != tc.want || ok != tc.ok {
				t.Errorf("CleanName(%q) = %q, %v; se esperaba %q, %v", tc.in, got, ok, tc.want, tc.ok)
			}
		})
	}
}

// TestCleanTextKeepsLinesAndRejectsOtherControls comprueba CleanText: una descripción puede ir vacía y tener varias
// líneas, pero no otros caracteres de control ni pasar del máximo.
func TestCleanTextKeepsLinesAndRejectsOtherControls(t *testing.T) {
	cases := []struct {
		name, in, want string
		ok             bool
	}{
		{"vacía sirve", "", "", true},
		{"solo espacios queda vacía", "  \n ", "", true},
		{"dos líneas y un tabulador", " Sal\n\tLimón ", "Sal\n\tLimón", true},
		{"el máximo exacto", strings.Repeat("ñ", 10), strings.Repeat("ñ", 10), true},
		{"uno más que el máximo", strings.Repeat("ñ", 11), strings.Repeat("ñ", 11), false},
		{"un nulo", "Con\x00limón", "Con\x00limón", false},
		{"un retorno de carro", "Con\r\nlimón", "Con\r\nlimón", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := CleanText(tc.in, 10)
			if got != tc.want || ok != tc.ok {
				t.Errorf("CleanText(%q) = %q, %v; se esperaba %q, %v", tc.in, got, ok, tc.want, tc.ok)
			}
		})
	}
}
