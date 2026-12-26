# Stack: lenguajes, herramientas y versiones

Qué está **instalado y en uso** en Umami hoy, con la versión exacta y el archivo donde está fijada. La decisión de cada
pieza vive en su ADR; la política de versiones («última estable, fijada a propósito») en el
[ADR-0017](../../adr/0017-versiones.md); cómo instalar todo en una computadora nueva, en
[Instalación del entorno](instalacion.md).

> Revisado el **2026-12-02** (sesión 1.2.1) contra `go.work`, `backend/go.mod`, los `package.json`, `.nvmrc`,
> `docker-compose.yml`, `backend/Dockerfile`, `.github/workflows/` y los comandos `--version` de la Mac de desarrollo.
> Si cambias una versión, cámbiala aquí en el mismo commit.

## En una línea

**Go** para todo el backend, **TypeScript** para todas las pantallas, **SQL** (PostgreSQL) para el esquema y las
consultas, **YAML** para los contratos (OpenAPI y AsyncAPI) y **Markdown** para la documentación. Hay scripts de apoyo
en Bash, PowerShell, Python (catálogos del SAT) y JavaScript de Node (validación de contratos).

## Qué tipo de app es cada una

Umami no es una sola app: son varias piezas de tipos distintos, y el tipo decide qué tecnologías usa cada una
(`conceptos/arquitectura.md`).

| Pieza | Tipo | Quién la usa | Dónde corre | Se crea en |
|---|---|---|---|---|
| `backend/` (API) | Servidor: un binario de Go con API REST, WebSocket y trabajos | Todas las apps | VPS, en Docker, detrás de Caddy | Existe (0.1.3) |
| `apps/web` | Aplicación web de una sola página (SPA) e instalable (PWA) | Personal: mesero, cocina, caja, administrador | Navegador de tablet, celular y computadora | Existe (1.3.4): entrada, tablet con PIN, invitaciones y guardas por rol |
| `apps/pedidos` | Aplicación web ligera, con el menú preparado por el servidor (ADR-0029; instalable después, P-092) | Clientes | Navegador del celular | Existe (1.4.1) |
| `apps/desktop` | Aplicación de escritorio (Wails) que envuelve `apps/web` y agrega Go nativo (impresoras, cajón, modo sin conexión) | Caja | Computadora de la sucursal (Windows o macOS) | 2.5.2 |
| `apps/mobile` | Aplicación nativa (Expo y React Native) | Clientes; después, repartidores | iOS y Android | 3.5.1 |
| `packages/ui` | Librería de componentes (solo presentación) | `apps/web`, `apps/pedidos`, `apps/desktop` (vía web), bocetos | Dentro de cada app | Existe (0.2.4) |
| `packages/api-client` | Librería generada del contrato | Todas las apps | Dentro de cada app | Existe (1.3.3) |
| `packages/domain` | Librería sin pantalla: dinero, vista previa de precio, estados | Todas las apps | Dentro de cada app | Existe (1.3.3) |
| `apps/bocetos` | Prototipo de pantallas (no va a producción) | Diseño y revisión | Navegador en desarrollo | Existe (0.2.5) |
| `contracts/` | Contratos (YAML) y sus validadores (Node) | Backend y apps | CI y desarrollo | Existe (0.3.4) |

## Matriz de trazabilidad: qué usa cada app

Cómo leerla: **Sí** = ya está instalada y en uso; un **número** (`1.3.4`) = está decidida y entra en esa sesión;
**vía web** = la usa a través de `apps/web`, sin instalarla aparte; **—** = no aplica. La versión exacta de cada fila
está en las tablas de abajo.

### Servidor y datos

| Tecnología | API (`backend/`) | `apps/desktop` | Demás piezas |
|---|---|---|---|
| Go 1.27.4 | Sí | 2.5.2 (parte nativa) | — |
| PostgreSQL 19.0 | Sí | 3.6.1: el «hub» local reutiliza el backend (ADR-0008); dónde guarda sus datos lo decide el ADR de esa sesión | — |
| pgx / sqlc / goose | Sí | — | — |
| `golang.org/x/crypto` (argon2) | Sí | — | — |
| `coder/websocket` | Sí | — | — |
| River | 2.6.2 | — | — |
| Docker (imagen `golang` → `distroless`) | Sí | — | — |
| Caddy (HTTPS) | 1.6.1 (delante de la API, que también sirve `apps/pedidos` con `UMAMI_PEDIDOS_DIR`, P-093; y `apps/web`) | — | — |

