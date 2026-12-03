// El espejo del esquema: cómo está la base de verdad después de aplicar TODAS las migraciones.
//
// Las migraciones dicen cómo se llegó; este espejo dice dónde se está. Una tabla creada en una migración y alterada
// en otras dos se ve aquí de una vez, con sus columnas finales, sus restricciones, sus políticas de RLS, sus permisos
// y sus comentarios; las funciones, con su código.
//
// Cómo funciona: la prueba crea una base desechable, aplica las migraciones y lee el catálogo de PostgreSQL
// (pg_class, pg_attribute, pg_constraint, pg_policies, pg_proc…). Con eso escribe dos espejos de la misma fuente:
//   - schema/schema.sql: el SQL completo, para ver en el diff de cada commit qué cambió en la base;
//   - la sección «El esquema actual» de docs/src/desarrollo/entorno/base-de-datos.md, para leerlo en mdBook.
//
// Sin -update, compara lo generado con lo que está en git y falla si no coincide: así una migración nueva no se puede
// subir sin su espejo (el CI corre esta prueba).
//
// Por qué leer el catálogo y no usar pg_dump: pg_dump tendría que ser de la misma versión que el servidor (19) en cada
// computadora y en el CI; el catálogo se lee con la conexión que ya tienen las pruebas, sin dependencias nuevas, y el
// resultado se ordena siempre igual (COLLATE "C").
package store_test

