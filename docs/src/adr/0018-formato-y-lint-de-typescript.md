# ADR-0018: Prettier para formato y ESLint para revisión de TypeScript

- **Estado:** Aceptado — sesión 0.1.3
- **Fecha:** 2026-11-27

## Contexto

Las apps y paquetes de TypeScript necesitan un formato único (para que los diffs solo muestren cambios reales) y
una revisión estática que atrape errores de React (reglas de hooks) y de tipos. Las pantallas usan muchas clases de
Tailwind de Umami UI (ADR-0010), y su orden afecta qué tan fácil es leerlas y revisarlas.

## Decisión

- **Prettier 3** formatea todo lo que no es Go ni Markdown (TypeScript, JSON, YAML, CSS), con
  `.prettierrc.json` en la raíz: ancho 100, comillas simples, punto y coma, coma final.
- **ESLint** revisa el código de TypeScript y React. Se instala con el primer paquete de TypeScript (sesión 0.2.4),
  junto con `prettier-plugin-tailwindcss` (plugin oficial de Tailwind que ordena las clases).
- Go sigue con `gofmt`; Markdown se escribe a mano (está en `.prettierignore`).
- Versiones fijadas: Prettier 3.10.1 (2026-11-27).

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Prettier + ESLint (elegida)** | Lo más usado; plugin oficial de Tailwind para ordenar clases; reglas maduras para React y TanStack; ya se usó en umami-antiguo | Dos herramientas y más dependencias; más lento que Biome |
| Biome | Una sola herramienta muy rápida para formato y revisión | Ordenar clases de Tailwind y las reglas de React todavía son parciales; menos plugins |
| Solo ESLint con reglas de estilo | Una herramienta | Las reglas de estilo de ESLint están en desuso; formatear no es su trabajo |

## Consecuencias

- **Positivas:** formato automático y sin discusiones; el editor formatea al guardar; las clases de Tailwind
  quedan siempre en el mismo orden.
- **Negativas:** dos configuraciones que mantener.
- **Revertir:** Biome puede leer la configuración de Prettier y migrar; se cambia con un ADR nuevo.