### Pantallas

| Tecnología | `apps/web` | `apps/pedidos` | `apps/desktop` | `apps/mobile` | `packages/ui` | `api-client` | `domain` | `apps/bocetos` |
|---|---|---|---|---|---|---|---|---|
| TypeScript 6.0.3 | 1.3.4 | 1.4.1 | 2.5.2 | 3.5.1 | Sí | 1.3.3 | 1.3.3 | Sí |
| React 19.3.1 | 1.3.4 | 1.4.1 | vía web | 3.5.1 (el que traiga React Native 0.88) | Sí | — | — | Sí |
| Vite 8.4.0 | 1.3.4 | 1.4.1 | vía web | — (Expo usa Metro) | Sí | — | — | Sí |
| Tailwind CSS 4.3.5 | 1.3.4 | 1.4.1 | vía web | — (solo los tokens) | Sí | — | — | Sí |
| React Aria Components 1.22.1 | vía `ui` | vía `ui` | vía web | — | Sí | — | — | vía `ui` |
| Lucide | vía `ui` | vía `ui` | vía web | 3.5.1 (versión para React Native, por decidir) | Sí | — | — | vía `ui` |
| Tokens de diseño (`tokens.css`, `tokens.ts`) | vía `ui` | vía `ui` | vía web | 3.5.1 (`tokens.ts`) | Sí | — | — | vía `ui` |
| TanStack Router v1 | 1.3.4 | 1.4.1 | vía web | — (Expo Router) | — | — | — | — |
| TanStack Query v5 | 1.3.4 | 1.4.1 | vía web | 3.5.1 | — | — | — | — |
| `openapi-typescript` / `openapi-fetch` | vía `api-client` | vía `api-client` | vía web | vía `api-client` | — | 1.3.3 | — | — |
| UUIDv7 para TypeScript (P-011) | vía `api-client` | vía `api-client` | vía web | vía `api-client` | — | 1.3.3 | 1.3.3 | — |
| Sesión (ADR-0026) | cookie `__Host-` | sin sesión (enlace de seguimiento) | cookie o llavero + `Bearer` (P-065) | `Bearer` en `expo-secure-store` | — | 1.3.3 | — | — |
| PWA (instalable) | 1.3.4 | después (ADR-0029 §6, P-092) | — | — | — | — | — | — |
| Wails v3.1.0 | — | — | 2.5.2 | — | — | — | — | — |
| Expo SDK 58 / React Native 0.88 | — | — | — | 3.5.1 | — | — | — | — |
| Vitest 5.1.2 y Testing Library | 1.3.4 | 1.4.1 | vía web | — (Jest de Expo, por decidir) | Sí | 1.3.3 | 1.3.3 | — |
| ESLint 10.15.0 / typescript-eslint 8.74.0 | 1.3.4 | 1.4.1 | 2.5.2 | 3.5.1 | Sí | 1.3.3 | 1.3.3 | Sí |
| Prettier 3.10.1 | 1.3.4 | 1.4.1 | 2.5.2 | 3.5.1 | Sí | 1.3.3 | 1.3.3 | Sí |

**Lo que comparten todas las apps** (y por eso la API, los tipos y el precio son uno solo): el contrato
(`contracts/`), `packages/api-client` y `packages/domain`. **Lo que no comparte la app móvil:** los componentes de
`@umami/ui`, porque React Aria y Tailwind son para el navegador; de `@umami/ui` toma solo los tokens (ADR-0009, ADR-0010).
El escritorio no tiene pantallas propias: es `apps/web` dentro de Wails, más Go para lo que el navegador no puede hacer.

Cuando una sesión instala algo de esta matriz, cambia su celda de número a **Sí** y su versión pasa a las tablas de
abajo.

## Lenguajes

