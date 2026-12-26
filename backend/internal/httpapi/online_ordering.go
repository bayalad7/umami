package httpapi

import (
	"context"  // Firma de OnlineOrderingStore.
	"errors"   // errors.Is.
	"fmt"      // Punteros a un dato de una lista.
	"net/http" // Handlers.
	"strconv"  // La versión dentro del ETag.
	"strings"  // Quitar las comillas y el prefijo del ETag.
	"time"     // Instantes y días.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/text" // Limpiar y revisar el motivo de un cierre.
)

// Rutas de los pedidos en línea de una sucursal (contrato 0.8.0, sesión 1.4.3, ADR-0030): los días y horas que puede
// elegir el cliente (pública) y la configuración que edita el administrador (ManageOnlineOrdering, CU-025). Las reglas
// son de internal/ordering; leer y guardar, del store.

// OnlineOrderingStore es lo que estas rutas necesitan del store (*store.Store la cumple).
type OnlineOrderingStore interface {
	// LoadOnlineOrdering lee la configuración con los días cerrados desde el día from.
	LoadOnlineOrdering(ctx context.Context, companyID, branchID uuid.UUID, from time.Time) (ordering.Config, error)
	// SaveOnlineOrdering reemplaza la configuración; ordering.ErrEditConflict si ya no está en readVersion.
	SaveOnlineOrdering(ctx context.Context, companyID, actor, branchID uuid.UUID, readVersion int, s ordering.Settings) error
	SetOnlineOrdersPaused(ctx context.Context, companyID, actor, branchID uuid.UUID, paused bool) error
	CloseDay(ctx context.Context, companyID, actor, branchID uuid.UUID, day ordering.ClosedDay) error
	// ReopenDay abre un día cerrado; ordering.ErrDayNotClosed si no lo estaba.
	ReopenDay(ctx context.Context, companyID, actor, branchID uuid.UUID, day time.Time) error
}

