# 23 dic 2026 · Endpoints del catálogo

**Sesión:** 1.3.2 · **Área:** api, dominio, bd, contratos, docs

## Qué se hizo

La sesión se trabajó en tres tramos con pausa (decisión de Benjamín), con un commit por tramo y una revisión
(`/revisar`) al final.

- **Tramo A, lo que usan todas las rutas y lo público:**
  - Migración `00011`: `idempotency_keys`, `menu_snapshots.format`, la función `open_branch_company` (con su política
    de lectura para `umami_owner` en `branches`) y nombres únicos solo entre lo no archivado.
  - `Idempotency-Key` (`internal/idempotency` y el middleware `idempotent`, activo en las 18 escrituras del menú);
    `check-routes.mjs` comprueba que las rutas que lo piden en Go sean las que lo declaran el contrato.
  - Permiso de empresa: `identity.Access.CanEverywhere` y `requireCompanyPermission` (`ManageMenu` en todas las
    sucursales de la persona; una sesión de PIN recibe `403`).
  - `internal/businessday`: el día de operación de una sucursal.
  - **Agotados en el precio (P-058, adelantado de la 1.4.1):** casos `sold-out` en `examples/pricing/`, la calculadora de
    referencia y `catalog` (`PRODUCT_UNAVAILABLE`, `Menu.SoldOut`, `store.LoadMenuOn`).
  - Rutas: menú público (con `ETag` y `304`), cotización y perfiles de impuestos. El menú público de El Machín responde
    con una mediana de 4.7 ms (límite: 100 ms); hay una prueba y un benchmark.
  - P-075: el comentario en español del esquema `public` va en `bootstrap/roles.sql`.
- **Tramo B, el editor del menú de la empresa:** `catalog.PlanProductSave` (qué crear, actualizar, archivar,
  desactivar y reemplazar al guardar un producto completo), el formato `umami.menu/1` (`catalog/document.go`), el store
  del editor con un solo camino para todo cambio (`menuChange`: candado de la empresa, cambio y versión en una
  transacción; cierra P-059) y las 15 rutas de `/v1/menu` con `ETag`/`If-Match`. La semilla guarda también una versión
  `umami.menu/1`.
- **Tramo C, la sucursal:** ajustes (producto, estación, orden y precio propio), estaciones con reglas para archivar,
  agotados de un solo toque (CU-011) y las 11 rutas; la escena `catalogo` de `cmd/sampledata` (El Machín cargado y
  editado por la API, agotados, menú público y cotización); `Store.CreateVATProfile`, sacada de la semilla.
- **Revisión (`/revisar`, sin bloqueantes):** 2 hallazgos importantes y 5 menores, todos corregidos: un producto con
  muchas reglas pasaba de los 64 KiB (ahora `LargeBody`, 1 MiB) y un guardado normal regresaba un producto archivado.
- **Cifras:** 50 de las 58 operaciones del contrato implementadas, 71 respuestas guardadas que cumplen el contrato,
  35 tablas y 13 paquetes de Go con pruebas.
- **Documentación:** ADR-0013 («Cómo quedó en la sesión 1.3.2»), `arquitectura.md` (diagramas de lo que existe y de la
  idempotencia), `permisos.md` (diagrama de «todas tus sucursales»), `modelo-de-datos.md`, glosario, la guía de datos
  ficticios y `contracts/README.md`.

## Decisiones

- **La API nunca borra llaves de idempotencia** (la prueba de privilegios lo exige): una respuesta 5xx marca la llave
  `failed` y el reintento la vuelve a tomar; borrar las caducadas se suma a P-068.
- **La llave se guarda en una transacción aparte de la acción** (limitación aceptada): si el servidor se cae entre las
  dos, el reintento recibe `409` durante 60 segundos y después la acción vuelve a correr.
- **El alta de personal con PIN sigue sin llave:** la huella de un cuerpo con un PIN de 4 a 6 dígitos se adivina
  probando todos.
- **Nombres únicos solo entre lo no archivado** (índices parciales): archivar y volver a crear con el mismo nombre.
- **Lo agotado y las estaciones no crean versión del menú;** los ajustes de la sucursal, sí.
- **Un guardado normal no saca un producto del archivo;** solo restaurar una versión lo regresa.
- **Un caso de precio del contrato 0.6.0 estaba mal escrito:** lo que la sucursal no vende es `NOT_OFFERED`, no
  `PRODUCT_UNAVAILABLE`.

## Verificación

- `gofmt -l backend` vacío, `go vet ./backend/...` y `scripts/servicios/probar-go.sh` (con `-race` y PostgreSQL real)
  en verde; ninguna base `umami_test_…` quedó en el contenedor.
- `pnpm --filter @umami/contracts lint` (0 avisos) y `test` (92 casos de precio, 71 respuestas, 58 operaciones);
  `pnpm format:check`; `mdbook build docs`; el espejo del esquema pasa sin `-update`.

## Pendientes

P-080 (nuevo); P-046, P-058, P-059 y P-075 (cerrados); P-068 (ampliado); P-076 a P-079 (de la 1.3.1, siguen abiertos).
