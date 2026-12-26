// Package ordering es el dominio de los pedidos: cuándo recibe pedidos en línea una sucursal y, desde el tramo de la
// orden, qué se le puede pedir y cómo se crea (casos CU-001, CU-002, CU-025 y CU-035; ADR-0030).
//
// Cómo funciona: este paquete no habla con PostgreSQL ni con HTTP. Recibe la configuración de la sucursal, su reloj y la
// hora, y responde; el store guarda y httpapi traduce (CLAUDE.md, «Reglas de Go»).
//
// Por qué así: las reglas de los horarios son lógica pura y se prueban con una tabla: los casos compartidos de
// contracts/examples/ordering/, que también pasa una implementación de referencia en JavaScript.
package ordering

import (
	"encoding/json" // Leer y escribir una hora como texto.
	"errors"        // Errores con nombre.
	"fmt"           // Dar formato a una hora.
	"slices"        // Ordenar los rangos y buscar repetidos.
	"time"          // Horas, días de la semana e instantes.
)

// Errores con nombre que devuelve el store y que httpapi traduce.
var (
	// ErrEditConflict: alguien guardó la configuración después de que se leyó.
	ErrEditConflict = errors.New("ordering: la configuración cambió desde que se leyó")
	// ErrDayNotClosed: se quiso abrir un día que no estaba cerrado.
	ErrDayNotClosed = errors.New("ordering: ese día no está cerrado")
)

// Límites de la configuración, los mismos del contrato y de los CHECK de la base.
const (
	MaxPrepMinutes    = 1440
	MaxDaysAheadLimit = 60
	MinSlotMinutes    = 5
	MaxSlotMinutes    = 240
	MaxHours          = 100
	MaxPaymentOptions = 20
	MaxReasonChars    = 120
	// MaxOfferedSlots es cuántas horas puede llegar a ofrecer una sucursal de una sola vez, sumando días y modalidades:
	// cada consulta de horarios las calcula y las manda todas. Diario de 9:00 a 21:00 cada 15 minutos en las dos
	// modalidades, con 14 días de anticipación, son unas 2 100.
	MaxOfferedSlots = 3000
)

// Mode es la modalidad de un pedido en línea (OnlineServiceMode del contrato).
type Mode string

// Las modalidades de un pedido en línea. «Comer aquí» no se pide por la web.
const (
	Pickup   Mode = "pickup"
	Delivery Mode = "delivery"
)

// Modes son las modalidades, en el orden en que se enseñan.
var Modes = []Mode{Pickup, Delivery}

// PaymentMethod es cómo paga el cliente.
type PaymentMethod string

// Las formas de pago de la fase 1. La tarjeta y el pago en línea llegan en la 3.2.
const (
	Cash     PaymentMethod = "cash"
	Transfer PaymentMethod = "transfer"
)

// PaymentTiming es cuándo paga.
type PaymentTiming string

// Cuándo se paga: por adelantado (la orden espera la transferencia antes de pasar a cocina) o al recibir.
const (
	Prepay    PaymentTiming = "prepay"
	OnReceipt PaymentTiming = "on_receipt"
)

// PaymentOption es una forma de pago que la sucursal acepta en una modalidad.
type PaymentOption struct {
	Mode   Mode          `json:"service_mode"`
	Method PaymentMethod `json:"method"`
	Timing PaymentTiming `json:"timing"`
}

// LocalTime es una hora del reloj de la sucursal, contada desde la medianoche; en JSON se escribe «13:30».
//
// Concepto de Go — un tipo propio sobre otro: LocalTime guarda lo mismo que un time.Duration, pero con sus propios
// métodos. Al tener MarshalJSON y UnmarshalJSON, encoding/json los usa solos y en el JSON se ve «13:30» en lugar de un
// número de nanosegundos.
type LocalTime time.Duration

// ParseLocalTime lee una hora «HH:MM», de 00:00 a 23:59, siempre con dos cifras.
func ParseLocalTime(s string) (LocalTime, bool) {
	// time.Parse con «15:04» también acepta «9:05»; el contrato pide dos cifras, y por eso se revisa el largo.
	t, err := time.Parse("15:04", s)
	if err != nil || len(s) != len("15:04") {
		return 0, false
	}
	return LocalTime(time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute), true
}

// String escribe la hora como «13:30». Es el método que usan fmt y los mensajes.
func (t LocalTime) String() string {
	d := time.Duration(t)
	return fmt.Sprintf("%02d:%02d", int(d.Hours()), int(d.Minutes())%60)
}

// MarshalJSON escribe la hora entre comillas: "13:30".
func (t LocalTime) MarshalJSON() ([]byte, error) { return json.Marshal(t.String()) }

