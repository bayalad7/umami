package auth_test

import (
	"errors"    // errors.Is y errors.As.
	"net/netip" // La IP de las peticiones.
	"sync"      // Intentos en paralelo.
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype" // La hora del día de operación.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// Estas pruebas recorren dispositivos, PIN y personal contra PostgreSQL real (store.Store cumple DeviceRepository):
// las reglas viven en auth, pero los bloqueos y el canje del código dependen de que la base cuente bien.

// deviceWorld es una empresa con su sucursal, una administradora (sesión con contraseña) y el servicio.
type deviceWorld struct {
	db      *storetest.DB
	svc     *auth.Service
	devices *auth.DeviceService
	clock   *authtest.Clock
	hasher  *countingHasher
	company uuid.UUID
	branch  uuid.UUID
	admin   auth.Principal
	req     auth.RequestInfo
}

// newDeviceWorld arma el mundo de prueba de una empresa.
func newDeviceWorld(t *testing.T, db *storetest.DB, name, folio string) *deviceWorld {
	t.Helper()
	ctx := t.Context()
	w := &deviceWorld{db: db, clock: authtest.NewClock(time.Date(2026, 12, 2, 19, 40, 0, 0, time.UTC)),
		hasher: &countingHasher{Hasher: auth.NewHasher(authtest.CheapParams, 4)}, company: uuid.NewV7(),
		req: auth.RequestInfo{IP: netip.MustParseAddr("192.0.2.20"), UserAgent: "prueba"}}
	adminID := uuid.NewV7()
	err := db.Store.InCompany(ctx, w.company, func(q *sqlcgen.Queries) error {
		if _, err := q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: w.company, Name: name}); err != nil {
			return err
		}
		b, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{CompanyID: w.company, Name: "Centro", FolioPrefix: folio,
			Timezone: "America/Mexico_City", Currency: "MXN", BusinessDayStartsAt: pgtype.Time{Microseconds: 5 * 3600 * 1_000_000, Valid: true}})
		if err != nil {
			return err
		}
		w.branch = b.ID
		if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: adminID, Name: "Ana"}); err != nil {
			return err
		}
		m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: w.company, BranchID: b.ID, UserID: adminID})
		if err != nil {
			return err
		}
		return q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: w.company, BranchID: b.ID, MembershipID: m.ID, Role: "ADM"})
	})
	if err != nil {
		t.Fatal(err)
	}
	w.svc, err = auth.NewService(ctx, db.Store, db.Store, w.hasher, auth.DefaultPolicy, w.clock.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.devices = auth.NewDeviceService(w.svc, db.Store)
	w.admin = auth.Principal{Kind: auth.KindPassword, UserID: adminID, CompanyID: &w.company}
	return w
}

