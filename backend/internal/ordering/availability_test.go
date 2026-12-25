package ordering

import (
	"encoding/json" // Leer los casos compartidos.
	"os"            // Abrir los archivos.
	"path/filepath" // La carpeta de los casos.
	"reflect"       // Comparar lo esperado con lo que salió.
	"testing"
	"time"

	"github.com/bayalad7/umami/backend/internal/businessday"
)

// caseFile es un archivo de contracts/examples/ordering/.
type caseFile struct {
	Timezone string    `json:"timezone"`
	DayStart LocalTime `json:"day_start"`
	Settings Settings  `json:"settings"`
	// CaseSettings y el settings de cada caso reemplazan solo los campos que traen: se leen encima de Settings.
	CaseSettings json.RawMessage `json:"case_settings"`
	Cases        []struct {
		ID         string          `json:"id"`
		Now        time.Time       `json:"now"`
		Mode       Mode            `json:"service_mode"`
		Settings   json.RawMessage `json:"settings"`
		ClosedDays []string        `json:"closed_days"`
		Paused     bool            `json:"paused"`
		Expected   struct {
			BusinessDate string            `json:"business_date"`
			ASAP         bool              `json:"asap_available"`
			Days         []expectedDay     `json:"days"`
			StartsAt     map[string]string `json:"starts_at"`
			Unavailable  []expectedMissing `json:"unavailable_days"`
		} `json:"expected"`
	} `json:"cases"`
}

type expectedDay struct {
	Date  string   `json:"date"`
	Slots []string `json:"slots"`
}

type expectedMissing struct {
	Date   string `json:"date"`
	Reason Reason `json:"reason"`
	// From es un puntero para distinguir null de una hora.
	From *time.Time `json:"available_from"`
}

// TestSharedOrderingCases pasa los casos de horarios de los dos negocios (contracts/examples/ordering/): los mismos que
// comprueba la implementación de referencia en JavaScript (verify.mjs).
func TestSharedOrderingCases(t *testing.T) {
	for _, business := range []string{"el-machin", "taqueria"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "examples", "ordering", business+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var f caseFile
		if err := json.Unmarshal(data, &f); err != nil {
			t.Fatal(err)
		}
		if len(f.Cases) == 0 {
			t.Fatalf("%s no trae casos", business)
		}
		clock, err := businessday.NewClock(f.Timezone, time.Duration(f.DayStart))
		if err != nil {
			t.Fatal(err)
		}
		if problems := f.Settings.Validate(clock); len(problems) > 0 {
			t.Errorf("%s: su configuración tiene problemas: %+v", business, problems)
		}
		for _, tc := range f.Cases {
			t.Run(business+"/"+tc.ID, func(t *testing.T) {
				config := Config{Settings: f.Settings, Paused: tc.Paused}
				for _, override := range []json.RawMessage{f.CaseSettings, tc.Settings} {
					if override == nil {
						continue
					}
					// Al leer JSON encima de un struct que ya tiene datos, solo cambian los campos que vienen.
					if err := json.Unmarshal(override, &config.Settings); err != nil {
						t.Fatal(err)
					}
				}
				for _, day := range tc.ClosedDays {
					d, err := businessday.Parse(day)
					if err != nil {
						t.Fatal(err)
					}
					config.ClosedDays = append(config.ClosedDays, ClosedDay{Day: d})
				}

				got := config.Available(clock, tc.Now)
				if d := got.BusinessDate.Format(businessday.Layout); d != tc.Expected.BusinessDate {
					t.Errorf("día de operación = %s, se esperaba %s", d, tc.Expected.BusinessDate)
				}
				var asap bool
				days, instants := []expectedDay{}, map[string]string{}
				missing := []expectedMissing{}
				for _, m := range got.Modes {
					if m.Mode != tc.Mode {
						continue
					}
					asap = m.ASAP
					for _, u := range m.Unavailable {
						missing = append(missing, expectedMissing{Date: u.Date.Format(businessday.Layout), Reason: u.Reason, From: u.AvailableFrom})
					}
					for _, day := range m.Days {
						e := expectedDay{Date: day.Date.Format(businessday.Layout)}
						for _, s := range day.Slots {
							e.Slots = append(e.Slots, s.Local.String())
							instants[e.Date+" "+s.Local.String()] = s.StartsAt.Format(time.RFC3339)
						}
						days = append(days, e)
					}
				}
				if asap != tc.Expected.ASAP {
					t.Errorf("lo antes posible = %v, se esperaba %v", asap, tc.Expected.ASAP)
				}
				if !reflect.DeepEqual(days, tc.Expected.Days) {
					t.Errorf("días = %+v\nse esperaba %+v", days, tc.Expected.Days)
				}
				if !reflect.DeepEqual(missing, tc.Expected.Unavailable) {
					t.Errorf("días que faltan = %+v\nse esperaba %+v", missing, tc.Expected.Unavailable)
				}
				for slot, want := range tc.Expected.StartsAt {
					if instants[slot] != want {
						t.Errorf("%s es %s, se esperaba %s", slot, instants[slot], want)
					}
				}
			})
		}
	}
}

