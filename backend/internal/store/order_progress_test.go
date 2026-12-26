package store_test

import (
	"encoding/json" // El antes y el después de la bitácora.
	"errors"        // errors.Is y errors.As.
	"path/filepath" // La ruta del catálogo.
	"reflect"       // Comparar un pedido completo.
	"strings"       // Un motivo demasiado largo.
	"sync"          // Personas a la vez.
	"testing"       // Pruebas de Go.
	"time"          // Instantes.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/delivery"
	"github.com/bayalad7/umami/backend/internal/identity"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// orderWorld es una empresa con el menú de la taquería de ejemplo, alguien que atiende, su sesión y un administrador.
type orderWorld struct {
	tenant
	db           *storetest.DB
	report       store.ImportReport
	taker, admin uuid.UUID
	session      uuid.UUID
	now          time.Time
}

// newOrderWorld la crea.
func newOrderWorld(t *testing.T, db *storetest.DB, name string) *orderWorld {
	t.Helper()
	f, err := catalogfile.Read(filepath.Join("..", "..", "..", "contracts", "examples", "pricing", "taqueria", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	report, err := db.Store.ImportCatalog(t.Context(), f, store.ImportOptions{CompanyName: name, Timezone: "America/Mexico_City", BusinessDayStartsAt: 5 * time.Hour,
		Branches: []store.ImportBranch{{Key: "centro", Name: "Centro", FolioPrefix: "CEN"}, {Key: "norte", Name: "Norte", FolioPrefix: "NOR"}}})
	if err != nil {
		t.Fatal(err)
	}
	w := &orderWorld{db: db, report: report, now: time.Date(2026, 12, 25, 20, 0, 0, 0, time.UTC), session: uuid.NewV7()}
	w.company.ID, w.branch.ID = report.CompanyID, report.Branches["centro"]
	w.taker = addStaff(t, db.Store, w.tenant, "Mario", "", true, identity.RoleWaiter).userID
	w.admin = addStaff(t, db.Store, w.tenant, "Jefa", "", false, identity.RoleAdmin).userID
	if _, err := db.Admin.Exec(t.Context(), `INSERT INTO sessions (id, token_hash, kind, user_id, company_id, created_at, last_used_at, idle_timeout, expires_at)
		VALUES ($1, $2, 'password', $3, $4, $5, $5, '1 day', $5::timestamptz + interval '1 day')`, w.session, auth.HashToken(w.session.String()), w.taker, w.company.ID, w.now); err != nil {
		t.Fatal(err)
	}
	return w
}

// place crea un pedido de un refresco ($35.00), con $40.00 de envío si es a domicilio, y devuelve su id.
func (w *orderWorld) place(t *testing.T, mode ordering.Mode, method ordering.PaymentMethod, timing ordering.PaymentTiming) uuid.UUID {
	t.Helper()
	ctx := t.Context()
	day := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	menu, err := w.db.Store.LoadMenuOn(ctx, w.company.ID, w.branch.ID, day)
	if err != nil {
		t.Fatal(err)
	}
	line, err := menu.QuoteLine(catalog.QuoteRequest{ProductID: w.report.Keys.ID(catalogfile.ProductKey("refresco")), BranchID: w.branch.ID, Quantity: 1})
	if err != nil {
		t.Fatal(err)
	}
	key := uuid.NewV7().String()
	o := ordering.NewOrder{PlaceRequest: ordering.PlaceRequest{Key: key, Hash: "huella", TrackingHash: auth.HashToken(key), Mode: mode, CustomerName: "Cliente de prueba",
		Phone: ordering.Phone{Text: "312 000 0000", Key: "3120000000"}, Payment: ordering.Payment{Method: method, Timing: timing}, Notes: new("Sin prisa"),
		Items: []ordering.PlaceItem{{}}}, CompanyID: w.company.ID, BranchID: w.branch.ID, Currency: "MXN", BusinessDate: day, DeliveryDate: day,
		Lines: []catalog.Line{line}, ItemsTotalCents: line.LineTotalCents, DeliveryFeeCents: new(int64), CreatedAt: w.now}
	if mode == ordering.Delivery {
		o.DeliveryFeeCents = new(int64(4000))
		o.Address = &ordering.Address{Text: "Calle Inventada 123", References: new("Portón verde"), Location: &delivery.Point{Lat: 19.25, Lng: -103.75}}
		o.Delivery = &delivery.Quote{DistanceM: 2500, ChargedKm: 3, Rate: delivery.Normal}
	}
	if _, err := w.db.Store.CreateOnlineOrder(ctx, o); err != nil {
		t.Fatal(err)
	}
	var id uuid.UUID
	if err := w.db.Admin.QueryRow(ctx, "SELECT id FROM orders WHERE idempotency_key = $1", key).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// command es una acción de quien atiende, con sus datos bien puestos.
func (w *orderWorld) command(order uuid.UUID, a ordering.Action) ordering.OrderCommand {
	return ordering.OrderCommand{CompanyID: w.company.ID, BranchID: w.branch.ID, OrderID: order, SessionID: w.session, RequestID: "req-1",
		Command: ordering.Command{Action: a, ActorID: w.taker, Now: w.now, Reason: "Un motivo", CashReceived: true,
			Promised: &ordering.TimeRange{From: w.now.Add(30 * time.Minute), To: w.now.Add(40 * time.Minute)}}}
}

// approve da una autorización de la jefa sobre un pedido y devuelve su token.
func (w *orderWorld) approve(t *testing.T, order uuid.UUID, need ordering.NeededApproval) string {
	t.Helper()
	token, hash := auth.NewToken(auth.PrefixApproval)
	if _, err := w.db.Store.CreateGrantedApproval(t.Context(), auth.NewApproval{CompanyID: w.company.ID, BranchID: w.branch.ID, Action: auth.ApprovalAction(need.Approval),
		Subject: &auth.ApprovalSubject{Type: "order", ID: order}, AmountCents: need.AmountCents, RequestedBy: w.taker, DecidedBy: w.admin, SessionID: w.session,
		TokenHash: hash, TokenExpiresAt: w.now.Add(2 * time.Minute), Now: w.now}); err != nil {
		t.Fatalf("autorizar %s: %v", need.Approval, err)
	}
	return token
}

// do hace una acción, con la autorización de la jefa si la pide.
func (w *orderWorld) do(t *testing.T, order uuid.UUID, a ordering.Action, change ...func(*ordering.OrderCommand)) ordering.Progress {
	t.Helper()
	w.now = w.now.Add(time.Minute) // Cada acción a su hora: si dos columnas se cruzaran, se notaría.
	c := w.command(order, a)
	for _, f := range change {
		f(&c)
	}
	p, err := w.db.Store.ApplyToOrder(t.Context(), c)
	var required *ordering.ApprovalRequiredError
	if errors.As(err, &required) {
		c.ApprovalToken = w.approve(t, order, required.Need)
		p, err = w.db.Store.ApplyToOrder(t.Context(), c)
	}
	if err != nil {
		t.Fatalf("%s: %v", a, err)
	}
	return p
}

// count cuenta filas como administrador, sin RLS.
func (w *orderWorld) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := w.db.Admin.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestWhatIsSavedIsWhatWasDecided lleva pedidos por todas las acciones y, después de cada una, lee el pedido de la base: tiene que ser
// idéntico al que devolvió la acción, columna por columna. También que cada acción deja una fila en la bitácora y sus eventos.
func TestWhatIsSavedIsWhatWasDecided(t *testing.T) {
	w := newOrderWorld(t, storetest.New(t), "Taquería A")
	unpaid := func(c *ordering.OrderCommand) { c.CashReceived = false }
	type step struct {
		action ordering.Action
		change func(*ordering.OrderCommand)
	}
	steps := func(actions ...ordering.Action) (out []step) {
		for _, a := range actions {
			out = append(out, step{action: a, change: func(*ordering.OrderCommand) {}})
		}
		return out
	}
	prepared := []ordering.Action{ordering.ActionConfirm, ordering.ActionStartPreparing, ordering.ActionMarkReady}
	done := map[ordering.Action]bool{}
	for _, tc := range []struct {
		mode   ordering.Mode
		method ordering.PaymentMethod
		timing ordering.PaymentTiming
		steps  []step
		want   ordering.Status
	}{
		{ordering.Pickup, ordering.Cash, ordering.OnReceipt, steps(ordering.ActionReject), ordering.Rejected},
		{ordering.Delivery, ordering.Cash, ordering.OnReceipt, steps(ordering.ActionReject), ordering.Rejected}, // Su entrega también se guarda cancelada.
		{ordering.Pickup, ordering.Cash, ordering.OnReceipt, append(steps(append(prepared, ordering.ActionBackToPreparing, ordering.ActionMarkReady)...),
			step{ordering.ActionDeliver, unpaid}, step{ordering.ActionCollectCash, unpaid}), ordering.Closed},
		{ordering.Delivery, ordering.Cash, ordering.OnReceipt, steps(append(prepared, ordering.ActionChangePromisedTime, ordering.ActionRequestCourier, ordering.ActionSendOut,
			ordering.ActionFailDelivery, ordering.ActionRequestCourier, ordering.ActionSendOut, ordering.ActionDeliver)...), ordering.Closed},
		{ordering.Delivery, ordering.Cash, ordering.OnReceipt, append(steps(append(prepared, ordering.ActionRequestCourier)...), step{ordering.ActionSendOut, unpaid},
			step{ordering.ActionFailDelivery, unpaid}, step{ordering.ActionCancel, unpaid}), ordering.Cancelled},
		{ordering.Delivery, ordering.Transfer, ordering.Prepay, steps(ordering.ActionConfirm, ordering.ActionTransferNotArrived, ordering.ActionConfirmTransfer,
			ordering.ActionStartPreparing, ordering.ActionCancel, ordering.ActionConfirmRefund), ordering.Cancelled},
		{ordering.Pickup, ordering.Transfer, ordering.Prepay, steps(ordering.ActionConfirm, ordering.ActionRelease, ordering.ActionSwitchToCash, ordering.ActionStartPreparing,
			ordering.ActionMarkReady, ordering.ActionDeliver), ordering.Closed},
		{ordering.Pickup, ordering.Transfer, ordering.Prepay, steps(ordering.ActionConfirm, ordering.ActionCancel), ordering.Cancelled},
	} {
		order := w.place(t, tc.mode, tc.method, tc.timing)
		var last ordering.Progress
		for i, s := range tc.steps {
			done[s.action] = true
			last = w.do(t, order, s.action, s.change)
			saved, err := w.db.Store.FindOrder(t.Context(), w.company.ID, w.branch.ID, order)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(saved.Progress, last) {
				t.Errorf("%s %s: después de %s se guardó\n%+v\ny se decidió\n%+v", tc.mode, tc.method, s.action, saved.Progress, last)
			}
			if n := w.count(t, "SELECT count(*) FROM audit_log WHERE company_id = $1 AND reason IS NOT DISTINCT FROM 'Un motivo' AND request_id = 'req-1' AND actor_id = $2", w.company.ID, w.taker); n == 0 {
				t.Error("la bitácora no tiene quién, por qué ni la petición")
			}
			if last.Revision != i+2 {
				t.Errorf("la revisión quedó en %d después de %d acciones", last.Revision, i+1)
			}
		}
		if last.Status != tc.want {
			t.Errorf("%s %s terminó %s, se esperaba %s", tc.mode, tc.method, last.Status, tc.want)
		}
	}
	for _, a := range ordering.Actions {
		if !done[a] {
			t.Errorf("ninguna de estas historias hace %s", a)
		}
	}
	// Una fila de bitácora por acción, es decir, por cada vez que subió una versión.
	if entries, changes := w.count(t, "SELECT count(*) FROM audit_log"), w.count(t, "SELECT sum(version - 1) FROM orders"); entries != changes {
		t.Errorf("hay %d filas en la bitácora y %d cambios", entries, changes)
	}
	stored, err := w.db.Store.EventsAfter(t.Context(), w.company.ID, 0, 1000)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range stored {
		var data struct {
			OrderID uuid.UUID `json:"order_id"`
		}
		// El seguimiento del cliente se entera por order_id: tiene que venir en todos.
		if err := json.Unmarshal(e.Data, &data); err != nil || data.OrderID == uuid.Nil() {
			t.Errorf("%s no dice de qué pedido es: %s", e.Type, e.Data)
		}
		if strings.Contains(string(e.Data), "Cliente de prueba") || strings.Contains(string(e.Data), "312 000 0000") || strings.Contains(string(e.Data), "Inventada") {
			t.Errorf("%s trae datos del cliente: %s", e.Type, e.Data)
		}
	}
}

// TestAuditSaysWhatChangedAndWhoAuthorized lee una fila de la bitácora: trae solo lo que cambió, el motivo, la autorización y quién la
// dio; y la API no puede cambiarla ni borrarla.
func TestAuditSaysWhatChangedAndWhoAuthorized(t *testing.T) {
	w := newOrderWorld(t, storetest.New(t), "Taquería A")
	order := w.place(t, ordering.Pickup, ordering.Transfer, ordering.OnReceipt)
	w.do(t, order, ordering.ActionConfirm)
	w.do(t, order, ordering.ActionStartPreparing)
	w.do(t, order, ordering.ActionConfirmTransfer)
	w.do(t, order, ordering.ActionCancel)
	var before, after string
	var reason, entity string
	var authorizedBy, approval uuid.UUID
	if err := w.db.Admin.QueryRow(t.Context(), `SELECT before::text, after::text, reason, entity_type, authorized_by, approval_id FROM audit_log
		WHERE action = 'order.cancelled' AND entity_id = $1`, order).Scan(&before, &after, &reason, &entity, &authorizedBy, &approval); err != nil {
		t.Fatal(err)
	}
	if before != `{"status": "open", "refund_cents": 0, "kitchen_status": "preparing"}` ||
		after != `{"status": "cancelled", "refund_cents": 3500, "kitchen_status": "cancelled"}` {
		t.Errorf("la bitácora dice %s → %s", before, after)
	}
	if reason != "Un motivo" || entity != "order" || authorizedBy != w.admin {
		t.Errorf("motivo %q, sobre %s, autorizó %s", reason, entity, authorizedBy)
	}
	if n := w.count(t, "SELECT count(*) FROM approvals WHERE id = $1 AND status = 'used'", approval); n != 1 {
		t.Error("la autorización no quedó usada")
	}
	for _, sql := range []string{"UPDATE audit_log SET reason = 'otro'", "DELETE FROM audit_log", "DELETE FROM payments"} {
		if _, err := execAs(t, w.db, w.company.ID, sql); sqlState(err) != codeInsufficientPrivilege {
			t.Errorf("%s: %v", sql, err)
		}
	}
}

// TestOnlyOneOfManyPeopleConfirms pone a varias personas a confirmar y a rechazar el mismo pedido a la vez (CU-004): una lo logra y las
// demás reciben que ya no se puede. Queda un solo cambio, una fila en la bitácora y un solo pago.
func TestOnlyOneOfManyPeopleConfirms(t *testing.T) {
	w := newOrderWorld(t, storetest.New(t), "Taquería A")
	order := w.place(t, ordering.Pickup, ordering.Transfer, ordering.OnReceipt)
	const people = 12
	results := make([]error, people)
	var wg sync.WaitGroup
	for i := range people {
		action := ordering.ActionConfirm
		if i%3 == 0 {
			action = ordering.ActionReject
		}
		wg.Go(func() { _, results[i] = w.db.Store.ApplyToOrder(t.Context(), w.command(order, action)) })
	}
	wg.Wait()
	won := 0
	for _, err := range results {
		if err == nil {
			won++
		} else if !errors.Is(err, ordering.ErrInvalidTransition) {
			t.Errorf("quien llegó tarde recibió %v", err)
		}
	}
	if won != 1 {
		t.Errorf("lo lograron %d", won)
	}
	if v, a := w.count(t, "SELECT version FROM orders"), w.count(t, "SELECT count(*) FROM audit_log"); v != 2 || a != 1 {
		t.Errorf("versión %d y %d filas en la bitácora", v, a)
	}
	if p, r := w.count(t, "SELECT count(*) FROM payments"), w.count(t, "SELECT count(*) FROM orders WHERE status = 'rejected'"); p+r != 1 {
		t.Errorf("%d pagos y %d rechazados", p, r)
	}
}

// TestAnApprovalIsNotLostIfTheActionFails comprueba P-074: el token se gasta en la misma transacción que la acción. Si algo falla al
// guardar, sigue sirviendo; si sale bien, no sirve otra vez. Uno de otro pedido no sirve.
func TestAnApprovalIsNotLostIfTheActionFails(t *testing.T) {
	w := newOrderWorld(t, storetest.New(t), "Taquería A")
	ctx := t.Context()
	var orders [2]uuid.UUID
	for i := range orders {
		orders[i] = w.place(t, ordering.Pickup, ordering.Cash, ordering.OnReceipt)
		w.do(t, orders[i], ordering.ActionConfirm)
		w.do(t, orders[i], ordering.ActionStartPreparing)
	}
	c := w.command(orders[0], ordering.ActionCancel)
	c.ApprovalToken = w.approve(t, orders[0], ordering.NeededApproval{Approval: ordering.ApproveCancelPrepared})
	granted := func() int { return w.count(t, "SELECT count(*) FROM approvals WHERE status = 'granted'") }

	tooLong := c
	tooLong.Reason = strings.Repeat("x", 201) // httpapi no lo deja pasar; aquí hace fallar la escritura, ya con el token usado.
	if _, err := w.db.Store.ApplyToOrder(ctx, tooLong); sqlState(err) != codeCheckViolation || granted() != 1 {
		t.Errorf("la acción falló con %v y quedan %d autorizaciones", err, granted())
	}
	other := c
	other.OrderID = orders[1]
	if _, err := w.db.Store.ApplyToOrder(ctx, other); !errors.Is(err, auth.ErrApprovalInvalid) || granted() != 1 {
		t.Errorf("con la autorización de otro pedido: %v", err)
	}
	broken := c
	broken.ApprovalToken = "uma_x"
	if _, err := w.db.Store.ApplyToOrder(ctx, broken); !errors.Is(err, auth.ErrApprovalInvalid) {
		t.Errorf("con un token roto: %v", err)
	}
	if p, err := w.db.Store.ApplyToOrder(ctx, c); err != nil || p.Status != ordering.Cancelled || granted() != 0 {
		t.Errorf("con la autorización buena: %s, %v, quedan %d", p.Status, err, granted())
	}

	// Un token que no hacía falta no se gasta.
	ready := w.command(orders[1], ordering.ActionMarkReady)
	ready.ApprovalToken = w.approve(t, orders[1], ordering.NeededApproval{Approval: ordering.ApproveCancelPrepared})
	if _, err := w.db.Store.ApplyToOrder(ctx, ready); err != nil || granted() != 1 {
		t.Errorf("marcar listo con un token de más: %v, quedan %d", err, granted())
	}
}

// TestOrderActionsAreSeparatedByCompany comprueba la separación (ADR-0011) en cada consulta nueva: la empresa B, con los ids de A, no
// lee ni cambia su pedido, sus pagos ni su bitácora; tampoco desde otra sucursal de la misma empresa.
func TestOrderActionsAreSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a, b := newOrderWorld(t, db, "Taquería A"), newOrderWorld(t, db, "Taquería B")
	order := a.place(t, ordering.Delivery, ordering.Transfer, ordering.OnReceipt)
	saved := a.do(t, order, ordering.ActionConfirm)

	for name, c := range map[string]struct{ company, branch uuid.UUID }{
		"B en la sucursal de A":  {b.company.ID, a.branch.ID},
		"B en su sucursal":       {b.company.ID, b.branch.ID},
		"A desde otra sucursal":  {a.company.ID, a.report.Branches["norte"]},
		"A en la sucursal de B":  {a.company.ID, b.branch.ID},
		"una empresa que no hay": {uuid.NewV7(), a.branch.ID},
	} {
		cmd := a.command(order, ordering.ActionStartPreparing)
		cmd.CompanyID, cmd.BranchID = c.company, c.branch
		if _, err := db.Store.ApplyToOrder(ctx, cmd); !errors.Is(err, ordering.ErrOrderNotFound) {
			t.Errorf("%s: la acción dio %v", name, err)
		}
		if _, err := db.Store.FindOrder(ctx, c.company, c.branch, order); !errors.Is(err, ordering.ErrOrderNotFound) {
			t.Errorf("%s: leyó el pedido (%v)", name, err)
		}
		for _, day := range []*time.Time{nil, new(time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC))} {
			if list, _, err := db.Store.ListOrders(ctx, c.company, c.branch, ordering.OrderPage{DeliveryDate: day, Limit: 10}); err != nil || len(list) != 0 {
				t.Errorf("%s: la lista trae %d pedidos (%v)", name, len(list), err)
			}
		}
	}

	// Las consultas sueltas, con los ids de A y declarando B: ni como si fueran de B ni como de A.
	p := saved.Payments[0]
	for _, company := range []uuid.UUID{a.company.ID, b.company.ID} {
		if err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
			ids := []uuid.UUID{order}
			if rows, err := q.ListOrderProgress(ctx, sqlcgen.ListOrderProgressParams{CompanyID: company, BranchID: a.branch.ID, OrderIds: ids}); err != nil || len(rows) != 0 {
				t.Errorf("ListOrderProgress: %d filas, %v", len(rows), err)
			}
			if rows, err := q.ListOrderPayments(ctx, sqlcgen.ListOrderPaymentsParams{CompanyID: company, BranchID: a.branch.ID, OrderIds: ids}); err != nil || len(rows) != 0 {
				t.Errorf("ListOrderPayments: %d filas, %v", len(rows), err)
			}
			if rows, err := q.ListStaffOrders(ctx, sqlcgen.ListStaffOrdersParams{CompanyID: company, BranchID: a.branch.ID, OrderIds: ids}); err != nil || len(rows) != 0 {
				t.Errorf("ListStaffOrders: %d filas, %v", len(rows), err)
			}
			if rows, err := q.ListUserNames(ctx, []uuid.UUID{a.taker}); err != nil || len(rows) != 0 {
				t.Errorf("ListUserNames: %d filas, %v", len(rows), err)
			}
			if n, err := q.SaveOrderProgress(ctx, sqlcgen.SaveOrderProgressParams{CompanyID: company, BranchID: a.branch.ID, ID: order, Version: 2, Status: "closed",
				PaymentMethod: text("cash"), PaymentTiming: text("on_receipt")}); err != nil || n != 0 {
				t.Errorf("SaveOrderProgress: %d filas, %v", n, err)
			}
			if err := q.SaveOrderItemsProgress(ctx, sqlcgen.SaveOrderItemsProgressParams{CompanyID: company, BranchID: a.branch.ID, OrderID: order, Status: "cancelled"}); err != nil {
				t.Error(err)
			}
			if err := q.SaveDeliveryProgress(ctx, sqlcgen.SaveDeliveryProgressParams{CompanyID: company, BranchID: a.branch.ID, ID: saved.Delivery.ID, Status: "cancelled"}); err != nil {
				t.Error(err)
			}
			if err := q.SavePayment(ctx, sqlcgen.SavePaymentParams{CompanyID: company, BranchID: a.branch.ID, ID: p.ID, Status: "cancelled"}); err != nil {
				t.Error(err)
			}
			return q.AddPayment(ctx, sqlcgen.AddPaymentParams{CompanyID: company, BranchID: a.branch.ID, OrderID: order, ID: uuid.NewV7(), Kind: "sale", Method: "cash",
				Status: "pending", AmountCents: 100, ReceivedFrom: "customer"})
		}); err != nil {
			t.Fatal(err)
		}
	}
	err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		return q.AddAuditEntry(ctx, sqlcgen.AddAuditEntryParams{CompanyID: a.company.ID, Action: "order.closed", EntityType: "order", EntityID: order,
			Before: []byte("{}"), After: []byte("{}")})
	})
	if sqlState(err) != codeInsufficientPrivilege {
		t.Errorf("B escribió en la bitácora de A: %v", err)
	}
	if got, err := db.Store.FindOrder(ctx, a.company.ID, a.branch.ID, order); err != nil || !reflect.DeepEqual(got.Progress, saved) {
		t.Errorf("el pedido de A cambió: %+v, %v", got.Progress, err)
	}
}

