# 29 nov 2026 · Migraciones, sqlc y separación por empresa

**Sesión:** 1.1.1 · **Área:** bd, api, infra, docs

## Qué se hizo

- **ADR-0025 (migraciones con goose), en estado Propuesto.** Se compararon goose, tern, golang-migrate y Atlas con
  versiones consultadas el 2026-11-29, y se midieron las dependencias de goose y tern en un módulo de prueba: goose trae 9
  módulos y tern 15. Quedó pendiente de aceptar (P-053).
- **`backend/internal/store`:** `store.Open` (pool de pgx), `store.InCompany` (transacción que declara la empresa con
  `set_config('app.company_id', $1, true)`; la única vía a las consultas de negocio), `store.Global` (catálogos), `Migrator`
  (goose con `embed` y candado de sesión) y `Bootstrap` (roles). pgx v5.13.0, goose v3.30.2 y sqlc 1.31.1.
- **Comando `backend/cmd/migrate`:** `bootstrap`, `up`, `down` y `status`. `down` se niega con `UMAMI_ENV=production`.
- **Roles (P-014):** `bootstrap/roles.sql` crea `umami_owner` y `umami_app` (sin `BYPASSRLS`, sin contraseñas en el
  repositorio). Sin política por sucursal: la sucursal la filtran las consultas.
- **Migración 00001, `currencies`:** las 183 monedas del catálogo `c_Moneda` del SAT (`catCFDI_V_4_20261120.xls`, de la
  página del Anexo 20), generadas con `scripts/sat/c_moneda.py`; la llave es la clave del SAT.
- **Migración 00002, `companies` y `branches`:** llaves compuestas con `company_id`, `ENABLE` y `FORCE ROW LEVEL SECURITY`,
  política `company_isolation` que falla cerrada sin empresa, `branches.currency` hacia `currencies` y un `COMMENT ON` en
  español en cada tabla y columna.
- **sqlc (P-010):** entiende las migraciones en PostgreSQL 19 (incluido `uuidv7()`); `sqlc diff` corre en el CI.
- **Pruebas (17 de store, 3 de migrate, más las de config):**
  - separación entre empresas, falla cerrada sin empresa, la empresa no queda pegada en la conexión, rollback con error y con
    `panic`;
  - el rol de la API no puede apagar RLS, borrar ni cambiar el esquema; la llave compuesta rechaza al padre de otra empresa;
  - esquema (comentarios, RLS forzado, llaves con `company_id` en la misma posición, privilegios del rol), subir y bajar
    migraciones, `Bootstrap` repetido y en paralelo, catálogo de monedas.
- **CI:** el job de Go levanta PostgreSQL 19 como servicio, falla (no salta) las pruebas de base si falta
  `UMAMI_TEST_DATABASE_URL` y corre `sqlc diff`.
- **Entorno:** `.env.example` con las tres URLs (administrador, dueño y API) y la de pruebas; `levantar.sh` y `levantar.ps1`
  preparan roles y migraciones; `probar-go.sh` y `probar-go.ps1` corren las pruebas contra el PostgreSQL de desarrollo.
- **Documentación:**
  - guías nuevas: `base-de-datos.md` (con la sección de instalación de roles, tablas, funciones y políticas),
    `documentacion.md` (mdBook en local) y el capítulo `aprendizaje/go/01-pgx-transacciones-context.md`;
  - `servicios.md`, `instalacion.md` (sqlc, `mdbook-mermaid` en macOS) y `modelo-de-datos.md`;
  - notas en los ADR-0003, 0011, 0017, 0022 y 0023.
- **Docker:** el contenedor `umami-db-1` queda como el oficial para desarrollo y pruebas; la regla de Docker de `CLAUDE.md`
  ya no manda borrarlo.

## Decisiones

- **La moneda es de la sucursal** y viene del catálogo `c_Moneda` del SAT. Las tablas de catálogos del SAT no llevan el
  prefijo `sat_` y su llave primaria es la clave oficial del SAT, no un UUID ni un entero (ADR-0023 §11 a §13).
- **Cada tabla y columna lleva su `COMMENT ON` en español**, y una prueba falla si falta (ADR-0023 §12).
- **P-044:** los precios por horario y los combos con productos reales quedan para la fase 4.
- **Las pruebas de base de datos usan el PostgreSQL de desarrollo,** con una base desechable por prueba, y no un contenedor
  aparte ni testcontainers.
- **Licencia propietaria** mientras el repositorio sea público (P-045). Tarifa de lluvia con `rain_until`; los pedidos de
  WhatsApp se capturan en `apps/web` (P-033, P-036, P-032 reducido).
- **Puerto 5434** para PostgreSQL (se confirmó que no choca con VOXA, que usa el 5433).
- **Revisión (`/revisar`):** sin bloqueantes. Se corrigieron seis hallazgos; el séptimo (validar `timezone`) quedó en P-050.
  - `InCompany` no hacía `Rollback` ante un `panic` y dejaba la conexión fuera del pool.
  - `migrate down` no estaba protegido en producción.
  - El candado de `roles.sql` no protegía entre bases distintas.
  - La prueba de llaves compuestas no revisaba la posición de las columnas.

## Verificación

- `gofmt -l backend` vacío; `go vet ./backend/...` y `go test -race -count=1 ./backend/...` pasan contra `umami-db-1`, sin
  bases `umami_test_…` huérfanas. `sqlc diff` limpio.
- Las pruebas de esquema y la del `panic` se comprobaron a propósito con una tabla mala y con el código viejo: fallan donde
  deben.
- `pnpm --filter @umami/contracts lint` y `test` en verde, con la regla `info-license` encendida; `pnpm format:check` y
  `mdbook build docs` sin errores.
- **No se probó:** `actionlint` sobre `ci.yml` (el modo automático no lo permitió) ni la primera ejecución del CI (P-051); el
  arranque completo de `levantar.sh` con la API (se probaron sus pasos por separado, dos veces seguidas); los scripts de
  Windows (P-017).
- **Docker:** quedó el contenedor oficial y su volumen (unos 66 MB). La caché de build creció unos 160 MB por construir la
  imagen de la API, y no se borró porque comparte la de otros proyectos (P-054).

## Nota de Benjamín

(Sin nota.)

## Pendientes

Nuevos: P-050 a P-054. Agendado: P-055. Cerrados: P-010, P-014 y P-044. Se reducen o actualizan: P-017 y P-050.
