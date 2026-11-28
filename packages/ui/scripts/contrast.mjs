// contrast.mjs — comprueba el contraste de cada pareja texto/fondo de tokens.css (ADR-0010, ADR-0019).
//
// Uso:   node packages/ui/scripts/contrast.mjs [ruta/a/tokens.css]
// Sale:  0 si todas las parejas pasan su mínimo; 1 si alguna falla (así el CI puede usarlo).
//
// Cómo funciona:
// 1. Lee tokens.css y saca cada `--color-*` en sus tres temas: claro y oscuro (de `light-dark(claro, oscuro)`)
//    y cocina (del bloque `[data-theme="kitchen"]`).
// 2. Convierte cada color de OKLCH a sRGB con las fórmulas publicadas de OKLab (Björn Ottosson).
// 3. Calcula la luminancia relativa y el contraste como lo define WCAG 2.2: (L1 + 0.05) / (L2 + 0.05).
// 4. Compara cada pareja con su mínimo: 4.5:1 para texto (7:1 en cocina) y 3:1 para bordes e indicadores.
//
// Por qué así: sin dependencias, para que corra con el Node del proyecto en cualquier máquina y en el CI;
// y leyendo el CSS real, para que lo que se comprueba sea exactamente lo que usan las pantallas.

// `import` trae funciones de otros módulos. `node:fs` y `node:path` son módulos que vienen con Node.
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
// `fileURLToPath` convierte la URL de este archivo (import.meta.url) en una ruta del disco.
import { fileURLToPath } from 'node:url';

// Carpeta donde vive este script; sirve para encontrar tokens.css aunque se corra desde otra carpeta.
const here = dirname(fileURLToPath(import.meta.url));
// `process.argv` son los argumentos de la línea de comandos; el tercero (índice 2) es la ruta opcional.
const tokensPath = process.argv[2] ?? resolve(here, '../src/styles/tokens.css');
const css = readFileSync(tokensPath, 'utf8');

// ---------- 1. Leer los colores ----------

// Expresión regular de un color OKLCH: oklch(L% C H). Los paréntesis () capturan cada número.
const OKLCH = /oklch\(\s*([\d.]+)%\s+([\d.]+)\s+([\d.]+)\s*\)/;

/** Convierte el texto «oklch(59.0% 0.201 5.2)» en un arreglo [L de 0 a 1, C, H]. */
function parseOklch(text) {
  const m = OKLCH.exec(text);
  if (!m) throw new Error(`No es un color OKLCH: ${text}`);
  return [Number(m[1]) / 100, Number(m[2]), Number(m[3])];
}

// Un objeto por tema: { "ink": [L, C, H], ... }.
const themes = { light: {}, dark: {}, kitchen: {} };

// Claro y oscuro: «--color-nombre: light-dark(oklch(...), oklch(...));». La bandera g recorre todo el archivo.
// `\s*` acepta espacios y saltos de línea, por si Prettier parte una línea larga.
const LIGHT_DARK = /--color-([\w-]+):\s*light-dark\(\s*(oklch\([^)]*\)),\s*(oklch\([^)]*\))\s*\)/g;
for (const m of css.matchAll(LIGHT_DARK)) {
  themes.light[m[1]] = parseOklch(m[2]);
  themes.dark[m[1]] = parseOklch(m[3]);
}