// TestStaffListsLiveOrdersAndDays comprueba la lista del panel: sin día, los que siguen vivos; con día, todos los de ese día; del más
// nuevo al más viejo, por páginas; y que cada pedido trae lo suyo (cliente, domicilio, artículos, nombres).
func TestStaffListsLiveOrdersAndDays(t *testing.T) {
	w := newOrderWorld(t, storetest.New(t), "Taquería A")
	ctx := t.Context()
	var ids []uuid.UUID
	for range 4 {
		ids = append(ids, w.place(t, ordering.Pickup, ordering.Cash, ordering.OnReceipt))
	}
	home := w.place(t, ordering.Delivery, ordering.Transfer, ordering.Prepay)
	w.do(t, ids[1], ordering.ActionReject)
	w.do(t, home, ordering.ActionConfirm)
	w.do(t, home, ordering.ActionConfirmTransfer)

	list := func(page ordering.OrderPage) (got []uuid.UUID, more bool) {
		t.Helper()
		orders, more, err := w.db.Store.ListOrders(ctx, w.company.ID, w.branch.ID, page)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range orders {
			got = append(got, o.OrderID)
		}
		return got, more
	}
	today, tomorrow := new(time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)), new(time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC))
	for name, tc := range map[string]struct {
		page ordering.OrderPage
		want []uuid.UUID
		more bool
	}{
		"vivos":                  {ordering.OrderPage{Limit: 10}, []uuid.UUID{home, ids[3], ids[2], ids[0]}, false},
		"vivos, justo la página": {ordering.OrderPage{Limit: 4}, []uuid.UUID{home, ids[3], ids[2], ids[0]}, false},
		"vivos, primera página":  {ordering.OrderPage{Limit: 2}, []uuid.UUID{home, ids[3]}, true},
		"vivos, segunda página":  {ordering.OrderPage{Limit: 2, Before: &ids[3]}, []uuid.UUID{ids[2], ids[0]}, false},
		"de hoy":                 {ordering.OrderPage{DeliveryDate: today, Limit: 10}, []uuid.UUID{home, ids[3], ids[2], ids[1], ids[0]}, false},
		"de hoy, después de uno": {ordering.OrderPage{DeliveryDate: today, Limit: 1, Before: &ids[2]}, []uuid.UUID{ids[1]}, true},
		"de mañana":              {ordering.OrderPage{DeliveryDate: tomorrow, Limit: 10}, nil, false},
	} {
		if got, more := list(tc.page); !reflect.DeepEqual(got, tc.want) || more != tc.more {
			t.Errorf("%s: %v, hay más = %v; se esperaba %v, %v", name, got, more, tc.want, tc.more)
		}
	}

	o, err := w.db.Store.FindOrder(ctx, w.company.ID, w.branch.ID, home)
	if err != nil {
		t.Fatal(err)
	}
	if o.CustomerName != "Cliente de prueba" || o.CustomerPhone != "312 000 0000" || *o.Notes != "Sin prisa" || o.TotalCents != 7500 || len(o.Items) != 1 ||
		o.PrepMinutes != ordering.DefaultSettings().PrepMinutes || o.Names[*o.TakenBy] != "Mario" || o.Names[*o.Payments[0].ConfirmedBy] != "Mario" {
		t.Errorf("el pedido completo = %+v", o)
	}
	if d := o.Address; d == nil || d.Text != "Calle Inventada 123" || *d.References != "Portón verde" || d.Location.Lat != 19.25 || d.Location.Lng != -103.75 ||
		*d.DistanceM != 2500 || *d.ChargedKm != 3 || *d.Rate != delivery.Normal {
		t.Errorf("a dónde va = %+v", d)
	}
}

// TestEveryOrderApprovalIsKnown comprueba que las autorizaciones que pide un pedido existen en auth y caben en la tabla: ordering no
// importa auth, así que nadie más lo revisa.
func TestEveryOrderApprovalIsKnown(t *testing.T) {
	w := newOrderWorld(t, storetest.New(t), "Taquería A")
	order := w.place(t, ordering.Pickup, ordering.Cash, ordering.OnReceipt)
	for _, a := range auth.ApprovalActions {
		w.approve(t, order, ordering.NeededApproval{Approval: ordering.Approval(a)}) // Falla si el CHECK no la acepta.
	}
	for _, a := range []ordering.Approval{ordering.ApprovePrepareUnpaid, ordering.ApproveDispatchUnpaid, ordering.ApproveCancelPrepared, ordering.ApproveVoidFailedDelivery, ordering.ApproveRefund} {
		found := false
		for _, known := range auth.ApprovalActions {
			found = found || string(known) == string(a)
		}
		if !found {
			t.Errorf("auth no conoce la autorización %s", a)
		}
	}
}
