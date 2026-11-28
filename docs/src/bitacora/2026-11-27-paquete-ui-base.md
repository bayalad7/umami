# 27 nov 2026 · Paquete @umami/ui base

**Sesión:** 0.2.4 · **Área:** ui, docs, infra

## Qué se hizo

- Primer paquete de TypeScript del monorepo: `packages/ui` (`@umami/ui`), con `package.json` de versiones exactas,
  `tsconfig` estricto, Tailwind v4, ESLint 10 con typescript-eslint `strictTypeChecked` y `react-hooks`,
  Vitest + Testing Library + jsdom, y `prettier-plugin-tailwindcss` en la raíz (cierra P-018).
- Componentes de presentación sobre React Aria Components: `Button`, `IconButton`, `StatusBadge`, `Money`, `Logo`
  (solo el isotipo, por P-025) e `Icon` con el vocabulario `appIcons`; más `formatMoney` y `cx`. Comentados al nivel
  máximo, con los conceptos de TypeScript y React explicados la primera vez que aparecen.
- `scripts/tokens.mjs` genera desde `tokens.css`: el puente con Tailwind (`tailwind-theme.css` y `theme.css`),
  `src/tokens.ts` con colores en hexadecimal por tema para Expo, y el `tokens.json` del Design System. Con `--check`
  falla si algo quedó viejo. `contrast.mjs` y `tokens.mjs --check` corren dentro de `pnpm lint` (cierra P-026).
- Vista previa con Vite de todos los componentes en los tres temas (`preview/`); revisada en el navegador.
- Design System «Umami UI» de claude.ai: se sumaron los seis componentes (README, vista previa y bundle con React 19,
  que arma `scripts/design-system.mjs`). Sus archivos fuente viven ahora en `packages/ui/design-system/`.
- ADR-0020 (herramientas de TypeScript), versiones exactas en el ADR-0017, README del paquete y sección
  «Componentes» en `ux/sistema-diseno.md`.
- `/revisar` encontró seis puntos (ningún bloqueante); se corrigieron todos:
  - el anillo de foco del teclado no se dibujaba (`outline-none` deja el estilo en «ninguno» en Tailwind v4);
  - el hover del botón principal bajaba el contraste del tema claro a cerca de 3.6:1: se crearon `accent-hover` y
    `error-hover`, que se alejan de su tinta, y el script los revisa (155 parejas);
  - el botón «peligro» pasó de `status-cancelled` a `error`; `Money` muestra «—» si recibe un importe inválido;
  - `tailwindcss` quedó como requisito del paquete y el README del Design System explica el `cssTarget`.

## Decisiones

- **TypeScript 6.0.3**, no la 7 (decisión de Benjamín): typescript-eslint 8.74 solo soporta hasta antes de la 6.1.
- **Sin `eslint-plugin-jsx-a11y`** (no soporta ESLint 10); la accesibilidad la cubren React Aria y las pruebas por rol.
- **Versiones exactas y sin excepciones de `minimumReleaseAge`:** pnpm agregó solas tres excepciones para paquetes
  publicados hoy; se quitaron y se usaron ESLint 10.15.0 y Lucide 1.77.0 (las de hoy son 10.16.0 y 1.82.0).
- **`cssTarget` de Vite a los navegadores del ADR-0019** en toda app que use `@umami/ui`: si no, Lightning CSS convierte
  `light-dark()` y los temas por elemento (`data-theme`) dejan de funcionar. Está en el README del paquete.
- **El bundle del Design System lleva React 19 adentro** porque React 19 no publica versión UMD.
- `money.ts` se renombró a `format-money.ts`: en macOS chocaba con `Money.tsx` (el disco no distingue mayúsculas).
- La vista rápida anterior (`docs/src/ux/sistema/index.html`) quedó como está, sin actualizar.

## Verificación

- `pnpm turbo run lint test build`: 3 tareas reales en verde. 35 pruebas. ESLint probado con un archivo con errores a
  propósito. Contraste: 155 de 155 parejas. `pnpm format:check` y `mdbook build docs` sin errores.
- El foco con teclado se comprobó en el navegador con el marcado real de los botones.
- **Falta confirmar:** el job de TypeScript del CI con tareas reales, que solo se ve después del push de Benjamín.

## Pendientes

- Cerrados: P-018 y P-026.
- Nuevo: P-027 (migrar a TypeScript 7 cuando typescript-eslint la soporte).
- P-025 (logotipo con el nombre) pasó a la 1.3.1, con P-003 de Benjamín como requisito.
- Por decidir: borrar o no la vista rápida anterior (`docs/src/ux/sistema/index.html` y su artifact).
