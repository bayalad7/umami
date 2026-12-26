package ordering

import (
	"cmp"     // cmp.Or: el primer valor que no está vacío.
	"errors"  // errors.Is y errors.As.
	"fmt"     // El nombre de cada estado.
	"reflect" // Comparar un pedido completo.
	"slices"  // Buscar en listas.
	"strings" // Partir los renglones de la tabla.
	"testing" // Pruebas de Go.
	"time"    // Instantes.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/identity"
)

var testNow = time.Date(2026, 12, 25, 20, 0, 0, 0, time.UTC)

// Los pedidos con los que empiezan las pruebas: $300.00 de consumo y, a domicilio, $40.00 de envío.
func newProgress(mode Mode, method PaymentMethod, timing PaymentTiming) Progress {
	p := Progress{CompanyID: uuid.NewV7(), BranchID: uuid.NewV7(), OrderID: uuid.NewV7(), Folio: "CEN-20261225-001", Channel: ChannelWeb, Revision: 1,
		Status: Received, Mode: mode, Kitchen: KitchenDraft, Payment: Payment{method, timing}, ItemsTotalCents: 30000, DeliveryFeeCents: new(int64)}
	if mode == Delivery {
		p.DeliveryFeeCents = new(int64(4000))
		p.Delivery = &DeliveryProgress{ID: uuid.NewV7(), Status: DeliveryPending}
	}
	return p
}

// command es la acción con todos sus datos bien puestos.
func command(a Action) Command {
	return Command{Action: a, ActorID: uuid.NewV7(), AuthorizedBy: new(uuid.NewV7()), Promised: &TimeRange{testNow.Add(30 * time.Minute), testNow.Add(40 * time.Minute)},
		Reason: "Un motivo", Now: testNow}
}

// money resume cómo va el dinero de un pedido, para nombrar su estado.
func money(p Progress) string {
	switch {
	case p.RefundCents() > 0:
		return "por devolver"
	case slices.ContainsFunc(p.Payments, func(pay OrderPayment) bool { return pay.Kind == Refund }):
		return "devuelto"
	case p.receivedCents() > 0:
		return "cobrado"
	case p.pendingTransfer() >= 0:
		return "por confirmar"
	default:
		return "sin cobrar"
	}
}

// stateName nombra un estado: orden, cocina, entrega, forma de pago y dinero.
func stateName(p Progress) string {
	return fmt.Sprintf("%s %s %s %s/%s %s", p.Status, p.Kitchen, cmp.Or(string(p.DeliveryStatus()), "-"), p.Payment.Method, p.Payment.Timing, money(p))
}

// walk hace todas las acciones posibles desde un pedido, una y otra vez, hasta que ya no aparece un estado nuevo. Llama a visit una
// vez con cada estado.
func walk(start Progress, visit func(Progress)) {
	seen := map[string]bool{stateName(start): true}
	queue := []Progress{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		visit(p)
		for _, a := range Actions {
			for _, cash := range []bool{false, true} {
				c := command(a)
				c.CashReceived = cash
				if ch, err := p.Apply(c); err == nil && !seen[stateName(ch.After)] {
					seen[stateName(ch.After)] = true
					queue = append(queue, ch.After)
				}
			}
		}
	}
}

// starts son todas las formas en que llega un pedido.
func starts() []Progress {
	var out []Progress
	for _, mode := range Modes {
		for _, pay := range []Payment{{Cash, OnReceipt}, {Transfer, OnReceipt}, {Transfer, Prepay}} {
			out = append(out, newProgress(mode, pay.Method, pay.Timing))
		}
	}
	return out
}

