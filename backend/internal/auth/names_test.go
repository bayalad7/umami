package auth

import (
	"strings" // Armar un nombre muy largo.
	"testing" // Pruebas de Go.
)

// TestCleanNameTrimsAndRejectsWhatCannotBeShown comprueba cleanName con los bordes: vacío, solo espacios, el máximo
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
			got, ok := cleanName(tc.in, 10)
			if got != tc.want || ok != tc.ok {
				t.Errorf("cleanName(%q) = %q, %v; se esperaba %q, %v", tc.in, got, ok, tc.want, tc.ok)
			}
		})
	}
}
