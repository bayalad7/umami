// Pruebas de identidad contra PostgreSQL: personas, asignaciones, roles y dispositivos, con la
// separación por empresa de cada consulta (ADR-0011) y las reglas de CU-023.
package store_test

import (
	"errors"  // errors.Is y errors.New.
	"regexp"  // Sacar los valores del CHECK de roles.
	"slices"  // slices.Equal y slices.Sort.
	"testing" // Pruebas de Go.
	"uuid"    // Ids UUIDv7.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgconn" // pgconn.CommandTag: lo que devuelve un Exec.
	"github.com/jackc/pgx/v5/pgtype" // pgtype.Text: texto que puede ser nulo (el correo).

	"github.com/bayalad7/umami/backend/internal/identity"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// Códigos SQLSTATE que usan estas pruebas, además de los de separation_test.go.
const (
	codeCheckViolation  = "23514" // Un CHECK rechazó el valor.
	codeUniqueViolation = "23505" // Ya existe una fila con ese valor único.
)

// staff es una persona dada de alta en una sucursal.
type staff struct {
	userID       uuid.UUID
	membershipID uuid.UUID
}

// text convierte un string en pgtype.Text; vacío = nulo.
func text(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

// addStaff da de alta a una persona en la sucursal de tn, como lo hará la API (CU-023): crea a la
// persona, su asignación y sus roles en una sola transacción.
func addStaff(t *testing.T, st *store.Store, tn tenant, name, email string, canTakeOrders bool, roles ...identity.Role) staff {
	t.Helper()
	ctx := t.Context()
	s := staff{userID: uuid.NewV7()}
	err := st.InCompany(ctx, tn.company.ID, func(q *sqlcgen.Queries) error {
		if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: s.userID, Name: name, Email: text(email)}); err != nil {
			return err
		}
		m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{
			CompanyID: tn.company.ID, BranchID: tn.branch.ID, UserID: s.userID, CanTakeOrders: canTakeOrders,
		})
		if err != nil {
			return err
		}
		s.membershipID = m.ID
		for _, r := range roles {
			if err := q.GrantRole(ctx, sqlcgen.GrantRoleParams{
				CompanyID: tn.company.ID, BranchID: tn.branch.ID, MembershipID: m.ID, Role: string(r),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("dar de alta a %s: %v", name, err)
	}
	return s
}

// accessOf lee las asignaciones de una persona en la empresa de tn y arma su identity.Access, que es
// como se usarán juntos store e identity.
func accessOf(t *testing.T, st *store.Store, tn tenant, userID uuid.UUID) identity.Access {
	t.Helper()
	ctx := t.Context()
	var ms []identity.Membership
	err := st.InCompany(ctx, tn.company.ID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListUserMemberships(ctx, sqlcgen.ListUserMembershipsParams{CompanyID: tn.company.ID, UserID: userID})
		if err != nil {
			return err
		}
		for _, row := range rows {
			m := identity.Membership{CompanyID: row.CompanyID, BranchID: row.BranchID, CanTakeOrders: row.CanTakeOrders, Archived: row.Archived}
			for _, r := range row.Roles {
				role, err := identity.ParseRole(r)
				if err != nil {
					return err
				}
				m.Roles = append(m.Roles, role)
			}
			ms = append(ms, m)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return identity.NewAccess(ms)
}

// TestStaffIsVisibleOnlyToTheirCompany comprueba la decisión de la 1.1.2 (users con RLS): una empresa
// solo ve a las personas que tienen una asignación en ella. Una persona que trabaja en las dos
// empresas se ve en las dos.
func TestStaffIsVisibleOnlyToTheirCompany(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	ana := addStaff(t, db.Store, a, "Ana", "ana@a.mx", true, identity.RoleCashier)
	beto := addStaff(t, db.Store, b, "Beto", "", false, identity.RoleCook)
	ctx := t.Context()

	// Gerente que trabaja en las dos empresas: se crea en A y B le da su propia asignación.
	gerente := addStaff(t, db.Store, a, "Gerente", "gerente@x.mx", false, identity.RoleAdmin)
	err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		_, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: b.company.ID, BranchID: b.branch.ID, UserID: gerente.userID})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		company tenant
		user    uuid.UUID
		visible bool
	}{
		{"A ve a Ana", a, ana.userID, true},
		{"A no ve a Beto", a, beto.userID, false},
		{"B ve a Beto", b, beto.userID, true},
		{"B no ve a Ana", b, ana.userID, false},
		{"A ve al gerente", a, gerente.userID, true},
		{"B también ve al gerente", b, gerente.userID, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := db.Store.InCompany(ctx, tc.company.company.ID, func(q *sqlcgen.Queries) error {
				_, err := q.GetUser(ctx, tc.user)
				if tc.visible {
					return err
				}
				return expectNoRows(err)
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}

	t.Run("el personal de la sucursal de A no incluye a nadie de B", func(t *testing.T) {
		err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
			list, err := q.ListBranchStaff(ctx, sqlcgen.ListBranchStaffParams{CompanyID: a.company.ID, BranchID: a.branch.ID})
			if err != nil {
				return err
			}
			var names []string
			for _, s := range list {
				names = append(names, s.Name)
			}
			if want := []string{"Ana", "Gerente"}; !slices.Equal(names, want) {
				t.Errorf("personal de A = %v, se esperaba %v", names, want)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("A no puede modificar a Beto, pero sí a Ana", func(t *testing.T) {
		err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
			n, err := q.RenameUser(ctx, sqlcgen.RenameUserParams{ID: beto.userID, Name: "Hackeado"})
			if err != nil {
				return err
			}
			if n != 0 {
				t.Error("A modificó a una persona de B")
			}
			n, err = q.RenameUser(ctx, sqlcgen.RenameUserParams{ID: ana.userID, Name: "Ana María"})
			if err == nil && n != 1 {
				t.Errorf("RenameUser(Ana) cambió %d filas, se esperaba 1", n)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("sin empresa declarada no se ve a nadie ni se puede crear a nadie", func(t *testing.T) {
		var n int
		if err := db.App.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("se vieron %d personas sin empresa declarada", n)
		}
		_, err := db.App.Exec(ctx, "INSERT INTO users (id, name) VALUES ($1, 'Intrusa')", uuid.NewV7())
		if code := sqlState(err); code != codeInsufficientPrivilege {
			t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, codeInsufficientPrivilege)
		}
	})
}

// TestNewUserIsInvisibleUntilAssigned documenta por qué CreateUser no usa RETURNING: recién creada,
// la persona no tiene asignación y RLS no deja leerla; en cuanto la tiene, sí.
func TestNewUserIsInvisibleUntilAssigned(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ctx := t.Context()
	id := uuid.NewV7()

	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: id, Name: "Nueva"}); err != nil {
			return err
		}
		if _, err := q.GetUser(ctx, id); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("antes de la asignación: err = %v, se esperaba pgx.ErrNoRows", err)
		}
		if _, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: a.company.ID, BranchID: a.branch.ID, UserID: id}); err != nil {
			return err
		}
		u, err := q.GetUser(ctx, id)
		if err != nil {
			return err
		}
		if u.Name != "Nueva" {
			t.Errorf("nombre = %q", u.Name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestMembershipMustBeInTheDeclaredCompany comprueba las dos barreras de una asignación: RLS (no se
// asigna a nadie en otra empresa) y la llave compuesta (no se mezcla la empresa A con una sucursal de B).
func TestMembershipMustBeInTheDeclaredCompany(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	ana := addStaff(t, db.Store, a, "Ana", "", false)
	ctx := t.Context()

	cases := []struct {
		name     string
		company  uuid.UUID // la empresa que se escribe en la fila
		branch   uuid.UUID
		wantCode string
	}{
		{"en la empresa B, declarada A: la rechaza RLS", b.company.ID, b.branch.ID, codeInsufficientPrivilege},
		{"empresa A con la sucursal de B: la rechaza la llave compuesta", a.company.ID, b.branch.ID, codeForeignKeyViolation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
				_, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: tc.company, BranchID: tc.branch, UserID: ana.userID})
				return err
			})
			if code := sqlState(err); code != tc.wantCode {
				t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, tc.wantCode)
			}
		})
	}
}

// TestRolesCanBeRevokedAndGrantedAgain comprueba quitar y volver a dar un rol sin borrar filas, y que
// identity.Access lo refleja.
func TestRolesCanBeRevokedAndGrantedAgain(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "", true, identity.RoleCashier, identity.RoleWaiter)
	ctx := t.Context()

	roles := func() []string {
		var out []string
		err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
			list, err := q.ListBranchStaff(ctx, sqlcgen.ListBranchStaffParams{CompanyID: a.company.ID, BranchID: a.branch.ID})
			if err == nil && len(list) == 1 {
				out = list[0].Roles
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	change := func(grant bool) {
		err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
			if grant {
				return q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: a.company.ID, BranchID: a.branch.ID, MembershipID: ana.membershipID, Role: "MES"})
			}
			n, err := q.RevokeRole(ctx, sqlcgen.RevokeRoleParams{CompanyID: a.company.ID, MembershipID: ana.membershipID, Role: "MES"})
			if err == nil && n != 1 {
				t.Errorf("RevokeRole cambió %d filas, se esperaba 1", n)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	if got := roles(); !slices.Equal(got, []string{"CAJ", "MES"}) {
		t.Fatalf("roles al inicio = %v", got)
	}
	change(false)
	if got := roles(); !slices.Equal(got, []string{"CAJ"}) {
		t.Errorf("después de quitar MES = %v, se esperaba [CAJ]", got)
	}
	if accessOf(t, db.Store, a, ana.userID).HasRole(a.branch.ID, identity.RoleWaiter) {
		t.Error("identity todavía la ve como mesera")
	}
	change(true)
	if got := roles(); !slices.Equal(got, []string{"CAJ", "MES"}) {
		t.Errorf("después de volver a dar MES = %v, se esperaba [CAJ MES]", got)
	}

	var rows int
	if err := db.Admin.QueryRow(ctx, "SELECT count(*) FROM membership_roles WHERE membership_id = $1", ana.membershipID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 2 {
		t.Errorf("hay %d filas de roles, se esperaban 2 (reactivar no crea otra)", rows)
	}
}

// TestArchivedMembershipLosesAccessButKeepsHistory comprueba CU-023: dar de baja le quita la entrada
// (identity no le da permisos y ya no aparece en el personal), pero la fila se conserva.
func TestArchivedMembershipLosesAccessButKeepsHistory(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "", true, identity.RoleCashier)
	ctx := t.Context()

	if !accessOf(t, db.Store, a, ana.userID).CanTakeOrders(a.branch.ID) {
		t.Fatal("antes de la baja debería poder atender pedidos")
	}
	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		n, err := q.ArchiveMembership(ctx, sqlcgen.ArchiveMembershipParams{CompanyID: a.company.ID, ID: ana.membershipID})
		if err == nil && n != 1 {
			t.Errorf("ArchiveMembership cambió %d filas, se esperaba 1", n)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	acc := accessOf(t, db.Store, a, ana.userID)
	if acc.WorksIn(a.branch.ID) || acc.CanTakeOrders(a.branch.ID) || acc.HasRole(a.branch.ID, identity.RoleCashier) {
		t.Error("después de la baja todavía tiene permisos")
	}
	err = db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		list, err := q.ListBranchStaff(ctx, sqlcgen.ListBranchStaffParams{CompanyID: a.company.ID, BranchID: a.branch.ID})
		if len(list) != 0 {
			t.Errorf("después de la baja aparece en el personal: %v", list)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var kept int
	if err := db.Admin.QueryRow(ctx, "SELECT count(*) FROM memberships WHERE id = $1 AND archived_at IS NOT NULL", ana.membershipID).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if kept != 1 {
		t.Error("la asignación se borró en lugar de archivarse")
	}
}

// TestIdentityConstraintsRejectBadData comprueba los CHECK y únicos de identidad: un rol inventado,
// un tipo de dispositivo inventado, el mismo correo con otras mayúsculas y dos asignaciones de la
// misma persona en la misma sucursal.
func TestIdentityConstraintsRejectBadData(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "ana@a.mx", false)
	ctx := t.Context()

	cases := []struct {
		name     string
		run      func(q *sqlcgen.Queries) error
		wantCode string
	}{
		{"un rol inventado", func(q *sqlcgen.Queries) error {
			return q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: a.company.ID, BranchID: a.branch.ID, MembershipID: ana.membershipID, Role: "SUP"})
		}, codeCheckViolation},
		{"un tipo de dispositivo inventado", func(q *sqlcgen.Queries) error {
			_, err := q.CreateDevice(ctx, sqlcgen.CreateDeviceParams{CompanyID: a.company.ID, BranchID: a.branch.ID, Name: "Impresora", Kind: "printer"})
			return err
		}, codeCheckViolation},
		{"el mismo correo con otras mayúsculas", func(q *sqlcgen.Queries) error {
			return q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: uuid.NewV7(), Name: "Otra Ana", Email: text("ANA@a.mx")})
		}, codeUniqueViolation},
		{"un correo sin arroba", func(q *sqlcgen.Queries) error {
			return q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: uuid.NewV7(), Name: "Sin arroba", Email: text("ana.a.mx")})
		}, codeCheckViolation},
		{"dos asignaciones de la misma persona en la misma sucursal", func(q *sqlcgen.Queries) error {
			_, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: a.company.ID, BranchID: a.branch.ID, UserID: ana.userID})
			return err
		}, codeUniqueViolation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := db.Store.InCompany(ctx, a.company.ID, tc.run)
			if code := sqlState(err); code != tc.wantCode {
				t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, tc.wantCode)
			}
		})
	}
}

