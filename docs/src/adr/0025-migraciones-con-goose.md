# ADR-0025: Migraciones con goose

- **Estado:** Aceptado — cierre del sprint 1.1 (2026-11-30)
- **Fecha:** 2026-11-29

## Contexto

El ADR-0003 dejó para la sesión 1.1.1 la herramienta que aplica las migraciones versionadas de
`backend/internal/store/migrations/`. Lo que necesitamos:

- Migraciones en **SQL puro** (el esquema se revisa como SQL; nada de definir tablas en Go).
- Que **sqlc** lea los mismos archivos para conocer el esquema (ADR-0003).
- Que las migraciones viajen **dentro del binario** (`embed`) y se puedan correr desde un comando propio
  (`backend/cmd/migrate`) como el rol dueño `umami_owner` (ADR-0011).
- Pocas dependencias: «librería estándar primero; cada dependencia nueva necesita un ADR» (`CLAUDE.md`).
- Bajar una migración en desarrollo y en las pruebas (`up` → `down` → `up`).

Versiones consultadas el 2026-11-29 en `proxy.golang.org` y en las páginas de versiones de GitHub:

| Herramienta | Última versión | Fecha |
|---|---|---|
| goose (`github.com/pressly/goose/v3`) | v3.30.2 | 2026-11-25 |
| tern (`github.com/jackc/tern/v2`) | v2.4.3 | 2026-08-23 |
| golang-migrate (`github.com/golang-migrate/migrate/v4`) | v4.20.1 | 2026-09-09 |
| pgx (`github.com/jackc/pgx/v5`) | v5.13.0 | 2026-11-11 |
| sqlc | v1.31.1 | 2026-04-22 |

**Medición de dependencias** (módulo de prueba con Go 1.27.4 que solo importa la librería y pgx, después de
`go mod tidy`). El `go.mod` de goose declara controladores de ClickHouse, MSSQL, MySQL, SQLite, YDB y el cliente de
Docker, pero Go solo agrega lo que usan los paquetes importados (poda del grafo de módulos):

| Herramienta | Módulos en `go.mod` | Líneas de `go.sum` | Paquetes de terceros compilados |
|---|---|---|---|
| goose | 9 | 49 | pgx, `mfridman/interpolate`, `go.uber.org/multierr`, `golang.org/x/sync`, `golang.org/x/text` |
| tern | 15 | 57 | pgx, `Masterminds/sprig` y sus dependencias (`mergo`, `semver`, `goutils`, `xstrings`, `copystructure`, `cast`, `decimal`), `google/uuid`, `golang.org/x/crypto` |

## Decisión

Las migraciones se escriben en SQL con el formato de **goose v3.30.2**: un archivo `NNNNN_tema.sql` por migración, con
`-- +goose Up` y `-- +goose Down`. Se aplican con la API de goose desde `backend/cmd/migrate` (`up`, `down`, `status`),
leyendo los archivos con `embed`, por medio del controlador `database/sql` de pgx (`pgx/v5/stdlib`). sqlc lee la misma
carpeta como esquema (`engine: postgresql`, que reconoce el formato de goose).

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **goose (elegida)** | Un archivo por migración con subida y bajada; API de Go con `embed`; sqlc lo entiende; la más usada junto a sqlc; pocas dependencias reales (medición de arriba) | Corre sobre `database/sql`, no sobre `pgxpool` (se abre una conexión aparte solo para migrar) |
| tern | Del autor de pgx, trabaja directo con `pgx.Conn`; sqlc lo entiende | Trae plantillas (sprig) que no necesitamos y que agregan siete módulos; menos usada |
| golang-migrate | Muy conocida | Dos archivos por migración (`.up.sql` y `.down.sql`); cada base de datos es un módulo aparte; manejo de «versión sucia» más incómodo |
| Atlas | Esquema declarativo, detecta diferencias | Herramienta grande con licencia mixta; otra forma de pensar el esquema; más de lo que hace falta |
| Escribirla nosotros | Cero dependencias | Hay que resolver bloqueos, orden, versiones y transacciones; no vale la pena |

## Consecuencias

- **Positivas:** el esquema vive en SQL que se revisa en el diff; las mismas migraciones alimentan a sqlc, a las
  pruebas y a producción; el binario de la API no depende de archivos sueltos.
- **Negativas / costos:** una dependencia más (goose y tres módulos chicos); goose guarda su tabla de versiones
  (`goose_db_version`), que no es de negocio y no lleva RLS (se documenta en el modelo de datos). Una migración que no
  puede correr dentro de una transacción (por ejemplo, `CREATE INDEX CONCURRENTLY`) necesita la marca
  `-- +goose NO TRANSACTION`.
- **Qué tendríamos que hacer para revertirla:** los archivos son SQL normal; pasar a tern o a golang-migrate es
  cambiar los marcadores de cada archivo y la tabla de versiones.
