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

// Reason es por qué un día con horario no se puede elegir.
type Reason string

// Los motivos. Si aplica más de uno, vale el primero de esta lista.
const (
	// DayClosed: la sucursal cerró ese día.
	DayClosed Reason = "closed"
	// PastCutoff: ya pasó la hora de corte para ese día.
	PastCutoff Reason = "past_cutoff"
	// NoSlotsLeft: ya no queda ninguna hora con tiempo para prepararla (casi siempre, hoy).
	NoSlotsLeft Reason = "no_slots_left"
)

// UnavailableDay es un día que tiene horario pero ahora no se puede elegir. Sin él, el día solo desaparecería de la lista y
// el cliente no sabría si el restaurante no abre o si llegó tarde.
type UnavailableDay struct {
	Date   time.Time
	Reason Reason
	// AvailableFrom es, con PastCutoff, desde cuándo se puede otra vez: cuando empieza ese día de operación. nil en los demás.
	AvailableFrom *time.Time
}

// ModeAvailability es cuándo se puede pedir en una modalidad.
type ModeAvailability struct {
	Mode Mode
	// ASAP dice si ahora se acepta «lo antes posible».
	ASAP bool
	Days []Day
	// Unavailable son los días con horario que ahora no se pueden elegir, en orden; vacía en pausa.
	Unavailable []UnavailableDay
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
//   - un día cerrado no tiene nada, y en pausa no hay nada;
//   - de cada día que tiene horario y no se ofrece se dice por qué (Unavailable).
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
		m := ModeAvailability{Mode: mode, Days: []Day{}, Unavailable: []UnavailableDay{}}
		if !c.Paused {
			m.ASAP = c.asap(clock, mode, today, now)
			for ahead := range c.MaxDaysAhead + 1 { // range sobre un número cuenta 0, 1, 2… hasta uno menos.
				date := today.AddDate(0, 0, ahead)
				if len(c.hoursOf(clock, mode, date)) == 0 {
					continue // Sin horario ese día: no falta, no lo hay.
				}
				slots, missing := c.slotsOn(clock, mode, date, today, now)
				if missing != nil {
					m.Unavailable = append(m.Unavailable, *missing)
				} else {
					m.Days = append(m.Days, Day{Date: date, Slots: slots})
				}
			}
		}
		out.Modes = append(out.Modes, m)
	}
	return out
}

// closedOn dice si la sucursal cerró ese día de operación.
func (c Config) closedOn(date time.Time) bool {
	return slices.ContainsFunc(c.ClosedDays, func(d ClosedDay) bool { return d.Day.Equal(date) })
}

// hoursOf son los rangos de una modalidad en un día de operación, por hora de inicio, esté cerrado ese día o no.
func (c Config) hoursOf(clock Clock, mode Mode, date time.Time) []Hours {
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
	return !c.closedOn(today) && slices.ContainsFunc(c.hoursOf(clock, mode, today), func(h Hours) bool {
		from, to := h.span(clock)
		start, _ := clock.At(today, from) // Si esa hora no existe esa noche, vale el instante que le corresponde.
		end, _ := clock.At(today, to)
		return !now.Before(start) && !now.After(end)
	})
}

// slotsOn son las horas que se pueden elegir ahora para un día de operación con horario o, si no hay ninguna, por qué.
func (c Config) slotsOn(clock Clock, mode Mode, date, today, now time.Time) ([]Slot, *UnavailableDay) {
	if c.closedOn(date) {
		return nil, &UnavailableDay{Date: date, Reason: DayClosed}
	}
	if c.Cutoff != nil && !date.Equal(today) {
		cutoff, _ := clock.At(date.AddDate(0, 0, -1), clock.Offset(time.Duration(*c.Cutoff)))
		if !now.Before(cutoff) {
			// A la hora de corte en punto ya no se puede. El corte no aplica el mismo día: se puede otra vez cuando empieza.
			from, _ := clock.At(date, 0)
			return nil, &UnavailableDay{Date: date, Reason: PastCutoff, AvailableFrom: &from}
		}
	}
	earliest := now.Add(time.Duration(c.PrepMinutes) * time.Minute)
	var out []Slot
	for _, h := range c.hoursOf(clock, mode, date) {
		from, to := h.span(clock)
		for offset := from; offset <= to; offset += time.Duration(h.SlotMinutes) * time.Minute {
			at, exists := clock.At(date, offset)
			if !exists || at.Before(earliest) {
				continue
			}
			out = append(out, Slot{StartsAt: at, Local: LocalTime((clock.DayStart + offset) % (24 * time.Hour))})
		}
	}
	if len(out) == 0 {
		return nil, &UnavailableDay{Date: date, Reason: NoSlotsLeft}
	}
	return out, nil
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