// TestDevicesAreSeparatedByCompany comprueba que los dispositivos de A no se ven desde B.
func TestDevicesAreSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	ctx := t.Context()

	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		_, err := q.CreateDevice(ctx, sqlcgen.CreateDeviceParams{CompanyID: a.company.ID, BranchID: a.branch.ID, Name: "Tablet de sala", Kind: "tablet"})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		as      tenant
		wantLen int
	}{
		{"A ve su tablet", a, 1},
		{"B no ve la tablet de A aunque pida la sucursal de A", b, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := db.Store.InCompany(ctx, tc.as.company.ID, func(q *sqlcgen.Queries) error {
				list, err := q.ListDevices(ctx, sqlcgen.ListDevicesParams{CompanyID: a.company.ID, BranchID: a.branch.ID})
				if len(list) != tc.wantLen {
					t.Errorf("se vieron %d dispositivos, se esperaban %d", len(list), tc.wantLen)
				}
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestRolesMatchDatabaseCheck vigila que identity.AllRoles y el CHECK de membership_roles.role tengan
// exactamente las mismas claves: si alguien agrega un rol en un lado y no en el otro, falla aquí.
func TestRolesMatchDatabaseCheck(t *testing.T) {
	db := storetest.New(t)
	var def string
	// El CHECK que trabaja sobre la columna role (conkey son sus columnas). Buscarlo por columna y no
	// por texto evita comparar otro CHECK que solo mencione la palabra «role».
	err := db.Admin.QueryRow(t.Context(), `
		SELECT pg_get_constraintdef(c.oid)
		FROM pg_constraint c
		JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attname = 'role'
		WHERE c.conrelid = 'membership_roles'::regclass AND c.contype = 'c' AND c.conkey = ARRAY[a.attnum]`).Scan(&def)
	if err != nil {
		t.Fatal(err)
	}
	// La definición se ve como: CHECK ((role = ANY (ARRAY['ADM'::text, 'CAJ'::text, …])))
	var inDB []string
	for _, m := range regexp.MustCompile(`'([A-Z]+)'`).FindAllStringSubmatch(def, -1) {
		inDB = append(inDB, m[1])
	}
	var inGo []string
	for _, r := range identity.AllRoles {
		inGo = append(inGo, string(r))
	}
	slices.Sort(inDB)
	slices.Sort(inGo)
	if !slices.Equal(inDB, inGo) {
		t.Errorf("roles en la base %v, en identity %v; deben ser los mismos", inDB, inGo)
	}
}

// execAs ejecuta una sentencia SQL suelta con la empresa declarada, como lo haría una consulta mal
// escrita dentro de InCompany, y deshace la transacción al final para no dejar cambios.
func execAs(t *testing.T, db *storetest.DB, companyID uuid.UUID, sql string, args ...any) (pgconn.CommandTag, error) {
	t.Helper()
	ctx := t.Context()
	tx, err := db.App.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Rollback al salir: esta función solo prueba si la sentencia se permite, no guarda nada.
	defer func() { _ = tx.Rollback(ctx) }() // Si falla, la conexión se descarta; no afecta la prueba.
	if _, err := tx.Exec(ctx, "SELECT set_config('app.company_id', $1, true)", companyID.String()); err != nil {
		t.Fatal(err)
	}
	return tx.Exec(ctx, sql, args...)
}

// TestAppCannotChangeSomeonesEmailOrArchiveThemGlobally comprueba la corrección de la revisión de la
// 1.1.2: la fila de users es una sola para todas las empresas, así que la API no puede cambiar el
// correo ni archivar a alguien en todo Umami (permisos por columna), y una empresa solo modifica a
// quien tiene una asignación ACTIVA en ella.
func TestAppCannotChangeSomeonesEmailOrArchiveThemGlobally(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	gerente := addStaff(t, db.Store, a, "Gerente", "gerente@x.mx", false, identity.RoleAdmin)
	ctx := t.Context()
	// El gerente también trabaja en B.
	err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		_, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: b.company.ID, BranchID: b.branch.ID, UserID: gerente.userID})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		as   uuid.UUID
		sql  string
	}{
		{"B no puede cambiarle el correo al gerente compartido", b.company.ID, "UPDATE users SET email = 'intruso@b.mx' WHERE id = $1"},
		{"A tampoco: el correo no se cambia desde una empresa", a.company.ID, "UPDATE users SET email = 'otro@a.mx' WHERE id = $1"},
		{"B no puede archivarlo en todo Umami", b.company.ID, "UPDATE users SET archived_at = now() WHERE id = $1"},
		{"nadie puede volverlo superadministrador", a.company.ID, "UPDATE users SET is_platform_admin = true WHERE id = $1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := execAs(t, db, tc.as, tc.sql, gerente.userID)
			if code := sqlState(err); code != codeInsufficientPrivilege {
				t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, codeInsufficientPrivilege)
			}
		})
	}

	t.Run("una empresa de la que la persona ya se fue no puede modificarla", func(t *testing.T) {
		// B da de baja al gerente; A lo sigue teniendo activo.
		err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
			list, err := q.ListUserMemberships(ctx, sqlcgen.ListUserMembershipsParams{CompanyID: b.company.ID, UserID: gerente.userID})
			if err != nil || len(list) != 1 {
				return errors.Join(err, errors.New("se esperaba una asignación en B"))
			}
			_, err = q.ArchiveMembership(ctx, sqlcgen.ArchiveMembershipParams{CompanyID: b.company.ID, ID: list[0].ID})
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		rename := func(as tenant) int64 {
			var n int64
			err := db.Store.InCompany(ctx, as.company.ID, func(q *sqlcgen.Queries) error {
				var err error
				n, err = q.RenameUser(ctx, sqlcgen.RenameUserParams{ID: gerente.userID, Name: "Gerente " + as.company.Name})
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			return n
		}
		if n := rename(b); n != 0 {
			t.Errorf("B (asignación archivada) cambió %d filas, se esperaba 0", n)
		}
		if n := rename(a); n != 1 {
			t.Errorf("A (asignación activa) cambió %d filas, se esperaba 1", n)
		}
	})
}

// TestGloballyArchivedUserLosesAccess comprueba la corrección de la revisión: si se archiva a la
// persona en todo Umami (lo hará la plataforma; aquí, el administrador de la base), sus asignaciones
// activas ya no le dan permisos.
func TestGloballyArchivedUserLosesAccess(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "", true, identity.RoleCashier)

	if !accessOf(t, db.Store, a, ana.userID).HasRole(a.branch.ID, identity.RoleCashier) {
		t.Fatal("antes de archivarla debería ser cajera")
	}
	if _, err := db.Admin.Exec(t.Context(), "UPDATE users SET archived_at = now() WHERE id = $1", ana.userID); err != nil {
		t.Fatal(err)
	}
	acc := accessOf(t, db.Store, a, ana.userID)
	if acc.WorksIn(a.branch.ID) || acc.HasRole(a.branch.ID, identity.RoleCashier) || acc.CanTakeOrders(a.branch.ID) {
		t.Error("archivada en todo Umami, todavía tiene permisos")
	}
}

