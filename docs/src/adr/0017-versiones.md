# ADR-0017: Última versión estable de cada tecnología, fijada a propósito

- **Estado:** Propuesto
- **Fecha:** 2026-11-27

## Contexto

Empezamos desde cero: no hay razón para arrancar con versiones viejas, pero una actualización accidental puede
romper la caja un viernes en la noche.

## Decisión

- Al crear cada pieza se usa la **última versión estable** (Go, Node LTS, PostgreSQL, React, Vite, Tailwind,
  Wails, Expo…), verificada en ese momento en la página oficial.
- Las versiones se **fijan** (`go.mod`, `pnpm-lock.yaml`, etiqueta exacta de imagen Docker) y se registran en
  `docs/src/desarrollo/entorno/instalacion.md`. Se actualizan a propósito, con prueba, una vez por fase.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Última estable fijada (elegida)** | Moderno y predecible | Revisar actualizaciones de forma periódica |
| Rangos flexibles (`^`) | Parches automáticos | Cambios sorpresa |

## Consecuencias

- **Positivas:** sin sorpresas en producción.
- **Negativas:** una sesión de actualización por fase.
- **Revertir:** no aplica.
