// contrast.mjs — comprueba el contraste de cada pareja texto/fondo de tokens.css (ADR-0010, ADR-0019).
//
// Uso:   node packages/ui/scripts/contrast.mjs [ruta/a/tokens.css]
//        (dentro de `pnpm --filter @umami/ui lint`, que corre también en el CI)
// Sale:  0 si todas las parejas pasan su mínimo; 1 si alguna falla.
//
// Cómo funciona:
// 1. Lee los colores de los tres temas con `readTokens()` (scripts/lib/tokens-css.mjs), alias incluidos.
// 2. Calcula el contraste WCAG 2.2 de cada pareja: (L1 + 0.05) / (L2 + 0.05).
// 3. Compara con su mínimo: 4.5:1 para texto (7:1 en cocina) y 3:1 para bordes e indicadores.
//
// Por qué así: sin dependencias y leyendo el CSS real, para que lo que se comprueba sea exactamente lo que usan las
// pantallas. La lectura y las cuentas viven en scripts/lib/ y las comparte tokens.mjs.

import { contrast, readTokens, tokensPath } from './lib/tokens-css.mjs';

// `process.argv[2]`: la ruta opcional que se pasa al script (sirve para probarlo con un archivo con fallas).
const { themes } = readTokens(process.argv[2] ?? tokensPath);

// ---------- Las parejas que se comprueban ----------

// Cada pareja: [primer plano, fondo, tipo]. «text» usa el mínimo de texto del tema; «ui» usa 3:1.
const pairs = [
  ['ink', 'surface-canvas', 'text'],
  ['ink', 'surface-raised', 'text'],
  ['ink', 'surface-sunken', 'text'],
  ['ink-secondary', 'surface-canvas', 'text'],
  ['ink-secondary', 'surface-raised', 'text'],
  ['ink-muted', 'surface-canvas', 'text'],
  ['ink-muted', 'surface-raised', 'text'],
  // Texto de ejemplo y ayudas dentro de campos (fondo hundido), y tarjetas de platillos agotados (sesión 0.2.5).
  ['ink-secondary', 'surface-sunken', 'text'],
  ['ink-muted', 'surface-sunken', 'text'],
  ['accent-text', 'surface-canvas', 'text'],
  ['accent-text', 'surface-raised', 'text'],
  ['on-accent', 'accent', 'text'],
  ['on-accent', 'accent-hover', 'text'],
  ['accent', 'surface-canvas', 'ui'],
  ['border-strong', 'surface-canvas', 'ui'],
  ['border-focus', 'surface-canvas', 'ui'],
  ['border-focus', 'surface-raised', 'ui'],
];
for (const s of ['pending', 'preparing', 'ready', 'delivered', 'cancelled', 'late']) {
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

// El botón «peligro» bajo el ratón.
pairs.push(['error-on', 'error-hover', 'text']);

// El color del restaurante con su valor de fábrica (la tinta). El que pone cada restaurante lo revisa restaurantTheme()
// con las mismas dos reglas, en la página.
pairs.push(['on-brand', 'brand', 'text']);
pairs.push(['brand', 'surface-canvas', 'ui']);

// Excepción documentada en ux/sistema-diseno.md: en claro, la insignia ámbar de «retrasado» lleva tinta oscura
// adentro; el estado lo da su texto (≥ 4.5:1), no el borde contra el fondo.
const exceptions = new Set(['light:status-late:surface-canvas']);

// Mínimo de texto por tema: cocina es el tema de alto contraste.
const textMinimum = { light: 4.5, dark: 4.5, kitchen: 7 };

// ---------- Comprobar e imprimir ----------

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
    // padEnd y padStart rellenan con espacios para que las columnas queden alineadas.
    console.log(
      `  ${pass ? 'ok   ' : 'FALLA'}  ${fg.padEnd(24)} sobre ${bg.padEnd(22)} ${ratio.toFixed(2).padStart(5)}:1  (mín ${minimum})`,
    );
  }
}

console.log(failures === 0 ? '\nTodas las parejas pasan.' : `\n${failures} pareja(s) no pasan.`);
// process.exitCode le dice a la terminal (y al CI) si el script terminó bien (0) o mal (1).
process.exitCode = failures === 0 ? 0 : 1;