| Lenguaje | Versión | Dónde está fijada | Para qué |
|---|---|---|---|
| Go | **1.27.4** | `go.work` (`go 1.27.4`); `backend/go.mod` pide `go 1.27`; imagen `golang:1.27.4` | Backend: API, migraciones, semilla (ADR-0002) |
| TypeScript | **6.0.3** (no la 7: P-027) | `package.json` de cada paquete | `@umami/ui`, bocetos y, después, las apps (ADR-0007, ADR-0020) |
| SQL (PostgreSQL) | **19.0** | imagen `postgres:19.0` | Migraciones (`backend/internal/store/migrations/`) y consultas de sqlc (ADR-0003) |
| JavaScript (Node) | **Node 26.13.1** LTS | `.nvmrc`; `engines` de la raíz: `>=26.13.1 <27` | Herramientas: Vite, Vitest, ESLint, validación de contratos |
| Python | 3 de macOS (3.9.6 en la Mac de desarrollo), con `xlrd` **2.0.1** en un entorno aparte | Instrucciones dentro de cada script | Solo `scripts/sat/` (generan SQL de los catálogos del SAT); no corre en producción |
| Bash / PowerShell | los del sistema | — | `scripts/servicios/` (`.sh` y `.command` en macOS y Linux, `.ps1` en Windows) |

## Backend (Go)

Módulo `github.com/bayalad7/umami/backend` (`backend/go.mod`).

| Dependencia | Versión | Para qué | ADR |
|---|---|---|---|
| `github.com/jackc/pgx/v5` | **v5.13.0** | Conexión y pool de PostgreSQL | 0003 |
| `github.com/pressly/goose/v3` | **v3.30.2** | Migraciones versionadas, dentro del binario | 0025 |
| `github.com/coder/websocket` | **v1.8.17** | El WebSocket del tiempo real (sesión 1.5.1) | 0006, 0034 |
| `golang.org/x/crypto` | **v0.59.0** (2026-11-11) | `argon2`: el hash de las contraseñas (sesión 1.2.2) | 0026 |
| `golang.org/x/text` | **v0.44.0** (2026-11-09) | `unicode/norm`: normalizar las contraseñas a NFC (ya venía como indirecta; directa desde la 1.2.2) | 0026 |
| Librería estándar | Go 1.27.4 | HTTP (`net/http`, `CrossOriginProtection`), UUIDv7 (`uuid`), `crypto/rand`, `crypto/sha256`, JSON, pruebas… | 0002, 0013, 0026 |

Indirectas (las trae alguna de las de arriba; no se usan directo): `jackc/pgpassfile` v1.0.0, `jackc/pgservicefile`
v0.0.0-20240606120523-5a60cdf6a761, `jackc/puddle/v2` v2.2.3, `mfridman/interpolate` v0.2.0, `go.uber.org/multierr`
v1.11.0, `golang.org/x/sync` v0.25.0 y `golang.org/x/sys` v0.50.0.

| Herramienta | Versión | Dónde está fijada | Para qué |
|---|---|---|---|
| sqlc | **1.31.1** | `SQLC_VERSION` en `.github/workflows/ci.yml` | Genera `internal/store/sqlcgen/` desde `queries/` y `migrations/`; el CI corre `sqlc diff` |
| `gofmt`, `go vet`, `go test` | los de Go 1.27.4 | — | Formato, revisión y pruebas (`scripts/servicios/probar-go.sh`) |

## Base de datos

| Pieza | Versión | Dónde está fijada |
|---|---|---|
| PostgreSQL | **19.0** (`19.0-2.pgdg13+1`, Debian) | `docker-compose.yml` (`postgres:19.0`) y el servicio del CI |
| Contenedor de desarrollo | `umami-db-1`, volumen `umami_db-data`, en `127.0.0.1:5434` | `docker-compose.yml`; reglas de Docker de `CLAUDE.md` |
| Roles | `umami_owner` (dueño de las tablas) y `umami_app` (la API, sin `BYPASSRLS`) | `backend/internal/store/bootstrap/roles.sql` (ADR-0011) |

## Pantallas (TypeScript)

