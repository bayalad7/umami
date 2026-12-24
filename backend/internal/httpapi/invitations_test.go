package httpapi

import (
	"encoding/json" // Leer las respuestas.
	"net/http"      // Métodos y códigos.
	"strings"       // El token al final del enlace.
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype" // El correo y la hora del día de operación.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// testWebURL es la dirección de apps/web en las pruebas: el enlace de una invitación empieza con ella.
const testWebURL = "https://umami.example"

// inviteEnv es la API completa sobre PostgreSQL real con dos empresas: A (la administradora y la cajera, en Centro) y
// B (el gerente, ADM en Matriz).
type inviteEnv struct {
	*authEnv
	centro, matriz uuid.UUID
}

// newInviteEnv arma el entorno; todos entran con testPassword.
func newInviteEnv(t *testing.T) *inviteEnv {
	t.Helper()
	db := storetest.New(t)
	ctx := t.Context()
	e := &inviteEnv{}
	type person struct{ email, role string }
	companies := []struct {
		name, branch, folio string
		dst                 *uuid.UUID
		people              []person
	}{
		{"Mariscos de ejemplo", "Centro", "CEN", &e.centro, []person{{"admin@ejemplo.mx", "ADM"}, {"cajera@ejemplo.mx", "CAJ"}}},
		{"Tacos de ejemplo", "Matriz", "MAT", &e.matriz, []person{{"gerente@ejemplo.mx", "ADM"}}},
	}
	var emails []string
	for _, c := range companies {
		companyID := uuid.NewV7()
		err := db.Store.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
			if _, err := q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: companyID, Name: c.name}); err != nil {
				return err
			}
			b, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{CompanyID: companyID, Name: c.branch, FolioPrefix: c.folio,
				Timezone: "America/Mexico_City", Currency: "MXN", BusinessDayStartsAt: pgtype.Time{Microseconds: 5 * 3600 * 1_000_000, Valid: true}})
			if err != nil {
				return err
			}
			*c.dst = b.ID
			for _, p := range c.people {
				id := uuid.NewV7()
				if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: id, Name: p.email, Email: pgtype.Text{String: p.email, Valid: true}}); err != nil {
					return err
				}
				m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: companyID, BranchID: b.ID, UserID: id})
				if err != nil {
					return err
				}
				if err := q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: companyID, BranchID: b.ID, MembershipID: m.ID, Role: p.role}); err != nil {
					return err
				}
				emails = append(emails, p.email)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	clock := authtest.NewClock(time.Now().UTC().Truncate(time.Second))
	svc, err := auth.NewService(ctx, db.Store, db.Store, auth.NewHasher(authtest.CheapParams, 4), auth.DefaultPolicy, clock.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, email := range emails {
		if err := svc.ResetPassword(ctx, email, testPassword); err != nil {
			t.Fatal(err)
		}
	}
	e.authEnv = &authEnv{clock: clock, router: NewRouter(Deps{Version: "test", Logger: discardLogger(), DB: db.App, Auth: svc,
		Invitations: auth.NewInvitationService(svc, db.Store), WebURL: testWebURL, Access: db.Store,
		Limiter: auth.NewIPLimiter(1000, time.Minute, clock.Now), Now: clock.Now})}
	return e
}

// invite crea una invitación por HTTP con la sesión cookie y devuelve el token del enlace.
func (e *inviteEnv) invite(t *testing.T, cookie *http.Cookie, branch uuid.UUID, body string) string {
	t.Helper()
	rec := e.call(http.MethodPost, "/v1/branches/"+branch.String()+"/invitations", body, withCookie(cookie)...)
	if rec.Code != http.StatusCreated {
		t.Fatalf("invitar: %d %s", rec.Code, rec.Body)
	}
	var created invitationCreatedJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	_, token, _ := strings.Cut(created.InviteURL, "#") // Cut parte en el primer «#»: el token es lo que sigue.
	return token
}

