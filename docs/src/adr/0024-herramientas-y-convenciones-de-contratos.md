# ADR-0024: Herramientas y convenciones de los contratos

- **Estado:** Aceptado — sesión 0.3.4
- **Fecha:** 2026-11-28

## Contexto

ADR-0005 decidió que el contrato (OpenAPI 3.1 y AsyncAPI 3) es la fuente de verdad entre el backend en Go y las pantallas
en TypeScript. Faltaba elegir **con qué se validan los contratos en el CI**, **con qué se genera `packages/api-client`**
y **qué convenciones repiten todos los endpoints y eventos**. Condiciones del proyecto: versiones exactas y respeto de la
espera de pnpm de un día (ADR-0020), TypeScript 6.0.3 (ADR-0020), Node 26 (ADR-0017), un solo desarrollador que tiene que
poder mantenerlo, y ninguna dependencia que mande telemetría.

Se probaron las herramientas candidatas en una carpeta aparte antes de decidir (no solo se leyó su documentación).

## Decisión

**Herramientas** (versiones en ADR-0017):

1. **OpenAPI: Redocly CLI** (`@redocly/cli` 2.84.0), con el conjunto `recommended`, sin telemetría (`telemetry: off`) y sin
   ejecutar el script de instalación de `@scarf/scarf` (su telemetría): `allowBuilds: { '@scarf/scarf': false }` en
   `pnpm-workspace.yaml`. Dos reglas quedan apagadas con su motivo escrito: `info-license` (el repositorio no tiene
   licencia, P-045) y `no-server-example.com` (el servidor es `localhost` hasta la 1.6).
2. **AsyncAPI: el analizador oficial** (`@asyncapi/parser` 3.6.6) con un script de 20 renglones
   (`scripts/validate-asyncapi.mjs`), no el CLI completo (`@asyncapi/cli`, mucho más pesado). Las advertencias también
   rompen. Se usa **AsyncAPI 3.1.0**, la última de la versión 3.
3. **Coherencia con la documentación** (`scripts/check-consistency.mjs`, con la librería `yaml` 2.9.1): cada evento de
   `estados.md` está en `asyncapi.yaml`, los estados y catálogos de `openapi.yaml` son los de `modelo-de-datos.md` y todo
   error de los casos de precio está en `ErrorCode`.
4. **Ejemplos de eventos** (`scripts/check-examples.mjs`, con Ajv 8.20.0 y ajv-formats 3.0.1): cada ejemplo de
   `asyncapi.yaml` cumple su esquema y el validador rechaza eventos mal formados.
5. **Generación de `packages/api-client`** (sesión 1.3.3): **`openapi-typescript` 7.13.0** genera los tipos
   (`paths`, `components`) en **un solo archivo** y **`openapi-fetch` 0.17.0** es el cliente HTTP (17 KB sin comprimir, unos 4 KB con gzip, medidos) tipado con
   esos tipos. Se registran aquí y en ADR-0017; **se instalan en la 1.3.3**. El CI comprobará que lo generado esté al
   día (`pnpm generate` y `git diff --exit-code`). `openapi-typescript` declara `typescript ^5.x` como peer y el proyecto
   usa 6.0.3: se probó que genera y compila con 6.0.3, y se acepta con una regla documentada
   (`peerDependencyRules.allowedVersions` en `pnpm-workspace.yaml`, que se agrega en la 1.3.3). Se revisa al migrar a
   TypeScript 7 (P-027).
6. **Un solo paquete de herramientas:** `contracts/` es el paquete `@umami/contracts` del monorepo, con `pnpm lint` y
   `pnpm test`. El job «Contratos» del CI los corre cuando cambia `contracts/` o los documentos de los que dependen
   (`estados.md`, `modelo-de-datos.md`); el job de TypeScript lo excluye para no correrlo dos veces.
7. **Los dos contratos comparten tipos:** `asyncapi.yaml` referencia los esquemas de `openapi.yaml` (`Uuid`, `Cents`,
   estados, `ErrorCode`…), así un tipo se escribe una sola vez y `packages/api-client` los exporta para las dos cosas.

**Convenciones** (texto completo y ejemplos en `contracts/README.md`):

- Rutas `/v1/…`; la empresa sale del token y **la sucursal va en la ruta** (`/v1/branches/{branch_id}/…`); el menú, que es de
  la empresa, va en `/v1/menu/…`.
- **Los cambios de estado son acciones** (`POST …/orders/{order_id}/confirm`), no ediciones del campo `status`; fallan con
  `409 INVALID_STATE_TRANSITION` si el estado de origen ya cambió.
- Errores *Problem Details* (RFC 9457) con un `code` estable que los clientes usan para decidir.
- Paginación por cursor opaco (`limit` 1–100, 25 por omisión); `Idempotency-Key` en toda escritura, con caducidad de 24 h.
- Dinero en centavos enteros, fechas RFC 3339 en UTC, ids UUIDv7, JSON en `snake_case`.
- Acciones delicadas: `403 AUTHORIZATION_REQUIRED` y autorización de un solo uso del administrador en `X-Approval-Token`.
- Eventos: un mensaje por entidad; `type` es `<entidad>.<transición>`; sobre común con `seq` creciente por empresa
  para reanudar, y `resync_required` si faltó demasiado; WebSocket con boleto de un solo uso. **Desde la 1.5.1**
  ([ADR-0034](0034-tiempo-real-eventos-y-reconexion.md)) el `seq` no tiene huecos, y se reanuda con un solo mensaje, `subscribe` con
  `since_seq`, en lugar de `subscribe` y luego `resume`.

