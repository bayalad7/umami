// Pruebas de separación por empresa (ADR-0011): una empresa no ve ni toca lo de otra, y sin empresa
// declarada no se ve nada. Corren contra PostgreSQL real con el rol de la API (umami_app); ver
// storetest para cómo se arma cada base.
//
// package store_test (con _test) es un paquete aparte: las pruebas solo usan lo exportado de store,
// igual que lo usará el resto del backend.
package store_test

import (
	"context" // Contexto de cada operación.
	"errors"  // errors.As para revisar el código de error de PostgreSQL.
	"testing" // Pruebas de Go.
	"time"    // time.Second: tiempo límite de una consulta en la prueba del panic.
	"uuid"    // Identificadores UUIDv7.

	"github.com/jackc/pgx/v5"         // pgx.ErrNoRows: la consulta no encontró la fila.
	"github.com/jackc/pgx/v5/pgconn"  // pgconn.PgError: el error con el código SQLSTATE de PostgreSQL.
	"github.com/jackc/pgx/v5/pgtype"  // pgtype.Time: la hora del día de PostgreSQL (puede ser nula).
	"github.com/jackc/pgx/v5/pgxpool" // pgxpool.ParseConfig: un pool con una sola conexión.

	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// Códigos SQLSTATE de PostgreSQL que esperan las pruebas.
const (
	// 42501: falta de permiso; también lo usa RLS cuando una fila nueva no cumple la política.
	codeInsufficientPrivilege = "42501"
	// 23503: la llave foránea apunta a una fila que no existe.
	codeForeignKeyViolation = "23503"
)

// tenant es una empresa de prueba con una sucursal.
type tenant struct {
	company sqlcgen.CreateCompanyRow // Las columnas que devuelve CreateCompany (sin las de la página de pedidos, 00013).
	branch  sqlcgen.CreateBranchRow
}

// newTenant crea una empresa y su sucursal como lo hará la API: dentro de InCompany.
func newTenant(t *testing.T, st *store.Store, name, folioPrefix string) tenant {
	t.Helper()
	ctx := t.Context()
	id := uuid.NewV7()
	var tn tenant
	err := st.InCompany(ctx, id, func(q *sqlcgen.Queries) error {
		var err error
		tn.company, err = q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: id, Name: name})
		if err != nil {
			return err
		}
		tn.branch, err = q.CreateBranch(ctx, sqlcgen.CreateBranchParams{
			CompanyID:   id,
			Name:        name + " Centro",
			FolioPrefix: folioPrefix,
			Timezone:    "America/Mexico_City",
			// pgtype.Time guarda la hora en microsegundos desde la medianoche: 05:00.
			BusinessDayStartsAt: pgtype.Time{Microseconds: 5 * 3600 * 1_000_000, Valid: true},
			Currency:            "MXN",
		})
		return err
	})
	if err != nil {
		t.Fatalf("crear la empresa %s: %v", name, err)
	}
	return tn
}

