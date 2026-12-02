package auth_test

import (
	"context" // Contexto cancelado para el semáforo.
	"errors"  // errors.Is.
	"strings" // Armar contraseñas largas y revisar el formato PHC.
	"testing"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
)

// TestHashUsesPHCFormatAndVerifies comprueba que el hash sale en formato PHC con los parámetros indicados, que la
// misma contraseña lo verifica, otra no, y que dos hashes de la misma contraseña son distintos (sal al azar).
func TestHashUsesPHCFormatAndVerifies(t *testing.T) {
	ctx := t.Context()
	h := auth.NewHasher(authtest.CheapParams, 2)
	encoded, err := h.Hash(ctx, "mariscos de la costa 2026")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Errorf("hash = %q; no tiene el formato PHC esperado", encoded)
	}
	cases := []struct {
		password string
		want     bool
	}{
		{"mariscos de la costa 2026", true},
		{"Mariscos de la costa 2026", false},
		{"", false},
	}
	for _, tc := range cases {
		ok, rehash, err := h.Verify(ctx, tc.password, encoded)
		if err != nil || ok != tc.want || rehash {
			t.Errorf("Verify(%q) = %v, rehash=%v, err=%v; se esperaba %v", tc.password, ok, rehash, err, tc.want)
		}
	}
	other, _ := h.Hash(ctx, "mariscos de la costa 2026")
	if other == encoded {
		t.Error("dos hashes de la misma contraseña son iguales: la sal no es al azar")
	}
}

// TestDefaultParamsAreOWASPFirstConfiguration comprueba que un hash con los parámetros de fábrica dice m=19456,t=2,p=1
// (OWASP, ADR-0026 §2).
func TestDefaultParamsAreOWASPFirstConfiguration(t *testing.T) {
	encoded, err := auth.NewHasher(auth.DefaultPasswordParams, 1).Hash(t.Context(), "una frase de prueba larga")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("hash = %q", encoded)
	}
}

// TestOldParamsAskForRehash comprueba que un hash hecho con otros parámetros se verifica igual y pide
// recalcularse con los de hoy.
func TestOldParamsAskForRehash(t *testing.T) {
	ctx := t.Context()
	old := auth.NewHasher(authtest.CheapParams, 1)
	encoded, _ := old.Hash(ctx, "mariscos de la costa 2026")
	newer := authtest.CheapParams
	newer.Time = 2
	ok, rehash, err := auth.NewHasher(newer, 1).Verify(ctx, "mariscos de la costa 2026", encoded)
	if err != nil || !ok || !rehash {
		t.Errorf("ok=%v rehash=%v err=%v; se esperaba ok y rehash", ok, rehash, err)
	}
}

// TestPasswordIsNormalizedToNFC comprueba que «é» escrita como un carácter (U+00E9) y como «e» + acento
// (U+0065 U+0301) son la misma contraseña: un celular y una computadora pueden mandar formas distintas.
func TestPasswordIsNormalizedToNFC(t *testing.T) {
	ctx := t.Context()
	h := auth.NewHasher(authtest.CheapParams, 1)
	composed := "café de la mañana 2026"
	decomposed := "café de la mañana 2026"
	encoded, _ := h.Hash(ctx, composed)
	if ok, _, err := h.Verify(ctx, decomposed, encoded); err != nil || !ok {
		t.Errorf("la forma descompuesta no verificó: ok=%v err=%v", ok, err)
	}
}

// TestMalformedHashIsRejected comprueba que un texto que no es argon2id PHC da ErrMalformedHash y no un panic.
func TestMalformedHashIsRejected(t *testing.T) {
	for _, bad := range []string{"", "texto", "$argon2i$v=19$m=64,t=1,p=1$c2FsdA$aGFzaA", "$argon2id$v=18$m=64,t=1,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=x,t=1,p=1$c2FsdA$aGFzaA", "$argon2id$v=19$m=64,t=1,p=1$!!$aGFzaA", "$argon2id$v=19$m=64,t=1,p=1$c2FsdA$"} {
		_, _, err := auth.NewHasher(authtest.CheapParams, 1).Verify(t.Context(), "x", bad)
		if !errors.Is(err, auth.ErrMalformedHash) {
			t.Errorf("Verify con %q: error %v, se esperaba ErrMalformedHash", bad, err)
		}
	}
}

// TestHasherGivesUpWhenContextIsCancelled comprueba que un hash con el contexto ya cancelado (el cliente se fue)
// no se calcula: no se gasta memoria ni tiempo en alguien que ya no espera la respuesta.
func TestHasherGivesUpWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := auth.NewHasher(auth.DefaultPasswordParams, 1).Hash(ctx, "una frase de prueba larga"); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, se esperaba context.Canceled", err)
	}
}

// TestNewPasswordRules comprueba las reglas de una contraseña nueva (NIST, ADR-0026 §2): 15 a 128 caracteres
// (caracteres, no bytes), ninguna de la lista común (sin importar mayúsculas) y no un solo carácter repetido.
func TestNewPasswordRules(t *testing.T) {
	cases := []struct {
		name     string
		password string
		want     string // Código esperado; "" si sirve.
	}{
		{"una frase de 25 caracteres sirve", "mariscos de la costa 2026", ""},
		{"14 caracteres es poco", "abcdefghijklmn", "PASSWORD_TOO_SHORT"},
		{"15 caracteres con ñ: cuenta caracteres, no bytes", "ñañañañañañañañ", ""},
		{"129 caracteres es demasiado", strings.Repeat("ab", 64) + "c", "PASSWORD_TOO_LONG"},
		{"128 caracteres sirve", strings.Repeat("ab", 64), ""},
		{"de la lista, con mayúsculas", "Contraseña12345", "PASSWORD_TOO_COMMON"},
		{"un solo carácter repetido", strings.Repeat("a", 20), "PASSWORD_TOO_COMMON"},
		{"espacios y acentos se permiten", "  cócteles  de camarón  ", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fe := auth.ValidateNewPassword("/new_password", tc.password)
			got := ""
			if fe != nil {
				got = fe.Code
				if fe.Field != "/new_password" || fe.Message == "" {
					t.Errorf("error = %+v", fe)
				}
			}
			if got != tc.want {
				t.Errorf("código = %q, se esperaba %q", got, tc.want)
			}
		})
	}
}

// BenchmarkHashWithDefaultParams mide cuánto tarda un hash con los parámetros de fábrica (ADR-0026 §2: muy por
// debajo de un segundo). Se corre con `go test ./internal/auth -bench Hash -run ^$`; el resultado se anota en el
// ADR-0026 (Mac de desarrollo) y en la 1.6.1 se mide en el VPS.
func BenchmarkHashWithDefaultParams(b *testing.B) {
	h := auth.NewHasher(auth.DefaultPasswordParams, 1)
	for b.Loop() { // b.Loop (Go 1.24) repite el cuerpo las veces que haga falta para medir.
		if _, err := h.Hash(b.Context(), "mariscos de la costa 2026"); err != nil {
			b.Fatal(err)
		}
	}
}
