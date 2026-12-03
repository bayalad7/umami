package httpapi

import (
	"encoding/json" // Leer las respuestas.
	"net/http"      // Métodos, códigos y cookies.
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype" // El correo y la hora del día de operación.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// deviceEnv es la API completa sobre PostgreSQL real: una empresa con dos sucursales, una administradora con
// contraseña y una cajera, para recorrer dispositivos, PIN y personal por HTTP.
type deviceEnv struct {
	*authEnv
	company, centro, norte uuid.UUID
}

// newDeviceEnv arma el entorno. La administradora (ADM en Centro y Norte) y la cajera (CAJ en Centro) entran con
// contraseña.
func newDeviceEnv(t *testing.T) *deviceEnv {
	t.Helper()
	db := storetest.New(t)
	ctx := t.Context()
	e := &deviceEnv{company: uuid.NewV7()}
	people := []struct {
		email string
		roles map[string]string // sucursal → rol
	}{
		{"admin@ejemplo.mx", map[string]string{"centro": "ADM", "norte": "ADM"}},
		{"cajera@ejemplo.mx", map[string]string{"centro": "CAJ"}},
	}
	err := db.Store.InCompany(ctx, e.company, func(q *sqlcgen.Queries) error {
		if _, err := q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: e.company, Name: "Mariscos de ejemplo"}); err != nil {
			return err
		}
		branches := map[string]uuid.UUID{}
		for _, b := range []struct{ key, name, folio string }{{"centro", "Centro", "CEN"}, {"norte", "Norte", "NOR"}} {
			row, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{CompanyID: e.company, Name: b.name, FolioPrefix: b.folio,
				Timezone: "America/Mexico_City", Currency: "MXN", BusinessDayStartsAt: pgtype.Time{Microseconds: 5 * 3600 * 1_000_000, Valid: true}})
			if err != nil {
				return err
			}
			branches[b.key] = row.ID
		}
		e.centro, e.norte = branches["centro"], branches["norte"]
		for _, p := range people {
			id := uuid.NewV7()
			if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: id, Name: p.email, Email: pgtype.Text{String: p.email, Valid: true}}); err != nil {
				return err
			}
			for key, role := range p.roles {
				m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: e.company, BranchID: branches[key], UserID: id})
				if err != nil {
					return err
				}
				if err := q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: e.company, BranchID: branches[key], MembershipID: m.ID, Role: role}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	clock := authtest.NewClock(time.Now().UTC().Truncate(time.Second))
	svc, err := auth.NewService(ctx, db.Store, db.Store, auth.NewHasher(authtest.CheapParams, 4), auth.DefaultPolicy, clock.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range people {
		if err := svc.ResetPassword(ctx, p.email, testPassword); err != nil {
			t.Fatal(err)
		}
	}
	devices := auth.NewDeviceService(svc, db.Store)
	e.authEnv = &authEnv{clock: clock, router: NewRouter(Deps{Version: "test", Logger: discardLogger(), DB: db.App, Auth: svc,
		Devices: devices, Approvals: auth.NewApprovalService(devices, db.Store), Access: db.Store,
		Limiter: auth.NewIPLimiter(1000, time.Minute, clock.Now), Now: clock.Now})}
	return e
}

// branchPath arma una ruta de la sucursal.
func branchPath(branch uuid.UUID, rest string) string {
	return "/v1/branches/" + branch.String() + rest
}

// decode lee el cuerpo JSON de una respuesta.
func decode[T any](t *testing.T, body []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("respuesta = %s: %v", body, err)
	}
	return v
}

