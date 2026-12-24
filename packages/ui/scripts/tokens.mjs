// tokens.mjs — genera, a partir de tokens.css, todo lo que depende de él (ADR-0019, P-026).
//
// Uso:   node packages/ui/scripts/tokens.mjs           escribe los archivos generados
//        node packages/ui/scripts/tokens.mjs --check   no escribe: falla (sale con 1) si alguno está desactualizado
//        (el modo --check corre dentro de `pnpm --filter @umami/ui lint` y, por lo tanto, en el CI)
//
// Archivos que genera:
// 1. src/tokens.ts — los tokens como objeto de TypeScript, con colores en HEXADECIMAL por tema y medidas en píxeles,
//    para React Native (Expo), que no entiende OKLCH, light-dark() ni rem.
// 2. src/styles/tailwind-theme.css y theme.css — el puente con Tailwind CSS v4: qué utilidades existen (bg-ink,
//    text-lg, rounded-md…) apuntando a las variables de tokens.css, y apaga sus paletas por omisión.
// 3. design-system/project/tokens.json — los tokens del Design System «Umami UI» de claude.ai.
//
// Por qué así: tokens.css es la fuente única. Todo lo demás se GENERA y el CI revisa que esté al día; nadie copia
// valores a mano. Los archivos salen ya formateados con Prettier, para que `pnpm format:check` no se queje.