// UnmarshalJSON lee la hora de un texto «13:30».
func (t *LocalTime) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	parsed, ok := ParseLocalTime(s)
	if !ok {
		return fmt.Errorf("ordering: %q no es una hora HH:MM", s)
	}
	*t = parsed
	return nil
}

// Hours es un rango de un día de operación en que se reciben pedidos de una modalidad: de StartsAt a EndsAt (incluida),
// una hora cada SlotMinutes. Si EndsAt es menor que StartsAt, es del día siguiente del calendario.
type Hours struct {
	// Weekday es el día de operación. time.Weekday numera igual que el contrato y la base: 0 es domingo y 6, sábado.
	Weekday     time.Weekday `json:"weekday"`
	Mode        Mode         `json:"service_mode"`
	StartsAt    LocalTime    `json:"starts_at"`
	EndsAt      LocalTime    `json:"ends_at"`
	SlotMinutes int          `json:"slot_minutes"`
}

// Settings es la configuración que edita el administrador, completa (OnlineOrderingInput del contrato).
type Settings struct {
	// Cutoff es la hora de corte: hasta esa hora del día de operación anterior se puede pedir para un día. nil = sin
	// corte. No aplica a los pedidos del mismo día (P-031).
	Cutoff *LocalTime `json:"cutoff_time"`
	// PrepMinutes es la anticipación mínima de una hora de hoy y cuánto antes pasa a cocina un programado (CU-010).
	PrepMinutes int `json:"prep_minutes"`
	// MaxDaysAhead es con cuántos días de anticipación se puede programar; 0 = solo hoy.
	MaxDaysAhead   int             `json:"max_days_ahead"`
	PaymentOptions []PaymentOption `json:"payment_options"`
	Hours          []Hours         `json:"hours"`
	// TransferAccount es la cuenta para quien paga por transferencia; nil si no se ha puesto (ADR-0033).
	TransferAccount *TransferAccount `json:"transfer_account"`
	// WhatsappPhone es el WhatsApp para los clientes, con código de país; nil si no hay.
	WhatsappPhone *string `json:"whatsapp_phone"`
}

// DefaultSettings son los valores de fábrica de una sucursal que nunca se configuró. No traen horarios: así una sucursal
// nueva no recibe pedidos en línea hasta que alguien los pone. Los minutos y los días son los mismos valores por omisión
// de branch_settings (una prueba del store lo comprueba).
func DefaultSettings() Settings {
	return Settings{PrepMinutes: 30, MaxDaysAhead: 14, PaymentOptions: []PaymentOption{}, Hours: []Hours{}}
}

// ClosedDay es un día de operación en que no se reciben pedidos en línea.
type ClosedDay struct {
	Day time.Time // A la medianoche en UTC, como los días de businessday.
	// Reason es por qué se cierra, para el personal; nil si no se dijo.
	Reason *string
}

// Config es todo lo que decide si una sucursal recibe pedidos: la configuración, la pausa y los días cerrados.
type Config struct {
	Settings
	// Version sube cada vez que se guarda Settings; 0 si nunca se ha guardado. De aquí sale el ETag.
	Version int
	Paused  bool
	// ClosedDays son los días cerrados de hoy en adelante, en orden.
	ClosedDays []ClosedDay
}

// ProblemKind dice qué está mal en la configuración.
type ProblemKind int

// Los problemas de una configuración.
const (
	// OutOfRange: un número fuera de sus límites, o una lista demasiado larga.
	OutOfRange ProblemKind = iota
	// UnknownValue: una modalidad, una forma de pago o un momento que no existe.
	UnknownValue
	// CashPrepay: efectivo por adelantado, que no existe.
	CashPrepay
	// Repeated: la misma forma de pago dos veces.
	Repeated
	// EndsNextDay: el rango pasa de la hora a la que empieza el siguiente día de operación.
	EndsNextDay
	// Overlap: dos rangos del mismo día y modalidad se tocan o se enciman (HOURS_OVERLAP).
	Overlap
	// MissingPayment: una modalidad con horarios no tiene forma de pago; se podría elegir la hora pero no pedir.
	MissingPayment
	// TooManySlots: con esos días de anticipación se ofrecerían más de MaxOfferedSlots horas.
	TooManySlots
	// BadName: el banco o el titular está vacío, es muy largo o trae espacios en las orillas.
	BadName
	// BadCLABE: la CLABE no tiene 18 dígitos o su dígito verificador no corresponde.
	BadCLABE
	// BadWhatsapp: el WhatsApp no trae código de país o no es un número.
	BadWhatsapp
)

// Problem es algo que hay que corregir en una configuración.
type Problem struct {
	// Pointer es el JSON Pointer del dato, por ejemplo "/hours/2/ends_at".
	Pointer string
	Kind    ProblemKind
}

