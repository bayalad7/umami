package httpapi

import (
	"bytes"         // Lo que se escribió en el registro.
	"context"       // La firma del store que falla.
	"encoding/json" // Leer las respuestas.
	"errors"        // La falla de la base.
	"log/slog"      // Un registro que se puede leer.
	"net/http"      // Métodos y códigos.
	"net/http/httptest"
	"strings" // Armar los pedidos y buscar datos.
	"testing" // Pruebas de Go.
	"time"    // Adelantar el reloj.

	"github.com/bayalad7/umami/backend/internal/ordering"
)

const trackingRoute = "/v1/tracking/{tracking_token}"

// trackingOf pide el pedido de un enlace y lo lee; falla si no responde 200.
func (e *orderEnv) trackingOf(t *testing.T, token string) (orderTrackingJSON, *httptest.ResponseRecorder) {
	t.Helper()
	rec := e.call(http.MethodGet, "/v1/tracking/"+token, "")
	var out orderTrackingJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("seguir el pedido: %d %s", rec.Code, rec.Body)
	}
	return out, rec
}

// transferOrder es un pedido a domicilio para el jueves que se paga por transferencia, por adelantado.
func (e *orderEnv) transferOrder() string {
	body := strings.Replace(e.pickup(13000, e.combo()), `"service_mode":"pickup"`,
		`"service_mode":"delivery","delivery":{"address":"Calle Inventada 123","references":"Portón azul","location":null,"expected_fee_cents":null}`, 1)
	body = strings.Replace(body, `"notes":null`, `"notes":"Tocar el timbre"`, 1)
	return strings.Replace(strings.Replace(body, `"cash"`, `"transfer"`, 1), "on_receipt", "prepay", 1)
}

// TestCustomerFollowsTheOrderWithItsLink recorre el seguimiento por HTTP contra PostgreSQL real (CU-003, ADR-0033):
//   - el enlace que mandó el celular abre su pedido, también si la primera respuesta se perdió y se repitió el envío;
//   - no trae nombre, teléfono, domicilio ni notas;
//   - la cuenta sale solo mientras al cliente le toca pagar, y es la vigente;
//   - cada cambio de la orden se ve, con una revisión mayor;
//   - un pedido en efectivo no trae la cuenta.
func TestCustomerFollowsTheOrderWithItsLink(t *testing.T) {
	e := newOrderEnv(t)
	token := trackingTokenOf(e.centro, "transferencia")
	folio := folioOf(t, e.send(e.centro, "transferencia", e.transferOrder()))
	if again := e.send(e.centro, "transferencia", e.transferOrder()); again.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("repetir el envío: %d %s", again.Code, again.Body)
	}

	got, rec := e.trackingOf(t, token)
	if got.Folio != folio || got.Status != ordering.TrackReceived || got.Revision != 1 || got.TotalCents != 13000 || got.DeliveryFeeCents != nil ||
		got.DeliveryDate != e.thursday.Format("2006-01-02") || got.ScheduledFor == nil || !got.ScheduledFor.Equal(e.thursday) || len(got.Items) != 1 || len(got.Items[0].Options) != 3 {
		t.Errorf("seguimiento = %+v", got)
	}
	if got.TransferAccount == nil || got.TransferAccount.CLABE != "000000123456789014" || got.Branch.WhatsappPhone == nil || *got.Branch.WhatsappPhone != "+523120000000" {
		t.Errorf("cuenta y WhatsApp = %+v, %+v", got.TransferAccount, got.Branch)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	for _, private := range []string{"Cliente de prueba", "+52 312 000 0000", "Calle Inventada", "Portón", "timbre", "cebolla", token, e.report.Branches["centro"].String()} {
		if strings.Contains(rec.Body.String(), private) {
			t.Errorf("el seguimiento trae %q: %s", private, rec.Body)
		}
	}
	fixed := httptest.NewRecorder()
	fixed.Header().Set("Content-Type", rec.Header().Get("Content-Type"))
	fixed.WriteHeader(rec.Code)
	fixed.Body.WriteString(strings.Replace(rec.Body.String(), folio, "CEN-20261202-001", 1))
	checkContractNormalized(t, "get-tracking-200", http.MethodGet, trackingRoute, fixed)

	// Aquí solo importa cómo se ve cada estado: se pone directo en la base, con lo que la base exige de uno que terminó.
	move := func(status string) {
		t.Helper()
		if _, err := e.db.Admin.Exec(t.Context(), `UPDATE orders SET status = $1, version = version + 1,
			ended_at = CASE WHEN $1 IN ('rejected', 'cancelled') THEN now() END, reason = CASE WHEN $1 IN ('rejected', 'cancelled') THEN 'Un motivo' END,
			ended_by = CASE WHEN $1 IN ('rejected', 'cancelled') THEN (SELECT id FROM users LIMIT 1) END WHERE folio = $2`, status, folio); err != nil {
			t.Fatal(err)
		}
	}
	for i, step := range []struct {
		status  string
		want    ordering.TrackingStatus
		account bool
	}{{"open", ordering.TrackAwaitingTransfer, true}, {"closed", ordering.TrackDelivered, false}, {"rejected", ordering.TrackRejected, false}, {"cancelled", ordering.TrackCancelled, false}} {
		move(step.status)
		if got, _ := e.trackingOf(t, token); got.Status != step.want || got.Revision != i+2 || (got.TransferAccount != nil) != step.account {
			t.Errorf("%s = %s, revisión %d, cuenta %+v", step.status, got.Status, got.Revision, got.TransferAccount)
		}
	}

	folioOf(t, e.send(e.centro, "efectivo", e.pickup(5000, e.tacos("pastor", 2))))
	if cash, _ := e.trackingOf(t, trackingTokenOf(e.centro, "efectivo")); cash.TransferAccount != nil || cash.Payment.Method != ordering.Cash {
		t.Errorf("en efectivo se enseñó la cuenta: %+v", cash)
	}

	// Otro pedido no se puede quedar con un enlace que ya existe, y no crea nada.
	stolen := strings.Replace(e.pickup(5000, e.tacos("pastor", 2)), "{", `{"tracking_token":"`+token+`",`, 1)
	if rec := e.send(e.norte, "robado", strings.Replace(stolen, "5000", "5600", 1)); rec.Code != http.StatusBadRequest || problemOf(t, rec).Errors[0].Pointer != "/tracking_token" {
		t.Errorf("un enlace repetido: %d %s", rec.Code, rec.Body)
	}
	if n := e.count(t, "SELECT count(*) FROM orders"); n != 2 {
		t.Errorf("quedaron %d órdenes, se esperaban 2", n)
	}
}

