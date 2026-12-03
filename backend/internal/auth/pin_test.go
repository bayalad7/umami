package auth_test

import (
	"regexp" // Formato del código.
	"testing"

	"github.com/bayalad7/umami/backend/internal/auth"
)

// TestNewPINRules comprueba las reglas de un PIN nuevo (CU-023, ADR-0026 §5): 4 a 6 dígitos y no trivial.
func TestNewPINRules(t *testing.T) {
	cases := []struct {
		pin, want string
	}{
		{"4826", ""}, {"739104", ""}, {"0582", ""},
		{"123", "PIN_INVALID_FORMAT"}, {"1234567", "PIN_INVALID_FORMAT"}, {"12a4", "PIN_INVALID_FORMAT"}, {"", "PIN_INVALID_FORMAT"},
		{"0000", "PIN_TOO_SIMPLE"}, {"777777", "PIN_TOO_SIMPLE"}, {"1234", "PIN_TOO_SIMPLE"}, {"456789", "PIN_TOO_SIMPLE"},
		{"9876", "PIN_TOO_SIMPLE"}, {"2580", "PIN_TOO_SIMPLE"}, {"121212", "PIN_TOO_SIMPLE"},
	}
	for _, tc := range cases {
		got := ""
		if fe := auth.ValidateNewPIN("/pin", tc.pin); fe != nil {
			got = fe.Code
		}
		if got != tc.want {
			t.Errorf("ValidateNewPIN(%q) = %q, se esperaba %q", tc.pin, got, tc.want)
		}
	}
}

// TestPairingCodeIsCrockfordAndForgivingToType comprueba el código de emparejamiento: 8 caracteres Crockford con un
// guion al medio, y que al escribirlo se aceptan minúsculas, espacios, sin guion y O/I/L confundidas con 0/1.
func TestPairingCodeIsCrockfordAndForgivingToType(t *testing.T) {
	code, _ := auth.NewPairingCode()
	if !regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$`).MatchString(code) {
		t.Fatalf("código = %q", code)
	}
	cases := []struct {
		input, want string
		ok          bool
	}{
		{"K7QX-3M9P", "K7QX3M9P", true},
		{" k7qx 3m9p ", "K7QX3M9P", true},
		{"K7QXO3M9P"[:4] + "-" + "O1LI", "K7QX0111", true}, // O → 0; I y L → 1.
		{"K7QX-3M9", "", false},
		{"K7QX-3M9U", "", false}, // La U no es del alfabeto.
	}
	for _, tc := range cases {
		got, ok := auth.NormalizePairingCode(tc.input)
		if got != tc.want || ok != tc.ok {
			t.Errorf("NormalizePairingCode(%q) = %q, %v; se esperaba %q, %v", tc.input, got, ok, tc.want, tc.ok)
		}
	}
}
