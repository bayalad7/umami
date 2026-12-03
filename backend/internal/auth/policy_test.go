package auth

import (
	"testing"
	"time"
)

// TestLockDoublesFromFifthFailureUpToFifteenMinutes comprueba el bloqueo por correo de ADR-0026 §9: nada antes del
// quinto fallido; 1 minuto en el quinto, el doble en cada uno más y nunca más de 15 minutos.
func TestLockDoublesFromFifthFailureUpToFifteenMinutes(t *testing.T) {
	cases := []struct {
		failed int
		want   time.Duration
	}{
		{0, 0}, {4, 0}, {5, time.Minute}, {6, 2 * time.Minute}, {7, 4 * time.Minute}, {8, 8 * time.Minute},
		{9, 15 * time.Minute}, {10, 15 * time.Minute}, {1_000_000, 15 * time.Minute},
	}
	for _, tc := range cases {
		if got := DefaultPolicy.lockFor(tc.failed); got != tc.want {
			t.Errorf("lockFor(%d) = %v, se esperaba %v", tc.failed, got, tc.want)
		}
	}
}

// TestPINLockDoublesFromFifthFailure comprueba el bloqueo del PIN de ADR-0026 §5: nada antes del quinto fallido; 5
// minutos en el quinto y el doble en cada uno más (a los 10 ya no se bloquea: se deshabilita).
func TestPINLockDoublesFromFifthFailure(t *testing.T) {
	cases := []struct {
		failed int
		want   time.Duration
	}{{4, 0}, {5, 5 * time.Minute}, {6, 10 * time.Minute}, {7, 20 * time.Minute}, {8, 40 * time.Minute}, {9, 80 * time.Minute}}
	for _, tc := range cases {
		if got := DefaultPolicy.pinLockFor(tc.failed); got != tc.want {
			t.Errorf("pinLockFor(%d) = %v, se esperaba %v", tc.failed, got, tc.want)
		}
	}
}
