package ordering

import (
	"time" // Cuándo pasó.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/events"
)

// EventData son los datos de un evento de una orden (OrderEventData del contrato). No lleva el nombre ni el teléfono del
// cliente: lo recibe cualquier pantalla suscrita, y quien los necesite pide la orden por la API.
//
// Concepto — omitempty: en el JSON, el campo no aparece si está vacío (un puntero nil, un texto ""). Cada evento trae solo lo
// que le toca.
type EventData struct {
	OrderID     uuid.UUID `json:"order_id"`
	Status      Status    `json:"status"`
	Folio       string    `json:"folio"`
	Channel     string    `json:"channel"`
	ServiceMode Mode      `json:"service_mode"`
	// TakenBy viene al confirmar; Reason, al rechazar o cancelar; la hora, al confirmar o cambiarla.
	TakenBy      *uuid.UUID `json:"taken_by,omitempty"`
	Reason       string     `json:"reason,omitempty"`
	AuthorizedBy *uuid.UUID `json:"authorized_by,omitempty"`
	PromisedFrom *time.Time `json:"promised_from,omitempty"`
	PromisedTo   *time.Time `json:"promised_to,omitempty"`
}

// PaymentEventData son los datos de un evento de un pago (PaymentEventData del contrato).
type PaymentEventData struct {
	PaymentID        uuid.UUID     `json:"payment_id"`
	OrderID          uuid.UUID     `json:"order_id"`
	Status           PaymentStatus `json:"status"`
	Kind             PaymentKind   `json:"kind"`
	Method           PaymentMethod `json:"method"`
	AmountCents      int64         `json:"amount_cents"`
	DeliveryFeeCents int64         `json:"delivery_fee_cents"`
	AuthorizedBy     *uuid.UUID    `json:"authorized_by,omitempty"`
}

// DeliveryEventData son los datos de un evento de una entrega (DeliveryEventData del contrato).
type DeliveryEventData struct {
	DeliveryID uuid.UUID      `json:"delivery_id"`
	OrderID    uuid.UUID      `json:"order_id"`
	Status     DeliveryStatus `json:"status"`
	// Attempt es el número de intento; no viene mientras no se ha pedido repartidor.
	Attempt int    `json:"attempt,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// ChannelWeb es de dónde viene un pedido de la página (Channel del contrato).
const ChannelWeb = "web"

// ReceivedEvent arma el evento de un pedido que acaba de llegar de la web (O1 de estados.md). No tiene actor: lo hizo el
// cliente, que no es una persona de la empresa.
func ReceivedEvent(orderID, branchID uuid.UUID, folio string, mode Mode, at time.Time) events.Event {
	return events.Event{Type: events.OrderReceived, Aggregate: events.AggregateOrder, AggregateID: orderID, BranchID: &branchID, OccurredAt: at,
		Data: EventData{OrderID: orderID, Status: Received, Folio: folio, Channel: ChannelWeb, ServiceMode: mode}}
}

// orderEvent anota un evento de la orden, con el estado que tiene en ese momento.
func (c *Change) orderEvent(typ events.Type) {
	o := c.After
	data := EventData{OrderID: o.OrderID, Status: o.Status, Folio: o.Folio, Channel: o.Channel, ServiceMode: o.Mode, AuthorizedBy: c.AuthorizedBy}
	switch typ {
	case events.OrderConfirmed:
		data.TakenBy = o.TakenBy
		data.PromisedFrom, data.PromisedTo = &o.Promised.From, &o.Promised.To
	case events.OrderPromisedChanged:
		data.PromisedFrom, data.PromisedTo = &o.Promised.From, &o.Promised.To
	case events.OrderRejected, events.OrderCancelled:
		data.Reason = c.Reason
	}
	c.event(typ, events.AggregateOrder, o.OrderID, data)
}

// paymentEvent anota un evento de un pago.
func (c *Change) paymentEvent(typ events.Type, pay OrderPayment) {
	c.event(typ, events.AggregatePayment, pay.ID, PaymentEventData{PaymentID: pay.ID, OrderID: c.After.OrderID, Status: pay.Status, Kind: pay.Kind,
		Method: pay.Method, AmountCents: pay.AmountCents, DeliveryFeeCents: pay.DeliveryFeeCents, AuthorizedBy: c.AuthorizedBy})
}

// deliveryEvent anota un evento de la entrega.
func (c *Change) deliveryEvent(typ events.Type) {
	d := c.After.Delivery
	data := DeliveryEventData{DeliveryID: d.ID, OrderID: c.After.OrderID, Status: d.Status, Attempt: d.Attempts}
	if typ == events.DeliveryFailed || typ == events.DeliveryCancelled {
		data.Reason = c.Reason
	}
	c.event(typ, events.AggregateDelivery, d.ID, data)
}

// event anota un evento de quien hace la acción, en la sucursal del pedido.
func (c *Change) event(typ events.Type, aggregate events.Aggregate, id uuid.UUID, data any) {
	c.Events = append(c.Events, events.Event{Type: typ, Aggregate: aggregate, AggregateID: id, BranchID: &c.After.BranchID, ActorID: &c.ActorID,
		OccurredAt: c.Now, Data: data})
}
