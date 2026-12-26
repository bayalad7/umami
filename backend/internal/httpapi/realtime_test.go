package httpapi

import (
	"bytes"         // Comparar el archivo.
	"context"       // Límites de espera.
	"encoding/json" // Los mensajes.
	"net/http"      // Métodos y códigos.
	"net/http/httptest"
	"os"            // El archivo de mensajes.
	"path/filepath" // Su ruta.
	"strings"       // Buscar en los mensajes.
	"testing"       // Pruebas de Go.
	"time"          // Límites.

	"github.com/coder/websocket"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/realtime"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// listen agrega el tiempo real al entorno y levanta un servidor HTTP de verdad: un WebSocket no se puede probar con una
// respuesta falsa. Sus límites de tiempo son cortos a propósito: una conexión abierta tiene que durar más que ellos.
func (e *orderEnv) listen(t *testing.T) *httptest.Server {
	t.Helper()
	st := e.db.Store
	svc, err := auth.NewService(t.Context(), st, st, auth.NewHasher(authtest.CheapParams, 4), auth.DefaultPolicy, e.clock.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	tickets := auth.NewTicketService(st, e.clock.Now)
	opts := realtime.DefaultOptions
	opts.Heartbeat = time.Second
	hub := realtime.NewHub(realtime.Deps{Events: st, Notices: st, Sessions: tickets, Access: st, Orders: st, Logger: discardLogger(), Now: e.clock.Now}, opts)
	e.router = NewRouter(Deps{Version: "test", Logger: discardLogger(), DB: e.db.App, Auth: svc, Access: st, Menu: st, Ordering: st, Delivery: st,
		Orders: ordering.NewService(st), Tracking: st, Idempotency: st, Realtime: hub, Tickets: tickets,
		Limiter: auth.NewIPLimiter(1000, time.Minute, e.clock.Now), Now: e.clock.Now})
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { defer close(stopped); hub.Run(ctx) }()
	srv := httptest.NewUnstartedServer(e.router)
	srv.Config.ReadTimeout, srv.Config.WriteTimeout = 300*time.Millisecond, 300*time.Millisecond
	srv.Start()
	t.Cleanup(func() {
		cancel()
		<-stopped
		closeCtx, done := context.WithTimeout(context.Background(), 15*time.Second)
		defer done()
		if err := hub.Close(closeCtx); err != nil {
			t.Error(err)
		}
		srv.Close()
	})
	return srv
}

// ticketOf lee el boleto de una respuesta.
func ticketOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body realtimeTicketJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusCreated || !strings.HasPrefix(body.Ticket, "umt_") {
		t.Fatalf("pedir un boleto: %d %s", rec.Code, rec.Body)
	}
	return body.Ticket
}

// wsApp es una app conectada que guarda lo que recibe, un mensaje de cada tipo, para compararlo con el contrato.
type wsApp struct {
	t    *testing.T
	ws   *websocket.Conn
	seen map[string]any
}

// open abre el WebSocket con un boleto.
func open(t *testing.T, srv *httptest.Server, ticket string) *wsApp {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, srv.URL+"/v1/realtime?ticket="+ticket, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ws.CloseNow() }) //nolint:errcheck // Casi siempre ya está cerrada.
	return &wsApp{t: t, ws: ws, seen: map[string]any{}}
}

