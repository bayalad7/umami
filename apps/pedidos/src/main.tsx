// main.tsx: el arranque de apps/pedidos en el navegador.
//
// 1. Crea el cliente de la API con `baseUrl: ''`: las peticiones van al mismo origen (`/v1/…`), que en desarrollo Vite
//    pasa a la API (vite.config.ts) y en producción atiende la misma API que sirve la página (ADR-0029 §4).
// 2. Crea la caché de TanStack Query y el router, y los pinta en `#root`.
//
// Sin service worker: la página todavía no se instala como app (ADR-0029 §6, P-092).

import { createUmamiClient } from '@umami/api-client';
import { QueryClient } from '@tanstack/react-query';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { App, createAppRouter } from './router';
import { StorefrontError } from './storefront/api';

import './styles.css';

const api = createUmamiClient({ baseUrl: '' });

/**
 * La caché de Query. `retry: 1`: si la red del celular se corta un segundo, se reintenta una vez antes de mostrar
 * «No pudimos cargar el menú». Una dirección que no existe (404) no se reintenta: el router la convierte en «no
 * encontrado» al primer intento.
 */
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (failures, error) =>
        failures < 1 && !(error instanceof StorefrontError && error.status === 404),
    },
  },
});

const router = createAppRouter({ api, queryClient });

// `getElementById` puede devolver null; si falta `#root`, el HTML está mal y conviene saberlo de inmediato.
const root = document.getElementById('root');
if (root === null) {
  throw new Error('Falta <div id="root"> en index.html');
}

createRoot(root).render(
  <StrictMode>
    <App router={router} queryClient={queryClient} />
  </StrictMode>,
);
