# 28 nov 2026 · Contratos base

**Sesión:** 0.3.4 · **Área:** contratos, infra, docs

## Qué se hizo

- **Pruebas antes de decidir:** en una carpeta aparte se probaron `openapi-typescript`, Hey API, Redocly CLI y el
  analizador de AsyncAPI con TypeScript 6.0.3. `openapi-typescript` genera y compila pero declara `typescript ^5.x` como
  peer; el analizador de AsyncAPI resuelve referencias a `openapi.yaml`; Redocly exige ignorar el script de instalación
  de `@scarf/scarf`.
- **`contracts/openapi.yaml` (OpenAPI 3.1):** convenciones comunes (`/v1`, Bearer, errores RFC 9457 con `code`, cursor,
  `Idempotency-Key`, centavos, fechas, UUIDv7), respuestas, parámetros y encabezados reutilizables, los siete estados,
  `ErrorCode` y `GET /health`.
- **`contracts/asyncapi.yaml` (AsyncAPI 3.1):** 7 canales (los de `arquitectura.md` más `branch.{id}.orders` y
  `tracking.{token}`), sobre común, un mensaje por entidad con los 54 eventos de `estados.md`, mensajes de control
  (`hello`, `subscribe`, `resume`, `resync_required`) y 7 ejemplos. Reutiliza los tipos de OpenAPI.
- **Paquete `@umami/contracts`:** `pnpm lint` valida los dos contratos; `pnpm test` corre los casos de precio (P-043),
  comprueba que contratos y documentación coinciden (eventos, estados, canal, modalidad, códigos de error) y que los
  ejemplos de eventos cumplen su esquema. `contracts/` entra al workspace y `@scarf/scarf` se ignora con `allowBuilds`.
- **CI:** el job «Contratos» instala con `--frozen-lockfile` y corre lint y test; también corre cuando cambian
  `estados.md` o `modelo-de-datos.md`. El job de TypeScript excluye el paquete.
- **Documentación:** `contracts/README.md` (convenciones de la API y de los eventos), ADR-0024, versiones en ADR-0017,
  canales nuevos en `arquitectura.md`, tres términos en el glosario, skill `/cambiar-contrato`.
- **`/revisar`** encontró 3 importantes y 5 menores (ninguno bloqueante); se corrigieron los ocho:
  - `seq` creciente con posibles huecos y publicación en orden (con una `identity` una tablet podía perder eventos);
  - boleto del seguimiento con el token del enlace (el cliente no tiene sesión);
  - la regla de lint apagada con dueño y fecha (P-049);
  - `UNKNOWN_BRANCH` frente al 404, orden de `subscribe` y `resume`, sobre estricto y `version` en el seguimiento, cifras
    medidas del ADR y la nota de `wss` en producción.

## Decisiones

- **La sucursal va en la ruta** (`/v1/branches/{branch_id}/…`); el menú de la empresa, en `/v1/menu/…` (decisión de
  Benjamín).
- **Los cambios de estado son acciones** (`POST …/confirm`), no ediciones del `status`.
- **Herramientas** (ADR-0024): Redocly CLI para OpenAPI, el analizador oficial para AsyncAPI, `openapi-typescript` +
  `openapi-fetch` para generar el cliente (se instalan en la 1.3.3; el peer de TypeScript se acepta con una regla
  documentada). Hey API queda como alternativa.
- **Los dos contratos comparten tipos** y una prueba mantiene la documentación y el contrato iguales.
- **Sin licencia en el contrato:** el repositorio no tiene `LICENSE` (P-045).
- **No se decidió** cómo comprueba Go que cumple el contrato (P-046) ni cómo se asigna el `seq` (P-048).

## Verificación

- `pnpm turbo run lint test build` (con `@umami/contracts` incluido), `pnpm install --frozen-lockfile`, `prettier --check .`
  y `mdbook build docs` sin errores.
- Se rompió el contrato a propósito de varias formas (evento quitado o inventado, estado distinto, referencia rota,
  código de error desconocido, ejemplo inválido): cada una se detectó. 9 eventos inválidos se rechazan.
- No se verificó: el job «Contratos» en GitHub (primera ejecución al hacer push) ni cómo se dibujan los diagramas en el
  navegador. Tampoco `mdbook build` en la terminal de Benjamín (falta instalar el binario: P-040).
- No hubo cambios de Go ni de TypeScript de producto.

## Pendientes

P-045, P-046, P-047, P-048 y P-049 (nuevos); P-043 (cerrado). P-040 sigue abierto.
