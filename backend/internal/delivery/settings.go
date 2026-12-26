package delivery

import (
	"fmt" // Armar el JSON Pointer de cada problema.
)

// Límites de la configuración, los mismos del contrato y de los CHECK de la base.
const (
	// MinStreetFactor y MaxStreetFactor son el factor de calles en milésimos: de 1.0 (la línea recta) a 3.0.
	MinStreetFactor = 1000
	MaxStreetFactor = 3000
	// MinRainMinutes y MaxRainMinutes son cuánto puede durar encendida la lluvia si nadie la apaga.
	MinRainMinutes = 15
	MaxRainMinutes = 720
	// MaxDistanceKm es lo más lejos que puede llegar un renglón o la distancia máxima. También es el tope de una sucursal
	// que no puso distancia máxima.
	MaxDistanceKm = 200
	// MaxBands es cuántos renglones caben en una tabla.
	MaxBands = 50
	// MaxFeeCents es el precio más alto de un renglón o de un kilómetro extra: $10 000.00. Un cero de más se nota aquí y
	// no en la cuenta de un cliente.
	MaxFeeCents = 1_000_000
)

// Valores de fábrica de una sucursal que configura el reparto por primera vez.
const (
	// DefaultStreetFactor es 1.3: por calle se recorre cerca de un tercio más que en línea recta.
	DefaultStreetFactor = 1300
	// DefaultRainMinutes son 2 horas (decisión de Benjamín, 2026-12-25). Si sigue lloviendo, se vuelve a encender.
	DefaultRainMinutes = 120
)

// RateKind es una de las dos tarifas de envío.
type RateKind string

// Las tarifas de envío.
const (
	Normal RateKind = "normal"
	// Rain es la de lluvia: la encienden el cajero o el administrador cuando el proveedor la pide (CU-017).
	Rain RateKind = "rain"
)

// Band es un renglón del tarifario: hasta tantos kilómetros, tanto.
type Band struct {
	UpToKm     int   `json:"up_to_km"`
	PriceCents int64 `json:"price_cents"`
}

// RateTable es una tabla del tarifario.
type RateTable struct {
	// Bands son los renglones, de menor a mayor. No tienen que ir de uno en uno: «hasta 5 km» puede ser el primero.
	Bands []Band `json:"bands"`
	// ExtraKmCents es lo que se suma por cada kilómetro después del último renglón.
	ExtraKmCents int64 `json:"extra_km_cents"`
}

// Settings es la configuración del reparto de una sucursal, completa.
type Settings struct {
	// StreetFactorPermille es por cuánto se multiplica la línea recta para estimar la distancia por calle, en milésimos:
	// 1300 es 1.3. Entero, para no guardar decimales que no se pueden escribir exactos.
	StreetFactorPermille int `json:"street_factor_permille"`
	// MaxKm es hasta cuántos kilómetros cobrados tiene precio el envío; nil = sin distancia máxima propia
	// (queda MaxDistanceKm).
	MaxKm *int `json:"max_km"`
	// RainMinutes es cuánto dura encendida la lluvia si nadie la apaga.
	RainMinutes int       `json:"rain_minutes"`
	Normal      RateTable `json:"normal"`
	// Rain es la tabla de lluvia; nil si el restaurante cobra siempre lo mismo.
	Rain *RateTable `json:"rain"`
}

// DefaultSettings son los valores de fábrica de una sucursal que nunca se configuró. No traen renglones: así todo envío
// queda por confirmar hasta que alguien pone el tarifario. El factor y los minutos son los mismos valores por omisión de
// delivery_settings (una prueba del store lo comprueba).
func DefaultSettings() Settings {
	return Settings{StreetFactorPermille: DefaultStreetFactor, RainMinutes: DefaultRainMinutes, Normal: RateTable{Bands: []Band{}}}
}

// ProblemKind dice qué está mal en la configuración.
type ProblemKind int

// Los problemas de una configuración.
const (
	// OutOfRange: un número fuera de sus límites, o una lista demasiado larga.
	OutOfRange ProblemKind = iota
	// NoBands: una tabla sin renglones; no se podría cobrar nada con ella.
	NoBands
	// NotAscending: un renglón que no llega más lejos que el anterior; nunca se usaría.
	NotAscending
)

// Problem es algo que hay que corregir en una configuración.
type Problem struct {
	// Pointer es el JSON Pointer del dato, por ejemplo "/normal/bands/2/up_to_km".
	Pointer string
	Kind    ProblemKind
}

// Validate revisa una configuración completa antes de guardarla y devuelve todos sus problemas (ninguno si está bien).
func (s Settings) Validate() []Problem {
	var out []Problem
	if s.StreetFactorPermille < MinStreetFactor || s.StreetFactorPermille > MaxStreetFactor {
		out = append(out, Problem{"/street_factor_permille", OutOfRange})
	}
	if s.MaxKm != nil && (*s.MaxKm < 1 || *s.MaxKm > MaxDistanceKm) {
		out = append(out, Problem{"/max_km", OutOfRange})
	}
	if s.RainMinutes < MinRainMinutes || s.RainMinutes > MaxRainMinutes {
		out = append(out, Problem{"/rain_minutes", OutOfRange})
	}
	// Los tres puntos después de un slice lo reparten en argumentos: append agrega cada problema, no la lista entera.
	out = append(out, s.Normal.validate("/normal")...)
	if s.Rain != nil {
		out = append(out, s.Rain.validate("/rain")...)
	}
	return out
}

// validate revisa una tabla; pointer es dónde está en la configuración.
func (t RateTable) validate(pointer string) []Problem {
	var out []Problem
	if t.ExtraKmCents < 0 || t.ExtraKmCents > MaxFeeCents {
		out = append(out, Problem{pointer + "/extra_km_cents", OutOfRange})
	}
	if len(t.Bands) == 0 {
		return append(out, Problem{pointer + "/bands", NoBands})
	}
	if len(t.Bands) > MaxBands {
		return append(out, Problem{pointer + "/bands", OutOfRange})
	}
	for i, b := range t.Bands {
		at := fmt.Sprintf("%s/bands/%d", pointer, i)
		if b.UpToKm < 1 || b.UpToKm > MaxDistanceKm {
			out = append(out, Problem{at + "/up_to_km", OutOfRange})
		} else if i > 0 && b.UpToKm <= t.Bands[i-1].UpToKm {
			out = append(out, Problem{at + "/up_to_km", NotAscending})
		}
		if b.PriceCents < 0 || b.PriceCents > MaxFeeCents {
			out = append(out, Problem{at + "/price_cents", OutOfRange})
		}
	}
	return out
}