// withOnlineOrdering devuelve el handler solo si hay OnlineOrderingStore y MenuStore (de ahí sale el reloj de la
// sucursal, con FindOpenBranch); si no, nil (la ruta no se registra).
func withOnlineOrdering(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.ordering == nil || h.menu == nil {
			return nil
		}
		return f(h)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos (los del contrato)
// ---------------------------------------------------------------------------------------------------------------

type orderSlotJSON struct {
	StartsAt  time.Time          `json:"starts_at"`
	LocalTime ordering.LocalTime `json:"local_time"`
}

type orderDayJSON struct {
	Date  string          `json:"date"`
	Slots []orderSlotJSON `json:"slots"`
}

type unavailableDayJSON struct {
	Date          string          `json:"date"`
	Reason        ordering.Reason `json:"reason"`
	AvailableFrom *time.Time      `json:"available_from"`
}

type orderModeJSON struct {
	ServiceMode     ordering.Mode        `json:"service_mode"`
	ASAPAvailable   bool                 `json:"asap_available"`
	Days            []orderDayJSON       `json:"days"`
	UnavailableDays []unavailableDayJSON `json:"unavailable_days"`
}

type orderSlotsJSON struct {
	BranchID       uuid.UUID                `json:"branch_id"`
	Timezone       string                   `json:"timezone"`
	Now            time.Time                `json:"now"`
	BusinessDate   string                   `json:"business_date"`
	Paused         bool                     `json:"paused"`
	CutoffTime     *ordering.LocalTime      `json:"cutoff_time"`
	PaymentOptions []ordering.PaymentOption `json:"payment_options"`
	Modes          []orderModeJSON          `json:"modes"`
}

type closedDayJSON struct {
	Date   string  `json:"date"`
	Reason *string `json:"reason"`
}

// onlineOrderingJSON «incrusta» ordering.Settings: sus campos salen en el JSON al mismo nivel que los de este struct.
type onlineOrderingJSON struct {
	ordering.Settings
	Paused     bool            `json:"paused"`
	ClosedDays []closedDayJSON `json:"closed_days"`
}

// serviceHoursInput es un rango como llega. Los punteros permiten saber si un campo obligatorio no vino; las horas
// llegan como texto para poder decir cuál está mal.
type serviceHoursInput struct {
	Weekday     *int           `json:"weekday"`
	ServiceMode *ordering.Mode `json:"service_mode"`
	StartsAt    *string        `json:"starts_at"`
	EndsAt      *string        `json:"ends_at"`
	SlotMinutes *int           `json:"slot_minutes"`
}

type onlineOrderingInput struct {
	CutoffTime     patchString               `json:"cutoff_time"` // Distingue null (sin corte) de no venir.
	PrepMinutes    *int                      `json:"prep_minutes"`
	MaxDaysAhead   *int                      `json:"max_days_ahead"`
	PaymentOptions *[]ordering.PaymentOption `json:"payment_options"`
	Hours          *[]serviceHoursInput      `json:"hours"`
	// Los dos son obligatorios y pueden ser null: esta ruta reemplaza todo, y no mandarlos no puede borrar la cuenta.
	TransferAccount nullable[ordering.TransferAccount] `json:"transfer_account"`
	WhatsappPhone   patchString                        `json:"whatsapp_phone"`
}

type closedDayInput struct {
	Reason patchString `json:"reason"`
}

// toOrderSlotsJSON convierte lo que se puede elegir a la forma del contrato.
func toOrderSlotsJSON(b catalog.Branch, c ordering.Config, a ordering.Availability) orderSlotsJSON {
	out := orderSlotsJSON{BranchID: b.ID, Timezone: b.Timezone, Now: a.Now.UTC(), BusinessDate: a.BusinessDate.Format(businessday.Layout),
		Paused: a.Paused, CutoffTime: c.Cutoff, PaymentOptions: c.PaymentOptions, Modes: make([]orderModeJSON, 0, len(a.Modes))}
	for _, m := range a.Modes {
		mj := orderModeJSON{ServiceMode: m.Mode, ASAPAvailable: m.ASAP, Days: make([]orderDayJSON, 0, len(m.Days)),
			UnavailableDays: make([]unavailableDayJSON, 0, len(m.Unavailable))}
		for _, u := range m.Unavailable {
			mj.UnavailableDays = append(mj.UnavailableDays, unavailableDayJSON{Date: u.Date.Format(businessday.Layout), Reason: u.Reason, AvailableFrom: u.AvailableFrom})
		}
		for _, d := range m.Days {
			dj := orderDayJSON{Date: d.Date.Format(businessday.Layout), Slots: make([]orderSlotJSON, 0, len(d.Slots))}
			for _, s := range d.Slots {
				dj.Slots = append(dj.Slots, orderSlotJSON{StartsAt: s.StartsAt, LocalTime: s.Local})
			}
			mj.Days = append(mj.Days, dj)
		}
		out.Modes = append(out.Modes, mj)
	}
	return out
}

// ---------------------------------------------------------------------------------------------------------------
// El ETag de la configuración
// ---------------------------------------------------------------------------------------------------------------

// orderingETagPrefix distingue este ETag de los demás de la API: "ordering-3".
const orderingETagPrefix = "ordering-"

// versionETag es el ETag de una versión de una configuración, con sus comillas: "ordering-3".
func versionETag(prefix string, version int) string {
	return `"` + prefix + strconv.Itoa(version) + `"`
}

// parseVersionETag lee la versión de un If-Match; false si no es un ETag nuestro con ese prefijo.
func parseVersionETag(prefix, s string) (int, bool) {
	// CutPrefix quita el prefijo y dice si estaba; CutSuffix, lo mismo con el final.
	s, ok := strings.CutPrefix(s, `"`+prefix)
	if !ok {
		return 0, false
	}
	s, ok = strings.CutSuffix(s, `"`)
	if !ok {
		return 0, false
	}
	v, err := strconv.Atoi(s)
	return v, err == nil && v >= 0
}

// ---------------------------------------------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------------------------------------------

// getOrderSlots atiende GET /v1/branches/{branch_id}/order-slots (pública): qué días y horas se pueden elegir ahora.
func (h *handlers) getOrderSlots(w http.ResponseWriter, r *http.Request) {
	branch, clock, ok := h.orderingBranch(w, r)
	if !ok {
		return
	}
	now := h.now()
	config, err := h.ordering.LoadOnlineOrdering(r.Context(), branch.CompanyID, branch.ID, clock.Date(now))
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	// writeJSON pone Cache-Control: no-store: la respuesta depende de la hora.
	writeJSON(w, h.logger, http.StatusOK, toOrderSlotsJSON(branch, config, config.Available(clock, now)))
}

// orderingBranch busca la sucursal abierta de la ruta y arma su reloj. Responde y devuelve ok = false si no existe o
// está archivada (404), o si su zona horaria no sirve (500).
func (h *handlers) orderingBranch(w http.ResponseWriter, r *http.Request) (catalog.Branch, ordering.Clock, bool) {
	id, err := uuid.Parse(r.PathValue("branch_id"))
	if err != nil {
		h.notFound(w, r)
		return catalog.Branch{}, ordering.Clock{}, false
	}
	branch, err := h.menu.FindOpenBranch(r.Context(), id)
	if errors.Is(err, catalog.ErrBranchNotFound) {
		h.notFound(w, r)
		return catalog.Branch{}, ordering.Clock{}, false
	}
	if err != nil {
		h.internalError(w, r, err)
		return catalog.Branch{}, ordering.Clock{}, false
	}
	clock, err := businessday.NewClock(branch.Timezone, branch.DayStart)
	if err != nil {
		h.internalError(w, r, err) // La base tiene una zona horaria que Go no conoce: es un dato roto (P-069).
		return catalog.Branch{}, ordering.Clock{}, false
	}
	return branch, clock, true
}

// writeOnlineOrdering lee la configuración como quedó y la responde con su ETag. La usan las rutas del administrador:
// todas responden lo mismo, para que la pantalla se actualice sin pedirla otra vez.
func (h *handlers) writeOnlineOrdering(w http.ResponseWriter, r *http.Request, branch catalog.Branch, clock ordering.Clock) {
	config, err := h.ordering.LoadOnlineOrdering(r.Context(), branch.CompanyID, branch.ID, clock.Date(h.now()))
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	out := onlineOrderingJSON{Settings: config.Settings, Paused: config.Paused, ClosedDays: make([]closedDayJSON, 0, len(config.ClosedDays))}
	for _, d := range config.ClosedDays {
		out.ClosedDays = append(out.ClosedDays, closedDayJSON{Date: d.Day.Format(businessday.Layout), Reason: d.Reason})
	}
	w.Header().Set("ETag", versionETag(orderingETagPrefix, config.Version))
	writeJSON(w, h.logger, http.StatusOK, out)
}

// getOnlineOrdering atiende GET /v1/branches/{branch_id}/online-ordering.
func (h *handlers) getOnlineOrdering(w http.ResponseWriter, r *http.Request) {
	if branch, clock, ok := h.orderingBranch(w, r); ok {
		h.writeOnlineOrdering(w, r, branch, clock)
	}
}

// orderingMessages son los mensajes en español de cada problema de la configuración (guía de voz).
var orderingMessages = map[ordering.ProblemKind]string{
	ordering.OutOfRange:     "Está fuera del rango permitido.",
	ordering.UnknownValue:   "Ese valor no existe.",
	ordering.CashPrepay:     "El efectivo se paga al recibir; no puede ser por adelantado.",
	ordering.Repeated:       "Esa forma de pago está repetida.",
	ordering.EndsNextDay:    "El horario tiene que terminar antes de que empiece el siguiente día de operación.",
	ordering.Overlap:        "Este horario se encima con otro del mismo día. Junta los dos o cambia las horas.",
	ordering.MissingPayment: "Elige al menos una forma de pago para cada modalidad que tiene horario; sin ella nadie puede pedir.",
	ordering.BadName:        "Escríbelo completo y sin espacios de más: el banco lleva hasta 60 caracteres y el titular, hasta 120.",
	ordering.BadCLABE:       "Revisa la CLABE: son 18 dígitos y el último no corresponde con los demás, o falta alguno.",
	ordering.BadWhatsapp:    "Escribe el WhatsApp con código de país y sin espacios, como +523120000000.",
	ordering.TooManySlots:   "Son demasiadas horas para elegir. Baja los días de anticipación o separa más las horas.",
}

// settings convierte el cuerpo en la configuración y junta los datos que faltan o que no son una hora.
func (in onlineOrderingInput) settings() (ordering.Settings, []FieldError) {
	var errs []FieldError
	missing := func(pointer string) {
		errs = append(errs, FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: "Falta este dato."})
	}
	// hour lee una hora obligatoria y anota el problema si falta o está mal escrita.
	hour := func(pointer string, s *string) ordering.LocalTime {
		if s == nil {
			missing(pointer)
			return 0
		}
		t, ok := ordering.ParseLocalTime(*s)
		if !ok {
			errs = append(errs, FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: "Escribe la hora como 13:30."})
		}
		return t
	}

	s := ordering.DefaultSettings()
	switch {
	case !in.CutoffTime.Set:
		missing("/cutoff_time")
	case in.CutoffTime.Value != nil:
		cutoff := hour("/cutoff_time", in.CutoffTime.Value)
		s.Cutoff = &cutoff
	}
	if in.PrepMinutes == nil {
		missing("/prep_minutes")
	} else {
		s.PrepMinutes = *in.PrepMinutes
	}
	if in.MaxDaysAhead == nil {
		missing("/max_days_ahead")
	} else {
		s.MaxDaysAhead = *in.MaxDaysAhead
	}
	if !in.TransferAccount.Set {
		missing("/transfer_account")
	} else if a := in.TransferAccount.Value; a != nil {
		// Los espacios de las orillas llegan al copiar y pegar: se quitan antes de revisar.
		s.TransferAccount = &ordering.TransferAccount{BankName: strings.TrimSpace(a.BankName), HolderName: strings.TrimSpace(a.HolderName),
			CLABE: strings.TrimSpace(a.CLABE)}
	}
	if !in.WhatsappPhone.Set {
		missing("/whatsapp_phone")
	} else if p := in.WhatsappPhone.Value; p != nil {
		s.WhatsappPhone = new(strings.TrimSpace(*p))
	}
	if in.PaymentOptions == nil {
		missing("/payment_options")
	} else {
		s.PaymentOptions = *in.PaymentOptions
	}
	if in.Hours == nil {
		missing("/hours")
		return s, errs
	}
	for i, h := range *in.Hours {
		at := func(field string) string { return fmt.Sprintf("/hours/%d/%s", i, field) }
		out := ordering.Hours{StartsAt: hour(at("starts_at"), h.StartsAt), EndsAt: hour(at("ends_at"), h.EndsAt)}
		if h.Weekday == nil {
			missing(at("weekday"))
		} else {
			out.Weekday = time.Weekday(*h.Weekday)
		}
		if h.ServiceMode == nil {
			missing(at("service_mode"))
		} else {
			out.Mode = *h.ServiceMode
		}
		if h.SlotMinutes == nil {
			missing(at("slot_minutes"))
		} else {
			out.SlotMinutes = *h.SlotMinutes
		}
		s.Hours = append(s.Hours, out)
	}
	return s, errs
}

