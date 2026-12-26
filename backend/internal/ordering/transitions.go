package ordering

import (
	"errors"  // Errores con nombre.
	"slices"  // Buscar un estado en una lista y copiar los pagos.
	"strings" // Un motivo en blanco.
	"time"    // Cuándo se hace.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/identity"
)

// La máquina de estados del pedido en línea (conceptos/estados.md, ADR-0035): qué se puede hacer con un pedido según cómo va, y
// qué cambia al hacerlo.
//
// Cómo funciona: `transitions` es una tabla. Cada renglón dice desde qué estados se permite una acción, si pide la
// autorización del administrador y qué cambia. Progress.Apply busca el renglón que corresponde, hace el cambio sobre una
// copia y devuelve la copia con los eventos y los pagos que hay que guardar. No toca la base: el store lee el pedido con
// candado, llama a Apply y guarda lo que devuelve, todo en una transacción.
//
// Por qué una tabla y no un `if` en cada acción: la tabla se puede recorrer. La misma decide si una acción se permite, arma los
// botones que ve cada persona (Available) y deja que la prueba revise todas las combinaciones de estado y acción. Con `if`
// repartidos, el botón y la regla acabarían diciendo cosas distintas.

// Action es algo que se le hace a un pedido (OrderAction del contrato).
type Action string

// Las acciones del contrato; cada una es una ruta.
const (
	ActionConfirm            Action = "confirm"
	ActionReject             Action = "reject"
	ActionChangePromisedTime Action = "change_promised_time"
	ActionRelease            Action = "release"
	ActionStartPreparing     Action = "start_preparing"
	ActionMarkReady          Action = "mark_ready"
	ActionBackToPreparing    Action = "back_to_preparing"
	ActionRequestCourier     Action = "request_courier"
	ActionSendOut            Action = "send_out"
	ActionDeliver            Action = "deliver"
	ActionFailDelivery       Action = "fail_delivery"
	ActionCancel             Action = "cancel"
	ActionCollectCash        Action = "collect_cash"
	ActionConfirmTransfer    Action = "confirm_transfer"
	ActionTransferNotArrived Action = "transfer_not_arrived"
	ActionSwitchToCash       Action = "switch_to_cash"
	ActionConfirmRefund      Action = "confirm_refund"
)

// Actions son todas, en el orden en que se ofrecen.
var Actions = []Action{ActionConfirm, ActionReject, ActionChangePromisedTime, ActionRelease, ActionStartPreparing, ActionMarkReady,
	ActionBackToPreparing, ActionRequestCourier, ActionSendOut, ActionDeliver, ActionFailDelivery, ActionCancel, ActionCollectCash,
	ActionConfirmTransfer, ActionTransferNotArrived, ActionSwitchToCash, ActionConfirmRefund}

// actionPermissions es el permiso que pide cada acción en la sucursal del pedido.
var actionPermissions = map[Action]identity.Permission{
	ActionConfirm:            identity.PermTakeOrders,
	ActionReject:             identity.PermTakeOrders,
	ActionChangePromisedTime: identity.PermTakeOrders,
	ActionRelease:            identity.PermTakeOrders,
	ActionStartPreparing:     identity.PermTakeOrders,
	ActionMarkReady:          identity.PermTakeOrders,
	ActionBackToPreparing:    identity.PermTakeOrders,
	ActionRequestCourier:     identity.PermDeliverOrders,
	ActionSendOut:            identity.PermDeliverOrders,
	ActionDeliver:            identity.PermDeliverOrders,
	ActionFailDelivery:       identity.PermDeliverOrders,
	ActionCancel:             identity.PermDeliverOrders,
	ActionCollectCash:        identity.PermDeliverOrders,
	ActionConfirmTransfer:    identity.PermConfirmTransfers,
	ActionTransferNotArrived: identity.PermConfirmTransfers,
	ActionSwitchToCash:       identity.PermConfirmTransfers,
	ActionConfirmRefund:      identity.PermConfirmTransfers,
}

