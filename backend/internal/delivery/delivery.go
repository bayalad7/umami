// Package delivery es el dominio del reparto. Hoy calcula cuánto cuesta llevar un pedido: la distancia, los kilómetros
// que se cobran y el precio del tarifario de la sucursal, normal o de lluvia (CU-017).
//
// Cómo funciona: este paquete no habla con PostgreSQL ni con HTTP. Recibe la configuración de la sucursal y dos puntos, y
// responde; el store guarda y httpapi traduce (CLAUDE.md, «Reglas de Go»).
//
// Por qué así: el tarifario es lógica pura y se prueba con una tabla: los casos compartidos de
// contracts/examples/delivery/, que también pasa una implementación de referencia en JavaScript.
package delivery

import (
	"errors" // Errores con nombre.
	"math"   // Senos, cosenos y redondeo, solo para la distancia.
	"time"   // El instante y el día de la entrega.

	"github.com/bayalad7/umami/backend/internal/businessday"
)

// Errores con nombre que devuelve el store y que httpapi traduce.
var (
	// ErrEditConflict: alguien guardó el tarifario después de que se leyó.
	ErrEditConflict = errors.New("delivery: el tarifario cambió desde que se leyó")
	// ErrNoRainTable: se quiso encender la lluvia en una sucursal sin tabla de lluvia (RAIN_RATE_NOT_CONFIGURED).
	ErrNoRainTable = errors.New("delivery: la sucursal no tiene tabla de lluvia")
	// ErrBranchNotFound: la sucursal no existe, está archivada o es de otra empresa.
	ErrBranchNotFound = errors.New("delivery: la sucursal no existe")
)

// Point es un punto del mapa en grados (WGS 84, lo mismo que dan el GPS y los mapas).
//
// Por qué float64 aquí sí: una coordenada es una medida, no dinero. Los decimales se quedan en la distancia; en cuanto
// hay metros, todo lo que sigue se cuenta en enteros (ADR-0012).
type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// NewPoint revisa y arma un punto: latitud de -90 a 90 y longitud de -180 a 180, redondeado a 6 decimales (unos 11 cm).
//
// Por qué se redondea al entrar: la base guarda 6 decimales. Si la distancia se calculara con más, la que se guardó en la
// orden podría no salir igual al calcularla otra vez con el punto guardado.
func NewPoint(lat, lng float64) (Point, bool) {
	if !(math.Abs(lat) <= 90 && math.Abs(lng) <= 180) { // Escrito así, NaN («no es un número») tampoco pasa.
		return Point{}, false
	}
	const micro = 1e6
	return Point{Lat: math.Round(lat*micro) / micro, Lng: math.Round(lng*micro) / micro}, true
}

// earthRadiusM es el radio de la Tierra en metros, como si fuera una esfera. No lo es del todo: el error es de menos de
// 0.6 %, mucho menor que lo que se aproxima con el factor de calles.
const earthRadiusM = 6_371_000

// straightLineM son los metros en línea recta entre dos puntos, por encima de la superficie, redondeados al metro.
//
// Cómo funciona: es la fórmula de haversine. Con las dos latitudes y las diferencias de latitud y longitud da el ángulo
// que separa los puntos vistos desde el centro de la Tierra; ese ángulo por el radio es la distancia. Se usa esta y no el
// teorema de Pitágoras porque un grado de longitud mide menos mientras más lejos se está del ecuador.
func straightLineM(from, to Point) int {
	// En Go, math.Sin y math.Cos reciben radianes: una vuelta completa son 2π, no 360.
	const radians = math.Pi / 180
	lat1, lat2 := from.Lat*radians, to.Lat*radians
	halfLat := math.Sin((lat2 - lat1) / 2)
	halfLng := math.Sin((to.Lng - from.Lng) * radians / 2)
	h := halfLat*halfLat + math.Cos(lat1)*math.Cos(lat2)*halfLng*halfLng
	// h va de 0 a 1, pero en dos puntos opuestos del globo el redondeo de los decimales puede dar un poco más de 1, y
	// math.Asin de eso es NaN («no es un número»). min lo evita.
	angle := 2 * math.Asin(math.Sqrt(min(h, 1)))
	return int(math.Round(angle * earthRadiusM))
}

// StreetDistanceM son los metros que se estiman por calle: la línea recta por el factor de calles de la sucursal,
// redondeados al metro.
func (s Settings) StreetDistanceM(from, to Point) int {
	// Entre enteros, «/» tira los decimales. Sumar la mitad del divisor antes de dividir redondea: medio metro sube.
	return (straightLineM(from, to)*s.StreetFactorPermille + 500) / 1000
}

// chargedKm son los kilómetros que se cobran por una distancia: a partir de medio kilómetro, el siguiente (5.4 → 5,
// 5.5 → 6). Al menos uno: nadie espera leer «Envío · 0 km».
func chargedKm(distanceM int) int {
	return max(1, (distanceM+500)/1000)
}

// PendingReason es por qué un envío queda por confirmar.
type PendingReason string