Monorepo con **pnpm 12.23.0** (`packageManager` de la raíz) y **Turborepo 2.11.13**. Hoy hay siete paquetes con código:
`packages/config` (`@umami/config`, la configuración compartida de TypeScript y ESLint), `packages/ui` (`@umami/ui`),
`packages/api-client` (`@umami/api-client`) y `packages/domain` (`@umami/domain`), de la sesión 1.3.3,
`apps/bocetos` (`@umami/bocetos`) y `apps/web` (`@umami/web`), desde la 1.3.4, y `apps/pedidos` (`@umami/pedidos`),
desde la 1.4.1, con las mismas versiones que `apps/web` y ninguna dependencia nueva. `apps/desktop` y `apps/mobile`
existen como carpetas vacías.

| Paquete | Versión | Dónde | Para qué | ADR |
|---|---|---|---|---|
| React / React DOM | **19.3.1** | `@umami/ui` (dev y `peer ^19.3.0`), bocetos, `apps/web` | Interfaz | 0007 |
| TanStack Router | **1.171.0** | `apps/web` | Rutas tipadas, guardas por rol y carga bajo demanda. La 1.172.1 salió el mismo día de la 1.3.4 y pnpm la rechazó por su antigüedad mínima: se usa la anterior, sin excepciones (ADR-0020) | 0007 |
| TanStack Query | **5.108.9** | `apps/web` | Estado del servidor (la sesión y, después, todo lo que viene de la API) | 0007 |
| Vite | **8.4.0** | `@umami/ui`, bocetos, `apps/web` | Servidor de desarrollo y compilación | 0007 |
| `@vitejs/plugin-react` | **6.3.0** | `@umami/ui`, bocetos, `apps/web` | React en Vite | 0007 |
| Tailwind CSS / `@tailwindcss/vite` | **4.3.5** / **4.3.5** | `@umami/ui` (`peer ^4.3.0`), bocetos, `apps/web` | Estilos a partir de los tokens | 0010, 0019 |
| React Aria Components | **1.22.1** | `@umami/ui` | Componentes accesibles | 0010 |
| `maplibre-gl` | **6.23.1** | `apps/pedidos` | El mapa donde el cliente marca su domicilio; se descarga al abrirlo. Los mapas son de OpenFreeMap (datos de OpenStreetMap), un servicio externo sin llave | 0032 |
| `lucide-react` | **1.77.0** | `@umami/ui` | Íconos | 0010, 0020 |
| Vitest | **5.1.2** | `@umami/ui`, `@umami/api-client`, `@umami/domain`, `apps/web` | Pruebas | 0020 |
| `openapi-typescript` | **7.13.0** | `@umami/api-client` (dev; peer `typescript ^5.x` aceptado para la 6) | Genera los tipos de la API y de los eventos desde los dos contratos | 0024 |
| `openapi-fetch` | **0.17.0** | `@umami/api-client` | Cliente HTTP tipado | 0024 |
| `uuid` | **14.0.3** | `@umami/api-client` | UUIDv7 en el navegador y en Node (P-011) | 0013 |
| Testing Library | React **16.3.3**, DOM **10.4.2**, jest-dom **8.0.0**, user-event **14.6.13** | `@umami/ui`, `apps/web` | Pruebas de componentes y de pantallas | 0020 |
| jsdom | **31.0.1** | `@umami/ui`, `apps/web` | DOM para las pruebas | 0020 |
| ESLint / `@eslint/js` | **10.15.0** / **10.0.1** | cada paquete (ESLint); `@umami/config` (`@eslint/js`) | Revisión de código | 0018 |
| typescript-eslint | **8.74.0** | `@umami/config` | Reglas de TypeScript en ESLint | 0018, 0020 |
| `eslint-plugin-react-hooks` | **7.1.1** | `@umami/config` | Reglas de los hooks de React | 0018 |
| `globals` | **17.14.0** | `@umami/config`, `apps/web` (los globales del service worker) | Variables globales para ESLint | 0018 |
| `@types/node`, `@types/react`, `@types/react-dom` | **26.6.11**, **19.3.3**, **19.3.0** | `@umami/ui`, bocetos, `apps/web` | Tipos | — |
| Prettier / `prettier-plugin-tailwindcss` | **3.10.1** / **0.8.1** | `package.json` de la raíz | Formato de TS, JSON, YAML, CSS y Markdown | 0018 |

## Contratos