// cookieNamed busca una cookie de la respuesta.
func cookieNamed(rec interface{ Result() *http.Response }, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// TestDeviceAndPINFlowOverHTTP recorre por HTTP, contra PostgreSQL, lo que hace un restaurante (CU-023): la
// administradora registra una tablet, la empareja con el código, da de alta a un mesero con PIN temporal; el mesero
// entra con PIN, no puede hacer nada hasta cambiarlo, lo cambia, y aun así no puede administrar; un PIN malo da
// INVALID_PIN; al dar de baja la tablet deja de servir. Guarda cada respuesta para el contrato.
func TestDeviceAndPINFlowOverHTTP(t *testing.T) {
	e := newDeviceEnv(t)
	admin := e.login(t, "admin@ejemplo.mx")

	rec := e.call(http.MethodPost, branchPath(e.centro, "/devices"), `{"name":"Tablet de sala","kind":"tablet"}`, withCookie(admin)...)
	if rec.Code != http.StatusCreated {
		t.Fatalf("registrar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-devices-201", http.MethodPost, "/v1/branches/{branch_id}/devices", rec)
	pairing := decode[devicePairingJSON](t, rec.Body.Bytes())

	rec = e.call(http.MethodGet, branchPath(e.centro, "/devices"), "", withCookie(admin)...)
	if list := decode[listJSON[deviceJSON]](t, rec.Body.Bytes()); rec.Code != http.StatusOK || len(list.Data) != 1 || list.Data[0].Paired {
		t.Fatalf("listar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-devices-200", http.MethodGet, "/v1/branches/{branch_id}/devices", rec)

	bad := e.call(http.MethodPost, "/v1/devices/pair", `{"pairing_code":"ZZZZ-ZZZZ"}`)
	if bad.Code != http.StatusUnauthorized || problemOf(t, bad).Code != CodeInvalidPairingCode {
		t.Errorf("código inventado: %d %s", bad.Code, bad.Body)
	}
	checkContract(t, "post-devices-pair-401", http.MethodPost, "/v1/devices/pair", bad)

	rec = e.call(http.MethodPost, "/v1/devices/pair", `{"pairing_code":"`+pairing.PairingCode+`"}`)
	device := cookieNamed(rec, deviceCookie)
	if rec.Code != http.StatusOK || device == nil || !device.HttpOnly || !device.Secure || device.MaxAge != deviceCookieMaxAge {
		t.Fatalf("emparejar: %d %s, cookie %+v", rec.Code, rec.Body, device)
	}
	checkContractNormalized(t, "post-devices-pair-200", http.MethodPost, "/v1/devices/pair", rec)

	rec = e.call(http.MethodPost, branchPath(e.centro, "/staff"), `{"name":"Mario","roles":["MES"],"can_take_orders":true,"pin":"4826"}`, withCookie(admin)...)
	staff := decode[staffMemberJSON](t, rec.Body.Bytes())
	if rec.Code != http.StatusCreated || !staff.PinIsTemporary {
		t.Fatalf("alta de personal: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-staff-201", http.MethodPost, "/v1/branches/{branch_id}/staff", rec)

	rec = e.call(http.MethodGet, "/v1/device", "", withCookie(device)...)
	if rec.Code != http.StatusOK {
		t.Fatalf("este dispositivo: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-device-200", http.MethodGet, "/v1/device", rec)

	rec = e.call(http.MethodGet, "/v1/device/staff", "", withCookie(device)...)
	if list := decode[listJSON[deviceStaffMemberJSON]](t, rec.Body.Bytes()); rec.Code != http.StatusOK || len(list.Data) != 1 || list.Data[0].Name != "Mario" {
		t.Fatalf("personal del dispositivo: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-device-staff-200", http.MethodGet, "/v1/device/staff", rec)

	wrong := e.call(http.MethodPost, "/v1/device/sessions", `{"user_id":"`+staff.UserID.String()+`","pin":"5937"}`, withCookie(device)...)
	if wrong.Code != http.StatusUnauthorized || problemOf(t, wrong).Code != CodeInvalidPIN {
		t.Errorf("PIN malo: %d %s", wrong.Code, wrong.Body)
	}
	checkContract(t, "post-device-sessions-401", http.MethodPost, "/v1/device/sessions", wrong)

	rec = e.call(http.MethodPost, "/v1/device/sessions", `{"user_id":"`+staff.UserID.String()+`","pin":"4826"}`, withCookie(device)...)
	temp := decode[sessionJSON](t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || temp.Kind != "pin" || !temp.MustChangePin || temp.DeviceID == nil || len(temp.Branches) != 1 {
		t.Fatalf("entrar con PIN: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-device-sessions-200", http.MethodPost, "/v1/device/sessions", rec)
	pin := sessionCookieOf(t, rec)

	blocked := e.call(http.MethodGet, branchPath(e.centro, "/devices"), "", withCookie(pin)...)
	if blocked.Code != http.StatusForbidden || problemOf(t, blocked).Code != CodePINChangeRequired {
		t.Errorf("con PIN temporal: %d %s", blocked.Code, blocked.Body)
	}
	checkContractNormalized(t, "get-devices-403-pin-change-required", http.MethodGet, "/v1/branches/{branch_id}/devices", blocked)

	rec = e.call(http.MethodPut, "/v1/device/session/pin", `{"current_pin":"4826","new_pin":"739104"}`, withCookie(pin)...)
	if changed := decode[sessionJSON](t, rec.Body.Bytes()); rec.Code != http.StatusOK || changed.MustChangePin {
		t.Fatalf("cambiar PIN: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-device-session-pin-200", http.MethodPut, "/v1/device/session/pin", rec)
	pin = sessionCookieOf(t, rec)

	if rec := e.call(http.MethodGet, branchPath(e.centro, "/devices"), "", withCookie(pin)...); rec.Code != http.StatusForbidden || problemOf(t, rec).Code != CodeForbidden {
		t.Errorf("un mesero administrando dispositivos: %d %s", rec.Code, rec.Body)
	}

	rec = e.call(http.MethodPost, branchPath(e.centro, "/devices/"+pairing.Device.ID.String()+"/revoke"), "", withCookie(admin)...)
	if revoked := decode[deviceJSON](t, rec.Body.Bytes()); rec.Code != http.StatusOK || revoked.ArchivedAt == nil {
		t.Fatalf("dar de baja: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-devices-revoke-200", http.MethodPost, "/v1/branches/{branch_id}/devices/{device_id}/revoke", rec)
	if rec := e.call(http.MethodGet, "/v1/device", "", withCookie(device)...); rec.Code != http.StatusUnauthorized {
		t.Errorf("dispositivo dado de baja: %d", rec.Code)
	}
	if rec := e.call(http.MethodGet, "/v1/auth/session", "", withCookie(pin)...); rec.Code != http.StatusUnauthorized {
		t.Errorf("la sesión de PIN sobrevivió a la baja: %d", rec.Code)
	}
}

// TestStaffAndDeviceRoutesCheckPermissionsAndBranch comprueba los permisos de las rutas nuevas: una cajera no
// registra dispositivos (403); un PIN temporal nuevo para alguien que no trabaja en la sucursal es 404; una sesión pin
// solo sirve en la sucursal de su dispositivo (otra se ve como inexistente); y el dispositivo no acepta dos
// credenciales a la vez.
func TestStaffAndDeviceRoutesCheckPermissionsAndBranch(t *testing.T) {
	e := newDeviceEnv(t)
	admin, cajera := e.login(t, "admin@ejemplo.mx"), e.login(t, "cajera@ejemplo.mx")

	if rec := e.call(http.MethodPost, branchPath(e.centro, "/devices"), `{"name":"Caja","kind":"register"}`, withCookie(cajera)...); rec.Code != http.StatusForbidden {
		t.Errorf("la cajera registró un dispositivo: %d", rec.Code)
	}
	rec := e.call(http.MethodPut, branchPath(e.centro, "/staff/"+uuid.NewV7().String()+"/pin"), `{"pin":"4826"}`, withCookie(admin)...)
	if rec.Code != http.StatusNotFound {
		t.Errorf("PIN para alguien que no existe: %d", rec.Code)
	}

	// Un administrador de Centro y Norte entra con PIN en una tablet de Centro: ahí no ve Norte.
	pairing := decode[devicePairingJSON](t, e.call(http.MethodPost, branchPath(e.centro, "/devices"), `{"name":"Tablet","kind":"tablet"}`, withCookie(admin)...).Body.Bytes())
	device := cookieNamed(e.call(http.MethodPost, "/v1/devices/pair", `{"pairing_code":"`+pairing.PairingCode+`"}`), deviceCookie)
	jefa := decode[staffMemberJSON](t, e.call(http.MethodPost, branchPath(e.centro, "/staff"), `{"name":"Jefa","roles":["ADM"],"pin":"4826"}`, withCookie(admin)...).Body.Bytes())
	// La misma persona también en Norte, con PIN temporal nuevo (el PIN es por empresa).
	if rec := e.call(http.MethodPut, branchPath(e.centro, "/staff/"+jefa.UserID.String()+"/pin"), `{"pin":"5937"}`, withCookie(admin)...); rec.Code != http.StatusNoContent {
		t.Fatalf("PIN temporal nuevo: %d %s", rec.Code, rec.Body)
	} else {
		checkContract(t, "put-staff-pin-204", http.MethodPut, "/v1/branches/{branch_id}/staff/{user_id}/pin", rec)
	}
	pin := sessionCookieOf(t, e.call(http.MethodPost, "/v1/device/sessions", `{"user_id":"`+jefa.UserID.String()+`","pin":"5937"}`, withCookie(device)...))
	pin = sessionCookieOf(t, e.call(http.MethodPut, "/v1/device/session/pin", `{"current_pin":"5937","new_pin":"739104"}`, withCookie(pin)...))
	if rec := e.call(http.MethodGet, branchPath(e.centro, "/devices"), "", withCookie(pin)...); rec.Code != http.StatusOK {
		t.Errorf("en su sucursal: %d %s", rec.Code, rec.Body)
	}
	if rec := e.call(http.MethodGet, branchPath(e.norte, "/devices"), "", withCookie(pin)...); rec.Code != http.StatusNotFound {
		t.Errorf("una sesión pin de Centro en Norte: %d", rec.Code)
	}

	both := e.call(http.MethodGet, "/v1/device", "", "Cookie", device.Name+"="+device.Value, "X-Device-Token", device.Value)
	if both.Code != http.StatusBadRequest || problemOf(t, both).Code != CodeMultipleCredentials {
		t.Errorf("dos credenciales de dispositivo: %d %s", both.Code, both.Body)
	}
}

// TestResettingAPINNeedsToManageEveryBranchOfThePerson comprueba la regla de la revisión de la 1.2.3: el PIN es de la
// empresa, así que solo lo resetea quien administra al personal en TODAS las sucursales de la persona. Un gerente que
// solo administra Norte no puede ponerle PIN a la administradora (que también trabaja en Centro), pero sí a un mesero
// que solo trabaja en Norte.
func TestResettingAPINNeedsToManageEveryBranchOfThePerson(t *testing.T) {
	e := newDeviceEnv(t)
	admin := e.login(t, "admin@ejemplo.mx")
	me := decode[sessionJSON](t, e.call(http.MethodGet, "/v1/auth/session", "", withCookie(admin)...).Body.Bytes())

	pairing := decode[devicePairingJSON](t, e.call(http.MethodPost, branchPath(e.norte, "/devices"), `{"name":"Tablet Norte","kind":"tablet"}`, withCookie(admin)...).Body.Bytes())
	device := cookieNamed(e.call(http.MethodPost, "/v1/devices/pair", `{"pairing_code":"`+pairing.PairingCode+`"}`), deviceCookie)
	gerente := decode[staffMemberJSON](t, e.call(http.MethodPost, branchPath(e.norte, "/staff"), `{"name":"Gerente","roles":["ADM"],"pin":"4826"}`, withCookie(admin)...).Body.Bytes())
	mesero := decode[staffMemberJSON](t, e.call(http.MethodPost, branchPath(e.norte, "/staff"), `{"name":"Mesero","roles":["MES"],"pin":"5937"}`, withCookie(admin)...).Body.Bytes())
	pin := sessionCookieOf(t, e.call(http.MethodPost, "/v1/device/sessions", `{"user_id":"`+gerente.UserID.String()+`","pin":"4826"}`, withCookie(device)...))
	pin = sessionCookieOf(t, e.call(http.MethodPut, "/v1/device/session/pin", `{"current_pin":"4826","new_pin":"739104"}`, withCookie(pin)...))

	rec := e.call(http.MethodPut, branchPath(e.norte, "/staff/"+me.User.ID.String()+"/pin"), `{"pin":"1357"}`, withCookie(pin)...)
	if rec.Code != http.StatusForbidden || problemOf(t, rec).Code != CodeForbidden {
		t.Errorf("el gerente de Norte le puso PIN a la administradora de Centro y Norte: %d %s", rec.Code, rec.Body)
	}
	if rec := e.call(http.MethodPut, branchPath(e.norte, "/staff/"+mesero.UserID.String()+"/pin"), `{"pin":"1357"}`, withCookie(pin)...); rec.Code != http.StatusNoContent {
		t.Errorf("PIN para un mesero solo de Norte: %d %s", rec.Code, rec.Body)
	}
	// La administradora sí administra ambas sucursales: ella sí puede.
	if rec := e.call(http.MethodPut, branchPath(e.norte, "/staff/"+gerente.UserID.String()+"/pin"), `{"pin":"2468"}`, withCookie(admin)...); rec.Code != http.StatusNoContent {
		t.Errorf("la administradora reseteando al gerente: %d %s", rec.Code, rec.Body)
	}
	// Y el reset cerró la sesión que el gerente tenía abierta con su PIN anterior.
	if rec := e.call(http.MethodGet, "/v1/auth/session", "", withCookie(pin)...); rec.Code != http.StatusUnauthorized {
		t.Errorf("la sesión del PIN anterior sigue viva tras el reset: %d", rec.Code)
	}
}