// TestTrackingLinksThatDoNotOpenAnything comprueba que un enlace mal escrito, uno que no existe y uno vencido responden
// exactamente lo mismo, para no decir cuál es cuál.
func TestTrackingLinksThatDoNotOpenAnything(t *testing.T) {
	e := newOrderEnv(t)
	token := trackingTokenOf(e.centro, "vence")
	folioOf(t, e.send(e.centro, "vence", e.pickup(5000, e.tacos("pastor", 2))))

	// Se entrega el jueves: el jueves siguiente todavía sirve, y el viernes ya no.
	e.clock.Advance(8 * 24 * time.Hour)
	e.trackingOf(t, token)
	e.clock.Advance(24 * time.Hour)
	bodies := map[string]string{}
	for name, link := range map[string]string{"vencido": token, "inexistente": trackingTokenOf(e.centro, "nadie"), "mal escrito": "MACH-20261224-001", "de otro tipo": "ums_" + token[4:], "cortado": token[:40]} {
		rec := e.call(http.MethodGet, "/v1/tracking/"+link, "")
		p := problemOf(t, rec)
		if rec.Code != http.StatusNotFound || p.Code != CodeNotFound {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
		bodies[p.Title+p.Detail] = name
	}
	if len(bodies) != 1 {
		t.Errorf("las respuestas se distinguen: %v", bodies)
	}
}

// brokenTracking es un TrackingStore cuya base no contesta.
type brokenTracking struct{}

func (brokenTracking) FindTracking(context.Context, string) (ordering.Tracking, error) {
	return ordering.Tracking{}, errors.New("la base no contesta")
}

// failingWriter es una conexión que se corta al mandar el cuerpo.
type failingWriter struct{ *httptest.ResponseRecorder }

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("se cortó la conexión") }

// TestTrackingLinkNeverReachesTheLogsOrOtherSites comprueba que el enlace, que es un secreto, no se escribe en el registro
// (ni cuando la base falla ni cuando se corta la conexión) y que la página le pide al navegador no contarlo a otros sitios.
// También que la página no se indexa ni dice de quién es el pedido.
func TestTrackingLinkNeverReachesTheLogsOrOtherSites(t *testing.T) {
	app, err := NewPedidosApp(pedidosFiles(t))
	if err != nil {
		t.Fatal(err)
	}
	m := elMachinStorefront(t)
	var log bytes.Buffer
	router := NewRouter(Deps{Version: "test", Logger: slog.New(slog.NewTextHandler(&log, nil)), Menu: m.db.Store, Storefront: m.db.Store,
		Pedidos: app, Tracking: brokenTracking{}, Now: menuNow})
	token := trackingTokenOf("x", "secreto")
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	page := get("/seguimiento/" + token)
	html := page.Body.String()
	if page.Code != http.StatusOK || page.Header().Get("Referrer-Policy") != "no-referrer" || !strings.Contains(html, `content="noindex"`) ||
		!strings.Contains(html, "<title>Tu pedido</title>") || strings.Contains(html, "og:") || strings.Contains(html, token) {
		t.Errorf("la página de seguimiento: %d %v\n%s", page.Code, page.Header(), html)
	}
	if bad := get("/seguimiento/MACH-20261224-001"); bad.Code != http.StatusNotFound || !strings.Contains(bad.Body.String(), "No encontramos esta página") {
		t.Errorf("un enlace mal escrito: %d %s", bad.Code, bad.Body)
	}

	if rec := get("/v1/tracking/" + token); rec.Code != http.StatusInternalServerError {
		t.Errorf("con la base caída: %d", rec.Code)
	}
	router.ServeHTTP(failingWriter{httptest.NewRecorder()}, httptest.NewRequest(http.MethodGet, "/seguimiento/"+token, nil))
	if !strings.Contains(log.String(), "la base no contesta") || !strings.Contains(log.String(), "se cortó la conexión") {
		t.Errorf("faltan las dos fallas en el registro: %s", log.String())
	}
	if strings.Contains(log.String(), token[4:]) {
		t.Errorf("el registro trae el enlace: %s", log.String())
	}
}
