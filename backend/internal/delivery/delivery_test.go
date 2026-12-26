package delivery

import (
	"encoding/json" // Leer los casos compartidos.
	"math"          // NaN e infinito, que no son puntos.
	"os"            // Abrir los archivos.
	"path/filepath" // La carpeta de los casos.
	"reflect"       // Comparar listas de problemas.
	"testing"
	"time"

	"github.com/bayalad7/umami/backend/internal/businessday"
)

// caseFile es un archivo de contracts/examples/delivery/.
type caseFile struct {
	Timezone string   `json:"timezone"`
	DayStart string   `json:"day_start"`
	Origin   Point    `json:"origin"`
	Settings Settings `json:"settings"`
	Fees     []struct {
		DistanceM int `json:"distance_m"`
		ChargedKm int `json:"charged_km"`
		// Punteros para distinguir null (por confirmar) de 0.
		NormalCents *int64 `json:"normal_cents"`
		RainCents   *int64 `json:"rain_cents"`
	} `json:"fees"`
	Locations []struct {
		ID        string `json:"id"`
		To        Point  `json:"to"`
		DistanceM int    `json:"distance_m"`
		ChargedKm int    `json:"charged_km"`
	} `json:"locations"`
	Rates []struct {
		ID        string     `json:"id"`
		Now       time.Time  `json:"now"`
		RainUntil *time.Time `json:"rain_until"`
		Date      string     `json:"date"`
		Expected  RateKind   `json:"expected"`
	} `json:"rates"`
}

// loadCases lee los casos de un negocio.
func loadCases(t *testing.T, business string) caseFile {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "examples", "delivery", business+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Fees) == 0 || len(f.Locations) == 0 || len(f.Rates) == 0 {
		t.Fatalf("a %s le falta alguna lista de casos", business)
	}
	return f
}

