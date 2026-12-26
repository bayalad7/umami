package httpapi

import (
	"encoding/json" // Leer las respuestas.
	"net/http"      // Métodos y códigos.
	"strings"       // Cambiar un dato del cuerpo.
	"testing"       // Pruebas de Go.
	"time"          // Mover el reloj a un miércoles al mediodía.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/ordering"
)

// TestOnlineOrderingOverHTTP recorre los horarios de los pedidos en línea por HTTP contra PostgreSQL real (CU-025,
// CU-035) y guarda cada respuesta para el contrato. El reloj está en un miércoles a las 12:00 de la sucursal:
//   - sin configurar, la sucursal no ofrece nada;
//   - la dueña guarda jueves y viernes; sin If-Match, con uno viejo o con datos malos no se guarda, y repetir la petición
//     con su misma llave responde lo mismo;
//   - el gerente puede cambiar el centro, donde es administrador, pero no el norte, donde es cajero;
//   - el cliente ve el jueves y el viernes; con el jueves cerrado, solo el viernes; en pausa, nada; y después del corte del
//     miércoles, el jueves ya no.
func TestOnlineOrderingOverHTTP(t *testing.T) {
	e := newEditorEnv(t)
	e.toWednesdayNoon(t)
	owner := withCookie(e.owner)
	thursday := e.clock.Now().AddDate(0, 0, 1).Format("2006-01-02")
	friday := e.clock.Now().AddDate(0, 0, 2).Format("2006-01-02")

	base := "/v1/branches/" + e.report.Branches["centro"].String()
	config, slots := base+"/online-ordering", base+"/order-slots"
	const configRoute, slotsRoute = "/v1/branches/{branch_id}/online-ordering", "/v1/branches/{branch_id}/order-slots"

	// days son los días que ve el cliente para recoger.
	days := func(name string) []string {
		t.Helper()
		rec := e.call(http.MethodGet, slots, "")
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
		var body orderSlotsJSON
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, m := range body.Modes {
			for _, d := range m.Days {
				out = append(out, d.Date)
			}
		}
		checkContractNormalized(t, name, http.MethodGet, slotsRoute, rec)
		return out
	}
	expectDays := func(name string, want ...string) {
		t.Helper()
		if got := days(name); strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: días = %v, se esperaba %v", name, got, want)
		}
	}

	expectDays("get-order-slots-unconfigured-200")

	rec := e.call(http.MethodGet, config, "", owner...)
	etag := rec.Header().Get("ETag")
	if rec.Code != http.StatusOK || etag != `"ordering-0"` {
		t.Fatalf("sin configurar: %d %s %s", rec.Code, etag, rec.Body)
	}
	checkContractNormalized(t, "get-online-ordering-200", http.MethodGet, configRoute, rec)

	const good = `{"cutoff_time":"21:00","prep_minutes":30,"max_days_ahead":7,
		"payment_options":[{"service_mode":"pickup","method":"cash","timing":"on_receipt"}],
		"hours":[{"weekday":4,"service_mode":"pickup","starts_at":"13:00","ends_at":"14:00","slot_minutes":30},
		         {"weekday":5,"service_mode":"pickup","starts_at":"13:00","ends_at":"14:00","slot_minutes":30}],
		"transfer_account":{"bank_name":" Banco de prueba ","holder_name":"Titular de prueba","clabe":"000000123456789014"},
		"whatsapp_phone":"+523120000000"}`
	if rec := e.write(http.MethodPut, config, good); rec.Code != http.StatusPreconditionRequired {
		t.Errorf("sin If-Match: %d %s", rec.Code, rec.Body)
	}

	// Cada cuerpo malo dice qué dato está mal.
	bad := []struct{ name, body, pointer, code string }{
		{"rangos encimados", strings.Replace(good, `"weekday":5`, `"weekday":4`, 1), "/hours/1", "HOURS_OVERLAP"},
		{"falta la hora de corte", strings.Replace(good, `"cutoff_time":"21:00",`, "", 1), "/cutoff_time", "VALIDATION_FAILED"},
		{"hora mal escrita", strings.Replace(good, `"ends_at":"14:00"`, `"ends_at":"2 pm"`, 1), "/hours/0/ends_at", "VALIDATION_FAILED"},
		{"efectivo por adelantado", strings.Replace(good, "on_receipt", "prepay", 1), "/payment_options/0/timing", "VALIDATION_FAILED"},
		{"sin forma de pago", strings.Replace(good, `{"service_mode":"pickup","method":"cash","timing":"on_receipt"}`, "", 1), "/payment_options", "VALIDATION_FAILED"},
		{"falta el día", strings.Replace(good, `"weekday":4,`, "", 1), "/hours/0/weekday", "VALIDATION_FAILED"},
		{"una CLABE con un dígito cambiado", strings.Replace(good, "9014", "9015", 1), "/transfer_account/clabe", "VALIDATION_FAILED"},
		{"cuenta sin titular", strings.Replace(good, "Titular de prueba", "", 1), "/transfer_account/holder_name", "VALIDATION_FAILED"},
		{"WhatsApp sin código de país", strings.Replace(good, "+52", "", 1), "/whatsapp_phone", "VALIDATION_FAILED"},
		// No mandarlos no puede borrar la cuenta sin querer: para quitarla se manda null.
		{"sin la cuenta ni null", strings.Replace(good, `"transfer_account":{"bank_name":" Banco de prueba ","holder_name":"Titular de prueba","clabe":"000000123456789014"},`, "", 1), "/transfer_account", "VALIDATION_FAILED"},
		{"sin el WhatsApp ni null", strings.Replace(good, `,
		"whatsapp_phone":"+523120000000"`, "", 1), "/whatsapp_phone", "VALIDATION_FAILED"},
		{"cuerpo vacío", `{}`, "/cutoff_time", "VALIDATION_FAILED"},
	}
	for i, tc := range bad {
		rec := e.write(http.MethodPut, config, tc.body, "If-Match", etag)
		p := problemOf(t, rec)
		if rec.Code != http.StatusBadRequest || len(p.Errors) == 0 || p.Errors[0].Pointer != tc.pointer || string(p.Errors[0].Code) != tc.code {
			t.Errorf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
		if i == 0 {
			checkContractNormalized(t, "put-online-ordering-400", http.MethodPut, configRoute, rec)
		}
	}

	key := "0193a1b2-horarios-del-centro"
	save := append(withCookie(e.owner), "If-Match", etag, "Idempotency-Key", key)
	rec = e.call(http.MethodPut, config, good, save...)
	if rec.Code != http.StatusOK || rec.Header().Get("ETag") != `"ordering-1"` {
		t.Fatalf("guardar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-online-ordering-200", http.MethodPut, configRoute, rec)
	if again := e.call(http.MethodPut, config, good, save...); again.Header().Get("Idempotency-Replayed") != "true" || again.Body.String() != rec.Body.String() {
		t.Errorf("repetir con la misma llave: %d %s", again.Code, again.Body)
	}
	for _, old := range []string{etag, `"otra-cosa"`} {
		rec := e.write(http.MethodPut, config, good, "If-Match", old)
		if rec.Code != http.StatusPreconditionFailed || problemOf(t, rec).Code != CodeEditConflict {
			t.Errorf("If-Match %s: %d %s", old, rec.Code, rec.Body)
		}
	}

	expectDays("get-order-slots-200", thursday, friday)

	// Cerrar el jueves, con motivo; un día pasado o una fecha mal escrita, no.
	closed := config + "/closed-days/"
	const closedRoute = "/v1/branches/{branch_id}/online-ordering/closed-days/{date}"
	rec = e.write(http.MethodPut, closed+thursday, `{"reason":" Inventario "}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"reason":"Inventario"`) || rec.Header().Get("ETag") != `"ordering-1"` {
		t.Errorf("cerrar el jueves: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-closed-day-200", http.MethodPut, closedRoute, rec)
	yesterday := e.clock.Now().AddDate(0, 0, -1).Format("2006-01-02")
	for name, body := range map[string][2]string{"un día pasado": {yesterday, `{"reason":null}`}, "una fecha mal escrita": {"jueves", `{"reason":null}`},
		"sin motivo ni null": {friday, `{}`}, "un motivo muy largo": {friday, `{"reason":"` + strings.Repeat("a", 121) + `"}`}} {
		if rec := e.write(http.MethodPut, closed+body[0], body[1]); rec.Code != http.StatusBadRequest {
			t.Errorf("cerrar %s: %d %s", name, rec.Code, rec.Body)
		}
	}
	expectDays("get-order-slots-closed-day-200", friday)
	rec = e.write(http.MethodDelete, closed+thursday, "")
	if rec.Code != http.StatusOK {
		t.Errorf("abrir el jueves: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "delete-closed-day-200", http.MethodDelete, closedRoute, rec)
	// Quién lo abrió queda registrado (updated_by), no solo quién lo cerró.
	var by string
	if err := e.db.Admin.QueryRow(t.Context(), `SELECT u.email FROM closed_days d JOIN users u ON u.id = d.updated_by
		WHERE d.archived_at IS NOT NULL`).Scan(&by); err != nil || by != "duena@taqueria.example" {
		t.Errorf("abrió el jueves: %q (%v)", by, err)
	}
	if rec := e.write(http.MethodDelete, closed+thursday, ""); rec.Code != http.StatusNotFound {
		t.Errorf("abrir un día abierto: %d %s", rec.Code, rec.Body)
	}

	// Pausar, dos veces, y reanudar.
	for range 2 {
		rec = e.write(http.MethodPost, config+"/pause", "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"paused":true`) {
			t.Fatalf("pausar: %d %s", rec.Code, rec.Body)
		}
	}
	checkContractNormalized(t, "post-online-ordering-pause-200", http.MethodPost, configRoute+"/pause", rec)
	expectDays("get-order-slots-paused-200")
	rec = e.write(http.MethodPost, config+"/resume", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"paused":false`) {
		t.Errorf("reanudar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-online-ordering-resume-200", http.MethodPost, configRoute+"/resume", rec)

	// El gerente: administrador en el centro, cajero en el norte.
	manager := withCookie(e.login(t, "gerente@taqueria.example"))
	if rec := e.call(http.MethodGet, config, "", manager...); rec.Code != http.StatusOK {
		t.Errorf("el gerente en el centro: %d %s", rec.Code, rec.Body)
	}
	north := "/v1/branches/" + e.report.Branches["norte"].String() + "/online-ordering"
	if rec := e.call(http.MethodPost, north+"/pause", "", append(manager, "Idempotency-Key", "0193a1b2-gerente-norte")...); rec.Code != http.StatusForbidden {
		t.Errorf("el gerente pausa el norte: %d %s", rec.Code, rec.Body)
	}
	if rec := e.call(http.MethodGet, config, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("sin sesión: %d", rec.Code)
	}
	for _, id := range []string{uuid.NewV7().String(), "no-es-un-id"} {
		if rec := e.call(http.MethodGet, "/v1/branches/"+id+"/order-slots", ""); rec.Code != http.StatusNotFound {
			t.Errorf("horarios de la sucursal %s: %d", id, rec.Code)
		}
	}

	// A las 21:00 del miércoles, el jueves ya no se ofrece.
	e.clock.Advance(9 * time.Hour)
	expectDays("get-order-slots-after-cutoff-200", friday)
	// …y la respuesta dice por qué y desde cuándo se puede otra vez: cuando empieza el jueves, a las 05:00.
	var body orderSlotsJSON
	if err := json.Unmarshal(e.call(http.MethodGet, slots, "").Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	missing := body.Modes[0].UnavailableDays
	if len(missing) != 1 || missing[0].Date != thursday || missing[0].Reason != ordering.PastCutoff || missing[0].AvailableFrom == nil ||
		!missing[0].AvailableFrom.Equal(e.clock.Now().Add(8*time.Hour)) || body.CutoffTime == nil || body.CutoffTime.String() != "21:00" {
		t.Errorf("por qué falta el jueves: %+v (corte %v)", missing, body.CutoffTime)
	}
}