// allowedActions es la máquina de estados escrita a mano, aparte de la tabla `transitions`: por orden, cocina y entrega («-» es para
// recoger), lo que se puede hacer; «!» es que pide autorización. Lo que depende del dinero lo agrega wantActions.
var allowedActions = map[string]string{
	"received draft -":         "confirm reject",
	"received draft pending":   "confirm reject",
	"rejected draft -":         "",
	"rejected draft cancelled": "",

	"open draft -":       "change_promised_time release! cancel", // Retenido por su transferencia.
	"open draft pending": "change_promised_time release! cancel",
	"open pending -":     "change_promised_time start_preparing cancel",
	"open preparing -":   "change_promised_time mark_ready cancel!",
	"open ready -":       "change_promised_time back_to_preparing deliver cancel!",
	"open delivered -":   "cancel!", // Entregado y por cobrar.

	"open pending pending":     "change_promised_time start_preparing request_courier cancel",
	"open pending requested":   "change_promised_time start_preparing cancel",
	"open preparing pending":   "change_promised_time mark_ready request_courier cancel!",
	"open preparing requested": "change_promised_time mark_ready cancel!",
	"open ready pending":       "change_promised_time back_to_preparing request_courier cancel!",
	"open ready requested":     "change_promised_time back_to_preparing send_out cancel!",
	"open ready out":           "change_promised_time deliver fail_delivery",
	"open ready failed":        "change_promised_time request_courier cancel!",
	"open delivered delivered": "cancel!",

	"closed delivered -":            "",
	"closed delivered delivered":    "",
	"cancelled draft -":             "", // Se canceló mientras esperaba su transferencia: nunca pasó a la cocina.
	"cancelled draft cancelled":     "",
	"cancelled cancelled -":         "",
	"cancelled cancelled cancelled": "",
	"cancelled cancelled delivered": "",
}

// wantActions es lo que se espera en un estado: lo de la tabla más lo que toca por el dinero.
func wantActions(t *testing.T, p Progress) []string {
	t.Helper()
	key := fmt.Sprintf("%s %s %s", p.Status, p.Kitchen, cmp.Or(string(p.DeliveryStatus()), "-"))
	row, ok := allowedActions[key]
	if !ok {
		t.Fatalf("se llegó a un estado que no está en la tabla: %s", stateName(p))
	}
	want := strings.Fields(row)
	switch money(p) {
	case "por confirmar":
		want = append(want, "confirm_transfer", "transfer_not_arrived")
		if p.DeliveryStatus() != DeliveryDelivered { // Ya entregado a domicilio, el repartidor no lo puede cobrar.
			want = append(want, "switch_to_cash")
		}
	case "por devolver":
		want = append(want, "confirm_refund!")
	case "sin cobrar":
		if p.Status == Open && p.Payment.Method == Cash && (p.DeliveryStatus() == DeliveryOut || p.Kitchen == KitchenDelivered) {
			want = append(want, "collect_cash")
		}
	}
	unpaid := money(p) == "sin cobrar" || (money(p) == "por confirmar" && p.Payment.Timing == Prepay)
	if i := slices.Index(want, "send_out"); i >= 0 && unpaid {
		want[i] = "send_out!"
	}
	return want
}

// TestEveryStateAllowsExactlyItsActions recorre todos los estados a los que puede llegar un pedido (más de cien, contando cómo se
// paga) y en cada uno intenta las 17 acciones: las de la tabla se hacen y las demás se rechazan sin cambiar nada.
func TestEveryStateAllowsExactlyItsActions(t *testing.T) {
	visited, rows := 0, map[string]bool{}
	for _, start := range starts() {
		walk(start, func(p Progress) {
			visited++
			rows[fmt.Sprintf("%s %s %s", p.Status, p.Kitchen, cmp.Or(string(p.DeliveryStatus()), "-"))] = true
			want := wantActions(t, p)
			var offered []string
			for _, a := range p.Available(func(identity.Permission) bool { return true }) {
				name := string(a.Action)
				if a.Approval != NoApproval {
					name += "!"
				}
				offered = append(offered, name)
			}
			slices.Sort(offered)
			slices.Sort(want)
			if !slices.Equal(offered, want) {
				t.Errorf("%s ofrece %v; se esperaba %v", stateName(p), offered, want)
			}
			for _, a := range Actions {
				allowed := slices.Contains(want, string(a)) || slices.Contains(want, string(a)+"!")
				ch, err := p.Apply(command(a))
				switch {
				case allowed && err != nil:
					t.Errorf("%s: %s falló: %v", stateName(p), a, err)
				case !allowed && err == nil:
					t.Errorf("%s: %s se permitió", stateName(p), a)
				case !allowed && (ch.Events != nil || ch.After.OrderID != uuid.Nil()):
					t.Errorf("%s: %s se rechazó, pero dejó algo", stateName(p), a)
				case !allowed:
					want := ErrInvalidTransition
					if p.Held() && (a == ActionStartPreparing || (a == ActionRequestCourier && p.Mode == Delivery)) {
						want = ErrOrderHeld
					}
					if !errors.Is(err, want) {
						t.Errorf("%s: %s = %v, se esperaba %v", stateName(p), a, err, want)
					}
				}
			}
		})
	}
	for key := range allowedActions {
		if !rows[key] {
			t.Errorf("la tabla tiene «%s», pero ningún pedido llega ahí", key)
		}
	}
	if visited < 100 {
		t.Errorf("solo se recorrieron %d estados", visited)
	}
}

