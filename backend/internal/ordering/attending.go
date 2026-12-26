package ordering

import (
	"time" // El día de entrega que se pide.

	"uuid" // Ids.
)

// Lo que se le pide al store para atender los pedidos (ADR-0035). Vive aquí, y no en el store, porque también lo usa httpapi, que
// no importa el store: los dos conocen el dominio y no se conocen entre sí.

// MaxOrderReasonChars es el máximo de un motivo: el del contrato y el del CHECK de orders.reason.
const MaxOrderReasonChars = 200

// OrderCommand es una acción sobre un pedido, con quién la hace y desde dónde.
type OrderCommand struct {
	Command
	CompanyID, BranchID, OrderID uuid.UUID
	// SessionID y DeviceID son de la sesión de quien la hace; el dispositivo es nil si entró con correo y contraseña.
	SessionID uuid.UUID
	DeviceID  *uuid.UUID
	// ApprovalToken es el token de la autorización del administrador; vacío si no se presentó.
	ApprovalToken string
	RequestID     string
}

// OrderPage dice qué pedidos quiere el panel.
type OrderPage struct {
	// DeliveryDate son los que se entregan ese día, en cualquier estado; nil son los que siguen vivos, sean para el día que sean.
	DeliveryDate *time.Time
	// Before es el último pedido de la página anterior; nil en la primera.
	Before *uuid.UUID
	Limit  int
}
