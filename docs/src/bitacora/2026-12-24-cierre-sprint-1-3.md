# 24 dic 2026 · Cierre del sprint 1.3

**Sesión:** cierre del sprint 1.3 (1.3.6) · **Área:** docs

## Qué se hizo

Se revisó el checklist del sprint 1.3 (API del catálogo y administración del menú) contra el repositorio. Todas las
tareas tienen evidencia:

| Tarea | Evidencia |
|---|---|
| Endpoints de catálogo (público y administración), primero en el contrato | Contrato 0.6.0 (1.3.1) antes que el código (1.3.2); las 29 rutas del menú en `internal/httpapi`, migración `00011`; `contracts/fixtures/routes.json` y las respuestas reales de `contracts/fixtures/responses/`; escena `catalogo` de los datos ficticios; bitácoras del [contrato](2026-12-23-contrato-del-catalogo.md) y de los [endpoints](2026-12-23-endpoints-del-catalogo.md) |
| `packages/api-client` generado y `packages/domain` con dinero y vista previa de precio (mismos casos que Go) | `api-client/src/schema.ts` sale del contrato y `pnpm lint` falla si está atrasado; `domain/src/money.ts` y `pricing.ts`, probados con los casos de `contracts/examples/pricing/`; [bitácora](2026-12-23-cliente-y-dominio.md) |
| `apps/web` con Umami UI: entrada, selección de sucursal y editor de menú (productos, opciones, precios, disponibilidad, historial de versiones) | ADR-0027 y ADR-0028; `LoginScreen`, `ChooseCompany`, `ChooseBranch` y `areas/admin/` con sus pruebas (`menu`, `history` y `stations`); bitácoras de la [base](2026-12-23-apps-web-base-y-entrada.md) y del [editor](2026-12-24-editor-de-menu.md); Benjamín cambió un precio en el navegador y funcionó |

Además del checklist quedaron la tablet con PIN en `apps/web` y las invitaciones por correo (CU-040, migración `00012`).
Las dos tienen pruebas automáticas, pero falta probarlas a mano en el navegador (P-084).

**El sprint 1.3 está cerrado.** Sigue el sprint 1.4 (web de pedidos para clientes). No es el último sprint de la fase 1,
así que el criterio de terminado de la fase se revisa al cerrar la 1.6.

## Mediciones

- **Pruebas de Go:** 222 pruebas y 470 subpruebas contra PostgreSQL real, sin fallas ni saltadas; ninguna base
  `umami_test_…` quedó en el contenedor. En el cierre del 1.2 eran 168 y 401.
- **Pruebas de TypeScript:** 493 en los cuatro paquetes con pruebas de Vitest: `domain` 292, `apps/web` 119, `ui` 74 y
  `api-client` 8.
- **Cobertura de Go por paquete:**

  | Paquete | Cobertura |
  |---|---|
  | `money`, `idempotency`, `businessday`, `text` | 100 % |
  | `config`, `identity` | 98 % |
  | `cmd/seed`, `catalog` | 86 % |
  | `httpapi` | 80 % |
  | `cmd/admin`, `auth`, `cmd/sampledata` | 78 a 79 % |
  | `store` | 69 % |
  | `cmd/migrate` | 43 % |

  `catalog` bajó (97 % en el 1.2) y `store` subió (58 %). `cmd/api` sigue sin pruebas propias. La cobertura de
  TypeScript no se mide.
- **API:** contrato 0.6.2 con 58 operaciones, 53 implementadas; 77 respuestas reales validadas contra el contrato.
- **Tiempo de respuesta:** el menú público de El Machín, mediana de 4.7 ms en la 1.3.2 (meta: 100 ms). No se volvió a
  medir en el cierre.
- **Base de datos:** 36 tablas (31 con RLS forzado; las 5 sin RLS son catálogos del SAT), 12 migraciones y 31 funciones
  en el esquema `auth`.
- **Tamaño de `apps/web`** (con gzip): 152 kB el JavaScript de entrada, 42 kB las piezas compartidas, 16 kB el editor de
  productos, 7 kB los estilos y 32 kB la letra. Las áreas que todavía son avisos pesan menos de 1 kB cada una.
- **Código:** unas 14 900 líneas agregadas en `backend/`, 11 600 en `packages/` y 9 600 en `apps/web`, con pruebas,
  comentarios y archivos generados.

## Decisiones

- **La 1.4 necesita más base de la que dicen sus prompts** (P-089 y P-090): la sucursal no tiene dirección pública
  (*slug*), logo ni color, y las tablas de horarios, configuración de la sucursal y órdenes están diseñadas pero no
  existen.
- **Ajustes a los prompts del sprint 1.4** (aprobados por Benjamín):
  - 1.4.1: primero la dirección pública, el logo y el color en el contrato y la base (P-089); los casos de uso de marca
    blanca (P-024); la prueba con otro catálogo además de El Machín; necesita la respuesta de Benjamín sobre el corte de
    las 21 h (P-031);
  - 1.4.2: el selector con contador para las opciones que se repiten, también en la vista previa del editor (P-088), y
    la prueba con el combo taquero;
  - la antigua 1.4.3 se parte en dos: **1.4.3, el servidor de la orden en línea** (horarios, configuración de la
    sucursal, tablas de la orden, contrato y escena de datos ficticios; `opus`, P-090) y **1.4.4, carrito y checkout**,
    que repite la llave de idempotencia como `useWrite`. Zonas y tarifas pasa a la 1.4.5, la confirmación a la 1.4.6 y
    el cierre a la 1.4.7 (también en `plan.md`, en la sesión de mapas de `CLAUDE.md` y en CU-017).

## Cómo se siente Benjamín

- **Go, TypeScript y ritmo:** cómodo con todo; se sigue al mismo ritmo y con los comentarios al máximo.

## Verificación

- `gofmt -l backend` vacío, `go vet ./backend/...` y `scripts/servicios/probar-go.sh` en verde.
- `pnpm turbo run lint test build --force` (17 tareas, con las pruebas del contrato), `pnpm format:check` y
  `mdbook build docs`, sin errores. CI en verde en los dos últimos commits.

## Pendientes

P-089 y P-090 (nuevos); P-024, P-088, P-089 y P-090 pasan a «Agendados», ya escritos en sus prompts.
