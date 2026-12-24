package storefront

import (
	"strings" // strings.Repeat para una dirección demasiado larga.
	"testing"
)

// TestNormalizeSlugAcceptsOnlyShortLowercaseAddresses comprueba la forma de una dirección pública con una tabla: se
// aceptan minúsculas, números y guiones sueltos de 3 a 40 caracteres (las mayúsculas se pasan a minúsculas), y se
// rechazan acentos, espacios, guiones en las orillas o dobles, lo muy corto o muy largo y las palabras reservadas.
func TestNormalizeSlugAcceptsOnlyShortLowercaseAddresses(t *testing.T) {
	cases := []struct {
		in, want string
		problem  SlugProblem
	}{
		{"el-machin", "el-machin", SlugOK},
		{"El-Machin", "el-machin", SlugOK},
		{"tacos-el-faro-2", "tacos-el-faro-2", SlugOK},
		{"abc", "abc", SlugOK},
		{"ab", "ab", SlugInvalid},
		{"el-machín", "el-machín", SlugInvalid},
		{"el machin", "el machin", SlugInvalid},
		{"-machin", "-machin", SlugInvalid},
		{"machin-", "machin-", SlugInvalid},
		{"el--machin", "el--machin", SlugInvalid},
		{"el_machin", "el_machin", SlugInvalid},
		{"", "", SlugInvalid},
		{"a234567890123456789012345678901234567890", "a234567890123456789012345678901234567890", SlugOK},
		{"a2345678901234567890123456789012345678901", "a2345678901234567890123456789012345678901", SlugInvalid},
		{"assets", "assets", SlugReserved},
		{"Admin", "admin", SlugReserved},
		{"umami", "umami", SlugReserved},
	}
	for _, tc := range cases {
		got, problem := NormalizeSlug(tc.in)
		if got != tc.want || problem != tc.problem {
			t.Errorf("NormalizeSlug(%q) = (%q, %q), se esperaba (%q, %q)", tc.in, got, problem, tc.want, tc.problem)
		}
	}
}

// TestNormalizeColorAndLogoURL comprueba la marca: el color #RRGGBB se guarda en minúsculas y cualquier otra forma se
// rechaza; el logo tiene que ser una dirección https con servidor, sin espacios y no demasiado larga.
func TestNormalizeColorAndLogoURL(t *testing.T) {
	colors := []struct {
		in, want string
		ok       bool
	}{
		{"#0E7490", "#0e7490", true},
		{"#0e7490", "#0e7490", true},
		{"0e7490", "0e7490", false},
		{"#0e749", "#0e749", false},
		{"#0e7490ff", "#0e7490ff", false},
		{"red", "red", false},
	}
	for _, tc := range colors {
		if got, ok := NormalizeColor(tc.in); got != tc.want || ok != tc.ok {
			t.Errorf("NormalizeColor(%q) = (%q, %v), se esperaba (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
	long := "https://imagenes.example/" + strings.Repeat("a", MaxLogoURLLength)
	logos := []struct {
		in string
		ok bool
	}{
		{"https://imagenes.example/logo.png", true},
		{"http://imagenes.example/logo.png", false},
		// url.Parse la aceptaría (pasa el esquema a minúsculas), pero el CHECK de la base no: tiene que salir 400, no 500.
		{"HTTPS://imagenes.example/logo.png", false},
		// Un espacio de Unicode (el ideográfico) tampoco cabe: el `\s` del CHECK lo rechaza.
		{"https://imagenes.example/mi\u3000logo.png", false},
		{"https://imagenes.example/logo.png\n", false},
		{"https:///logo.png", false},
		{"https://imagenes.example/mi logo.png", false},
		{"javascript:alert(1)", false},
		{long, false},
	}
	for _, tc := range logos {
		if got := ValidLogoURL(tc.in); got != tc.ok {
			t.Errorf("ValidLogoURL(%.40q) = %v, se esperaba %v", tc.in, got, tc.ok)
		}
	}
}

// TestLookupSlugSkipsTheDatabaseForImpossibleAddresses comprueba que una dirección que no puede existir («a», con
// acentos o reservada) se descarta antes de preguntarle a la base, y que las mayúsculas no cuentan.
func TestLookupSlugSkipsTheDatabaseForImpossibleAddresses(t *testing.T) {
	if s, ok := LookupSlug("El-Machin"); !ok || s != "el-machin" {
		t.Errorf("LookupSlug(El-Machin) = (%q, %v)", s, ok)
	}
	for _, s := range []string{"a", "el-machín", "assets", "../etc"} {
		if _, ok := LookupSlug(s); ok {
			t.Errorf("LookupSlug(%q) debería descartarse", s)
		}
	}
}