// mainEvent es el evento de cada acción. Entregar tiene dos: el de la orden para recoger y el de la entrega a domicilio.
var mainEvent = map[Action][]events.Type{
	ActionConfirm: {events.OrderConfirmed}, ActionReject: {events.OrderRejected}, ActionChangePromisedTime: {events.OrderPromisedChanged},
	ActionRelease: {events.OrderReleased}, ActionStartPreparing: {events.OrderPreparing}, ActionMarkReady: {events.OrderReady},
	ActionBackToPreparing: {events.OrderReverted}, ActionRequestCourier: {events.DeliveryRequested}, ActionSendOut: {events.DeliveryOut},
	ActionDeliver: {events.OrderDelivered, events.DeliveryDelivered}, ActionFailDelivery: {events.DeliveryFailed}, ActionCancel: {events.OrderCancelled},
	ActionCollectCash: {events.PaymentConfirmed}, ActionConfirmTransfer: {events.PaymentConfirmed}, ActionTransferNotArrived: {events.PaymentNotArrived},
	ActionSwitchToCash: {events.PaymentCancelled}, ActionConfirmRefund: {events.PaymentConfirmed},
}

// TestEveryTransitionLeavesItsEventAndAudit hace cada acción permitida desde cada estado y comprueba lo que nunca puede fallar: deja
// su evento con quién y cuándo, sube la revisión en uno, deja algo en la bitácora y no toca el pedido de antes. Y las reglas del
// dinero: un pedido cerrado está pagado, uno cancelado no tiene cobros por confirmar y lo que se devuelve es lo que se recibió.
func TestEveryTransitionLeavesItsEventAndAudit(t *testing.T) {
	emitted := map[events.Type]bool{events.OrderReceived: true} // La llegada no es una acción del personal.
	for _, start := range starts() {
		walk(start, func(p Progress) {
			for _, a := range Actions {
				for _, cash := range []bool{false, true} {
					c := command(a)
					c.CashReceived = cash
					original := p
					original.Payments = slices.Clone(p.Payments)
					if p.Delivery != nil {
						original.Delivery = new(*p.Delivery)
					}
					ch, err := p.Apply(c)
					if err != nil {
						continue
					}
					name := stateName(p) + " → " + string(a)
					if !reflect.DeepEqual(p, original) || !reflect.DeepEqual(ch.Before, original) {
						t.Errorf("%s cambió el pedido de antes", name)
					}
					if len(ch.Events) == 0 || !slices.Contains(mainEvent[a], ch.Events[0].Type) {
						t.Fatalf("%s: eventos = %+v", name, ch.Events)
					}
					for _, e := range ch.Events {
						emitted[e.Type] = true
						if e.ActorID == nil || *e.ActorID != c.ActorID || *e.BranchID != p.BranchID || !e.OccurredAt.Equal(testNow) || !strings.HasPrefix(string(e.Type), string(e.Aggregate)+".") {
							t.Errorf("%s: el evento %+v", name, e)
						}
					}
					if ch.After.Revision != p.Revision+1 {
						t.Errorf("%s: la revisión pasó de %d a %d", name, p.Revision, ch.After.Revision)
					}
					// Cambiar la hora por la misma hora no cambia nada, y es lo único que puede no cambiar nada.
					if before, after := ch.Differences(); len(before) == 0 && a != ActionChangePromisedTime && a != ActionTransferNotArrived || len(before) != len(after) {
						t.Errorf("%s: la bitácora quedó con %v → %v", name, before, after)
					}
					checkMoney(t, name, ch.After)
				}
			}
		})
	}
	for _, typ := range events.Types {
		if !emitted[typ] {
			t.Errorf("ninguna transición deja %s", typ)
		}
	}
}