import { readFileSync, writeFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { packageRoot, readTokens, toHex } from './lib/tokens-css.mjs';

// Prettier vive en la raíz del monorepo; Node lo encuentra subiendo de carpeta en carpeta.
const prettier = await import('prettier');

const { themes, raw, aliases, vars } = readTokens();
const THEMES = ['light', 'dark', 'kitchen'];
const colorNames = Object.keys(themes.light);

// ---------- Ayudas ----------

/** «1.25rem» → 20 (píxeles con base de 16 px); «9999px» → 9999; «0rem» → 0. */
function toPx(value) {
  const m = /^([\d.]+)(rem|px)$/.exec(value);
  if (!m) throw new Error(`Medida no reconocida: ${value}`);
  return m[2] === 'rem' ? Number(m[1]) * 16 : Number(m[1]);
}

/** Las variables cuyo nombre empieza con `prefijo`, sin el prefijo: varsWith('radius-') → { sm: '0.375rem', … }. */
function varsWith(prefix, { exclude } = {}) {
  return Object.fromEntries(
    Object.entries(vars)
      .filter(([k]) => k.startsWith(prefix) && !(exclude && exclude.test(k)))
      .map(([k, v]) => [k.slice(prefix.length), v]),
  );
}

// ---------- 1. src/tokens.ts ----------

function buildTokensTs() {
  const colors = Object.fromEntries(
    THEMES.map((t) => [t, Object.fromEntries(colorNames.map((n) => [n, toHex(themes[t][n])]))]),
  );
  const text = Object.fromEntries(
    Object.entries(varsWith('text-', { exclude: /--line-height$/ })).map(([k, v]) => [
      k,
      { fontSize: toPx(v), lineHeight: toPx(vars[`text-${k}--line-height`]) },
    ]),
  );
  const num = (prefix) =>
    Object.fromEntries(Object.entries(varsWith(prefix)).map(([k, v]) => [k, toPx(v)]));
  const fontWeight = Object.fromEntries(
    Object.entries(varsWith('font-weight-')).map(([k, v]) => [k, Number(v)]),
  );

  return `// GENERADO por packages/ui/scripts/tokens.mjs a partir de src/styles/tokens.css. NO se edita a mano:
// se cambia tokens.css y se corre \`pnpm --filter @umami/ui tokens\`. El CI falla si este archivo queda viejo.

/**
 * Tokens de Umami UI como datos de TypeScript, para pantallas que no leen CSS (React Native / Expo, ADR-0009).
 *
 * Cómo funciona: los colores van en hexadecimal sRGB, uno por tema (React Native no entiende OKLCH ni light-dark());
 * las medidas van en píxeles como números (React Native no usa rem).
 *
 * Por qué así: las pantallas web usan tokens.css directamente (con Tailwind); este archivo existe solo para quien no
 * puede. Las sombras no están aquí: React Native las describe con otras propiedades y se definirán en el sprint 3.5.
 *
 * Conceptos de TypeScript que aparecen aquí:
 * - \`as const\`: le dice a TypeScript que estos valores no cambian; así el tipo de \`colors.light.ink\` es el texto
 *   exacto «#16213A» y no un \`string\` cualquiera, y los nombres de los tokens se vuelven tipos.
 * - \`typeof\` y \`keyof\`: \`keyof typeof colors.light\` es la unión de todos los nombres de color
 *   ('surface-canvas' | 'ink' | …). Escribir un nombre que no existe es un error al compilar.
 */

/** Los tres temas de Umami UI: claro (caja y administración), oscuro (según el sistema) y cocina (alto contraste). */
export const themeNames = ${JSON.stringify(THEMES)} as const;

/** Nombre de un tema: 'light' | 'dark' | 'kitchen'. \`(typeof themeNames)[number]\` = «cualquier elemento del arreglo». */
export type ThemeName = (typeof themeNames)[number];

/** Colores por tema, en hexadecimal. Mismos nombres que en tokens.css, sin el prefijo «--color-». */
export const colors = ${JSON.stringify(colors, null, 2)} as const;

/** Nombre de cualquier token de color (por ejemplo 'ink' o 'status-ready'). */
export type ColorToken = keyof typeof colors.light;

/** Familias tipográficas (nombres para cargar la fuente en cada plataforma). */
export const fontFamily = { sans: 'Atkinson Hyperlegible Next', mono: 'monospace' } as const;

/** Escala de tamaños de letra: tamaño e interlineado en píxeles. */
export const text = ${JSON.stringify(text, null, 2)} as const;

/** Pesos de letra. */
export const fontWeight = ${JSON.stringify(fontWeight, null, 2)} as const;

/** Espacios en píxeles: \`space[4]\` = 16. */
export const space = ${JSON.stringify(num('space-'), null, 2)} as const;

/** Radios en píxeles. */
export const radius = ${JSON.stringify(num('radius-'), null, 2)} as const;

/** Tamaños táctiles mínimos en píxeles: 48 para el personal, 44 para clientes. */
export const touch = { staff: ${toPx(vars['size-touch-staff'])}, customer: ${toPx(vars['size-touch-customer'])} } as const;
`;
}

// ---------- 2. src/styles/theme.css ----------

function buildTailwindThemeCss() {
  const lines = [];
  const w = (s) => lines.push(s);
  w('/*');
  w(
    ' * Puente entre los tokens de Umami y Tailwind CSS v4. GENERADO por scripts/tokens.mjs: no se edita a mano.',
  );
  w(' *');
  w(
    ' * Lo importan theme.css (apps) y design-system/bundle.css (Design System). No declara ningún valor: solo',
  );
  w(' * le dice a Tailwind qué utilidades existen y a qué variable de tokens.css apunta cada una.');
  w(' *');
  w(' * Cómo funciona:');
  w(
    ' * - `@theme inline reference` le dice a Tailwind qué utilidades existen (bg-ink, text-lg, rounded-md, p-4…).',
  );
  w(
    ' *   «reference»: Tailwind NO vuelve a declarar las variables; solo las usa. Las declara tokens.css, una vez.',
  );
  w(
    ' *   «inline»: cada utilidad lleva el valor tal cual (por ejemplo `var(--color-ink)` o `0.25rem × 4`).',
  );
  w(
    ' * - `--color-*: initial` (y los demás «initial») apagan las paletas de Tailwind: no existe bg-red-500; solo',
  );
  w(' *   los colores de Umami.');
  w(' */');
  w('');
  w('/* Tailwind busca clases también en los componentes de este paquete (src/). */');
  w("@source '..';");
  w('');
  w('@theme inline reference {');
  w('  /* Paletas y escalas de Tailwind apagadas: solo valen los tokens de Umami. */');
  for (const ns of ['color', 'font', 'text', 'font-weight', 'radius', 'shadow'])
    w(`  --${ns}-*: initial;`);
  w('');
  w('  /* Colores: bg-surface-canvas, text-ink, border-border-strong, bg-status-ready… */');
  for (const n of colorNames) w(`  --color-${n}: var(--color-${n});`);
  w('');
  w('  /* Tipografía: font-sans, font-mono, text-xs … text-6xl, font-regular … font-bold. */');
  w('  --font-sans: var(--font-sans);');
  w('  --font-mono: var(--font-mono);');
  for (const k of Object.keys(varsWith('text-', { exclude: /--line-height$/ }))) {
    w(`  --text-${k}: var(--text-${k});`);
    w(`  --text-${k}--line-height: var(--text-${k}--line-height);`);
  }
  for (const k of Object.keys(varsWith('font-weight-')))
    w(`  --font-weight-${k}: var(--font-weight-${k});`);
  w('');
  w(
    '  /* Espacio: base de 4 px, como --space-1 (p-4 = 16 px). Tamaños táctiles: min-h-touch-staff, size-touch-customer. */',
  );
  w(`  --spacing: ${vars['space-1']};`);
  w('  --spacing-touch-staff: var(--size-touch-staff);');
  w('  --spacing-touch-customer: var(--size-touch-customer);');
  w('');
  w('  /* Radios y sombras: rounded-sm … rounded-full, shadow-sm … shadow-lg. */');
  for (const k of Object.keys(varsWith('radius-'))) w(`  --radius-${k}: var(--radius-${k});`);
  for (const k of Object.keys(varsWith('shadow-'))) w(`  --shadow-${k}: var(--shadow-${k});`);
  w('}');
  return lines.join('\n') + '\n';
}

/** theme.css: lo que importan las apps. Tailwind completo + tokens + el puente. */
function buildThemeCss() {
  return [
    '/*',
    ' * Umami UI para Tailwind CSS v4. GENERADO por scripts/tokens.mjs: no se edita a mano.',
    ' *',
    " * Uso en una app: `@import '@umami/ui/styles.css';` en su CSS principal. Trae Tailwind (base y utilidades), los",
    ' * tokens (tokens.css) y el puente que le dice a Tailwind cuáles son las utilidades de Umami (tailwind-theme.css).',
    ' */',
    '',
    "@import 'tailwindcss';",
    "@import './tokens.css';",
    "@import './tailwind-theme.css';",
    '',
  ].join('\n');
}

// ---------- 3. design-system/project/tokens.json ----------

// Notas de uso de cada token: el Design System las muestra y las lee Claude en otras sesiones.
const USAGE = {
  'surface-canvas': 'Fondo de la página. Lienzo de todas las pantallas.',
  'surface-raised': 'Tarjetas, paneles y diálogos sobre el lienzo.',
  'surface-sunken': 'Campos de texto y zonas hundidas.',
  'surface-overlay': 'Menús, listas desplegables y capas flotantes.',
  ink: 'Texto principal sobre cualquier superficie (14:1 o más en claro).',
  'ink-secondary': 'Texto de apoyo sobre surface-canvas y surface-raised (7:1 o más).',
  'ink-muted':
    'Notas, leyendas y marcadores de posición; el mínimo legible (4.5:1; 7:1 en cocina).',
  'ink-inverse': 'Texto sobre fondos de tinta (por ejemplo, un ícono de app).',
  accent:
    'Pitaya: la acción principal de la pantalla (botón de cobro) y el quinto punto del isotipo. Nunca un estado.',
  'on-accent': 'Texto e íconos sobre accent (blanco en claro; tinta oscura en oscuro y cocina).',
  'accent-text': 'Enlaces y texto de acento sobre surface-canvas y surface-raised.',
  'accent-subtle': 'Fondo suave de acento: selección, pastillas de marca.',
  'accent-hover':
    'Acento bajo el ratón (botón principal); se aleja de on-accent para conservar 4.5:1.',
  'error-hover': 'Botón «peligro» bajo el ratón; se aleja de error-on para conservar 4.5:1.',
  'border-subtle': 'Divisores y bordes de tarjeta.',
  'border-strong': 'Bordes de campos y botones secundarios (3:1 sobre el lienzo).',
  'border-focus': 'Anillo de foco del teclado, sólido, 3:1 o más en todas las superficies.',
  brand:
    'Color del restaurante en su página de pedidos: encabezado y botón principal. Sin restaurante, la tinta; lo cambia restaurantTheme() solo si se lee.',
  'on-brand': 'Texto e íconos sobre brand (blanco o tinta, el que se lea mejor).',
  'brand-stripe':
    'Adorno con el color del restaurante (franjas, marcas pequeñas), aunque tenga poco contraste. Nunca texto.',
};
const STATE = {
  pending: ['pendiente', 'clock'],
  preparing: ['en preparación', 'flame'],
  ready: ['listo', 'check'],
  delivered: ['entregado', 'check-check'],
  cancelled: ['cancelado', 'x'],
  late: ['retrasado', 'triangle-alert'],
};
const SYSTEM = { success: 'éxito', warning: 'aviso', error: 'error', info: 'información' };

function usage(name) {
  if (USAGE[name]) return USAGE[name];
  let m = /^status-(\w+?)(-on|-subtle|-text)?$/.exec(name);
  if (m) {
    const [es, icon] = STATE[m[1]];
    const part = {
      undefined: `Sólido del estado «${es}»: insignias y franjas. Siempre con el ícono ${icon} y el texto.`,
      '-on': `Texto e ícono sobre el sólido de «${es}».`,
      '-subtle': `Fondo suave de «${es}» (tarjetas, avisos).`,
      '-text': `Texto de «${es}» sobre su fondo suave o sobre surface-raised.`,
    }[m[2]];
    return m[1] === 'late' && !m[2]
      ? `${part} Excepción: en claro su borde no llega a 3:1 contra el lienzo; el texto oscuro (≥ 4.5:1) da el estado.`
      : part;
  }
  m = /^(success|warning|error|info)(-on|-subtle|-text)?$/.exec(name);
  if (m) return `Estado del sistema «${SYSTEM[m[1]]}»; mismo valor que ${aliases[name]}.`;
  throw new Error(`Falta la nota de uso del token de color «${name}» en scripts/tokens.mjs`);
}

const SCALE_USE = {
  xs: ['Notas al pie y leyendas.', 'Nota: sin cebolla'],
  sm: ['Etiquetas, insignias y datos secundarios.', 'Para llevar #128'],
  base: ['Texto general de la interfaz y formularios.', 'Agrega una nota para la cocina'],
  lg: ['Texto destacado; platillos en la pantalla de cocina.', 'Camarones a la diabla'],
  xl: ['Subtítulos.', 'Pedido para llevar #128'],
  '2xl': ['Títulos de sección.', 'Cobrar cuenta'],
  '3xl': ['Títulos de pantalla.', 'Mesa 12'],
  '4xl': ['Números destacados.', '4 personas'],
  '5xl': ['Total a cobrar en caja (con cifras tabulares).', '$1 250.00'],
  '6xl': ['Tiempos en la pantalla de cocina (con cifras tabulares).', '18:40'],
};
// Las sombras van en hexadecimal con alfa: el formato del Design System no lee «oklch(... / alfa)».
const SHADOW_HEX = {
  sm: ['0 1px 2px #16213A14', 'Tarjetas en reposo.'],
  md: ['0 2px 4px #16213A0F, 0 4px 12px #16213A14', 'Menús y elementos flotantes.'],
  lg: ['0 4px 8px #16213A14, 0 12px 32px #16213A1F', 'Diálogos y hojas.'],
};

function buildDesignSystemTokens() {
  const colorTokens = colorNames
    .filter((n) => !aliases[n])
    .map((n) => ({
      name: `color-${n}`,
      value: { light: raw.light[n], dark: raw.dark[n], kitchen: raw.kitchen[n] },
      usage: usage(n),
    }));
  for (const [n, target] of Object.entries(aliases)) {
    colorTokens.push({ name: `color-${n}`, value: `{color-${target}}`, usage: usage(n) });
  }
  const styles = Object.keys(SCALE_USE)
    .reverse()
    .map((k) => ({
      name: `text-${k}`,
      fontSize: vars[`text-${k}`],
      lineHeight: vars[`text-${k}--line-height`],
      fontWeight: ['6xl', '5xl', '4xl', '3xl', '2xl'].includes(k) ? 700 : 400,
      sample: SCALE_USE[k][1],
      usage: SCALE_USE[k][0],
    }));
  return {
    name: 'Umami UI',
    version: 1,
    meta: { source: 'packages/ui/src/styles/tokens.css (repositorio bayalad7/umami)' },
    color: {
      themes: [
        { id: 'light', name: 'Claro' },
        { id: 'dark', name: 'Oscuro' },
        { id: 'kitchen', name: 'Cocina (alto contraste)' },
      ],
      tokens: colorTokens,
    },
    type: {
      fonts: [
        {
          family: 'Atkinson Hyperlegible Next',
          file: 'fonts/AtkinsonHyperlegibleNext-Variable.woff2',
          weight: '200 800',
          style: 'normal',
        },
      ],
      families: {
        sans: '"Atkinson Hyperlegible Next", system-ui, -apple-system, "Segoe UI", Roboto, sans-serif',
        mono: 'ui-monospace, "SF Mono", Menlo, Consolas, monospace',
      },
      groups: [{ name: 'Interfaz', family: 'sans', styles }],
    },
    spacing: {
      tokens: Object.entries(varsWith('space-')).map(([k, v]) => ({
        name: `space-${k}`,
        value: v,
        usage: `${toPx(v)} px.`,
      })),
    },
    radius: {
      tokens: [
        ['sm', '6 px: insignias cuadradas, avisos.'],
        ['md', '10 px: botones y campos.'],
        ['lg', '14 px: tarjetas.'],
        ['xl', '20 px: paneles y hojas.'],
        ['full', 'Píldoras: insignias de estado.'],
      ].map(([k, u]) => ({ name: `radius-${k}`, value: vars[`radius-${k}`], usage: u })),
    },
    shadow: {
      tokens: Object.entries(SHADOW_HEX).map(([k, [v, u]]) => ({
        name: `shadow-${k}`,
        value: v,
        usage: u,
      })),
    },
    size: {
      note: 'Tamaños táctiles mínimos y anchos de página.',
      tokens: [
        ['size-touch-staff', '48 px: tamaño táctil mínimo en pantallas del personal.'],
        ['size-touch-customer', '44 px: tamaño táctil mínimo para clientes.'],
        ['width-phone', '448 px: ancho de la web de pedidos.'],
        ['width-tablet', '1024 px: tablets de meseros.'],
        ['width-desktop', '1280 px: caja y administración.'],
        ['width-prose', '65 caracteres: texto corrido.'],
      ].map(([k, u]) => ({ name: k, value: vars[k], usage: u })),
    },
  };
}

// ---------- Escribir o comprobar ----------

const outputs = [
  ['src/tokens.ts', buildTokensTs()],
  ['src/styles/tailwind-theme.css', buildTailwindThemeCss()],
  ['src/styles/theme.css', buildThemeCss()],
  ['design-system/project/tokens.json', JSON.stringify(buildDesignSystemTokens(), null, 2)],
];

const check = process.argv.includes('--check');
let stale = 0;
for (const [rel, text] of outputs) {
  const path = resolve(packageRoot, rel);
  // Prettier formatea con la configuración del repo (.prettierrc.json), según la extensión del archivo.
  const options = (await prettier.resolveConfig(path)) ?? {};
  const formatted = await prettier.format(text, { ...options, filepath: path });
  if (check) {
    let current = '';
    try {
      current = readFileSync(path, 'utf8');
    } catch {
      // Si el archivo no existe, `current` queda vacío y cuenta como desactualizado.
    }
    if (current !== formatted) {
      console.log(`DESACTUALIZADO  ${rel}  (corre: pnpm --filter @umami/ui tokens)`);
      stale++;
    }
  } else {
    writeFileSync(path, formatted);
    console.log(`escrito  ${rel}`);
  }
}
if (check) console.log(stale === 0 ? 'Los archivos generados están al día con tokens.css.' : '');
process.exitCode = stale === 0 ? 0 : 1;
