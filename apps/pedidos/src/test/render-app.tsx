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

/** Lo que recibió la API falsa. */
export interface FakeRequest {
  readonly method: string;
  readonly path: string;
  readonly body: unknown;
  readonly idempotencyKey: string | null;
}

/**
 * Cómo responde la API falsa: recibe la ruta (`/v1/storefronts/…`) y la petición completa. Regresar `'offline'` es como
 * quedarse sin red: la petición falla sin respuesta.
 */
export type FakeAnswer = FakeResponse | 'offline';
/** La respuesta, o una promesa de ella si el servidor falso tarda. */
export type FakeHandler = (path: string, request: FakeRequest) => FakeAnswer | Promise<FakeAnswer>;

/**
 * Pinta la app en `path` y regresa las páginas que pidió a la API (`calls`, sin los horarios, que se piden aparte), todas
 * las peticiones (`requests`), el router, la caché de Query (para simular que la página se actualizó) y cómo quitarla
 * (`unmount`, para simular que se recarga).
 *
 * El cliente de la API es el de verdad (`createUmamiClient`) con un `fetch` falso, sin red. `baseUrl` es un dominio
 * inventado (`.test`, reservado para pruebas): en Node, una petición necesita una dirección completa. `retry: false`:
 * un error de la API falsa se muestra de inmediato. `ticket` responde los boletos del tiempo real; por omisión no hay.
 */
export function renderApp(
  path: string,
  handler: FakeHandler,
  ticket: () => FakeAnswer = () => ({ status: 404, body: problem(404, 'NOT_FOUND') }),
) {
  const calls: string[] = [];
  const requests: FakeRequest[] = [];
  const api = createUmamiClient({
    baseUrl: 'https://umami.test',
    fetch: async (request) => {
      const requested = new URL(request.url).pathname;
      if (requested.startsWith('/v1/storefronts/')) calls.push(requested);
      // Los boletos del tiempo real van aparte: casi ninguna prueba los usa, y sin ellos la página pregunta cada cierto tiempo.
      const isTicket = requested.endsWith('/realtime-tickets');
      const text = await request.text();
      const received: FakeRequest = {
        method: request.method,
        path: requested,
        body: text === '' ? undefined : (JSON.parse(text) as unknown),
        idempotencyKey: request.headers.get('Idempotency-Key'),
      };
      if (!isTicket) requests.push(received);
      // Como el `fetch` de verdad: si la app cancela la petición (se tardó demasiado), falla aunque el servidor no conteste.
      const { signal } = request;
      const cancelled = new Promise<never>((_, reject) => {
        signal.addEventListener('abort', () => {
          reject(signal.reason as Error);
        });
      });
      const answer = await Promise.race([
        isTicket ? ticket() : handler(requested, received),
        cancelled,
      ]);
      if (answer === 'offline') throw new TypeError('Failed to fetch');
      return new Response(answer.body === undefined ? null : JSON.stringify(answer.body), {
        status: answer.status,
        headers: { 'Content-Type': 'application/json' },
      });
    },
  });
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  // `createMemoryHistory`: un historial que vive en memoria, sin barra de direcciones; empieza en `path`.
  const history = createMemoryHistory({ initialEntries: [path] });
  const router = createAppRouter({ api, queryClient, history });
  const { unmount } = render(<App router={router} queryClient={queryClient} />);
  return { router, calls, requests, queryClient, unmount };
}

/** Un problema de la API (RFC 9457) para las respuestas de error de la API falsa. */
export function problem(status: number, code: string) {
  return { type: 'about:blank', title: code, status, code, detail: code };
}
