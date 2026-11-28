// tokens-css.mjs — lee tokens.css y hace las cuentas de color que comparten contrast.mjs y tokens.mjs.
//
// Cómo funciona:
// - `readTokens()` lee tokens.css y devuelve los colores de cada tema (claro, oscuro y cocina, ya con los alias
//   resueltos) y las demás variables (tipografía, espacio, radios…) como texto.
// - `contrast()` calcula el contraste WCAG 2.2 entre dos colores OKLCH.
// - `toHex()` convierte un color OKLCH a hexadecimal sRGB (#RRGGBB) para quien no entiende OKLCH (React Native).
//
// Por qué así: un solo lugar sabe leer tokens.css y convertir colores; si el formato del archivo cambia, se arregla
// aquí y los dos scripts siguen de acuerdo.

import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

// Carpeta raíz del paquete (packages/ui), calculada desde la ubicación de este archivo (scripts/lib/).
export const packageRoot = resolve(dirname(fileURLToPath(import.meta.url)), '../..');

/** Ruta por omisión de tokens.css. */
export const tokensPath = resolve(packageRoot, 'src/styles/tokens.css');

// ---------- Lectura ----------

// Un color OKLCH: oklch(L% C H). Los paréntesis () de la expresión regular capturan cada número.
const OKLCH = /oklch\(\s*([\d.]+)%\s+([\d.]+)\s+([\d.]+)\s*\)/;

/** Convierte el texto «oklch(59% 0.201 5.2)» en [L de 0 a 1, C, H]. */
export function parseOklch(text) {
  const m = OKLCH.exec(text);
  if (!m) throw new Error(`No es un color OKLCH: ${text}`);
  return [Number(m[1]) / 100, Number(m[2]), Number(m[3])];
}

/**
 * Lee tokens.css.
 *
 * @param {string} [path] ruta del archivo; por omisión, el tokens.css del paquete.
 * @returns {{ css: string, themes: Record<'light'|'dark'|'kitchen', Record<string, number[]>>,
 *   raw: Record<'light'|'dark'|'kitchen', Record<string, string>>, aliases: Record<string, string>,
 *   vars: Record<string, string> }}
 *   `themes`: colores como [L, C, H] por tema y por nombre sin el prefijo «--color-».
 *   `raw`: el mismo color tal como está escrito en el CSS (oklch(...)).
 *   `aliases`: nombre → nombre al que apunta (error-text → status-cancelled-text).
 *   `vars`: las variables que no son color (text-*, space-*, radius-*…), con su valor como texto.
 */
export function readTokens(path = tokensPath) {
  const css = readFileSync(path, 'utf8');
  const themes = { light: {}, dark: {}, kitchen: {} };
  const raw = { light: {}, dark: {}, kitchen: {} };

  // Claro y oscuro: «--color-x: light-dark(oklch(...), oklch(...));». `\s*` acepta saltos de línea de Prettier.
  const LIGHT_DARK =
    /--color-([\w-]+):\s*light-dark\(\s*(oklch\([^)]*\)),\s*(oklch\([^)]*\))\s*\)/g;
  for (const m of css.matchAll(LIGHT_DARK)) {
    raw.light[m[1]] = m[2];
    raw.dark[m[1]] = m[3];
    themes.light[m[1]] = parseOklch(m[2]);
    themes.dark[m[1]] = parseOklch(m[3]);
  }

  // Cocina: el bloque [data-theme='kitchen'] { ... }. ["'] acepta comillas simples o dobles.
  const kitchen = /\[data-theme=["']kitchen["']\]\s*\{([^}]*)\}/.exec(css);
  if (!kitchen) throw new Error("Falta el bloque [data-theme='kitchen'] en tokens.css");
  for (const m of kitchen[1].matchAll(/--color-([\w-]+):\s*(oklch\([^)]*\))/g)) {
    raw.kitchen[m[1]] = m[2];
    themes.kitchen[m[1]] = parseOklch(m[2]);
  }

  // Alias: «--color-error-text: var(--color-status-cancelled-text);». En cada tema toman el valor de su destino.
  const aliases = {};
  for (const m of css.matchAll(/--color-([\w-]+):\s*var\(--color-([\w-]+)\)/g)) {
    aliases[m[1]] = m[2];
    for (const theme of Object.keys(themes)) {
      if (themes[theme][m[2]]) {
        themes[theme][m[1]] = themes[theme][m[2]];
        raw[theme][m[1]] = raw[theme][m[2]];
      }
    }
  }

  // Las demás variables del primer bloque :root (las que no son color), en el orden del archivo.
  const root = /:root\s*\{([\s\S]*?)\n\}/.exec(css);
  if (!root) throw new Error('Falta el bloque :root en tokens.css');
  const vars = {};
  for (const m of root[1].matchAll(/--([\w-]+):\s*([^;]+);/g)) {
    if (!m[1].startsWith('color-')) vars[m[1]] = m[2].trim();
  }

  return { css, themes, raw, aliases, vars };
}

// ---------- Color ----------

/** OKLCH → sRGB lineal [r, g, b], cada canal de 0 a 1 (fórmulas de OKLab, Björn Ottosson). */
export function oklchToLinearSrgb([L, C, H]) {
  // Coordenadas polares (C, H) → cartesianas (a, b) de OKLab.
  const a = C * Math.cos((H * Math.PI) / 180);
  const b = C * Math.sin((H * Math.PI) / 180);
  // OKLab → LMS (respuesta de los conos del ojo), al cubo.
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

/** Recorta un canal al rango 0–1, como hace la pantalla con un color que no cabe en sRGB. */
const clamp = (c) => Math.min(1, Math.max(0, c));

/** Luminancia relativa de WCAG: de 0 (negro) a 1 (blanco). */
export function luminance(color) {
  const [r, g, b] = oklchToLinearSrgb(color).map(clamp);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** Contraste WCAG 2.2 entre dos colores: de 1 (iguales) a 21 (negro sobre blanco). */
export function contrast(a, b) {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

/** OKLCH → «#RRGGBB» (sRGB con la curva de gamma estándar). */
export function toHex(color) {
  const channel = (c) => {
    const v = clamp(c);
    // De lineal a sRGB «con gamma», que es lo que guardan los colores hexadecimales.
    const srgb = v <= 0.0031308 ? 12.92 * v : 1.055 * v ** (1 / 2.4) - 0.055;
    return Math.round(srgb * 255)
      .toString(16)
      .padStart(2, '0')
      .toUpperCase();
  };
  return `#${oklchToLinearSrgb(color).map(channel).join('')}`;
}
