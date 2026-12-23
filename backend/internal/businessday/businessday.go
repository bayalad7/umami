// Package businessday calcula el día de operación de una sucursal (`business_date` en el contrato).
//
// El día de operación no es el del calendario: un restaurante que abre de 13:00 a 02:00 sigue en el «martes» a la una
// de la mañana del miércoles. Cada sucursal dice a qué hora empieza su día (branches.business_day_starts_at, 05:00 de
// fábrica, P-061) y en qué zona horaria está (branches.timezone).
//
// Cómo funciona: se pasa el instante a la hora local de la sucursal; si el reloj local todavía no llega a la hora de
// inicio, el día de operación es el día anterior del calendario.
//
// Por qué un paquete propio: lo usan el menú (lo agotado se mide por día de entrega), los pedidos, los turnos y los
// reportes. No habla con la base ni con HTTP: recibe los datos y responde, y se prueba con una tabla.
package businessday

import (
	"errors" // errors.New para los errores de entrada.
	"fmt"    // fmt.Errorf con %w.
	"time"   // Instantes, zonas horarias y duraciones.
)

// Layout es el formato de un día de operación en el contrato (`BusinessDate`, RFC 3339 completo-fecha): 2026-12-24.
//
// En Go, los formatos de fecha se escriben con una fecha de ejemplo fija: «2006-01-02» significa año-mes-día.
const Layout = "2006-01-02"

// Clock es dónde y desde qué hora cuenta su día una sucursal.
type Clock struct {
	// Location es la zona horaria de la sucursal (time.LoadLocation("America/Mexico_City")).
	Location *time.Location
	// DayStart es la hora local a la que empieza el día de operación, contada desde la medianoche: 5 * time.Hour es
	// 05:00. Va de 0 a menos de 24 horas.
	DayStart time.Duration
}

// NewClock arma el reloj de una sucursal a partir de lo que guarda la base: el nombre de la zona horaria (IANA) y la
// hora de inicio. Un nombre que Go no conoce o una hora fuera de 00:00–23:59 son un error.
func NewClock(timezone string, dayStart time.Duration) (Clock, error) {
	// LoadLocation busca la zona en la base de zonas horarias del sistema (o la que trae Go): "UTC", "America/Tijuana"…
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return Clock{}, fmt.Errorf("businessday: zona horaria desconocida %q: %w", timezone, err)
	}
	if dayStart < 0 || dayStart >= 24*time.Hour {
		return Clock{}, errors.New("businessday: la hora de inicio del día tiene que estar entre 00:00 y 23:59")
	}
	return Clock{Location: loc, DayStart: dayStart}, nil
}

// Date devuelve el día de operación en que cae el instante now, como una fecha a la medianoche en UTC (solo importan
// el año, el mes y el día).
//
// Por qué se compara el reloj local y no se resta DayStart al instante: el día que cambia el horario de verano, restar
// cinco horas «de reloj» no es restar cinco horas reales. Comparar la hora que marca el reloj de la sucursal da siempre
// la respuesta que espera quien está en el restaurante.
func (c Clock) Date(now time.Time) time.Time {
	// In convierte el instante a la hora local de la sucursal sin cambiar el instante.
	local := now.In(c.Location)
	// Cuánto ha pasado desde la medianoche según el reloj local.
	sinceMidnight := time.Duration(local.Hour())*time.Hour + time.Duration(local.Minute())*time.Minute +
		time.Duration(local.Second())*time.Second + time.Duration(local.Nanosecond())
	year, month, day := local.Date()
	if sinceMidnight < c.DayStart {
		// Todavía es «ayer» para el restaurante. time.Date normaliza el día 0 al último del mes anterior.
		day--
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// Today es Date con el instante now formateado como en el contrato («2026-12-24»).
func (c Clock) Today(now time.Time) string {
	return c.Date(now).Format(Layout)
}

// Parse lee un día de operación del contrato («2026-12-24») como fecha a la medianoche en UTC.
func Parse(s string) (time.Time, error) {
	// time.Parse sin zona en el formato devuelve la fecha en UTC.
	d, err := time.Parse(Layout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("businessday: %q no es una fecha AAAA-MM-DD: %w", s, err)
	}
	return d, nil
}