// pairedDevice registra y empareja un dispositivo; devuelve su principal (como lo vería el middleware) y su token.
func (w *deviceWorld) pairedDevice(t *testing.T, kind auth.DeviceKind) (auth.DevicePrincipal, string) {
	t.Helper()
	ctx := t.Context()
	_, code, _, err := w.devices.CreateDevice(ctx, w.admin, w.branch, "Tablet de sala", kind)
	if err != nil {
		t.Fatal(err)
	}
	_, token, err := w.devices.Pair(ctx, code, w.req)
	if err != nil {
		t.Fatal(err)
	}
	dp, _, err := w.devices.Authenticate(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	return dp, token
}

// staff da de alta a alguien con PIN temporal.
func (w *deviceWorld) staff(t *testing.T, name, pin string) uuid.UUID {
	t.Helper()
	m, err := w.devices.CreateStaff(t.Context(), w.admin, w.branch, name, []string{"MES"}, true, pin, w.req)
	if err != nil {
		t.Fatal(err)
	}
	return m.UserID
}

// pinLogin entra con PIN leyendo la pausa del dispositivo como lo hace el middleware.
func (w *deviceWorld) pinLogin(t *testing.T, token string, userID uuid.UUID, pin string) (auth.Issued, error) {
	t.Helper()
	dp, paused, err := w.devices.Authenticate(t.Context(), token)
	if err != nil {
		t.Fatal(err)
	}
	return w.devices.PINLogin(t.Context(), dp, paused, userID, pin, w.req)
}

// TestPairingCodeIsSingleUseAndExpires comprueba el emparejamiento (ADR-0026 §5): el código sirve una sola vez, vence
// a los 10 minutos, uno nuevo anula el anterior sin usar, y se acepta escrito en minúsculas y sin guion.
func TestPairingCodeIsSingleUseAndExpires(t *testing.T) {
	w := newDeviceWorld(t, storetest.New(t), "Mariscos A", "AAA")
	ctx := t.Context()
	dev, code, expires, err := w.devices.CreateDevice(ctx, w.admin, w.branch, "Tablet de sala", auth.DeviceTablet)
	if err != nil || dev.Paired || !expires.Equal(w.clock.Now().Add(10*time.Minute)) {
		t.Fatalf("CreateDevice: %+v, vence %v, %v", dev, expires, err)
	}
	// Uno nuevo anula el anterior.
	_, second, _, err := w.devices.NewPairingCode(ctx, w.admin, w.branch, dev.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.devices.Pair(ctx, code, w.req); !errors.Is(err, auth.ErrInvalidPairingCode) {
		t.Errorf("el código anterior todavía sirve: %v", err)
	}
	// En minúsculas y sin guion.
	det, token, err := w.devices.Pair(ctx, " "+second[:4]+second[5:]+" ", w.req)
	if err != nil || det.Device.ID != dev.ID || !det.Device.Paired || det.CompanyName != "Mariscos A" || det.BranchName != "Centro" {
		t.Fatalf("Pair: %+v, %v", det, err)
	}
	if _, _, err := w.devices.Authenticate(ctx, token); err != nil {
		t.Errorf("el token del dispositivo no sirve: %v", err)
	}
	if _, _, err := w.devices.Pair(ctx, second, w.req); !errors.Is(err, auth.ErrInvalidPairingCode) {
		t.Errorf("el código sirvió dos veces: %v", err)
	}
	_, third, _, _ := w.devices.NewPairingCode(ctx, w.admin, w.branch, dev.ID)
	w.clock.Advance(10 * time.Minute)
	if _, _, err := w.devices.Pair(ctx, third, w.req); !errors.Is(err, auth.ErrInvalidPairingCode) {
		t.Errorf("un código vencido sirvió: %v", err)
	}
}

// TestRepairingAndRevokingEndTheDeviceAndItsSessions comprueba que volver a emparejar anula el token anterior y cierra
// las sesiones del dispositivo, y que darlo de baja hace lo mismo y ya no deja emitir códigos.
func TestRepairingAndRevokingEndTheDeviceAndItsSessions(t *testing.T) {
	w := newDeviceWorld(t, storetest.New(t), "Mariscos A", "AAA")
	ctx := t.Context()
	dp, oldToken := w.pairedDevice(t, auth.DeviceTablet)
	mario := w.staff(t, "Mario", "4826")
	session, err := w.pinLogin(t, oldToken, mario, "4826")
	if err != nil {
		t.Fatal(err)
	}

	_, code, _, _ := w.devices.NewPairingCode(ctx, w.admin, w.branch, dp.DeviceID)
	_, newToken, err := w.devices.Pair(ctx, code, w.req)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.devices.Authenticate(ctx, oldToken); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("el token anterior sigue sirviendo: %v", err)
	}
	if _, err := w.svc.Authenticate(ctx, session.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("la sesión de PIN sobrevivió al nuevo emparejamiento: %v", err)
	}

	again, _ := w.pinLogin(t, newToken, mario, "4826")
	if _, err := w.devices.RevokeDevice(ctx, w.admin, w.branch, dp.DeviceID, w.req); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.devices.Authenticate(ctx, newToken); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("un dispositivo dado de baja sigue sirviendo: %v", err)
	}
	if _, err := w.svc.Authenticate(ctx, again.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("la sesión sobrevivió a la baja del dispositivo: %v", err)
	}
	if _, _, _, err := w.devices.NewPairingCode(ctx, w.admin, w.branch, dp.DeviceID); !errors.Is(err, auth.ErrDeviceArchived) {
		t.Errorf("se emitió un código para un dispositivo dado de baja: %v", err)
	}
	if _, err := w.devices.RevokeDevice(ctx, w.admin, w.branch, dp.DeviceID, w.req); err != nil {
		t.Errorf("repetir la baja debía no cambiar nada: %v", err)
	}
}

