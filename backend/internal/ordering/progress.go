package ordering

import (
	"time" // Cuándo pasó cada paso.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/delivery"
)

// Cómo va un pedido (sesión 1.5.2, ADR-0035): el estado de la orden, de su cocina, de su entrega y de sus pagos, y lo que se
// calcula con ellos. Qué se puede hacer desde cada estado está en transitions.go.

// Los estados de una orden después de recibida (estados.md §Orden).
const (
	Open      Status = "open"
	Closed    Status = "closed"
	Rejected  Status = "rejected"
	Cancelled Status = "cancelled"
)

// KitchenStatus es cómo va la preparación (OrderItemStatus del contrato). Hasta la pantalla de cocina (2.3) todos los
// artículos de un pedido avanzan juntos, así que un solo valor dice el de todos.
type KitchenStatus string

// Los estados de un artículo (estados.md §Artículo). KitchenDraft es que todavía no se manda a preparar.
const (
	KitchenDraft     KitchenStatus = "draft"
	KitchenPending   KitchenStatus = "pending"
	KitchenPreparing KitchenStatus = "preparing"
	KitchenReady     KitchenStatus = "ready"
	KitchenDelivered KitchenStatus = "delivered"
	KitchenCancelled KitchenStatus = "cancelled"
)

// DeliveryStatus es cómo va la entrega a domicilio (DeliveryStatus del contrato).
type DeliveryStatus string

// Los estados de una entrega (estados.md §Entrega). NoDelivery no se guarda: es un pedido para recoger.
const (
	NoDelivery        DeliveryStatus = ""
	DeliveryPending   DeliveryStatus = "pending"
	DeliveryRequested DeliveryStatus = "requested"
	DeliveryOut       DeliveryStatus = "out"
	DeliveryDelivered DeliveryStatus = "delivered"
	DeliveryFailed    DeliveryStatus = "failed"
	DeliveryCancelled DeliveryStatus = "cancelled"
)

// PaymentKind dice si el dinero entra o sale. El importe siempre es positivo.
type PaymentKind string

// Un cobro o una devolución.
const (
	Sale   PaymentKind = "sale"
	Refund PaymentKind = "refund"
)

// PaymentStatus es el estado de un pago (estados.md §Pago). Anular uno confirmado llega con la caja (2.4).
type PaymentStatus string

// Los estados de un pago.
const (
	PaymentPending   PaymentStatus = "pending"
	PaymentConfirmed PaymentStatus = "confirmed"
	PaymentCancelled PaymentStatus = "cancelled"
)

// Payer es quién le da el dinero al restaurante; en una devolución, a quién se le regresa.
type Payer string

// El cliente, o el repartidor que paga el pedido al recogerlo (CU-018).
const (
	FromCustomer Payer = "customer"
	FromCourier  Payer = "courier"
)

// OrderPayment es un cobro o una devolución de un pedido (tabla payments).
type OrderPayment struct {
	ID     uuid.UUID
	Kind   PaymentKind
	Method PaymentMethod
	Status PaymentStatus
	// AmountCents es la parte del consumo y DeliveryFeeCents, la del envío, que se le paga al repartidor (CU-018).
	AmountCents, DeliveryFeeCents int64
	ReceivedFrom                  Payer
	CreatedAt                     time.Time
	ConfirmedBy                   *uuid.UUID
	ConfirmedAt                   *time.Time
	// LastCheckedBy y LastCheckedAt: quién revisó el banco por última vez sin encontrarla, y cuándo («Aún no llega»).
	LastCheckedBy *uuid.UUID
	LastCheckedAt *time.Time
}

// totalCents es todo el dinero del pago.
func (p OrderPayment) totalCents() int64 { return p.AmountCents + p.DeliveryFeeCents }

// TimeRange es una hora estimada como un rango: «entre 14:00 y 14:10».
type TimeRange struct{ From, To time.Time }

// Steps es a qué hora pasó cada paso; nil si todavía no. Cuentan cómo está el pedido ahora: si se regresa a preparación,
// ReadyAt vuelve a nil. La historia completa está en la bitácora.
type Steps struct {
	ConfirmedAt, PreparingAt, ReadyAt, OutAt, DeliveredAt *time.Time
	// EndedAt es cuándo se rechazó o se canceló.
	EndedAt *time.Time
}