// TestSharedDeliveryCases pasa los casos del envío de los dos negocios (contracts/examples/delivery/): los mismos que
// comprueba la implementación de referencia en JavaScript (verify.mjs).
func TestSharedDeliveryCases(t *testing.T) {
	for _, business := range []string{"el-machin", "taqueria"} {
		t.Run(business, func(t *testing.T) {
			f := loadCases(t, business)
			if problems := f.Settings.Validate(); len(problems) > 0 {
				t.Errorf("su configuración tiene problemas: %+v", problems)
			}

			for _, c := range f.Fees {
				for rate, want := range map[RateKind]*int64{Normal: c.NormalCents, Rain: c.RainCents} {
					got := f.Settings.Quote(c.DistanceM, rate)
					// DeepEqual sigue los punteros: compara los centavos y no en qué lugar de la memoria están.
					expected := Quote{DistanceM: c.DistanceM, ChargedKm: c.ChargedKm, Rate: rate, FeeCents: want}
					if want == nil {
						expected.Pending = BeyondMaxDistance
					}
					if !reflect.DeepEqual(got, expected) {
						t.Errorf("%d m con tarifa %s = %s, se esperaba %s", c.DistanceM, rate, asJSON(got), asJSON(expected))
					}
				}
			}

			for _, c := range f.Locations {
				meters := f.Settings.StreetDistanceM(f.Origin, c.To)
				if meters != c.DistanceM || chargedKm(meters) != c.ChargedKm {
					t.Errorf("%s = %d m, %d km; se esperaban %d m, %d km", c.ID, meters, chargedKm(meters), c.DistanceM, c.ChargedKm)
				}
			}

			start, err := time.Parse("15:04", f.DayStart)
			if err != nil {
				t.Fatal(err)
			}
			clock, err := businessday.NewClock(f.Timezone, time.Duration(start.Hour())*time.Hour+time.Duration(start.Minute())*time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range f.Rates {
				day, err := businessday.Parse(c.Date)
				if err != nil {
					t.Fatal(err)
				}
				if got := f.Settings.RateAt(clock, c.Now, c.RainUntil, day); got != c.Expected {
					t.Errorf("%s: tarifa %s, se esperaba %s", c.ID, got, c.Expected)
				}
			}
		})
	}
}

// asJSON escribe una cotización con sus centavos; %+v enseñaría la dirección del puntero.
func asJSON(q Quote) string {
	b, err := json.Marshal(q)
	if err != nil {
		return err.Error()
	}
	return string(b)
}

// TestWithoutRainTableTheNormalRateApplies: si el restaurante no tiene tabla de lluvia (o la quitó con la lluvia
// encendida), el pedido paga la normal en vez de quedarse sin precio.
func TestWithoutRainTableTheNormalRateApplies(t *testing.T) {
	s := Settings{StreetFactorPermille: DefaultStreetFactor, RainMinutes: DefaultRainMinutes, Normal: RateTable{Bands: []Band{{5, 4000}}}}
	now := time.Date(2026, time.December, 24, 19, 0, 0, 0, time.UTC)
	clock := businessday.Clock{Location: time.UTC}

	if got := s.RateAt(clock, now, new(now.Add(time.Hour)), clock.Date(now)); got != Normal {
		t.Errorf("tarifa %s, se esperaba la normal", got)
	}
	if got := s.Quote(1000, Rain); got.Rate != Normal || got.FeeCents == nil || *got.FeeCents != 4000 {
		t.Errorf("la cotización salió %s", asJSON(got))
	}
}

// TestQuoteToAPointInOneStep comprueba QuoteTo, que junta la distancia, la tarifa y el precio, y las dos formas de no estar
// configurada: sin ubicación y sin renglones.
func TestQuoteToAPointInOneStep(t *testing.T) {
	f := loadCases(t, "el-machin")
	clock := businessday.Clock{Location: time.UTC}
	now := time.Date(2026, time.December, 24, 19, 0, 0, 0, time.UTC)
	c := Config{Settings: f.Settings, Origin: &f.Origin, RainUntil: new(now.Add(time.Hour))}
	south := Point{Lat: 19.95, Lng: -104}

	if got := c.QuoteTo(clock, now, clock.Date(now), south); got.DistanceM != 7228 || got.Rate != Rain || got.FeeCents == nil || *got.FeeCents != 8000 || got.Pending != "" {
		t.Errorf("con lluvia = %s", asJSON(got))
	}
	if until := c.RainActive(now); until == nil || c.RainActive(*until) != nil {
		t.Errorf("la lluvia se apaga a las %v", until)
	}
	withoutOrigin, withoutBands := c, Config{Settings: DefaultSettings(), Origin: &f.Origin}
	withoutOrigin.Origin = nil
	for _, c := range []Config{withoutOrigin, withoutBands} {
		if got := c.QuoteTo(clock, now, clock.Date(now), south); got != (Quote{Pending: NotConfigured}) {
			t.Errorf("sin configurar = %s", asJSON(got))
		}
	}
}

// TestNewPointRoundsAndRejects: un punto se guarda con 6 decimales y tiene que existir en el globo.
func TestNewPointRoundsAndRejects(t *testing.T) {
	if p, ok := NewPoint(19.12345678, -104.98765432); !ok || p != (Point{19.123457, -104.987654}) {
		t.Errorf("punto = %+v, %v", p, ok)
	}
	for _, bad := range []Point{{90.1, 0}, {-91, 0}, {0, 180.5}, {0, -181}, {math.NaN(), 0}, {0, math.Inf(1)}} {
		if _, ok := NewPoint(bad.Lat, bad.Lng); ok {
			t.Errorf("se aceptó %+v", bad)
		}
	}
}

// TestDistanceToTheOtherSideOfTheWorld: el punto opuesto del globo es el caso en que el redondeo de los decimales podría
// dar un ángulo imposible; tiene que salir media vuelta a la Tierra.
func TestDistanceToTheOtherSideOfTheWorld(t *testing.T) {
	for _, from := range []Point{{0, 0}, {20, -104}, {32.5, -117}, {-33.3, 12.7}} {
		if got := straightLineM(from, Point{-from.Lat, from.Lng + 180}); got < 20_015_086 || got > 20_015_087 {
			t.Errorf("de %+v a su punto opuesto = %d m, se esperaban 20 015 087", from, got)
		}
	}
}

// TestValidateReportsEveryProblem: la revisión dice todos los problemas de una vez y en qué dato está cada uno.
func TestValidateReportsEveryProblem(t *testing.T) {
	// valid arma una configuración correcta; cada caso le descompone algo.
	valid := func() Settings {
		return Settings{
			StreetFactorPermille: DefaultStreetFactor,
			RainMinutes:          DefaultRainMinutes,
			Normal:               RateTable{Bands: []Band{{5, 4000}, {6, 5000}}, ExtraKmCents: 1000},
			Rain:                 &RateTable{Bands: []Band{{5, 5500}}, ExtraKmCents: 1500},
		}
	}
	tests := []struct {
		name   string
		change func(*Settings)
		want   []Problem
	}{
		{"correcta", func(*Settings) {}, nil},
		{"envío gratis cerca", func(s *Settings) { s.Normal.Bands[0].PriceCents = 0 }, nil},
		{"en los límites", func(s *Settings) {
			s.StreetFactorPermille, s.RainMinutes, s.MaxKm = MinStreetFactor, MaxRainMinutes, new(MaxDistanceKm)
			s.Normal.Bands[1] = Band{MaxDistanceKm, MaxFeeCents}
		}, nil},
		{"números fuera de rango", func(s *Settings) {
			s.StreetFactorPermille, s.RainMinutes, s.MaxKm = MinStreetFactor-1, MaxRainMinutes+1, new(0)
		}, []Problem{{"/street_factor_permille", OutOfRange}, {"/max_km", OutOfRange}, {"/rain_minutes", OutOfRange}}},
		{"tabla vacía", func(s *Settings) { s.Rain.Bands = nil }, []Problem{{"/rain/bands", NoBands}}},
		{"demasiados renglones", func(s *Settings) { s.Normal.Bands = make([]Band, MaxBands+1) }, []Problem{{"/normal/bands", OutOfRange}}},
		{"renglón repetido", func(s *Settings) { s.Normal.Bands[1].UpToKm = 5 }, []Problem{{"/normal/bands/1/up_to_km", NotAscending}}},
		{"renglones al revés", func(s *Settings) { s.Normal.Bands[1].UpToKm = 4 }, []Problem{{"/normal/bands/1/up_to_km", NotAscending}}},
		{"precios imposibles", func(s *Settings) {
			s.Normal.ExtraKmCents, s.Normal.Bands[0].PriceCents, s.Normal.Bands[0].UpToKm = -1, MaxFeeCents+1, 0
		}, []Problem{{"/normal/extra_km_cents", OutOfRange}, {"/normal/bands/0/up_to_km", OutOfRange}, {"/normal/bands/0/price_cents", OutOfRange}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := valid()
			tt.change(&s)
			if got := s.Validate(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("problemas = %+v, se esperaban %+v", got, tt.want)
			}
		})
	}
}
