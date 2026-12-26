package httpapi

import (
	"context"  // Firma de TrackingStore.
	"errors"   // errors.Is.
	"net/http" // Handlers.
	"time"     // Instantes.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/ordering"
)

// El seguimiento del pedido por su enlace (contrato 0.11.0, sesión 1.4.6, ADR-0033; CU-003): la ruta JSON y la página que
// la usa. Las dos son públicas: quien tiene el enlace ve el pedido.
//
// El enlace es un secreto que viaja en la dirección. Por eso ningún registro de este archivo escribe r.URL, solo r.Pattern
// (la ruta con «{tracking_token}» en lugar del enlace).

// TrackingStore es lo que el seguimiento necesita del store (*store.Store la cumple).
type TrackingStore interface {
	// FindTracking busca el pedido por la huella de su enlace; ordering.ErrTrackingNotFound si no existe.
	FindTracking(ctx context.Context, tokenHash string) (ordering.Tracking, error)
}

// withTracking devuelve el handler solo si hay TrackingStore; si no, nil (la ruta no se registra).
func withTracking(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.tracking == nil {
			return nil
		}
		return f(h)
	}
}

type trackedBranchJSON struct {
	Name          string  `json:"name"`
	Slug          *string `json:"slug"`
	Address       *string `json:"address"`
	Phone         *string `json:"phone"`
	WhatsappPhone *string `json:"whatsapp_phone"`
}

type trackedItemJSON struct {
	ProductName    string                  `json:"product_name"`
	VariantName    string                  `json:"variant_name"`
	Options        []onlineOrderOptionJSON `json:"options"`
	Quantity       int                     `json:"quantity"`
	LineTotalCents int64                   `json:"line_total_cents"`
}

type orderTrackingJSON struct {
	Folio            string                    `json:"folio"`
	Status           ordering.TrackingStatus   `json:"status"`
	Revision         int                       `json:"revision"`
	Now              time.Time                 `json:"now"`
	CreatedAt        time.Time                 `json:"created_at"`
	Timezone         string                    `json:"timezone"`
	DeliveryDate     string                    `json:"delivery_date"`
	ScheduledFor     *time.Time                `json:"scheduled_for"`
	ServiceMode      ordering.Mode             `json:"service_mode"`
	Restaurant       storefrontRestaurantJSON  `json:"restaurant"`
	Branch           trackedBranchJSON         `json:"branch"`
	Payment          ordering.Payment          `json:"payment"`
	TransferAccount  *ordering.TransferAccount `json:"transfer_account"`
	Currency         string                    `json:"currency"`
	ItemsTotalCents  int64                     `json:"items_total_cents"`
	DeliveryFeeCents *int64                    `json:"delivery_fee_cents"`
	TotalCents       int64                     `json:"total_cents"`
	Items            []trackedItemJSON         `json:"items"`
	Promised         *timeRangeJSON            `json:"promised"`
	DueCents         *int64                    `json:"due_cents"`
	Reason           *string                   `json:"reason"`
	Steps            orderStepsJSON            `json:"steps"`
}

// toOrderTrackingJSON convierte el pedido a la forma del contrato. Cada campo se escribe a mano, y no incrustando la orden,
// para que un dato nuevo de la orden no salga aquí sin que alguien lo decida.
func toOrderTrackingJSON(t ordering.Tracking, now time.Time) orderTrackingJSON {
	out := orderTrackingJSON{Folio: t.Folio, Status: t.CustomerStatus(), Revision: t.Revision, Now: now.UTC(), CreatedAt: t.CreatedAt,
		Timezone: t.Branch.Timezone, DeliveryDate: t.DeliveryDate.Format(businessday.Layout), ScheduledFor: t.ScheduledFor,
		ServiceMode: t.Mode, Restaurant: toRestaurantJSON(t.Brand),
		Branch: trackedBranchJSON{Name: t.Branch.Name, Slug: t.Branch.Slug, Address: t.Branch.Address, Phone: t.Branch.Phone,
			WhatsappPhone: t.Branch.WhatsappPhone},
		Payment: t.Payment, TransferAccount: t.TransferAccount(), Currency: t.Currency, ItemsTotalCents: t.ItemsTotalCents,
		DeliveryFeeCents: t.DeliveryFeeCents, TotalCents: t.TotalCents, Items: make([]trackedItemJSON, 0, len(t.Items)),
		Promised: toTimeRangeJSON(t.Promised), DueCents: t.DueCents(), Reason: t.Reason, Steps: toOrderStepsJSON(t.Steps)}
	for _, it := range t.Items {
		ij := trackedItemJSON{ProductName: it.ProductName, VariantName: it.VariantName, Quantity: it.Quantity,
			LineTotalCents: it.LineTotalCents, Options: make([]onlineOrderOptionJSON, 0, len(it.Options))}
		for _, opt := range it.Options {
			ij.Options = append(ij.Options, onlineOrderOptionJSON(opt))
		}
		out.Items = append(out.Items, ij)
	}
	return out
}