// Los motivos.
const (
	// BeyondMaxDistance: más lejos de lo que lleva la sucursal.
	BeyondMaxDistance PendingReason = "beyond_max_distance"
	// NotConfigured: la sucursal no tiene ubicación o tarifario.
	NotConfigured PendingReason = "not_configured"
)

// Quote es el costo de una entrega y de dónde sale. Con Pending = NotConfigured, lo demás queda en su valor cero.
type Quote struct {
	// DistanceM son los metros por calle.
	DistanceM int
	// ChargedKm son los kilómetros cobrados.
	ChargedKm int
	// Rate es la tarifa que se usó.
	Rate RateKind
	// FeeCents es el envío en centavos; nil si queda más lejos de lo que lleva la sucursal: entonces está «por confirmar» y lo decide el
	// restaurante. Es un puntero para no confundir «no se sabe» con «gratis» (0).
	FeeCents *int64
	// Pending es por qué no hay precio; "" si lo hay.
	Pending PendingReason
}

// Quote calcula el envío de una distancia por calle con una de las dos tarifas.
//
// Sin tabla de lluvia, pedir Rain da la normal: el restaurante pudo quitar la tabla con la lluvia encendida, y un pedido
// no se queda sin precio por eso.
func (s Settings) Quote(distanceM int, rate RateKind) Quote {
	table := s.Normal
	if rate == Rain && s.Rain != nil {
		table = *s.Rain // El asterisco lee el valor al que apunta el puntero.
	} else {
		rate = Normal
	}
	out := Quote{DistanceM: distanceM, ChargedKm: chargedKm(distanceM), Rate: rate}
	// Sin distancia máxima propia queda la de todos, MaxDistanceKm: un marcador en otro país es un error, y no una entrega
	// de miles de pesos.
	farthest := MaxDistanceKm
	if s.MaxKm != nil {
		farthest = *s.MaxKm
	}
	if out.ChargedKm > farthest {
		out.Pending = BeyondMaxDistance
		return out // FeeCents se queda en nil: por confirmar.
	}
	out.FeeCents = table.feeCents(out.ChargedKm)
	return out
}

// feeCents es el precio de unos kilómetros: el del primer renglón que los alcanza o, después del último, su precio más
// cada kilómetro extra. nil si la tabla no tiene renglones, que Validate no deja guardar.
func (t RateTable) feeCents(km int) *int64 {
	if len(t.Bands) == 0 {
		return nil
	}
	for _, b := range t.Bands { // Van de menor a mayor (Validate): el primero que alcanza es el que toca.
		if km <= b.UpToKm {
			return &b.PriceCents
		}
	}
	last := t.Bands[len(t.Bands)-1]
	// new con un valor (Go 1.26) da un puntero a ese valor, sin una variable de por medio.
	return new(last.PriceCents + int64(km-last.UpToKm)*t.ExtraKmCents)
}

// RateAt dice qué tarifa paga un pedido hecho ahora para el día de operación day. rainUntil es hasta cuándo está
// encendida la lluvia; nil si está apagada.
//
// La lluvia se apaga sola porque no se guarda «encendida» sino su hora de término: al llegar, deja de aplicar sin que
// nadie toque nada ni corra un trabajo. Y solo cuenta para hoy: si llueve ahora, un pedido para el sábado paga la normal.
func (s Settings) RateAt(clock businessday.Clock, now time.Time, rainUntil *time.Time, day time.Time) RateKind {
	if s.Rain == nil || rainUntil == nil || !now.Before(*rainUntil) || !day.Equal(clock.Date(now)) {
		return Normal
	}
	return Rain
}

// Config es todo lo que decide cuánto cuesta un envío en una sucursal: el tarifario, de dónde salen los pedidos y hasta
// cuándo está encendida la lluvia.
type Config struct {
	Settings
	// Origin es la ubicación de la sucursal; nil si no se ha capturado.
	Origin *Point
	// Version sube cada vez que se guarda el tarifario; 0 si nunca se ha guardado. De aquí sale el ETag.
	Version int
	// RainUntil es a qué hora se apaga la lluvia; nil si está apagada. Puede ser una hora que ya pasó.
	RainUntil *time.Time
}

// QuoteTo calcula cuánto cuesta llevar a un punto un pedido hecho ahora para el día de operación day. Sin ubicación de la
// sucursal o sin tarifario, el envío queda por confirmar.
func (c Config) QuoteTo(clock businessday.Clock, now, day time.Time, to Point) Quote {
	if c.Origin == nil || len(c.Normal.Bands) == 0 {
		return Quote{Pending: NotConfigured}
	}
	return c.Quote(c.StreetDistanceM(*c.Origin, to), c.RateAt(clock, now, c.RainUntil, day))
}

// RainActive dice a qué hora se apaga la lluvia si ahora está encendida; nil si no lo está.
func (c Config) RainActive(now time.Time) *time.Time {
	if c.Rain == nil || c.RainUntil == nil || !now.Before(*c.RainUntil) {
		return nil
	}
	return c.RainUntil
}