// checkMoney revisa las reglas del dinero de un pedido.
func checkMoney(t *testing.T, name string, p Progress) {
	t.Helper()
	var refunds int64
	for _, pay := range p.Payments {
		if (pay.Status == PaymentConfirmed) != (pay.ConfirmedAt != nil && pay.ConfirmedBy != nil) {
			t.Errorf("%s: un pago %s con confirmación %v", name, pay.Status, pay.ConfirmedAt)
		}
		if pay.Kind == Refund {
			refunds += pay.totalCents()
		}
	}
	done := p.Kitchen == KitchenDelivered && p.BalanceCents() == 0
	switch {
	case p.receivedCents() > p.expectedCents():
		t.Errorf("%s: se recibieron %d y tocaban %d", name, p.receivedCents(), p.expectedCents())
	case (p.Status == Closed) != done:
		t.Errorf("%s: quedó %s, entregado y pagado = %v", name, p.Status, done)
	case p.Status == Cancelled && (refunds != p.receivedCents() || p.pendingTransfer() >= 0):
		t.Errorf("%s: cancelado con %d recibidos, %d por devolver y transferencia por confirmar = %v", name, p.receivedCents(), refunds, p.pendingTransfer() >= 0)
	case p.Status != Cancelled && refunds > 0:
		t.Errorf("%s: una devolución sin cancelar", name)
	}
}

// do hace varias acciones seguidas; «cash» al final de una es con el dinero recibido.
func do(t *testing.T, p Progress, steps ...string) Change {
	t.Helper()
	var ch Change
	for _, step := range steps {
		name, cash := strings.CutSuffix(step, "+cash")
		c := command(Action(name))
		c.CashReceived = cash
		var err error
		if ch, err = p.Apply(c); err != nil {
			t.Fatalf("%s desde %s: %v", step, stateName(p), err)
		}
		p = ch.After
	}
	return ch
}

