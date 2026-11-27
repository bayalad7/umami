# Umami

Sistema de operación para restaurantes en México: pedidos en línea, punto de venta, cocina y barra, caja,
reparto, facturación CFDI 4.0 e integración con plataformas de reparto. Una sola API en Go y pantallas en
TypeScript para web, escritorio y móvil.

> **Umami** es el quinto sabor básico: sabroso, profundo y persistente. Así queremos que se sienta el servicio.

Primer cliente: **Mariscos El Machín** (piloto).

## Estado

Fase 0 — cimientos. Ver [`CLAUDE.md`](CLAUDE.md) (sección «Estado») y el [plan de trabajo](docs/src/plan.md).

## Documentación

Toda la documentación vive en `docs/` (mdBook, en español):

```bash
mdbook serve docs --open
```

| Documento | Para qué |
|---|---|
| [Plan de trabajo](docs/src/plan.md) | Fases, sprints y criterios de terminado |
| [Prompts por sesión](docs/src/prompts.md) | El prompt de cada sesión de trabajo con Claude Code |
| [Pendientes](docs/src/pendientes.md) | Todo lo que quedó abierto |
| [Decisiones (ADR)](docs/src/adr/) | Por qué se eligió cada parte del stack |
| [Arquitectura](docs/src/conceptos/arquitectura.md) | Cómo encajan web, escritorio, móvil y API |
| [Operación](docs/src/conceptos/operacion.md) | Roles, modalidades y canales |

## Stack

Go (API, tiempo real y trabajos) · PostgreSQL · OpenAPI + AsyncAPI · React + Vite + TanStack ·
Wails v3 (escritorio) · Expo (móvil) · Tailwind CSS v4 + React Aria (sistema de diseño Umami UI) ·
Docker · GitHub Actions. Detalle y razones en `docs/src/adr/`.

## Cómo se trabaja

Sesiones cortas con Claude Code, una meta por sesión, todo en `develop`. Ver
[Flujo con Claude Code](docs/src/desarrollo/flujo/claude-code.md).
