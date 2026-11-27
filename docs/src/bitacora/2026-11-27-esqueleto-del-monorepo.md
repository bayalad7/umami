# 27 nov 2026 · Esqueleto del monorepo

**Sesión:** 0.1.3 · **Área:** api, infra, docs

## Qué se hizo

- **Backend en Go** (solo librería estándar, comentado casi línea por línea): `go.work`, módulo
  `github.com/bayalad7/umami/backend`, `internal/platform/config` (lee `UMAMI_ENV`, `HOST`, `PORT` y `DATABASE_URL`),
  `internal/httpapi` con `GET /health` y `cmd/api` con apagado limpio (`signal.NotifyContext` + `Shutdown`).
- **Monorepo de TypeScript:** `package.json` (pnpm 12.23.0, Turbo 2.11.13, Prettier 3.10.1), `pnpm-workspace.yaml`,
  `turbo.json`, `.prettierrc.json` y carpetas `apps/*` y `packages/*` con `.gitkeep`.
- **Docker:** `docker-compose.yml` (proyecto `umami`, PostgreSQL 19.0 en `127.0.0.1:5434` sin contraseña solo en
  desarrollo, ICU `es-MX`, perfil `api`), `backend/Dockerfile` en dos etapas (golang:1.27.4 → distroless nonroot,
  imagen de 15.5 MB) y `.env.example`.
- **Scripts:** `scripts/servicios/` (`.sh`, `.command`, `.ps1`) y `.vscode/tasks.json`.
- **Documentación:** ADR-0018, [servicios.md](../desarrollo/entorno/servicios.md), y las secciones «Estructura» y
  «Comandos» de `CLAUDE.md`.
- **Revisión (`/revisar`):** 5 hallazgos, todos corregidos en la misma sesión: `.env` se leía ejecutándolo como shell
  (una URL con `&` quedaba vacía); con `go run` la API escuchaba en toda la red (ahora `HOST=127.0.0.1`); `go.sum` no
  se copiaba en el Dockerfile; la tarea de VS Code no detectaba cuándo estaba lista; y `Config` habría escrito la
  contraseña de la base en los logs (ahora se oculta con `LogValue`).

## Decisiones

- **Formateador de TypeScript:** Prettier + ESLint, no Biome (ADR-0018).
- **Puerto de la API: 8090** (8080 lo usa cargo-3d); PostgreSQL en 5434.
- **La API escucha en `127.0.0.1` por omisión;** la imagen de Docker usa `0.0.0.0` y Compose publica solo en `127.0.0.1`.
- **Regla de Docker sobre la caché de build:** `docker builder prune -f` solo si no había caché de otros proyectos; si
  la había, se reporta y se pregunta. La caché creció de 1.18 GB a 2.72 GB y Benjamín decidió **dejarla** para acelerar
  la construcción en la sesión 0.1.4.
- La imagen `postgres:19.0` no se borra con `down --rmi all` después de `detener.sh`; se borra a mano si no existía antes
  (regla 3 de Docker en `CLAUDE.md`).

## Verificación

- `gofmt -l backend` vacío; `go vet` y `go test ./backend/...` sin errores (pruebas de tabla en `config` y `httpapi`).
- `pnpm lint`, `test` y `build` pasan (Turbo avisa que aún no hay tareas, esperado); `pnpm format:check` y
  `mdbook build docs` sin errores.
- `curl localhost:8090/health` responde con `go run`, con el binario compilado y dentro de Docker; `POST` da 405; el
  apagado limpio sale con código 0 con Ctrl+C y con SIGTERM.
- Docker probado en el proyecto `umami-test`: imágenes, volúmenes y contenedores quedaron igual que al inicio.
- **No verificado:** los scripts `.ps1` (Windows) y la tarea de VS Code dentro del propio editor (P-017).

## Pendientes

- Cerrado: P-009.
- Nuevos: P-017, P-019 (Benjamín); agendado P-018.