// TestOrdersFromStartToEnd recorre pedidos completos y comprueba, al final de cada uno, lo que ve el cliente, lo que debe, lo que le
// falta al restaurante, lo que hay que devolver y los eventos del último paso.
func TestOrdersFromStartToEnd(t *testing.T) {
	const kitchen = "start_preparing mark_ready "
	cases := []struct {
		name            string
		mode            Mode
		payment         Payment
		steps           string
		sees            TrackingStatus
		due             int64
		balance, refund int64
		events          string
	}{
		{"recoger en efectivo: confirmado", Pickup, Payment{Cash, OnReceipt}, "confirm", TrackConfirmed, 30000, 30000, 0, "order.confirmed"},
		{"recoger en efectivo: en preparación", Pickup, Payment{Cash, OnReceipt}, "confirm start_preparing", TrackPreparing, 30000, 30000, 0, "order.preparing"},
		{"recoger en efectivo: listo", Pickup, Payment{Cash, OnReceipt}, "confirm " + kitchen, TrackReadyForPickup, 30000, 30000, 0, "order.ready"},
		{"recoger en efectivo: entregado y cobrado", Pickup, Payment{Cash, OnReceipt}, "confirm " + kitchen + "deliver+cash", TrackDelivered, 0, 0, 0,
			"order.delivered payment.confirmed order.closed"},
		{"recoger en efectivo: entregado sin cobrar", Pickup, Payment{Cash, OnReceipt}, "confirm " + kitchen + "deliver", TrackDelivered, 30000, 30000, 0, "order.delivered"},
		{"recoger en efectivo: se cobra después", Pickup, Payment{Cash, OnReceipt}, "confirm " + kitchen + "deliver collect_cash", TrackDelivered, 0, 0, 0,
			"payment.confirmed order.closed"},

		// A domicilio y en efectivo, el restaurante recibe $300.00 del repartidor y el cliente paga $340.00 en su puerta.
		{"domicilio en efectivo: confirmado", Delivery, Payment{Cash, OnReceipt}, "confirm", TrackConfirmed, 34000, 30000, 0, "order.confirmed delivery.created"},
		{"domicilio en efectivo: listo", Delivery, Payment{Cash, OnReceipt}, "confirm " + kitchen, TrackReadyAwaitingCourier, 34000, 30000, 0, "order.ready"},
		{"domicilio en efectivo: en camino, ya pagó el repartidor", Delivery, Payment{Cash, OnReceipt}, "confirm " + kitchen + "request_courier send_out+cash",
			TrackOnTheWay, 34000, 0, 0, "delivery.out payment.confirmed"},
		{"domicilio en efectivo: entregado", Delivery, Payment{Cash, OnReceipt}, "confirm " + kitchen + "request_courier send_out+cash deliver", TrackDelivered, 0, 0, 0,
			"delivery.delivered order.closed"},
		{"domicilio en efectivo: entregado y el repartidor debe", Delivery, Payment{Cash, OnReceipt}, "confirm " + kitchen + "request_courier send_out deliver",
			TrackDelivered, 0, 30000, 0, "delivery.delivered"},
		{"domicilio en efectivo: no se entregó y se reintenta sin volver a cobrar", Delivery, Payment{Cash, OnReceipt},
			"confirm " + kitchen + "request_courier send_out+cash fail_delivery request_courier send_out+cash", TrackOnTheWay, 34000, 0, 0, "delivery.out"},
		{"domicilio en efectivo: no se entregó", Delivery, Payment{Cash, OnReceipt}, "confirm " + kitchen + "request_courier send_out+cash fail_delivery",
			TrackReadyAwaitingCourier, 34000, 0, 0, "delivery.failed"},
		{"domicilio en efectivo: se anula y se le devuelve al repartidor", Delivery, Payment{Cash, OnReceipt},
			"confirm " + kitchen + "request_courier send_out+cash fail_delivery cancel", TrackCancelled, 0, 0, 30000,
			"order.cancelled delivery.cancelled payment.refund_registered"},

		// Con transferencia el cliente manda los $340.00 y el restaurante le paga el envío al repartidor.
		{"transferencia por adelantado: espera", Delivery, Payment{Transfer, Prepay}, "confirm", TrackAwaitingTransfer, 34000, 34000, 0,
			"order.confirmed order.held payment.registered delivery.created"},
		{"transferencia por adelantado: aún no llega", Pickup, Payment{Transfer, Prepay}, "confirm transfer_not_arrived", TrackAwaitingTransfer, 30000, 30000, 0,
			"payment.not_arrived"},
		{"transferencia por adelantado: llegó", Delivery, Payment{Transfer, Prepay}, "confirm confirm_transfer", TrackConfirmed, 0, 0, 0, "payment.confirmed order.released"},
		{"transferencia por adelantado: se prepara sin que llegue", Delivery, Payment{Transfer, Prepay}, "confirm release", TrackConfirmed, 34000, 34000, 0, "order.released"},
		{"transferencia por adelantado: cambia a efectivo", Delivery, Payment{Transfer, Prepay}, "confirm switch_to_cash", TrackConfirmed, 34000, 30000, 0,
			"payment.cancelled order.released"},
		{"transferencia por adelantado: no llegó y se cancela", Delivery, Payment{Transfer, Prepay}, "confirm cancel", TrackCancelled, 0, 0, 0,
			"order.cancelled delivery.cancelled payment.cancelled"},
		{"transferencia por adelantado: llegó y se cancela", Delivery, Payment{Transfer, Prepay}, "confirm confirm_transfer cancel", TrackCancelled, 0, 0, 34000,
			"order.cancelled delivery.cancelled payment.refund_registered"},
		{"transferencia por adelantado: se devolvió", Delivery, Payment{Transfer, Prepay}, "confirm confirm_transfer cancel confirm_refund", TrackCancelled, 0, 0, 0,
			"payment.confirmed"},
		{"transferencia al recibir: entregado y falta que llegue", Delivery, Payment{Transfer, OnReceipt}, "confirm " + kitchen + "request_courier send_out deliver",
			TrackDelivered, 34000, 34000, 0, "delivery.delivered"},
		{"transferencia al recibir: llegó después de entregar", Delivery, Payment{Transfer, OnReceipt},
			"confirm " + kitchen + "request_courier send_out deliver confirm_transfer", TrackDelivered, 0, 0, 0, "payment.confirmed order.closed"},
		{"transferencia al recibir: en camino cambia a efectivo y lo cobra el repartidor", Delivery, Payment{Transfer, OnReceipt},
			"confirm " + kitchen + "request_courier send_out switch_to_cash", TrackOnTheWay, 34000, 30000, 0, "payment.cancelled"},
		{"transferencia al recoger: entregado, cambia a efectivo y se cobra en el mostrador", Pickup, Payment{Transfer, OnReceipt},
			"confirm " + kitchen + "deliver switch_to_cash collect_cash", TrackDelivered, 0, 0, 0, "payment.confirmed order.closed"},
		{"rechazado", Delivery, Payment{Transfer, Prepay}, "reject", TrackRejected, 0, 0, 0, "order.rejected"},
	}
	for _, tc := range cases {
		ch := do(t, newProgress(tc.mode, tc.payment.Method, tc.payment.Timing), strings.Fields(tc.steps)...)
		p := ch.After
		var got []string
		for _, e := range ch.Events {
			got = append(got, string(e.Type))
		}
		if p.CustomerStatus() != tc.sees || *p.DueCents() != tc.due || p.BalanceCents() != tc.balance || p.RefundCents() != tc.refund {
			t.Errorf("%s: el cliente ve %s y debe %d; faltan %d y se devuelven %d", tc.name, p.CustomerStatus(), *p.DueCents(), p.BalanceCents(), p.RefundCents())
		}
		if strings.Join(got, " ") != tc.events {
			t.Errorf("%s: eventos %v, se esperaba %s", tc.name, got, tc.events)
		}
	}
}

