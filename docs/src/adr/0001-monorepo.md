# ADR-0001: Monorepo con Go workspace, pnpm y Turborepo

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Umami tendrá un backend en Go y cuatro apps en TypeScript (web del personal, web de pedidos, escritorio y móvil)
que comparten contrato, cliente de la API, lógica sin pantalla y sistema de diseño. Lo trabaja una sola persona.
Si cada pieza vive en su propio repositorio, un cambio de la API obliga a coordinar varios repositorios y versiones.

## Decisión

Un solo repositorio `umami` con: `backend/` (módulo de Go, unido con `go.work`), `apps/*` y `packages/*` (pnpm
workspaces) y Turborepo para correr `lint`, `test` y `build` solo en lo que cambió. `contracts/` en la raíz,
independiente del lenguaje.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Monorepo Go + pnpm + Turborepo (elegida)** | Un cambio de contrato, backend y pantallas va en un solo commit; mismo esquema que cargo-3d | Hay que aprender dos herramientas de workspace |
| Un repositorio por app | Cada uno es simple | Versionar el cliente de la API entre repos; cambios atómicos imposibles |
| Nx | Muy completo | Más configuración y más conceptos de los que hacen falta |

## Consecuencias

- **Positivas:** un solo `git pull`, un solo CI, el compilador detecta en todas las apps un cambio del contrato.
- **Negativas:** el CI tiene que saber qué partes cambiaron (Turborepo y filtros de rutas lo resuelven).
- **Revertir:** cada carpeta de `apps/` y `packages/` se puede extraer a su propio repositorio.