// sqlState devuelve el código SQLSTATE de un error de PostgreSQL, o "" si no lo es.
//
// errors.As busca dentro de la cadena de errores (los %w) uno del tipo *pgconn.PgError y, si lo
// encuentra, lo deja en pgErr.
func sqlState(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

// TestCompanyCannotReachAnotherCompanysRows comprueba que, declarada la empresa A, ninguna consulta
// llega a las filas de la empresa B, aunque se le pase el id de B a propósito.
func TestCompanyCannotReachAnotherCompanysRows(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")

	// Cada caso es una consulta que, como empresa A, intenta llegar a algo de B. Si wantCode no está
	// vacío, PostgreSQL debe rechazarla con ese código; si está vacío, debe correr sin error y sin
	// tocar nada de B.
	cases := []struct {
		name     string
		wantCode string
		run      func(ctx context.Context, q *sqlcgen.Queries) error
	}{
		{
			name: "leer la empresa B por su id no la encuentra",
			run: func(ctx context.Context, q *sqlcgen.Queries) error {
				_, err := q.GetCompany(ctx, b.company.ID)
				return expectNoRows(err)
			},
		},
		{
			name: "leer la sucursal de B con el company_id de B no la encuentra",
			run: func(ctx context.Context, q *sqlcgen.Queries) error {
				_, err := q.GetBranch(ctx, sqlcgen.GetBranchParams{CompanyID: b.company.ID, ID: b.branch.ID})
				return expectNoRows(err)
			},
		},
		{
			name: "listar sucursales con el company_id de B devuelve una lista vacía",
			run: func(ctx context.Context, q *sqlcgen.Queries) error {
				list, err := q.ListBranches(ctx, b.company.ID)
				if err != nil {
					return err
				}
				if len(list) != 0 {
					return errors.New("se vieron sucursales de otra empresa")
				}
				return nil
			},
		},
		{
			name: "renombrar la sucursal de B no cambia ninguna fila",
			run: func(ctx context.Context, q *sqlcgen.Queries) error {
				n, err := q.RenameBranch(ctx, sqlcgen.RenameBranchParams{CompanyID: b.company.ID, ID: b.branch.ID, Name: "Hackeada"})
				if err != nil {
					return err
				}
				if n != 0 {
					return errors.New("se modificó una sucursal de otra empresa")
				}
				return nil
			},
		},
		{
			name: "renombrar la empresa B no cambia ninguna fila",
			run: func(ctx context.Context, q *sqlcgen.Queries) error {
				n, err := q.RenameCompany(ctx, sqlcgen.RenameCompanyParams{ID: b.company.ID, Name: "Hackeada"})
				if err != nil {
					return err
				}
				if n != 0 {
					return errors.New("se modificó otra empresa")
				}
				return nil
			},
		},
		{
			name:     "crear una sucursal con el company_id de B la rechaza RLS",
			wantCode: codeInsufficientPrivilege,
			run: func(ctx context.Context, q *sqlcgen.Queries) error {
				_, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{
					CompanyID: b.company.ID, Name: "Intrusa", FolioPrefix: "ZZZ", Timezone: "America/Mexico_City",
					BusinessDayStartsAt: pgtype.Time{Valid: true}, Currency: "MXN",
				})
				return err
			},
		},
		{
			name:     "crear otra empresa con un id distinto al declarado la rechaza RLS",
			wantCode: codeInsufficientPrivilege,
			run: func(ctx context.Context, q *sqlcgen.Queries) error {
				_, err := q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: uuid.NewV7(), Name: "Otra"})
				return err
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			// Si la consulta falla, InCompany deshace la transacción y nos devuelve ese error.
			err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
				return tc.run(ctx, q)
			})
			if tc.wantCode == "" && err != nil {
				t.Fatal(err)
			}
			if tc.wantCode != "" && sqlState(err) != tc.wantCode {
				t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, tc.wantCode)
			}
		})
	}

	// Y lo de B sigue intacto: lo comprobamos con el administrador, que se salta RLS.
	var name string
	if err := db.Admin.QueryRow(t.Context(), "SELECT name FROM branches WHERE id = $1", b.branch.ID).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Tacos B Centro" {
		t.Errorf("la sucursal de B cambió a %q", name)
	}
}

