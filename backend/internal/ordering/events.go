package ordering

import (
	"time" // Cuándo pasó.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/events"
)

// EventData son los datos de un evento de una orden (OrderEventData del contrato). No lleva el nombre ni el teléfono del
// cliente: lo recibe cualquier pantalla suscrita, y quien los necesite pide la orden por la API.
type EventData struct {
	OrderID     uuid.UUID `json:"order_id"`
	Status      Status    `json:"status"`
	Folio       string    `json:"folio"`
	Channel     string    `json:"channel"`
	ServiceMode Mode      `json:"service_mode"`
}

// ChannelWeb es de dónde viene un pedido de la página (Channel del contrato).
const ChannelWeb = "web"

// ReceivedEvent arma el evento de un pedido que acaba de llegar de la web (O1 de estados.md). No tiene actor: lo hizo el
// cliente, que no es una persona de la empresa.
func ReceivedEvent(orderID, branchID uuid.UUID, folio string, mode Mode, at time.Time) events.Event {
	return events.Event{Type: events.OrderReceived, Aggregate: events.AggregateOrder, AggregateID: orderID, BranchID: &branchID, OccurredAt: at,
		Data: EventData{OrderID: orderID, Status: Received, Folio: folio, Channel: ChannelWeb, ServiceMode: mode}}
}
