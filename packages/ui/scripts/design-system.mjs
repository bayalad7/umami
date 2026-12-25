// design-system.mjs — arma el bundle de componentes del Design System «Umami UI» (sesión 0.2.4, ADR-0020).
//
// Uso:   pnpm --filter @umami/ui design-system
// Sale:  dist/design-system/components/bundle.js y bundle.css, listos para publicar en el Design System junto con
//        los archivos de design-system/project/ (README, vistas previas, tokens.json).
//
// Cómo funciona:
// 1. Vite empaqueta design-system/bundle-entry.tsx en UN script clásico (formato IIFE) que asigna
//    `window.UmamiUI = { React, createRoot, Button, … }`. React va adentro (React 19 no tiene versión UMD).
// 2. El CSS de las utilidades que usan los componentes sale aparte (bundle.css). Se le agregan los tamaños de letra
//    y pesos de tokens.css, que el Design System no publica como variables.
// 3. Revisa las reglas del formato: la primera línea declara los componentes, y el script no puede contener
//    «</script» ni «<!--» (la página lo mete dentro de una etiqueta <script>).
//
// Por qué así: el bundle se GENERA desde el código del paquete; no se escribe a mano ni se guarda en git (vive en
// dist/, como todo lo compilado).

import { mkdirSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { build } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';
import { packageRoot, readTokens } from './lib/tokens-css.mjs';

const out = resolve(packageRoot, 'dist/design-system/components');
const tmp = resolve(packageRoot, 'dist/design-system/.vite');

// Los componentes que se declaran en el encabezado del bundle (mismo orden que en el Design System).
const COMPONENTS = [
  'Button',
  'IconButton',
  'StatusBadge',
  'LateBadge',
  'TextField',
  'ChoiceGroup',
  'Choice',
  'Stepper',
  'RepeatChoiceGroup',
  'RepeatChoice',
  'PinPad',
  'Select',
  'Switch',
  'TextArea',
  'MoneyField',
  'ConfirmDialog',
  'Sheet',
  'Card',
  'SectionTitle',
  'SumRow',
  'BottomBar',
  'DishTile',
  'Money',
  'Logo',
  'Icon',
];

// 1. Empaquetar con Vite en modo librería, formato IIFE (función que se ejecuta sola y deja el resultado en window).
await build({
  configFile: false,
  logLevel: 'warn',
  plugins: [react(), tailwindcss()],
  // React necesita saber que es producción para quitar sus revisiones de desarrollo.
  define: { 'process.env.NODE_ENV': JSON.stringify('production') },
  build: {
    outDir: tmp,
    emptyOutDir: true,
    // Navegadores mínimos del ADR-0019 (ver preview/vite.config.ts: así light-dark() queda nativo).
    cssTarget: ['chrome123', 'edge123', 'firefox120', 'safari17.5'],
    lib: {
      entry: resolve(packageRoot, 'design-system/bundle-entry.tsx'),
      name: 'UmamiUI',
      formats: ['iife'],
      fileName: () => 'bundle.js',
    },
  },
});

// 2. Leer lo que produjo Vite.
let js = readFileSync(resolve(tmp, 'bundle.js'), 'utf8');
const cssFile = readdirSync(tmp).find((f) => f.endsWith('.css'));
if (cssFile === undefined) throw new Error('Vite no produjo el CSS del bundle');
let css = readFileSync(resolve(tmp, cssFile), 'utf8');

// Reglas del formato del Design System: el bundle se mete en una etiqueta <script>; estas secuencias la romperían.
// Dentro de textos de JavaScript, «\x3C» es el mismo carácter «<», así que reemplazarlo no cambia lo que hace el código.
js = js.replaceAll('</script', '\\x3C/script').replaceAll('<!--', '\\x3C!--');
if (/<\/script|<!--/i.test(js)) throw new Error('El bundle todavía contiene </script o <!--');

const header = `/* @ds-bundle: ${JSON.stringify({ format: 4, namespace: 'UmamiUI', components: COMPONENTS.map((name) => ({ name })) })} */\n`;

// Tamaños de letra y pesos: el Design System publica la tipografía como estilos, no como variables (--text-lg…).
const { vars } = readTokens();
const typeVars = Object.entries(vars)
  .filter(([k]) => k.startsWith('text-') || k.startsWith('font-weight-'))
  .map(([k, v]) => `  --${k}: ${v};`)
  .join('\n');
css = `/* Umami UI — utilidades de los componentes. GENERADO por scripts/design-system.mjs. */\n:root {\n${typeVars}\n}\n${css}`;
if (/<\/style/i.test(css)) throw new Error('El CSS del bundle contiene </style');

mkdirSync(out, { recursive: true });
writeFileSync(resolve(out, 'bundle.js'), header + js);
writeFileSync(resolve(out, 'bundle.css'), css);
console.log(
  `bundle.js ${(js.length / 1024).toFixed(0)} KB · bundle.css ${(css.length / 1024).toFixed(0)} KB → ${out}`,
);