// saveOnlineOrdering atiende PUT /v1/branches/{branch_id}/online-ordering: guarda la configuración completa si nadie la
// guardó después de que la pantalla la leyó (If-Match).
func (h *handlers) saveOnlineOrdering(w http.ResponseWriter, r *http.Request) {
	match := r.Header.Get("If-Match")
	if match == "" {
		writeProblem(w, r, h.logger, Problem{Status: http.StatusPreconditionRequired, Code: CodeIfMatchRequired, Title: "Falta If-Match",
			Detail: "Manda en If-Match el ETag de la configuración como la leíste, para no pisar los cambios de otra persona."})
		return
	}
	var in onlineOrderingInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	branch, clock, ok := h.orderingBranch(w, r)
	if !ok {
		return
	}
	settings, errs := in.settings()
	if len(errs) == 0 { // Con datos que faltan, revisar lo demás solo repetiría los mismos campos.
		for _, p := range settings.Validate(clock) {
			code := CodeValidationFailed
			if p.Kind == ordering.Overlap {
				code = CodeHoursOverlap
			}
			errs = append(errs, FieldError{Pointer: p.Pointer, Code: code, Message: orderingMessages[p.Kind]})
		}
	}
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return
	}
	version, valid := parseVersionETag(orderingETagPrefix, match)
	err := ordering.ErrEditConflict // Un ETag que no es nuestro nunca coincide.
	if valid {
		_, actor := companyAndActor(r)
		err = h.ordering.SaveOnlineOrdering(r.Context(), branch.CompanyID, actor, branch.ID, version, settings)
	}
	switch {
	case errors.Is(err, ordering.ErrEditConflict):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusPreconditionFailed, Code: CodeEditConflict, Title: "Alguien guardó antes que tú",
			Detail: "Otra persona cambió la configuración después de que la abriste. Vuelve a abrirla y haz tu cambio otra vez."})
	case err != nil:
		h.internalError(w, r, err)
	default:
		h.writeOnlineOrdering(w, r, branch, clock)
	}
}

