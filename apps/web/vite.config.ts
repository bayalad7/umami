// Vite de apps/web, la app del personal (ADR-0007): `pnpm --filter @umami/web dev` (desarrollo) y `build` (dist/).
//
// Cómo funciona en desarrollo:
// - **HTTPS en https://localhost:5180**, con el certificado que genera `scripts/servicios/certificado-web.sh` (mkcert)
//   en `apps/web/.certs/`. Hace falta HTTPS porque la cookie de la sesión lleva el prefijo `__Host-` (ADR-0026 §7) y el
//   service worker de la PWA solo se registra con un certificado en el que el navegador confía.
// - **Un proxy de `/v1` hacia la API** (`http://127.0.0.1:8090`): para el navegador, la app y la API son el MISMO origen
//   (`https://localhost:5180`). Así la cookie `SameSite=Strict` viaja sola, y la protección contra CSRF de la API ve
//   `Sec-Fetch-Site: same-origin` y deja pasar la petición, sin tocar nada en Go. En producción, Caddy hace lo mismo.
//
// Por qué el puerto 5180 fijo (`strictPort`): la API arma los enlaces de las invitaciones con `UMAMI_WEB_URL`, que en
// desarrollo vale `https://localhost:5180` (backend/internal/platform/config). Si Vite tomara otro puerto, los enlaces
// apuntarían a una app que no está ahí.

import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';

import tailwindcss from '@tailwindcss/vite';
import { colors } from '@umami/ui/tokens';
import react from '@vitejs/plugin-react';
import { defineConfig, type Plugin } from 'vite';

/** El puerto de la app en desarrollo y en `vite preview`. Mismo valor que `DefaultWebURL` en Go. */
const port = 5180;

/** Dónde está la API en desarrollo. Se puede cambiar con `UMAMI_API_PROXY` (por ejemplo, otra computadora). */
const apiTarget = process.env.UMAMI_API_PROXY ?? 'http://127.0.0.1:8090';

/** El certificado de desarrollo (no se sube a git: `.gitignore`). */
const certDir = resolve(import.meta.dirname, '.certs');
const certFile = resolve(certDir, 'localhost.pem');
const keyFile = resolve(certDir, 'localhost-key.pem');

/**
 * Lee el certificado de desarrollo. Si no existe, detiene Vite con lo que hay que correr: sin HTTPS la sesión no
 * funcionaría y el error sería mucho más confuso (el navegador descartaría la cookie sin avisar).
 */
function devCertificate(): { cert: Buffer; key: Buffer } {
  if (!existsSync(certFile) || !existsSync(keyFile)) {
    throw new Error(
      'Falta el certificado HTTPS de desarrollo en apps/web/.certs/.\n' +
        'Corre una vez: brew install mkcert && mkcert -install\n' +
        'y después:     scripts/servicios/certificado-web.sh',
    );
  }
  return { cert: readFileSync(certFile), key: readFileSync(keyFile) };
}

/**
 * Escribe el manifiesto de la PWA (`/manifest.webmanifest`) con los colores de los tokens.
 *
 * Por qué un complemento y no un archivo en `public/`: el manifiesto necesita colores en hexadecimal (`theme_color`,
 * `background_color`) y un archivo escrito a mano los copiaría de `tokens.css`. Así salen de `@umami/ui/tokens`, la
 * versión en hexadecimal que genera `pnpm --filter @umami/ui tokens` (CLAUDE.md: «Nada escrito a mano»).
 *
 * Cómo funciona: en desarrollo responde la ruta con un *middleware* del servidor de Vite; al compilar, agrega el
 * archivo a `dist/` con `emitFile`.
 */
function webManifest(): Plugin {
  const manifest = JSON.stringify(
    {
      name: 'Umami · personal',
      short_name: 'Umami',
      description: 'Operación del restaurante: sala, cocina, caja y administración.',
      lang: 'es-MX',
      // `start_url` y `scope`: la app instalada abre en la raíz y todo lo de debajo es parte de ella.
      start_url: '/',
      scope: '/',
      // Sin barra del navegador, como una app.
      display: 'standalone',
      background_color: colors.light['surface-canvas'],
      theme_color: colors.light['surface-canvas'],
      icons: [
        { src: '/icons/icon-192.png', sizes: '192x192', type: 'image/png' },
        { src: '/icons/icon-512.png', sizes: '512x512', type: 'image/png' },
        // «maskable»: el sistema la recorta en círculo o cuadro redondeado; el isotipo va dentro de la zona segura.
        {
          src: '/icons/icon-maskable-512.png',
          sizes: '512x512',
          type: 'image/png',
          purpose: 'maskable',
        },
      ],
    },
    null,
    2,
  );
  return {
    name: 'umami-web-manifest',
    configureServer(server) {
      server.middlewares.use('/manifest.webmanifest', (_request, response) => {
        response.setHeader('Content-Type', 'application/manifest+json');
        response.end(manifest);
      });
    },
    generateBundle() {
      this.emitFile({ type: 'asset', fileName: 'manifest.webmanifest', source: manifest });
    },
  };
}

// `defineConfig` recibe una función: `command` dice si es `serve` (dev y preview) o `build`. El certificado solo se
// lee al servir; compilar (y el CI) no lo necesita.
export default defineConfig(({ command }) => {
  const serving = command === 'serve';
  const https = serving ? devCertificate() : undefined;
  // `/v1` va a la API; `changeOrigin: false` (el valor de fábrica) conserva `Host: localhost:5180`, que es lo que la API
  // compara con `Origin` para la protección contra CSRF. `ws: true`: también pasa el WebSocket del tiempo real (ADR-0034).
  const proxy = { '/v1': { target: apiTarget, changeOrigin: false, ws: true } };
  return {
    plugins: [react(), tailwindcss(), webManifest()],
    server: { port, strictPort: true, https, proxy },
    preview: { port, strictPort: true, https, proxy },
    build: {
      // Obligatorio en toda app que use @umami/ui (ADR-0020): navegadores con light-dark() nativo.
      cssTarget: ['chrome123', 'edge123', 'firefox120', 'safari17.5'],
    },
  };
});
