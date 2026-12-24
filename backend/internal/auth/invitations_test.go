package auth_test

import (
	"context"   // Firma de Hash en hashCounter.
	"errors"    // errors.Is.
	"net/netip" // La IP de las peticiones.
	"sync"      // Aceptaciones en paralelo y el contador de hashes.
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype" // El correo y la hora del día de operación.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// Estas pruebas recorren las invitaciones por correo (CU-040) contra PostgreSQL real (store.Store cumple
// InvitationRepository): que un enlace sirva una sola vez y que aceptar sea todo o nada depende de la base.

// hashCounter cuenta cuántas veces se calcula un hash de contraseña: las dos salidas de «Crear mi contraseña» (cuenta
// nueva o correo que ya existe) tienen que calcular uno, para tardar lo mismo.
type hashCounter struct {
	*auth.Hasher
	mu     sync.Mutex
	hashes int
}

// Hash cuenta y llama al Hash del Hasher incrustado.
func (c *hashCounter) Hash(ctx context.Context, password string) (string, error) {
	c.mu.Lock()
	c.hashes++
	c.mu.Unlock()
	return c.Hasher.Hash(ctx, password)
}

// count devuelve cuántos hashes se han calculado.
func (c *hashCounter) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hashes
}

// inviteWorld son dos empresas: A con su administradora (Ana, ADM en Centro) y B con su administrador (Beto, ADM en
// Matriz). Los dos tienen correo y la contraseña de las pruebas (password, en service_test.go).
type inviteWorld struct {
	db          *storetest.DB
	svc         *auth.Service
	invitations *auth.InvitationService
	clock       *authtest.Clock
	hasher      *hashCounter
	req         auth.RequestInfo
	a, b        struct{ company, branch, admin uuid.UUID }
}

// newInviteWorld arma el mundo de prueba.
func newInviteWorld(t *testing.T) *inviteWorld {
	t.Helper()
	ctx := t.Context()
	db := storetest.New(t)
	w := &inviteWorld{db: db, clock: authtest.NewClock(time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC)),
		hasher: &hashCounter{Hasher: auth.NewHasher(authtest.CheapParams, 4)},
		req:    auth.RequestInfo{IP: netip.MustParseAddr("192.0.2.40"), UserAgent: "prueba"}}
	for _, c := range []struct {
		dst                       *struct{ company, branch, admin uuid.UUID }
		name, branch, folio, mail string
	}{
		{&w.a, "Mariscos A", "Centro", "AAA", "ana@ejemplo.mx"},
		{&w.b, "Tacos B", "Matriz", "BBB", "beto@ejemplo.mx"},
	} {
		c.dst.company, c.dst.admin = uuid.NewV7(), uuid.NewV7()
		err := db.Store.InCompany(ctx, c.dst.company, func(q *sqlcgen.Queries) error {
			if _, err := q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: c.dst.company, Name: c.name}); err != nil {
				return err
			}
			b, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{CompanyID: c.dst.company, Name: c.branch, FolioPrefix: c.folio,
				Timezone: "America/Mexico_City", Currency: "MXN", BusinessDayStartsAt: pgtype.Time{Microseconds: 5 * 3600 * 1_000_000, Valid: true}})
			if err != nil {
				return err
			}
			c.dst.branch = b.ID
			if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: c.dst.admin, Name: c.mail, Email: pgtype.Text{String: c.mail, Valid: true}}); err != nil {
				return err
			}
			m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: c.dst.company, BranchID: b.ID, UserID: c.dst.admin})
			if err != nil {
				return err
			}
			return q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: c.dst.company, BranchID: b.ID, MembershipID: m.ID, Role: "ADM"})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	var err error
	w.svc, err = auth.NewService(ctx, db.Store, db.Store, w.hasher, auth.DefaultPolicy, w.clock.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, mail := range []string{"ana@ejemplo.mx", "beto@ejemplo.mx"} {
		if err := w.svc.ResetPassword(ctx, mail, password); err != nil {
			t.Fatal(err)
		}
	}
	w.invitations = auth.NewInvitationService(w.svc, db.Store)
	return w
}

// adminOf es la sesión con contraseña de la administradora de una empresa, como la vería el middleware.
func adminOf(c struct{ company, branch, admin uuid.UUID }) auth.Principal {
	company := c.company
	return auth.Principal{Kind: auth.KindPassword, UserID: c.admin, CompanyID: &company}
}