// setOnlineOrdersPaused arma el handler de …/pause (paused = true) y …/resume.
func (h *handlers) setOnlineOrdersPaused(paused bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		branch, clock, ok := h.orderingBranch(w, r)
		if !ok {
			return
		}
		_, actor := companyAndActor(r)
		if err := h.ordering.SetOnlineOrdersPaused(r.Context(), branch.CompanyID, actor, branch.ID, paused); err != nil {
			h.internalError(w, r, err)
			return
		}
		h.writeOnlineOrdering(w, r, branch, clock)
	}
}

// closedDate lee el día de la ruta; responde 400 si no es una fecha.
func (h *handlers) closedDate(w http.ResponseWriter, r *http.Request) (time.Time, bool) {
	day, err := businessday.Parse(r.PathValue("date"))
	if err != nil {
		h.badRequest(w, r, FieldError{Pointer: "date", Code: CodeValidationFailed, Message: "La fecha tiene que ser AAAA-MM-DD."})
		return time.Time{}, false
	}
	return day, true
}

// setClosedDay atiende PUT …/online-ordering/closed-days/{date}: cierra un día, de hoy en adelante.
func (h *handlers) setClosedDay(w http.ResponseWriter, r *http.Request) {
	day, ok := h.closedDate(w, r)
	if !ok {
		return
	}
	var in closedDayInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	if !in.Reason.Set {
		h.badRequest(w, r, FieldError{Pointer: "/reason", Code: CodeValidationFailed, Message: "Manda el motivo, o null si no quieres decirlo."})
		return
	}
	reason := in.Reason.Value
	if reason != nil {
		clean, valid := text.CleanText(*reason, ordering.MaxReasonChars)
		if !valid {
			h.badRequest(w, r, FieldError{Pointer: "/reason", Code: CodeValidationFailed, Message: "El motivo lleva hasta 120 caracteres."})
			return
		}
		reason = optional(clean) // Un motivo en blanco es como no decirlo.
	}
	branch, clock, ok := h.orderingBranch(w, r)
	if !ok {
		return
	}
	if today := clock.Date(h.now()); day.Before(today) {
		h.badRequest(w, r, FieldError{Pointer: "date", Code: CodeValidationFailed,
			Message: "Solo se puede cerrar de hoy (" + today.Format(businessday.Layout) + ") en adelante."})
		return
	}
	_, actor := companyAndActor(r)
	if err := h.ordering.CloseDay(r.Context(), branch.CompanyID, actor, branch.ID, ordering.ClosedDay{Day: day, Reason: reason}); err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeOnlineOrdering(w, r, branch, clock)
}

// removeClosedDay atiende DELETE …/online-ordering/closed-days/{date}: vuelve a abrir el día; 404 si no estaba cerrado.
func (h *handlers) removeClosedDay(w http.ResponseWriter, r *http.Request) {
	day, ok := h.closedDate(w, r)
	if !ok {
		return
	}
	branch, clock, ok := h.orderingBranch(w, r)
	if !ok {
		return
	}
	_, actor := companyAndActor(r)
	err := h.ordering.ReopenDay(r.Context(), branch.CompanyID, actor, branch.ID, day)
	switch {
	case errors.Is(err, ordering.ErrDayNotClosed):
		h.notFound(w, r)
	case err != nil:
		h.internalError(w, r, err)
	default:
		h.writeOnlineOrdering(w, r, branch, clock)
	}
}
