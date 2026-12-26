package httpapi

import (
	"crypto/sha256"   // Un enlace de seguimiento distinto por llave.
	"encoding/base64" // Su forma en texto.
	"encoding/json"   // Leer las respuestas.
	"fmt"             // Armar los pedidos.
	"net/http"        // Métodos y códigos.
	"net/http/httptest"
	"strings" // Cambiar un dato del cuerpo.
	"sync"    // Envíos simultáneos.
	"testing" // Pruebas de Go.
	"time"    // Las horas elegidas.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
)

// orderEnv es la taquería con horarios los jueves y viernes de 13:00 a 14:00 en sus dos sucursales. El reloj está en un
// miércoles a las 12:00.
type orderEnv struct {
	*editorEnv
	centro, norte string    // Las rutas de cada sucursal.
	thursday      time.Time // El jueves a las 13:00 de la sucursal.
}

func newOrderEnv(t *testing.T) *orderEnv {
	t.Helper()
	e := &orderEnv{editorEnv: newEditorEnv(t)}
	e.toWednesdayNoon(t)
	e.centro, e.norte = "/v1/branches/"+e.report.Branches["centro"].String(), "/v1/branches/"+e.report.Branches["norte"].String()
	e.thursday = e.clock.Now().Add(25 * time.Hour)
	const config = `{"cutoff_time":"21:00","prep_minutes":30,"max_days_ahead":7,"payment_options":[
		{"service_mode":"pickup","method":"cash","timing":"on_receipt"},{"service_mode":"delivery","method":"transfer","timing":"prepay"}],
		"hours":[{"weekday":4,"service_mode":"pickup","starts_at":"13:00","ends_at":"14:00","slot_minutes":30},
		         {"weekday":4,"service_mode":"delivery","starts_at":"13:00","ends_at":"14:00","slot_minutes":30}],
		"transfer_account":{"bank_name":"Banco de prueba","holder_name":"Titular de prueba","clabe":"000000123456789014"},"whatsapp_phone":"+523120000000"}`
	for _, branch := range []string{e.centro, e.norte} {
		if rec := e.write(http.MethodPut, branch+"/online-ordering", config, "If-Match", `"ordering-0"`); rec.Code != http.StatusOK {
			t.Fatalf("poner los horarios: %d %s", rec.Code, rec.Body)
		}
	}
	return e
}

// id es el id que la base le dio a una llave del catálogo de ejemplo.
func (e *orderEnv) id(key string) string { return e.report.Keys.ID(key).String() }

// tacos es un artículo: tacos de una proteína, con la tortilla de siempre (no se manda, se pone sola).
func (e *orderEnv) tacos(protein string, quantity int) string {
	return fmt.Sprintf(`{"product_id":%q,"options":{%q:[%q]},"quantity":%d}`, e.id(catalogfile.ProductKey("taco")),
		e.id(catalogfile.GroupKey("taco", "protein")), e.id(catalogfile.OptionKey("taco", "protein", protein)), quantity)
}

// combo es un combo taquero con dos tacos de pastor, uno de bistec y refresco, con nota: $120.00 más $10.00 del bistec.
func (e *orderEnv) combo() string {
	option := func(o string) string { return e.id(catalogfile.OptionKey("combo_taquero", "tacos", o)) }
	return fmt.Sprintf(`{"product_id":%q,"options":{%q:[%q,%q,%q],%q:[%q]},"notes":"  Sin cebolla "}`,
		e.id(catalogfile.ProductKey("combo_taquero")), e.id(catalogfile.GroupKey("combo_taquero", "tacos")), option("pastor"), option("bistec"), option("pastor"),
		e.id(catalogfile.GroupKey("combo_taquero", "drink")), e.id(catalogfile.OptionKey("combo_taquero", "drink", "refresco")))
}

// pickup es un pedido para recoger el jueves a las 13:00, en efectivo.
func (e *orderEnv) pickup(total int, items ...string) string {
	return fmt.Sprintf(`{"service_mode":"pickup","scheduled_for":%q,"customer":{"name":" Cliente de prueba ","phone":"+52 312 000 0000"},
		"payment":{"method":"cash","timing":"on_receipt"},"notes":null,"expected_items_total_cents":%d,"items":[%s]}`,
		e.thursday.Format(time.RFC3339), total, strings.Join(items, ","))
}

