// Pruebas del esquema: revisan reglas del modelo de datos sobre TODAS las tablas, las que hay hoy y
// las que traigan las migraciones futuras. Si alguien agrega una tabla sin comentario, sin RLS o con
// una llave foránea simple entre tablas de empresa, la prueba falla y dice cuál.
//
// Leen el catálogo de PostgreSQL (pg_class, pg_attribute, pg_constraint…), que describe cada
// tabla, columna y restricción de la base.
package store_test

import (
	"slices"  // slices.Contains: buscar en una lista.
	"testing" // Pruebas de Go.

	"github.com/jackc/pgx/v5" // pgx.CollectRows: leer todas las filas de una consulta en un slice.

	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// globalTables son las tablas que, a propósito, NO llevan company_id ni Row Level Security.
// Cada una dice por qué (ADR-0011 y convención 2 de modelo-de-datos.md). Agregar una tabla aquí es
// una decisión que se revisa: sin estar en esta lista, toda tabla debe tener RLS forzado.
var globalTables = []string{
	"currencies",       // Catálogo c_Moneda del SAT: público e igual para todas las empresas.
	"taxes",            // Catálogo c_Impuesto del SAT.
	"tax_factor_types", // Catálogo c_TipoFactor del SAT.
	"tax_rates",        // Catálogo c_TasaOCuota del SAT.
	"tax_objects",      // Catálogo c_ObjetoImp del SAT.
	"goose_db_version", // Tabla de goose con las migraciones aplicadas (ADR-0025). No es de negocio.
}

// notOurs son tablas que no crean nuestras migraciones y por eso no llevan nuestros comentarios.
var notOurs = []string{"goose_db_version"}

// queryStrings corre una consulta que devuelve una sola columna de texto y la junta en un slice.
func queryStrings(t *testing.T, db *storetest.DB, sql string, args ...any) []string {
	t.Helper()
	rows, err := db.Admin.Query(t.Context(), sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	// CollectRows recorre las filas y las convierte con RowTo[string]; también cierra rows.
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestEveryTableAndColumnHasComment comprueba la regla de ADR-0023 §12: cada tabla y cada columna
// tiene su COMMENT ON (en español), que es su documentación dentro de la base y en el código de sqlc.
func TestEveryTableAndColumnHasComment(t *testing.T) {
	db := storetest.New(t)

	// relkind 'r' = tabla normal, 'p' = tabla particionada. obj_description y col_description leen
	// los comentarios; devuelven NULL si no hay.
	tables := queryStrings(t, db, `
		SELECT c.relname
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p')
		  AND NOT (c.relname = ANY ($1))
		  AND coalesce(obj_description(c.oid, 'pg_class'), '') = ''
		ORDER BY 1`, notOurs)
	for _, name := range tables {
		t.Errorf("la tabla %s no tiene COMMENT ON TABLE", name)
	}

	// attnum > 0 descarta las columnas de sistema (ctid, xmin…); attisdropped, las columnas borradas.
	columns := queryStrings(t, db, `
		SELECT c.relname || '.' || a.attname
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p')
		  AND a.attnum > 0 AND NOT a.attisdropped
		  AND NOT (c.relname = ANY ($1))
		  AND coalesce(col_description(c.oid, a.attnum), '') = ''
		ORDER BY 1`, notOurs)
	for _, name := range columns {
		t.Errorf("la columna %s no tiene COMMENT ON COLUMN", name)
	}
}

// TestEveryBusinessTableHasForcedRowLevelSecurity comprueba ADR-0011: toda tabla que no esté en
// globalTables tiene RLS activado, forzado y al menos una política.
func TestEveryBusinessTableHasForcedRowLevelSecurity(t *testing.T) {
	db := storetest.New(t)

	type tableRLS struct {
		Name     string
		Enabled  bool
		Forced   bool
		Policies int
	}
	rows, err := db.Admin.Query(t.Context(), `
		SELECT c.relname, c.relrowsecurity, c.relforcerowsecurity,
		       (SELECT count(*)::int FROM pg_policy p WHERE p.polrelid = c.oid)
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p')
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	// RowToStructByPos llena el struct con las columnas en orden: la primera en Name, etc.
	tables, err := pgx.CollectRows(rows, pgx.RowToStructByPos[tableRLS])
	if err != nil {
		t.Fatal(err)
	}

	checked := 0
	for _, tb := range tables {
		if slices.Contains(globalTables, tb.Name) {
			continue
		}
		checked++
		if !tb.Enabled || !tb.Forced || tb.Policies == 0 {
			t.Errorf("%s: RLS activado=%v, forzado=%v, políticas=%d; se esperaba activado, forzado y al menos una",
				tb.Name, tb.Enabled, tb.Forced, tb.Policies)
		}
	}
	// Si un cambio en la consulta dejara de encontrar tablas, la prueba pasaría sin revisar nada.
	if checked == 0 {
		t.Fatal("no se revisó ninguna tabla de negocio")
	}
}

// TestForeignKeysIncludeCompanyID comprueba ADR-0023 §1: una llave foránea entre dos tablas que
// tienen company_id incluye company_id en los dos lados. Así una fila nunca apunta a otra empresa.
func TestForeignKeysIncludeCompanyID(t *testing.T) {
	db := storetest.New(t)

	// conkey y confkey son los números de columna de cada lado de la llave, en orden: la primera
	// columna de la hija apunta a la primera del padre, y así. La llave cumple si company_id está en
	// los dos lados Y en la misma posición (company_id → company_id). array_position da la posición
	// de la columna en la lista, o NULL si no está.
	bad := queryStrings(t, db, `
		WITH company_col AS (
			SELECT attrelid, attnum FROM pg_attribute WHERE attname = 'company_id' AND NOT attisdropped
		)
		SELECT con.conname || ' (' || child.relname || ' -> ' || parent.relname || ')'
		FROM pg_constraint con
		JOIN pg_class child ON child.oid = con.conrelid
		JOIN pg_class parent ON parent.oid = con.confrelid
		JOIN pg_namespace n ON n.oid = child.relnamespace
		JOIN company_col cc ON cc.attrelid = con.conrelid
		JOIN company_col pc ON pc.attrelid = con.confrelid
		WHERE con.contype = 'f' AND n.nspname = 'public'
		  AND (
		    array_position(con.conkey, cc.attnum) IS NULL  -- la hija no usa su company_id
		    OR array_position(con.conkey, cc.attnum) IS DISTINCT FROM array_position(con.confkey, pc.attnum)
		  )
		ORDER BY 1`)
	for _, name := range bad {
		t.Errorf("la llave foránea %s no une company_id con company_id", name)
	}
}

// TestAppRoleHasOnlyTheExpectedPrivileges comprueba que umami_app no es superusuario, no se salta RLS,
// no es dueño de ninguna tabla y no puede borrar en ninguna.
func TestAppRoleHasOnlyTheExpectedPrivileges(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()

	var super, bypass bool
	err := db.Admin.QueryRow(ctx, "SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = 'umami_app'").Scan(&super, &bypass)
	if err != nil {
		t.Fatal(err)
	}
	if super || bypass {
		t.Errorf("umami_app: superusuario=%v, se salta RLS=%v; se esperaba ninguno", super, bypass)
	}

	owned := queryStrings(t, db, `
		SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND pg_get_userbyid(c.relowner) <> 'umami_owner' AND c.relkind IN ('r', 'p')
		ORDER BY 1`)
	for _, name := range owned {
		t.Errorf("la tabla %s no es de umami_owner", name)
	}

	// has_table_privilege responde si el rol tiene ese permiso sobre la tabla.
	deletable := queryStrings(t, db, `
		SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p')
		  AND (has_table_privilege('umami_app', c.oid, 'DELETE') OR has_table_privilege('umami_app', c.oid, 'TRUNCATE'))
		ORDER BY 1`)
	for _, name := range deletable {
		t.Errorf("umami_app puede borrar en %s; nada se borra (se archiva)", name)
	}

	// Los impuestos copiados en una venta no cambian (migración 00016): la API solo los escribe una vez.
	var canUpdate bool
	if err := db.Admin.QueryRow(ctx, "SELECT has_table_privilege('umami_app', 'order_item_taxes', 'UPDATE')").Scan(&canUpdate); err != nil {
		t.Fatal(err)
	}
	if canUpdate {
		t.Error("umami_app puede modificar los impuestos de una venta (order_item_taxes)")
	}
}

// TestMigrationsGoDownAndUpAgain comprueba que cada migración se puede revertir y volver a aplicar:
// sube todas, las baja una por una hasta la versión 0 y las vuelve a subir.
func TestMigrationsGoDownAndUpAgain(t *testing.T) {
	db := storetest.NewEmpty(t)
	ctx := t.Context()

	m, err := store.NewMigrator(db.OwnerURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := m.Close(); err != nil {
			t.Error(err)
		}
	}()

	total, err := m.Up(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total == 0 {
		t.Fatal("no se aplicó ninguna migración")
	}
	for i := range total { // range sobre un entero (Go 1.22+): i va de 0 a total-1.
		if err := m.Down(ctx); err != nil {
			t.Fatalf("bajar la migración %d de %d: %v", i+1, total, err)
		}
	}
	states, err := m.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range states {
		if st.Applied {
			t.Errorf("después de bajar todo, %s sigue aplicada", st.File)
		}
	}
	again, err := m.Up(ctx)
	if err != nil {
		t.Fatalf("volver a subir: %v", err)
	}
	if again != total {
		t.Errorf("al volver a subir se aplicaron %d migraciones, se esperaban %d", again, total)
	}
}

// TestBootstrapCanRunTwice comprueba que roles.sql se puede correr otra vez sin error (idempotente):
// se corre en cada arranque de desarrollo y en cada prueba.
func TestBootstrapCanRunTwice(t *testing.T) {
	db := storetest.NewEmpty(t) // Ya corrió Bootstrap una vez.
	if err := store.Bootstrap(t.Context(), db.AdminURL); err != nil {
		t.Fatalf("la segunda vez falló: %v", err)
	}
}

// TestBootstrapRunsConcurrentlyOnDifferentDatabases simula lo que pasa cuando las pruebas de varios
// paquetes de Go preparan su base al mismo tiempo: Bootstrap corre a la vez en bases distintas, donde
// el candado de roles.sql no las ordena (es de cada base). Ninguna debe fallar.
func TestBootstrapRunsConcurrentlyOnDifferentDatabases(t *testing.T) {
	const n = 4
	dbs := make([]*storetest.DB, n)
	for i := range n {
		dbs[i] = storetest.NewEmpty(t)
	}

	// Una goroutine por base. errs es un canal con espacio para n errores: cada goroutine deja el
	// suyo (o nil) sin esperar a que alguien lo lea.
	errs := make(chan error, n)
	for _, db := range dbs {
		go func() {
			errs <- store.Bootstrap(t.Context(), db.AdminURL)
		}()
	}
	// Leemos los n resultados: esto también espera a que terminen todas las goroutines.
	for range n {
		if err := <-errs; err != nil {
			t.Errorf("Bootstrap en paralelo falló: %v", err)
		}
	}
}
