package auth_test

import (
	"context" // Firma de consume.
	"errors"  // errors.Is y errors.As.
	"testing"
	"time"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// approvalWorld agrega al mundo de dispositivos: una tablet, una jefa con PIN que puede autorizar (ADM), un mesero con
// PIN y la sesión de PIN del mesero (quien intenta la acción delicada).
type approvalWorld struct {
	*deviceWorld
	approvals *auth.ApprovalService
	jefa      uuid.UUID
	mesero    auth.Principal
	tablet    string // Token de la tablet donde entró el mesero.
}

// newApprovalWorld arma el mundo de las autorizaciones.
func newApprovalWorld(t *testing.T, db *storetest.DB, name, folio string) *approvalWorld {
	t.Helper()
	w := &approvalWorld{deviceWorld: newDeviceWorld(t, db, name, folio)}
	w.approvals = auth.NewApprovalService(w.devices, db.Store)
	m, err := w.devices.CreateStaff(t.Context(), w.admin, w.branch, "Jefa", []string{"ADM"}, false, "7391", w.req)
	if err != nil {
		t.Fatal(err)
	}
	w.jefa = m.UserID
	_, token := w.pairedDevice(t, auth.DeviceTablet)
	w.tablet = token
	mario := w.staff(t, "Mario", "4826")
	s, err := w.pinLogin(t, token, mario, "4826")
	if err != nil {
		t.Fatal(err)
	}
	w.mesero = s.Principal
	return w
}

// consume usa una autorización como lo hace una acción delicada: dentro de su transacción.
func (w *approvalWorld) consume(ctx context.Context, use auth.ApprovalUse) (id uuid.UUID, err error) {
	err = w.db.Store.InCompany(ctx, use.CompanyID, func(q *sqlcgen.Queries) error {
		id, _, err = store.ConsumeApproval(ctx, q, use, w.clock.Now())
		return err
	})
	return id, err
}

// cancelItem es la petición de autorizar la cancelación de un platillo ya preparado.
func cancelItem(item uuid.UUID, approver uuid.UUID, pin string) auth.ApprovalRequest {
	return auth.ApprovalRequest{Action: "cancel_prepared_item", Subject: &auth.ApprovalSubject{Type: "order_item", ID: item},
		ApproverID: approver, PIN: pin, Reason: "El cliente dice que no lo pidió"}
}

// TestLocalApprovalIsSingleUseAndBoundToItsAction comprueba CU-024 y ADR-0026 §11: la jefa escribe su PIN y sale un
// token que solo sirve para esa acción, ese platillo, esa sucursal y la sesión del mesero, una sola vez.
func TestLocalApprovalIsSingleUseAndBoundToItsAction(t *testing.T) {
	db := storetest.New(t)
	w := newApprovalWorld(t, db, "Mariscos A", "AAA")
	ctx := t.Context()
	item := uuid.NewV7()
	approval, token, expires, err := w.approvals.RequestLocal(ctx, w.mesero, w.branch, cancelItem(item, w.jefa, "7391"), w.req)
	if err != nil {
		t.Fatal(err)
	}
	if approval.Status != "granted" || approval.DecidedBy == nil || approval.DecidedBy.Name != "Jefa" || approval.RequestedBy.Name != "Mario" ||
		!expires.Equal(w.clock.Now().Add(2*time.Minute)) {
		t.Fatalf("autorización = %+v, vence %v", approval, expires)
	}

	use := auth.ApprovalUse{CompanyID: w.company, BranchID: w.branch, SessionID: w.mesero.SessionID, Token: token,
		Action: "cancel_prepared_item", Subject: &auth.ApprovalSubject{Type: "order_item", ID: item}}
	wrong := map[string]func(u auth.ApprovalUse) auth.ApprovalUse{
		"otra acción": func(u auth.ApprovalUse) auth.ApprovalUse { u.Action = "refund"; return u },
		"otro platillo": func(u auth.ApprovalUse) auth.ApprovalUse {
			u.Subject = &auth.ApprovalSubject{Type: "order_item", ID: uuid.NewV7()}
			return u
		},
		"otra sesión":   func(u auth.ApprovalUse) auth.ApprovalUse { u.SessionID = uuid.NewV7(); return u },
		"otra sucursal": func(u auth.ApprovalUse) auth.ApprovalUse { u.BranchID = uuid.NewV7(); return u },
		"con importe":   func(u auth.ApprovalUse) auth.ApprovalUse { amount := int64(100); u.AmountCents = &amount; return u },
		"token roto":    func(u auth.ApprovalUse) auth.ApprovalUse { u.Token = "uma_x"; return u },
	}
	for name, change := range wrong {
		if _, err := w.consume(ctx, change(use)); !errors.Is(err, auth.ErrApprovalInvalid) {
			t.Errorf("%s: %v, se esperaba ErrApprovalInvalid", name, err)
		}
	}
	if id, err := w.consume(ctx, use); err != nil || id != approval.ID {
		t.Fatalf("usarla bien: %v, %v", id, err)
	}
	if _, err := w.consume(ctx, use); !errors.Is(err, auth.ErrApprovalInvalid) {
		t.Errorf("se usó dos veces: %v", err)
	}
	used, err := w.approvals.List(ctx, w.admin, w.branch, "used")
	if err != nil || len(used) != 1 || used[0].UsedAt == nil || used[0].Reason == nil {
		t.Errorf("registro de la autorización usada: %+v, %v", used, err)
	}
}

// TestApprovalAmountIsACeilingAndTokenExpires comprueba que una autorización con importe no sirve para uno mayor (sí
// para uno menor), y que el token vence a los 2 minutos.
func TestApprovalAmountIsACeilingAndTokenExpires(t *testing.T) {
	w := newApprovalWorld(t, storetest.New(t), "Mariscos A", "AAA")
	ctx := t.Context()
	check := uuid.NewV7()
	amount := int64(5000)
	req := auth.ApprovalRequest{Action: "apply_discount", Subject: &auth.ApprovalSubject{Type: "check", ID: check}, AmountCents: &amount,
		ApproverID: w.jefa, PIN: "7391"}
	_, token, _, err := w.approvals.RequestLocal(ctx, w.mesero, w.branch, req, w.req)
	if err != nil {
		t.Fatal(err)
	}
	use := func(cents int64) error {
		_, err := w.consume(ctx, auth.ApprovalUse{CompanyID: w.company, BranchID: w.branch, SessionID: w.mesero.SessionID,
			Token: token, Action: "apply_discount", Subject: req.Subject, AmountCents: &cents})
		return err
	}
	if err := use(50001); !errors.Is(err, auth.ErrApprovalInvalid) {
		t.Errorf("un descuento mayor al autorizado: %v", err)
	}
	if err := use(4000); err != nil {
		t.Errorf("un descuento menor al autorizado: %v", err)
	}

	_, second, _, _ := w.approvals.RequestLocal(ctx, w.mesero, w.branch, req, w.req)
	w.clock.Advance(2 * time.Minute)
	cents := int64(4000)
	if _, err := w.consume(ctx, auth.ApprovalUse{CompanyID: w.company, BranchID: w.branch, SessionID: w.mesero.SessionID,
		Token: second, Action: "apply_discount", Subject: req.Subject, AmountCents: &cents}); !errors.Is(err, auth.ErrApprovalInvalid) {
		t.Errorf("un token vencido sirvió: %v", err)
	}
}

// TestOnlyAnAdminCanApproveAndWrongPINCountsTowardLock comprueba que alguien sin el permiso no puede autorizar (y su
// PIN ni se revisa), que el PIN equivocado del administrador da INVALID_PIN y cuenta para su bloqueo, y que el modo
// remoto todavía no está disponible.
func TestOnlyAnAdminCanApproveAndWrongPINCountsTowardLock(t *testing.T) {
	w := newApprovalWorld(t, storetest.New(t), "Mariscos A", "AAA")
	ctx := t.Context()
	item := uuid.NewV7()
	before := w.hasher.verifies
	if _, _, _, err := w.approvals.RequestLocal(ctx, w.mesero, w.branch, cancelItem(item, w.mesero.UserID, "4826"), w.req); !errors.Is(err, auth.ErrNotAnApprover) {
		t.Errorf("un mesero autorizando: %v", err)
	}
	if w.hasher.verifies != before {
		t.Error("se revisó el PIN de alguien que no puede autorizar")
	}
	for i := 0; i < 5; i++ {
		if _, _, _, err := w.approvals.RequestLocal(ctx, w.mesero, w.branch, cancelItem(item, w.jefa, "5937"), w.req); !errors.Is(err, auth.ErrInvalidPIN) {
			t.Fatalf("PIN malo %d: %v", i+1, err)
		}
	}
	var locked *auth.PINLockedError
	if _, _, _, err := w.approvals.RequestLocal(ctx, w.mesero, w.branch, cancelItem(item, w.jefa, "7391"), w.req); !errors.As(err, &locked) {
		t.Errorf("después de 5 PIN malos: %v, se esperaba el PIN de la jefa bloqueado", err)
	}
	remote := cancelItem(item, uuid.UUID{}, "")
	remote.Remote = true
	if _, _, _, err := w.approvals.RequestLocal(ctx, w.mesero, w.branch, remote, w.req); !errors.Is(err, auth.ErrRemoteNotAvailable) {
		t.Errorf("modo remoto: %v", err)
	}
}

// TestApprovalOfOneCompanyIsUselessInAnother comprueba la separación por empresa de las consultas nuevas: el token de
// la empresa A no se puede usar declarando la empresa B, y la lista de B no trae las autorizaciones de A.
func TestApprovalOfOneCompanyIsUselessInAnother(t *testing.T) {
	db := storetest.New(t)
	a := newApprovalWorld(t, db, "Mariscos A", "AAA")
	b := newApprovalWorld(t, db, "Tacos B", "BBB")
	ctx := t.Context()
	item := uuid.NewV7()
	_, token, _, err := a.approvals.RequestLocal(ctx, a.mesero, a.branch, cancelItem(item, a.jefa, "7391"), a.req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.consume(ctx, auth.ApprovalUse{CompanyID: b.company, BranchID: a.branch, SessionID: a.mesero.SessionID,
		Token: token, Action: "cancel_prepared_item", Subject: &auth.ApprovalSubject{Type: "order_item", ID: item}}); !errors.Is(err, auth.ErrApprovalInvalid) {
		t.Errorf("la empresa B usó una autorización de A: %v", err)
	}
	if list, err := b.approvals.List(ctx, b.admin, b.branch, "granted"); err != nil || len(list) != 0 {
		t.Errorf("la empresa B ve autorizaciones: %+v, %v", list, err)
	}
	if list, _ := a.approvals.List(ctx, a.admin, a.branch, "granted"); len(list) != 1 {
		t.Errorf("la empresa A ve %d autorizaciones; se esperaba 1", len(list))
	}
}

// TestApprovalRespectsThePausedDevice comprueba la revisión de la 1.2.3: si la tablet se pausó por 20 PIN fallidos,
// tampoco acepta el PIN del administrador en una autorización (antes se podía seguir probando PIN por ahí).
func TestApprovalRespectsThePausedDevice(t *testing.T) {
	w := newApprovalWorld(t, storetest.New(t), "Mariscos A", "AAA")
	for i := 0; i < 20; i++ {
		if _, err := w.pinLogin(t, w.tablet, uuid.NewV7(), "0000"); !errors.Is(err, auth.ErrInvalidPIN) {
			t.Fatalf("intento %d: %v", i+1, err)
		}
	}
	var paused *auth.DevicePausedError
	if _, _, _, err := w.approvals.RequestLocal(t.Context(), w.mesero, w.branch, cancelItem(uuid.NewV7(), w.jefa, "7391"), w.req); !errors.As(err, &paused) {
		t.Errorf("autorización en una tablet pausada: %v, se esperaba DevicePausedError", err)
	}
	w.clock.Advance(5 * time.Minute)
	if _, _, _, err := w.approvals.RequestLocal(t.Context(), w.mesero, w.branch, cancelItem(uuid.NewV7(), w.jefa, "7391"), w.req); err != nil {
		t.Errorf("al terminar la pausa: %v", err)
	}
}

// TestWrongApproverPINNeverDisablesIt comprueba que los PIN equivocados en una autorización bloquean el PIN del
// administrador pero nunca lo deshabilitan: quien escribe es otra persona, y deshabilitarlo dejaría a la sucursal sin
// quien autorice. Pasados los 10 fallidos el PIN queda bloqueado el tiempo máximo y después vuelve a servir.
func TestWrongApproverPINNeverDisablesIt(t *testing.T) {
	w := newApprovalWorld(t, storetest.New(t), "Mariscos A", "AAA")
	ctx := t.Context()
	wrong := func() error {
		_, _, _, err := w.approvals.RequestLocal(ctx, w.mesero, w.branch, cancelItem(uuid.NewV7(), w.jefa, "5937"), w.req)
		return err
	}
	for i := 0; i < 5; i++ {
		if err := wrong(); !errors.Is(err, auth.ErrInvalidPIN) {
			t.Fatalf("PIN malo %d: %v", i+1, err)
		}
	}
	// Del 6 al 11, uno por bloqueo vencido: 5, 10, 20, 40, 80 y 80 minutos.
	for i, wait := range []time.Duration{5, 10, 20, 40, 80, 80} {
		w.clock.Advance(wait*time.Minute + time.Second)
		if err := wrong(); !errors.Is(err, auth.ErrInvalidPIN) {
			t.Fatalf("PIN malo %d: %v, se esperaba INVALID_PIN (nunca deshabilitado)", i+6, err)
		}
	}
	state, _, err := w.db.Store.PINState(ctx, w.company, w.jefa)
	if err != nil || state.DisabledAt != nil || state.LockedUntil == nil {
		t.Fatalf("estado del PIN de la jefa: %+v, %v", state, err)
	}
	w.clock.Advance(80*time.Minute + time.Second)
	if _, _, _, err := w.approvals.RequestLocal(ctx, w.mesero, w.branch, cancelItem(uuid.NewV7(), w.jefa, "7391"), w.req); err != nil {
		t.Errorf("la jefa con su PIN bueno al terminar el bloqueo: %v", err)
	}
}

// TestGrantedApprovalNotUsedInTwoMinutesIsListedAsExpired comprueba AU7 de estados.md: el vencimiento se calcula al
// leer, así que una autorización cuyo token pasó sus 2 minutos sale como expired y ya no como granted.
func TestGrantedApprovalNotUsedInTwoMinutesIsListedAsExpired(t *testing.T) {
	w := newApprovalWorld(t, storetest.New(t), "Mariscos A", "AAA")
	ctx := t.Context()
	if _, _, _, err := w.approvals.RequestLocal(ctx, w.mesero, w.branch, cancelItem(uuid.NewV7(), w.jefa, "7391"), w.req); err != nil {
		t.Fatal(err)
	}
	count := func(status string) int {
		list, err := w.approvals.List(ctx, w.admin, w.branch, status)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range list {
			if a.Status != status {
				t.Errorf("pedí %s y vino %s", status, a.Status)
			}
		}
		return len(list)
	}
	if g, e := count("granted"), count("expired"); g != 1 || e != 0 {
		t.Errorf("recién concedida: granted %d, expired %d", g, e)
	}
	w.clock.Advance(2 * time.Minute)
	if g, e := count("granted"), count("expired"); g != 0 || e != 1 {
		t.Errorf("a los 2 minutos: granted %d, expired %d", g, e)
	}
}
