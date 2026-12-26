package ordering

import (
	"errors" // Un error con nombre.
	"time"   // El día de entrega y el vencimiento.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

// El seguimiento del pedido (CU-003, ADR-0033, sesión 1.4.6): qué ve el cliente que abre su enlace.

// TrackingDays son los días que sirve un enlace después del día de entrega.
const TrackingDays = 7

var (
	// ErrTrackingNotFound: el enlace no existe (o ya venció). Lo devuelve el repositorio.
	ErrTrackingNotFound = errors.New("ordering: no hay un pedido con ese enlace")
	// ErrTrackingTaken: otra orden ya usa ese enlace de seguimiento. Lo devuelve el repositorio.
	ErrTrackingTaken = errors.New("ordering: ese enlace de seguimiento ya es de otra orden")
)

// TrackingStatus es lo que ve el cliente (TrackingStatus del contrato). No es el estado de la orden: es una proyección de
// la orden, su cocina y su entrega («La orden hacia el cliente» en estados.md).
type TrackingStatus string

// Lo que ve el cliente hoy. En preparación, listo y en camino salen de la cocina y de la entrega, y llegan en la 1.5.2.
const (
	TrackReceived         TrackingStatus = "received"
	TrackRejected         TrackingStatus = "rejected"
	TrackAwaitingTransfer TrackingStatus = "awaiting_transfer"
	TrackConfirmed        TrackingStatus = "confirmed"
	TrackDelivered        TrackingStatus = "delivered"
	TrackCancelled        TrackingStatus = "cancelled"
)

// Los estados de una orden después de recibida (estados.md §Orden). Las transiciones llegan en la 1.5.2; aquí ya se
// traducen, para que la página los entienda en cuanto existan.
const (
	Open      Status = "open"
	Closed    Status = "closed"
	Rejected  Status = "rejected"
	Cancelled Status = "cancelled"
)

// TrackedBranch es la sucursal que prepara el pedido, como la ve el cliente.
type TrackedBranch struct {
	Name string
	// Slug es su dirección pública; nil si no tiene página.
	Slug           *string
	Address, Phone *string
	WhatsappPhone  *string
	Timezone       string
	DayStart       time.Duration
}

// Tracking es un pedido con lo que necesita su página de seguimiento. Order no trae las notas del cliente.
type Tracking struct {
	Order
	// CompanyID, BranchID y OrderID dicen cuál es. Son para el servidor: el cliente no los ve.
	CompanyID, BranchID, OrderID uuid.UUID
	DeliveryDate                 time.Time
	// Revision sube con cada cambio de la orden: la pantalla descarta una respuesta más vieja que la que enseña.
	Revision int
	Brand    storefront.Brand
	Branch   TrackedBranch
	// Account es la cuenta vigente de la sucursal; nil si no ha puesto ninguna. Lo que ve el cliente es TransferAccount().
	Account *TransferAccount
}

// CustomerStatus traduce el estado de la orden a lo que ve el cliente.
//
// Una orden abierta que se paga por adelantado espera su transferencia: todavía no hay forma de registrar un pago (llega
// en la 1.5.2), y decir «confirmado» sería asegurar que el dinero ya llegó.
func (t Tracking) CustomerStatus() TrackingStatus {
	switch t.Status {
	case Open:
		if t.Payment.Timing == Prepay {
			return TrackAwaitingTransfer
		}
		return TrackConfirmed
	case Closed:
		return TrackDelivered
	case Rejected:
		return TrackRejected
	case Cancelled:
		return TrackCancelled
	default:
		return TrackReceived
	}
}

// TransferAccount es la cuenta que se le enseña al cliente: solo si paga por transferencia y todavía le toca pagar. nil si
// no. A quien ya le rechazaron el pedido no se le enseña a dónde mandar dinero.
func (t Tracking) TransferAccount() *TransferAccount {
	if t.Payment.Method != Transfer {
		return nil
	}
	switch t.CustomerStatus() {
	case TrackReceived, TrackAwaitingTransfer:
		return t.Account
	case TrackConfirmed:
		if t.Payment.Timing == OnReceipt {
			return t.Account
		}
	}
	return nil
}

// Expired dice si el enlace ya venció: TrackingDays días de operación después del de entrega.
//
// Por qué desde el día de entrega y no desde que se entregó: un pedido que nadie cerró nunca vencería. El día se conoce
// desde que se crea la orden.
func (t Tracking) Expired(now time.Time) (bool, error) {
	clock, err := businessday.NewClock(t.Branch.Timezone, t.Branch.DayStart)
	if err != nil {
		return false, err // La base tiene una zona horaria que Go no conoce (P-069).
	}
	return clock.Date(now).After(t.DeliveryDate.AddDate(0, 0, TrackingDays)), nil
}
