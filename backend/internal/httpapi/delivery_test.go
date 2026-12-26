package httpapi

import (
	"encoding/json" // Leer las respuestas.
	"fmt"           // Armar los cuerpos.
	"net/http"      // Métodos y códigos.
	"net/http/httptest"
	"strings" // Cambiar un dato del cuerpo.
	"testing" // Pruebas de Go.
	"time"    // La hora a la que se apaga la lluvia.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/delivery"
)

// taqueriaRates es el tarifario de contracts/examples/delivery/taqueria.json: hasta 8 km, con lluvia por una hora.
const taqueriaRates = `{"origin":{"lat":32.5,"lng":-117},"street_factor_permille":1400,"max_km":8,"rain_minutes":60,
	"normal":{"bands":[{"up_to_km":3,"price_cents":2500},{"up_to_km":6,"price_cents":4500}],"extra_km_cents":1200},
	"rain":{"bands":[{"up_to_km":4,"price_cents":4000},{"up_to_km":6,"price_cents":6000}],"extra_km_cents":1800}}`

// Destinos de los mismos casos: a 7 784 m (8 km: $69.00, o $96.00 con lluvia) y a 9 341 m (más lejos que el máximo).
const near, far = `{"lat":32.55,"lng":-117}`, `{"lat":32.56,"lng":-117}`

// quoteOf lee la cotización del envío de una respuesta 200.
func quoteOf(t *testing.T, rec *httptest.ResponseRecorder) deliveryQuoteJSON {
	t.Helper()
	var q deliveryQuoteJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &q); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("cotizar el envío: %d %s", rec.Code, rec.Body)
	}
	return q
}

