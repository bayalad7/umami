// Vite de apps/pedidos, la web de pedidos de los clientes (ADR-0007, ADR-0029): `pnpm --filter @umami/pedidos dev`
// (desarrollo) y `build` (dist/).
//
// Cómo funciona en desarrollo:
// - **HTTPS en https://localhost:5181**, con el mismo certificado de mkcert que apps/web
//   (`scripts/servicios/certificado-web.sh` lo deja en `apps/pedidos/.certs/`). La página todavía no guarda sesión,
//   pero el carrito y el pago (1.4.4) sí, y el celular del cliente siempre la verá por HTTPS: así desarrollo se parece
//   a producción desde el principio.
// - **Un proxy de `/v1` hacia la API** (`http://127.0.0.1:8090`): para el navegador, la página y la API son el MISMO
//   origen. En producción, la misma API sirve la página compilada (ADR-0029 §4, tramo C de la 1.4.1).
//
// Por qué el puerto 5181 fijo (`strictPort`): el 5180 es de apps/web, y las dos se pueden correr a la vez.

import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';

import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

/** El puerto de la web de pedidos en desarrollo y en `vite preview`. */
const port = 5181;

/** Dónde está la API en desarrollo. Se puede cambiar con `UMAMI_API_PROXY` (por ejemplo, otra computadora). */
const apiTarget = process.env.UMAMI_API_PROXY ?? 'http://127.0.0.1:8090';

/** El certificado de desarrollo (no se sube a git: `.gitignore`). */
const certDir = resolve(import.meta.dirname, '.certs');
const certFile = resolve(certDir, 'localhost.pem');
const keyFile = resolve(certDir, 'localhost-key.pem');

/** Lee el certificado de desarrollo. Si no existe, detiene Vite con lo que hay que correr. */
function devCertificate(): { cert: Buffer; key: Buffer } {
  if (!existsSync(certFile) || !existsSync(keyFile)) {
    throw new Error(
      'Falta el certificado HTTPS de desarrollo en apps/pedidos/.certs/.\n' +
        'Corre una vez: brew install mkcert && mkcert -install\n' +
        'y después:     scripts/servicios/certificado-web.sh',
    );
  }
  return { cert: readFileSync(certFile), key: readFileSync(keyFile) };
}

// `command` dice si es `serve` (dev y preview) o `build`. El certificado solo se lee al servir; compilar (y el CI) no
// lo necesita.
export default defineConfig(({ command }) => {
  const serving = command === 'serve';
  const https = serving ? devCertificate() : undefined;
  // `changeOrigin: false` (el valor de fábrica) conserva `Host: localhost:5181`, como en apps/web.
  // `ws: true`: también pasa el WebSocket del tiempo real (ADR-0034).
  const proxy = { '/v1': { target: apiTarget, changeOrigin: false, ws: true } };
  return {
    plugins: [react(), tailwindcss()],
    // El `.env` de la raíz, el mismo de la API. Vite solo pone en la página las variables que empiezan con `VITE_`: las
    // demás (contraseñas, conexiones) no salen de aquí.
    envDir: resolve(import.meta.dirname, '../..'),
    server: { port, strictPort: true, https, proxy },
    preview: { port, strictPort: true, https, proxy },
    build: {
      // Obligatorio en toda app que use @umami/ui (ADR-0020): navegadores con light-dark() nativo.
      cssTarget: ['chrome123', 'edge123', 'firefox120', 'safari17.5'],
    },
  };
});