// TestSomeoneWhoLeftCanComeBack comprueba la corrección de la revisión: quien se fue y regresa se
// reactiva en su misma asignación (no se puede crear otra) y recupera sus permisos.
func TestSomeoneWhoLeftCanComeBack(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "", true, identity.RoleCashier)
	ctx := t.Context()

	update := func(name string, fn func(q *sqlcgen.Queries) (int64, error)) {
		t.Helper()
		err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
			n, err := fn(q)
			if err == nil && n != 1 {
				t.Errorf("%s cambió %d filas, se esperaba 1", name, n)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	update("ArchiveMembership", func(q *sqlcgen.Queries) (int64, error) {
		return q.ArchiveMembership(ctx, sqlcgen.ArchiveMembershipParams{CompanyID: a.company.ID, ID: ana.membershipID})
	})

	t.Run("crear otra asignación en la misma sucursal no se permite", func(t *testing.T) {
		err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
			_, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: a.company.ID, BranchID: a.branch.ID, UserID: ana.userID})
			return err
		})
		if code := sqlState(err); code != codeUniqueViolation {
			t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, codeUniqueViolation)
		}
	})

	update("ReactivateMembership", func(q *sqlcgen.Queries) (int64, error) {
		return q.ReactivateMembership(ctx, sqlcgen.ReactivateMembershipParams{CompanyID: a.company.ID, ID: ana.membershipID})
	})
	acc := accessOf(t, db.Store, a, ana.userID)
	if !acc.HasRole(a.branch.ID, identity.RoleCashier) || !acc.CanTakeOrders(a.branch.ID) {
		t.Error("al regresar no recuperó su rol ni su permiso")
	}
}

