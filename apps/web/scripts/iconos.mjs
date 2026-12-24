// iconos.mjs: rehace los íconos de la PWA en public/icons/ a partir del isotipo de @umami/ui.
//
// Uso:   pnpm --filter @umami/web iconos
// Pide:  Firefox (en macOS lo busca en /Applications; en otro lugar, define FIREFOX=/ruta/a/firefox) y @umami/ui
//        compilado (`pnpm --filter @umami/ui build`), porque los colores salen de sus tokens.
//
// Cómo funciona:
// 1. Copia el isotipo (packages/ui/src/brand/isotipo-claro.svg) como public/icons/isotipo.svg, el ícono de la pestaña.
// 2. Para cada PNG arma una página con el isotipo centrado sobre el color de fondo de los tokens (`surface-canvas`).
// 3. Firefox sin ventana toma la captura de esa página al tamaño exacto del ícono.
//
// Por qué así: los PNG se suben al repositorio (el CI no tiene Firefox), pero salen siempre de la misma fuente; si
// cambia el isotipo o el color, se corre este script y no se dibuja nada a mano. No hace falta ninguna dependencia nueva:
// Firefox ya se usa para las capturas de los bocetos.

import { execFileSync } from 'node:child_process';
import {
  copyFileSync,
  existsSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

import { colors } from '@umami/ui/tokens';

const here = dirname(fileURLToPath(import.meta.url));
const out = resolve(here, '../public/icons');
const isotipo = resolve(here, '../../../packages/ui/src/brand/isotipo-claro.svg');
const firefox = process.env.FIREFOX ?? '/Applications/Firefox.app/Contents/MacOS/firefox';

if (!existsSync(firefox)) {
  console.error(`No encontré Firefox en ${firefox}. Define FIREFOX=/ruta/a/firefox.`);
  process.exit(1);
}

/**
 * Los íconos: nombre, lado en píxeles y qué fracción del lado ocupa el isotipo.
 * - `icon-*`: el ícono normal; el isotipo ocupa el 80 %.
 * - `icon-maskable-512`: Android lo recorta en círculo o cuadro redondeado; solo el 80 % central es seguro, así que el
 *   isotipo ocupa el 60 % para no perder ningún punto.
 * - `apple-touch-icon`: iPhone y iPad le redondean las esquinas; 180 px es su tamaño.
 */
const icons = [
  { name: 'icon-192.png', size: 192, scale: 0.8 },
  { name: 'icon-512.png', size: 512, scale: 0.8 },
  { name: 'icon-maskable-512.png', size: 512, scale: 0.6 },
  { name: 'apple-touch-icon.png', size: 180, scale: 0.7 },
];

copyFileSync(isotipo, join(out, 'isotipo.svg'));
const svg = readFileSync(isotipo, 'utf8');
const background = colors.light['surface-canvas'];

// Una carpeta temporal para las páginas y el perfil de Firefox (así funciona aunque Firefox ya esté abierto).
const work = mkdtempSync(join(tmpdir(), 'umami-iconos-'));
try {
  for (const icon of icons) {
    const side = Math.round(icon.size * icon.scale);
    const page = join(work, `${icon.name}.html`);
    writeFileSync(
      page,
      `<!doctype html><html><body style="margin:0;width:${icon.size}px;height:${icon.size}px;` +
        `display:grid;place-items:center;background:${background}">` +
        svg.replace('<svg ', `<svg width="${side}" height="${side}" `) +
        '</body></html>',
    );
    // execFileSync pasa los argumentos sin shell: una ruta con espacios no se rompe.
    execFileSync(
      firefox,
      [
        '--headless',
        '--no-remote',
        '--profile',
        join(work, 'perfil'),
        '--window-size',
        `${icon.size},${icon.size}`,
        '--screenshot',
        join(out, icon.name),
        `file://${page}`,
      ],
      { stdio: 'ignore' },
    );
    console.log(`public/icons/${icon.name} (${icon.size} px)`);
  }
} finally {
  // Solo se borra la carpeta que creó mkdtempSync en este script.
  rmSync(work, { recursive: true, force: true });
}
