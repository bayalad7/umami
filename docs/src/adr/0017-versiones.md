# ADR-0017: Última versión estable de cada tecnología, fijada a propósito

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Empezamos desde cero: no hay razón para arrancar con versiones viejas, pero una actualización accidental puede
romper la caja un viernes en la noche.

## Decisión

- Al crear cada pieza se usa la **última versión estable** (Go, Node LTS, PostgreSQL, React, Vite, Tailwind,
  Wails, Expo…), verificada en ese momento en la página oficial.
- Las versiones se **fijan** (`go.mod`, `pnpm-lock.yaml`, etiqueta exacta de imagen Docker) y se registran en
  `docs/src/desarrollo/entorno/instalacion.md`. Se actualizan a propósito, con prueba, una vez por fase.

## Versiones verificadas el 2026-11-27 (sesión 0.1.1)

| Tecnología | Versión | Fuente |
|---|---|---|
| Go | 1.27.x (instalada 1.27.4) | [go.dev/doc/go1.27](https://go.dev/doc/go1.27) |
| PostgreSQL | 19 (2026-11-19) | [postgresql.org](https://postgresql.org/about/news/postgresql-19-released-3449) |
| pgx / sqlc | **v5.13.0** (2026-11-11) / **1.31.1** (2026-04-22), fijadas en la sesión 1.1.1 | [pkg.go.dev](https://pkg.go.dev/github.com/jackc/pgx/v5), [sqlc releases](https://github.com/sqlc-dev/sqlc/releases) |
| goose | **v3.30.2** (2026-11-25; migraciones, ADR-0025) | [pkg.go.dev](https://pkg.go.dev/github.com/pressly/goose/v3) |
| `golang.org/x/crypto` / `golang.org/x/text` | **v0.59.0** (2026-11-11) / **v0.44.0** (2026-11-09), fijadas en la sesión 1.2.2 (argon2id y NFC, ADR-0026) | [pkg.go.dev](https://pkg.go.dev/golang.org/x/crypto/argon2) |
| River | v0.4x, sigue en 0.x (se fija al usarla por primera vez, sesión 2.6.2) | [pkg.go.dev](https://pkg.go.dev/github.com/riverqueue/river) |
| Node.js | 26.13.1 LTS (fijada en `.nvmrc`, sesión 0.1.2) | [nodejs.org](https://nodejs.org/en/blog/announcements/evolving-the-nodejs-release-schedule) |
| pnpm | 12.23.0 (`latest` en npm el 2026-11-27; se instala con npm, sin Corepack) | [pnpm.io](https://pnpm.io/installation) |
| Turbo / Prettier | 2.11.13 / 3.10.1 (fijadas en `package.json`, sesión 0.1.3) | [npm](https://www.npmjs.com/package/turbo) |
| React | **19.3.1** (fijada en `packages/ui`, sesión 0.2.4) | [react.dev](https://react.dev/blog/2026/09/09/react-19-3) |
| Vite | **8.4.0** (sesión 0.2.4) | [vite.dev](https://vite.dev/blog/announcing-vite8-1) |
| TanStack Router / Query | v1 / **v5** (v6 en beta: no se usa todavía) | [tanstack.com](https://tanstack.com/query) |
| Tailwind CSS | **4.3.5** (y `@tailwindcss/vite` 4.3.5, sesión 0.2.4) | [tailwindcss.com](https://tailwindcss.com/blog/tailwindcss-v4-3) |
| React Aria Components | **1.22.1** (sesión 0.2.4) | [react-aria.adobe.com](https://react-aria.adobe.com/releases/) |
| TypeScript | **6.0.3**, no la 7 (ADR-0020; P-027) | [npm](https://www.npmjs.com/package/typescript) |
| Lucide (`lucide-react`) | **1.77.0** (la 1.82.0 tenía menos de un día; ADR-0020) | [npm](https://www.npmjs.com/package/lucide-react) |
| Vitest / Testing Library / jsdom | **5.1.2** / React 16.3.3, DOM 10.4.2, jest-dom 8.0.0, user-event 14.6.13 / **31.0.1** | [vitest.dev](https://vitest.dev) |
| ESLint / typescript-eslint | **10.15.0** (la 10.16.0 tenía menos de un día) / **8.74.0**; `eslint-plugin-react-hooks` 7.1.1 | [eslint.org](https://eslint.org) |
| `prettier-plugin-tailwindcss` | **0.8.1** (raíz del monorepo) | [npm](https://www.npmjs.com/package/prettier-plugin-tailwindcss) |
| OpenAPI / AsyncAPI | **3.1.0** / **3.1.0** (especificaciones; ADR-0024) | [spec.openapis.org](https://spec.openapis.org/oas/v3.1.0), [asyncapi.com](https://www.asyncapi.com/docs/reference/specification/v3.1.0) |
| `@redocly/cli` | **2.84.0** (validación de `openapi.yaml`; ADR-0024) | [npm](https://www.npmjs.com/package/@redocly/cli) |
| `@asyncapi/parser` | **3.6.6** (validación de `asyncapi.yaml`) | [npm](https://www.npmjs.com/package/@asyncapi/parser) |
| `yaml` / `ajv` / `ajv-formats` | **2.9.1** / **8.20.0** / **3.0.1** (comprobaciones de `contracts/scripts/`) | [npm](https://www.npmjs.com/package/yaml) |
| `openapi-typescript` / `openapi-fetch` | **7.13.0** / **0.17.0** (instalados en la sesión 1.3.3 en `@umami/api-client`; ADR-0024; peer `typescript ^5.x` aceptado en `pnpm-workspace.yaml`) | [npm](https://www.npmjs.com/package/openapi-typescript) |
| `uuid` | **14.0.3** (UUIDv7 en TypeScript, sesión 1.3.3, P-011; ADR-0013) | [npm](https://www.npmjs.com/package/uuid) |
| mdbook-mermaid | **0.17.1** (2026-08-14; compatible con mdBook 0.5); trae Mermaid **11.6.0** (ADR-0021) | [releases](https://github.com/badboy/mdbook-mermaid/releases) |
| Wails | v3.1.0 (v3.0.0 estable desde 2026-10-26; requiere Go ≥ 1.26) | [wails.io](https://wails.io/blog/wails-v3-released/) |
| Expo | SDK 58 (React Native 0.88) | [expo.dev](https://expo.dev/changelog/sdk-58) |

El número exacto de cada una se fija al instalarla (en la sesión que la usa por primera vez) y se anota en
`docs/src/desarrollo/entorno/instalacion.md`.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Última estable fijada (elegida)** | Moderno y predecible | Revisar actualizaciones de forma periódica |
| Rangos flexibles (`^`) | Parches automáticos | Cambios sorpresa |

## Consecuencias

- **Positivas:** sin sorpresas en producción.
- **Negativas:** una sesión de actualización por fase.
- **Revertir:** no aplica.
