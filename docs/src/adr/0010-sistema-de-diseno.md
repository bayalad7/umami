# ADR-0010: Sistema de diseño Umami UI en `packages/ui`

- **Estado:** Aceptado (se construye en el sprint 0.2) — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Cinco tipos de pantalla (cliente, mesero, cocina, caja, administración) en tres plataformas deben sentirse como un
solo producto, y el personal las usa de pie, con prisa, con las manos ocupadas o mojadas. La accesibilidad y el
tacto importan más que en una app de oficina.

## Decisión

`packages/ui` (`@umami/ui`) con:

- **Tokens** en `tokens.css` como fuente única (color por función, tipografía, espacios, radios, sombras,
  estados de operación), consumidos por **Tailwind CSS v4** con las paletas por omisión desactivadas.
- Componentes construidos sobre **React Aria Components** (accesibilidad, teclado y eventos táctiles consistentes
  en tablets y pantallas táctiles), estilizados con los tokens.
- Íconos **Lucide**. Logo y marca en `packages/ui/src/brand/`.
- Para móvil, los tokens se exportan también como objeto de TypeScript.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Tailwind v4 + React Aria + tokens propios (elegida)** | Interacciones táctiles y accesibilidad resueltas; aspecto 100 % propio | Más trabajo inicial que copiar componentes |
| shadcn/ui (usado en umami) | Rápido para arrancar | Aspecto genérico; basado en Radix, menos cuidadoso con tacto |
| MUI / Ant Design | Muchos componentes | Aspecto difícil de personalizar; pesado |

## Consecuencias

- **Positivas:** una marca coherente en todas las plataformas; cambiar el aspecto no toca la lógica.
- **Negativas:** construir los componentes; se hace por necesidad, no todos de golpe.
- **Revertir:** los componentes son de presentación; se pueden reemplazar uno por uno.
