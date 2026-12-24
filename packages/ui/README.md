# @umami/ui

El sistema de diseño de Umami en código: tokens, marca y componentes de presentación (ADR-0010, ADR-0019,
ADR-0020). La guía de uso para quien diseña o arma pantallas está en `docs/src/ux/sistema-diseno.md` y en el
Design System «Umami UI» de claude.ai.

## Cómo se usa en una app

```css
/* CSS principal de la app: Tailwind + tokens de Umami + las utilidades de Umami (bg-ink, text-lg…). */
@import '@umami/ui/styles.css';
```

```tsx
import { Button, Money, StatusBadge } from '@umami/ui';

<Button onPress={cobrar} isPending={cobrando}>Cobrar $1 250.00</Button>
<StatusBadge status="ready" />
<Money cents={125000} className="text-5xl font-bold" />
```

**Obligatorio en el `vite.config.ts` de cada app:**

```ts
build: { cssTarget: ['chrome123', 'edge123', 'firefox120', 'safari17.5'] }
```

Sin esto, el minificador de CSS convierte `light-dark()` en variables que se resuelven en la raíz de la página, y
un panel con `data-theme="light"` dentro de una página oscura se ve oscuro. Son los navegadores mínimos del ADR-0019.

**Temas por contenedor:** si un elemento lleva `data-theme`, ponle también `text-ink` (y su fondo). El color del
texto se hereda ya calculado desde `<body>` y, sin eso, un panel claro dentro de una página oscura muestra texto claro.

Para React Native (Expo) no hay CSS: se usan los datos de `src/tokens.ts` (`colors`, `text`, `space`, `radius`,
`touch`), con colores en hexadecimal por tema.

**Solo los tokens, sin componentes:** `import { colors } from '@umami/ui/tokens'` trae esos mismos datos sin React ni
CSS. Lo usa la configuración de Vite de `apps/web` para los colores del manifiesto de la PWA, que corre en Node.

**El anillo de foco:** `focusRing` (para elementos de React Aria) y `focusRingNative` (para un elemento HTML común,
como un enlace del router) dan las clases del foco de Umami; así un enlace se marca igual que un botón.

## Qué hay aquí

| Ruta | Qué es | ¿Se edita a mano? |
|---|---|---|
| `src/styles/tokens.css` | **Fuente única** de colores, tipografía, espacio, radios, sombras y tamaños | Sí |
| `src/styles/theme.css` | Lo que importan las apps: Tailwind + tokens + el puente | No: lo genera `scripts/tokens.mjs` |
| `src/styles/tailwind-theme.css` | El puente: qué utilidades de Tailwind existen y a qué token apuntan | No: generado |
| `src/tokens.ts` | Los tokens como datos de TypeScript, para Expo | No: generado |
| `src/fonts/` | Atkinson Hyperlegible Next (woff2) y su licencia `OFL.txt` | No |
| `src/brand/` | Isotipo, logotipo (horizontal y apilado), favicons e ícono de app (SVG y PNG) | No: el logotipo lo genera `scripts/logotipo.py` |
| `src/logotype-paths.ts` | Los trazos del nombre para `<Logo>` | No: lo genera `scripts/logotipo.py` |
| `src/*.tsx` | Componentes: `Button`, `IconButton`, `StatusBadge` y `LateBadge`, `Money`, `Logo`, `Icon`; controles `TextField`, `ChoiceGroup` y `Choice`, `Stepper`, `PinPad`; piezas de pantalla `Card` y `SectionTitle`, `SumRow`, `BottomBar`, `DishTile` | Sí |
| `src/focus.ts` | El anillo de foco que comparten todos los componentes que se pueden tocar | Sí |
| `src/*.test.ts(x)` | Pruebas (Vitest + Testing Library) | Sí |
| `preview/` | Vista previa de todos los componentes en los tres temas | Sí |
| `design-system/project/` | Archivos del Design System «Umami UI» de claude.ai (README, guías, vistas previas) | Sí; `tokens.json` es generado |
| `design-system/bundle-*` | Entrada del bundle del Design System | Sí |
| `scripts/` | `contrast.mjs`, `tokens.mjs`, `design-system.mjs` y `lib/` | Sí |

## Comandos

```bash
pnpm --filter @umami/ui lint            # ESLint + tipos + contraste + archivos generados al día
pnpm --filter @umami/ui test            # pruebas
pnpm --filter @umami/ui build           # dist/ (JS + tipos) y la vista previa en dist/preview/
pnpm --filter @umami/ui preview         # vista previa en modo desarrollo (http://localhost:5173)
pnpm --filter @umami/ui tokens          # regenera theme.css, tailwind-theme.css, tokens.ts y tokens.json
pnpm --filter @umami/ui design-system   # arma el bundle del Design System en dist/design-system/
```

## Cambiar un token

1. Edita `src/styles/tokens.css`.
2. `pnpm --filter @umami/ui tokens` para regenerar lo que depende de él.
3. `pnpm --filter @umami/ui lint`: el contraste tiene que seguir pasando (155 parejas en los tres temas).
4. Si cambió algo visible, publica de nuevo `design-system/project/tokens.json` en el Design System.

## Agregar un componente

1. Su archivo en `src/`, con TSDoc («Cómo funciona» y «Por qué así») y solo tokens (nada de colores a mano).
2. Exportarlo en `src/index.ts`, probarlo en `src/components.test.tsx` (o en `src/controls.test.tsx` si es un control o
   una pieza de pantalla) y mostrarlo en `preview/main.tsx`.
3. En el Design System: `design-system/project/components/<Nombre>/README.md` y `preview.html`, su tipo en
   `components/index.d.ts`, y agregarlo a `COMPONENTS` en `scripts/design-system.mjs` y a `design-system/bundle-entry.tsx`.