// TestDeviceTokenExpiresAfterThirtyDaysWithoutConnecting comprueba que un dispositivo que no se conecta en 30 días
// tiene que volver a emparejarse (ADR-0026 §1), y que conectarse recorre ese plazo.
func TestDeviceTokenExpiresAfterThirtyDaysWithoutConnecting(t *testing.T) {
	w := newDeviceWorld(t, storetest.New(t), "Mariscos A", "AAA")
	_, token := w.pairedDevice(t, auth.DeviceTablet)
	w.clock.Advance(29 * 24 * time.Hour)
	if _, _, err := w.devices.Authenticate(t.Context(), token); err != nil {
		t.Fatalf("a los 29 días debía servir: %v", err)
	}
	w.clock.Advance(30 * 24 * time.Hour)
	if _, _, err := w.devices.Authenticate(t.Context(), token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("30 días sin conectarse: %v", err)
	}
}

// TestTemporaryPINMustBeChangedAndChangingIssuesNewSession comprueba CU-023: el PIN que pone el administrador es
// temporal; la sesión sale con must_change_pin; al cambiarlo sale una sesión nueva sin la marca, la anterior se cierra
// y el PIN nuevo sirve. Un PIN nuevo trivial o igual al actual se rechaza.
func TestTemporaryPINMustBeChangedAndChangingIssuesNewSession(t *testing.T) {
	w := newDeviceWorld(t, storetest.New(t), "Mariscos A", "AAA")
	ctx := t.Context()
	_, token := w.pairedDevice(t, auth.DeviceTablet)
	mario := w.staff(t, "Mario", "4826")

	first, err := w.pinLogin(t, token, mario, "4826")
	if err != nil || !first.Principal.MustChangePIN || first.Principal.BranchID == nil || *first.Principal.BranchID != w.branch {
		t.Fatalf("PINLogin: %+v, %v", first.Principal, err)
	}
	var verr *auth.ValidationError
	for _, bad := range []string{"1234", "4826"} {
		if _, err := w.devices.ChangePIN(ctx, first.Principal, "4826", bad, w.req); !errors.As(err, &verr) {
			t.Errorf("PIN nuevo %q: %v, se esperaba un error de validación", bad, err)
		}
	}
	second, err := w.devices.ChangePIN(ctx, first.Principal, "4826", "739104", w.req)
	if err != nil || second.Principal.MustChangePIN {
		t.Fatalf("ChangePIN: %+v, %v", second.Principal, err)
	}
	if _, err := w.svc.Authenticate(ctx, first.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("la sesión con PIN temporal sigue abierta: %v", err)
	}
	if p, err := w.svc.Authenticate(ctx, second.Token); err != nil || p.MustChangePIN {
		t.Errorf("la sesión nueva: %+v, %v", p, err)
	}
	if third, err := w.pinLogin(t, token, mario, "739104"); err != nil || third.Principal.MustChangePIN {
		t.Errorf("entrar con el PIN nuevo: %+v, %v", third.Principal, err)
	}
}