// at arma una hora del reloj para las tablas de abajo.
func at(t *testing.T, s string) LocalTime {
	t.Helper()
	v, ok := ParseLocalTime(s)
	if !ok {
		t.Fatalf("%q no es una hora", s)
	}
	return v
}

// everyDay es el mismo horario, de 09:00 a 21:00, los siete días y en las dos modalidades. h arma un rango.
func everyDay(h func(day time.Weekday, mode Mode, from, to string) Hours, slotMinutes int) []Hours {
	var out []Hours
	for day := time.Sunday; day <= time.Saturday; day++ {
		for _, mode := range Modes {
			one := h(day, mode, "09:00", "21:00")
			one.SlotMinutes = slotMinutes
			out = append(out, one)
		}
	}
	return out
}

// TestValidateSettingsFindsEveryProblem comprueba la revisión de una configuración: dos turnos separados y un rango que
// cruza la medianoche están bien; se rechazan los números fuera de sus límites, las modalidades y formas de pago que no
// existen, el efectivo por adelantado, lo repetido, un rango que pasa al siguiente día de operación y dos rangos del
// mismo día y modalidad que se enciman o se tocan. También una modalidad con horarios y sin forma de pago, y una
// configuración que ofrecería demasiadas horas.
func TestValidateSettingsFindsEveryProblem(t *testing.T) {
	clock, err := businessday.NewClock("America/Mexico_City", 5*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	h := func(day time.Weekday, mode Mode, from, to string) Hours {
		return Hours{Weekday: day, Mode: mode, StartsAt: at(t, from), EndsAt: at(t, to), SlotMinutes: 30}
	}
	cases := []struct {
		name string
		edit func(s *Settings)
		want []Problem
	}{
		{"los valores de fábrica", func(s *Settings) { s.PaymentOptions = nil }, nil},
		{"horarios a domicilio sin forma de pago a domicilio", func(s *Settings) {
			s.PaymentOptions = []PaymentOption{{Pickup, Cash, OnReceipt}}
			s.Hours = []Hours{h(time.Friday, Pickup, "13:00", "17:00"), h(time.Friday, Delivery, "13:00", "17:00")}
		}, []Problem{{"/payment_options", MissingPayment}}},
		{"diario todo el día cada 15 minutos con 14 días", func(s *Settings) { s.Hours = everyDay(h, 15) }, nil},
		{"diario todo el día cada 5 minutos con 14 días", func(s *Settings) { s.Hours = everyDay(h, 5) }, []Problem{{"/max_days_ahead", TooManySlots}}},
		{"lo mismo, solo para hoy y mañana", func(s *Settings) { s.Hours, s.MaxDaysAhead = everyDay(h, 5), 1 }, nil},
		{"comida y cena el mismo día", func(s *Settings) {
			s.Hours = []Hours{h(time.Friday, Pickup, "13:00", "16:00"), h(time.Friday, Pickup, "19:00", "02:00")}
		}, nil},
		{"la misma hora en dos modalidades y en dos días", func(s *Settings) {
			s.Hours = []Hours{h(time.Friday, Pickup, "13:00", "17:00"), h(time.Friday, Delivery, "13:00", "17:00"), h(time.Saturday, Pickup, "13:00", "17:00")}
		}, nil},
		{"una sola hora", func(s *Settings) { s.Hours = []Hours{h(time.Friday, Pickup, "13:00", "13:00")} }, nil},
		{"números fuera de sus límites", func(s *Settings) {
			s.PrepMinutes, s.MaxDaysAhead = -1, 61
			bad := h(7, Pickup, "13:00", "17:00")
			bad.SlotMinutes = 4
			s.Hours = []Hours{bad}
		}, []Problem{{"/prep_minutes", OutOfRange}, {"/max_days_ahead", OutOfRange}, {"/hours/0/weekday", OutOfRange}, {"/hours/0/slot_minutes", OutOfRange}}},
		{"una modalidad que no se pide en línea", func(s *Settings) {
			s.Hours = []Hours{h(time.Friday, "dine_in", "13:00", "17:00")}
		}, []Problem{{"/hours/0/service_mode", UnknownValue}}},
		{"formas de pago", func(s *Settings) {
			s.PaymentOptions = []PaymentOption{{Pickup, Cash, OnReceipt}, {Pickup, Cash, Prepay}, {Pickup, "card", OnReceipt},
				{"dine_in", Cash, OnReceipt}, {Pickup, Transfer, "later"}, {Pickup, Cash, OnReceipt}, {Delivery, Cash, OnReceipt}}
		}, []Problem{{"/payment_options/1/timing", CashPrepay}, {"/payment_options/2/method", UnknownValue},
			{"/payment_options/3/service_mode", UnknownValue}, {"/payment_options/4/timing", UnknownValue}, {"/payment_options/5", Repeated}}},
		{"un rango que pasa de las 05:00", func(s *Settings) {
			s.Hours = []Hours{h(time.Friday, Pickup, "19:00", "06:00")}
		}, []Problem{{"/hours/0/ends_at", EndsNextDay}}},
		{"dos rangos que se enciman, aunque vengan en desorden", func(s *Settings) {
			s.Hours = []Hours{h(time.Friday, Pickup, "22:00", "01:00"), h(time.Friday, Pickup, "19:00", "23:00")}
		}, []Problem{{"/hours/1", Overlap}}},
		{"dos rangos que se tocan", func(s *Settings) {
			s.Hours = []Hours{h(time.Friday, Pickup, "13:00", "15:00"), h(time.Friday, Pickup, "15:00", "17:00")}
		}, []Problem{{"/hours/1", Overlap}}},
		{"demasiados rangos", func(s *Settings) { s.Hours = make([]Hours, MaxHours+1) }, []Problem{{"/hours", OutOfRange}}},
	}
	for _, tc := range cases {
		s := DefaultSettings()
		s.PaymentOptions = []PaymentOption{{Pickup, Cash, OnReceipt}, {Delivery, Cash, OnReceipt}}
		tc.edit(&s)
		if got := s.Validate(clock); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: problemas = %+v, se esperaba %+v", tc.name, got, tc.want)
		}
	}
}

// TestLocalTimeIsWrittenAndReadAsText comprueba las horas en JSON: «09:05» va y vuelve igual, y se rechaza lo que no es
// una hora de dos cifras.
func TestLocalTimeIsWrittenAndReadAsText(t *testing.T) {
	var v LocalTime
	if err := json.Unmarshal([]byte(`"09:05"`), &v); err != nil || v != LocalTime(9*time.Hour+5*time.Minute) {
		t.Errorf("09:05 = %v, %v", v, err)
	}
	if b, err := json.Marshal(v); err != nil || string(b) != `"09:05"` {
		t.Errorf("de vuelta: %s, %v", b, err)
	}
	for _, bad := range []string{`"9:05"`, `"24:00"`, `"13:60"`, `"13:00:00"`, `""`, `13`} {
		if err := json.Unmarshal([]byte(bad), &v); err == nil {
			t.Errorf("%s se aceptó como hora", bad)
		}
	}
}