// TestDeliveryRatesOverHTTP recorre el tarifario por HTTP contra PostgreSQL real (CU-017) y guarda cada respuesta para el
// contrato:
//   - sin configurar, todo envío queda por confirmar;
//   - la dueña guarda el tarifario; sin If-Match, con uno viejo o con datos malos no se guarda;
//   - el cliente, sin sesión, ve el costo a cada punto y la página pública trae la ubicación de la sucursal;
//   - quien es cajero enciende la lluvia pero no ve el tarifario (los demás roles: identity/permissions_test.go);
//   - la lluvia solo sube el envío de hoy y se apaga sola a su hora.
func TestDeliveryRatesOverHTTP(t *testing.T) {
	e := newEditorEnv(t)
	e.toWednesdayNoon(t)
	owner := withCookie(e.owner)
	base := "/v1/branches/" + e.report.Branches["centro"].String()
	const route = "/v1/branches/{branch_id}"
	settings, quotes, rain := base+"/delivery-settings", base+"/delivery-quotes", base+"/rain-rate"
	quote := func(body string) *httptest.ResponseRecorder { return e.call(http.MethodPost, quotes, body) }
	at := func(point string) string { return `{"location":` + point + `}` }

	rec := quote(at(near))
	if q := quoteOf(t, rec); q.FeeCents != nil || q.DistanceM != nil || q.Rate != nil || q.PendingReason == nil || *q.PendingReason != delivery.NotConfigured {
		t.Errorf("sin tarifario: %s", rec.Body)
	}
	checkContractNormalized(t, "post-delivery-quotes-unconfigured-200", http.MethodPost, route+"/delivery-quotes", rec)

	rec = e.call(http.MethodGet, settings, "", owner...)
	etag := rec.Header().Get("ETag")
	if rec.Code != http.StatusOK || etag != `"delivery-0"` || !strings.Contains(rec.Body.String(), `"origin":null`) {
		t.Fatalf("sin configurar: %d %s %s", rec.Code, etag, rec.Body)
	}
	checkContractNormalized(t, "get-delivery-settings-unconfigured-200", http.MethodGet, route+"/delivery-settings", rec)
	rec = e.write(http.MethodPost, rain+"/activate", "")
	if rec.Code != http.StatusUnprocessableEntity || problemOf(t, rec).Code != CodeRainRateNotConfigured {
		t.Errorf("lluvia sin tabla: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-rain-rate-activate-422", http.MethodPost, route+"/rain-rate/activate", rec)

	if rec := e.write(http.MethodPut, settings, taqueriaRates); rec.Code != http.StatusPreconditionRequired {
		t.Errorf("sin If-Match: %d %s", rec.Code, rec.Body)
	}
	bad := []struct{ name, old, new, pointer, code string }{
		{"renglón que no avanza", `"up_to_km":6,"price_cents":4500`, `"up_to_km":3,"price_cents":4500`, "/normal/bands/1/up_to_km", "BANDS_NOT_ASCENDING"},
		{"sin renglones", `[{"up_to_km":3,"price_cents":2500},{"up_to_km":6,"price_cents":4500}]`, `[]`, "/normal/bands", "VALIDATION_FAILED"},
		{"factor imposible", `1400`, `140`, "/street_factor_permille", "VALIDATION_FAILED"},
		{"falta la distancia máxima", `"max_km":8,`, ``, "/max_km", "VALIDATION_FAILED"},
		{"falta un precio", `,"price_cents":6000`, ``, "/rain/bands/1/price_cents", "VALIDATION_FAILED"},
		{"origen fuera del globo", `"lat":32.5`, `"lat":132.5`, "/origin", "VALIDATION_FAILED"},
		{"origen a medias", `,"lng":-117`, ``, "/origin", "VALIDATION_FAILED"},
		{"un campo que no existe dentro de la lluvia", `"extra_km_cents":1800`, `"extra_km_cents":1800,"gratis":true`, "/gratis", "VALIDATION_FAILED"},
	}
	for i, tc := range bad {
		body := strings.Replace(taqueriaRates, tc.old, tc.new, 1)
		if body == taqueriaRates {
			t.Fatalf("%s: el caso no cambió nada", tc.name)
		}
		rec := e.write(http.MethodPut, settings, body, "If-Match", etag)
		if p := problemOf(t, rec); rec.Code != http.StatusBadRequest || len(p.Errors) != 1 || p.Errors[0].Pointer != tc.pointer || string(p.Errors[0].Code) != tc.code {
			t.Errorf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
		if i == 0 {
			checkContractNormalized(t, "put-delivery-settings-400", http.MethodPut, route+"/delivery-settings", rec)
		}
	}
	rec = e.write(http.MethodPut, settings, taqueriaRates, "If-Match", etag)
	if rec.Code != http.StatusOK || rec.Header().Get("ETag") != `"delivery-1"` {
		t.Fatalf("guardar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-delivery-settings-200", http.MethodPut, route+"/delivery-settings", rec)
	for _, old := range []string{etag, `"ordering-1"`} {
		if rec := e.write(http.MethodPut, settings, taqueriaRates, "If-Match", old); rec.Code != http.StatusPreconditionFailed || problemOf(t, rec).Code != CodeEditConflict {
			t.Errorf("If-Match %s: %d %s", old, rec.Code, rec.Body)
		}
	}

	rec = quote(at(near))
	if q := quoteOf(t, rec); q.FeeCents == nil || *q.FeeCents != 6900 || *q.DistanceM != 7784 || *q.ChargedKm != 8 || *q.Rate != delivery.Normal || q.PendingReason != nil {
		t.Errorf("a 8 km: %s", rec.Body)
	}
	checkContractNormalized(t, "post-delivery-quotes-200", http.MethodPost, route+"/delivery-quotes", rec)
	rec = quote(at(far))
	if q := quoteOf(t, rec); q.FeeCents != nil || q.PendingReason == nil || *q.PendingReason != delivery.BeyondMaxDistance || *q.ChargedKm != 9 {
		t.Errorf("a 9 km: %s", rec.Body)
	}
	checkContractNormalized(t, "post-delivery-quotes-beyond-200", http.MethodPost, route+"/delivery-quotes", rec)
	yesterday := e.clock.Now().AddDate(0, 0, -1).Format("2006-01-02")
	for name, tc := range map[string][2]string{"sin ubicación": {`{}`, "/location"}, "ubicación null": {`{"location":null}`, "/location"},
		"fuera del globo": {at(`{"lat":32.5,"lng":-200}`), "/location"}, "sin longitud": {at(`{"lat":0}`), "/location"},
		"día pasado": {`{"location":` + near + `,"date":"` + yesterday + `"}`, "/date"}} {
		if p := problemOf(t, quote(tc[0])); p.Status != http.StatusBadRequest || p.Errors[0].Pointer != tc[1] {
			t.Errorf("%s: %+v", name, p)
		}
	}
	if rec := e.call(http.MethodPost, "/v1/branches/"+uuid.NewV7().String()+"/delivery-quotes", at(near)); rec.Code != http.StatusNotFound {
		t.Errorf("sucursal que no existe: %d", rec.Code)
	}

	// Quién puede qué. El gerente es administrador en el centro y cajero en el norte.
	manager := withCookie(e.login(t, "gerente@taqueria.example"))
	north := "/v1/branches/" + e.report.Branches["norte"].String()
	if rec := e.call(http.MethodGet, settings, "", manager...); rec.Code != http.StatusOK {
		t.Errorf("el gerente ve el tarifario del centro: %d", rec.Code)
	}
	if rec := e.call(http.MethodGet, north+"/delivery-settings", "", manager...); rec.Code != http.StatusForbidden {
		t.Errorf("como cajero ve el tarifario del norte: %d", rec.Code)
	}
	if rec := e.call(http.MethodGet, north+"/rain-rate", "", manager...); rec.Code != http.StatusOK {
		t.Errorf("como cajero ve la lluvia del norte: %d %s", rec.Code, rec.Body)
	}
	// Encenderla sí puede: responde que falta la tabla de lluvia (422), no que le falte permiso (403).
	if rec := e.call(http.MethodPost, north+"/rain-rate/activate", "", append(manager, "Idempotency-Key", "0193a1b2-lluvia-del-norte")...); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("como cajero enciende la lluvia del norte: %d %s", rec.Code, rec.Body)
	}
	if rec := e.call(http.MethodGet, rain, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("la lluvia sin sesión: %d", rec.Code)
	}

	// La lluvia: sube el envío de hoy, no el de mañana, y se apaga sola al cumplir su hora.
	rec = e.write(http.MethodPost, rain+"/activate", "")
	var on rainRateJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &on); err != nil || !on.Active || on.RainUntil == nil || !on.RainUntil.Equal(e.clock.Now().Add(time.Hour)) {
		t.Errorf("encender: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-rain-rate-activate-200", http.MethodPost, route+"/rain-rate/activate", rec)
	var by string
	if err := e.db.Admin.QueryRow(t.Context(), `SELECT u.email FROM delivery_settings d JOIN users u ON u.id = d.rain_changed_by`).Scan(&by); err != nil || by != "duena@taqueria.example" {
		t.Errorf("la encendió %q (%v)", by, err)
	}
	fee := func(body string) int64 {
		t.Helper()
		rec := quote(body)
		if q := quoteOf(t, rec); q.FeeCents != nil {
			return *q.FeeCents
		}
		return -1
	}
	tomorrow := fmt.Sprintf(`{"location":%s,"date":%q}`, near, e.clock.Now().AddDate(0, 0, 1).Format("2006-01-02"))
	if today, other := fee(at(near)), fee(tomorrow); today != 9600 || other != 6900 {
		t.Errorf("con lluvia: hoy %d y mañana %d; se esperaban 9600 y 6900", today, other)
	}
	e.clock.Advance(time.Hour)
	if got := fee(at(near)); got != 6900 {
		t.Errorf("una hora después nadie la apagó y cobra %d", got)
	}
	e.owner = e.login(t, "duena@taqueria.example") // Tras una hora sin usarse, su sesión también terminó.
	rec = e.call(http.MethodGet, rain, "", withCookie(e.owner)...)
	if !strings.Contains(rec.Body.String(), `"active":false,"rain_until":null`) {
		t.Errorf("una hora después: %s", rec.Body)
	}
	checkContractNormalized(t, "get-rain-rate-200", http.MethodGet, route+"/rain-rate", rec)

	// Encender y apagar a mano.
	e.write(http.MethodPost, rain+"/activate", "")
	rec = e.write(http.MethodPost, rain+"/deactivate", "")
	if rec.Code != http.StatusOK || fee(at(near)) != 6900 {
		t.Errorf("apagar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-rain-rate-deactivate-200", http.MethodPost, route+"/rain-rate/deactivate", rec)
}

// deliveryOrder es un pedido a domicilio de dos tacos ($50.00) con la ubicación y el envío que vio el cliente.
func (e *orderEnv) deliveryOrder(total int, location, fee string) string {
	body := strings.Replace(e.pickup(total, e.tacos("pastor", 2)), `"service_mode":"pickup"`,
		`"service_mode":"delivery","delivery":{"address":"Calle Inventada 123","references":null,"location":`+location+`,"expected_fee_cents":`+fee+`}`, 1)
	return strings.Replace(strings.Replace(body, `"cash"`, `"transfer"`, 1), "on_receipt", "prepay", 1)
}

// TestOnlineOrderChargesTheDeliveryFeeTheCustomerSaw comprueba el envío dentro de la orden (CU-001, CU-033):
//   - con el envío correcto se crea, y guarda la ubicación, la distancia, los kilómetros y la tarifa;
//   - si el envío o el total son otros, no se crea nada y se dice cuánto cuestan ahora, juntos si cambiaron los dos;
//   - sin ubicación o demasiado lejos, se crea con el envío por confirmar;
//   - repetir el envío no lo vuelve a calcular, aunque el tarifario ya sea otro.
func TestOnlineOrderChargesTheDeliveryFeeTheCustomerSaw(t *testing.T) {
	e := newOrderEnv(t)
	if rec := e.write(http.MethodPut, e.centro+"/delivery-settings", taqueriaRates, "If-Match", `"delivery-0"`); rec.Code != http.StatusOK {
		t.Fatalf("guardar el tarifario: %d %s", rec.Code, rec.Body)
	}

	rec := e.send(e.centro, "envio", e.deliveryOrder(5000, near, "4500"))
	p := problemOf(t, rec)
	if rec.Code != http.StatusConflict || p.Code != CodeDeliveryFeeChanged || p.Quote != nil || p.DeliveryQuote == nil || *p.DeliveryQuote.FeeCents != 6900 || !strings.Contains(p.Detail, "$69.00") {
		t.Errorf("vio otro envío: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-orders-delivery-fee-changed-409", http.MethodPost, ordersRoute, rec)
	rec = e.send(e.centro, "envio", e.deliveryOrder(4800, near, "4500"))
	if p := problemOf(t, rec); rec.Code != http.StatusConflict || p.Code != CodePriceChanged || p.Quote == nil || p.DeliveryQuote == nil {
		t.Errorf("cambiaron los dos: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-orders-price-and-fee-changed-409", http.MethodPost, ordersRoute, rec)
	rec = e.send(e.centro, "envio", e.deliveryOrder(4800, near, "6900"))
	if p := problemOf(t, rec); p.Code != CodePriceChanged || p.DeliveryQuote != nil {
		t.Errorf("solo cambió el precio: %s", rec.Body)
	}
	rec = e.send(e.centro, "envio", e.deliveryOrder(5000, near, "null"))
	if p := problemOf(t, rec); p.Code != CodeDeliveryFeeChanged {
		t.Errorf("vio «Por confirmar» y ya hay precio: %d %s", rec.Code, rec.Body)
	}
	rec = e.send(e.centro, "envio", e.deliveryOrder(5000, far, "6900"))
	if p := problemOf(t, rec); p.Code != CodeDeliveryFeeChanged || p.DeliveryQuote.FeeCents != nil || !strings.Contains(p.Detail, "por confirmar") {
		t.Errorf("vio un precio y queda por confirmar: %d %s", rec.Code, rec.Body)
	}

	// Datos malos del domicilio: cada uno señala su campo y no crea nada.
	good := e.deliveryOrder(5000, near, "6900")
	for _, tc := range []struct{ name, old, new, pointer string }{
		{"sin decir la ubicación", `"location":` + near + `,`, ``, "/delivery/location"},
		{"ubicación fuera del globo", `"lat":32.55`, `"lat":91`, "/delivery/location"},
		{"sin decir el envío que vio", `,"expected_fee_cents":6900`, ``, "/delivery/expected_fee_cents"},
		{"envío negativo", `6900`, `-1`, "/delivery/expected_fee_cents"},
		{"un envío sin ubicación", near, `null`, "/delivery/expected_fee_cents"},
	} {
		body := strings.Replace(good, tc.old, tc.new, 1)
		if body == good {
			t.Fatalf("%s: el caso no cambió nada", tc.name)
		}
		rec := e.send(e.centro, "envio", body)
		if p := problemOf(t, rec); rec.Code != http.StatusBadRequest || len(p.Errors) != 1 || p.Errors[0].Pointer != tc.pointer {
			t.Errorf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM orders`); n != 0 {
		t.Errorf("los rechazos crearon %d órdenes", n)
	}

	body := good
	rec = e.send(e.centro, "envio", body)
	folio := folioOf(t, rec)
	if !strings.Contains(rec.Body.String(), `"items_total_cents":5000,"delivery_fee_cents":6900,"total_cents":11900`) {
		t.Errorf("la orden = %s", rec.Body)
	}
	checkFolioFree(t, "post-orders-delivery-fee-201", rec, folio)
	if n := e.count(t, `SELECT count(*) FROM deliveries WHERE address_lat = 32.55 AND address_lng = -117 AND distance_m = 7784
		AND charged_km = 8 AND rate_kind = 'normal'`); n != 1 {
		t.Error("la entrega no guardó de dónde salió su envío")
	}

	// El restaurante cambia el tarifario y el cliente repite: es la misma orden, con el envío que aceptó.
	if rec := e.write(http.MethodPut, e.centro+"/delivery-settings", strings.Replace(taqueriaRates, "4500", "9900", 1), "If-Match", `"delivery-1"`); rec.Code != http.StatusOK {
		t.Fatalf("cambiar el tarifario: %d %s", rec.Code, rec.Body)
	}
	if again := e.send(e.centro, "envio", body); again.Code != http.StatusCreated || again.Body.String() != rec.Body.String() {
		t.Errorf("repetir: %d %s", again.Code, again.Body)
	}

	// Por confirmar: sin ubicación, y más lejos de lo que lleva (esa sí guarda la distancia).
	for key, location := range map[string]string{"sin-mapa": "null", "lejos": far} {
		rec := e.send(e.centro, key, e.deliveryOrder(5000, location, "null"))
		folioOf(t, rec)
		if !strings.Contains(rec.Body.String(), `"delivery_fee_cents":null,"total_cents":5000`) {
			t.Errorf("%s: %s", key, rec.Body)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM deliveries WHERE (address_lat IS NULL AND distance_m IS NULL) OR charged_km = 9`); n != 2 {
		t.Errorf("entregas por confirmar = %d, se esperaban 2", n)
	}
}

// TestDeliveryQuoteDoesNotLeaveTheLocationInTheLogs comprueba que la ubicación del cliente, un dato personal, no aparece
// en la dirección de la petición ni en la del error.
func TestDeliveryQuoteDoesNotLeaveTheLocationInTheLogs(t *testing.T) {
	e := newEditorEnv(t)
	rec := e.call(http.MethodPost, "/v1/branches/"+e.report.Branches["centro"].String()+"/delivery-quotes", `{"location":{"lat":32.123456,"lng":-190}}`)
	if rec.Code != http.StatusBadRequest || strings.Contains(rec.Body.String(), "32.123456") {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}
