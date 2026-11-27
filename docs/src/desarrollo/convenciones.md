# Convenciones

## Nombres

- Código, tablas, columnas, rutas y eventos en inglés según el [glosario](../conceptos/glosario.md).
- Tablas en plural y `snake_case` (`order_items`); columnas en `snake_case`; ids `id uuid` (UUIDv7).
- Importes con sufijo de unidad: `price_cents`, `total_cents` (ADR-0012).
- Fechas en UTC (`timestamptz`); la zona horaria de la sucursal se guarda en la sucursal y se aplica al mostrar.
- Rutas REST en plural y en inglés: `GET /v1/branches/{branchId}/orders`.
- Eventos en tiempo real: `entidad.accion` en pasado (`order_item.sent`, `ticket.ready`).

## Carpetas

- Un dominio de Go = un paquete en `backend/internal/<dominio>/`, con su `doc.go` que explica qué hace.
- Documentación: ver ADR de organización (se escribe si cambia la estructura de `docs/`).
- Casos de uso en `docs/src/casos/<categoría>/cu-NNN-titulo.md`.

## Pruebas

- Pruebas de tabla en Go; nombre que describe el comportamiento; comentario en español.
- Cada regla de precio o impuesto tiene un caso en `contracts/examples/pricing/` que pasan Go y `packages/domain`.
- Cada consulta nueva tiene prueba de separación entre empresas (ADR-0011).

## Documentación

- Bitácora: un archivo por tema y por día (`docs/src/bitacora/AAAA-MM-DD-tema.md`).
- ADR: `docs/src/adr/NNNN-titulo.md` con `/nuevo-adr`.
- Pendientes: `docs/src/pendientes.md`, ids `P-NNN` que no se reutilizan.