// PermissionFor es el permiso que pide una acción.
func PermissionFor(a Action) identity.Permission { return actionPermissions[a] }

// Approval es la autorización del administrador que pide una acción (ApprovalAction del contrato).
type Approval string

// Las autorizaciones de un pedido (CU-024). NoApproval es que no hace falta ninguna.
const (
	NoApproval                Approval = ""
	ApprovePrepareUnpaid      Approval = "prepare_before_transfer_confirmed"
	ApproveDispatchUnpaid     Approval = "dispatch_without_payment"
	ApproveCancelPrepared     Approval = "cancel_prepared_item"
	ApproveVoidFailedDelivery Approval = "void_failed_delivery"
	ApproveRefund             Approval = "refund"
)

// Por qué no se hace una acción. httpapi los traduce a los códigos del contrato.
var (
	// ErrOrderNotFound: no hay un pedido con ese id en la sucursal. Lo devuelve el repositorio.
	ErrOrderNotFound = errors.New("ordering: no hay un pedido con ese id")
	// ErrInvalidTransition: el pedido no está en un estado que permita la acción (INVALID_STATE_TRANSITION).
	ErrInvalidTransition = errors.New("ordering: el pedido no está en un estado que lo permita")
	// ErrOrderHeld: el pedido espera su transferencia (ORDER_HELD).
	ErrOrderHeld = errors.New("ordering: el pedido espera su transferencia")
	// ErrDeliveryFeePending: no se sabe cuánto cuesta el envío (DELIVERY_FEE_PENDING).
	ErrDeliveryFeePending = errors.New("ordering: falta el costo del envío")
	// ErrBadPromise: la hora estimada falta, termina antes de empezar, dura más de MaxPromiseWidth o ya pasó.
	ErrBadPromise = errors.New("ordering: la hora estimada no sirve")
	// ErrReasonRequired: falta el motivo.
	ErrReasonRequired = errors.New("ordering: falta el motivo")
)

// ApprovalRequiredError: la acción pide la autorización del administrador (AUTHORIZATION_REQUIRED). Dice cuál.
type ApprovalRequiredError struct{ Need NeededApproval }

// Error cumple la interfaz error: dice qué autorización falta.
func (e *ApprovalRequiredError) Error() string {
	return "ordering: hace falta la autorización " + string(e.Need.Approval)
}

// NeededApproval es la autorización que hay que presentar. Es siempre sobre la orden.
type NeededApproval struct {
	Approval Approval
	// AmountCents es el importe que se autoriza; nil si la acción no tiene.
	AmountCents *int64
}

// Command es una acción con sus datos. Promised, Reason y CashReceived solo cuentan en las que los usan.
type Command struct {
	Action  Action
	ActorID uuid.UUID
	// AuthorizedBy es el administrador que autorizó; nil si no se presentó una autorización.
	AuthorizedBy *uuid.UUID
	Promised     *TimeRange
	Reason       string
	CashReceived bool
	Now          time.Time
}

// transition es un renglón de la tabla: una acción permitida desde ciertos estados.
type transition struct {
	action Action
	order  Status
	// kitchen y delivery son los estados que se aceptan; nil es cualquiera. NoDelivery es un pedido para recoger.
	kitchen  []KitchenStatus
	delivery []DeliveryStatus
	// when es una condición que no se ve en los estados; nil si no hay.
	when func(Progress) bool
	// refuse es por qué no se permite aunque el estado sea el correcto, cuando hay una razón mejor que «no se puede».
	refuse error
	// approval es la autorización que pide; waived, cuándo se perdona por lo que trae la petición.
	approval Approval
	waived   func(Progress, Command) bool
	// do hace el cambio y anota su evento principal antes que los demás.
	do func(*Change)
}

