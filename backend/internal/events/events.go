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
	AggregateOrder Aggregate = "order"
)

// Type es qué pasó: la entidad y su transición, como «order.received». Los valores salen de estados.md.
type Type string

// Los eventos que ya se escriben.
const (
	// OrderReceived: llegó un pedido de la web (O1).
	OrderReceived Type = "order.received"
)

// Types son todos los que ya se escriben. Uno nuevo se agrega aquí, y las pruebas de realtime piden decir a dónde va.
var Types = []Type{OrderReceived}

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
