# 24 dic 2026 · El editor de menú en `apps/web`

**Sesión:** 1.3.5 · **Área:** web, ui, paquetes, dominio, api, bd, contratos, docs

## Qué se hizo

- **Antes de la pantalla (P-080 y P-083):** los nombres y la descripción del menú se guardan limpios (`internal/text`),
  dos piezas pueden intercambiar nombres en un guardado y el contrato pasó a 0.6.2. En `@umami/domain`, la tabla de
  precios y el resumen de cambios; en `@umami/ui`, `Select`, `Switch`, `TextArea`, `MoneyField` y `ConfirmDialog`.
- **Menú y editor:** secciones y su orden, productos con foto por dirección, presentaciones, grupos de opciones,
  «copiar grupo de otro producto», la tabla de precios con «Crear filas faltantes», los problemas del servidor junto a
  cada pieza, guardar con confirmación y la vista previa del cliente.
- **Sucursal e historial:** si se vende, estación, precios propios y «Agotar por hoy»; la pantalla de estaciones; el
  historial de versiones con «Restaurar».
- **Design System «Umami UI»** republicado en claude.ai sobre el mismo artifact (P-085).
- **Revisión:** se corrigió todo lo encontrado salvo un punto (P-088). Lo de más peso: el CI fallaba según la hora del
  día, una actualización de fondo borraba lo escrito en el editor, reintentar podía repetir una escritura, cambiar el
  tipo de estación dejaba un ajuste inválido y mover un grupo partía la tabla de precios.
- **Prueba de Benjamín:** probó el editor en el navegador, cambió un precio y funcionó (tres versiones nuevas del menú
  en la base de desarrollo).

## Decisiones

- [ADR-0028](../adr/0028-editor-de-menu-y-tabla-de-precios.md): un documento, la tabla de precios sobre las reglas y la
  revisión del servidor; un reintento repite su `Idempotency-Key`.
- «Copiar grupo de otro producto» entra en la fase 1 (copia en la pantalla, sin ruta nueva).
- Fotos: por ahora solo la dirección `https`; subirlas llega con el servidor de producción (P-076).

## Verificación

- `gofmt`, `go vet`, las pruebas de Go contra PostgreSQL, `pnpm turbo run lint test build` (17 tareas),
  `pnpm format:check` y `mdbook build docs`, sin errores. Ninguna base `umami_test_…` quedó en el contenedor.
- CI en verde con el commit de la revisión.
- **No se probó** a mano la tablet con PIN, una invitación ni la instalación de la PWA (P-084).

## Pendientes

P-086 a P-088 (nuevos); P-040, P-042, P-080, P-083 y P-085 (cerrados); P-084 (reducido).