### Cómo comprueba Go que cumple el contrato (sesión 1.2.2, P-046)

- **Respuestas reales guardadas y validadas con Ajv.** Cada prueba de `backend/internal/httpapi` guarda la respuesta
  que da el servidor en `contracts/fixtures/responses/<operación>-<código>.json` (método, ruta del contrato, código,
  `Content-Type` y cuerpo). Go la compara byte por byte en cada corrida (un cambio sin querer falla) y se regenera a
  propósito con `go test ./internal/httpapi -update`. `contracts/scripts/check-responses.mjs` (dentro de
  `pnpm --filter @umami/contracts test`) busca la operación y el esquema de ese código y tipo de contenido en
  `openapi.yaml` y valida el cuerpo con Ajv; también revisa que cada `ErrorCode` de `httpapi/problem.go` exista en el
  contrato, y que el validador sí rechace respuestas malas.
- **Alternativas descartadas:** `kin-openapi` (validador en las pruebas de Go) y `oapi-codegen` (generar los tipos de
  Go). Las dos son una dependencia nueva de Go y su soporte de OpenAPI 3.1 es parcial. Ajv ya está en `contracts/` y
  habla JSON Schema 2020-12, el de OpenAPI 3.1.
- **Consecuencia:** una ruta nueva de Go lleva al menos una respuesta guardada por cada código que prueba. Los archivos
  de `fixtures/` no los formatea Prettier (`.prettierignore`), porque Go los compara byte por byte.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Redocly + analizador de AsyncAPI + scripts (elegida)** | Cada herramienta hace una cosa; el analizador es el oficial y valida las referencias entre los dos contratos | Dos herramientas, no una |
| Spectral para los dos contratos | Una sola herramienta y reglas personalizables | Su soporte de AsyncAPI 3 no se comprobó y las reglas por omisión de OpenAPI son más débiles |
| `@asyncapi/cli` | Comando oficial completo | Muy pesado para lo único que se necesita (validar) |
| **`openapi-typescript` + `openapi-fetch` (elegida)** | Solo tipos en un archivo y un cliente chico, fáciles de leer y de mantener; estable (7.x) | Peer `typescript ^5.x` (se probó con 6.0.3); no genera hooks de TanStack Query (`openapi-react-query` los da si hacen falta) |
| Hey API (`@hey-api/openapi-ts`) | Compatible con TypeScript 6 de fábrica; complementos para TanStack Query | Genera un SDK de 4 archivos y sigue en 0.x, con cambios entre versiones |
| Orval | Genera hooks de TanStack Query | Más código generado y más configuración |
| Sucursal en un encabezado o dentro del token | Rutas más cortas | Se olvida o se esconde; cambiar de sucursal obliga a otra sesión |
| `PATCH` con `status` | Menos rutas | No hay dónde poner el motivo ni la autorización; permite saltos que `estados.md` prohíbe |

## Consecuencias

- **Positivas:** un cambio de contrato rompe el CI si deja de coincidir con la documentación o con sus propios ejemplos; la
  validación corre en menos de un minuto; el cliente de TypeScript será de un solo archivo revisable.
- **Negativas / costos:** seis dependencias de desarrollo nuevas (Redocly, el analizador de AsyncAPI, `yaml`, Ajv y
  ajv-formats, más las dos de generación en la 1.3.3) y unos 160 paquetes en total en el árbol de `@umami/contracts` (medidos con `pnpm ls`); una excepción de
  peers documentada; la regla `allowBuilds` hay que mantenerla cuando una dependencia nueva traiga scripts.
- **No decide:** cómo comprueba Go que su API cumple el contrato (un validador en las pruebas o tipos generados con
  `oapi-codegen`, que dice soportar OpenAPI 3.1): se decide al implementar `internal/httpapi` (P-046). Tampoco el formato del
  token ni el inicio de sesión (sesión 1.2.1).
- **Qué tendríamos que hacer para revertirla:** cambiar de herramienta de validación o de generación no toca los
  contratos; solo el `package.json` y el CI.

## Cómo quedó en la sesión 1.3.3

- `packages/api-client` (`@umami/api-client`): `openapi-typescript` 7.13.0 genera `src/schema.ts` con su API
  (`openapiTS` y `astToString`, en `scripts/generate.mjs`), no con su comando: el mismo script escribe (`pnpm generate`) y
  comprueba (`--check`, dentro de `pnpm lint`). Así el CI (job de TypeScript, `pnpm turbo run lint`) falla si los tipos
  no están al día con el contrato, sin un paso aparte de `git diff`. El `turbo.json` del paquete declara
  `contracts/openapi.yaml` como entrada de `lint` y `build`, para que la caché de Turbo no responda «al día» después de
  un cambio del contrato.
- `openapi-fetch` 0.17.0 es el cliente (`createUmamiClient`), con `credentials: 'same-origin'` para la cookie de sesión o
  `bearerToken` para Expo.
- La regla de peers de `openapi-typescript` (`typescript ^5.x` con la 6.0.3) está en `pnpm-workspace.yaml`
  (`peerDependencyRules.allowedVersions`). Se revisa con P-027.