// TestCompanySeesItsOwnRows es el caso contrario: dentro de su empresa, A sí ve y modifica lo suyo.
// Sin esta prueba, una política que no dejara ver nada también pasaría la anterior.
func TestCompanySeesItsOwnRows(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ctx := t.Context()

	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		list, err := q.ListBranches(ctx, a.company.ID)
		if err != nil {
			return err
		}
		if len(list) != 1 || list[0].ID != a.branch.ID {
			t.Errorf("ListBranches = %v, se esperaba solo la sucursal de A", list)
		}
		n, err := q.RenameBranch(ctx, sqlcgen.RenameBranchParams{CompanyID: a.company.ID, ID: a.branch.ID, Name: "Matriz"})
		if err != nil {
			return err
		}
		if n != 1 {
			t.Errorf("RenameBranch cambió %d filas, se esperaba 1", n)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if a.branch.Currency != "MXN" {
		t.Errorf("la moneda de la sucursal es %q, se esperaba MXN", a.branch.Currency)
	}
}

// TestWithoutCompanyNothingIsVisible comprueba la falla cerrada: sin empresa declarada, el rol de la
// API no ve ni escribe ninguna fila de negocio, aunque existan.
func TestWithoutCompanyNothingIsVisible(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ctx := t.Context()

	t.Run("InCompany con el UUID vacío se rechaza antes de llegar a la base", func(t *testing.T) {
		err := db.Store.InCompany(ctx, uuid.Nil(), func(q *sqlcgen.Queries) error { return nil })
		if !errors.Is(err, store.ErrNoCompany) {
			t.Fatalf("err = %v, se esperaba store.ErrNoCompany", err)
		}
	})

	for _, table := range []string{"companies", "branches"} {
		t.Run("sin empresa no se ve ninguna fila de "+table, func(t *testing.T) {
			var n int
			// Directo al pool de la API, sin InCompany: así quedaría una consulta que olvidó la empresa.
			if err := db.App.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 0 {
				t.Errorf("se vieron %d filas de %s sin empresa declarada", n, table)
			}
		})
	}

	t.Run("sin empresa no se puede insertar", func(t *testing.T) {
		_, err := db.App.Exec(ctx,
			"INSERT INTO branches (company_id, name, folio_prefix, business_day_starts_at) VALUES ($1, 'X', 'XXX', '05:00')",
			a.company.ID)
		if code := sqlState(err); code != codeInsufficientPrivilege {
			t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, codeInsufficientPrivilege)
		}
	})

	t.Run("Global lee el catálogo de monedas pero no las sucursales", func(t *testing.T) {
		err := db.Store.Global(func(q *sqlcgen.Queries) error {
			cur, err := q.GetCurrency(ctx, "MXN")
			if err != nil {
				return err
			}
			if cur.Decimals != 2 {
				t.Errorf("MXN tiene %d decimales, se esperaban 2", cur.Decimals)
			}
			list, err := q.ListBranches(ctx, a.company.ID)
			if err != nil {
				return err
			}
			if len(list) != 0 {
				t.Errorf("Global vio %d sucursales", len(list))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

// TestCompanyDeclarationEndsWithTransaction comprueba que la empresa declarada no se queda «pegada»
// en la conexión: al terminar InCompany, la misma conexión vuelve al pool sin empresa y la siguiente
// consulta no ve nada.
func TestCompanyDeclarationEndsWithTransaction(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ctx := t.Context()

	// Un pool de UNA sola conexión: la consulta de después usa por fuerza la misma conexión que
	// usó InCompany.
	cfg, err := pgxpool.ParseConfig(db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	st := store.New(pool)

	err = st.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		list, err := q.ListBranches(ctx, a.company.ID)
		if len(list) != 1 {
			t.Errorf("dentro de InCompany se vieron %d sucursales, se esperaba 1", len(list))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	var visible int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM branches").Scan(&visible); err != nil {
		t.Fatal(err)
	}
	if visible != 0 {
		t.Errorf("después de InCompany la conexión todavía ve %d sucursales: la empresa quedó pegada", visible)
	}
}

// TestInCompanyRollsBackWhenFnFails comprueba que si fn devuelve un error, nada de lo que hizo se
// guarda.
func TestInCompanyRollsBackWhenFnFails(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ctx := t.Context()
	boom := errors.New("falla a propósito")

	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		if _, err := q.RenameBranch(ctx, sqlcgen.RenameBranchParams{CompanyID: a.company.ID, ID: a.branch.ID, Name: "No debe quedar"}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, se esperaba el error de fn", err)
	}
	var name string
	if err := db.Admin.QueryRow(ctx, "SELECT name FROM branches WHERE id = $1", a.branch.ID).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Mariscos A Centro" {
		t.Errorf("el nombre quedó en %q: no se deshizo la transacción", name)
	}
}

// TestInCompanyRollsBackWhenFnPanics comprueba que un panic dentro de fn no deja la conexión fuera
// del pool con la transacción abierta. Con un pool de UNA conexión, si la conexión no regresara,
// la consulta de después se quedaría esperando hasta el tiempo límite.
func TestInCompanyRollsBackWhenFnPanics(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ctx := t.Context()

	cfg, err := pgxpool.ParseConfig(db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	// pool.Close espera a que regresen todas las conexiones prestadas. Si el error que buscamos
	// existiera, una conexión nunca regresaría y Close se quedaría esperando para siempre. Por eso
	// lo cerramos en una goroutine (una función que corre al mismo tiempo que la prueba) y le damos
	// 5 segundos: si no termina, la prueba falla en lugar de colgarse. La base se borra después con
	// DROP DATABASE ... WITH (FORCE), que corta esa conexión.
	t.Cleanup(func() {
		closed := make(chan struct{}) // Un canal: la goroutine avisa por aquí que terminó.
		go func() {
			pool.Close()
			close(closed)
		}()
		select { // select espera lo que pase primero: el aviso o el tiempo límite.
		case <-closed:
		case <-time.After(5 * time.Second):
			t.Error("el pool no se pudo cerrar: una conexión quedó prestada después del panic")
		}
	})
	st := store.New(pool)

	// Esta función anónima se llama de inmediato (los () del final). recover() detiene el panic que
	// viene de InCompany: así la prueba sigue y puede revisar cómo quedó todo. recover solo funciona
	// dentro de una función diferida (defer).
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("se esperaba un panic")
			}
		}()
		_ = st.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
			if _, err := q.RenameBranch(ctx, sqlcgen.RenameBranchParams{CompanyID: a.company.ID, ID: a.branch.ID, Name: "No debe quedar"}); err != nil {
				return err
			}
			panic("falla grave a propósito")
		})
	}()

	// La única conexión del pool tiene que estar libre y sin empresa: la consulta responde pronto
	// (un tiempo límite de 5 s convierte «se quedó esperando» en un error) y no ve sucursales.
	waitCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var visible int
	if err := pool.QueryRow(waitCtx, "SELECT count(*) FROM branches").Scan(&visible); err != nil {
		t.Fatalf("la conexión no regresó al pool después del panic: %v", err)
	}
	if visible != 0 {
		t.Errorf("después del panic la conexión ve %d sucursales: la transacción quedó abierta", visible)
	}

	// Y el cambio de dentro de fn no se guardó.
	var name string
	if err := db.Admin.QueryRow(ctx, "SELECT name FROM branches WHERE id = $1", a.branch.ID).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Mariscos A Centro" {
		t.Errorf("el nombre quedó en %q: no se deshizo la transacción", name)
	}
}

// TestAppRoleCannotBypassRowLevelSecurity comprueba que el rol de la API no tiene forma de apagar ni
// de saltarse RLS, ni de borrar filas.
func TestAppRoleCannotBypassRowLevelSecurity(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()

	cases := []struct {
		name string
		sql  string
		code string
	}{
		{"no puede apagar RLS de una tabla", "ALTER TABLE branches DISABLE ROW LEVEL SECURITY", codeInsufficientPrivilege},
		{"no puede quitar el FORCE", "ALTER TABLE branches NO FORCE ROW LEVEL SECURITY", codeInsufficientPrivilege},
		{"no puede borrar la política", "DROP POLICY company_isolation ON branches", codeInsufficientPrivilege},
		{"no puede borrar filas", "DELETE FROM branches", codeInsufficientPrivilege},
		{"no puede vaciar la tabla", "TRUNCATE branches", codeInsufficientPrivilege},
		{"no puede crear tablas", "CREATE TABLE intrusa (id int)", codeInsufficientPrivilege},
		{"no puede cambiar el catálogo de monedas", "UPDATE currencies SET decimals = 0 WHERE code = 'MXN'", codeInsufficientPrivilege},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.App.Exec(ctx, tc.sql)
			if code := sqlState(err); code != tc.code {
				t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, tc.code)
			}
		})
	}

	t.Run("row_security = off no muestra filas: da error", func(t *testing.T) {
		// Con row_security apagado, PostgreSQL da error en lugar de devolver filas sin filtrar
		// cuando la consulta toca una tabla con RLS y el rol no puede saltárselo.
		conn, err := db.App.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Release()
		if _, err := conn.Exec(ctx, "SET row_security = off"); err != nil {
			t.Fatal(err)
		}
		// Regresamos el valor normal al terminar, para no dejar la conexión del pool cambiada.
		defer func() {
			if _, err := conn.Exec(context.Background(), "RESET row_security"); err != nil {
				t.Errorf("RESET row_security: %v", err)
			}
		}()
		var n int
		err = conn.QueryRow(ctx, "SELECT count(*) FROM branches").Scan(&n)
		if code := sqlState(err); code != codeInsufficientPrivilege {
			t.Fatalf("err = %v (filas: %d), se esperaba SQLSTATE %s", err, n, codeInsufficientPrivilege)
		}
	})
}