// TestWrongPINAndUnknownPersonLookTheSame comprueba que un PIN malo, alguien de otra sucursal o empresa y alguien sin
// PIN dan el mismo ErrInvalidPIN y calculan argon2id (no se revela quién tiene PIN).
func TestWrongPINAndUnknownPersonLookTheSame(t *testing.T) {
	db := storetest.New(t)
	w := newDeviceWorld(t, db, "Mariscos A", "AAA")
	other := newDeviceWorld(t, db, "Tacos B", "BBB")
	_, token := w.pairedDevice(t, auth.DeviceTablet)
	mario := w.staff(t, "Mario", "4826")
	ajena := other.staff(t, "Beto", "4826")

	for name, user := range map[string]uuid.UUID{"PIN malo": mario, "de otra empresa": ajena, "no existe": uuid.NewV7()} {
		pin := "4826"
		if name == "PIN malo" {
			pin = "5937"
		}
		before := w.hasher.verifies
		if _, err := w.pinLogin(t, token, user, pin); !errors.Is(err, auth.ErrInvalidPIN) {
			t.Errorf("%s: %v, se esperaba ErrInvalidPIN", name, err)
		}
		if w.hasher.verifies != before+1 {
			t.Errorf("%s: se calcularon %d hashes; se esperaba 1", name, w.hasher.verifies-before)
		}
	}
}

// TestPINLocksAtFiveAndIsDisabledAtTen comprueba los bloqueos del PIN (ADR-0026 §5): 5 fallidos bloquean 5 minutos
// (también el PIN bueno); el siguiente fallido tras vencer bloquea el doble; a los 10 se deshabilita, y solo un PIN
// temporal nuevo del administrador lo habilita.
func TestPINLocksAtFiveAndIsDisabledAtTen(t *testing.T) {
	w := newDeviceWorld(t, storetest.New(t), "Mariscos A", "AAA")
	_, token := w.pairedDevice(t, auth.DeviceTablet)
	mario := w.staff(t, "Mario", "4826")
	for i := 1; i <= 5; i++ {
		if _, err := w.pinLogin(t, token, mario, "5937"); !errors.Is(err, auth.ErrInvalidPIN) {
			t.Fatalf("fallido %d: %v", i, err)
		}
	}
	var locked *auth.PINLockedError
	if _, err := w.pinLogin(t, token, mario, "4826"); !errors.As(err, &locked) || locked.RetryAfter != 5*time.Minute {
		t.Fatalf("bloqueado con el PIN bueno: %v", err)
	}
	// Del 6 al 9: cada uno tras vencer el bloqueo anterior.
	for i, wait := range []time.Duration{5, 10, 20, 40} {
		w.clock.Advance(wait * time.Minute)
		if _, err := w.pinLogin(t, token, mario, "5937"); !errors.Is(err, auth.ErrInvalidPIN) {
			t.Fatalf("fallido %d: %v", 6+i, err)
		}
	}
	w.clock.Advance(80 * time.Minute)
	if _, err := w.pinLogin(t, token, mario, "5937"); !errors.Is(err, auth.ErrPINDisabled) {
		t.Fatalf("décimo fallido: %v, se esperaba ErrPINDisabled", err)
	}
	if _, err := w.pinLogin(t, token, mario, "4826"); !errors.Is(err, auth.ErrPINDisabled) {
		t.Errorf("deshabilitado, el PIN bueno entró: %v", err)
	}
	if err := w.devices.ResetStaffPIN(t.Context(), w.admin, w.branch, mario, "739104", w.req); err != nil {
		t.Fatal(err)
	}
	if s, err := w.pinLogin(t, token, mario, "739104"); err != nil || !s.Principal.MustChangePIN {
		t.Errorf("con el PIN temporal nuevo: %+v, %v", s.Principal, err)
	}
}

