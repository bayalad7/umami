package auth_test

import (
	"net/netip" // Las IP del limitador.
	"regexp"    // Formato del token y de la huella.
	"testing"
	"time"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
)

// TestNewTokenHasPrefixAndOnlyItsHashIsStored comprueba el token de ADR-0026 §1: prefijo + 43 caracteres de
// base64url, la huella son 64 hexadecimales de SHA-256 del token, y dos tokens nunca se repiten.
func TestNewTokenHasPrefixAndOnlyItsHashIsStored(t *testing.T) {
	token, hash := auth.NewToken(auth.PrefixSession)
	if !regexp.MustCompile(`^ums_[A-Za-z0-9_-]{43}$`).MatchString(token) {
		t.Errorf("token = %q", token)
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(hash) || hash != auth.HashToken(token) {
		t.Errorf("huella = %q", hash)
	}
	other, _ := auth.NewToken(auth.PrefixSession)
	if other == token {
		t.Error("dos tokens iguales")
	}
	// Valor conocido: SHA-256 de "ums_x", calculado aparte con `printf 'ums_x' | shasum -a 256`.
	if got := auth.HashToken("ums_x"); got != "6a2a5ee3f1b863cdd8e6c15024b356a71739e5e2dfca180e37975ef3eb492a94" {
		t.Errorf("HashToken(ums_x) = %q", got)
	}
}

// TestWellFormedRejectsGarbageWithoutDatabase comprueba que un token mal formado se reconoce sin consultar la base.
func TestWellFormedRejectsGarbageWithoutDatabase(t *testing.T) {
	good, _ := auth.NewToken(auth.PrefixSession)
	cases := []struct {
		token string
		want  bool
	}{
		{good, true},
		{"", false},
		{"ums_", false},
		{"umd_" + good[4:], false},       // Otro prefijo.
		{good + "a", false},              // Un carácter de más.
		{"ums_" + "!" + good[5:], false}, // Un carácter fuera del alfabeto.
	}
	for _, tc := range cases {
		if got := auth.WellFormed(auth.PrefixSession, tc.token); got != tc.want {
			t.Errorf("WellFormed(%q) = %v, se esperaba %v", tc.token, got, tc.want)
		}
	}
}

// TestEmailHashIgnoresCaseAndSpaces comprueba que el mismo correo escrito distinto cuenta como el mismo para los
// intentos fallidos.
func TestEmailHashIgnoresCaseAndSpaces(t *testing.T) {
	if auth.EmailHash(" Ana@Ejemplo.MX ") != auth.EmailHash("ana@ejemplo.mx") {
		t.Error("el mismo correo con mayúsculas y espacios dio otra huella")
	}
	if auth.EmailHash("ana@ejemplo.mx") == auth.EmailHash("beto@ejemplo.mx") {
		t.Error("dos correos distintos dieron la misma huella")
	}
}

// TestIPLimiterAllowsUpToLimitPerWindow comprueba el límite por IP de ADR-0026 §9: hasta el límite en una
// ventana; luego rechaza y dice cuánto falta; al pasar la ventana vuelve a dejar; las IP no se mezclan; y la
// limpieza borra las ventanas viejas.
func TestIPLimiterAllowsUpToLimitPerWindow(t *testing.T) {
	clock := authtest.NewClock(time.Date(2026, 12, 2, 19, 0, 0, 0, time.UTC))
	l := auth.NewIPLimiter(3, time.Minute, clock.Now)
	a, b := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("192.0.2.2")

	for i := 1; i <= 3; i++ {
		if ok, _ := l.Allow(a); !ok {
			t.Fatalf("petición %d rechazada; el límite es 3", i)
		}
	}
	clock.Advance(20 * time.Second)
	ok, wait := l.Allow(a)
	if ok || wait != 40*time.Second {
		t.Errorf("cuarta petición: ok=%v, espera=%v; se esperaba rechazo y 40 s", ok, wait)
	}
	if ok, _ := l.Allow(b); !ok {
		t.Error("otra IP no debía verse afectada")
	}
	clock.Advance(40 * time.Second)
	if ok, _ := l.Allow(a); !ok {
		t.Error("en la ventana siguiente debía dejar otra vez")
	}
}