// Grupos de estados que se repiten en la tabla.
var (
	notStarted = []KitchenStatus{KitchenDraft, KitchenPending}
	started    = []KitchenStatus{KitchenPreparing, KitchenReady, KitchenDelivered}
	inKitchen  = []KitchenStatus{KitchenPending, KitchenPreparing, KitchenReady}
	// notOut es para recoger, o a domicilio sin que el repartidor lo tenga.
	notOut = []DeliveryStatus{NoDelivery, DeliveryPending, DeliveryRequested}
	pickup = []DeliveryStatus{NoDelivery}
	// atDoor es cuando el efectivo todavía se puede cobrar al entregar: para recoger, o a domicilio antes de que se entregue.
	atDoor = append(slices.Clone(notOut), DeliveryOut, DeliveryFailed)
)

// transitions es la máquina de estados. Vale el primer renglón que coincide; si ninguno, la acción no se permite.
//
// Concepto — valores de función: `do: (*Change).confirm` guarda en el campo la función del método, sin llamarla. Así cada
// renglón lleva consigo lo que hay que hacer. Una función es un valor como cualquier otro.
var transitions = []transition{
	{action: ActionConfirm, order: Received, when: feePending, refuse: ErrDeliveryFeePending},
	{action: ActionConfirm, order: Received, do: (*Change).confirm},
	{action: ActionReject, order: Received, do: (*Change).reject},

	{action: ActionChangePromisedTime, order: Open, kitchen: []KitchenStatus{KitchenDraft, KitchenPending, KitchenPreparing, KitchenReady},
		do: (*Change).changePromise},
	{action: ActionRelease, order: Open, when: Progress.Held, approval: ApprovePrepareUnpaid, do: (*Change).release},

	{action: ActionStartPreparing, order: Open, when: Progress.Held, refuse: ErrOrderHeld},
	{action: ActionStartPreparing, order: Open, kitchen: []KitchenStatus{KitchenPending}, do: (*Change).startPreparing},
	{action: ActionMarkReady, order: Open, kitchen: []KitchenStatus{KitchenPreparing}, do: (*Change).markReady},
	{action: ActionBackToPreparing, order: Open, kitchen: []KitchenStatus{KitchenReady}, delivery: notOut, do: (*Change).backToPreparing},

	{action: ActionRequestCourier, order: Open, when: Progress.heldDelivery, refuse: ErrOrderHeld},
	{action: ActionRequestCourier, order: Open, kitchen: inKitchen, delivery: []DeliveryStatus{DeliveryPending, DeliveryFailed},
		do: (*Change).requestCourier},
	{action: ActionSendOut, order: Open, kitchen: []KitchenStatus{KitchenReady}, delivery: []DeliveryStatus{DeliveryRequested},
		when: Progress.moneyMissing, approval: ApproveDispatchUnpaid, waived: paidInCash, do: (*Change).sendOut},
	{action: ActionSendOut, order: Open, kitchen: []KitchenStatus{KitchenReady}, delivery: []DeliveryStatus{DeliveryRequested},
		do: (*Change).sendOut},
	{action: ActionDeliver, order: Open, kitchen: []KitchenStatus{KitchenReady}, delivery: pickup, do: (*Change).handOver},
	{action: ActionDeliver, order: Open, delivery: []DeliveryStatus{DeliveryOut}, do: (*Change).arrive},
	{action: ActionFailDelivery, order: Open, delivery: []DeliveryStatus{DeliveryOut}, do: (*Change).failDelivery},

	{action: ActionCancel, order: Open, delivery: []DeliveryStatus{DeliveryFailed}, approval: ApproveVoidFailedDelivery, do: (*Change).cancel},
	{action: ActionCancel, order: Open, kitchen: notStarted, delivery: notOut, do: (*Change).cancel},
	{action: ActionCancel, order: Open, kitchen: started, delivery: append(slices.Clone(notOut), DeliveryDelivered), approval: ApproveCancelPrepared,
		do: (*Change).cancel},

	{action: ActionCollectCash, order: Open, kitchen: []KitchenStatus{KitchenDelivered}, when: owesCash, do: (*Change).collectCash},
	{action: ActionCollectCash, order: Open, delivery: []DeliveryStatus{DeliveryOut}, when: owesCash, do: (*Change).collectCash},
	{action: ActionConfirmTransfer, order: Open, when: awaitsTransfer, do: (*Change).confirmTransfer},
	{action: ActionTransferNotArrived, order: Open, when: awaitsTransfer, do: (*Change).transferNotArrived},
	// Ya entregado a domicilio no se cambia a efectivo: el repartidor se fue sin cobrar, así que el envío le toca pagarlo al restaurante y
	// el cliente todavía lo debe. Ese cobro llega con la caja (P-122).
	{action: ActionSwitchToCash, order: Open, delivery: atDoor, when: awaitsTransfer, do: (*Change).switchToCash},
	{action: ActionConfirmRefund, order: Cancelled, when: owesRefund, approval: ApproveRefund, do: (*Change).confirmRefund},
}

