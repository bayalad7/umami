package ordering

import (
	"slices" // Ordenar los rangos de un día.
	"time"   // Instantes y duraciones.

	"github.com/bayalad7/umami/backend/internal/businessday"
)

// Clock es el reloj de una sucursal: su zona horaria y a qué hora empieza su día de operación.
//
// Concepto de Go — alias: con «=», Clock no es un tipo nuevo sino otro nombre del mismo; quien usa este paquete no
// necesita importar businessday solo para nombrarlo.
type Clock = businessday.Clock

// Slot es una hora que el cliente puede elegir.
type Slot struct {
	// StartsAt es el instante; es lo que se manda al pedir.
	StartsAt time.Time
	// Local es la misma hora en el reloj de la sucursal, para enseñarla.
	Local LocalTime
}

// Day es un día de operación con al menos una hora disponible.
type Day struct {
	Date  time.Time
	Slots []Slot
}

// ModeAvailability es cuándo se puede pedir en una modalidad.
type ModeAvailability struct {
	Mode Mode
	// ASAP dice si ahora se acepta «lo antes posible».
	ASAP bool
	Days []Day
}

// Availability es lo que el cliente puede elegir en este momento (OrderSlots del contrato).
type Availability struct {
	Now time.Time
	// BusinessDate es el día de operación de hoy.
	BusinessDate time.Time
	Paused       bool
	// Modes son las modalidades que tienen algún horario configurado, aunque ahora no haya horas.
	Modes []ModeAvailability
}

// Available calcula qué días y horas se pueden elegir ahora (CU-002, CU-035).
//
// Las reglas son las de contracts/examples/ordering/README.md:
//   - hoy se ofrecen las horas a las que todavía les faltan PrepMinutes;
//   - otro día, además, solo antes de la hora de corte del día de operación anterior;
//   - «lo antes posible», solo mientras corre un rango de hoy;
//   - un día cerrado no tiene nada, y en pausa no hay nada.
//
// Por qué lo calcula el servidor y no la pantalla: el reloj del celular puede estar mal, y al crear la orden se revisa
// con esta misma función. Lo que se enseñó y lo que se acepta no pueden separarse.
func (c Config) Available(clock Clock, now time.Time) Availability {
	today := clock.Date(now)
	out := Availability{Now: now, BusinessDate: today, Paused: c.Paused, Modes: []ModeAvailability{}}
	for _, mode := range Modes {
		if !slices.ContainsFunc(c.Hours, func(h Hours) bool { return h.Mode == mode }) {
			continue
		}
		m := ModeAvailability{Mode: mode, Days: []Day{}}
		if !c.Paused {
			m.ASAP = c.asap(clock, mode, today, now)
			for ahead := range c.MaxDaysAhead + 1 { // range sobre un número cuenta 0, 1, 2… hasta uno menos.
				date := today.AddDate(0, 0, ahead)
				if slots := c.slotsOn(clock, mode, date, today, now); len(slots) > 0 {
					m.Days = append(m.Days, Day{Date: date, Slots: slots})
				}
			}
		}
		out.Modes = append(out.Modes, m)
	}
	return out
}

// hoursOn son los rangos de una modalidad en un día de operación, por hora de inicio; ninguno si el día está cerrado.
func (c Config) hoursOn(clock Clock, mode Mode, date time.Time) []Hours {
	if slices.ContainsFunc(c.ClosedDays, func(d ClosedDay) bool { return d.Day.Equal(date) }) {
		return nil
	}
	var out []Hours
	for _, h := range c.Hours {
		if h.Mode == mode && h.Weekday == date.Weekday() {
			out = append(out, h)
		}
	}
	slices.SortFunc(out, func(a, b Hours) int {
		aFrom, _ := a.span(clock)
		bFrom, _ := b.span(clock)
		return int(aFrom - bFrom) // Negativo si a va antes. Caben en un int: son menos de 24 horas.
	})
	return out
}

// asap dice si ahora corre un rango de hoy (con sus dos orillas incluidas).
func (c Config) asap(clock Clock, mode Mode, today, now time.Time) bool {
	return slices.ContainsFunc(c.hoursOn(clock, mode, today), func(h Hours) bool {
		from, to := h.span(clock)
		start, _ := clock.At(today, from) // Si esa hora no existe esa noche, vale el instante que le corresponde.
		end, _ := clock.At(today, to)
		return !now.Before(start) && !now.After(end)
	})
}

// slotsOn son las horas que se pueden elegir ahora para un día de operación.
func (c Config) slotsOn(clock Clock, mode Mode, date, today, now time.Time) []Slot {
	if c.Cutoff != nil && !date.Equal(today) {
		cutoff, _ := clock.At(date.AddDate(0, 0, -1), clock.Offset(time.Duration(*c.Cutoff)))
		if !now.Before(cutoff) {
			return nil // A la hora de corte en punto ya no se puede.
		}
	}
	earliest := now.Add(time.Duration(c.PrepMinutes) * time.Minute)
	var out []Slot
	for _, h := range c.hoursOn(clock, mode, date) {
		from, to := h.span(clock)
		for offset := from; offset <= to; offset += time.Duration(h.SlotMinutes) * time.Minute {
			at, exists := clock.At(date, offset)
			if !exists || at.Before(earliest) {
				continue
			}
			out = append(out, Slot{StartsAt: at, Local: LocalTime((clock.DayStart + offset) % (24 * time.Hour))})
		}
	}
	return out
}

// DeliveryDate dice en qué día de operación se entrega un pedido hecho ahora para esa hora (nil = lo antes posible);
// ok es false si esa hora no se puede elegir. Compara instantes, no textos: «14:00-06:00» y «20:00Z» son la misma hora.
func (a Availability) DeliveryDate(mode Mode, at *time.Time) (day time.Time, ok bool) {
	for _, m := range a.Modes {
		if m.Mode != mode {
			continue
		}
		if at == nil {
			return a.BusinessDate, m.ASAP
		}
		for _, d := range m.Days {
			if slices.ContainsFunc(d.Slots, func(s Slot) bool { return s.StartsAt.Equal(*at) }) {
				return d.Date, true
			}
		}
	}
	return time.Time{}, false
}