// TestCustomerSeesTheAccountOnlyWhileTheyCanPay comprueba cuándo se enseña la cuenta para transferir: nunca a quien paga en efectivo,
// a quien ya pagó ni a quien le rechazaron o cancelaron el pedido.
func TestCustomerSeesTheAccountOnlyWhileTheyCanPay(t *testing.T) {
	prepay, onReceipt := Payment{Transfer, Prepay}, Payment{Transfer, OnReceipt}
	for _, tc := range []struct {
		payment Payment
		steps   string
		want    bool
	}{
		{prepay, "", true}, {onReceipt, "", true}, {Payment{Cash, OnReceipt}, "", false},
		{prepay, "confirm", true}, {onReceipt, "confirm", true}, {prepay, "confirm release", true},
		{prepay, "confirm confirm_transfer", false}, {prepay, "confirm switch_to_cash", false},
		{onReceipt, "confirm start_preparing mark_ready deliver", true}, {onReceipt, "confirm start_preparing mark_ready deliver confirm_transfer", false},
		{prepay, "reject", false}, {prepay, "confirm cancel", false},
	} {
		p := newProgress(Pickup, tc.payment.Method, tc.payment.Timing)
		if tc.steps != "" {
			p = do(t, p, strings.Fields(tc.steps)...).After
		}
		tr := Tracking{Progress: p, Account: &TransferAccount{CLABE: testCLABE}}
		if got := tr.TransferAccount() != nil; got != tc.want {
			t.Errorf("%+v después de «%s»: enseña la cuenta = %v, se esperaba %v", tc.payment, tc.steps, got, tc.want)
		}
		if tr.Account = nil; tr.TransferAccount() != nil {
			t.Error("enseñó una cuenta que la sucursal no ha puesto")
		}
	}
}