// invite crea una invitación de la empresa c a su sucursal y devuelve su token.
func (w *inviteWorld) invite(t *testing.T, c struct{ company, branch, admin uuid.UUID }, email string, roles ...string) string {
	t.Helper()
	inv, err := w.invitations.Create(t.Context(), adminOf(c), c.branch, email, "Persona invitada", roles, true, w.req)
	if err != nil {
		t.Fatal(err)
	}
	return inv.Token
}

// TestInviteGivesASingleUseLinkThatOnlyStoresItsHash comprueba lo que se guarda al invitar: el token empieza con umi_,
// dura 7 días, en la base solo queda su huella, y la vista previa trae empresa, sucursal, quién invitó y roles.
func TestInviteGivesASingleUseLinkThatOnlyStoresItsHash(t *testing.T) {
	w := newInviteWorld(t)
	ctx := t.Context()
	inv, err := w.invitations.Create(ctx, adminOf(w.a), w.a.branch, "  nueva@ejemplo.mx ", "Nora", []string{"MES", "CAJ"}, true, w.req)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.WellFormed(auth.PrefixInvitation, inv.Token) || !inv.ExpiresAt.Equal(w.clock.Now().Add(7*24*time.Hour)) {
		t.Errorf("invitación = %+v; se esperaba un token umi_ que dure 7 días", inv)
	}
	var stored string
	if err := w.db.Admin.QueryRow(ctx, "SELECT token_hash FROM invitations WHERE id = $1", inv.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != auth.HashToken(inv.Token) {
		t.Error("en la base no quedó la huella del token")
	}
	got, err := w.invitations.Preview(ctx, inv.Token)
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != "nueva@ejemplo.mx" || got.CompanyName != "Mariscos A" || got.BranchName != "Centro" ||
		got.InvitedByName != "ana@ejemplo.mx" || len(got.Roles) != 2 || !got.CanTakeOrders {
		t.Errorf("vista previa = %+v", got)
	}
	var events int
	if err := w.db.Admin.QueryRow(ctx, "SELECT count(*) FROM auth_events WHERE kind = 'invitation_created' AND user_id = $1",
		w.a.admin).Scan(&events); err != nil || events != 1 {
		t.Errorf("eventos invitation_created de quien invitó = %d (%v)", events, err)
	}
}

// TestInviteRejectsAnInvalidEmailOrName comprueba la validación del dominio (los roles los revisa httpapi).
func TestInviteRejectsAnInvalidEmailOrName(t *testing.T) {
	w := newInviteWorld(t)
	cases := []struct{ name, email, person, field string }{
		{"correo sin arroba", "nueva.ejemplo.mx", "Nora", "/email"},
		{"correo con espacios", "nueva @ejemplo.mx", "Nora", "/email"},
		{"correo con dos arrobas", "a@b@ejemplo.mx", "Nora", "/email"},
		{"correo con un espacio duro (pegado de otra app)", "nue\u00a0va@ejemplo.mx", "Nora", "/email"},
		{"correo con un carácter de control", "nue\vva@ejemplo.mx", "Nora", "/email"},
		{"correo con un nulo", "nue\x00va@ejemplo.mx", "Nora", "/email"},
		{"nombre vacío", "nueva@ejemplo.mx", "", "/name"},
		{"nombre de solo espacios", "nueva@ejemplo.mx", "   ", "/name"},
		{"nombre con un nulo", "nueva@ejemplo.mx", "No\x00ra", "/name"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := w.invitations.Create(t.Context(), adminOf(w.a), w.a.branch, tc.email, tc.person, []string{"MES"}, false, w.req)
			var invalid *auth.ValidationError
			if !errors.As(err, &invalid) || invalid.Fields[0].Field != tc.field {
				t.Errorf("error = %v; se esperaba un dato inválido en %s", err, tc.field)
			}
		})
	}
}

