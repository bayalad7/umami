# 27 nov 2026 · Cierre del sprint 0.1

**Sesión:** 0.1.5 · **Área:** docs, infra

## Qué se hizo

Se revisó el checklist del sprint 0.1 (Stack, entorno y monorepo) contra el repositorio. Todas las tareas tienen
evidencia:

| Tarea | Evidencia |
|---|---|
| ADR 0001 a 0017 revisados y aceptados | 18 de 18 ADR en «Aceptado» (el 0018 se sumó en la 0.1.3); P-001 cerrado |
| Repositorio con `main` y `develop` | Ramas `develop` y `main` en GitHub, `main` por omisión; P-002 cerrado |
| Entorno instalado y verificado | `desarrollo/entorno/instalacion.md` con versiones fijadas y verificación; `.nvmrc` |
| Esqueleto del monorepo | `go.work`, `backend/` con `/health` y pruebas, `package.json`, `pnpm-workspace.yaml`, `turbo.json`, `docker-compose.yml`, `.env.example`, `scripts/servicios/` |
| CI en GitHub Actions | `ci.yml` y `release.yml`; ejecuciones 46086620416 y 46087576198 en `success` |

## Mediciones

- **Pruebas de Go:** 6 funciones de prueba, 25 casos contando subpruebas; todas pasan.
- **Cobertura:** `internal/platform/config` 100 %, `internal/httpapi` 88.9 %, `cmd/api` 0 % (arranque y apagado
  limpio probados a mano, sin prueba automática).
- **Código:** 591 líneas de Go en `backend/` (comentarios en nivel máximo).
- **Imagen de la API:** 15.5 MB (distroless, usuario `nonroot`).
- **CI:** unos 2 minutos con todos los jobs (Docker, el más largo: 87 s).
- **Paquetes web:** todavía no hay.
- **Dependabot:** 0 alertas.

## Revisión con Benjamín

- **Go:** cómodo con el código del sprint (configuración, `/health`, apagado limpio con goroutines y canales). El nivel
  de comentarios sigue en **máximo** porque vienen conceptos nuevos (pgx, transacciones, RLS).
- **TypeScript:** se explicará **igual que Go** (casi cada línea al inicio) desde el primer paquete, en la sesión 0.2.4.
- **Ritmo:** realista; el plan y las duraciones se quedan igual.

## Decisiones

- Ajustes al sprint 0.2 con lo aprendido:
  1. La 0.2.1 puede empezar con P-003 abierto, pero la 0.2.2 (logo) necesita P-003 resuelto.
  2. El CI revisa también el formato de los archivos HTML (propuestas de logo y bocetos).
  3. La 0.2.4 fija las versiones de React, Tailwind, Vitest y ESLint, quita el `.gitkeep` y termina solo cuando el job
     de TypeScript del CI corre tareas reales.
  4. Los bocetos de la 0.2.5 viven en `docs/src/ux/bocetos/`, no en `packages/ui`.
- Protección de `main` en GitHub: se revisa antes de `v0.1.0` (P-021).

## Verificación

- `gofmt -l backend` vacío; `go vet` y `go test ./backend/...` sin errores; `pnpm lint/test/build`, `pnpm format:check`
  y `mdbook build docs` sin errores; `actionlint` sin hallazgos tras el cambio de `ci.yml`.

## Pendientes

- Nuevo: P-021 (decisión sobre la protección de `main`).
- Abiertos de Benjamín: P-003 (bloquea la 0.2.2) y P-015.