// Validate revisa una configuración completa antes de guardarla y devuelve todos sus problemas (ninguno si está bien).
// Recibe el reloj de la sucursal porque un rango tiene que caber en un día de operación, que cada una empieza a su hora.
func (s Settings) Validate(clock Clock) []Problem {
	var out []Problem
	add := func(kind ProblemKind, format string, args ...any) {
		out = append(out, Problem{Pointer: fmt.Sprintf(format, args...), Kind: kind})
	}
	if s.PrepMinutes < 0 || s.PrepMinutes > MaxPrepMinutes {
		add(OutOfRange, "/prep_minutes")
	}
	if s.MaxDaysAhead < 0 || s.MaxDaysAhead > MaxDaysAheadLimit {
		add(OutOfRange, "/max_days_ahead")
	}
	if len(s.PaymentOptions) > MaxPaymentOptions {
		add(OutOfRange, "/payment_options")
	}
	for i, p := range s.PaymentOptions {
		switch {
		case !slices.Contains(Modes, p.Mode):
			add(UnknownValue, "/payment_options/%d/service_mode", i)
		case p.Method != Cash && p.Method != Transfer:
			add(UnknownValue, "/payment_options/%d/method", i)
		case p.Timing != Prepay && p.Timing != OnReceipt:
			add(UnknownValue, "/payment_options/%d/timing", i)
		case p.Method == Cash && p.Timing == Prepay:
			add(CashPrepay, "/payment_options/%d/timing", i)
		// s.PaymentOptions[:i] son las anteriores a esta. Dos structs con los mismos campos son iguales con ==, y por eso
		// slices.Contains las puede buscar.
		case slices.Contains(s.PaymentOptions[:i], p):
			add(Repeated, "/payment_options/%d", i)
		}
	}

	if s.TransferAccount != nil {
		s.TransferAccount.validate(add)
	}
	if s.WhatsappPhone != nil && !whatsappPattern.MatchString(*s.WhatsappPhone) {
		add(BadWhatsapp, "/whatsapp_phone")
	}

	if len(s.Hours) > MaxHours {
		add(OutOfRange, "/hours")
		return out // Con una lista así no vale la pena comparar todos contra todos.
	}
	for _, mode := range Modes {
		offered := slices.ContainsFunc(s.Hours, func(h Hours) bool { return h.Mode == mode })
		payable := slices.ContainsFunc(s.PaymentOptions, func(p PaymentOption) bool { return p.Mode == mode })
		if offered && !payable {
			add(MissingPayment, "/payment_options")
			break // El dato que hay que corregir es el mismo: basta decirlo una vez.
		}
	}
	for i, h := range s.Hours {
		valid := true
		if h.Weekday < time.Sunday || h.Weekday > time.Saturday {
			add(OutOfRange, "/hours/%d/weekday", i)
			valid = false
		}
		if !slices.Contains(Modes, h.Mode) {
			add(UnknownValue, "/hours/%d/service_mode", i)
			valid = false
		}
		if h.SlotMinutes < MinSlotMinutes || h.SlotMinutes > MaxSlotMinutes {
			add(OutOfRange, "/hours/%d/slot_minutes", i)
		}
		from, to := h.span(clock)
		if to < from {
			add(EndsNextDay, "/hours/%d/ends_at", i)
			valid = false
		}
		if !valid {
			continue
		}
		for _, other := range s.Hours[:i] {
			otherFrom, otherTo := other.span(clock)
			// Dos rangos se tocan si cada uno empieza antes de que el otro termine (o justo cuando termina: esa hora se
			// ofrecería dos veces).
			if other.Weekday == h.Weekday && other.Mode == h.Mode && otherFrom <= otherTo && from <= otherTo && otherFrom <= to {
				add(Overlap, "/hours/%d", i)
				break
			}
		}
	}
	if len(out) == 0 && s.maxOffered(clock) > MaxOfferedSlots {
		add(TooManySlots, "/max_days_ahead")
	}
	return out
}

// maxOffered es cuántas horas se ofrecerían como máximo. Solo sirve con una configuración ya revisada: con slot_minutes en
// cero dividiría entre cero.
func (s Settings) maxOffered(clock Clock) int {
	days := s.MaxDaysAhead + 1 // Hoy también cuenta.
	weeks := (days + 6) / 7    // Cuántas veces cabe como máximo un mismo día de la semana, redondeado hacia arriba.
	total := 0
	for _, h := range s.Hours {
		from, to := h.span(clock)
		total += (int((to-from)/time.Minute)/h.SlotMinutes + 1) * weeks
	}
	return total
}

// span es el rango contado desde que empieza el día de operación. Si to es menor que from, el rango no cabe en el día.
func (h Hours) span(clock Clock) (from, to time.Duration) {
	return clock.Offset(time.Duration(h.StartsAt)), clock.Offset(time.Duration(h.EndsAt))
}
