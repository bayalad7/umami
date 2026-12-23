package businessday

import (
	"testing"
	"time"
)

// TestDateBeforeDayStartBelongsToThePreviousDay comprueba el día de operación con una tabla de casos: antes de la hora
// de inicio sigue siendo el día anterior; justo a la hora de inicio ya es el nuevo; la conversión de UTC a la hora de
// la sucursal; un inicio a la medianoche, y el cruce de mes y de año.
func TestDateBeforeDayStartBelongsToThePreviousDay(t *testing.T) {
	mexico, err := NewClock("America/Mexico_City", 5*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	midnight, err := NewClock("America/Mexico_City", 0)
	if err != nil {
		t.Fatal(err)
	}
	tijuana, err := NewClock("America/Tijuana", 5*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		clock Clock
		now   string // Instante en UTC.
		want  string
	}{
		// La Ciudad de México está en UTC-6 todo el año (sin horario de verano desde 2022).
		{"mediodía del martes", mexico, "2026-12-22T18:00:00Z", "2026-12-22"},
		{"01:00 del miércoles sigue siendo martes", mexico, "2026-12-23T07:00:00Z", "2026-12-22"},
		{"04:59:59 todavía es martes", mexico, "2026-12-23T10:59:59Z", "2026-12-22"},
		{"05:00 en punto ya es miércoles", mexico, "2026-12-23T11:00:00Z", "2026-12-23"},
		{"inicio a la medianoche: 00:30 ya es el día nuevo", midnight, "2026-12-23T06:30:00Z", "2026-12-23"},
		{"cruce de mes", mexico, "2026-12-01T08:00:00Z", "2026-11-30"},
		{"cruce de año", mexico, "2027-01-01T09:00:00Z", "2026-12-31"},
		// Tijuana sí cambia de horario: en julio está en UTC-7.
		{"Tijuana en verano, 04:00 locales", tijuana, "2026-07-10T11:00:00Z", "2026-07-09"},
		{"Tijuana en verano, 05:00 locales", tijuana, "2026-07-10T12:00:00Z", "2026-07-10"},
	}
	for _, tc := range cases {
		now, err := time.Parse(time.RFC3339, tc.now)
		if err != nil {
			t.Fatal(err)
		}
		if got := tc.clock.Today(now); got != tc.want {
			t.Errorf("%s: Today(%s) = %s, se esperaba %s", tc.name, tc.now, got, tc.want)
		}
	}
}

// TestNewClockRejectsUnknownZoneAndBadStart comprueba que una zona horaria inventada o una hora de inicio fuera del
// día son un error, y que Parse rechaza lo que no es AAAA-MM-DD.
func TestNewClockRejectsUnknownZoneAndBadStart(t *testing.T) {
	if _, err := NewClock("America/Atlantida", 0); err == nil {
		t.Error("una zona horaria inventada no dio error")
	}
	if _, err := NewClock("UTC", 24*time.Hour); err == nil {
		t.Error("una hora de inicio de 24:00 no dio error")
	}
	if _, err := NewClock("UTC", -time.Minute); err == nil {
		t.Error("una hora de inicio negativa no dio error")
	}
	if _, err := Parse("24/12/2026"); err == nil {
		t.Error("Parse aceptó una fecha con otro formato")
	}
	if d, err := Parse("2026-12-24"); err != nil || d.Format(Layout) != "2026-12-24" || d.Location() != time.UTC {
		t.Errorf("Parse(2026-12-24) = %v, %v", d, err)
	}
}