// Las condiciones de la tabla que no son un método de Progress.
func feePending(p Progress) bool     { return p.DeliveryFeeCents == nil }
func owesCash(p Progress) bool       { return p.Payment.Method == Cash && p.BalanceCents() > 0 }
func awaitsTransfer(p Progress) bool { return p.pendingTransfer() >= 0 }
func owesRefund(p Progress) bool     { return p.RefundCents() > 0 }

// heldDelivery: a domicilio y en espera de su transferencia.
func (p Progress) heldDelivery() bool { return p.Held() && p.Mode == Delivery }

// paidInCash: el repartidor paga el pedido en ese momento, así que no hace falta autorización.
func paidInCash(p Progress, c Command) bool { return p.Payment.Method == Cash && c.CashReceived }

// matches dice si el renglón es el de este estado.
func (t transition) matches(p Progress) bool {
	return t.order == p.Status &&
		(t.kitchen == nil || slices.Contains(t.kitchen, p.Kitchen)) &&
		(t.delivery == nil || slices.Contains(t.delivery, p.DeliveryStatus())) &&
		(t.when == nil || t.when(p))
}

// transitionFor busca el renglón de una acción; nil si no se permite.
func (p Progress) transitionFor(a Action) *transition {
	for i := range transitions {
		if t := &transitions[i]; t.action == a && t.matches(p) {
			return t
		}
	}
	return nil
}

// AvailableAction es algo que se puede hacer ahora con un pedido, y la autorización que pide. En send_out es la que pide si no se
// ha recibido el dinero.
type AvailableAction struct {
	Action   Action
	Approval Approval
}

// Available son las acciones que una persona puede hacer ahora, en el orden de Actions. can dice si tiene un permiso en la
// sucursal del pedido.
func (p Progress) Available(can func(identity.Permission) bool) []AvailableAction {
	out := []AvailableAction{}
	for _, a := range Actions {
		if t := p.transitionFor(a); t != nil && t.refuse == nil && can(actionPermissions[a]) {
			out = append(out, AvailableAction{Action: a, Approval: t.approval})
		}
	}
	return out
}

// ApprovalFor revisa que la acción se pueda hacer y dice qué autorización pide; nil si ninguna.
func (p Progress) ApprovalFor(c Command) (*NeededApproval, error) {
	t, err := p.allowed(c)
	if err != nil || t.approval == NoApproval || (t.waived != nil && t.waived(p, c)) {
		return nil, err
	}
	need := &NeededApproval{Approval: t.approval}
	if c.Action == ActionConfirmRefund {
		need.AmountCents = new(p.RefundCents()) // Lo que se va a devolver: el administrador autoriza esa cantidad.
	}
	return need, nil
}

// allowed busca el renglón de la acción y revisa sus datos.
func (p Progress) allowed(c Command) (*transition, error) {
	t := p.transitionFor(c.Action)
	switch {
	case t == nil:
		return nil, ErrInvalidTransition
	case t.refuse != nil:
		return nil, t.refuse
	}
	switch c.Action {
	case ActionConfirm, ActionChangePromisedTime:
		if r := c.Promised; r == nil || r.To.Before(r.From) || r.To.Sub(r.From) > MaxPromiseWidth || !r.To.After(c.Now) {
			return nil, ErrBadPromise
		}
	case ActionReject, ActionCancel, ActionFailDelivery:
		if strings.TrimSpace(c.Reason) == "" {
			return nil, ErrReasonRequired
		}
	}
	return t, nil
}