// TestSensitiveActionsAskForTheRightApproval comprueba qué autorización pide cada acción delicada (CU-024), que sin ella no se hace,
// cuándo se perdona, que la devolución lleva su importe y que una autorización que no hacía falta no se anota.
func TestSensitiveActionsAskForTheRightApproval(t *testing.T) {
	cash, prepay := Payment{Cash, OnReceipt}, Payment{Transfer, Prepay}
	const ready = "confirm start_preparing mark_ready request_courier "
	for _, tc := range []struct {
		name    string
		payment Payment
		steps   string
		action  string
		want    Approval
	}{
		{"preparar sin que llegue la transferencia", prepay, "confirm", "release", ApprovePrepareUnpaid},
		{"mandarlo sin que pague el repartidor", cash, ready, "send_out", ApproveDispatchUnpaid},
		{"el repartidor paga", cash, ready, "send_out+cash", NoApproval},
		{"mandarlo sin que llegue la transferencia", prepay, "confirm release start_preparing mark_ready request_courier", "send_out", ApproveDispatchUnpaid},
		{"decir que hubo efectivo no paga una transferencia", prepay, "confirm release start_preparing mark_ready request_courier", "send_out+cash", ApproveDispatchUnpaid},
		{"transferencia al recibir", Payment{Transfer, OnReceipt}, ready, "send_out", NoApproval},
		{"ya se había cobrado en el primer intento", cash, ready + "send_out+cash fail_delivery request_courier", "send_out", NoApproval},
		{"cancelar antes de preparar", cash, "confirm", "cancel", NoApproval},
		{"cancelar lo que ya se prepara", cash, "confirm start_preparing", "cancel", ApproveCancelPrepared},
		{"anular lo que no se entregó", cash, ready + "send_out+cash fail_delivery", "cancel", ApproveVoidFailedDelivery},
		{"devolver el dinero", prepay, "confirm confirm_transfer cancel", "confirm_refund", ApproveRefund},
	} {
		p := do(t, newProgress(Delivery, tc.payment.Method, tc.payment.Timing), strings.Fields(tc.steps)...).After
		name, received := strings.CutSuffix(tc.action, "+cash")
		c := command(Action(name))
		c.CashReceived = received
		need, err := p.ApprovalFor(c)
		if err != nil || (need == nil) != (tc.want == NoApproval) || (need != nil && need.Approval != tc.want) {
			t.Errorf("%s: pide %+v, %v; se esperaba %q", tc.name, need, err, tc.want)
			continue
		}
		if need != nil && (need.AmountCents != nil) != (tc.want == ApproveRefund) || tc.want == ApproveRefund && *need.AmountCents != 34000 {
			t.Errorf("%s: importe %v", tc.name, need.AmountCents)
		}
		ch, err := p.Apply(c)
		if err != nil || (ch.AuthorizedBy != nil) != (need != nil) {
			t.Errorf("%s: autorizó %v, %v", tc.name, ch.AuthorizedBy, err)
		}
		c.AuthorizedBy = nil
		_, err = p.Apply(c)
		var required *ApprovalRequiredError
		if errors.As(err, &required) != (need != nil) || (required != nil && required.Need.Approval != tc.want) {
			t.Errorf("%s sin autorización: %v", tc.name, err)
		}
	}
}

// TestActionsNeedTheirData comprueba lo que se rechaza por sus datos: una hora que no sirve, un motivo en blanco y un pedido sin costo de
// envío. Este último tampoco se ofrece.
func TestActionsNeedTheirData(t *testing.T) {
	p := newProgress(Delivery, Cash, OnReceipt)
	at := func(minutes int) time.Time { return testNow.Add(time.Duration(minutes) * time.Minute) }
	for name, promised := range map[string]*TimeRange{"sin hora": nil, "termina antes de empezar": {at(20), at(10)}, "ya pasó": {at(-20), at(-10)}, "termina ahora": {at(-10), at(0)},
		"dura más de 3 horas": {at(10), at(10 + 181)}} {
		c := command(ActionConfirm)
		c.Promised = promised
		if _, err := p.Apply(c); !errors.Is(err, ErrBadPromise) {
			t.Errorf("%s: %v", name, err)
		}
	}
	c := command(ActionConfirm)
	c.Promised = &TimeRange{at(-5), at(5)} // Ya empezó, pero todavía no termina.
	if _, err := p.Apply(c); err != nil {
		t.Errorf("una hora que ya empezó: %v", err)
	}
	c.Promised = &TimeRange{at(10), at(10 + 180)}
	if _, err := p.Apply(c); err != nil {
		t.Errorf("una hora de 3 horas justas: %v", err)
	}
	c = command(ActionReject)
	c.Reason = "  "
	if _, err := p.Apply(c); !errors.Is(err, ErrReasonRequired) {
		t.Errorf("un motivo en blanco: %v", err)
	}
	p.DeliveryFeeCents = nil
	if _, err := p.Apply(command(ActionConfirm)); !errors.Is(err, ErrDeliveryFeePending) {
		t.Errorf("sin costo de envío: %v", err)
	}
	if got := p.Available(func(identity.Permission) bool { return true }); len(got) != 1 || got[0].Action != ActionReject {
		t.Errorf("sin costo de envío se ofrece %+v", got)
	}
	if p.DueCents() != nil {
		t.Errorf("sin costo de envío, el cliente debe %d", *p.DueCents())
	}
	if _, err := p.Apply(command("bailar")); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("una acción que no existe: %v", err)
	}
}

