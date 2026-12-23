# 23 dic 2026 · Cliente generado y dominio de TypeScript

**Sesión:** 1.3.3 · **Área:** paquetes, ui, dominio, docs

## Qué se hizo

La sesión se trabajó en dos tramos con pausa, con un commit por tramo y una revisión (`/revisar`) al final.

- **Tramo A:**
  - `packages/config` (`@umami/config`, P-029): `tsconfig.base.json`, `tsconfig.react.json` y `umamiEslint()`;
    `@umami/ui`, los bocetos y los paquetes nuevos heredan de ahí.
  - `packages/api-client` (`@umami/api-client`): tipos generados desde `contracts/openapi.yaml` con `openapi-typescript`
    (un mismo script genera y, dentro de `pnpm lint`, comprueba que estén al día), cliente sobre `openapi-fetch`,
    `withIdempotencyKey`, `newId` (UUIDv7 con `uuid`, P-011) e `isProblem`.
- **Tramo B:** `packages/domain` (`@umami/domain`): `formatMoney` (movido de `@umami/ui`, que lo vuelve a exportar),
  `taxBreakdown`, `priceItem`, `offeredOptions` y `fromPublicMenu`. Pasa los 92 casos de `contracts/examples/pricing/`
  que pasa Go (P-060) y se prueba con las respuestas reales del menú público y de la cotización.
- **Arreglo dentro del tramo B:** el archivo generado pasó de `schema.d.ts` a `schema.ts`, porque `tsc` no copia a
  `dist/` un `.d.ts` y `domain` veía los tipos del contrato como `any`.
- **Revisión (sin bloqueantes), todos los hallazgos corregidos:**
  - Un grupo donde hay que elegir todas o casi todas las opciones dejaba calculando al servidor (venía de la 1.1.3 y
    se había copiado a TypeScript): 24 opciones tardaban 1 s y 50 no terminaban. Se abandonan las ramas que ya no llegan
    al mínimo, en `catalog` y en `domain`.
  - Con un producto enorme, la vista previa ofrecía opciones según su orden; ahora ofrece todas las que caben.
  - Con `bearerToken`, el cliente ya no manda cookies (`400 MULTIPLE_CREDENTIALS`).
  - La prueba de casos compartidos cuenta los de la carpeta en vez de un número fijo, y se corrigieron dos ejemplos del
    cliente que no compilaban.
- **Documentación:** README de cada paquete, `arquitectura.md` (los paquetes de TypeScript en el diagrama), glosario,
  ADR-0013, 0017 y 0024, `stack.md` y `apps.md`.

## Decisiones

- **La llave de idempotencia va explícita** (`withIdempotencyKey`), no sola por detrás: los tipos generados la exigen y
  quien reintenta tiene que mandar la misma.
- **`formatMoney` vive en `@umami/domain`** (lógica sin pantalla, también para la app móvil).
- **UUIDv7 con la librería `uuid`**, no escrito a mano.
- **Si no se pueden revisar todas las combinaciones,** la vista previa ofrece todas las opciones que caben y decide la
  cotización del servidor.

## Verificación

- `gofmt -l backend` vacío, `go vet ./backend/...` y `scripts/servicios/probar-go.sh` en verde; ninguna base
  `umami_test_…` quedó en el contenedor.
- `pnpm turbo run lint test build` (14 tareas), `pnpm format:check`, `pnpm --filter @umami/contracts lint` y `test`, y
  `mdbook build docs`.
- En la revisión, una vez y sin dejarlo en el repositorio: 80 000 cotizaciones y 4 000 consultas de opciones al azar
  de `@umami/domain` contra la calculadora de referencia, sin diferencias.

## Pendientes

P-011, P-029 y P-060 (cerrados); P-027 (revisado, sigue bloqueado). Ninguno nuevo.