import (
	"flag"          // -update: reescribir los espejos.
	"fmt"           // Armar el texto.
	"os"            // Leer y escribir los archivos.
	"path/filepath" // Nombres de las migraciones.
	"slices"        // Ordenar los nombres de las migraciones.
	"strings"       // strings.Builder y reemplazos.
	"testing"

	"github.com/jackc/pgx/v5" // pgx.CollectRows y RowToStructByPos.

	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// update se activa con `go test ./backend/internal/store -run TestSchemaSnapshot -update`.
var update = flag.Bool("update", false, "reescribe schema/schema.sql y la sección «El esquema actual» de base-de-datos.md")

// Dónde viven los espejos, relativo a este paquete (go test corre cada paquete en su carpeta).
const (
	schemaFile = "schema/schema.sql"
	docFile    = "../../../docs/src/desarrollo/entorno/base-de-datos.md"
	// La sección generada va entre estas dos marcas; lo demás del documento se escribe a mano.
	docStart = "<!-- esquema-actual:inicio · lo escribe TestSchemaSnapshot; no se edita a mano -->"
	docEnd   = "<!-- esquema-actual:fin -->"
)

// ourSchemas filtra los esquemas del sistema; queda lo que crean nuestras migraciones (public y auth). La tabla de
// goose (goose_db_version y su secuencia) es de la herramienta, no del modelo, y no entra.
const ourSchemas = `n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast') AND n.nspname NOT LIKE 'pg_temp%'
	AND n.nspname NOT LIKE 'pg_toast_temp%'`

// Una fila de cada consulta al catálogo. Los campos van en el mismo orden que las columnas del SELECT, porque
// pgx.RowToStructByPos los llena por posición.
type (
	schemaRow struct{ Name, Owner, Comment string }
	tableRow  struct {
		OID                 uint32
		Schema, Name, Owner string
		RLS, ForceRLS       bool
		Comment             string
	}
	columnRow struct {
		Name, Type                  string
		NotNull                     bool
		Default, Generated, Comment string
	}
	constraintRow struct{ Name, Def string }
	indexRow      struct{ Name, Def string }
	policyRow     struct {
		Name, Permissive string
		Roles            []string
		Command          string
		Using, Check     string
	}
	grantRow       struct{ Role, Privileges string }
	columnGrantRow struct{ Role, Privilege, Columns string }
	functionRow    struct {
		Schema, Name, Args, Result, Kind string
		SecurityDefiner                  bool
		Config, Language, Comment, Def   string
		Execute                          string
	}
	viewRow      struct{ Schema, Name, Kind, Def, Comment string }
	triggerRow   struct{ Table, Name, Def string }
	typeRow      struct{ Schema, Name, Kind, Def string }
	sequenceRow  struct{ Schema, Name string }
	extensionRow struct{ Name, Version, Schema string }
)

// rowsOf corre una consulta con el administrador (ve todo, sin RLS) y convierte cada fila en un T.
func rowsOf[T any](t *testing.T, db *storetest.DB, sql string, args ...any) []T {
	t.Helper()
	rows, err := db.Admin.Query(t.Context(), sql, args...)
	if err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	if err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	return out
}

// dbCatalog es todo lo que la prueba lee de la base.
type dbCatalog struct {
	lastMigration string
	schemas       []schemaRow
	extensions    []extensionRow
	tables        []tableRow
	columns       map[uint32][]columnRow
	constraints   map[uint32][]constraintRow
	indexes       map[uint32][]indexRow
	policies      map[uint32][]policyRow
	grants        map[uint32][]grantRow
	columnGrants  map[uint32][]columnGrantRow
	functions     []functionRow
	views         []viewRow
	triggers      []triggerRow
	types         []typeRow
	sequences     []sequenceRow
}

// readCatalog lee el catálogo de PostgreSQL de la base de la prueba.
func readCatalog(t *testing.T, db *storetest.DB) dbCatalog {
	t.Helper()
	c := dbCatalog{columns: map[uint32][]columnRow{}, constraints: map[uint32][]constraintRow{}, indexes: map[uint32][]indexRow{},
		policies: map[uint32][]policyRow{}, grants: map[uint32][]grantRow{}, columnGrants: map[uint32][]columnGrantRow{}}

	// La última migración: el archivo de migrations/ con el número que goose registró.
	var version int64
	if err := db.Admin.QueryRow(t.Context(), `SELECT max(version_id) FROM goose_db_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(fmt.Sprintf("migrations/%05d_*.sql", version))
	if err != nil || len(files) != 1 {
		t.Fatalf("no encontré la migración %05d: %v %v", version, files, err)
	}
	c.lastMigration = filepath.Base(files[0])

	c.schemas = rowsOf[schemaRow](t, db, `
		SELECT n.nspname::text, pg_get_userbyid(n.nspowner)::text, coalesce(obj_description(n.oid, 'pg_namespace'), '')
		FROM pg_namespace n WHERE `+ourSchemas+` ORDER BY n.nspname COLLATE "C"`)
	c.extensions = rowsOf[extensionRow](t, db, `
		SELECT e.extname::text, e.extversion, n.nspname::text
		FROM pg_extension e JOIN pg_namespace n ON n.oid = e.extnamespace ORDER BY e.extname COLLATE "C"`)
	// relkind: r = tabla, p = tabla particionada.
	c.tables = rowsOf[tableRow](t, db, `
		SELECT c.oid, n.nspname::text, c.relname::text, pg_get_userbyid(c.relowner)::text,
		       c.relrowsecurity, c.relforcerowsecurity, coalesce(obj_description(c.oid, 'pg_class'), '')
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE `+ourSchemas+` AND c.relkind IN ('r', 'p') AND c.relname <> 'goose_db_version'
		ORDER BY n.nspname COLLATE "C", c.relname COLLATE "C"`)
	for _, tb := range c.tables {
		// attnum > 0 descarta las columnas de sistema; attisdropped, las borradas. El orden es el de la tabla real:
		// una columna agregada con ALTER TABLE queda al final.
		c.columns[tb.OID] = rowsOf[columnRow](t, db, `
			SELECT a.attname::text, format_type(a.atttypid, a.atttypmod), a.attnotnull,
			       coalesce(pg_get_expr(d.adbin, d.adrelid), ''), a.attgenerated::text,
			       coalesce(col_description(a.attrelid, a.attnum), '')
			FROM pg_attribute a LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
			WHERE a.attrelid = $1 AND a.attnum > 0 AND NOT a.attisdropped ORDER BY a.attnum`, tb.OID)
		// contype 'n' son los NOT NULL, que ya salen en cada columna.
		c.constraints[tb.OID] = rowsOf[constraintRow](t, db, `
			SELECT conname::text, pg_get_constraintdef(oid) FROM pg_constraint
			WHERE conrelid = $1 AND contype <> 'n' ORDER BY conname COLLATE "C"`, tb.OID)
		// Los índices que no son de una restricción (los de UNIQUE y PRIMARY KEY ya salen arriba).
		c.indexes[tb.OID] = rowsOf[indexRow](t, db, `
			SELECT ic.relname::text, pg_get_indexdef(i.indexrelid)
			FROM pg_index i JOIN pg_class ic ON ic.oid = i.indexrelid
			WHERE i.indrelid = $1 AND NOT EXISTS (SELECT 1 FROM pg_constraint k WHERE k.conindid = i.indexrelid)
			ORDER BY ic.relname COLLATE "C"`, tb.OID)
		c.policies[tb.OID] = rowsOf[policyRow](t, db, `
			SELECT policyname::text, permissive, roles::text[], cmd, coalesce(qual, ''), coalesce(with_check, '')
			FROM pg_policies WHERE schemaname = $1 AND tablename = $2 ORDER BY policyname COLLATE "C"`, tb.Schema, tb.Name)
		// aclexplode abre la lista de permisos de la tabla; el dueño se omite (tiene todos). grantee 0 es PUBLIC.
		c.grants[tb.OID] = rowsOf[grantRow](t, db, `
			SELECT coalesce(r.rolname::text, 'PUBLIC') AS role, string_agg(x.privilege_type, ', ' ORDER BY x.privilege_type COLLATE "C")
			FROM pg_class c, aclexplode(c.relacl) x LEFT JOIN pg_roles r ON r.oid = x.grantee
			WHERE c.oid = $1 AND x.grantee <> c.relowner GROUP BY 1 ORDER BY coalesce(r.rolname::text, 'PUBLIC') COLLATE "C"`, tb.OID)
		c.columnGrants[tb.OID] = rowsOf[columnGrantRow](t, db, `
			SELECT coalesce(r.rolname::text, 'PUBLIC') AS role, x.privilege_type,
			       string_agg(a.attname::text, ', ' ORDER BY a.attnum)
			FROM pg_attribute a, aclexplode(a.attacl) x LEFT JOIN pg_roles r ON r.oid = x.grantee
			WHERE a.attrelid = $1 AND a.attacl IS NOT NULL GROUP BY 1, 2
			ORDER BY coalesce(r.rolname::text, 'PUBLIC') COLLATE "C", x.privilege_type COLLATE "C"`, tb.OID)
	}
	// prokind: f función, p procedimiento, a agregado, w de ventana. Las que trae una extensión no son nuestras.
	c.functions = rowsOf[functionRow](t, db, `
		SELECT n.nspname::text, p.proname::text, pg_get_function_identity_arguments(p.oid),
		       coalesce(pg_get_function_result(p.oid), ''), p.prokind::text, p.prosecdef,
		       coalesce(array_to_string(p.proconfig, ', '), ''), l.lanname::text,
		       coalesce(obj_description(p.oid, 'pg_proc'), ''),
		       CASE WHEN p.prokind = 'a' THEN '' ELSE pg_get_functiondef(p.oid) END,
		       coalesce((SELECT string_agg(coalesce(r.rolname::text, 'PUBLIC'), ', ' ORDER BY coalesce(r.rolname::text, 'PUBLIC') COLLATE "C")
		                 FROM aclexplode(coalesce(p.proacl, acldefault('f', p.proowner))) x
		                 LEFT JOIN pg_roles r ON r.oid = x.grantee
		                 WHERE x.privilege_type = 'EXECUTE' AND x.grantee <> p.proowner), '')
		FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace JOIN pg_language l ON l.oid = p.prolang
		WHERE `+ourSchemas+`
		  AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid = 'pg_proc'::regclass AND d.objid = p.oid AND d.deptype = 'e')
		ORDER BY n.nspname COLLATE "C", p.proname COLLATE "C", pg_get_function_identity_arguments(p.oid) COLLATE "C"`)
	c.views = rowsOf[viewRow](t, db, `
		SELECT n.nspname::text, c.relname::text, c.relkind::text, pg_get_viewdef(c.oid, true),
		       coalesce(obj_description(c.oid, 'pg_class'), '')
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE `+ourSchemas+` AND c.relkind IN ('v', 'm') ORDER BY n.nspname COLLATE "C", c.relname COLLATE "C"`)
	c.triggers = rowsOf[triggerRow](t, db, `
		SELECT n.nspname || '.' || c.relname, tg.tgname::text, pg_get_triggerdef(tg.oid)
		FROM pg_trigger tg JOIN pg_class c ON c.oid = tg.tgrelid JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE `+ourSchemas+` AND NOT tg.tgisinternal ORDER BY (n.nspname || '.' || c.relname) COLLATE "C", tg.tgname COLLATE "C"`)
	// Tipos propios: e = enumerado, d = dominio.
	c.types = rowsOf[typeRow](t, db, `
		SELECT n.nspname::text, t.typname::text, t.typtype::text,
		       CASE t.typtype
		         WHEN 'e' THEN (SELECT string_agg(quote_literal(e.enumlabel), ', ' ORDER BY e.enumsortorder) FROM pg_enum e WHERE e.enumtypid = t.oid)
		         ELSE format_type(t.typbasetype, t.typtypmod) END
		FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
		WHERE `+ourSchemas+` AND t.typtype IN ('e', 'd') ORDER BY n.nspname COLLATE "C", t.typname COLLATE "C"`)
	c.sequences = rowsOf[sequenceRow](t, db, `
		SELECT n.nspname::text, c.relname::text FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE `+ourSchemas+` AND c.relkind = 'S' AND c.relname NOT LIKE 'goose_db_version%' ORDER BY n.nspname COLLATE "C", c.relname COLLATE "C"`)
	return c
}

// sqlString pone un texto entre comillas simples de SQL.
func sqlString(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// renderSQL escribe el espejo en SQL.
func renderSQL(c dbCatalog) string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	w("-- Espejo del esquema de la base de Umami después de aplicar todas las migraciones.\n")
	w("-- GENERADO por TestSchemaSnapshot (backend/internal/store/schema_snapshot_test.go). No se edita a mano:\n")
	w("--   go test ./backend/internal/store -run TestSchemaSnapshot -update\n")
	w("-- Es para leer y comparar; la base se crea con las migraciones (cmd/migrate), no con este archivo.\n")
	w("-- Última migración: %s\n", c.lastMigration)

	w("\n-- ==================================================================================================\n-- Esquemas\n")
	for _, s := range c.schemas {
		w("\nCREATE SCHEMA %s AUTHORIZATION %s;\n", s.Name, s.Owner)
		if s.Comment != "" {
			w("COMMENT ON SCHEMA %s IS %s;\n", s.Name, sqlString(s.Comment))
		}
	}
	w("\n-- Extensiones:")
	for _, e := range c.extensions {
		w(" %s %s (%s);", e.Name, e.Version, e.Schema)
	}
	w("\n")

	w("\n-- ==================================================================================================\n-- Tablas\n")
	for _, tb := range c.tables {
		full := tb.Schema + "." + tb.Name
		w("\n-- %s\nCREATE TABLE %s (\n", full, full)
		cols := c.columns[tb.OID]
		for i, col := range cols {
			line := "    " + col.Name + " " + col.Type
			switch {
			case col.Generated == "s":
				line += " GENERATED ALWAYS AS (" + col.Default + ") STORED"
			case col.Default != "":
				line += " DEFAULT " + col.Default
			}
			if col.NotNull {
				line += " NOT NULL"
			}
			if i < len(cols)-1 {
				line += ","
			}
			w("%s\n", line)
		}
		w(");\nALTER TABLE %s OWNER TO %s;\n", full, tb.Owner)
		for _, k := range c.constraints[tb.OID] {
			w("ALTER TABLE %s ADD CONSTRAINT %s %s;\n", full, k.Name, k.Def)
		}
		for _, ix := range c.indexes[tb.OID] {
			w("%s;\n", ix.Def)
		}
		if tb.RLS {
			w("ALTER TABLE %s ENABLE ROW LEVEL SECURITY;\n", full)
		}
		if tb.ForceRLS {
			w("ALTER TABLE %s FORCE ROW LEVEL SECURITY;\n", full)
		}
		for _, p := range c.policies[tb.OID] {
			w("CREATE POLICY %s ON %s AS %s FOR %s TO %s", p.Name, full, p.Permissive, p.Command, strings.Join(p.Roles, ", "))
			if p.Using != "" {
				w(" USING (%s)", p.Using)
			}
			if p.Check != "" {
				w(" WITH CHECK (%s)", p.Check)
			}
			w(";\n")
		}
		for _, g := range c.grants[tb.OID] {
			w("GRANT %s ON %s TO %s;\n", g.Privileges, full, g.Role)
		}
		for _, g := range c.columnGrants[tb.OID] {
			w("GRANT %s (%s) ON %s TO %s;\n", g.Privilege, g.Columns, full, g.Role)
		}
		if tb.Comment != "" {
			w("COMMENT ON TABLE %s IS %s;\n", full, sqlString(tb.Comment))
		}
		for _, col := range cols {
			if col.Comment != "" {
				w("COMMENT ON COLUMN %s.%s IS %s;\n", full, col.Name, sqlString(col.Comment))
			}
		}
	}

	w("\n-- ==================================================================================================\n-- Funciones y procedimientos\n")
	if len(c.functions) == 0 {
		w("-- Ninguno.\n")
	}
	for _, f := range c.functions {
		sig := fmt.Sprintf("%s.%s(%s)", f.Schema, f.Name, f.Args)
		w("\n-- %s\n%s;\n", sig, strings.TrimRight(f.Def, "\n "))
		kind := "FUNCTION"
		if f.Kind == "p" {
			kind = "PROCEDURE"
		}
		if f.Execute != "" {
			w("-- La pueden ejecutar (además de su dueño): %s.\n", f.Execute)
		}
		if f.Comment != "" {
			w("COMMENT ON %s %s IS %s;\n", kind, sig, sqlString(f.Comment))
		}
	}

	w("\n-- ==================================================================================================\n-- Vistas\n")
	if len(c.views) == 0 {
		w("-- Ninguna.\n")
	}
	for _, v := range c.views {
		kind := "VIEW"
		if v.Kind == "m" {
			kind = "MATERIALIZED VIEW"
		}
		w("\nCREATE %s %s.%s AS\n%s\n", kind, v.Schema, v.Name, v.Def)
	}
	w("\n-- ==================================================================================================\n-- Triggers\n")
	if len(c.triggers) == 0 {
		w("-- Ninguno.\n")
	}
	for _, tg := range c.triggers {
		w("%s;\n", tg.Def)
	}
	w("\n-- ==================================================================================================\n-- Tipos propios y secuencias\n")
	if len(c.types) == 0 && len(c.sequences) == 0 {
		w("-- Ninguno.\n")
	}
	for _, ty := range c.types {
		w("-- %s.%s (%s): %s\n", ty.Schema, ty.Name, ty.Kind, ty.Def)
	}
	for _, s := range c.sequences {
		w("-- secuencia %s.%s\n", s.Schema, s.Name)
	}
	return b.String()
}

// cell prepara un texto para una celda de una tabla de Markdown: sin saltos de línea y con | escapado.
func cell(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.ReplaceAll(s, "|", `\|`)
}

// code pone un texto como código en línea (o «—» si está vacío).
func code(s string) string {
	if s == "" {
		return "—"
	}
	return "`" + cell(s) + "`"
}

// renderDoc escribe la sección «El esquema actual» de base-de-datos.md.
func renderDoc(c dbCatalog) string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	count := func(schema string) (tables, functions, procedures int) {
		for _, tb := range c.tables {
			if tb.Schema == schema {
				tables++
			}
		}
		for _, f := range c.functions {
			if f.Schema == schema && f.Kind == "p" {
				procedures++
			} else if f.Schema == schema {
				functions++
			}
		}
		return
	}

	w("%s\n\n## El esquema actual (generado)\n\n", docStart)
	w("Esta sección es el **espejo de la base** después de aplicar todas las migraciones: cómo está cada tabla hoy, aunque\n")
	w("la hayan creado y alterado migraciones distintas. **No se edita a mano**: la escribe la prueba `TestSchemaSnapshot`\n")
	w("con lo que lee del catálogo de PostgreSQL, y el CI falla si una migración no la regeneró. Para regenerarla:\n\n")
	w("```bash\ngo test ./backend/internal/store -run TestSchemaSnapshot -update\n```\n\n")
	w("El SQL completo, con el código de cada función, está en `backend/internal/store/schema/schema.sql`. El **diseño**\n")
	w("(lo que se quiere, también lo que falta) vive en [Modelo de datos](../../conceptos/modelo-de-datos.md).\n\n")
	w("**Última migración aplicada:** `%s`. **Extensiones:**", c.lastMigration)
	for i, e := range c.extensions {
		sep := ","
		if i == len(c.extensions)-1 {
			sep = "."
		}
		w(" `%s` %s%s", e.Name, e.Version, sep)
	}
	w("\n\n### Resumen por esquema\n\n| Esquema | Dueño | Tablas | Funciones | Procedimientos | Para qué |\n|---|---|---|---|---|---|\n")
	for _, s := range c.schemas {
		tables, functions, procedures := count(s.Name)
		w("| `%s` | `%s` | %d | %d | %d | %s |\n", s.Name, s.Owner, tables, functions, procedures, cell(s.Comment))
	}
	views := "ninguna"
	if len(c.views) > 0 {
		views = fmt.Sprint(len(c.views))
	}
	triggers := "ninguno"
	if len(c.triggers) > 0 {
		triggers = fmt.Sprint(len(c.triggers))
	}
	w("\nVistas: %s. Triggers: %s. Tipos propios (enumerados o dominios): %d. Secuencias: %d (los ids son UUIDv7).\n",
		views, triggers, len(c.types), len(c.sequences))

	for _, s := range c.schemas {
		w("\n### Esquema `%s`\n\n", s.Name)
		var tables []tableRow
		for _, tb := range c.tables {
			if tb.Schema == s.Name {
				tables = append(tables, tb)
			}
		}
		if len(tables) == 0 {
			w("Sin tablas.\n")
		} else {
			w("| Tabla | RLS | Qué guarda |\n|---|---|---|\n")
			for _, tb := range tables {
				rls := "no"
				switch {
				case tb.ForceRLS:
					rls = "forzado"
				case tb.RLS:
					rls = "activo"
				}
				w("| `%s` | %s | %s |\n", tb.Name, rls, cell(tb.Comment))
			}
		}
		for _, tb := range tables {
			w("\n#### `%s.%s`\n\n%s\n\n", tb.Schema, tb.Name, tb.Comment)
			w("| Columna | Tipo | Nula | Por omisión | Qué guarda |\n|---|---|---|---|---|\n")
			for _, col := range c.columns[tb.OID] {
				null := "sí"
				if col.NotNull {
					null = "no"
				}
				def := code(col.Default)
				if col.Generated == "s" {
					def = "generada: " + code(col.Default)
				}
				w("| `%s` | `%s` | %s | %s | %s |\n", col.Name, col.Type, null, def, cell(col.Comment))
			}
			if ks := c.constraints[tb.OID]; len(ks) > 0 {
				w("\n**Restricciones:**\n\n")
				for _, k := range ks {
					w("- `%s`: %s\n", k.Name, code(k.Def))
				}
			}
			if ixs := c.indexes[tb.OID]; len(ixs) > 0 {
				w("\n**Índices:**\n\n")
				for _, ix := range ixs {
					w("- %s\n", code(ix.Def))
				}
			}
			if ps := c.policies[tb.OID]; len(ps) > 0 {
				w("\n**Políticas de RLS:**\n\n")
				for _, p := range ps {
					w("- `%s` (%s, %s, para %s)", p.Name, strings.ToLower(p.Permissive), p.Command, strings.Join(p.Roles, ", "))
					if p.Using != "" {
						w(": usa %s", code(p.Using))
					}
					if p.Check != "" {
						w("; al escribir, %s", code(p.Check))
					}
					w("\n")
				}
			}
			gs, cgs := c.grants[tb.OID], c.columnGrants[tb.OID]
			w("\n**Dueño:** `%s`. **Permisos:**", tb.Owner)
			if len(gs) == 0 && len(cgs) == 0 {
				w(" ninguno además del dueño.")
			}
			for _, g := range gs {
				w(" `%s`: %s.", g.Role, g.Privileges)
			}
			for _, g := range cgs {
				w(" `%s`: %s solo en (%s).", g.Role, g.Privilege, g.Columns)
			}
			w("\n")
		}
		var fns []functionRow
		for _, f := range c.functions {
			if f.Schema == s.Name {
				fns = append(fns, f)
			}
		}
		if len(fns) > 0 {
			w("\n**Funciones y procedimientos de `%s`:**\n\n", s.Name)
			w("| Nombre | Recibe | Devuelve | Seguridad | La pueden llamar | Qué hace |\n|---|---|---|---|---|---|\n")
			for _, f := range fns {
				sec := "invoker"
				if f.SecurityDefiner {
					sec = "definer"
				}
				if f.Config != "" {
					sec += ", " + code(f.Config)
				}
				if f.Kind == "p" {
					sec = "procedimiento, " + sec
				}
				exec := code(f.Execute)
				w("| `%s` | %s | %s | %s | %s | %s |\n", f.Name, code(f.Args), code(f.Result), sec, exec, cell(f.Comment))
			}
		}
	}

	w("\n### Vistas, triggers, tipos y secuencias\n\n")
	if len(c.views)+len(c.triggers)+len(c.types)+len(c.sequences) == 0 {
		w("No hay ninguno: la lógica vive en Go (ADR-0004) y los ids son UUIDv7 (ADR-0013).\n")
	}
	for _, v := range c.views {
		w("- Vista `%s.%s`: %s\n", v.Schema, v.Name, cell(v.Comment))
	}
	for _, tg := range c.triggers {
		w("- Trigger `%s` en `%s`: %s\n", tg.Name, tg.Table, code(tg.Def))
	}
	for _, ty := range c.types {
		w("- Tipo `%s.%s` (%s): %s\n", ty.Schema, ty.Name, ty.Kind, code(ty.Def))
	}
	for _, s := range c.sequences {
		w("- Secuencia `%s.%s`\n", s.Schema, s.Name)
	}
	w("\n%s", docEnd)
	return b.String()
}

// TestSchemaSnapshot comprueba que el espejo del esquema (schema/schema.sql y la sección «El esquema actual» de
// base-de-datos.md) es igual a la base que dejan las migraciones. Con -update los reescribe.
func TestSchemaSnapshot(t *testing.T) {
	c := readCatalog(t, storetest.New(t))
	sql, doc := renderSQL(c), renderDoc(c)

	page, err := os.ReadFile(docFile)
	if err != nil {
		t.Fatal(err)
	}
	start, end := strings.Index(string(page), docStart), strings.Index(string(page), docEnd)
	if start < 0 || end < start {
		t.Fatalf("%s no tiene las marcas de la sección generada (%q … %q)", docFile, docStart, docEnd)
	}
	current := string(page)[start : end+len(docEnd)]

	if *update {
		if err := os.MkdirAll(filepath.Dir(schemaFile), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(schemaFile, []byte(sql), 0o644); err != nil {
			t.Fatal(err)
		}
		newPage := string(page)[:start] + doc + string(page)[end+len(docEnd):]
		if err := os.WriteFile(docFile, []byte(newPage), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	saved, err := os.ReadFile(schemaFile)
	if err != nil || string(saved) != sql {
		t.Errorf("%s no está al día con las migraciones (%v): corre `go test ./backend/internal/store -run TestSchemaSnapshot -update`", schemaFile, err)
	}
	if current != doc {
		t.Errorf("la sección «El esquema actual» de base-de-datos.md no está al día: corre `go test ./backend/internal/store -run TestSchemaSnapshot -update`")
	}
}

// TestSchemaSnapshotListsEveryMigration comprueba que la última migración del espejo es la última de migrations/:
// si alguien agrega una migración, el espejo tiene que nombrarla.
func TestSchemaSnapshotListsEveryMigration(t *testing.T) {
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	slices.Sort(files)
	saved, err := os.ReadFile(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	if want := "-- Última migración: " + filepath.Base(files[len(files)-1]); !strings.Contains(string(saved), want) {
		t.Errorf("%s no dice %q: regenera el espejo", schemaFile, want)
	}
}
