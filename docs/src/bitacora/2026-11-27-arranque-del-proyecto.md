# 27 nov 2026 · Arranque del proyecto

**Sesión:** Fuera del plan · **Área:** docs

## Qué se hizo

- Análisis de `bayalad7/el-machin` (app de pedidos en uso), `bayalad7/umami-antiguo` (POS en Laravel + MariaDB) y la
  metodología de `bayalad7/cargo-3d` (rama `develop`). Resultado en `analisis/`.
- Propuesta de stack en 17 ADR (estado «Propuesto»): monorepo, Go, PostgreSQL, lógica en Go, OpenAPI + AsyncAPI,
  WebSocket + River, React + Vite + TanStack, Wails v3, Expo, Umami UI, multiempresa con RLS, centavos enteros,
  UUIDv7 e idempotencia, ramas, Docker, idioma y versiones.
- Documentación base: `CLAUDE.md`, `README.md`, `CHANGELOG.md`, plan de 5 fases, biblioteca de prompts por sesión
  (fases 0 y 1 a detalle; 2 y 3 en resumen), pendientes, conceptos (visión, arquitectura, operación, glosario),
  brief de marca, convenciones y flujo con Claude Code.
- Skills y agente de Claude Code adaptados de cargo-3d.
- Repositorio: el proyecto anterior se renombró a `bayalad7/umami-antiguo` y Umami se subió a `bayalad7/umami`
  (público) con `main` y `develop`, igual que cargo-3d.

## Decisiones

- El orden de las fases pone primero los pedidos en línea (reemplazo de el-machin) y después el punto de venta.
- El stack queda como propuesta hasta la sesión 0.1.1 (P-001).

## Verificación

- `mdbook build docs` sin errores.

## Pendientes

- P-001, P-003 a P-008: abiertos al arranque.
- P-002: cerrado (repositorio `bayalad7/umami` con `main` y `develop`).