// wait espera un mensaje de ese tipo; guarda los demás que lleguen antes.
func (a *wsApp) wait(kind string) map[string]any {
	a.t.Helper()
	ctx, cancel := context.WithTimeout(a.t.Context(), 15*time.Second)
	defer cancel()
	for {
		_, raw, err := a.ws.Read(ctx)
		if err != nil {
			a.t.Fatalf("esperando %s: %v", kind, err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			a.t.Fatal(err)
		}
		typ, _ := m["type"].(string) // Sin type, abajo no coincide con ninguno.
		if _, ok := a.seen[typ]; !ok {
			a.seen[typ] = m
		}
		if typ == kind {
			a.seen[typ] = m // El que se esperaba, y no uno anterior: así lo guardado es igual en cada corrida.
			return m
		}
	}
}

func (a *wsApp) subscribe(channels string) map[string]any {
	a.t.Helper()
	if err := a.ws.Write(a.t.Context(), websocket.MessageText, []byte(`{"type":"subscribe","channels":[`+channels+`]}`)); err != nil {
		a.t.Fatal(err)
	}
	return a.wait("subscribed")
}

// TestRealtimeOverHTTP recorre el tiempo real por HTTP contra PostgreSQL (CU-003, CU-004, ADR-0034): el personal pide su
// boleto, abre la conexión y recibe el pedido que manda un cliente; el cliente, con el boleto de su enlace, recibe que su
// pedido cambió; y al cerrar sesión la conexión se termina. Guarda los mensajes para compararlos con asyncapi.yaml.
func TestRealtimeOverHTTP(t *testing.T) {
	e := newOrderEnv(t)
	srv := e.listen(t)
	branch := e.report.Branches["centro"].String()

	rec := e.call(http.MethodPost, "/v1/realtime/tickets", "", withCookie(e.owner)...)
	checkContractNormalized(t, "post-realtime-ticket-201", http.MethodPost, "/v1/realtime/tickets", rec)
	staff := open(t, srv, ticketOf(t, rec))
	if m := staff.subscribe(`"branch.` + branch + `.orders","branch.` + branch + `.almacen"`); len(m["channels"].([]any)) != 1 {
		t.Fatalf("suscripción = %v", m)
	}
	time.Sleep(700 * time.Millisecond) // Más que el ReadTimeout y el WriteTimeout del servidor: no se deben aplicar aquí.

	link := trackingTokenOf(e.centro, "vivo")
	folio := folioOf(t, e.send(e.centro, "vivo", e.pickup(5000, e.tacos("pastor", 2))))
	received := staff.wait("order.received")
	if data := received["data"].(map[string]any); data["folio"] != folio || received["branch_id"] != branch || received["actor_id"] != nil {
		t.Errorf("el pedido nuevo llegó como %v", received)
	}
	for _, private := range []string{"Cliente de prueba", "312 000", link} {
		if raw, _ := json.Marshal(received); strings.Contains(string(raw), private) { // Un mapa leído de JSON siempre se puede escribir.
			t.Errorf("el evento trae %q", private)
		}
	}
	staff.wait("heartbeat")

	rec = e.call(http.MethodPost, "/v1/tracking/"+link+"/realtime-tickets", "")
	checkContractNormalized(t, "post-tracking-realtime-ticket-201", http.MethodPost, "/v1/tracking/{tracking_token}/realtime-tickets", rec)
	customer := open(t, srv, ticketOf(t, rec))
	customer.subscribe(`"tracking.` + link + `"`)
	order, _, err := e.db.Store.OrderOfLink(t.Context(), auth.HashToken(link))
	if err != nil {
		t.Fatal(err)
	}
	// Las transiciones llegan en la 1.5.2: aquí se cambia la orden y se avisa como lo harán.
	if _, err := e.db.Admin.Exec(t.Context(), "UPDATE orders SET status = 'open', version = version + 1 WHERE id = $1", order.OrderID); err != nil {
		t.Fatal(err)
	}
	if err := e.db.Store.InCompanyEmitting(t.Context(), order.CompanyID, func(*sqlcgen.Queries) ([]events.Event, error) {
		return []events.Event{ordering.ReceivedEvent(order.OrderID, order.BranchID, folio, ordering.Pickup, e.clock.Now())}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if data := customer.wait("tracking.updated")["data"].(map[string]any); data["status"] != "confirmed" || data["revision"] != float64(2) {
		t.Errorf("el cliente recibió %v", data)
	}

	if rec := e.call(http.MethodPost, "/v1/auth/logout", "", withCookie(e.owner)...); rec.Code != http.StatusNoContent {
		t.Fatalf("salir: %d %s", rec.Code, rec.Body)
	}
	if m := staff.wait("session_ended"); m["reason"] != "logged_out" {
		t.Errorf("al salir llegó %v", m)
	}

	// Un mensaje real de cada tipo, con el nombre que tiene en asyncapi.yaml. check-examples.mjs los valida.
	names := map[string]string{"order.received": "order_event", "tracking.updated": "tracking_event"}
	type saved struct {
		Message string `json:"message"`
		Payload any    `json:"payload"`
	}
	normalize := newNormalizer()
	var all []saved
	for _, from := range []struct {
		app   *wsApp
		kinds []string
	}{{staff, []string{"hello", "subscribed", "order.received", "heartbeat", "session_ended"}}, {customer, []string{"hello", "tracking.updated"}}} {
		for _, kind := range from.kinds {
			name := kind
			if n, ok := names[kind]; ok {
				name = n
			}
			all = append(all, saved{name, normalize(from.app.seen[kind])})
		}
	}
	got, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	// El folio lleva la fecha, que depende del día en que corre la prueba.
	got = append(bytes.ReplaceAll(got, []byte(folio), []byte("CEN-20261202-001")), '\n')
	file := filepath.Join(responsesDir, "..", "realtime-messages.json")
	if *update {
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if want, err := os.ReadFile(file); err != nil || !bytes.Equal(got, want) {
		t.Errorf("los mensajes cambiaron (%v): revisa asyncapi.yaml y corre las pruebas con -update\n%s", err, got)
	}
}

// TestRealtimeDoorOnlyOpensWithAFreshTicket comprueba quién no pasa: sin sesión no hay boleto; un enlace que no existe no
// tiene; un boleto sirve una vez y 30 segundos; y ni una petición normal ni una página de otro sitio abren la conexión, y no
// gastan el boleto.
func TestRealtimeDoorOnlyOpensWithAFreshTicket(t *testing.T) {
	e := newOrderEnv(t)
	srv := e.listen(t)
	if rec := e.call(http.MethodPost, "/v1/realtime/tickets", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("sin sesión: %d %s", rec.Code, rec.Body)
	}
	for _, link := range []string{trackingTokenOf(e.centro, "nadie"), "umr_corto"} {
		if rec := e.call(http.MethodPost, "/v1/tracking/"+link+"/realtime-tickets", ""); rec.Code != http.StatusNotFound {
			t.Errorf("el enlace %s: %d %s", link, rec.Code, rec.Body)
		}
	}

	ticket := ticketOf(t, e.call(http.MethodPost, "/v1/realtime/tickets", "", withCookie(e.owner)...))
	try := func(ticket, origin string) int {
		t.Helper()
		ws, res, err := websocket.Dial(t.Context(), srv.URL+"/v1/realtime?ticket="+ticket, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}})
		if err == nil {
			ws.CloseNow() //nolint:errcheck // Solo importaba que abriera.
		}
		if res == nil {
			t.Fatal(err)
		}
		return res.StatusCode
	}
	if rec := e.call(http.MethodGet, "/v1/realtime?ticket="+ticket, ""); rec.Code != http.StatusBadRequest {
		t.Errorf("sin WebSocket: %d %s", rec.Code, rec.Body)
	}
	if code := try(ticket, "https://otro-sitio.example"); code != http.StatusForbidden {
		t.Errorf("desde otro sitio: %d", code)
	}
	if code := try(ticket, srv.URL); code != http.StatusSwitchingProtocols {
		t.Errorf("con el boleto, desde el mismo sitio: %d", code)
	}
	for name, bad := range map[string]string{"usado": ticket, "inventado": "umt_" + strings.Repeat("a", 43), "de otro tipo": trackingTokenOf(e.centro, "x"), "vacío": ""} {
		if code := try(bad, srv.URL); code != http.StatusUnauthorized {
			t.Errorf("un boleto %s: %d", name, code)
		}
	}
	late := ticketOf(t, e.call(http.MethodPost, "/v1/realtime/tickets", "", withCookie(e.owner)...))
	e.clock.Advance(auth.TicketTTL)
	if code := try(late, srv.URL); code != http.StatusUnauthorized {
		t.Errorf("un boleto de hace 30 segundos: %d", code)
	}
}
