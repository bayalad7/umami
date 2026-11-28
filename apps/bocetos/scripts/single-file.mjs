// single-file.mjs — junta dist/index.html con su JavaScript, su CSS y su fuente en UN solo archivo
// (dist/bocetos.html), porque el artifact de claude.ai solo carga código que viene dentro de la página.
//
// Uso: pnpm --filter @umami/bocetos single-file   (después de `build`)

import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const dist = resolve(dirname(fileURLToPath(import.meta.url)), '../dist');
const html = readFileSync(resolve(dist, 'index.html'), 'utf8');

// El script y la hoja de estilos que Vite enlazó en index.html.
const jsPath = /<script type="module" crossorigin src="\.\/([^"]+)"><\/script>/.exec(html)?.[1];
const cssPath = /<link rel="stylesheet" crossorigin href="\.\/([^"]+)">/.exec(html)?.[1];
if (jsPath === undefined || cssPath === undefined)
  throw new Error('No encontré el JS o el CSS en dist/index.html');

let css = readFileSync(resolve(dist, cssPath), 'utf8');
// La fuente (woff2) va como data: URI dentro del CSS.
css = css.replace(/url\(\.?\/?([^)]+\.woff2)\)/g, (_, file) => {
  const bytes = readFileSync(resolve(dist, 'assets', file.replace(/^assets\//, '')));
  return `url(data:font/woff2;base64,${bytes.toString('base64')})`;
});
// «</» dentro de JavaScript incrustado cerraría la etiqueta <script>; «<\/» es el mismo texto para JavaScript.
const js = readFileSync(resolve(dist, jsPath), 'utf8').replaceAll('</script', '<\\/script');

const page = `<title>Bocetos de Umami</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>
${css}
</style>
<div id="root"></div>
<script type="module">
${js}
</script>
`;
writeFileSync(resolve(dist, 'bocetos.html'), page);
console.log(`dist/bocetos.html ${(page.length / 1024).toFixed(0)} KB`);