// DeliveryProgress es cómo va la entrega de un pedido a domicilio.
type DeliveryProgress struct {
	ID     uuid.UUID
	Status DeliveryStatus
	// Attempts son las veces que se ha pedido repartidor y RequestedAt, la última.
	Attempts    int
	RequestedAt *time.Time
	// FailureReason es por qué no se pudo entregar la última vez. Es para el personal: el cliente no lo ve.
	FailureReason *string
}

// Progress es cómo va un pedido. Con esto, sin leer nada más, se decide qué se le puede hacer (transitions.go).
type Progress struct {
	CompanyID, BranchID, OrderID uuid.UUID
	Folio, Channel               string
	// Revision sube con cada cambio del pedido, de su entrega o de sus pagos: la pantalla descarta una respuesta más vieja que
	// la que ya enseña.
	Revision int
	Status   Status
	Mode     Mode
	Kitchen  KitchenStatus
	// Payment es cómo y cuándo dijo el cliente que paga. Lo que ya pagó está en Payments.
	Payment         Payment
	ItemsTotalCents int64
	// DeliveryFeeCents es 0 para recoger y nil mientras el envío esté por confirmar.
	DeliveryFeeCents *int64
	Promised         *TimeRange
	// TakenBy es «quién atendió»: quien lo confirmó.
	TakenBy *uuid.UUID
	// Reason es por qué se rechazó o se canceló, y EndedBy, quién lo hizo.
	Reason  *string
	EndedBy *uuid.UUID
	Steps   Steps
	// SentAt es cuándo pasó a la cocina; ReleasedAt, cuándo dejó de esperar su transferencia; ClosedAt, cuándo se cerró.
	SentAt, ReleasedAt, ClosedAt *time.Time
	// Delivery es nil si es para recoger.
	Delivery *DeliveryProgress
	// Payments van del más viejo al más nuevo.
	Payments []OrderPayment
}

// DeliveryStatus es el estado de la entrega; NoDelivery si es para recoger.
func (p Progress) DeliveryStatus() DeliveryStatus {
	if p.Delivery == nil {
		return NoDelivery
	}
	return p.Delivery.Status
}

// Held dice si el pedido espera su transferencia por adelantado. No es un estado guardado sino una condición: ya se confirmó
// pero sus artículos no han pasado a la cocina. Al calcularla no puede contradecir a los demás datos.
func (p Progress) Held() bool {
	return p.Status == Open && p.Kitchen == KitchenDraft && p.Payment.Timing == Prepay
}

// expectedCents es todo lo que le toca recibir al restaurante. En efectivo a domicilio el envío no pasa por él: el
// repartidor se lo cobra al cliente y se lo queda. Con transferencia sí llega, y se le paga al repartidor (CU-018).
func (p Progress) expectedCents() int64 {
	if p.Payment.Method == Transfer && p.DeliveryFeeCents != nil {
		return p.ItemsTotalCents + *p.DeliveryFeeCents
	}
	return p.ItemsTotalCents
}

// receivedCents es lo que ya se recibió. Una transferencia por confirmar no cuenta.
func (p Progress) receivedCents() int64 {
	var sum int64
	for _, pay := range p.Payments {
		if pay.Kind == Sale && pay.Status == PaymentConfirmed {
			sum += pay.totalCents()
		}
	}
	return sum
}

// BalanceCents es lo que le falta recibir al restaurante; 0 si se rechazó o se canceló.
func (p Progress) BalanceCents() int64 {
	if p.Status == Rejected || p.Status == Cancelled {
		return 0
	}
	// max (Go 1.21) devuelve el mayor: un saldo nunca es negativo.
	return max(0, p.expectedCents()-p.receivedCents())
}

// RefundCents es lo que falta devolver de un pedido cancelado que ya se había pagado.
func (p Progress) RefundCents() int64 {
	var sum int64
	for _, pay := range p.Payments {
		if pay.Kind == Refund && pay.Status == PaymentPending {
			sum += pay.totalCents()
		}
	}
	return sum
}

// DueCents es lo que le falta pagar al cliente, a quien le toque recibirlo; nil mientras el envío esté por confirmar.
//
// Por qué no es BalanceCents: en efectivo a domicilio el cliente le debe todo al repartidor hasta que recibe su pedido,
// aunque el repartidor ya le haya pagado al restaurante. Y al recibirlo ya no debe nada, aunque el repartidor sí.
func (p Progress) DueCents() *int64 {
	var due int64
	switch {
	case p.Status == Rejected || p.Status == Cancelled:
	case p.DeliveryFeeCents == nil:
		return nil
	case p.Payment.Method == Cash && p.Mode == Delivery:
		if p.Kitchen != KitchenDelivered {
			due = p.ItemsTotalCents + *p.DeliveryFeeCents
		}
	default:
		due = p.BalanceCents()
	}
	return &due
}