// TestAFreeOrderDoesNotWaitForATransfer: un pedido de $0.00 no tiene nada que transferir, así que no se retiene ni deja un pago.
func TestAFreeOrderDoesNotWaitForATransfer(t *testing.T) {
	p := newProgress(Pickup, Transfer, Prepay)
	p.ItemsTotalCents = 0
	if p = do(t, p, "confirm").After; p.Held() || len(p.Payments) != 0 || p.Kitchen != KitchenPending {
		t.Errorf("quedó %+v", p)
	}
	if p = do(t, p, "start_preparing", "mark_ready", "deliver").After; p.Status != Closed {
		t.Errorf("entregado y sin nada que cobrar quedó %s", p.Status)
	}
}

// TestEveryActionHasAPermission comprueba que cada acción pide un permiso que existe y que cada persona ve solo lo que puede hacer.
func TestEveryActionHasAPermission(t *testing.T) {
	for _, a := range Actions {
		if !slices.Contains(identity.AllPermissions, PermissionFor(a)) {
			t.Errorf("%s pide %q", a, PermissionFor(a))
		}
	}
	p := do(t, newProgress(Pickup, Transfer, Prepay), "confirm").After
	var got []string
	for _, a := range p.Available(func(perm identity.Permission) bool { return perm == identity.PermConfirmTransfers }) {
		got = append(got, string(a.Action))
	}
	if strings.Join(got, " ") != "confirm_transfer transfer_not_arrived switch_to_cash" {
		t.Errorf("quien solo confirma transferencias ve %v", got)
	}
}

// TestStepsShowWhereTheOrderIsNow comprueba las horas de cada paso: al regresar a preparación ya no hay hora de listo, y si no se pudo
// entregar, tampoco de salida.
func TestStepsShowWhereTheOrderIsNow(t *testing.T) {
	p := do(t, newProgress(Delivery, Cash, OnReceipt), "confirm", "start_preparing", "mark_ready", "back_to_preparing").After
	if s := p.Steps; s.ConfirmedAt == nil || s.PreparingAt == nil || s.ReadyAt != nil {
		t.Errorf("de regreso a preparación: %+v", s)
	}
	p = do(t, p, "mark_ready", "request_courier", "send_out+cash", "fail_delivery").After
	if s := p.Steps; s.ReadyAt == nil || s.OutAt != nil || p.Delivery.FailureReason == nil {
		t.Errorf("no se pudo entregar: %+v, %+v", s, p.Delivery)
	}
	if p = do(t, p, "request_courier").After; p.Delivery.Attempts != 2 {
		t.Errorf("intentos = %d", p.Delivery.Attempts)
	}
}

// TestSuggestedTime comprueba la hora que se propone: la que eligió el cliente o ahora más la preparación, a los 5 minutos siguientes.
func TestSuggestedTime(t *testing.T) {
	at := func(hour, minute, second int) time.Time {
		return time.Date(2026, 12, 25, hour, minute, second, 0, time.UTC)
	}
	for _, tc := range []struct {
		name      string
		scheduled *time.Time
		prep      int
		now, want time.Time
	}{
		{"lo antes posible", nil, 30, at(20, 2, 10), at(20, 35, 0)},
		{"ya es múltiplo de 5", nil, 30, at(20, 0, 0), at(20, 30, 0)},
		{"sin tiempo de preparación", nil, 0, at(20, 0, 1), at(20, 5, 0)},
		{"la que eligió", new(at(21, 30, 0)), 30, at(20, 2, 0), at(21, 30, 0)},
		{"la que eligió ya pasó", new(at(19, 0, 0)), 30, at(20, 0, 0), at(20, 30, 0)},
	} {
		if got := SuggestedTime(tc.scheduled, tc.prep, tc.now); !got.From.Equal(tc.want) || got.To.Sub(got.From) != 10*time.Minute {
			t.Errorf("%s: %v, se esperaba %v", tc.name, got, tc.want)
		}
	}
}
