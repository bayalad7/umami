# ADR-0020: Herramientas del primer paquete de TypeScript

- **Estado:** Aceptado — sesión 0.2.4
- **Fecha:** 2026-11-27

## Contexto

`packages/ui` es el primer paquete de TypeScript del monorepo. Tiene que compilarse, probarse y revisarse en local y en
el CI, y las decisiones que se tomen aquí las repetirán `packages/domain`, `packages/api-client` y las apps. ADR-0007
fijó React y Vite; ADR-0010, Tailwind, React Aria y Lucide; ADR-0018, Prettier y ESLint. Faltaba elegir la versión de
TypeScript, cómo se compila un paquete, con qué se prueba y cómo se arma el bundle del Design System.

## Decisión

1. **TypeScript 6.0.3**, no la 7.0.2. typescript-eslint 8.74 (la última) declara compatibilidad con TypeScript
   «desde 4.8.4 hasta antes de 6.1»; sus reglas que usan tipos dependen de la API interna del compilador, que la 7
   (reescrita en Go) cambió. Se revisa cuando typescript-eslint anuncie soporte (P-027).
2. **Compilación de paquetes con `tsc`** (`tsconfig.build.json` → `dist/`: JavaScript y `.d.ts`). El CSS se entrega
   como fuente (`@umami/ui/styles.css`) y lo procesa el Tailwind de cada app. Sin empaquetador para la librería.
3. **Pruebas con Vitest 5 + Testing Library + jsdom.** Las pruebas buscan los elementos por papel y nombre
   accesible, como lo haría un lector de pantalla.
4. **ESLint 10 con typescript-eslint en modo `strictTypeChecked`** y las reglas de `react-hooks`. **Sin
   `eslint-plugin-jsx-a11y`**: no es compatible con ESLint 10; la accesibilidad la cubren React Aria y las pruebas
   por papel y nombre.
5. **`pnpm lint` del paquete también corre** `scripts/contrast.mjs` y `scripts/tokens.mjs --check`: si un color rompe
   el contraste o un archivo generado queda viejo, el CI falla.
6. **Objetivo de CSS de los navegadores mínimos del ADR-0019** (`cssTarget` en Vite: Chrome 123, Edge 123,
   Firefox 120, Safari 17.5). Con un objetivo más viejo, Lightning CSS convierte `light-dark()` en variables que se
   resuelven en la raíz y los temas por elemento (`data-theme`) dejan de funcionar; se comprobó en el navegador.
7. **Bundle del Design System con React 19 adentro** (`scripts/design-system.mjs`, Vite en modo librería IIFE):
   React 19 ya no publica la versión UMD que el Design System carga por omisión.
8. **Versiones exactas** (sin `^`) y **respeto de la espera de pnpm** para versiones recién publicadas
   (`minimumReleaseAge`): no se agregan excepciones; si la última versión salió hace menos de un día, se usa la
   anterior. Así quedaron ESLint 10.15.0 y Lucide 1.77.0 (las de hoy, 10.16.0 y 1.82.0, se publicaron el mismo día).

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **TypeScript 6.0.3 (elegida)** | Todo oficialmente compatible | Compila más lento que la 7; habrá que migrar |
| TypeScript 7 + la 6 solo para ESLint | Compilación rápida y lint completo | Dos versiones que pueden discrepar |
| TypeScript 7 sin reglas de tipos en ESLint | Una sola versión, la más nueva | Se pierde la mitad del valor de ESLint estricto |
| **`tsc` para el paquete (elegida)** | Simple; los tipos salen solos | No minifica (no hace falta: lo hace cada app) |
| Vite en modo librería para el paquete | Un solo archivo | Otra configuración; los tipos aparte |
| **Vitest + jsdom (elegida)** | Comparte la configuración de Vite; rápido | jsdom no pinta: lo visual se revisa en la vista previa |
| Vitest en modo navegador real | Más fiel | Necesita un navegador en el CI; más lento |
| Agregar `minimumReleaseAgeExclude` | La última versión de todo | Salta la protección contra paquetes comprometidos recién publicados |

## Consecuencias

- **Positivas:**
  - El CI corre lint, pruebas y build reales del paquete.
  - Contraste y archivos generados se revisan solos.
  - La vista previa y el Design System salen del mismo código.
- **Negativas / costos:**
  - Migrar a TypeScript 7 más adelante (P-027).
  - Cada app tiene que copiar el `cssTarget` (está en `packages/ui/README.md`).
  - El bundle del Design System pesa unos 264 KB porque lleva React.
- **Qué tendríamos que hacer para revertirla:**
  - Cambiar versiones en `packages/ui/package.json`.
  - Los scripts de compilación y prueba están en el mismo archivo.