// moneyMissing dice si el dinero tenía que estar antes de que el pedido saliera y no está: el efectivo que paga el repartidor
// al recogerlo, o la transferencia por adelantado. Una transferencia al recibir no: el cliente la hace en su puerta.
func (p Progress) moneyMissing() bool {
	return p.BalanceCents() > 0 && (p.Payment.Method == Cash || p.Payment.Timing == Prepay)
}

// pendingTransfer es la posición en Payments de la transferencia por confirmar; -1 si no hay.
func (p Progress) pendingTransfer() int {
	for i, pay := range p.Payments {
		if pay.Kind == Sale && pay.Method == Transfer && pay.Status == PaymentPending {
			return i
		}
	}
	return -1
}

// CustomerStatus traduce el estado de la orden, su cocina y su entrega a lo que ve el cliente («La orden hacia el cliente»
// en estados.md).
//
// Una entrega que no se pudo hacer se ve como «listo, esperando repartidor»: el pedido está otra vez en el restaurante, y
// quien atiende le explica al cliente lo que pasó.
func (p Progress) CustomerStatus() TrackingStatus {
	switch p.Status {
	case Received:
		return TrackReceived
	case Rejected:
		return TrackRejected
	case Cancelled:
		return TrackCancelled
	case Closed:
		return TrackDelivered
	}
	switch { // Abierta.
	case p.Held():
		return TrackAwaitingTransfer
	case p.Kitchen == KitchenDelivered:
		return TrackDelivered
	case p.DeliveryStatus() == DeliveryOut:
		return TrackOnTheWay
	case p.Kitchen == KitchenReady && p.Mode == Pickup:
		return TrackReadyForPickup
	case p.Kitchen == KitchenReady:
		return TrackReadyAwaitingCourier
	case p.Kitchen == KitchenPreparing:
		return TrackPreparing
	default:
		return TrackConfirmed
	}
}

// Cómo se propone la hora estimada.
const (
	promiseWidth   = 10 * time.Minute // «Entre 14:00 y 14:10».
	promiseRounded = 5 * time.Minute  // 14:00 y no 13:57.
)

// MaxPromiseWidth es lo más ancha que puede ser una hora estimada. Más que eso es un error al escribirla: «de hoy a las 14:00 a mañana
// a las 14:10» le diría al cliente «entre 14:00 y 14:10», porque su página pone un solo día.
const MaxPromiseWidth = 3 * time.Hour

// SuggestedTime es la hora que se propone al confirmar: la que eligió el cliente o, si quiere su pedido lo antes posible (o su
// hora ya pasó), ahora más los minutos de preparación de la sucursal, a los 5 minutos siguientes. Quien confirma la puede
// cambiar.
func SuggestedTime(scheduledFor *time.Time, prepMinutes int, now time.Time) TimeRange {
	if scheduledFor != nil && scheduledFor.After(now) {
		return TimeRange{From: *scheduledFor, To: scheduledFor.Add(promiseWidth)}
	}
	from := now.Add(time.Duration(prepMinutes) * time.Minute)
	// Truncate baja al múltiplo de 5 minutos; si no era exacto, se sube al siguiente.
	if rounded := from.Truncate(promiseRounded); rounded.Before(from) {
		from = rounded.Add(promiseRounded)
	}
	return TimeRange{From: from, To: from.Add(promiseWidth)}
}

// StaffOrder es un pedido completo, para el personal. Trae datos personales del cliente.
type StaffOrder struct {
	Progress
	CreatedAt, DeliveryDate time.Time
	ScheduledFor            *time.Time
	Timezone                string
	// PrepMinutes son los minutos de preparación de la sucursal, para proponer una hora.
	PrepMinutes                 int
	CustomerName, CustomerPhone string
	Notes                       *string
	Currency                    string
	TotalCents                  int64
	Items                       []OrderItem
	// Address es nil si es para recoger.
	Address *DeliveryAddress
	// Names son los nombres de quienes lo atendieron y confirmaron sus pagos, por id.
	Names map[uuid.UUID]string
}

// DeliveryAddress es a dónde se lleva un pedido y cómo salió su costo. Lo que no se pudo calcular es nil.
type DeliveryAddress struct {
	Text                 string
	References           *string
	Location             *delivery.Point
	DistanceM, ChargedKm *int
	Rate                 *delivery.RateKind
}