// getOrderTracking atiende GET /v1/tracking/{tracking_token}: el pedido de un enlace.
func (h *handlers) getOrderTracking(w http.ResponseWriter, r *http.Request) {
	if tracking, ok := h.findTracking(w, r); ok {
		writeJSON(w, h.logger, http.StatusOK, toOrderTrackingJSON(tracking, h.now())) // Pone Cache-Control: no-store.
	}
}

// findTracking busca el pedido del enlace de la ruta. Si no hay, responde y devuelve false: un enlace mal escrito, que no
// existe o que ya venció es lo mismo, 404, y no se dice cuál de los tres.
func (h *handlers) findTracking(w http.ResponseWriter, r *http.Request) (ordering.Tracking, bool) {
	token := r.PathValue("tracking_token")
	if !auth.WellFormed(auth.PrefixTracking, token) {
		h.trackingNotFound(w, r)
		return ordering.Tracking{}, false
	}
	tracking, err := h.tracking.FindTracking(r.Context(), auth.HashToken(token))
	if errors.Is(err, ordering.ErrTrackingNotFound) {
		h.trackingNotFound(w, r)
		return ordering.Tracking{}, false
	}
	if err != nil {
		h.internalError(w, r, err)
		return ordering.Tracking{}, false
	}
	expired, err := tracking.Expired(h.now())
	if err != nil {
		h.internalError(w, r, err)
		return ordering.Tracking{}, false
	}
	if expired {
		h.trackingNotFound(w, r)
		return ordering.Tracking{}, false
	}
	return tracking, true
}

// trackingNotFound responde 404 con un mensaje para el cliente.
func (h *handlers) trackingNotFound(w http.ResponseWriter, r *http.Request) {
	writeProblem(w, r, h.logger, Problem{Status: http.StatusNotFound, Code: CodeNotFound, Title: "No encontramos este pedido",
		Detail: "Revisa el enlace: puede estar incompleto o haber vencido."})
}

// pedidosTrackingMeta es lo que cambia en el <head> de la página de seguimiento. No nombra al restaurante ni el folio:
// WhatsApp descarga la página para su vista previa y la enseña a todo el chat.
var pedidosTrackingMeta = pageMeta{Title: "Tu pedido", Description: "Sigue tu pedido en línea.", NoIndex: true}

// pedidosTracking atiende GET /seguimiento/{tracking_token}: la página vacía, que pide el pedido a la API con el enlace de
// su propia dirección. No pregunta nada a la base: es la misma para todos los enlaces.
func (h *handlers) pedidosTracking(w http.ResponseWriter, r *http.Request) {
	if !auth.WellFormed(auth.PrefixTracking, r.PathValue("tracking_token")) {
		h.writePage(w, r, http.StatusNotFound, h.pedidos.shell.render(pedidosNotFoundMeta, nil, nil))
		return
	}
	// Referrer-Policy: no-referrer: al salir a otro sitio (WhatsApp, el logo del restaurante), el navegador no le cuenta de
	// qué página viene; si lo hiciera, el enlace llegaría a ese sitio.
	w.Header().Set("Referrer-Policy", "no-referrer")
	h.writePage(w, r, http.StatusOK, h.pedidos.shell.render(pedidosTrackingMeta, nil, nil))
}