// trackingTokenOf es el enlace de seguimiento de un envío: siempre el mismo para la misma sucursal y llave, como el celular,
// que lo guarda junto con el pedido y lo repite igual.
func trackingTokenOf(branch, key string) string {
	sum := sha256.Sum256([]byte(branch + key))
	return auth.PrefixTracking + base64.RawURLEncoding.EncodeToString(sum[:])
}

// send manda un pedido sin sesión, con su llave y su enlace de seguimiento (si el cuerpo no trae uno).
func (e *orderEnv) send(branch, key, body string) *httptest.ResponseRecorder {
	if !strings.Contains(body, `"tracking_token"`) {
		body = strings.Replace(body, "{", fmt.Sprintf(`{"tracking_token":%q,`, trackingTokenOf(branch, key)), 1)
	}
	return e.call(http.MethodPost, branch+"/orders", body, "Idempotency-Key", "0193a1b2-pedido-"+key)
}

// count cuenta filas con el rol administrador, que ve todas las empresas.
func (e *orderEnv) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.db.Admin.QueryRow(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// folioOf lee el folio de una orden creada.
func folioOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var o onlineOrderJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &o); err != nil || rec.Code != http.StatusCreated {
		t.Fatalf("la orden no se creó: %d %s", rec.Code, rec.Body)
	}
	return o.Folio
}

const ordersRoute = "/v1/branches/{branch_id}/orders"

// TestOnlineOrderIsCreatedOnceWithFrozenPrices recorre el envío de un pedido por HTTP contra PostgreSQL real (CU-002,
// CU-034) y guarda las respuestas para el contrato:
//   - se crea en «recibida», con su folio del día en que se recibe, los nombres, el precio, las opciones (también la que
//     se pone sola) y la nota de cada artículo;
//   - en la base quedan los artículos sin enviar a cocina, con sus impuestos, y el teléfono con sus últimos 10 dígitos;
//   - repetir el envío con la misma llave devuelve la misma orden, aunque los pedidos ya estén en pausa y el menú haya
//     cambiado; con otro contenido es un error; en otra sucursal es otra orden.
func TestOnlineOrderIsCreatedOnceWithFrozenPrices(t *testing.T) {
	e := newOrderEnv(t)
	body := e.pickup(18000, e.combo(), e.tacos("pastor", 2)) // 130.00 + 2 × 25.00.
	rec := e.send(e.centro, "uno", body)
	folio := "CEN-" + e.clock.Now().Format("20060102") + "-001"
	if got := folioOf(t, rec); got != folio {
		t.Errorf("folio = %s, se esperaba %s", got, folio)
	}
	var o onlineOrderJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &o); err != nil {
		t.Fatal(err)
	}
	if o.Status != "received" || o.TotalCents != 18000 || o.DeliveryFeeCents == nil || *o.DeliveryFeeCents != 0 || len(o.Items) != 2 ||
		o.ScheduledFor == nil || !o.ScheduledFor.Equal(e.thursday) {
		t.Errorf("orden = %+v", o)
	}
	combo, taco := o.Items[0], o.Items[1]
	if fmt.Sprint(combo.Options) != "[{Tacos (3) Pastor 2} {Tacos (3) Bistec 1} {Bebida Refresco 1}]" || combo.UnitPriceCents != 13000 ||
		combo.Notes == nil || *combo.Notes != "Sin cebolla" {
		t.Errorf("combo = %+v", combo)
	}
	if fmt.Sprint(taco.Options) != "[{Proteína Pastor 1} {Tortilla Maíz 1}]" || taco.LineTotalCents != 5000 || taco.Notes != nil {
		t.Errorf("tacos = %+v", taco)
	}
	if strings.Contains(rec.Body.String(), "312") {
		t.Errorf("la respuesta trae el teléfono: %s", rec.Body)
	}
	checkFolioFree(t, "post-orders-201", rec, folio)

	if n := e.count(t, `SELECT count(*) FROM orders WHERE folio = $1 AND channel = 'web' AND customer_name = 'Cliente de prueba'
		AND customer_phone_key = '3120000000' AND delivery_date = business_date + 1 AND menu_version > 0`, folio); n != 1 {
		t.Error("la orden no quedó guardada como se esperaba")
	}
	if n := e.count(t, `SELECT count(*) FROM order_items i JOIN order_item_taxes x ON x.order_item_id = i.id
		WHERE i.status = 'draft' AND i.tax_object_code = '02' AND i.tax_included AND x.tax_code = '002' AND x.rate_micros = 160000`); n != 2 {
		t.Errorf("artículos sin enviar y con IVA 16 %% = %d, se esperaban 2", n)
	}

	// La respuesta se perdió: mientras tanto el restaurante pausó los pedidos y se acabó el pastor. El reintento recibe
	// su orden de todos modos.
	if rec := e.write(http.MethodPost, e.centro+"/online-ordering/pause", ""); rec.Code != http.StatusOK {
		t.Fatalf("pausar: %d", rec.Code)
	}
	again := e.send(e.centro, "uno", body)
	if again.Code != http.StatusCreated || again.Header().Get("Idempotency-Replayed") != "true" || again.Body.String() != rec.Body.String() {
		t.Errorf("repetir el envío: %d %s", again.Code, again.Body)
	}
	paused := e.send(e.centro, "dos", body)
	if paused.Code != http.StatusUnprocessableEntity || problemOf(t, paused).Code != CodeOnlineOrdersPaused {
		t.Errorf("otro pedido en pausa: %d %s", paused.Code, paused.Body)
	}
	if rec := e.send(e.centro, "uno", strings.Replace(body, "Cliente", "Otra", 1)); rec.Code != http.StatusUnprocessableEntity || problemOf(t, rec).Code != CodeIdempotencyKeyReused {
		t.Errorf("la llave con otro pedido: %d %s", rec.Code, rec.Body)
	}

	// La misma llave en el norte es otra orden, con el precio propio del norte ($28.00).
	if got := folioOf(t, e.send(e.norte, "uno", e.pickup(2800, e.tacos("pastor", 1)))); !strings.HasPrefix(got, "NOR-") {
		t.Errorf("folio del norte = %s", got)
	}
	if n := e.count(t, `SELECT count(*) FROM orders`); n != 2 {
		t.Errorf("quedaron %d órdenes, se esperaban 2", n)
	}
}

