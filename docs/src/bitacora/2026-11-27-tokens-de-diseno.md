# 27 nov 2026 · Tokens de diseño

**Sesión:** 0.2.3 · **Área:** ui, docs

## Qué se hizo

- **P-022:** se revisaron en un navegador los sitios de Soft Restaurant, Parrot, Poster, Toast y Loyverse; los
  colores reales quedaron en `ux/referentes.md`. Quedan sin verificar el «Powered by» de las webs de pedidos y las
  reseñas de Capterra y G2.
- **Propuesta** de paleta, estados, tipografía y medidas, revisada en un artifact temporal (borrado al aprobarse).
  Se compararon cuatro fuentes con fontTools: licencia, cifras tabulares y caracteres del español.
- Se crearon en `packages/ui/`:
  - `src/styles/tokens.css`: colores en OKLCH con `light-dark()`, tres temas (claro, oscuro y cocina de alto contraste),
    seis estados de operación y cuatro del sistema, tipografía, espacio, radios, sombras, tamaños táctiles y anchos.
  - `src/fonts/`: Atkinson Hyperlegible Next 2.001 (woff2 recortado de 32 KB) y su `OFL.txt`.
  - `scripts/contrast.mjs`: comprueba 149 parejas texto/fondo leyendo el CSS real; sale con error 1 si una falla.
- ADR-0019 (tokens en OKLCH y tipografía), secciones Color, Estados, Tipografía y Espacio en `ux/sistema-diseno.md`.
- `/revisar` encontró cinco puntos (ningún bloqueante); se corrigieron todos:
  - **Error real:** los estados del sistema (éxito, aviso, error, información) usaban los colores del tema oscuro
    dentro del tema de cocina, porque un `var()` se resuelve donde se declara. Se movieron a `:root, [data-theme]`,
    se comprobó en el navegador y el script ahora revisa también esos alias.
  - Versiones de navegador del ADR comprobadas en MDN; nota sobre la licencia de la fuente recortada.
  - El sistema no aparecía en claude.ai → Design systems: se creó **«Umami UI»** con el tipo Design System
    (manual de marca, `tokens.json` generado de `tokens.css`, fuente, isotipo y portada).

## Decisiones

- **Tipografía:** Atkinson Hyperlegible Next, alojada en el repo (no de Google Fonts). Alternativa: Inter.
- **Excepción de contraste, aprobada por Benjamín:** en claro, el borde del sólido ámbar de «retrasado» no llega a 3:1;
  su texto oscuro (≥ 4.5:1) da el estado.
- «Cancelado» queda a 33° de tono de la pitaya; «retrasado» es ámbar.
- El **Design System «Umami UI»** es ahora el artifact oficial (<https://claude.ai/artifact/3umCWy53X7FoAokvc3ZuP1>).
  La página HTML anterior queda como vista rápida, sin actualizar. Manda `tokens.css`.
- El artifact temporal de la propuesta se borró a petición de Benjamín.

## Verificación

- `node packages/ui/scripts/contrast.mjs`: 149 de 149 parejas pasan; probado con un color malo a propósito.
- `pnpm format:check` y `mdbook build docs` sin errores. No hubo Go ni contratos.
- Un solo hallazgo se confirmó con una prueba en el navegador (alias de cocina antes y después del arreglo).

## Pendientes

- Cerrado: P-022.
- Nuevo: P-026 (agendado en la 0.2.4): contraste en el CI, tokens en TypeScript con hexadecimal para Expo y generador del
  Design System dentro del repo.
- P-025 (logotipo con el nombre) sigue abierto y depende de P-003 (de Benjamín).
- Pendiente de decidir: borrar o no la vista rápida anterior (`docs/src/ux/sistema/index.html` y su artifact).
