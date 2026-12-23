# 23 dic 2026 · Contrato del catálogo

**Sesión:** 1.3.1 · **Área:** contratos, dominio, docs

## Qué se hizo

- **Reprogramación de pendientes** al empezar: P-028, P-029 y P-037 (piezas de UI y configuración compartida) salieron
  de la 1.3.1, que solo cambia el contrato, hacia la 1.3.3 y la 1.3.4; P-042 y P-059 se repartieron entre el contrato,
  la 1.3.2 y la 1.3.5.
- **Contrato 0.6.0** (`contracts/openapi.yaml`, de 29 a **58 operaciones**), en tres partes:
  - *Público:* `GET /v1/branches/{branch_id}/menu?date=` (con lo agotado del día, `ETag` y `304`) y
    `POST …/quotes` (cotiza un carrito sin guardar nada; los problemas de todo el carrito en `errors`).
  - *Administración de la empresa* (`/v1/menu/…`): categorías, **producto completo** en un solo `PUT` con validación de
    `catalog.Validate`, `POST /products/validate`, archivar y regresar, perfiles de impuestos (solo lectura) e historial
    de versiones con restaurar.
  - *Por sucursal:* ajustes (qué vende, estación, precio propio), estaciones y agotados (`availability-blocks`).
  - 45 esquemas, 10 parámetros, 3 respuestas, el encabezado `ETag`, ocho códigos de error nuevos y `problems` en
    `Problem`. `MenuProblemCode` repite los 20 códigos de `catalog.Validate`.
- **P-049 cerrado:** `no-unused-components` encendida; las 12 excepciones, con su motivo, en
  `contracts/.redocly.lint-ignore.yaml`.
- **Pruebas del contrato:** `check-consistency.mjs` compara `MenuProblemCode` con las constantes de `validate.go`;
  `check-routes.mjs` exige `all_branches` en lo que es de la empresa y detecta dos casos inválidos nuevos.
- **Go, solo lo que pide el prompt:** permisos `ManageMenu` y `MarkUnavailable` en `identity`; las 29 filas nuevas de
  `routeTable` con `Since: "1.3.2"` y el campo `AllBranches` (sin middleware todavía; una prueba impide que una ruta
  `AllBranches` tenga handler antes de tenerlo).
- **Documentación:** `permisos.md` (permisos y regla de «todas tus sucursales»), `contracts/README.md` (ediciones a la
  vez, el menú, `POST` sin idempotencia), glosario, `modelo-de-datos.md` (formato de `menu_snapshots.data`), CU-022 y
  CU-011, y los prompts de la 1.3.2 a la 1.3.5.
- **Revisión (`/revisar`, sin bloqueantes):** 11 hallazgos, todos corregidos en el contrato y la documentación (formato
  de errores de la cotización, qué revisa y qué no `validateProduct`, piezas que no cambian de dueño, precios propios
  de una regla quitada, agotados repetidos, restaurar la versión actual, `menu_version` nulo y CSRF en la cotización).

## Decisiones

- **La unidad de edición es el producto completo**, no rutas sueltas por opción o regla: `AMBIGUOUS_RULES` y
  `PRODUCT_NOT_OFFERED` solo se pueden revisar con el producto entero.
- **Guardar es publicar:** aplica de inmediato y deja una versión; no hay borrador. Restaurar crea una versión nueva.
- **`ManageMenu` (`ADM`)** se pide en **todas** las sucursales de la persona para lo que es de la empresa, con el mismo
  criterio que el reseteo del PIN. **`MarkUnavailable`** lo tienen `ADM`, `CAJ`, `COC` y `BAR`.
- **Ediciones a la vez:** `ETag` y `If-Match`; si alguien guardó antes, **`412`** `EDIT_CONFLICT` (el código HTTP que
  define el estándar para `If-Match`, no `409`).
- **La versión 1 de la semilla es `format: seed`** y no se restaura; las que crea el editor son `umami.menu/1`.
- **Los agotados y las estaciones no crean versión del menú:** son operación de la sucursal.

## Verificación

- `gofmt -l backend` vacío, `go vet ./backend/...` y `go test ./backend/...` en verde (sin
  `UMAMI_TEST_DATABASE_URL`: se saltan las pruebas de base de datos, que esta sesión no toca).
- `pnpm --filter @umami/contracts lint` (0 avisos, 12 excepciones) y `test` (81 casos de precio, 58 operaciones, 7
  permisos, 20 problemas del menú); `pnpm format:check`; `mdbook build docs`.
- No hubo migración (no cambia el espejo del esquema) ni flujo implementado (no hay escena de datos ficticios; llega
  con la 1.3.2).

## Pendientes

P-076 a P-079 (nuevos); P-049 (cerrado); P-028, P-029, P-037, P-042, P-059 (reprogramados); P-032 (ampliado).