// checkFolioFree guarda la respuesta para el contrato con un folio fijo: el de verdad lleva la fecha de la corrida.
func checkFolioFree(t *testing.T, name string, rec *httptest.ResponseRecorder, folio string) {
	t.Helper()
	fixed := httptest.NewRecorder()
	fixed.Header().Set("Content-Type", rec.Header().Get("Content-Type"))
	fixed.WriteHeader(rec.Code)
	fixed.Body.WriteString(strings.Replace(rec.Body.String(), folio, "CEN-20261202-001", 1))
	checkContractNormalized(t, name, http.MethodPost, ordersRoute, fixed)
}

// TestOnlineOrderIsRejectedWithWhatTheCustomerNeeds comprueba los rechazos (CU-001, CU-035), cada uno con lo que la
// pantalla necesita: el precio nuevo, los horarios vigentes o los artículos con problema. Ninguno crea nada ni gasta su
// llave o su folio: corregido, el pedido entra con la misma llave y es el número 001.
func TestOnlineOrderIsRejectedWithWhatTheCustomerNeeds(t *testing.T) {
	e := newOrderEnv(t)
	good := e.pickup(5000, e.tacos("pastor", 2))

	// El cliente vio otro total.
	rec := e.send(e.centro, "corregido", e.pickup(4800, e.tacos("pastor", 2)))
	p := problemOf(t, rec)
	if rec.Code != http.StatusConflict || p.Code != CodePriceChanged || p.Quote == nil || p.Quote.SubtotalCents != 5000 || !strings.Contains(p.Detail, "$50.00") {
		t.Errorf("precio cambiado: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-orders-price-changed-409", http.MethodPost, ordersRoute, rec)

	// Se acaba el suadero el jueves y el pastor hoy. Para el jueves, el suadero no se puede; el pastor sí.
	block := func(option, date string) {
		t.Helper()
		body := fmt.Sprintf(`{"date":%q,"until":"end_of_day","option_ids":[%q]}`, date, e.id(catalogfile.OptionKey("taco", "protein", option)))
		if rec := e.write(http.MethodPost, e.centro+"/availability-blocks", body); rec.Code != http.StatusCreated {
			t.Fatalf("agotar %s: %d %s", option, rec.Code, rec.Body)
		}
	}
	block("suadero", e.thursday.Format("2006-01-02"))
	block("pastor", e.clock.Now().Format("2006-01-02"))

	scheduled := e.thursday.Format(time.RFC3339)
	cases := []struct {
		name, body string
		code       ErrorCode
		check      func(p Problem) bool
	}{
		{"lo antes posible fuera de horario", strings.Replace(good, `"`+scheduled+`"`, "null", 1), CodeOutsideServiceHours,
			func(p Problem) bool { return p.OrderSlots != nil && len(p.OrderSlots.Modes) == 2 }},
		{"una hora que no se ofrece", strings.Replace(good, scheduled, e.thursday.Add(10*time.Minute).Format(time.RFC3339), 1), CodeOutsideServiceHours,
			func(p Problem) bool {
				return strings.Contains(p.Detail, "Las 13:10") && p.OrderSlots != nil && len(p.OrderSlots.Modes[0].Days) == 1
			}},
		{"una forma de pago que no se acepta", strings.Replace(strings.Replace(good, `"cash"`, `"transfer"`, 1), "on_receipt", "prepay", 1), CodePaymentNotAccepted,
			func(Problem) bool { return true }},
		{"dos artículos con problema", e.pickup(0, e.tacos("suadero", 1), e.tacos("pastor", 1), e.tacos("pastor", 1000)), "PRODUCT_UNAVAILABLE",
			func(p Problem) bool {
				return len(p.Errors) == 2 && strings.HasPrefix(p.Errors[0].Pointer, "/items/0/options/") && p.Errors[1].Pointer == "/items/2/quantity"
			}},
	}
	for i, tc := range cases {
		rec := e.send(e.centro, "corregido", tc.body)
		if p := problemOf(t, rec); rec.Code != http.StatusUnprocessableEntity || p.Code != tc.code || !tc.check(p) {
			t.Errorf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
		if i == 1 {
			checkContractNormalized(t, "post-orders-outside-hours-422", http.MethodPost, ordersRoute, rec)
		}
	}
	if n := e.count(t, `SELECT (SELECT count(*) FROM orders) + (SELECT count(*) FROM folio_counters)`); n != 0 {
		t.Errorf("los rechazos dejaron %d filas", n)
	}
	if got := folioOf(t, e.send(e.centro, "corregido", good)); !strings.HasSuffix(got, "-001") {
		t.Errorf("corregido, con la misma llave: folio %s", got)
	}
}

// TestOnlineOrderForDelivery comprueba un pedido a domicilio: guarda la dirección y las señas, y el envío queda por
// confirmar (nulo), no en cero.
func TestOnlineOrderForDelivery(t *testing.T) {
	e := newOrderEnv(t)
	body := strings.Replace(e.pickup(5000, e.tacos("pastor", 2)), `"service_mode":"pickup"`,
		`"service_mode":"delivery","delivery":{"address":" Calle Inventada 123 ","references":"  ","location":null,"expected_fee_cents":null}`, 1)
	body = strings.Replace(strings.Replace(body, `"cash"`, `"transfer"`, 1), "on_receipt", "prepay", 1)
	rec := e.send(e.centro, "domicilio", body)
	folio := folioOf(t, rec)
	if !strings.Contains(rec.Body.String(), `"delivery_fee_cents":null,"total_cents":5000`) {
		t.Errorf("envío por confirmar: %s", rec.Body)
	}
	checkFolioFree(t, "post-orders-delivery-201", rec, folio)
	if n := e.count(t, `SELECT count(*) FROM deliveries WHERE address_text = 'Calle Inventada 123' AND address_references IS NULL AND status = 'pending'`); n != 1 {
		t.Error("el domicilio no quedó guardado")
	}
}

// TestOnlineOrderRejectsBadData comprueba los datos inválidos: cada uno responde 400 con el campo, y sin llave o con una
// mal escrita no se lee nada más.
func TestOnlineOrderRejectsBadData(t *testing.T) {
	e := newOrderEnv(t)
	good := e.pickup(5000, e.tacos("pastor", 2))
	cases := []struct{ name, old, new, pointer string }{
		{"comer aquí no se pide en línea", `"pickup"`, `"dine_in"`, "/service_mode"},
		{"sin hora ni null", `"scheduled_for":"` + e.thursday.Format(time.RFC3339) + `",`, "", "/scheduled_for"},
		{"hora mal escrita", e.thursday.Format(time.RFC3339), "jueves", "/scheduled_for"},
		{"sin nombre", " Cliente de prueba ", "  ", "/customer/name"},
		{"teléfono corto", "+52 312 000 0000", "312 000", "/customer/phone"},
		{"teléfono con letras", "+52 312 000 0000", "312 000 0000 ext", "/customer/phone"},
		{"domicilio en un pedido para recoger", `"notes":null`, `"notes":null,"delivery":{"address":"Calle 1","references":null,"location":null,"expected_fee_cents":null}`, "/delivery"},
		{"a domicilio sin domicilio", `"pickup"`, `"delivery"`, "/delivery"},
		{"forma de pago", `"cash"`, `"card"`, "/payment/method"},
		{"cuándo paga", `"on_receipt"`, `"later"`, "/payment/timing"},
		{"nota muy larga", `"notes":null`, `"notes":"` + strings.Repeat("ñ", 201) + `"`, "/notes"},
		{"nota de un artículo muy larga", `"quantity":2`, `"quantity":2,"notes":"` + strings.Repeat("a", 201) + `"`, "/items/0/notes"},
		{"sin el total que vio", `"expected_items_total_cents":5000,`, "", "/expected_items_total_cents"},
		{"un id que no es", `[{"product_id"`, `[{"options":{"x":[]},"quantity":1},{"product_id"`, "/items/0/options/x"},
		{"sin artículos", e.tacos("pastor", 2), "", "/items"},
		{"sin enlace de seguimiento", `{"service_mode"`, `{"tracking_token":"","service_mode"`, "/tracking_token"},
		{"un enlace de otro tipo", `{"service_mode"`, `{"tracking_token":"ums_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","service_mode"`, "/tracking_token"},
		{"un campo que no existe", `"notes":null`, `"notes":null,"total":1`, "/total"},
	}
	for _, tc := range cases {
		body := strings.Replace(good, tc.old, tc.new, 1)
		if body == good {
			t.Fatalf("%s: el caso no cambió nada", tc.name)
		}
		rec := e.send(e.centro, "malo", body)
		if p := problemOf(t, rec); rec.Code != http.StatusBadRequest || len(p.Errors) != 1 || p.Errors[0].Pointer != tc.pointer {
			t.Errorf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
	}
	// Una nota de 200 caracteres sí cabe, aunque en bytes sean más.
	if rec := e.send(e.centro, "nota-justa", strings.Replace(good, `"notes":null`, `"notes":"`+strings.Repeat("ñ", 200)+`"`, 1)); rec.Code != http.StatusCreated {
		t.Errorf("nota de 200 caracteres: %d %s", rec.Code, rec.Body)
	}
	if rec := e.call(http.MethodPost, e.centro+"/orders", good); rec.Code != http.StatusBadRequest || problemOf(t, rec).Code != CodeIdempotencyKeyRequired {
		t.Errorf("sin llave: %d %s", rec.Code, rec.Body)
	}
	if rec := e.call(http.MethodPost, e.centro+"/orders", good, "Idempotency-Key", "corta"); rec.Code != http.StatusBadRequest {
		t.Errorf("llave corta: %d %s", rec.Code, rec.Body)
	}
	if rec := e.send("/v1/branches/no-es-un-id", "otra", good); rec.Code != http.StatusNotFound {
		t.Errorf("sucursal que no existe: %d %s", rec.Code, rec.Body)
	}
}

// TestSimultaneousOrders comprueba los envíos al mismo tiempo: ocho veces el mismo pedido crean una sola orden, y ocho
// pedidos distintos reciben los folios 002 a 009, sin repetir ni saltarse ninguno.
func TestSimultaneousOrders(t *testing.T) {
	e := newOrderEnv(t)
	body := e.pickup(5000, e.tacos("pastor", 2))
	const senders = 8
	send := func(key func(i int) string) map[string]int {
		recs := make([]*httptest.ResponseRecorder, senders)
		var wg sync.WaitGroup
		for i := range recs {
			wg.Go(func() { recs[i] = e.send(e.centro, key(i), body) })
		}
		wg.Wait()
		folios := map[string]int{}
		for _, rec := range recs {
			f := folioOf(t, rec)
			folios[f[len(f)-3:]]++
		}
		return folios
	}
	if got := send(func(int) string { return "la-misma" }); len(got) != 1 || got["001"] != senders {
		t.Errorf("el mismo pedido a la vez = %v", got)
	}
	if n := e.count(t, `SELECT count(*) FROM orders`); n != 1 {
		t.Errorf("se crearon %d órdenes", n)
	}
	got := send(func(i int) string { return fmt.Sprintf("distinta-%d", i) })
	for i := 2; i <= senders+1; i++ {
		if got[fmt.Sprintf("%03d", i)] != 1 {
			t.Errorf("pedidos distintos a la vez = %v; falta o se repite el %03d", got, i)
		}
	}
}