// TestInvitationForANewPersonAgainstPostgres recorre CU-040 por HTTP para alguien sin cuenta: la administradora invita,
// la persona ve la invitación, no puede aceptar sin datos, crea su contraseña y entra ya en la empresa; el enlace ya
// no sirve después. Guarda las respuestas para contracts/fixtures.
func TestInvitationForANewPersonAgainstPostgres(t *testing.T) {
	e := newInviteEnv(t)
	admin := e.login(t, "admin@ejemplo.mx")

	rec := e.call(http.MethodPost, "/v1/branches/"+e.centro.String()+"/invitations",
		`{"email":"nora@ejemplo.mx","name":"Nora","roles":["MES"],"can_take_orders":true}`, withCookie(admin)...)
	if rec.Code != http.StatusCreated {
		t.Fatalf("invitar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-invitations-201", http.MethodPost, "/v1/branches/{branch_id}/invitations", rec)
	var created invitationCreatedJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	link, token, _ := strings.Cut(created.InviteURL, "#")
	if link != testWebURL+"/invitacion" || !auth.WellFormed(auth.PrefixInvitation, token) || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("enlace = %q (Cache-Control %q); se esperaba %s/invitacion#umi_… sin guardarse en caché", created.InviteURL,
			rec.Header().Get("Cache-Control"), testWebURL)
	}

	rec = e.call(http.MethodGet, "/v1/invitations/"+token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("ver la invitación: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-invitation-200", http.MethodGet, "/v1/invitations/{invitation_token}", rec)
	var preview invitationPreviewJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &preview); err != nil || preview.Email != "nora@ejemplo.mx" ||
		preview.Company.Name != "Mariscos de ejemplo" || preview.BranchName != "Centro" || preview.InvitedBy.Name != "admin@ejemplo.mx" {
		t.Errorf("vista previa = %+v (%v)", preview, err)
	}

	accept := "/v1/invitations/" + token + "/accept"
	rec = e.call(http.MethodPost, accept, `{}`)
	if rec.Code != http.StatusUnauthorized || problemOf(t, rec).Code != CodeUnauthenticated {
		t.Errorf("aceptar sin sesión ni datos: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-invitation-accept-401", http.MethodPost, "/v1/invitations/{invitation_token}/accept", rec)
	rec = e.call(http.MethodPost, accept, `{"name":"Nora"}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("aceptar con el nombre sin la contraseña: %d %s", rec.Code, rec.Body)
	}
	rec = e.call(http.MethodPost, accept, `{"name":"Nora","password":"corta"}`)
	if rec.Code != http.StatusBadRequest || problemOf(t, rec).Errors[0].Code != "PASSWORD_TOO_SHORT" {
		t.Errorf("aceptar con una contraseña corta: %d %s", rec.Code, rec.Body)
	}

	rec = e.call(http.MethodPost, accept, `{"name":"Nora","password":"`+testPassword+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("crear la cuenta: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-invitation-accept-200", http.MethodPost, "/v1/invitations/{invitation_token}/accept", rec)
	nora := sessionCookieOf(t, rec)
	var session sessionJSON
	if err := json.Unmarshal(e.call(http.MethodGet, "/v1/auth/session", "", withCookie(nora)...).Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if session.Company == nil || session.Company.Name != "Mariscos de ejemplo" || len(session.Branches) != 1 ||
		session.Branches[0].ID != e.centro || session.Branches[0].Roles[0] != "MES" || !session.Branches[0].CanTakeOrders {
		t.Errorf("sesión de Nora = %+v", session)
	}

	rec = e.call(http.MethodGet, "/v1/invitations/"+token, "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("ver una invitación ya usada: %d", rec.Code)
	}
	checkContractNormalized(t, "get-invitation-404", http.MethodGet, "/v1/invitations/{invitation_token}", rec)
	if rec := e.call(http.MethodPost, accept, `{"name":"Otra","password":"`+testPassword+`"}`); rec.Code != http.StatusNotFound {
		t.Errorf("usar el enlace otra vez: %d", rec.Code)
	}
}

// TestInvitationForAnExistingAccountAgainstPostgres recorre CU-040 para alguien que ya tiene cuenta en otra empresa:
// «Crear mi contraseña» responde como un inicio de sesión fallido; con la sesión de otro correo, 403; con su sesión y
// nombre, 400; con su sesión sola entra, ya en la empresa que invitó, y su cookie anterior deja de servir.
func TestInvitationForAnExistingAccountAgainstPostgres(t *testing.T) {
	e := newInviteEnv(t)
	gerente := e.login(t, "gerente@ejemplo.mx")
	token := e.invite(t, gerente, e.matriz, `{"email":"CAJERA@ejemplo.mx","name":"Cajera","roles":["CAJ"]}`)
	accept := "/v1/invitations/" + token + "/accept"

	rec := e.call(http.MethodPost, accept, `{"name":"Impostora","password":"otra contraseña larga 2026"}`)
	if rec.Code != http.StatusUnauthorized || problemOf(t, rec).Code != CodeInvalidCredentials {
		t.Errorf("crear la cuenta de un correo que ya existe: %d %s", rec.Code, rec.Body)
	}

	admin := e.login(t, "admin@ejemplo.mx")
	rec = e.call(http.MethodPost, accept, `{}`, withCookie(admin)...)
	if rec.Code != http.StatusForbidden {
		t.Errorf("aceptar con la sesión de otro correo: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-invitation-accept-403", http.MethodPost, "/v1/invitations/{invitation_token}/accept", rec)

	cajera := e.login(t, "cajera@ejemplo.mx")
	rec = e.call(http.MethodPost, accept, `{"name":"Cajera","password":"`+testPassword+`"}`, withCookie(cajera)...)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("aceptar con sesión y además nombre y contraseña: %d %s", rec.Code, rec.Body)
	}
	rec = e.call(http.MethodPost, accept, `{}`, withCookie(cajera)...)
	if rec.Code != http.StatusOK {
		t.Fatalf("aceptar con su sesión: %d %s", rec.Code, rec.Body)
	}
	renewed := sessionCookieOf(t, rec)
	var session sessionJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if session.Company == nil || session.Company.Name != "Tacos de ejemplo" || len(session.Companies) != 2 || renewed.Value == cajera.Value {
		t.Errorf("sesión después de aceptar = %+v", session)
	}
	if rec := e.call(http.MethodGet, "/v1/auth/session", "", withCookie(cajera)...); rec.Code != http.StatusUnauthorized {
		t.Errorf("la cookie anterior sigue sirviendo: %d", rec.Code)
	}
}

// TestCreateInvitationChecksPermissionAndInput comprueba quién puede invitar y qué datos acepta: la cajera no tiene el
// permiso (403), otra empresa no ve la sucursal (404), y los roles y el correo se validan (400).
func TestCreateInvitationChecksPermissionAndInput(t *testing.T) {
	e := newInviteEnv(t)
	admin, cajera, gerente := e.login(t, "admin@ejemplo.mx"), e.login(t, "cajera@ejemplo.mx"), e.login(t, "gerente@ejemplo.mx")
	valid := `{"email":"nora@ejemplo.mx","name":"Nora","roles":["MES"]}`
	cases := []struct {
		name    string
		cookie  *http.Cookie
		body    string
		status  int
		pointer string
	}{
		{"la cajera no tiene el permiso Invitar", cajera, valid, http.StatusForbidden, ""},
		{"otra empresa no ve la sucursal", gerente, valid, http.StatusNotFound, ""},
		{"sin roles", admin, `{"email":"nora@ejemplo.mx","name":"Nora","roles":[]}`, http.StatusBadRequest, "/roles"},
		{"un rol que no existe", admin, `{"email":"nora@ejemplo.mx","name":"Nora","roles":["SUP"]}`, http.StatusBadRequest, "/roles"},
		{"un rol repetido", admin, `{"email":"nora@ejemplo.mx","name":"Nora","roles":["MES","MES"]}`, http.StatusBadRequest, "/roles"},
		{"un correo sin arroba", admin, `{"email":"nora","name":"Nora","roles":["MES"]}`, http.StatusBadRequest, "/email"},
		{"un campo que el contrato no declara", admin, `{"email":"nora@ejemplo.mx","name":"Nora","roles":["MES"],"pin":"4826"}`, http.StatusBadRequest, "/pin"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := e.call(http.MethodPost, "/v1/branches/"+e.centro.String()+"/invitations", tc.body, withCookie(tc.cookie)...)
			if rec.Code != tc.status {
				t.Fatalf("código = %d (%s); se esperaba %d", rec.Code, rec.Body, tc.status)
			}
			if tc.pointer != "" && problemOf(t, rec).Errors[0].Pointer != tc.pointer {
				t.Errorf("campo = %s; se esperaba %s", problemOf(t, rec).Errors[0].Pointer, tc.pointer)
			}
		})
	}
	if rec := e.call(http.MethodPost, "/v1/branches/"+e.centro.String()+"/invitations", valid); rec.Code != http.StatusUnauthorized {
		t.Errorf("sin sesión: %d", rec.Code)
	}
}

// TestAcceptInvitationRejectsRequestsFromAnotherSite comprueba la protección contra CSRF (ADR-0026 §8) en la ruta
// pública que emite una sesión: un sitio ajeno no puede hacer que el navegador acepte una invitación.
func TestAcceptInvitationRejectsRequestsFromAnotherSite(t *testing.T) {
	e := newInviteEnv(t)
	token := e.invite(t, e.login(t, "admin@ejemplo.mx"), e.centro, `{"email":"nora@ejemplo.mx","name":"Nora","roles":["MES"]}`)
	rec := e.call(http.MethodPost, "/v1/invitations/"+token+"/accept", `{"name":"Nora","password":"`+testPassword+`"}`,
		"Sec-Fetch-Site", "cross-site")
	if rec.Code != http.StatusForbidden {
		t.Errorf("aceptar desde otro sitio: %d %s", rec.Code, rec.Body)
	}
	if rec := e.call(http.MethodGet, "/v1/invitations/"+token, ""); rec.Code != http.StatusOK {
		t.Errorf("después del intento desde otro sitio la invitación debe seguir pendiente: %d", rec.Code)
	}
}