// TestDevicePausesAfterTwentyFailuresAcrossPeople comprueba la pausa del dispositivo: 20 PIN fallidos en 15 minutos,
// sumando a varias personas, pausan el dispositivo 5 minutos, aunque nadie llegó a su propio bloqueo.
func TestDevicePausesAfterTwentyFailuresAcrossPeople(t *testing.T) {
	w := newDeviceWorld(t, storetest.New(t), "Mariscos A", "AAA")
	_, token := w.pairedDevice(t, auth.DeviceTablet)
	people := []uuid.UUID{w.staff(t, "Mario", "4826"), w.staff(t, "Lupe", "4826"), w.staff(t, "Toño", "4826"),
		w.staff(t, "Rosa", "4826"), w.staff(t, "Paco", "4826")}
	for _, p := range people {
		for i := 0; i < 4; i++ { // 4 por persona: nadie se bloquea; 20 en total.
			_, _ = w.pinLogin(t, token, p, "5937") // Se revisa abajo: el dispositivo queda pausado.
		}
	}
	var paused *auth.DevicePausedError
	if _, err := w.pinLogin(t, token, people[0], "4826"); !errors.As(err, &paused) || paused.RetryAfter != 5*time.Minute {
		t.Fatalf("después de 20 fallidos: %v, se esperaba el dispositivo pausado", err)
	}
	w.clock.Advance(5 * time.Minute)
	if _, err := w.pinLogin(t, token, people[0], "4826"); err != nil {
		t.Errorf("después de la pausa: %v", err)
	}
}

// TestParallelPINAttemptsCheckAtMostFive comprueba que 15 intentos simultáneos con la misma persona revisan como mucho
// 5 PIN (el intento se cuenta antes de revisar, como en la contraseña).
func TestParallelPINAttemptsCheckAtMostFive(t *testing.T) {
	w := newDeviceWorld(t, storetest.New(t), "Mariscos A", "AAA")
	_, token := w.pairedDevice(t, auth.DeviceTablet)
	mario := w.staff(t, "Mario", "4826")
	dp, paused, _ := w.devices.Authenticate(t.Context(), token)
	before := w.hasher.verifies
	var wg sync.WaitGroup
	for i := 0; i < 15; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = w.devices.PINLogin(t.Context(), dp, paused, mario, "5937", w.req) // Solo importa cuántos se revisan.
		}()
	}
	wg.Wait()
	if n := w.hasher.verifies - before; n > 5 {
		t.Errorf("se revisaron %d PIN; como mucho 5", n)
	}
}

// TestPINSessionReplacesPreviousAndKitchenHasNoIdle comprueba el cambio rápido de usuario (entrar con otra persona
// cierra la sesión anterior del dispositivo) y que en una pantalla de cocina la sesión no vence por inactividad.
func TestPINSessionReplacesPreviousAndKitchenHasNoIdle(t *testing.T) {
	w := newDeviceWorld(t, storetest.New(t), "Mariscos A", "AAA")
	ctx := t.Context()
	_, tablet := w.pairedDevice(t, auth.DeviceTablet)
	mario, lupe := w.staff(t, "Mario", "4826"), w.staff(t, "Lupe", "5937")
	first, _ := w.pinLogin(t, tablet, mario, "4826")
	second, err := w.pinLogin(t, tablet, lupe, "5937")
	if err != nil || second.Principal.IdleExpiresAt == nil || !second.Principal.IdleExpiresAt.Equal(w.clock.Now().Add(15*time.Minute)) {
		t.Fatalf("segunda persona: %+v, %v", second.Principal, err)
	}
	if _, err := w.svc.Authenticate(ctx, first.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("la sesión de la primera persona sigue abierta: %v", err)
	}

	_, kitchen := w.pairedDevice(t, auth.DeviceKitchenScreen)
	k, err := w.pinLogin(t, kitchen, mario, "4826")
	if err != nil || k.Principal.IdleExpiresAt != nil {
		t.Fatalf("cocina: %+v, %v", k.Principal, err)
	}
	w.clock.Advance(3 * time.Hour)
	if _, err := w.svc.Authenticate(ctx, k.Token); err != nil {
		t.Errorf("la pantalla de cocina venció por inactividad: %v", err)
	}
}

