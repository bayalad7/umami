// Pruebas de la autenticación contra PostgreSQL: las tablas cerradas para la API, las funciones del esquema auth
// y cada método de Store que cumple auth.Repository (migración 00007, ADR-0026).
package store_test

import (
	"net/netip" // La IP de las sesiones y eventos.
	"regexp"    // Sacar los valores de un CHECK.
	"slices"    // slices.Equal y slices.Sort.
	"strings"   // strings.Contains en la configuración de las funciones.
	"testing"   // Pruebas de Go.
	"time"      // Instantes y duraciones.
	"uuid"      // Ids UUIDv7.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/identity"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// authTables son las tablas de la autenticación: la API no tiene ningún permiso sobre ellas.
var authTables = []string{"user_credentials", "sessions", "login_attempts", "auth_events"}

// fakeHash es un hash con la forma que exige el CHECK de user_credentials (las pruebas del store no calculan
// argon2id de verdad: eso lo prueba el paquete auth).
const fakeHash = "$argon2id$v=19$m=19456,t=2,p=1$c2FsdA$aGFzaA"

// now es un instante fijo en UTC y truncado a microsegundos, la precisión de timestamptz: así lo que se lee de
// la base es exactamente igual a lo que se escribió.
func now() time.Time { return time.Date(2026, 12, 2, 19, 40, 0, 0, time.UTC) }

// hashOf es una huella de 64 caracteres hexadecimales hecha a mano para las pruebas: el carácter se repite.
func hashOf(c string) string { return strings.Repeat(c, 64) }

// addMembership agrega a una persona que ya existe (de otra empresa) a la sucursal de tn.
func addMembership(t *testing.T, st *store.Store, tn tenant, userID uuid.UUID) uuid.UUID {
	t.Helper()
	ctx := t.Context()
	var id uuid.UUID
	err := st.InCompany(ctx, tn.company.ID, func(q *sqlcgen.Queries) error {
		m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{
			CompanyID: tn.company.ID, BranchID: tn.branch.ID, UserID: userID,
		})
		id = m.ID
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// TestAuthTablesAreClosedToTheAppRole comprueba ADR-0026 §3: umami_app no tiene ningún permiso sobre las tablas
// de la autenticación, y aunque alguien le diera uno por error, el RLS forzado sin política para él no le deja
// ver nada.
func TestAuthTablesAreClosedToTheAppRole(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()

	for _, table := range authTables {
		for _, privilege := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
			var has bool
			err := db.Admin.QueryRow(ctx, `SELECT has_table_privilege('umami_app', $1::regclass, $2)`, table, privilege).Scan(&has)
			if err != nil {
				t.Fatal(err)
			}
			if has {
				t.Errorf("umami_app tiene %s sobre %s; no debe tener ningún permiso", privilege, table)
			}
		}
	}

	// Una contraseña guardada por la función, y luego un GRANT «por error».
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "ana@ejemplo.mx", false, identity.RoleAdmin)
	if err := db.Store.SetPassword(ctx, ana.userID, fakeHash, now()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Admin.Exec(ctx, "GRANT SELECT ON user_credentials TO umami_app"); err != nil {
		t.Fatal(err)
	}
	var visible int
	if err := db.App.QueryRow(ctx, "SELECT count(*) FROM user_credentials").Scan(&visible); err != nil {
		t.Fatal(err)
	}
	if visible != 0 {
		t.Errorf("con un GRANT por error, umami_app ve %d contraseñas; se esperaban 0 (RLS forzado)", visible)
	}
}

// TestAuthFunctionsAreSecurityDefinerWithFixedSearchPath comprueba que cada función del esquema auth corre como
// su dueño con un search_path fijo, tiene comentario y solo umami_app (no PUBLIC) puede llamarla.
func TestAuthFunctionsAreSecurityDefinerWithFixedSearchPath(t *testing.T) {
	db := storetest.New(t)
	type fn struct {
		Name       string
		Definer    bool
		Config     []string
		Owner      string
		Comment    *string
		AppExecute bool
		ACL        *string
	}
	rows, err := db.Admin.Query(t.Context(), `
		SELECT p.proname, p.prosecdef, coalesce(p.proconfig, '{}'), pg_get_userbyid(p.proowner),
		       obj_description(p.oid, 'pg_proc'), has_function_privilege('umami_app', p.oid, 'EXECUTE'),
		       p.proacl::text
		FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = 'auth' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	var fns []fn
	for rows.Next() {
		var f fn
		if err := rows.Scan(&f.Name, &f.Definer, &f.Config, &f.Owner, &f.Comment, &f.AppExecute, &f.ACL); err != nil {
			t.Fatal(err)
		}
		fns = append(fns, f)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(fns) < 29 {
		t.Fatalf("hay %d funciones en auth; se esperaban al menos 29", len(fns))
	}
	for _, f := range fns {
		if !f.Definer {
			t.Errorf("auth.%s no es SECURITY DEFINER", f.Name)
		}
		if !slices.Contains(f.Config, "search_path=pg_catalog, public, pg_temp") {
			t.Errorf("auth.%s no fija search_path (config %v)", f.Name, f.Config)
		}
		if f.Owner != "umami_owner" {
			t.Errorf("auth.%s es de %s; se esperaba umami_owner", f.Name, f.Owner)
		}
		if f.Comment == nil || *f.Comment == "" {
			t.Errorf("auth.%s no tiene COMMENT ON FUNCTION", f.Name)
		}
		if !f.AppExecute {
			t.Errorf("umami_app no puede ejecutar auth.%s", f.Name)
		}
		// En la lista de permisos (aclitem), una entrada que empieza con «=» es PUBLIC: no debe haberla.
		if f.ACL != nil && regexp.MustCompile(`[{,]=`).MatchString(*f.ACL) {
			t.Errorf("auth.%s se puede ejecutar por PUBLIC (%s)", f.Name, *f.ACL)
		}
	}
}

// TestFindLoginIgnoresCaseAndSkipsArchivedOrPasswordless comprueba auth.find_login: encuentra el correo sin
// importar mayúsculas, y no encuentra a quien no existe, no tiene contraseña o está archivado en todo Umami
// (para el inicio de sesión, las tres son «credenciales inválidas»).
func TestFindLoginIgnoresCaseAndSkipsArchivedOrPasswordless(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "Ana@Ejemplo.mx", false, identity.RoleAdmin)
	addStaff(t, db.Store, a, "Beto", "beto@ejemplo.mx", false, identity.RoleCashier) // Sin contraseña.
	carla := addStaff(t, db.Store, a, "Carla", "carla@ejemplo.mx", false, identity.RoleAdmin)
	for _, id := range []uuid.UUID{ana.userID, carla.userID} {
		if err := db.Store.SetPassword(ctx, id, fakeHash, now()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Admin.Exec(ctx, "UPDATE users SET archived_at = now() WHERE id = $1", carla.userID); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		email string
		found bool
	}{
		{"ana@ejemplo.MX", true},
		{"beto@ejemplo.mx", false},
		{"carla@ejemplo.mx", false},
		{"nadie@ejemplo.mx", false},
	}
	for _, tc := range cases {
		t.Run(tc.email, func(t *testing.T) {
			rec, found, err := db.Store.FindLogin(ctx, tc.email)
			if err != nil {
				t.Fatal(err)
			}
			if found != tc.found {
				t.Fatalf("encontrado = %v, se esperaba %v", found, tc.found)
			}
			if found && (rec.UserID != ana.userID || rec.PasswordHash != fakeHash) {
				t.Errorf("registro = %+v", rec)
			}
		})
	}
}

// TestUserCompaniesListsOnlyActiveMemberships comprueba auth.user_companies: las empresas de una persona que
// trabaja en dos, ordenadas por nombre, y que al darla de baja en una ya no aparece. No mezcla a otras personas.
func TestUserCompaniesListsOnlyActiveMemberships(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "ana@ejemplo.mx", false, identity.RoleAdmin)
	inB := addMembership(t, db.Store, b, ana.userID)
	addStaff(t, db.Store, b, "Beto", "beto@ejemplo.mx", false, identity.RoleCashier)

	got, err := db.Store.UserCompanies(ctx, ana.userID)
	if err != nil {
		t.Fatal(err)
	}
	want := []auth.CompanyRef{{ID: a.company.ID, Name: "Mariscos A"}, {ID: b.company.ID, Name: "Tacos B"}}
	if !slices.Equal(got, want) {
		t.Errorf("empresas = %+v, se esperaban %+v", got, want)
	}

	err = db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		_, err := q.ArchiveMembership(ctx, sqlcgen.ArchiveMembershipParams{CompanyID: b.company.ID, ID: inB})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err = db.Store.UserCompanies(ctx, ana.userID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want[:1]) {
		t.Errorf("dada de baja en B, empresas = %+v; se esperaba solo Mariscos A", got)
	}
}

// TestSessionLifecycle comprueba una sesión de punta a punta: se guarda, se encuentra por la huella con sus
// datos exactos, registra su uso, se cierra una sola vez y «cerrar en todos lados» respeta la que se excluye.
func TestSessionLifecycle(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "ana@ejemplo.mx", false, identity.RoleAdmin)
	t0 := now()

	newSession := func(token string) uuid.UUID {
		id, err := db.Store.CreateSession(ctx, auth.NewSession{
			TokenHash: hashOf(token), Kind: auth.KindPassword, UserID: ana.userID, CompanyID: &a.company.ID,
			IdleTimeout: time.Hour, ExpiresAt: t0.Add(12 * time.Hour), Now: t0,
			IP: netip.MustParseAddr("192.0.2.10"), UserAgent: "prueba",
		})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	first := newSession("a")
	second := newSession("b")
	third := newSession("c")

	s, found, err := db.Store.SessionByToken(ctx, hashOf("a"))
	if err != nil || !found {
		t.Fatalf("SessionByToken: encontrada=%v, error=%v", found, err)
	}
	want := auth.StoredSession{
		ID: first, Kind: auth.KindPassword, UserID: ana.userID, CompanyID: &a.company.ID, CreatedAt: t0,
		LastUsedAt: t0, IdleTimeout: time.Hour, ExpiresAt: t0.Add(12 * time.Hour),
	}
	// CompanyID es un puntero: se compara lo apuntado y luego el resto con los punteros iguales.
	if s.CompanyID == nil || *s.CompanyID != a.company.ID {
		t.Fatalf("empresa de la sesión = %v", s.CompanyID)
	}
	s.CompanyID = want.CompanyID
	if s.ID != want.ID || s.Kind != want.Kind || s.UserID != want.UserID || !s.CreatedAt.Equal(t0) ||
		!s.LastUsedAt.Equal(t0) || s.IdleTimeout != time.Hour || !s.ExpiresAt.Equal(want.ExpiresAt) ||
		s.RevokedAt != nil || s.UserArchived {
		t.Errorf("sesión = %+v", s)
	}
	if _, found, _ := db.Store.SessionByToken(ctx, hashOf("f")); found {
		t.Error("una huella que no existe encontró una sesión")
	}

	if err := db.Store.TouchSession(ctx, first, t0.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	s, _, _ = db.Store.SessionByToken(ctx, hashOf("a"))
	if !s.LastUsedAt.Equal(t0.Add(5 * time.Minute)) {
		t.Errorf("último uso = %v, se esperaba +5 min", s.LastUsedAt)
	}

	if open, err := db.Store.RevokeSession(ctx, first, auth.ReasonLoggedOut, t0.Add(time.Hour)); err != nil || !open {
		t.Fatalf("cerrar la primera vez: abierta=%v, error=%v", open, err)
	}
	if open, err := db.Store.RevokeSession(ctx, first, auth.ReasonLoggedOut, t0.Add(time.Hour)); err != nil || open {
		t.Errorf("cerrar la segunda vez: abierta=%v, error=%v; se esperaba false", open, err)
	}
	s, _, _ = db.Store.SessionByToken(ctx, hashOf("a"))
	if s.RevokedAt == nil {
		t.Error("la sesión cerrada no tiene revoked_at")
	}

	n, err := db.Store.RevokeUserSessions(ctx, ana.userID, auth.ReasonPasswordChanged, &third, t0.Add(2*time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("cerrar las demás: cerradas=%d, error=%v; se esperaba 1 (la segunda)", n, err)
	}
	if s, _, _ := db.Store.SessionByToken(ctx, hashOf("b")); s.ID != second || s.RevokedAt == nil {
		t.Error("la segunda sesión debía quedar cerrada")
	}
	if s, _, _ := db.Store.SessionByToken(ctx, hashOf("c")); s.RevokedAt != nil {
		t.Error("la sesión excluida no debía cerrarse")
	}
}

// TestSessionWithoutCompanyAndWithoutIdleTimeout comprueba los nulos: una sesión sin empresa elegida, sin
// límite de inactividad, sin IP ni agente se guarda y se lee con nil y 0.
func TestSessionWithoutCompanyAndWithoutIdleTimeout(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "ana@ejemplo.mx", false, identity.RoleAdmin)
	if _, err := db.Store.CreateSession(ctx, auth.NewSession{
		TokenHash: hashOf("d"), Kind: auth.KindPassword, UserID: ana.userID,
		ExpiresAt: now().Add(time.Hour), Now: now(),
	}); err != nil {
		t.Fatal(err)
	}
	s, _, err := db.Store.SessionByToken(ctx, hashOf("d"))
	if err != nil {
		t.Fatal(err)
	}
	if s.CompanyID != nil || s.IdleTimeout != 0 {
		t.Errorf("empresa = %v, inactividad = %v; se esperaban nil y 0", s.CompanyID, s.IdleTimeout)
	}
}

// TestLoginFailuresCountLockAndReset comprueba los intentos por correo: empiezan en cero, cada fallido suma
// uno, el bloqueo se guarda y un acierto pone todo en cero (ADR-0026 §9).
func TestLoginFailuresCountLockAndReset(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	email := hashOf("e")

	st, err := db.Store.LoginState(ctx, email)
	if err != nil || st.FailedCount != 0 || st.LockedUntil != nil {
		t.Fatalf("estado inicial = %+v, error=%v", st, err)
	}
	for i := 1; i <= 3; i++ {
		n, err := db.Store.RecordLoginFailure(ctx, email, now())
		if err != nil || n != i {
			t.Fatalf("fallido %d: total=%d, error=%v", i, n, err)
		}
	}
	until := now().Add(time.Minute)
	if err := db.Store.LockLogin(ctx, email, until, now()); err != nil {
		t.Fatal(err)
	}
	st, _ = db.Store.LoginState(ctx, email)
	if st.FailedCount != 3 || st.LockedUntil == nil || !st.LockedUntil.Equal(until) {
		t.Errorf("estado bloqueado = %+v", st)
	}
	if err := db.Store.ResetLoginFailures(ctx, email, now()); err != nil {
		t.Fatal(err)
	}
	st, _ = db.Store.LoginState(ctx, email)
	if st.FailedCount != 0 || st.LockedUntil != nil {
		t.Errorf("después de un acierto = %+v; se esperaba 0 y sin bloqueo", st)
	}
}

// TestSetPasswordReplacesHashAndRejectsPlainText comprueba auth.set_password y auth.password_hash: poner y
// cambiar la contraseña, y que la base rechaza algo que no sea un hash argon2id (nunca una contraseña en claro).
func TestSetPasswordReplacesHashAndRejectsPlainText(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "ana@ejemplo.mx", false, identity.RoleAdmin)

	if _, found, err := db.Store.PasswordHash(ctx, ana.userID); err != nil || found {
		t.Fatalf("sin contraseña: encontrada=%v, error=%v", found, err)
	}
	second := fakeHash + "2"
	for _, h := range []string{fakeHash, second} {
		if err := db.Store.SetPassword(ctx, ana.userID, h, now()); err != nil {
			t.Fatal(err)
		}
	}
	if got, found, err := db.Store.PasswordHash(ctx, ana.userID); err != nil || !found || got != second {
		t.Errorf("hash = %q (encontrado=%v, error=%v), se esperaba el segundo", got, found, err)
	}
	err := db.Store.SetPassword(ctx, ana.userID, "contraseña en claro", now())
	if sqlState(err) != codeCheckViolation {
		t.Errorf("guardar una contraseña en claro: error %v; se esperaba la violación del CHECK", err)
	}
}

// TestUserIDByEmailFindsActivePeopleEvenWithoutPassword comprueba auth.user_id_by_email, que usa cmd/admin.
func TestUserIDByEmailFindsActivePeopleEvenWithoutPassword(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	beto := addStaff(t, db.Store, a, "Beto", "beto@ejemplo.mx", false, identity.RoleCashier)

	if id, found, err := db.Store.UserIDByEmail(ctx, "BETO@ejemplo.mx"); err != nil || !found || id != beto.userID {
		t.Errorf("id = %v, encontrado = %v, error = %v", id, found, err)
	}
	if _, found, err := db.Store.UserIDByEmail(ctx, "nadie@ejemplo.mx"); err != nil || found {
		t.Errorf("un correo que no existe: encontrado = %v, error = %v", found, err)
	}
}

// TestRecordEventStoresWhatHappened comprueba el registro de accesos: se guarda el evento con sus nulos.
func TestRecordEventStoresWhatHappened(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	err := db.Store.RecordEvent(ctx, auth.Event{
		Kind: auth.EventLoginFailed, EmailHash: hashOf("f"), IP: netip.MustParseAddr("::ffff:192.0.2.7"), Now: now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	var kind, ip string
	var userID *uuid.UUID
	err = db.Admin.QueryRow(ctx, "SELECT kind, host(ip), user_id FROM auth_events").Scan(&kind, &ip, &userID)
	if err != nil {
		t.Fatal(err)
	}
	// La IPv4 escrita como IPv6 (::ffff:…) se guarda como IPv4.
	if kind != "login_failed" || ip != "192.0.2.7" || userID != nil {
		t.Errorf("evento = %s, %s, %v", kind, ip, userID)
	}
}

// TestAuthConstantsMatchDatabaseChecks comprueba que los tipos de sesión, los motivos de cierre y los tipos de
// evento de Go son exactamente los de los CHECK de la base.
func TestAuthConstantsMatchDatabaseChecks(t *testing.T) {
	db := storetest.New(t)
	cases := []struct {
		table, column string
		inGo          []string
	}{
		{"sessions", "kind", []string{string(auth.KindPassword), string(auth.KindPIN), string(auth.KindCustomer)}},
		{"sessions", "revoked_reason", []string{
			string(auth.ReasonLoggedOut), string(auth.ReasonLoggedOutEverywhere), string(auth.ReasonPasswordChanged),
			string(auth.ReasonCompanyChanged), string(auth.ReasonAccessRemoved), string(auth.ReasonDeviceRevoked),
			string(auth.ReasonReplacedOnDevice), string(auth.ReasonPINChanged),
		}},
		{"auth_events", "kind", []string{
			string(auth.EventLoginSucceeded), string(auth.EventLoginFailed), string(auth.EventLoginLocked),
			string(auth.EventLoggedOut), string(auth.EventLoggedOutEverywhere), string(auth.EventCompanySelected),
			string(auth.EventPasswordChanged), string(auth.EventPasswordResetByAdmin),
			string(auth.EventPINSucceeded), string(auth.EventPINFailed), string(auth.EventPINLocked), string(auth.EventPINDisabled),
			string(auth.EventPINChanged), string(auth.EventPINResetByAdmin), string(auth.EventDevicePaired),
			string(auth.EventDeviceRevoked), string(auth.EventStaffCreated), string(auth.EventApprovalGranted),
			string(auth.EventInvitationCreated), string(auth.EventInvitationAccepted),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.table+"."+tc.column, func(t *testing.T) {
			var def string
			err := db.Admin.QueryRow(t.Context(), `
				SELECT pg_get_constraintdef(c.oid)
				FROM pg_constraint c
				JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attname = $2
				WHERE c.conrelid = $1::regclass AND c.contype = 'c' AND c.conkey = ARRAY[a.attnum]`,
				tc.table, tc.column).Scan(&def)
			if err != nil {
				t.Fatal(err)
			}
			var inDB []string
			for _, m := range regexp.MustCompile(`'([a-z_]+)'`).FindAllStringSubmatch(def, -1) {
				inDB = append(inDB, m[1])
			}
			inGo := slices.Clone(tc.inGo)
			slices.Sort(inDB)
			slices.Sort(inGo)
			if !slices.Equal(inDB, inGo) {
				t.Errorf("en la base %v, en Go %v; deben ser los mismos", inDB, inGo)
			}
		})
	}
}

// TestSessionBranchesAreSeparatedByCompany comprueba la consulta nueva ListSessionBranches: una persona que
// trabaja en dos empresas ve en cada una solo sus sucursales, con sus roles; y con la empresa A declarada, pedir
// la B por parámetro no devuelve nada (RLS, ADR-0011).
func TestSessionBranchesAreSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	ana := addStaff(t, db.Store, a, "Ana", "ana@ejemplo.mx", true, identity.RoleAdmin, identity.RoleCashier)
	addMembership(t, db.Store, b, ana.userID)

	got, err := db.Store.SessionBranches(ctx, a.company.ID, ana.userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != a.branch.ID || got[0].Name != "Mariscos A Centro" || !got[0].CanTakeOrders ||
		!slices.Equal(got[0].Roles, []string{"ADM", "CAJ"}) {
		t.Errorf("sucursales en A = %+v", got)
	}
	got, err = db.Store.SessionBranches(ctx, b.company.ID, ana.userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != b.branch.ID || len(got[0].Roles) != 0 {
		t.Errorf("sucursales en B = %+v; se esperaba la de B sin roles", got)
	}

	// La consulta con la empresa A declarada pero pidiendo la B: RLS no deja ver nada.
	err = db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListSessionBranches(ctx, sqlcgen.ListSessionBranchesParams{CompanyID: b.company.ID, UserID: ana.userID})
		if err != nil {
			return err
		}
		if len(rows) != 0 {
			t.Errorf("con A declarada, la consulta de B devolvió %d filas", len(rows))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
