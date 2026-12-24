/**
 * Pinta apps/web completa en una dirección, con la API falsa y un historial en memoria: el mismo router y las mismas
 * guardas que en el navegador.
 *
 * @packageDocumentation
 */

import { QueryClient } from '@tanstack/react-query';
import { createMemoryHistory } from '@tanstack/react-router';
import { render } from '@testing-library/react';

import { App, createAppRouter } from '../router';
import { fakeApi, type FakeHandler } from './fake-api';

/**
 * Pinta la app en `path` y regresa el router (para leer a dónde llegó) y las peticiones que recibió la API.
 *
 * `retry: false`: en una prueba, un error de la API falsa se muestra de inmediato, sin reintentos que la hagan lenta.
 */
export function renderApp(path: string, handler: FakeHandler) {
  const { api, calls } = fakeApi(handler);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  // `createMemoryHistory`: un historial que vive en memoria, sin barra de direcciones; empieza en `path`.
  const history = createMemoryHistory({ initialEntries: [path] });
  const router = createAppRouter({ api, queryClient, history });
  render(<App router={router} queryClient={queryClient} />);
  return { router, calls };
}
