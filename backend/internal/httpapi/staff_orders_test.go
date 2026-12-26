package httpapi

import (
	"bytes"           // Quitar la fecha de los folios.
	"context"         // El límite de espera del WebSocket.
	"encoding/base64" // Fijar el cursor de una página.
	"encoding/json"   // Leer respuestas y eventos.
	"fmt"             // Armar cuerpos.
	"net/http"        // Métodos y códigos.
	"net/http/httptest"
	"os"            // Los eventos guardados.
	"path/filepath" // Su ruta.
	"reflect"       // Comparar lo que responde una acción con lo que después se lee.
	"slices"        // Buscar.
	"strings"       // Rutas y textos.
	"testing"       // Pruebas de Go.
	"time"          // Horas.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/ordering"
)

// bossPIN es el PIN de la jefa, la administradora que autoriza.
const bossPIN = "7391"

// staffOrdersEnv son los pedidos en línea con personal que los atiende: una jefa que autoriza y quien se necesite (hire).
type staffOrdersEnv struct {
	*orderEnv
	boss uuid.UUID
}

func newStaffOrdersEnv(t *testing.T) *staffOrdersEnv {
	t.Helper()
	e := &staffOrdersEnv{orderEnv: newOrderEnv(t)}
	e.boss = e.addPerson(t, "Jefa", "ADM", false, bossPIN)
	return e
}

// addPerson da de alta a alguien en Centro, con PIN temporal.
func (e *staffOrdersEnv) addPerson(t *testing.T, name, role string, takesOrders bool, pin string) uuid.UUID {
	t.Helper()
	rec := e.call(http.MethodPost, e.centro+"/staff", fmt.Sprintf(`{"name":%q,"roles":[%q],"can_take_orders":%t,"pin":%q}`, name, role, takesOrders, pin), withCookie(e.owner)...)
	if rec.Code != http.StatusCreated {
		t.Fatalf("dar de alta a %s: %d %s", name, rec.Code, rec.Body)
	}
	return decode[staffMemberJSON](t, rec.Body.Bytes()).UserID
}

// hire da de alta a alguien y abre su sesión en una tablet, con su PIN ya cambiado. Cada quien lleva la suya: en una tablet solo hay una
// persona a la vez, y al entrar otra se cierra la sesión de la anterior.
func (e *staffOrdersEnv) hire(t *testing.T, name, role string, takesOrders bool) *http.Cookie {
	t.Helper()
	id := e.addPerson(t, name, role, takesOrders, "4826")
	pairing := decode[devicePairingJSON](t, e.call(http.MethodPost, e.centro+"/devices", `{"name":"Tablet de `+name+`","kind":"tablet"}`, withCookie(e.owner)...).Body.Bytes())
	device := cookieNamed(e.call(http.MethodPost, "/v1/devices/pair", `{"pairing_code":"`+pairing.PairingCode+`"}`), deviceCookie)
	session := sessionCookieOf(t, e.call(http.MethodPost, "/v1/device/sessions", `{"user_id":"`+id.String()+`","pin":"4826"}`, withCookie(device)...))
	return sessionCookieOf(t, e.call(http.MethodPut, "/v1/device/session/pin", `{"current_pin":"4826","new_pin":"592704"}`, withCookie(session)...))
}

// approve pide a la jefa que autorice algo sobre un pedido y devuelve el X-Approval-Token. amount es el importe en JSON, o null.
func (e *staffOrdersEnv) approve(t *testing.T, who *http.Cookie, order uuid.UUID, action ordering.Approval, amount string) string {
	t.Helper()
	rec := e.call(http.MethodPost, e.centro+"/approvals", fmt.Sprintf(`{"action":%q,"subject":{"type":"order","id":%q},"amount_cents":%s,"mode":"local","approver_id":%q,"pin":%q}`,
		action, order.String(), amount, e.boss.String(), bossPIN), withCookie(who)...)
	if rec.Code != http.StatusCreated {
		t.Fatalf("autorizar %s: %d %s", action, rec.Code, rec.Body)
	}
	return decode[approvalGrantedJSON](t, rec.Body.Bytes()).ApprovalToken
}