// Cocina: el bloque [data-theme='kitchen'] { ... } con valores sueltos.
// ["'] acepta comillas dobles o simples (Prettier del proyecto usa simples, ver .prettierrc.json).
const kitchenBlock = /\[data-theme=["']kitchen["']\]\s*\{([^}]*)\}/.exec(css);
if (!kitchenBlock) throw new Error("Falta el bloque [data-theme='kitchen'] en tokens.css");
for (const m of kitchenBlock[1].matchAll(/--color-([\w-]+):\s*(oklch\([^)]*\))/g)) {
  themes.kitchen[m[1]] = parseOklch(m[2]);
}

// Alias: «--color-error-text: var(--color-status-cancelled-text);». Toman, en cada tema, el valor del token al
// que apuntan. Se leen del bloque `:root, [data-theme]` (ver tokens.css): así se comprueban con los colores de
// cocina, que es justo donde un alias declarado solo en :root fallaría.
const ALIAS = /--color-([\w-]+):\s*var\(--color-([\w-]+)\)/g;
for (const m of css.matchAll(ALIAS)) {
  for (const colors of Object.values(themes)) {
    if (colors[m[2]]) colors[m[1]] = colors[m[2]];
  }
}

// ---------- 2. De OKLCH a sRGB ----------

/** OKLCH → sRGB lineal [r, g, b], cada canal de 0 a 1 (puede salirse un poco si el color no cabe en sRGB). */
function oklchToLinearSrgb([L, C, H]) {
  // Las coordenadas polares (C, H) pasan a cartesianas (a, b) de OKLab.
  const a = C * Math.cos((H * Math.PI) / 180);
  const b = C * Math.sin((H * Math.PI) / 180);
  // OKLab → LMS (respuesta de los conos del ojo), elevado al cubo.
  const l = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3;
  const m = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3;
  const s = (L - 0.0894841775 * a - 1.291485548 * b) ** 3;
  // LMS → sRGB lineal.
  return [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ];
}

/** Luminancia relativa de WCAG: cuánta luz emite el color, de 0 (negro) a 1 (blanco). */
function luminance(color) {
  // Math.min y Math.max recortan cada canal al rango 0–1, como hace la pantalla.
  const [r, g, b] = oklchToLinearSrgb(color).map((c) => Math.min(1, Math.max(0, c)));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** Contraste WCAG entre dos colores: de 1 (iguales) a 21 (negro sobre blanco). */
function contrast(a, b) {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

// ---------- 3. Las parejas que se comprueban ----------

// Cada pareja: [primer plano, fondo, tipo]. «text» usa el mínimo de texto del tema; «ui» usa 3:1.
const pairs = [
  ['ink', 'surface-canvas', 'text'],
  ['ink', 'surface-raised', 'text'],
  ['ink', 'surface-sunken', 'text'],
  ['ink-secondary', 'surface-canvas', 'text'],
  ['ink-secondary', 'surface-raised', 'text'],
  ['ink-muted', 'surface-canvas', 'text'],
  ['ink-muted', 'surface-raised', 'text'],
  ['accent-text', 'surface-canvas', 'text'],
  ['accent-text', 'surface-raised', 'text'],
  ['on-accent', 'accent', 'text'],
  ['accent', 'surface-canvas', 'ui'],
  ['border-strong', 'surface-canvas', 'ui'],
  ['border-focus', 'surface-canvas', 'ui'],
  ['border-focus', 'surface-raised', 'ui'],
];
const states = ['pending', 'preparing', 'ready', 'delivered', 'cancelled', 'late'];
for (const s of states) {
  pairs.push([`status-${s}-on`, `status-${s}`, 'text']);
  pairs.push([`status-${s}-text`, `status-${s}-subtle`, 'text']);
  pairs.push([`status-${s}-text`, 'surface-raised', 'text']);
  pairs.push([`status-${s}`, 'surface-canvas', 'ui']);
}

// Estados del sistema (alias de los de operación): sus avisos se leen sobre su fondo suave y sobre la superficie.
for (const s of ['success', 'warning', 'error', 'info']) {
  pairs.push([`${s}-on`, s, 'text']);
  pairs.push([`${s}-text`, `${s}-subtle`, 'text']);
  pairs.push([`${s}-text`, 'surface-raised', 'text']);
}

// Excepción documentada en ux/sistema-diseno.md: en claro, la insignia ámbar de «retrasado» lleva tinta oscura
// adentro; el estado lo da su texto (≥ 4.5:1), no el borde contra el fondo.
const exceptions = new Set(['light:status-late:surface-canvas']);

// Mínimo de texto por tema: cocina es el tema de alto contraste.
const textMinimum = { light: 4.5, dark: 4.5, kitchen: 7 };

// ---------- 4. Comprobar e imprimir ----------

let failures = 0;
for (const [theme, colors] of Object.entries(themes)) {
  console.log(`\n${theme}`);
  for (const [fg, bg, kind] of pairs) {
    if (exceptions.has(`${theme}:${fg}:${bg}`)) continue;
    // Si falta un token, es un error: la tabla tiene que cubrir todo.
    if (!colors[fg] || !colors[bg]) {
      console.log(`  FALTA  ${fg} / ${bg}`);
      failures++;
      continue;
    }
    const minimum = kind === 'text' ? textMinimum[theme] : 3;
    const ratio = contrast(colors[fg], colors[bg]);
    const pass = ratio >= minimum;
    if (!pass) failures++;
    // padEnd rellena con espacios para que las columnas queden alineadas.
    console.log(
      `  ${pass ? 'ok   ' : 'FALLA'}  ${fg.padEnd(24)} sobre ${bg.padEnd(22)} ${ratio.toFixed(2).padStart(5)}:1  (mín ${minimum})`,
    );
  }
}

console.log(failures === 0 ? '\nTodas las parejas pasan.' : `\n${failures} pareja(s) no pasan.`);
// process.exitCode le dice a la terminal (y al CI) si el script terminó bien (0) o mal (1).
process.exitCode = failures === 0 ? 0 : 1;
