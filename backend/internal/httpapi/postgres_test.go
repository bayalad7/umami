package httpapi

import (
	"encoding/json" // Leer la sesión.
	"net/http"      // Métodos y códigos.
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype" // El correo (texto que puede ser nulo) y la hora del día de operación.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// TestLoginAndSessionAgainstPostgres recorre la autenticación de punta a punta con PostgreSQL real (umami_app y
// las funciones del esquema auth): una administradora inicia sesión por HTTP, su sesión trae la sucursal con su
// nombre y sus roles; al darla de baja, la sesión ya no trae la empresa; y al cerrar sesión el token deja de servir.
func TestLoginAndSessionAgainstPostgres(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	companyID, userID := uuid.NewV7(), uuid.NewV7()
	var branchID, membershipID uuid.UUID
	err := db.Store.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		if _, err := q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: companyID, Name: "Mariscos A"}); err != nil {
			return err
		}
		b, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{CompanyID: companyID, Name: "Matriz", FolioPrefix: "AAA",
			Timezone: "America/Mexico_City", BusinessDayStartsAt: pgtype.Time{Microseconds: 5 * 3600 * 1_000_000, Valid: true}, Currency: "MXN"})
		if err != nil {
			return err
		}
		branchID = b.ID
		if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: userID, Name: "Ana", Email: pgtype.Text{String: "ana@ejemplo.mx", Valid: true}}); err != nil {
			return err
		}
		m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: companyID, BranchID: branchID, UserID: userID, CanTakeOrders: true})
		if err != nil {
			return err
		}
		membershipID = m.ID
		return q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: companyID, BranchID: branchID, MembershipID: m.ID, Role: "ADM"})
	})
	if err != nil {
		t.Fatal(err)
	}

	svc, err := auth.NewService(ctx, db.Store, db.Store, auth.NewHasher(authtest.CheapParams, 4), auth.DefaultPolicy, time.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ResetPassword(ctx, "ana@ejemplo.mx", testPassword); err != nil {
		t.Fatal(err)
	}
	env := &authEnv{router: NewRouter(Deps{Version: "test", Logger: discardLogger(), DB: db.App, Auth: svc,
		Limiter: auth.NewIPLimiter(100, time.Minute, time.Now)})}

	if rec := env.call(http.MethodGet, "/ready", ""); rec.Code != http.StatusOK {
		t.Errorf("/ready con la base de verdad: %d", rec.Code)
	}
	cookie := env.login(t, "ANA@ejemplo.mx")
	var body sessionJSON
	rec := env.call(http.MethodGet, "/v1/auth/session", "", withCookie(cookie)...)
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("sesión: %d %s", rec.Code, rec.Body)
	}
	if body.Company == nil || body.Company.ID != companyID || len(body.Branches) != 1 || body.Branches[0].ID != branchID ||
		body.Branches[0].Name != "Matriz" || len(body.Branches[0].Roles) != 1 || body.Branches[0].Roles[0] != "ADM" ||
		!body.Branches[0].CanTakeOrders || body.User.Email == nil || *body.User.Email != "ana@ejemplo.mx" {
		t.Errorf("sesión = %+v", body)
	}

	// La dan de baja: la sesión sigue, pero ya sin empresa (los permisos se leen en cada petición).
	err = db.Store.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		_, err := q.ArchiveMembership(ctx, sqlcgen.ArchiveMembershipParams{CompanyID: companyID, ID: membershipID})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	body = sessionJSON{}
	_ = json.Unmarshal(env.call(http.MethodGet, "/v1/auth/session", "", withCookie(cookie)...).Body.Bytes(), &body)
	if body.Company != nil || len(body.Branches) != 0 || len(body.Companies) != 0 {
		t.Errorf("dada de baja, la sesión todavía trae empresa: %+v", body)
	}

	if rec := env.call(http.MethodPost, "/v1/auth/logout", "", withCookie(cookie)...); rec.Code != http.StatusNoContent {
		t.Fatalf("logout: %d", rec.Code)
	}
	if rec := env.call(http.MethodGet, "/v1/auth/session", "", withCookie(cookie)...); rec.Code != http.StatusUnauthorized {
		t.Errorf("después de cerrar sesión: %d", rec.Code)
	}
	var events int
	if err := db.Admin.QueryRow(ctx, "SELECT count(*) FROM auth_events WHERE user_id = $1", userID).Scan(&events); err != nil || events < 3 {
		t.Errorf("eventos registrados = %d (%v); se esperaban al menos 3 (restablecer, entrar, salir)", events, err)
	}
}