// TestCompositeForeignKeyRejectsAnotherCompanysParent comprueba la segunda barrera (ADR-0023 §1): una
// tabla hija con llave (company_id, branch_id) no puede apuntar a la sucursal de otra empresa, aunque
// el id de la sucursal exista. Las llaves foráneas las revisa PostgreSQL sin RLS, así que la llave
// compuesta es la que lo impide.
//
// Crea en la base de esta prueba (que se borra al terminar) una tabla hija con la misma forma que
// tendrán las tablas de sucursal del modelo, como lo haría una migración: con el rol dueño. Una tabla
// temporal no sirve porque PostgreSQL no deja que apunte a una tabla permanente. La prueba de esquema
// TestForeignKeysIncludeCompanyID comprueba que las tablas reales sigan la misma forma.
func TestCompositeForeignKeyRejectsAnotherCompanysParent(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	ctx := t.Context()

	owner, err := pgx.Connect(ctx, db.OwnerURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = owner.Close(context.Background()) }() // Error al cerrar: no cambia el resultado.
	_, err = owner.Exec(ctx, `
		CREATE TABLE child (
			company_id uuid NOT NULL,
			branch_id uuid NOT NULL,
			FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id)
		);
		GRANT SELECT, INSERT ON child TO umami_app;`)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		company  uuid.UUID
		branch   uuid.UUID
		wantCode string // "" = se debe aceptar
	}{
		{"la empresa A con su propia sucursal se acepta", a.company.ID, a.branch.ID, ""},
		{"la empresa A con la sucursal de B se rechaza", a.company.ID, b.branch.ID, codeForeignKeyViolation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.App.Exec(ctx, "INSERT INTO child (company_id, branch_id) VALUES ($1, $2)", tc.company, tc.branch)
			if code := sqlState(err); code != tc.wantCode {
				t.Fatalf("err = %v, se esperaba SQLSTATE %q", err, tc.wantCode)
			}
		})
	}
}

// expectNoRows convierte «no se encontró la fila» en éxito y cualquier otra cosa en error.
func expectNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err == nil {
		return errors.New("se encontró una fila de otra empresa")
	}
	return err
}