// TestStaffWithoutRolesHasAnEmptyRoleList comprueba que una persona sin ningún rol (por ejemplo, alguien
// que solo atiende pedidos) sale con la lista de roles vacía, no con un rol nulo. Lo encontró la
// revisión de la 1.1.2: el LEFT JOIN sin roles dejaba {NULL}.
func TestStaffWithoutRolesHasAnEmptyRoleList(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ana := addStaff(t, db.Store, a, "Ana", "", true) // Sin roles, solo «Atender pedidos».
	ctx := t.Context()

	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		staff, err := q.ListBranchStaff(ctx, sqlcgen.ListBranchStaffParams{CompanyID: a.company.ID, BranchID: a.branch.ID})
		if err != nil {
			return err
		}
		if len(staff) != 1 || len(staff[0].Roles) != 0 {
			t.Errorf("ListBranchStaff = %+v, se esperaba Ana sin roles", staff)
		}
		ms, err := q.ListUserMemberships(ctx, sqlcgen.ListUserMembershipsParams{CompanyID: a.company.ID, UserID: ana.userID})
		if err != nil {
			return err
		}
		if len(ms) != 1 || len(ms[0].Roles) != 0 {
			t.Errorf("ListUserMemberships = %+v, se esperaba una asignación sin roles", ms)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !accessOf(t, db.Store, a, ana.userID).CanTakeOrders(a.branch.ID) {
		t.Error("sin roles, debería poder atender pedidos")
	}
}

// TestLoadAccessReadsFreshPermissionsPerCompany comprueba store.LoadAccess, que usa el middleware de permisos: lee
// los roles de la empresa pedida (no los de otra donde la persona también trabaja) y, al quitarle un rol, la
// siguiente lectura ya no lo trae.
func TestLoadAccessReadsFreshPermissionsPerCompany(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	ana := addStaff(t, db.Store, a, "Ana", "", false, identity.RoleAdmin)
	err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: b.company.ID, BranchID: b.branch.ID, UserID: ana.userID})
		if err != nil {
			return err
		}
		return q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: b.company.ID, BranchID: b.branch.ID, MembershipID: m.ID, Role: "MES"})
	})
	if err != nil {
		t.Fatal(err)
	}

	accA, err := db.Store.LoadAccess(ctx, a.company.ID, ana.userID)
	if err != nil {
		t.Fatal(err)
	}
	if !accA.Can(a.branch.ID, identity.PermManageDevices) || accA.WorksIn(b.branch.ID) {
		t.Errorf("en A: administra=%v, ve la sucursal de B=%v", accA.Can(a.branch.ID, identity.PermManageDevices), accA.WorksIn(b.branch.ID))
	}
	accB, _ := db.Store.LoadAccess(ctx, b.company.ID, ana.userID)
	if accB.Can(b.branch.ID, identity.PermManageDevices) || !accB.Can(b.branch.ID, identity.PermRequestApproval) {
		t.Error("en B es mesera: no administra dispositivos y sí pide autorizaciones")
	}

	err = db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		_, err := q.RevokeRole(ctx, sqlcgen.RevokeRoleParams{CompanyID: a.company.ID, MembershipID: ana.membershipID, Role: "ADM"})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if acc, _ := db.Store.LoadAccess(ctx, a.company.ID, ana.userID); acc.Can(a.branch.ID, identity.PermManageDevices) {
		t.Error("le quitaron ADM y todavía administra dispositivos")
	}
}