// Change es lo que cambia una acción: lo que el store tiene que guardar.
type Change struct {
	Command
	Before, After Progress
	// NewPayments son pagos por agregar y ChangedPayments, los que ya existían y cambiaron.
	NewPayments, ChangedPayments []OrderPayment
	// Events son sus eventos. El primero es el de la acción; los demás, sus consecuencias.
	Events []events.Event
}

// Apply hace una acción: revisa que se permita y devuelve cómo queda el pedido. p no cambia.
func (p Progress) Apply(c Command) (Change, error) {
	need, err := p.ApprovalFor(c)
	if err != nil {
		return Change{}, err
	}
	if need == nil {
		c.AuthorizedBy = nil // Una autorización que no hacía falta no se anota.
	} else if c.AuthorizedBy == nil {
		return Change{}, &ApprovalRequiredError{Need: *need}
	}
	ch := Change{Command: c, Before: p, After: p}
	// Concepto: asignar un struct copia sus campos, pero un puntero o un slice copiados siguen apuntando a lo mismo. Sin estas
	// dos copias, cambiar After también cambiaría Before.
	ch.After.Payments = slices.Clone(p.Payments)
	if p.Delivery != nil {
		ch.After.Delivery = new(*p.Delivery)
	}
	ch.After.Revision++
	p.transitionFor(c.Action).do(&ch)
	return ch, nil
}

// confirm (O3): alguien lo atiende y le pone hora. Si se paga por transferencia, el pago queda por confirmar; si además es por
// adelantado, el pedido queda retenido. Si no, pasa a la cocina.
func (c *Change) confirm() {
	o := &c.After
	o.Status, o.TakenBy, o.Promised, o.Steps.ConfirmedAt = Open, &c.ActorID, c.Promised, &c.Now
	// Con un pedido sin costo no hay transferencia que esperar.
	paysByTransfer := o.Payment.Method == Transfer && o.expectedCents() > 0
	held := paysByTransfer && o.Payment.Timing == Prepay
	if !held {
		c.toKitchen()
	}
	c.orderEvent(events.OrderConfirmed)
	if held {
		c.orderEvent(events.OrderHeld)
	}
	if paysByTransfer {
		c.addPayment(events.PaymentRegistered, OrderPayment{Kind: Sale, Method: Transfer, Status: PaymentPending, AmountCents: o.ItemsTotalCents,
			DeliveryFeeCents: *o.DeliveryFeeCents, ReceivedFrom: FromCustomer})
	}
	if o.Delivery != nil {
		c.deliveryEvent(events.DeliveryCreated)
	}
}

// reject (O4). Su entrega también termina, para que nadie la cuente entre las pendientes. No deja evento: tampoco lo dejó al llegar
// (E1 es al confirmar), y las pantallas nunca supieron de ella.
func (c *Change) reject() {
	c.end(Rejected)
	if c.After.Delivery != nil {
		c.After.Delivery.Status = DeliveryCancelled
	}
	c.orderEvent(events.OrderRejected)
}

// changePromise cambia la hora estimada (CU-030).
func (c *Change) changePromise() {
	c.After.Promised = c.Promised
	c.orderEvent(events.OrderPromisedChanged)
}

// release prepara un pedido sin que haya llegado su transferencia (CU-031). El pago sigue por confirmar.
func (c *Change) release() { c.toKitchenIfHeld() }

// startPreparing (A4 de todo el pedido).
func (c *Change) startPreparing() {
	c.After.Kitchen, c.After.Steps.PreparingAt = KitchenPreparing, &c.Now
	c.orderEvent(events.OrderPreparing)
}

// markReady (A5).
func (c *Change) markReady() {
	c.After.Kitchen, c.After.Steps.ReadyAt = KitchenReady, &c.Now
	c.orderEvent(events.OrderReady)
}