// orderID es el id de un pedido por su folio.
func (e *orderEnv) orderID(t *testing.T, folio string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := e.db.Admin.QueryRow(t.Context(), "SELECT id FROM orders WHERE folio = $1", folio).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// act hace una acción sobre un pedido de Centro, con una llave nueva (o la que se pase en extra).
func (e *orderEnv) act(who *http.Cookie, order uuid.UUID, path, body string, extra ...string) *httptest.ResponseRecorder {
	e.keyN++
	headers := append(withCookie(who), "Idempotency-Key", fmt.Sprintf("0193a1b2-action-%06d", e.keyN))
	return e.call(http.MethodPost, e.centro+"/orders/"+order.String()+"/"+path, body, append(headers, extra...)...)
}

// promise es el cuerpo con la hora estimada: el jueves de 13:00 a 13:10.
func (e *orderEnv) promise() string {
	return fmt.Sprintf(`{"promised":{"from":%q,"to":%q}}`, e.thursday.Format(time.RFC3339), e.thursday.Add(10*time.Minute).Format(time.RFC3339))
}

// read pide un pedido completo.
func (e *orderEnv) read(t *testing.T, who *http.Cookie, order uuid.UUID) (staffOrderJSON, *httptest.ResponseRecorder) {
	t.Helper()
	rec := e.call(http.MethodGet, e.centro+"/orders/"+order.String(), "", withCookie(who)...)
	if rec.Code != http.StatusOK {
		t.Fatalf("leer el pedido: %d %s", rec.Code, rec.Body)
	}
	return decode[staffOrderJSON](t, rec.Body.Bytes()), rec
}

// checkOrderContract guarda una respuesta para el contrato sin la fecha de los folios, que es la del día en que corre la prueba.
func (e *orderEnv) checkOrderContract(t *testing.T, name, method, path string, rec *httptest.ResponseRecorder) {
	t.Helper()
	fixed := httptest.NewRecorder()
	fixed.Header().Set("Content-Type", rec.Header().Get("Content-Type"))
	fixed.WriteHeader(rec.Code)
	fixed.Body.Write(e.fixFolios(rec.Body.Bytes()))
	checkContractNormalized(t, name, method, path, fixed)
}

// fixFolios cambia el día de los folios por uno fijo.
func (e *orderEnv) fixFolios(b []byte) []byte {
	return bytes.ReplaceAll(b, []byte("-"+e.clock.Now().Format("20060102")+"-"), []byte("-20261202-"))
}

// cashReceived y cashMissing son los cuerpos de «Entregar» y «Salió a entregar».
const (
	cashReceived = `{"cash_received":true}`
	cashMissing  = `{"cash_received":false}`
	withReason   = `{"reason":"  El cliente no contesta  "}`
)

// TestEveryOrderActionOverHTTP recorre las diecisiete acciones por HTTP contra PostgreSQL, como las haría quien atiende con una
// tablet (y la dueña, lo del banco), en cuatro pedidos (CU-004, CU-009, CU-017, CU-030 y CU-031). En cada paso:
//   - la acción estaba entre los botones que esa persona veía, con la autorización que de verdad pide;
//   - si pide autorización, sin ella responde AUTHORIZATION_REQUIRED y no cambia nada, y la misma petición, con la misma llave y la
//     autorización, sí se hace;
//   - lo que responde es lo mismo que se lee después, con los mismos botones, y sin datos del cliente.
//
// Al final comprueba que al panel le llegaron todos los tipos de evento que existen. Guarda cada respuesta y un evento de cada tipo
// para compararlos con el contrato.
func TestEveryOrderActionOverHTTP(t *testing.T) {
	e := newStaffOrdersEnv(t)
	srv := e.listen(t)
	mario := e.hire(t, "Mario", "MES", true) // Mesero que atiende pedidos.
	if rec := e.write(http.MethodPut, e.centro+"/delivery-settings", taqueriaRates, "If-Match", `"delivery-0"`); rec.Code != http.StatusOK {
		t.Fatalf("guardar el tarifario: %d %s", rec.Code, rec.Body)
	}
	panel := open(t, srv, ticketOf(t, e.call(http.MethodPost, "/v1/realtime/tickets", "", withCookie(mario)...)))
	panel.subscribe(`"branch.` + e.report.Branches["centro"].String() + `.orders"`)

	home := e.deliveryOrder(5000, near, "6900") // Con transferencia por adelantado: $50.00 y $69.00 de envío.
	pickup := e.pickup(5000, e.tacos("pastor", 2))
	type step struct {
		path, body string
		approval   ordering.Approval // La autorización que pide; vacía si ninguna.
		amount     string            // El importe que se autoriza; vacío si no tiene.
		status     ordering.Status   // Cómo queda.
		balance    int64
	}
	cases := []struct {
		name, order string
		steps       []step
	}{
		{"a domicilio, con problemas", home, []step{
			{path: "confirm", body: e.promise(), status: ordering.Open, balance: 11900},
			{path: "transfer/not-arrived", status: ordering.Open, balance: 11900},
			{path: "release", approval: ordering.ApprovePrepareUnpaid, status: ordering.Open, balance: 11900},
			{path: "promised-time", body: e.promise(), status: ordering.Open, balance: 11900},
			{path: "start-preparing", status: ordering.Open, balance: 11900},
			{path: "ready", status: ordering.Open, balance: 11900},
			{path: "back-to-preparing", status: ordering.Open, balance: 11900},
			{path: "ready", status: ordering.Open, balance: 11900},
			{path: "request-courier", status: ordering.Open, balance: 11900},
			{path: "send-out", body: cashMissing, approval: ordering.ApproveDispatchUnpaid, status: ordering.Open, balance: 11900},
			{path: "delivery-failed", body: withReason, status: ordering.Open, balance: 11900},
			{path: "transfer/confirm", status: ordering.Open},
			{path: "request-courier", status: ordering.Open},
			{path: "send-out", body: cashMissing, status: ordering.Open}, // Ya se pagó: no pide autorización.
			{path: "deliver", body: cashMissing, status: ordering.Closed},
		}},
		{"rechazado", pickup, []step{{path: "reject", body: withReason, status: ordering.Rejected}}},
		{"para recoger, se cobra después", pickup, []step{
			{path: "confirm", body: e.promise(), status: ordering.Open, balance: 5000},
			{path: "start-preparing", status: ordering.Open, balance: 5000},
			{path: "ready", status: ordering.Open, balance: 5000},
			{path: "deliver", body: cashMissing, status: ordering.Open, balance: 5000},
			{path: "cash-payment", status: ordering.Closed},
		}},
		{"cambia a efectivo y no se pudo entregar", home, []step{
			{path: "confirm", body: e.promise(), status: ordering.Open, balance: 11900},
			{path: "transfer/switch-to-cash", status: ordering.Open, balance: 5000}, // El envío lo cobra el repartidor.
			{path: "start-preparing", status: ordering.Open, balance: 5000},
			{path: "ready", status: ordering.Open, balance: 5000},
			{path: "request-courier", status: ordering.Open, balance: 5000},
			{path: "send-out", body: cashReceived, status: ordering.Open},
			{path: "delivery-failed", body: withReason, status: ordering.Open},
			{path: "cancel", body: withReason, approval: ordering.ApproveVoidFailedDelivery, status: ordering.Cancelled},
			{path: "refund/confirm", approval: ordering.ApproveRefund, amount: "5000", status: ordering.Cancelled},
		}},
	}
	action := map[string]ordering.Action{} // La acción de cada ruta, para buscar su botón.
	for _, a := range ordering.Actions {
		action[strings.TrimPrefix(orderActionRoutes()[a], ordersRoute+"/{order_id}/")] = a
	}
	saved := map[string]bool{}
	for i, tc := range cases {
		link := trackingTokenOf(e.centro, tc.name)
		order := e.orderID(t, folioOf(t, e.send(e.centro, strings.Repeat("x", i+1), strings.Replace(tc.order, "{", `{"tracking_token":"`+link+`",`, 1))))
		for _, s := range tc.steps {
			who := mario
			if strings.HasPrefix(s.path, "transfer/") || strings.HasPrefix(s.path, "refund/") {
				who = e.owner
			}
			before, _ := e.read(t, who, order)
			button := slices.IndexFunc(before.AvailableActions, func(a availableActionJSON) bool { return a.Action == action[s.path] })
			if button < 0 {
				t.Fatalf("%s, %s: no estaba entre los botones %+v", tc.name, s.path, before.AvailableActions)
			}
			if s.approval != "" {
				if need := before.AvailableActions[button].RequiresApproval; need == nil || *need != s.approval {
					t.Errorf("%s, %s: el botón pide %v y no %s", tc.name, s.path, need, s.approval)
				}
			}

			// La misma llave en los dos intentos: el que no se autorizó no la gasta.
			key := []string{"Idempotency-Key", "0193a1b2-" + tc.name[:1] + fmt.Sprintf("-%d-", i) + strings.ReplaceAll(s.path, "/", "-") + fmt.Sprintf("-%d", before.Revision)}
			rec := e.act(who, order, s.path, s.body, key...)
			if s.approval != "" {
				p := problemOf(t, rec)
				if rec.Code != http.StatusForbidden || p.Code != CodeAuthorizationRequired || p.RequiredRole != "ADM" {
					t.Fatalf("%s, %s sin autorización: %d %s", tc.name, s.path, rec.Code, rec.Body)
				}
				if s.path == "release" {
					e.checkOrderContract(t, "post-order-release-authorization-required-403", http.MethodPost, orderActionRoutes()[action[s.path]], rec)
				}
				if same, _ := e.read(t, who, order); same.Revision != before.Revision {
					t.Errorf("%s, %s sin autorización cambió el pedido", tc.name, s.path)
				}
				amount := s.amount
				if amount == "" {
					amount = "null"
				}
				rec = e.act(who, order, s.path, s.body, append(key, "X-Approval-Token", e.approve(t, who, order, s.approval, amount))...)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("%s, %s: %d %s", tc.name, s.path, rec.Code, rec.Body)
			}
			got := decode[orderProgressJSON](t, rec.Body.Bytes())
			if got.Status != s.status || got.BalanceCents != s.balance || got.Revision != before.Revision+1 {
				t.Errorf("%s, %s: quedó %s con %d por cobrar, revisión %d; se esperaba %s con %d", tc.name, s.path, got.Status, got.BalanceCents, got.Revision, s.status, s.balance)
			}
			after, full := e.read(t, who, order)
			if !reflect.DeepEqual(got, after.orderProgressJSON) {
				t.Errorf("%s, %s: respondió %+v y se lee %+v", tc.name, s.path, got, after.orderProgressJSON)
			}
			for _, private := range []string{"Cliente de prueba", "312 000", "Calle Inventada"} {
				if strings.Contains(rec.Body.String(), private) {
					t.Errorf("%s, %s: la respuesta trae %q", tc.name, s.path, private)
				}
			}
			name := "post-order-" + strings.ReplaceAll(s.path, "/", "-") + "-200"
			if !saved[name] {
				saved[name] = true
				e.checkOrderContract(t, name, http.MethodPost, orderActionRoutes()[action[s.path]], rec)
			}
			// Los pedidos completos y lo que ve el cliente, en los momentos que más datos traen.
			switch {
			case s.path == "send-out" && i == 0 && s.approval == "":
				e.checkOrderContract(t, "get-order-on-the-way-200", http.MethodGet, ordersRoute+"/{order_id}", full)
				_, seen := e.trackingOf(t, link)
				e.checkOrderContract(t, "get-tracking-on-the-way-200", http.MethodGet, trackingRoute, seen)
			case s.path == "reject":
				_, seen := e.trackingOf(t, link)
				e.checkOrderContract(t, "get-tracking-rejected-200", http.MethodGet, trackingRoute, seen)
			}
		}
	}
	if len(saved) != len(ordering.Actions) {
		t.Errorf("se probaron %d acciones de %d", len(saved), len(ordering.Actions))
	}
	e.checkEveryEventArrived(t, panel)
}

// checkEveryEventArrived lee del WebSocket hasta el último evento guardado, comprueba que haya al menos uno de cada tipo y sin saltos,
// y guarda el primero de cada uno en contracts/fixtures/order-events.json; check-examples.mjs los valida contra asyncapi.yaml.
func (e *staffOrdersEnv) checkEveryEventArrived(t *testing.T, panel *wsApp) {
	t.Helper()
	last := e.count(t, "SELECT last_seq::int FROM event_counters WHERE company_id = $1", e.report.CompanyID)
	first := map[events.Type]map[string]any{}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	for seq := 0; seq < last; {
		_, raw, err := panel.ws.Read(ctx)
		if err != nil {
			t.Fatalf("esperando el evento %d de %d: %v", seq+1, last, err)
		}
		if strings.Contains(string(raw), "Cliente de prueba") || strings.Contains(string(raw), "Calle Inventada") {
			t.Errorf("un evento trae datos del cliente: %s", raw)
		}
		m := decode[map[string]any](t, raw)
		n, isEvent := m["seq"].(float64) // JSON no distingue enteros: un número leído en any es float64.
		if !isEvent {
			continue // Un latido.
		}
		if seq++; int(n) != seq {
			t.Fatalf("llegó el evento %v y tocaba el %d", n, seq)
		}
		typ := events.Type(m["type"].(string))
		if first[typ] == nil {
			first[typ] = m
		}
	}
	type message struct {
		Message string `json:"message"`
		Payload any    `json:"payload"`
	}
	normalize := newNormalizer()
	var all []message
	for _, typ := range events.Types {
		if first[typ] == nil {
			t.Errorf("nunca llegó un %s", typ)
			continue
		}
		all = append(all, message{first[typ]["aggregate_type"].(string) + "_event", normalize(first[typ])})
	}
	got, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(e.fixFolios(got), '\n')
	file := filepath.Join(responsesDir, "..", "order-events.json")
	if *update {
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if want, err := os.ReadFile(file); err != nil || !bytes.Equal(got, want) {
		t.Errorf("los eventos cambiaron (%v): revisa asyncapi.yaml y corre las pruebas con -update\n%s", err, got)
	}
}

// orderActionRoutes es la ruta de cada acción del dominio, según routeTable.
//
// Concepto — comparar funciones: Go no deja comparar dos funciones entre sí, así que la acción de una ruta no se puede leer de su
// handler. Se escribe aquí a mano, y la prueba siguiente comprueba que las rutas existan y pidan el permiso de su acción.
func orderActionRoutes() map[ordering.Action]string {
	const base = ordersRoute + "/{order_id}/"
	return map[ordering.Action]string{
		ordering.ActionConfirm: base + "confirm", ordering.ActionReject: base + "reject", ordering.ActionChangePromisedTime: base + "promised-time",
		ordering.ActionRelease: base + "release", ordering.ActionStartPreparing: base + "start-preparing", ordering.ActionMarkReady: base + "ready",
		ordering.ActionBackToPreparing: base + "back-to-preparing", ordering.ActionRequestCourier: base + "request-courier",
		ordering.ActionSendOut: base + "send-out", ordering.ActionDeliver: base + "deliver", ordering.ActionFailDelivery: base + "delivery-failed",
		ordering.ActionCancel: base + "cancel", ordering.ActionCollectCash: base + "cash-payment", ordering.ActionConfirmTransfer: base + "transfer/confirm",
		ordering.ActionTransferNotArrived: base + "transfer/not-arrived", ordering.ActionSwitchToCash: base + "transfer/switch-to-cash",
		ordering.ActionConfirmRefund: base + "refund/confirm",
	}
}

// TestOrdersAreForWhoeverAttendsThem comprueba quién puede qué en cada ruta de los pedidos. Se pide un pedido que no existe: a quien
// tiene el permiso le responde 404 y a quien no, 403. Lo esperado está escrito aquí y no se lee de la tabla de permisos.
func TestOrdersAreForWhoeverAttendsThem(t *testing.T) {
	e := newStaffOrdersEnv(t)
	people := map[string]*http.Cookie{
		"administradora":                 e.owner,
		"cajera":                         e.hire(t, "Carla", "CAJ", false),
		"mesero que atiende pedidos":     e.hire(t, "Mario", "MES", true),
		"mesero":                         e.hire(t, "Memo", "MES", false),
		"cocinero":                       e.hire(t, "Coco", "COC", false),
		"repartidor que atiende pedidos": e.hire(t, "Rita", "REP", true),
	}
	takers := []string{"administradora", "mesero que atiende pedidos", "repartidor que atiende pedidos"}
	counter := append(slices.Clone(takers), "cajera")
	bank := []string{"administradora", "cajera"}
	allowed := map[string][]string{
		"": counter, "confirm": takers, "reject": takers, "promised-time": takers, "release": takers, "start-preparing": takers, "ready": takers,
		"back-to-preparing": takers, "request-courier": counter, "send-out": counter, "deliver": counter, "delivery-failed": counter, "cancel": counter,
		"cash-payment": counter, "transfer/confirm": bank, "transfer/not-arrived": bank, "transfer/switch-to-cash": bank, "refund/confirm": bank,
	}
	bodies := map[string]string{"confirm": e.promise(), "promised-time": e.promise(), "reject": withReason, "cancel": withReason, "delivery-failed": withReason,
		"send-out": cashMissing, "deliver": cashMissing}

	tested := 0
	for _, spec := range routeTable() {
		path, found := strings.CutPrefix(spec.Path, ordersRoute+"/{order_id}")
		if !found {
			continue
		}
		tested++
		path = strings.TrimPrefix(path, "/")
		can, known := allowed[path]
		if !known {
			t.Errorf("la ruta %s no está en esta prueba: di quién puede", spec.Path)
		}
		for name, who := range people {
			rec := e.act(who, uuid.NewV7(), path, bodies[path])
			if path == "" {
				rec = e.call(http.MethodGet, e.centro+"/orders/"+uuid.NewV7().String(), "", withCookie(who)...)
			}
			want := http.StatusForbidden
			if slices.Contains(can, name) {
				want = http.StatusNotFound
			}
			if rec.Code != want {
				t.Errorf("%s en «%s»: %d, se esperaba %d (%s)", name, path, rec.Code, want, rec.Body)
			}
		}
	}
	if tested != len(allowed) {
		t.Errorf("hay %d rutas de un pedido y se esperaban %d", tested, len(allowed))
	}
	for name, who := range people {
		want := http.StatusForbidden
		if slices.Contains(counter, name) {
			want = http.StatusOK
		}
		if rec := e.call(http.MethodGet, e.centro+"/orders", "", withCookie(who)...); rec.Code != want {
			t.Errorf("%s ve los pedidos: %d", name, rec.Code)
		}
	}
	if rec := e.call(http.MethodGet, e.centro+"/orders", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("sin sesión: %d", rec.Code)
	}
	for a, route := range orderActionRoutes() {
		if !slices.ContainsFunc(routeTable(), func(s routeSpec) bool {
			return s.Path == route && s.Method == http.MethodPost && s.Permission == ordering.PermissionFor(a) && s.Idempotent
		}) {
			t.Errorf("%s no tiene la ruta %s con su permiso", a, route)
		}
	}
}

// TestOrderActionsExplainWhyNot comprueba lo que no se hace y qué se responde: datos que faltan o no sirven, un estado que no lo permite,
// un pedido que espera su transferencia o sin costo de envío, una autorización de otro pedido, y un pedido de otra sucursal. Nada de eso
// cambia el pedido. Y que repetir una acción con la misma llave no la hace dos veces.
func TestOrderActionsExplainWhyNot(t *testing.T) {
	e := newStaffOrdersEnv(t)
	mario := e.hire(t, "Mario", "MES", true)
	place := func(key, body string) uuid.UUID { return e.orderID(t, folioOf(t, e.send(e.centro, key, body))) }
	cash := place("efectivo", e.pickup(5000, e.tacos("pastor", 2)))
	pending := place("sin-envio", e.transferOrder())
	if rec := e.write(http.MethodPut, e.centro+"/delivery-settings", taqueriaRates, "If-Match", `"delivery-0"`); rec.Code != http.StatusOK {
		t.Fatalf("guardar el tarifario: %d %s", rec.Code, rec.Body)
	}
	held, other := place("retenido", e.deliveryOrder(5000, near, "6900")), place("otro", e.deliveryOrder(5000, near, "6900"))
	for _, id := range []uuid.UUID{held, other} {
		if rec := e.act(mario, id, "confirm", e.promise()); rec.Code != http.StatusOK {
			t.Fatalf("confirmar: %d %s", rec.Code, rec.Body)
		}
	}
	north := e.orderID(t, folioOf(t, e.send(e.norte, "norte", e.pickup(5600, e.tacos("pastor", 2)))))

	at := func(from, to time.Time) string {
		return fmt.Sprintf(`{"promised":{"from":%q,"to":%q}}`, from.Format(time.RFC3339), to.Format(time.RFC3339))
	}
	now := e.clock.Now()
	forAnother := e.approve(t, mario, other, ordering.ApprovePrepareUnpaid, "null")
	cases := map[string]struct {
		order            uuid.UUID
		path, body       string
		status           int
		code             ErrorCode
		pointer, fixture string
		token            string
	}{
		"confirmar sin hora":             {order: cash, path: "confirm", body: `{}`, status: 400, code: CodeValidationFailed, pointer: "/promised"},
		"confirmar sin cuerpo":           {order: cash, path: "confirm", status: 400, code: CodeValidationFailed, pointer: "Content-Type"},
		"una hora que no es hora":        {order: cash, path: "confirm", body: `{"promised":{"from":"13:00","to":"2026-12-24T20:00:00Z"}}`, status: 400, code: CodeValidationFailed, pointer: "/promised/from"},
		"una hora que ya pasó":           {order: cash, path: "confirm", body: at(now.Add(-time.Hour), now.Add(-time.Minute)), status: 400, code: CodeValidationFailed, pointer: "/promised"},
		"termina antes de empezar":       {order: cash, path: "confirm", body: at(now.Add(2*time.Hour), now.Add(time.Hour)), status: 400, code: CodeValidationFailed, pointer: "/promised"},
		"de hoy a mañana":                {order: cash, path: "confirm", body: at(now.Add(time.Hour), now.Add(25*time.Hour)), status: 400, code: CodeValidationFailed, pointer: "/promised"},
		"rechazar sin motivo":            {order: cash, path: "reject", body: `{"reason":"   "}`, status: 400, code: CodeValidationFailed, pointer: "/reason"},
		"un motivo muy largo":            {order: cash, path: "reject", body: `{"reason":"` + strings.Repeat("ñ", 201) + `"}`, status: 400, code: CodeValidationFailed, pointer: "/reason"},
		"no decir si se cobró":           {order: cash, path: "deliver", body: `{}`, status: 400, code: CodeValidationFailed, pointer: "/cash_received"},
		"un dato que no existe":          {order: cash, path: "reject", body: `{"reason":"x","total":1}`, status: 400, code: CodeValidationFailed, pointer: "/total"},
		"preparar sin confirmar":         {order: cash, path: "start-preparing", status: 409, code: CodeInvalidStateTransition, fixture: "post-order-start-preparing-409"},
		"entregar sin confirmar":         {order: cash, path: "deliver", body: cashReceived, status: 409, code: CodeInvalidStateTransition},
		"confirmar sin costo de envío":   {order: pending, path: "confirm", body: e.promise(), status: 422, code: CodeDeliveryFeePending, fixture: "post-order-confirm-delivery-fee-pending-422"},
		"preparar uno retenido":          {order: held, path: "start-preparing", status: 409, code: CodeOrderHeld, fixture: "post-order-start-preparing-held-409"},
		"la autorización de otro pedido": {order: held, path: "release", status: 403, code: CodeApprovalInvalid, token: forAnother},
		"una autorización inventada":     {order: held, path: "release", status: 403, code: CodeApprovalInvalid, token: "uma_inventada"},
		"un pedido de otra sucursal":     {order: north, path: "confirm", body: e.promise(), status: 404, code: CodeNotFound},
		"un pedido que no existe":        {order: uuid.NewV7(), path: "confirm", body: e.promise(), status: 404, code: CodeNotFound},
	}
	snapshot := func() string { // Todas las versiones: ningún rechazo las mueve.
		var s string
		if err := e.db.Admin.QueryRow(t.Context(), "SELECT string_agg(version::text, ',' ORDER BY id) FROM orders").Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := snapshot()
	for name, tc := range cases {
		var extra []string
		if tc.token != "" {
			extra = []string{"X-Approval-Token", tc.token}
		}
		rec := e.act(mario, tc.order, tc.path, tc.body, extra...)
		p := problemOf(t, rec)
		if rec.Code != tc.status || p.Code != tc.code || (tc.pointer != "" && (len(p.Errors) != 1 || p.Errors[0].Pointer != tc.pointer)) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
		if tc.fixture != "" {
			e.checkOrderContract(t, tc.fixture, http.MethodPost, ordersRoute+"/{order_id}/"+tc.path, rec)
		}
	}
	if rec := e.call(http.MethodPost, e.centro+"/orders/"+cash.String()+"/confirm", e.promise(), withCookie(mario)...); problemOf(t, rec).Code != CodeIdempotencyKeyRequired {
		t.Errorf("sin llave: %d %s", rec.Code, rec.Body)
	}
	if after := snapshot(); after != before {
		t.Errorf("un rechazo cambió un pedido: %s → %s", before, after)
	}

	// La autorización del otro pedido no se gastó al intentar usarla donde no iba.
	if rec := e.act(mario, other, "release", "", "X-Approval-Token", forAnother); rec.Code != http.StatusOK {
		t.Errorf("la autorización en su pedido: %d %s", rec.Code, rec.Body)
	}
	// Se perdió la respuesta: el reintento recibe la misma y el pedido no cambia otra vez.
	key := []string{"Idempotency-Key", "0193a1b2-la-misma-llave"}
	first := e.act(mario, cash, "confirm", e.promise(), key...)
	again := e.act(mario, cash, "confirm", e.promise(), key...)
	if first.Code != http.StatusOK || again.Code != http.StatusOK || again.Header().Get("Idempotency-Replayed") != "true" || again.Body.String() != first.Body.String() {
		t.Errorf("repetir la acción: %d %s, y luego %d %s", first.Code, first.Body, again.Code, again.Body)
	}
	if rec := e.act(mario, cash, "confirm", e.promise()); rec.Code != http.StatusConflict {
		t.Errorf("confirmar otra vez: %d %s", rec.Code, rec.Body)
	}
}

// TestStaffSeesTheOrdersOfTheirBranch comprueba la lista del panel: los vivos del más nuevo al más viejo, por páginas aunque llegue uno
// nuevo entre dos; los de un día, en cualquier estado; cada pedido con su cliente y la hora que se propone; sin los de otra sucursal, y sin
// guardarse en caché. Y un pedido completo.
func TestStaffSeesTheOrdersOfTheirBranch(t *testing.T) {
	e := newStaffOrdersEnv(t)
	mario := e.hire(t, "Mario", "MES", true)
	var ids []uuid.UUID
	for i := range 3 {
		ids = append(ids, e.orderID(t, folioOf(t, e.send(e.centro, fmt.Sprintf("pedido-%d", i), e.pickup(5000, e.tacos("pastor", 2))))))
	}
	folioOf(t, e.send(e.norte, "norte", e.pickup(5600, e.tacos("pastor", 2))))
	if rec := e.act(mario, ids[1], "reject", withReason); rec.Code != http.StatusOK {
		t.Fatalf("rechazar: %d %s", rec.Code, rec.Body)
	}
	list := func(query string) (listJSON[staffOrderJSON], []uuid.UUID) {
		t.Helper()
		rec := e.call(http.MethodGet, e.centro+"/orders"+query, "", withCookie(mario)...)
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d, Cache-Control %q, %s", query, rec.Code, rec.Header().Get("Cache-Control"), rec.Body)
		}
		out := decode[listJSON[staffOrderJSON]](t, rec.Body.Bytes())
		var got []uuid.UUID
		for _, o := range out.Data {
			got = append(got, o.ID)
		}
		return out, got
	}
	page, got := list("?limit=1")
	if !slices.Equal(got, []uuid.UUID{ids[2]}) || !page.Page.HasMore || page.Page.NextCursor == nil {
		t.Fatalf("primera página = %v, %+v", got, page.Page)
	}
	o := page.Data[0]
	if o.Customer != (orderCustomerJSON{Name: "Cliente de prueba", Phone: "+52 312 000 0000"}) || o.SuggestedTime == nil || !o.SuggestedTime.From.Equal(e.thursday) || o.Delivery != nil || len(o.Items) != 1 || o.TakenBy != nil {
		t.Errorf("el pedido = %+v", o)
	}
	folioOf(t, e.send(e.centro, "llega-otro", e.pickup(5000, e.tacos("pastor", 2))))
	if next, got := list("?limit=1&cursor=" + *page.Page.NextCursor); !slices.Equal(got, []uuid.UUID{ids[0]}) || next.Page.HasMore || next.Page.NextCursor != nil {
		t.Errorf("segunda página = %v, %+v", got, next.Page)
	}
	day := e.thursday.Format("2006-01-02")
	if _, got := list("?delivery_date=" + day); len(got) != 4 || !slices.Contains(got, ids[1]) {
		t.Errorf("los del jueves = %v", got)
	}
	if out, _ := list("?delivery_date=2026-01-01"); out.Data == nil || len(out.Data) != 0 {
		t.Errorf("un día sin pedidos = %+v", out)
	}
	for query, code := range map[string]ErrorCode{"?limit=0": CodeValidationFailed, "?limit=101": CodeValidationFailed, "?delivery_date=hoy": CodeValidationFailed,
		"?cursor=roto": CodeInvalidCursor, "?cursor=bzox": CodeInvalidCursor /* «o:1», el de otra lista */} {
		if rec := e.call(http.MethodGet, e.centro+"/orders"+query, "", withCookie(mario)...); rec.Code != http.StatusBadRequest || problemOf(t, rec).Code != code {
			t.Errorf("%s: %d %s", query, rec.Code, rec.Body)
		}
	}
	// El cursor lleva dentro el id del último pedido, que es distinto en cada corrida: para comparar se cambia por uno fijo.
	two := e.call(http.MethodGet, e.centro+"/orders?limit=2", "", withCookie(mario)...)
	cursor := decode[listJSON[staffOrderJSON]](t, two.Body.Bytes()).Page.NextCursor
	if cursor == nil {
		t.Fatalf("faltó el cursor: %s", two.Body)
	}
	fixed := bytes.ReplaceAll(two.Body.Bytes(), []byte(*cursor), []byte(base64.RawURLEncoding.EncodeToString([]byte("id:"+uuid.Max().String()))))
	two.Body = bytes.NewBuffer(fixed)
	e.checkOrderContract(t, "get-orders-200", http.MethodGet, ordersRoute, two)
	rejected, rec := e.read(t, mario, ids[1])
	if rejected.Reason == nil || *rejected.Reason != "El cliente no contesta" || len(rejected.AvailableActions) != 0 || rejected.SuggestedTime != nil || rejected.Steps.EndedAt == nil {
		t.Errorf("el rechazado = %s", rec.Body)
	}
	e.checkOrderContract(t, "get-order-rejected-200", http.MethodGet, ordersRoute+"/{order_id}", rec)
	if rec := e.call(http.MethodGet, e.norte+"/orders", "", withCookie(mario)...); rec.Code != http.StatusNotFound {
		t.Errorf("los de otra sucursal desde la tablet de Centro: %d", rec.Code)
	}
}