// TestInvitingTwiceAtOnceLeavesOnlyOneLinkWorking comprueba que, si cuatro peticiones invitan al mismo correo a la vez
// (un doble toque en el botón, dos administradores), solo queda pendiente una: las demás se reemplazan aunque hayan
// llegado juntas y con otras mayúsculas.
func TestInvitingTwiceAtOnceLeavesOnlyOneLinkWorking(t *testing.T) {
	w := newInviteWorld(t)
	var wg sync.WaitGroup // Espera a que terminen todas las goroutines.
	for _, mail := range []string{"nueva@ejemplo.mx", "Nueva@ejemplo.mx", "NUEVA@ejemplo.mx", "nueva@Ejemplo.mx"} {
		wg.Go(func() { // wg.Go lanza la función en una goroutine y la cuenta.
			if _, err := w.invitations.Create(t.Context(), adminOf(w.a), w.a.branch, mail, "Nora", []string{"MES"}, false, w.req); err != nil {
				t.Errorf("invitar a %s: %v", mail, err)
			}
		})
	}
	wg.Wait()
	var pending, superseded int
	if err := w.db.Admin.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE superseded_at IS NULL),
		count(*) FILTER (WHERE superseded_at IS NOT NULL) FROM invitations`).Scan(&pending, &superseded); err != nil {
		t.Fatal(err)
	}
	if pending != 1 || superseded != 3 {
		t.Errorf("quedaron %d pendientes y %d reemplazadas; se esperaban 1 y 3", pending, superseded)
	}
}

// TestInvitationLinkStopsWorking comprueba los casos en que un enlace ya no sirve, todos con el mismo error: mal
// escrito, vencido, reemplazado por otro al mismo correo, ya usado y con la sucursal dada de baja.
func TestInvitationLinkStopsWorking(t *testing.T) {
	w := newInviteWorld(t)
	ctx := t.Context()

	if _, err := w.invitations.Preview(ctx, "umi_corto"); !errors.Is(err, auth.ErrInvitationNotFound) {
		t.Errorf("token mal escrito: %v", err)
	}
	if _, err := w.invitations.Preview(ctx, "ums_"+w.invite(t, w.a, "x@ejemplo.mx", "MES")[4:]); !errors.Is(err, auth.ErrInvitationNotFound) {
		t.Errorf("token con el prefijo de otra cosa: %v", err)
	}

	// Invitar otra vez al mismo correo (con otras mayúsculas) reemplaza el enlace anterior.
	first := w.invite(t, w.a, "repetida@ejemplo.mx", "MES")
	second := w.invite(t, w.a, "Repetida@Ejemplo.MX", "CAJ")
	if _, err := w.invitations.Preview(ctx, first); !errors.Is(err, auth.ErrInvitationNotFound) {
		t.Errorf("el enlace reemplazado sigue sirviendo: %v", err)
	}
	if inv, err := w.invitations.Preview(ctx, second); err != nil || inv.Roles[0] != "CAJ" {
		t.Errorf("el enlace nuevo: %+v, %v", inv, err)
	}
	// La misma persona invitada en OTRA empresa no reemplaza nada: cada empresa tiene la suya.
	other := w.invite(t, w.b, "repetida@ejemplo.mx", "MES")
	if _, err := w.invitations.Preview(ctx, second); err != nil {
		t.Errorf("una invitación de otra empresa reemplazó la de A: %v", err)
	}

	// Ya usado.
	if _, err := w.invitations.AcceptNewAccount(ctx, other, "Repetida", password, w.req); err != nil {
		t.Fatal(err)
	}
	if _, err := w.invitations.Preview(ctx, other); !errors.Is(err, auth.ErrInvitationNotFound) {
		t.Errorf("el enlace usado sigue sirviendo: %v", err)
	}

	// Vencido: 7 días después ya no sirve (el instante exacto tampoco).
	w.clock.Advance(7 * 24 * time.Hour)
	if _, err := w.invitations.Preview(ctx, second); !errors.Is(err, auth.ErrInvitationNotFound) {
		t.Errorf("el enlace vencido sigue sirviendo: %v", err)
	}
	if _, err := w.invitations.AcceptNewAccount(ctx, second, "Repetida", password, w.req); !errors.Is(err, auth.ErrInvitationNotFound) {
		t.Errorf("se aceptó un enlace vencido: %v", err)
	}

	// Sucursal dada de baja.
	fresh := w.invite(t, w.a, "otra@ejemplo.mx", "MES")
	if _, err := w.db.Admin.Exec(ctx, "UPDATE branches SET archived_at = now() WHERE id = $1", w.a.branch); err != nil {
		t.Fatal(err)
	}
	if _, err := w.invitations.Preview(ctx, fresh); !errors.Is(err, auth.ErrInvitationNotFound) {
		t.Errorf("el enlace de una sucursal dada de baja sigue sirviendo: %v", err)
	}
}

// TestAcceptNewAccountCreatesTheAccountInTheCompany comprueba «Crear mi contraseña»: la persona queda con contraseña
// (entra con ella), con su asignación y sus roles en la sucursal, y con una sesión ya en la empresa que invitó.
func TestAcceptNewAccountCreatesTheAccountInTheCompany(t *testing.T) {
	w := newInviteWorld(t)
	ctx := t.Context()
	token := w.invite(t, w.a, "nora@ejemplo.mx", "MES", "CAJ")
	issued, err := w.invitations.AcceptNewAccount(ctx, token, "Nora", password, w.req)
	if err != nil {
		t.Fatal(err)
	}
	if issued.Principal.CompanyID == nil || *issued.Principal.CompanyID != w.a.company || issued.Principal.Kind != auth.KindPassword {
		t.Errorf("sesión = %+v; se esperaba una sesión con contraseña en la empresa A", issued.Principal)
	}
	view, err := w.svc.Session(ctx, issued.Principal)
	if err != nil {
		t.Fatal(err)
	}
	if view.User.Name != "Nora" || view.User.Email == nil || *view.User.Email != "nora@ejemplo.mx" || len(view.Branches) != 1 ||
		view.Branches[0].ID != w.a.branch || len(view.Branches[0].Roles) != 2 || !view.Branches[0].CanTakeOrders {
		t.Errorf("vista de la sesión = %+v", view)
	}
	if _, err := w.svc.Login(ctx, "NORA@ejemplo.mx", password, w.req); err != nil {
		t.Errorf("con la contraseña nueva no se pudo entrar: %v", err)
	}
	var events int
	if err := w.db.Admin.QueryRow(ctx, "SELECT count(*) FROM auth_events WHERE kind = 'invitation_accepted' AND user_id = $1",
		issued.Principal.UserID).Scan(&events); err != nil || events != 1 {
		t.Errorf("eventos invitation_accepted = %d (%v)", events, err)
	}
}

// TestAcceptNewAccountWithAnExistingEmailLooksLikeAFailedLogin comprueba que «Crear mi contraseña» con un correo que
// ya tiene cuenta responde como un inicio de sesión fallido, calcula un hash igual que si fuera nueva (mismo tiempo),
// no cambia la contraseña de la cuenta y deja la invitación pendiente para aceptarla con la sesión.
func TestAcceptNewAccountWithAnExistingEmailLooksLikeAFailedLogin(t *testing.T) {
	w := newInviteWorld(t)
	ctx := t.Context()
	token := w.invite(t, w.b, "Ana@Ejemplo.mx", "CAJ") // Ana ya tiene cuenta (en la empresa A).
	newOne := w.invite(t, w.b, "nadie@ejemplo.mx", "CAJ")

	before := w.hasher.count()
	if _, err := w.invitations.AcceptNewAccount(ctx, token, "Impostora", "otra contraseña larga 2026", w.req); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("crear la cuenta de un correo que ya existe: %v; se esperaba ErrInvalidCredentials", err)
	}
	existing := w.hasher.count() - before
	before = w.hasher.count()
	if _, err := w.invitations.AcceptNewAccount(ctx, newOne, "Nadie", password, w.req); err != nil {
		t.Fatal(err)
	}
	if fresh := w.hasher.count() - before; existing != fresh {
		t.Errorf("hashes calculados: %d con el correo existente y %d con uno nuevo; deben ser iguales", existing, fresh)
	}
	if _, err := w.svc.Login(ctx, "ana@ejemplo.mx", password, w.req); err != nil {
		t.Errorf("la contraseña de Ana cambió: %v", err)
	}
	if _, err := w.invitations.Preview(ctx, token); err != nil {
		t.Errorf("la invitación dejó de servir: %v", err)
	}
}

// TestAcceptWithSessionAddsTheCompanyAndRenewsTheSession comprueba «Ya tengo cuenta»: con la sesión del correo de la
// invitación, la persona queda en las dos empresas, la sesión nueva ya está en la que invitó (token nuevo) y la
// anterior se cierra. Con otra cuenta o con una sesión de PIN no se acepta.
func TestAcceptWithSessionAddsTheCompanyAndRenewsTheSession(t *testing.T) {
	w := newInviteWorld(t)
	ctx := t.Context()
	token := w.invite(t, w.b, "ANA@ejemplo.mx", "CAJ")

	beto, err := w.svc.Login(ctx, "beto@ejemplo.mx", password, w.req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.invitations.AcceptWithSession(ctx, beto.Principal, token, w.req); !errors.Is(err, auth.ErrInvitationForAnotherAccount) {
		t.Errorf("con la sesión de otro correo: %v", err)
	}
	pin := auth.Principal{Kind: auth.KindPIN, UserID: w.a.admin, CompanyID: &w.a.company}
	if _, err := w.invitations.AcceptWithSession(ctx, pin, token, w.req); !errors.Is(err, auth.ErrInvitationForAnotherAccount) {
		t.Errorf("con una sesión de PIN: %v", err)
	}

	ana, err := w.svc.Login(ctx, "ana@ejemplo.mx", password, w.req)
	if err != nil {
		t.Fatal(err)
	}
	issued, err := w.invitations.AcceptWithSession(ctx, ana.Principal, token, w.req)
	if err != nil {
		t.Fatal(err)
	}
	if *issued.Principal.CompanyID != w.b.company || issued.Token == ana.Token || !issued.Principal.ExpiresAt.Equal(ana.Principal.ExpiresAt) {
		t.Errorf("sesión nueva = %+v; se esperaba la empresa B, token nuevo y la misma caducidad", issued.Principal)
	}
	if _, err := w.svc.Authenticate(ctx, ana.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("la sesión anterior sigue abierta: %v", err)
	}
	view, err := w.svc.Session(ctx, issued.Principal)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Companies) != 2 || len(view.Branches) != 1 || view.Branches[0].ID != w.b.branch || view.Branches[0].Roles[0] != "CAJ" {
		t.Errorf("vista de la sesión = %+v; se esperaban dos empresas y la sucursal de B con CAJ", view)
	}
}

// TestAcceptReactivatesAMembershipWithExactlyTheInvitationRoles comprueba que si la persona ya estuvo en la sucursal y
// se le dio de baja, aceptar reactiva su misma asignación y sus roles quedan los de la invitación (los demás se quitan).
func TestAcceptReactivatesAMembershipWithExactlyTheInvitationRoles(t *testing.T) {
	w := newInviteWorld(t)
	ctx := t.Context()
	// Ana trabajó en B como ADM y COC; se le dio de baja.
	err := w.db.Store.InCompany(ctx, w.b.company, func(q *sqlcgen.Queries) error {
		m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: w.b.company, BranchID: w.b.branch, UserID: w.a.admin})
		if err != nil {
			return err
		}
		for _, role := range []string{"ADM", "COC"} {
			if err := q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: w.b.company, BranchID: w.b.branch, MembershipID: m.ID, Role: role}); err != nil {
				return err
			}
		}
		_, err = q.ArchiveMembership(ctx, sqlcgen.ArchiveMembershipParams{CompanyID: w.b.company, ID: m.ID})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	token := w.invite(t, w.b, "ana@ejemplo.mx", "CAJ", "COC")
	ana, err := w.svc.Login(ctx, "ana@ejemplo.mx", password, w.req)
	if err != nil {
		t.Fatal(err)
	}
	issued, err := w.invitations.AcceptWithSession(ctx, ana.Principal, token, w.req)
	if err != nil {
		t.Fatal(err)
	}
	view, err := w.svc.Session(ctx, issued.Principal)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Branches) != 1 || len(view.Branches[0].Roles) != 2 || view.Branches[0].Roles[0] != "CAJ" || view.Branches[0].Roles[1] != "COC" {
		t.Errorf("sucursales = %+v; se esperaba la asignación reactivada con CAJ y COC (sin ADM)", view.Branches)
	}
	var memberships int
	if err := w.db.Admin.QueryRow(ctx, "SELECT count(*) FROM memberships WHERE user_id = $1 AND branch_id = $2",
		w.a.admin, w.b.branch).Scan(&memberships); err != nil || memberships != 1 {
		t.Errorf("asignaciones de Ana en B = %d (%v); se esperaba la misma, reactivada", memberships, err)
	}
}

// TestParallelAcceptsUseTheInvitationOnce comprueba que de varias aceptaciones al mismo tiempo con el mismo enlace,
// solo una entra: las demás reciben ErrInvitationNotFound y no queda más de una sesión.
func TestParallelAcceptsUseTheInvitationOnce(t *testing.T) {
	w := newInviteWorld(t)
	ctx := t.Context()
	token := w.invite(t, w.b, "ana@ejemplo.mx", "CAJ")
	const attempts = 5
	sessions := make([]auth.Principal, attempts)
	for i := range sessions {
		s, err := w.svc.Login(ctx, "ana@ejemplo.mx", password, w.req)
		if err != nil {
			t.Fatal(err)
		}
		sessions[i] = s.Principal
	}
	var wg sync.WaitGroup
	errs := make([]error, attempts)
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = w.invitations.AcceptWithSession(ctx, sessions[i], token, w.req)
		}()
	}
	wg.Wait()
	ok, notFound := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, auth.ErrInvitationNotFound):
			notFound++
		default:
			t.Errorf("error inesperado: %v", err)
		}
	}
	if ok != 1 || notFound != attempts-1 {
		t.Errorf("entraron %d y %d recibieron «ya no sirve»; se esperaba 1 y %d", ok, notFound, attempts-1)
	}
}
