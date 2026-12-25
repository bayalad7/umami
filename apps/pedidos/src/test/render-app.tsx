/**
 * Pinta apps/pedidos completa en una dirección, con una API falsa y un historial en memoria: el mismo router que en el
 * navegador.
 *
 * @packageDocumentation
 */

import { createUmamiClient } from '@umami/api-client';
import { QueryClient } from '@tanstack/react-query';
import { createMemoryHistory } from '@tanstack/react-router';
import { render } from '@testing-library/react';

import { App, createAppRouter } from '../router';

/** Lo que responde la API falsa: el código y el cuerpo JSON. */
export interface FakeResponse {
  readonly status: number;
  readonly body?: unknown;
}

/** Cómo responde la API falsa: recibe la ruta (`/v1/storefronts/…`) y regresa la respuesta. */
export type FakeHandler = (path: string) => FakeResponse;

/**
 * Pinta la app en `path` y regresa las rutas que pidió a la API (para ver cuántas veces y cuáles), el router y la caché
 * de Query (para simular que la página se actualizó).
 *
 * El cliente de la API es el de verdad (`createUmamiClient`) con un `fetch` falso, sin red. `baseUrl` es un dominio
 * inventado (`.test`, reservado para pruebas): en Node, una petición necesita una dirección completa. `retry: false`:
 * un error de la API falsa se muestra de inmediato.
 */
export function renderApp(path: string, handler: FakeHandler) {
  const calls: string[] = [];
  const api = createUmamiClient({
    baseUrl: 'https://umami.test',
    fetch: (request) => {
      const requested = new URL(request.url).pathname;
      calls.push(requested);
      const answer = handler(requested);
      return Promise.resolve(
        new Response(answer.body === undefined ? null : JSON.stringify(answer.body), {
          status: answer.status,
          headers: { 'Content-Type': 'application/json' },
        }),
      );
    },
  });
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  // `createMemoryHistory`: un historial que vive en memoria, sin barra de direcciones; empieza en `path`.
  const history = createMemoryHistory({ initialEntries: [path] });
  const router = createAppRouter({ api, queryClient, history });
  render(<App router={router} queryClient={queryClient} />);
  return { router, calls, queryClient };
}

/** Un problema de la API (RFC 9457) para las respuestas de error de la API falsa. */
export function problem(status: number, code: string) {
  return { type: 'about:blank', title: code, status, code, detail: code };
}