// backToPreparing (A6): se marcó listo por error. Conserva cuándo se empezó.
func (c *Change) backToPreparing() {
	c.After.Kitchen, c.After.Steps.ReadyAt = KitchenPreparing, nil
	c.orderEvent(events.OrderReverted)
}

// requestCourier (E2, o E7 si la vez anterior no se pudo entregar): cuenta un intento.
func (c *Change) requestCourier() {
	d := c.After.Delivery
	d.Status, d.RequestedAt = DeliveryRequested, &c.Now
	d.Attempts++
	c.deliveryEvent(events.DeliveryRequested)
}

// sendOut (E3): el repartidor se lo lleva y, si paga en efectivo, se guarda su pago.
func (c *Change) sendOut() {
	c.After.Delivery.Status, c.After.Steps.OutAt = DeliveryOut, &c.Now
	c.deliveryEvent(events.DeliveryOut)
	c.collectIfReceived()
}

// handOver (A7): se le da al cliente que vino por él. Sin dinero, queda entregado y por cobrar.
func (c *Change) handOver() {
	c.After.Kitchen, c.After.Steps.DeliveredAt = KitchenDelivered, &c.Now
	c.orderEvent(events.OrderDelivered)
	c.collectIfReceived()
	c.closeIfDone()
}

// arrive (E4): el repartidor lo entregó.
func (c *Change) arrive() {
	c.After.Delivery.Status, c.After.Kitchen, c.After.Steps.DeliveredAt = DeliveryDelivered, KitchenDelivered, &c.Now
	c.deliveryEvent(events.DeliveryDelivered)
	c.closeIfDone()
}

// failDelivery (E5): el pedido vuelve al restaurante y sigue abierto.
func (c *Change) failDelivery() {
	d := c.After.Delivery
	d.Status, d.FailureReason, c.After.Steps.OutAt = DeliveryFailed, &c.Reason, nil
	c.deliveryEvent(events.DeliveryFailed)
}

// cancel (O6): cancela también lo que seguía en curso (sus artículos, su entrega y su transferencia por confirmar) y, si ya
// había entrado dinero, deja una devolución pendiente por cada cobro (P6).
func (c *Change) cancel() {
	o := &c.After
	c.end(Cancelled)
	if o.Kitchen != KitchenDraft { // Lo que nunca se mandó a la cocina se queda sin enviar.
		o.Kitchen = KitchenCancelled
	}
	c.orderEvent(events.OrderCancelled)
	if d := o.Delivery; d != nil && d.Status != DeliveryDelivered {
		d.Status = DeliveryCancelled
		c.deliveryEvent(events.DeliveryCancelled)
	}
	if i := o.pendingTransfer(); i >= 0 {
		o.Payments[i].Status = PaymentCancelled
		c.paymentChanged(events.PaymentCancelled, i)
	}
	for _, paid := range c.Before.Payments {
		if paid.Kind == Sale && paid.Status == PaymentConfirmed {
			c.addPayment(events.PaymentRefundRegistered, OrderPayment{Kind: Refund, Method: paid.Method, Status: PaymentPending,
				AmountCents: paid.AmountCents, DeliveryFeeCents: paid.DeliveryFeeCents, ReceivedFrom: paid.ReceivedFrom})
		}
	}
}

// collectCash guarda el efectivo que faltaba.
func (c *Change) collectCash() {
	c.receiveCash()
	c.closeIfDone()
}

// confirmTransfer (P3): ya se vio en el banco. Si el pedido la esperaba, pasa a la cocina.
func (c *Change) confirmTransfer() {
	i := c.After.pendingTransfer()
	c.settle(i)
	c.paymentChanged(events.PaymentConfirmed, i)
	c.toKitchenIfHeld()
	c.closeIfDone()
}

