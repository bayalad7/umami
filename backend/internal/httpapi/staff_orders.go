package httpapi

import (
	"context"         // Firma de StaffOrderStore.
	"encoding/base64" // El cursor.
	"errors"          // errors.Is y errors.As.
	"net/http"        // Handlers.
	"strconv"         // El máximo dentro de un mensaje.
	"strings"         // El prefijo del cursor.
	"time"            // Instantes.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/delivery"
	"github.com/bayalad7/umami/backend/internal/identity"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/text"
)

// Ver y atender los pedidos de una sucursal (contrato 0.13.0, sesión 1.5.2, ADR-0035; CU-004, CU-009, CU-017, CU-030 y CU-031). Son
// dos lecturas y diecisiete acciones, cada una con su ruta. Aquí se lee la petición y se traduce la respuesta; qué se puede hacer con
// un pedido lo decide internal/ordering (transitions.go).

// StaffOrderStore es lo que estas rutas necesitan del store (*store.Store la cumple).
type StaffOrderStore interface {
	// ListOrders son los pedidos de una página, del más nuevo al más viejo, y si hay más después.
	ListOrders(ctx context.Context, companyID, branchID uuid.UUID, page ordering.OrderPage) (orders []ordering.StaffOrder, more bool, err error)
	// FindOrder es un pedido completo; ordering.ErrOrderNotFound si no es de la sucursal.
	FindOrder(ctx context.Context, companyID, branchID, orderID uuid.UUID) (ordering.StaffOrder, error)
	// ApplyToOrder hace una acción y devuelve cómo queda el pedido. Sus errores los traduce orderActionError.
	ApplyToOrder(ctx context.Context, c ordering.OrderCommand) (ordering.Progress, error)
}

// withStaffOrders devuelve el handler solo si hay StaffOrderStore; si no, nil (la ruta no se registra).
func withStaffOrders(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.staffOrders == nil {
			return nil
		}
		return f(h)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Las rutas de las acciones
// ---------------------------------------------------------------------------------------------------------------

// orderActionRoute arma la fila de routeTable de una acción. Su permiso sale del dominio (ordering.PermissionFor), el mismo que decide
// si el botón se enseña: así no hay un botón que después responda 403.
//
// read lee los datos de la acción; nil si no lleva cuerpo.
func orderActionRoute(path string, action ordering.Action, read readOrderData) routeSpec {
	return routeSpec{Method: http.MethodPost, Path: "/v1/branches/{branch_id}/orders/{order_id}/" + path, Access: accessPermission,
		Permission: ordering.PermissionFor(action), Idempotent: true,
		handler: withStaffOrders(func(h *handlers) http.HandlerFunc { return h.orderAction(action, read) })}
}

// readOrderData lee el cuerpo de una acción y lo pone en el comando. Devuelve false si respondió un error.
//
// Concepto — expresión de método: (*handlers).readPromise es el método readPromise como una función normal, con el receptor (h) como
// primer argumento. Por eso cabe en este tipo y se puede pasar a orderActionRoute sin tener todavía un *handlers.
type readOrderData func(h *handlers, w http.ResponseWriter, r *http.Request, c *ordering.OrderCommand) bool

// orderAction atiende una acción sobre un pedido: POST /v1/branches/{branch_id}/orders/{order_id}/….
//
// La respuesta se guarda para repetirla con la misma Idempotency-Key; por eso no trae datos personales del cliente.
func (h *handlers) orderAction(action ordering.Action, read readOrderData) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		branchID, orderID, ok := h.orderPath(w, r)
		if !ok {
			return
		}
		p, _ := principalFrom(r.Context()) // requireSession y requireCompany ya pasaron.
		c := ordering.OrderCommand{Command: ordering.Command{Action: action, ActorID: p.UserID, Now: h.now()},
			CompanyID: *p.CompanyID, BranchID: branchID, OrderID: orderID, SessionID: p.SessionID, DeviceID: p.DeviceID,
			ApprovalToken: r.Header.Get("X-Approval-Token"), RequestID: requestIDFrom(r.Context())}
		if read != nil && !read(h, w, r, &c) {
			return
		}
		progress, err := h.staffOrders.ApplyToOrder(r.Context(), c)
		if err != nil {
			h.orderActionError(w, r, err)
			return
		}
		writeJSON(w, h.logger, http.StatusOK, toOrderProgressJSON(progress, canIn(r, branchID)))
	}
}