| Pieza | Versión | Dónde |
|---|---|---|
| OpenAPI (especificación) | **3.1.0**; contrato **0.12.0** | `contracts/openapi.yaml` |
| AsyncAPI (especificación) | **3.1.0**; contrato **0.3.0** | `contracts/asyncapi.yaml` |
| `@redocly/cli` | **2.84.0** | `contracts/package.json` (valida `openapi.yaml`) |
| `@asyncapi/parser` | **3.6.6** | `contracts/package.json` (valida `asyncapi.yaml`) |
| `ajv` / `ajv-formats` / `yaml` | **8.20.0** / **3.0.1** / **2.9.1** | `contracts/package.json` (comprueban ejemplos y coherencia); `yaml`, también en `@umami/api-client` (dev: lee `asyncapi.yaml`) |

## Contenedores y despliegue

| Pieza | Versión | Dónde |
|---|---|---|
| Imagen de compilación de la API | `golang:1.27.4` | `backend/Dockerfile` |
| Imagen de ejecución de la API | `gcr.io/distroless/static-debian13:nonroot` | `backend/Dockerfile` |
| Imagen de PostgreSQL | `postgres:19.0` | `docker-compose.yml` |
| Docker / Docker Compose (Mac de desarrollo) | 29.9.3 / v5.7.0 | instalados; no se fijan en el repositorio |

## Documentación

| Pieza | Versión | Dónde está fijada |
|---|---|---|
| mdBook | **0.5.4** | `MDBOOK_VERSION` en `.github/workflows/ci.yml` |
| mdbook-mermaid | **0.17.1** (trae Mermaid 11.6.0) | `MDBOOK_MERMAID_VERSION` y su SHA-256 en `ci.yml` (ADR-0021) |

## Integración continua (GitHub Actions)

`.github/workflows/ci.yml` y `release.yml`: `actions/checkout@v7`, `actions/setup-go@v7` (toma la versión de
`go.work`), `actions/setup-node@v7` (toma la de `.nvmrc`), `pnpm/action-setup` **v6.1.1** fijada por commit
(`73e46992…`), `docker/setup-buildx-action@v4` y `docker/build-push-action@v7`. Las pruebas de Go corren contra un
servicio `postgres:19.0`.

## Lo que tu Mac tiene hoy

Comprobado el 2026-12-02 con `--version`: Go 1.27.4, Node 26.13.1, pnpm 12.23.0, Docker 29.9.3, Docker Compose
v5.7.0, mdBook 0.5.4, mdbook-mermaid 0.17.1 (en `~/.local/bin`), sqlc 1.31.1 (Homebrew, `/opt/homebrew/bin`),
git 2.56.1 y Python 3.9.6. **Falta mkcert** (1.4.4, para `apps/web` desde la 1.3.4): `brew install mkcert && mkcert -install`
y después `scripts/servicios/certificado-web.sh` ([Instalación](instalacion.md)).

La medida de argon2id con los parámetros de fábrica en esta Mac (Apple M4): unos **18 ms** y 19 MB por hash
(`go test ./internal/auth -bench HashWithDefault -run '^$'`, sesión 1.2.2).

## Decidido pero todavía no instalado

Cada una entra, con su versión exacta, en la sesión indicada. Hasta entonces no está en ningún `go.mod` ni
`package.json`.

| Pieza | Versión prevista | Sesión | ADR |
|---|---|---|---|
| Caddy (HTTPS en el VPS) | por fijar | 1.6.1 | 0015 |
| Wails | v3.1.0 | 2.5 | 0008 |
| River (trabajos en segundo plano) | sigue en 0.x; se fija al usarla (P-012) | 2.6.2 | 0006 |
| Expo (React Native) | SDK 58 (React Native 0.88) | 3.5 | 0009 |

## Cómo mantener esta página

- **Cuando entra o cambia una dependencia:** actualizar su fila aquí (y su celda en la matriz), en el ADR-0017 si es
  una pieza del stack y, si hace falta, en `instalacion.md`. Una dependencia nueva de Go necesita su ADR (`CLAUDE.md`, «Reglas de Go»).
- **Para comprobarla:** `go list -m all` (Go), `pnpm list -r --depth 0` (TypeScript), `grep -n image:
  docker-compose.yml` y las variables `*_VERSION` de `.github/workflows/ci.yml`.