// TestDeviceSeesOnlyItsBranchStaff comprueba la separación por empresa de las consultas nuevas: el personal del
// dispositivo es solo el de su sucursal con PIN, sin el de otra empresa, y nunca trae el hash del PIN.
func TestDeviceSeesOnlyItsBranchStaff(t *testing.T) {
	db := storetest.New(t)
	w := newDeviceWorld(t, db, "Mariscos A", "AAA")
	other := newDeviceWorld(t, db, "Tacos B", "BBB")
	dp, _ := w.pairedDevice(t, auth.DeviceTablet)
	w.staff(t, "Mario", "4826")
	other.staff(t, "Beto", "4826")
	staff, err := w.devices.Staff(t.Context(), dp)
	if err != nil {
		t.Fatal(err)
	}
	if len(staff) != 1 || staff[0].Name != "Mario" || !staff[0].PINIsTemporary || staff[0].Roles[0] != "MES" {
		t.Errorf("personal del dispositivo = %+v", staff)
	}
	devices, err := w.devices.ListDevices(t.Context(), w.admin, w.branch)
	if err != nil || len(devices) != 1 {
		t.Errorf("dispositivos de A = %+v, %v", devices, err)
	}
	if list, _ := other.devices.ListDevices(t.Context(), other.admin, other.branch); len(list) != 0 {
		t.Errorf("la empresa B ve dispositivos de A: %+v", list)
	}
	var canRead bool
	if err := db.Admin.QueryRow(t.Context(), `SELECT has_column_privilege('umami_app', 'staff_pins', 'pin_hash', 'SELECT')`).Scan(&canRead); err != nil || canRead {
		t.Errorf("umami_app puede leer staff_pins.pin_hash: %v, %v", canRead, err)
	}
}

// Esto hace que el compilador avise si store.Store deja de cumplir DeviceRepository desde aquí también.
var _ auth.DeviceRepository = (*store.Store)(nil)

// TestChangingOrResettingAPINClosesItsSessionsOnEveryDevice comprueba la revisión de la 1.2.3: las sesiones abiertas
// con un PIN en otras tablets se cierran cuando la persona lo cambia y cuando el administrador lo resetea (un PIN que
// se filtró deja de servir en todos lados).
func TestChangingOrResettingAPINClosesItsSessionsOnEveryDevice(t *testing.T) {
	w := newDeviceWorld(t, storetest.New(t), "Mariscos A", "AAA")
	ctx := t.Context()
	_, sala := w.pairedDevice(t, auth.DeviceTablet)
	_, barra := w.pairedDevice(t, auth.DeviceTablet)
	mario := w.staff(t, "Mario", "4826")

	enSala, err := w.pinLogin(t, sala, mario, "4826")
	if err != nil {
		t.Fatal(err)
	}
	enBarra, err := w.pinLogin(t, barra, mario, "4826")
	if err != nil {
		t.Fatal(err)
	}
	changed, err := w.devices.ChangePIN(ctx, enBarra.Principal, "4826", "739104", w.req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.Authenticate(ctx, enSala.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("la sesión de la otra tablet sobrevivió al cambio de PIN: %v", err)
	}
	if _, err := w.svc.Authenticate(ctx, changed.Token); err != nil {
		t.Errorf("la sesión nueva: %v", err)
	}
	if err := w.devices.ResetStaffPIN(ctx, w.admin, w.branch, mario, "5937", w.req); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.Authenticate(ctx, changed.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("la sesión sobrevivió al reset del administrador: %v", err)
	}
}

// TestSetPINRefusesSomeoneOutsideTheCompany comprueba la defensa en la base (migración 00010): auth.set_pin no le pone
// PIN a alguien sin asignación activa en esa empresa, aunque Go se equivocara al llamarla.
func TestSetPINRefusesSomeoneOutsideTheCompany(t *testing.T) {
	db := storetest.New(t)
	a := newDeviceWorld(t, db, "Mariscos A", "AAA")
	b := newDeviceWorld(t, db, "Tacos B", "BBB")
	ajeno := b.staff(t, "Lupe", "4826")
	hash, err := a.hasher.Hash(t.Context(), "1357")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Store.SetPIN(t.Context(), a.company, ajeno, hash, true, a.clock.Now()); err == nil {
		t.Error("se guardó un PIN en la empresa A para alguien que solo trabaja en B")
	}
}
