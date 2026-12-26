package httpapi

import (
	"net/http" // Handlers.
	"net/url"  // De dónde viene la página.
	"strings"  // Comparar encabezados.
	"time"     // Hasta cuándo sirve un boleto.

	"github.com/coder/websocket" // Cambiar la conexión a WebSocket (ADR-0006).

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/realtime"
)

// Las rutas del tiempo real (contrato 0.12.0, sesión 1.5.1, ADR-0034): pedir un boleto y abrir el WebSocket con él. Lo que
// pasa después de abrirlo es de internal/realtime.

// withRealtime devuelve el handler solo si hay Hub y boletos; si no, nil (la ruta no se registra).
func withRealtime(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.realtime == nil || h.tickets == nil {
			return nil
		}
		return f(h)
	}
}

type realtimeTicketJSON struct {
	Ticket    string    `json:"ticket"`
	ExpiresAt time.Time `json:"expires_at"`
}

// respondTicket emite un boleto y lo entrega.
func (h *handlers) respondTicket(w http.ResponseWriter, r *http.Request, owner auth.TicketOwner) {
	ticket, err := h.tickets.Issue(r.Context(), owner)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, realtimeTicketJSON{Ticket: ticket.Token, ExpiresAt: ticket.ExpiresAt.UTC()})
}

// createRealtimeTicket atiende POST /v1/realtime/tickets: el boleto de la sesión de la petición. Pide empresa elegida
// (requireCompany): los eventos son de una empresa.
func (h *handlers) createRealtimeTicket(w http.ResponseWriter, r *http.Request) {
	p, _ := principalFrom(r.Context()) // requireSession ya lo puso.
	h.respondTicket(w, r, auth.TicketOwner{SessionID: &p.SessionID})
}

// createTrackingTicket atiende POST /v1/tracking/{tracking_token}/realtime-tickets: el boleto de un cliente para el pedido de
// su enlace. Un enlace que no abre nada responde lo mismo que GET /v1/tracking.
func (h *handlers) createTrackingTicket(w http.ResponseWriter, r *http.Request) {
	tracking, ok := h.findTracking(w, r)
	if !ok {
		return
	}
	h.respondTicket(w, r, auth.TicketOwner{Order: &auth.TicketOrder{CompanyID: tracking.CompanyID, BranchID: tracking.BranchID, OrderID: tracking.OrderID}})
}

// openRealtime atiende GET /v1/realtime?ticket=…: cambia la conexión a WebSocket y la atiende hasta que se cierre.
//
// Las dos primeras revisiones también las hace websocket.Accept, pero responde texto; aquí se responde el error del
// contrato. El boleto se gasta después de ellas: una petición mal hecha no lo desperdicia.
func (h *handlers) openRealtime(w http.ResponseWriter, r *http.Request) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		h.badRequest(w, r, FieldError{Pointer: "/ticket", Code: CodeValidationFailed, Message: "Esta ruta solo abre un WebSocket."})
		return
	}
	if !sameOrigin(r) {
		writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeForbidden, Title: "Origen no permitido",
			Detail: "Esta conexión solo se abre desde una página de Umami."})
		return
	}
	owner, err := h.tickets.Use(r.Context(), r.URL.Query().Get("ticket"))
	if err != nil {
		h.authError(w, r, err)
		return
	}
	ws, err := websocket.Accept(w, r, nil) // nil: solo el mismo origen y sin comprimir.
	if err != nil {
		h.logger.Warn("no se pudo abrir un WebSocket", "error", err, "request_id", requestIDFrom(r.Context()))
		return // Accept ya respondió.
	}
	h.realtime.Serve(ws, owner) // No regresa hasta que la conexión termine.
}

// sameOrigin dice si la página que abre la conexión es de este mismo servidor. Un navegador siempre manda Origin en un
// WebSocket; una app nativa (Expo) no, y ahí no hay otra página que se pueda hacer pasar por ella.
//
// Por qué hace falta si ya se pide un boleto: es una segunda puerta. El navegador no aplica a un WebSocket las reglas de
// origen que sí aplica a las demás peticiones.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && strings.EqualFold(u.Host, r.Host)
}

// Falla al compilar si el servicio de boletos deja de servirle al Hub.
var _ realtime.SessionChecker = (*auth.TicketService)(nil)