// transferNotArrived guarda quién revisó el banco sin encontrarla, y cuándo.
func (c *Change) transferNotArrived() {
	i := c.After.pendingTransfer()
	c.After.Payments[i].LastCheckedBy, c.After.Payments[i].LastCheckedAt = &c.ActorID, &c.Now
	c.paymentChanged(events.PaymentNotArrived, i)
}

// switchToCash (P4): el cliente paga en efectivo al recibir. Primero se suelta el pedido y después se cambia la forma de pago,
// porque estar retenido depende de pagar por adelantado.
func (c *Change) switchToCash() {
	i := c.After.pendingTransfer()
	c.After.Payments[i].Status = PaymentCancelled
	c.paymentChanged(events.PaymentCancelled, i)
	c.toKitchenIfHeld()
	c.After.Payment = Payment{Method: Cash, Timing: OnReceipt}
}

// confirmRefund (P6): se devolvió el dinero.
func (c *Change) confirmRefund() {
	for i, pay := range c.After.Payments {
		if pay.Kind == Refund && pay.Status == PaymentPending {
			c.settle(i)
			c.paymentChanged(events.PaymentConfirmed, i)
		}
	}
}

// Las piezas que comparten las transiciones.

// end termina el pedido sin entregarlo, con su motivo y quién lo decidió.
func (c *Change) end(status Status) {
	c.After.Status, c.After.Reason, c.After.EndedBy, c.After.Steps.EndedAt = status, &c.Reason, &c.ActorID, &c.Now
}

// toKitchen manda a preparar los artículos (A3).
func (c *Change) toKitchen() { c.After.Kitchen, c.After.SentAt = KitchenPending, &c.Now }

// toKitchenIfHeld suelta un pedido que esperaba su transferencia.
func (c *Change) toKitchenIfHeld() {
	if c.After.Held() {
		c.toKitchen()
		c.After.ReleasedAt = &c.Now
		c.orderEvent(events.OrderReleased)
	}
}

// collectIfReceived guarda el efectivo si quien atiende dijo que lo recibió y faltaba.
func (c *Change) collectIfReceived() {
	if c.CashReceived && owesCash(c.After) {
		c.receiveCash()
	}
}

// receiveCash (P1) guarda como recibido todo lo que falta. A domicilio lo entrega el repartidor.
func (c *Change) receiveCash() {
	from := FromCustomer
	if c.After.Mode == Delivery {
		from = FromCourier
	}
	c.addPayment(events.PaymentConfirmed, OrderPayment{Kind: Sale, Method: Cash, Status: PaymentConfirmed, AmountCents: c.After.BalanceCents(),
		ReceivedFrom: from, ConfirmedBy: &c.ActorID, ConfirmedAt: &c.Now})
}

// closeIfDone cierra el pedido entregado y pagado (O5). Lo hace el sistema, pero el evento lleva a la persona que lo causó.
func (c *Change) closeIfDone() {
	if o := &c.After; o.Status == Open && o.Kitchen == KitchenDelivered && o.BalanceCents() == 0 {
		o.Status, o.ClosedAt = Closed, &c.Now
		c.orderEvent(events.OrderClosed)
	}
}

// settle marca un pago como confirmado por quien hace la acción.
func (c *Change) settle(i int) {
	pay := &c.After.Payments[i] // El puntero cambia el del slice; una variable sería una copia.
	pay.Status, pay.ConfirmedBy, pay.ConfirmedAt = PaymentConfirmed, &c.ActorID, &c.Now
}

// addPayment agrega un pago nuevo, con su id y su hora.
func (c *Change) addPayment(event events.Type, pay OrderPayment) {
	pay.ID, pay.CreatedAt = uuid.NewV7(), c.Now
	c.After.Payments = append(c.After.Payments, pay)
	c.NewPayments = append(c.NewPayments, pay)
	c.paymentEvent(event, pay)
}

// paymentChanged anota un pago que ya existía y cambió.
func (c *Change) paymentChanged(event events.Type, i int) {
	pay := c.After.Payments[i]
	c.ChangedPayments = append(c.ChangedPayments, pay)
	c.paymentEvent(event, pay)
}
