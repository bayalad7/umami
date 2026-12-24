// main.tsx: el arranque de apps/web en el navegador.
//
// 1. Crea el cliente de la API con `baseUrl: ''`: las peticiones van al mismo origen (`/v1/…`), que en desarrollo
//    Vite pasa a la API (vite.config.ts) y en producción Caddy. La sesión viaja en la cookie.
// 2. Crea la caché de TanStack Query y el router, y los pinta en `#root`.
// 3. En producción, registra el service worker para que la app se pueda instalar (PWA).

import { createUmamiClient } from '@umami/api-client';
import { QueryClient } from '@tanstack/react-query';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { App, createAppRouter } from './router';

import './styles.css';

const api = createUmamiClient({ baseUrl: '' });

/**
 * La caché de Query.
 *
 * - `retry: 1`: si una lectura falla (la red de la sucursal se cortó un segundo), se reintenta una vez antes de mostrar
 *   el error. Las escrituras (`useMutation`) no se reintentan solas: eso lo decide cada pantalla con su
 *   `Idempotency-Key` (ADR-0013).
 */
const queryClient = new QueryClient({ defaultOptions: { queries: { retry: 1 } } });

const router = createAppRouter({ api, queryClient });

// `getElementById` puede devolver null; si falta `#root`, el HTML está mal y conviene saberlo de inmediato.
const root = document.getElementById('root');
if (root === null) {
  throw new Error('Falta <div id="root"> en index.html');
}

// StrictMode: en desarrollo, React pinta cada componente dos veces para encontrar efectos mal escritos. En producción
// no hace nada.
createRoot(root).render(
  <StrictMode>
    <App router={router} queryClient={queryClient} />
  </StrictMode>,
);

// `import.meta.env.PROD` lo pone Vite: verdadero solo en lo compilado. En desarrollo no se registra, para que el
// service worker no se interponga con los cambios en vivo.
if (import.meta.env.PROD && 'serviceWorker' in navigator) {
  // Si no se puede registrar (por ejemplo, un certificado en el que el navegador no confía), la app sigue funcionando,
  // solo que no se puede instalar: se avisa en la consola y nada más.
  navigator.serviceWorker.register('/sw.js').catch((error: unknown) => {
    console.warn('No se pudo registrar el service worker', error);
  });
}