// orderPath lee la sucursal y el pedido de la ruta; responde 404 si alguno no es un id.
func (h *handlers) orderPath(w http.ResponseWriter, r *http.Request) (branchID, orderID uuid.UUID, ok bool) {
	if branchID, ok = h.pathID(w, r, "branch_id"); !ok {
		return branchID, orderID, false
	}
	orderID, ok = h.pathID(w, r, "order_id")
	return branchID, orderID, ok
}

// readPromise lee la hora estimada. Que no haya pasado ya lo revisa el dominio, que conoce la hora.
func (h *handlers) readPromise(w http.ResponseWriter, r *http.Request, c *ordering.OrderCommand) bool {
	var in struct {
		Promised *struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"promised"`
	}
	if !h.decodeJSON(w, r, &in) {
		return false
	}
	if in.Promised == nil {
		h.badRequest(w, r, FieldError{Pointer: "/promised", Code: CodeValidationFailed, Message: "Falta la hora estimada."})
		return false
	}
	var errs []FieldError
	parse := func(pointer, s string) time.Time {
		at, err := time.Parse(time.RFC3339, s)
		if err != nil {
			errs = append(errs, FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: "Manda la hora completa, como 2026-12-24T20:00:00Z."})
		}
		// Hasta segundos: nadie promete milésimas, y la base guarda menos decimales que Go.
		return at.UTC().Truncate(time.Second)
	}
	c.Promised = &ordering.TimeRange{From: parse("/promised/from", in.Promised.From), To: parse("/promised/to", in.Promised.To)}
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return false
	}
	return true
}

// readReason lee un motivo: hasta ordering.MaxOrderReasonChars caracteres, y no puede ir en blanco.
func (h *handlers) readReason(w http.ResponseWriter, r *http.Request, c *ordering.OrderCommand) bool {
	var in struct {
		Reason string `json:"reason"`
	}
	if !h.decodeJSON(w, r, &in) {
		return false
	}
	reason, ok := text.CleanText(in.Reason, ordering.MaxOrderReasonChars)
	if !ok || reason == "" {
		h.badRequest(w, r, FieldError{Pointer: "/reason", Code: CodeValidationFailed,
			Message: "Escribe el motivo, hasta " + strconv.Itoa(ordering.MaxOrderReasonChars) + " caracteres."})
		return false
	}
	c.Reason = reason
	return true
}

// readCash lee si se recibió el efectivo. Es un puntero para distinguir «no se recibió» de no haberlo dicho: no se adivina si entró
// dinero.
func (h *handlers) readCash(w http.ResponseWriter, r *http.Request, c *ordering.OrderCommand) bool {
	var in struct {
		CashReceived *bool `json:"cash_received"`
	}
	if !h.decodeJSON(w, r, &in) {
		return false
	}
	if in.CashReceived == nil {
		h.badRequest(w, r, FieldError{Pointer: "/cash_received", Code: CodeValidationFailed, Message: "Di si se recibió el efectivo."})
		return false
	}
	c.CashReceived = *in.CashReceived
	return true
}

// orderActionError traduce por qué no se hizo una acción.
func (h *handlers) orderActionError(w http.ResponseWriter, r *http.Request, err error) {
	var approval *ordering.ApprovalRequiredError
	switch {
	case errors.Is(err, ordering.ErrOrderNotFound):
		h.notFound(w, r)
	case errors.As(err, &approval):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeAuthorizationRequired, Title: "Hace falta autorización",
			Detail: "Esta acción necesita autorización del administrador.", RequiredRole: identity.RoleAdmin})
	case errors.Is(err, ordering.ErrInvalidTransition):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusConflict, Code: CodeInvalidStateTransition, Title: "La acción no se puede hacer en el estado actual",
			Detail: "Este pedido ya cambió o todavía no está listo para esto. Actualízalo para ver cómo va."})
	case errors.Is(err, ordering.ErrOrderHeld):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusConflict, Code: CodeOrderHeld, Title: "El pedido espera su transferencia",
			Detail: "Confirma la transferencia antes de seguir, o suéltalo con la autorización del administrador."})
	case errors.Is(err, ordering.ErrDeliveryFeePending):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusUnprocessableEntity, Code: CodeDeliveryFeePending, Title: "Falta el costo del envío",
			Detail: "Este pedido todavía no tiene costo de envío. Ponlo antes de confirmarlo."})
	case errors.Is(err, ordering.ErrBadPromise):
		h.badRequest(w, r, FieldError{Pointer: "/promised", Code: CodeValidationFailed, Message: "Elige una hora que no haya pasado, que termine después de empezar y de no más de 3 horas."})
	default:
		h.approvalError(w, r, err) // La autorización que no sirve, y lo inesperado (500).
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Las respuestas (los cuerpos del contrato)
// ---------------------------------------------------------------------------------------------------------------

type timeRangeJSON struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

type availableActionJSON struct {
	Action           ordering.Action    `json:"action"`
	RequiresApproval *ordering.Approval `json:"requires_approval"`
}

type orderProgressJSON struct {
	ID               uuid.UUID                `json:"id"`
	Folio            string                   `json:"folio"`
	Status           ordering.Status          `json:"status"`
	Revision         int                      `json:"revision"`
	KitchenStatus    ordering.KitchenStatus   `json:"kitchen_status"`
	DeliveryStatus   *ordering.DeliveryStatus `json:"delivery_status"`
	Held             bool                     `json:"held"`
	Promised         *timeRangeJSON           `json:"promised"`
	BalanceCents     int64                    `json:"balance_cents"`
	RefundCents      int64                    `json:"refund_cents"`
	AvailableActions []availableActionJSON    `json:"available_actions"`
}

type orderStepsJSON struct {
	ConfirmedAt *time.Time `json:"confirmed_at"`
	PreparingAt *time.Time `json:"preparing_at"`
	ReadyAt     *time.Time `json:"ready_at"`
	OutAt       *time.Time `json:"out_at"`
	DeliveredAt *time.Time `json:"delivered_at"`
	EndedAt     *time.Time `json:"ended_at"`
}

type orderCustomerJSON struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type orderDeliveryJSON struct {
	Address       string             `json:"address"`
	References    *string            `json:"references"`
	Location      *delivery.Point    `json:"location"`
	DistanceM     *int               `json:"distance_m"`
	ChargedKm     *int               `json:"charged_km"`
	Rate          *delivery.RateKind `json:"rate"`
	Attempts      int                `json:"attempts"`
	FailureReason *string            `json:"failure_reason"`
}

type orderPaymentJSON struct {
	ID               uuid.UUID              `json:"id"`
	Kind             ordering.PaymentKind   `json:"kind"`
	Method           ordering.PaymentMethod `json:"method"`
	Status           ordering.PaymentStatus `json:"status"`
	AmountCents      int64                  `json:"amount_cents"`
	DeliveryFeeCents int64                  `json:"delivery_fee_cents"`
	ReceivedFrom     ordering.Payer         `json:"received_from"`
	CreatedAt        time.Time              `json:"created_at"`
	ConfirmedBy      *personRefJSON         `json:"confirmed_by"`
	ConfirmedAt      *time.Time             `json:"confirmed_at"`
	LastCheckedAt    *time.Time             `json:"last_checked_at"`
}

// staffOrderJSON «incrusta» orderProgressJSON: sus campos salen en el JSON al mismo nivel que los de este struct.
type staffOrderJSON struct {
	orderProgressJSON
	Channel          string                `json:"channel"`
	ServiceMode      ordering.Mode         `json:"service_mode"`
	CreatedAt        time.Time             `json:"created_at"`
	DeliveryDate     string                `json:"delivery_date"`
	ScheduledFor     *time.Time            `json:"scheduled_for"`
	SuggestedTime    *timeRangeJSON        `json:"suggested_time"`
	Timezone         string                `json:"timezone"`
	Customer         orderCustomerJSON     `json:"customer"`
	Notes            *string               `json:"notes"`
	Payment          ordering.Payment      `json:"payment"`
	Currency         string                `json:"currency"`
	ItemsTotalCents  int64                 `json:"items_total_cents"`
	DeliveryFeeCents *int64                `json:"delivery_fee_cents"`
	TotalCents       int64                 `json:"total_cents"`
	Items            []onlineOrderItemJSON `json:"items"`
	Delivery         *orderDeliveryJSON    `json:"delivery"`
	Payments         []orderPaymentJSON    `json:"payments"`
	TakenBy          *personRefJSON        `json:"taken_by"`
	Reason           *string               `json:"reason"`
	Steps            orderStepsJSON        `json:"steps"`
}

// toTimeRangeJSON convierte una hora estimada; nil si no hay.
func toTimeRangeJSON(r *ordering.TimeRange) *timeRangeJSON {
	if r == nil {
		return nil
	}
	return &timeRangeJSON{From: r.From.UTC(), To: r.To.UTC()}
}

// toOrderStepsJSON convierte las horas de los pasos.
func toOrderStepsJSON(s ordering.Steps) orderStepsJSON {
	return orderStepsJSON{ConfirmedAt: s.ConfirmedAt, PreparingAt: s.PreparingAt, ReadyAt: s.ReadyAt, OutAt: s.OutAt,
		DeliveredAt: s.DeliveredAt, EndedAt: s.EndedAt}
}

// toOrderProgressJSON convierte cómo va un pedido, con lo que puede hacer con él la persona de la petición.
func toOrderProgressJSON(p ordering.Progress, can func(identity.Permission) bool) orderProgressJSON {
	out := orderProgressJSON{ID: p.OrderID, Folio: p.Folio, Status: p.Status, Revision: p.Revision, KitchenStatus: p.Kitchen, Held: p.Held(),
		Promised: toTimeRangeJSON(p.Promised), BalanceCents: p.BalanceCents(), RefundCents: p.RefundCents(), AvailableActions: []availableActionJSON{}}
	if p.Delivery != nil {
		out.DeliveryStatus = new(p.Delivery.Status)
	}
	for _, a := range p.Available(can) {
		aj := availableActionJSON{Action: a.Action}
		if a.Approval != ordering.NoApproval {
			aj.RequiresApproval = new(a.Approval)
		}
		out.AvailableActions = append(out.AvailableActions, aj)
	}
	return out
}

// toStaffOrderJSON convierte un pedido completo.
func toStaffOrderJSON(o ordering.StaffOrder, can func(identity.Permission) bool, now time.Time) staffOrderJSON {
	// person arma quién es alguien; nil si nadie. Sin nombre (ya no trabaja aquí) queda su id con el nombre vacío.
	person := func(id *uuid.UUID) *personRefJSON {
		if id == nil {
			return nil
		}
		return &personRefJSON{ID: *id, Name: o.Names[*id]}
	}
	out := staffOrderJSON{orderProgressJSON: toOrderProgressJSON(o.Progress, can), Channel: o.Channel, ServiceMode: o.Mode, CreatedAt: o.CreatedAt,
		DeliveryDate: o.DeliveryDate.Format(businessday.Layout), ScheduledFor: o.ScheduledFor, Timezone: o.Timezone,
		Customer: orderCustomerJSON{Name: o.CustomerName, Phone: o.CustomerPhone}, Notes: o.Notes, Payment: o.Payment, Currency: o.Currency,
		ItemsTotalCents: o.ItemsTotalCents, DeliveryFeeCents: o.DeliveryFeeCents, TotalCents: o.TotalCents, Items: toOnlineOrderItemsJSON(o.Items),
		Payments: make([]orderPaymentJSON, 0, len(o.Payments)), TakenBy: person(o.TakenBy), Reason: o.Reason, Steps: toOrderStepsJSON(o.Steps)}
	if o.Status == ordering.Received {
		out.SuggestedTime = toTimeRangeJSON(new(ordering.SuggestedTime(o.ScheduledFor, o.PrepMinutes, now)))
	}
	if a := o.Address; a != nil {
		out.Delivery = &orderDeliveryJSON{Address: a.Text, References: a.References, Location: a.Location, DistanceM: a.DistanceM, ChargedKm: a.ChargedKm,
			Rate: a.Rate}
		if d := o.Delivery; d != nil { // Un pedido con domicilio siempre tiene su entrega.
			out.Delivery.Attempts, out.Delivery.FailureReason = d.Attempts, d.FailureReason
		}
	}
	for _, p := range o.Payments {
		out.Payments = append(out.Payments, orderPaymentJSON{ID: p.ID, Kind: p.Kind, Method: p.Method, Status: p.Status, AmountCents: p.AmountCents,
			DeliveryFeeCents: p.DeliveryFeeCents, ReceivedFrom: p.ReceivedFrom, CreatedAt: p.CreatedAt, ConfirmedBy: person(p.ConfirmedBy),
			ConfirmedAt: p.ConfirmedAt, LastCheckedAt: p.LastCheckedAt})
	}
	return out
}

// ---------------------------------------------------------------------------------------------------------------
// Las lecturas
// ---------------------------------------------------------------------------------------------------------------

// orderCursorPrefix distingue el cursor de esta lista: guarda el id del último pedido de la página, no su posición. Los pedidos llegan
// todo el tiempo: con una posición, uno nuevo recorrería la lista y la página siguiente repetiría el último.
const orderCursorPrefix = "id:"

// listOrders atiende GET /v1/branches/{branch_id}/orders: los que siguen vivos o, con delivery_date, los de ese día.
func (h *handlers) listOrders(w http.ResponseWriter, r *http.Request) {
	branchID, ok := h.pathID(w, r, "branch_id")
	if !ok {
		return
	}
	var page ordering.OrderPage
	if page.Limit, ok = h.pageLimit(w, r); !ok {
		return
	}
	if v := r.URL.Query().Get("delivery_date"); v != "" {
		day, err := businessday.Parse(v)
		if err != nil {
			h.badRequest(w, r, FieldError{Pointer: "delivery_date", Code: CodeValidationFailed, Message: "Escribe el día como 2026-12-24."})
			return
		}
		page.DeliveryDate = &day
	}
	if v := r.URL.Query().Get("cursor"); v != "" {
		raw, err := base64.RawURLEncoding.DecodeString(v)
		id, found := strings.CutPrefix(string(raw), orderCursorPrefix)
		last, idErr := uuid.Parse(id)
		if err != nil || !found || idErr != nil {
			h.invalidCursor(w, r)
			return
		}
		page.Before = &last
	}
	company, _ := companyAndActor(r)
	orders, more, err := h.staffOrders.ListOrders(r.Context(), company, branchID, page)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	can, now := canIn(r, branchID), h.now()
	out := listJSON[staffOrderJSON]{Data: make([]staffOrderJSON, 0, len(orders))}
	for _, o := range orders {
		out.Data = append(out.Data, toStaffOrderJSON(o, can, now))
	}
	if more && len(orders) > 0 {
		next := base64.RawURLEncoding.EncodeToString([]byte(orderCursorPrefix + orders[len(orders)-1].OrderID.String()))
		out.Page = pageJSON{NextCursor: &next, HasMore: true}
	}
	writeJSON(w, h.logger, http.StatusOK, out) // Pone Cache-Control: no-store: trae datos personales.
}

// getOrder atiende GET /v1/branches/{branch_id}/orders/{order_id}.
func (h *handlers) getOrder(w http.ResponseWriter, r *http.Request) {
	branchID, orderID, ok := h.orderPath(w, r)
	if !ok {
		return
	}
	company, _ := companyAndActor(r)
	o, err := h.staffOrders.FindOrder(r.Context(), company, branchID, orderID)
	if err != nil {
		if errors.Is(err, ordering.ErrOrderNotFound) {
			h.notFound(w, r)
			return
		}
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, toStaffOrderJSON(o, canIn(r, branchID), h.now()))
}
