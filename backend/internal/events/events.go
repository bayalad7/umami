// Package events define un evento de Umami: el aviso de que algo cambió (llegó un pedido, un platillo está listo), para que
// las pantallas se enteren al instante (ADR-0006, ADR-0034). El contrato de lo que se manda es contracts/asyncapi.yaml.
//
// Cómo funciona: el dominio arma el evento (por ejemplo ordering.ReceivedEvent), el store lo guarda en la misma
// transacción que el cambio y le da su número, y realtime lo reparte. Este paquete solo tiene los tipos que comparten los
// tres.
//
// Por qué un paquete aparte: ordering no puede importar realtime (un dominio no sabe cómo se avisa) ni realtime a cada
// dominio. Los dos importan este, que no importa a nadie.
package events

import (
	"encoding/json" // json.RawMessage: los datos tal como están guardados.
	"time"          // Cuándo pasó.

	"uuid" // Ids.
)

// Aggregate es la entidad que cambió (aggregate_type del contrato).
type Aggregate string

// Las entidades que ya escriben eventos. Las demás del contrato (item, ticket, check…) se agregan en sus sesiones.
const (
	AggregateOrder    Aggregate = "order"
	AggregatePayment  Aggregate = "payment"
	AggregateDelivery Aggregate = "delivery"
)

// Type es qué pasó: la entidad y su transición, como «order.received». Los valores salen de estados.md.
type Type string

// Los eventos que ya se escriben. La letra y el número son la transición de estados.md.
const (
	OrderReceived  Type = "order.received"  // O1: llegó un pedido de la web.
	OrderConfirmed Type = "order.confirmed" // O3.
	OrderRejected  Type = "order.rejected"  // O4.
	OrderClosed    Type = "order.closed"    // O5: entregado y pagado.
	OrderCancelled Type = "order.cancelled" // O6.
	// OrderHeld: espera su transferencia por adelantado; OrderReleased: dejó de esperarla y pasó a la cocina.
	OrderHeld            Type = "order.held"
	OrderReleased        Type = "order.released"
	OrderPromisedChanged Type = "order.promised_changed" // Cambió la hora estimada.
	// El avance de todo el pedido, mientras no haya pantalla de cocina (2.3).
	OrderPreparing Type = "order.preparing"
	OrderReady     Type = "order.ready"
	OrderReverted  Type = "order.reverted"
	OrderDelivered Type = "order.delivered"

	PaymentRegistered       Type = "payment.registered"        // P2: transferencia por confirmar.
	PaymentConfirmed        Type = "payment.confirmed"         // P1 y P3; también una devolución hecha (P6).
	PaymentNotArrived       Type = "payment.not_arrived"       // Se revisó el banco y no está.
	PaymentCancelled        Type = "payment.cancelled"         // P4.
	PaymentRefundRegistered Type = "payment.refund_registered" // P6: hay que devolver dinero.

	DeliveryCreated   Type = "delivery.created"   // E1.
	DeliveryRequested Type = "delivery.requested" // E2 y E7.
	DeliveryOut       Type = "delivery.out"       // E3.
	DeliveryDelivered Type = "delivery.delivered" // E4.
	DeliveryFailed    Type = "delivery.failed"    // E5.
	DeliveryCancelled Type = "delivery.cancelled" // E6 y E8.
)

// Types son todos los que ya se escriben. Uno nuevo se agrega aquí, y las pruebas de realtime piden decir a dónde va.
var Types = []Type{OrderReceived, OrderConfirmed, OrderRejected, OrderClosed, OrderCancelled, OrderHeld, OrderReleased, OrderPromisedChanged,
	OrderPreparing, OrderReady, OrderReverted, OrderDelivered,
	PaymentRegistered, PaymentConfirmed, PaymentNotArrived, PaymentCancelled, PaymentRefundRegistered,
	DeliveryCreated, DeliveryRequested, DeliveryOut, DeliveryDelivered, DeliveryFailed, DeliveryCancelled}

// Version es la versión del formato de Data. Sube cuando un cambio rompe a quien ya lo lee.
const Version = 1

// Event es un evento por guardar. Todavía no tiene número: se lo da el store al final de la transacción.
type Event struct {
	Type        Type
	Aggregate   Aggregate
	AggregateID uuid.UUID
	// BranchID es la sucursal del cambio; nil si es de toda la empresa.
	BranchID *uuid.UUID
	// ActorID es quien hizo el cambio; nil si fue el cliente o el sistema.
	ActorID    *uuid.UUID
	OccurredAt time.Time
	// Data se guarda como JSON: los ids y lo que cambió, nunca datos personales del cliente.
	//
	// Concepto — any: acepta un valor de cualquier tipo. Aquí cada evento trae el suyo (ordering.EventData…), y quien lo
	// guarda solo necesita convertirlo a JSON.
	Data any
}

// Stored es un evento guardado, con su número y su id.
type Stored struct {
	Type        Type
	Aggregate   Aggregate
	AggregateID uuid.UUID
	BranchID    *uuid.UUID
	ActorID     *uuid.UUID
	OccurredAt  time.Time

	ID uuid.UUID
	// Seq es su número en la empresa: seguidos y en el orden en que se confirmaron los cambios.
	Seq     int64
	Version int
	// Data son los datos como están en la base.
	//
	// Concepto — json.RawMessage: JSON sin interpretar. El que reparte los eventos los pasa tal cual a la pantalla; leerlos
	// y volver a escribirlos sería trabajo de más y podría cambiarlos.
	Data json.RawMessage
}
