// Pruebas del historial de versiones del menú (sesión 1.3.5, CU-022 paso 6) con la app completa y la API falsa.

import type { Schemas } from '@umami/api-client';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import {
  ids,
  idempotencyKeyOf,
  problem,
  sessionWith,
  type FakeResponse,
} from '../../test/fake-api';
import { renderApp } from '../../test/render-app';

const historyPath = `/s/${ids.centro}/admin/menu/historial`;

/** Una versión de ejemplo. */
function version(
  n: number,
  format: Schemas['MenuVersionFormat'] = 'umami.menu/1',
): Schemas['MenuVersionSummary'] {
  return {
    version: n,
    label: format === 'seed' ? null : `Cambio ${String(n)}`,
    format,
    restorable: format !== 'seed',
    published_by: format === 'seed' ? null : { id: ids.user, name: 'Ana Ficticia' },
    created_at: '2026-12-24T18:40:00Z',
  };
}

/**
 * Una API falsa del historial: la primera página trae las versiones 9 y 8; la segunda (con el cursor «p2»), la 1 de la
 * semilla. `restore` decide cómo responde restaurar.
 */
function historyApi(restore: () => FakeResponse) {
  return (route: string): FakeResponse | undefined => {
    if (route === 'GET /v1/auth/session') return { status: 200, body: sessionWith(['ADM']) };
    if (route === 'GET /v1/menu/versions') return undefined; // La resuelve el manejador con la búsqueda, abajo.
    if (route.startsWith('POST /v1/menu/versions/')) return restore();
    return undefined;
  };
}

/** Pinta el historial; el cursor de la búsqueda decide la página (la API falsa solo ve método y ruta). */
function renderHistory(restore: () => FakeResponse) {
  let page = 0;
  const handler = historyApi(restore);
  return renderApp(historyPath, (route) => {
    if (route === 'GET /v1/menu/versions') {
      page++;
      return page === 1
        ? {
            status: 200,
            body: { data: [version(9), version(8)], page: { next_cursor: 'p2', has_more: true } },
          }
        : {
            status: 200,
            body: { data: [version(1, 'seed')], page: { next_cursor: null, has_more: false } },
          };
    }
    return handler(route);
  });
}

describe('el historial del menú', () => {
  it('muestra las versiones, marca la actual y solo ofrece restaurar las que se pueden', async () => {
    renderHistory(() => ({ status: 500 }));
    expect(await screen.findByRole('heading', { name: 'Historial del menú' })).toBeInTheDocument();
    const items = within(screen.getByRole('list', { name: 'Versiones del menú' })).getAllByRole(
      'listitem',
    );
    const newest = items[0];
    if (newest === undefined) throw new Error('faltan versiones');
    expect(within(newest).getByText('Actual')).toBeInTheDocument();
    expect(within(newest).getByText(/Ana Ficticia/)).toBeInTheDocument();
    // La actual no se restaura; la 8 sí.
    expect(
      screen.queryByRole('button', { name: 'Restaurar la versión 9' }),
    ).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Restaurar la versión 8' })).toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Ver versiones anteriores' }));
    expect(await screen.findByText(/Carga inicial del menú/)).toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: 'Restaurar la versión 1' }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: 'Ver versiones anteriores' }),
    ).not.toBeInTheDocument();
  });

  it('restaurar pide confirmación y dice qué versión quedó', async () => {
    const { calls } = renderHistory(() => ({
      status: 200,
      body: { menu_version: 10, restored_from: 8, problems: [] } satisfies Schemas['MenuRestored'],
    }));
    await userEvent.click(await screen.findByRole('button', { name: 'Restaurar la versión 8' }));
    const dialog = await screen.findByRole('alertdialog', { name: '¿Restaurar la versión 8?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Restaurar la versión 8' }));
    expect(
      await screen.findByText(
        'Listo: el menú quedó como en la versión 8. Se guardó como la versión 10.',
      ),
    ).toBeInTheDocument();
    expect(
      calls.filter((c) => c.method === 'POST' && c.path === '/v1/menu/versions/8/restore'),
    ).toHaveLength(1);
  });

  it('si el menú restaurado tendría errores (422), no se restaura y se ven los problemas', async () => {
    const invalid: Schemas['MenuProblem'] = {
      severity: 'error',
      code: 'UNPRICED_COMBINATIONS',
      message: 'La tostada de pulpo no tiene precio.',
      product_id: null,
      variant_id: null,
      group_id: null,
      option_id: null,
      branch_id: null,
      rule_ids: [],
    };
    renderHistory(() => ({
      status: 422,
      body: { ...problem(422, 'MENU_INVALID'), problems: [invalid] },
    }));
    await userEvent.click(await screen.findByRole('button', { name: 'Restaurar la versión 8' }));
    await userEvent.click(
      within(await screen.findByRole('alertdialog')).getByRole('button', {
        name: 'Restaurar la versión 8',
      }),
    );
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('La tostada de pulpo no tiene precio.');
    });
    expect(screen.getByRole('alert')).toHaveTextContent(/No se restauró/);
  });
});

describe('restaurar con la red mala', () => {
  it('si la primera vez el servidor falla (5xx), el reintento repite la llave y no restaura dos veces', async () => {
    let attempts = 0;
    // Una sola página: después del fallo el historial se vuelve a pedir y tiene que seguir mostrando la versión 8.
    const restore = historyApi(() =>
      ++attempts === 1
        ? { status: 503, body: problem(503, 'SERVICE_UNAVAILABLE') }
        : {
            status: 200,
            body: {
              menu_version: 10,
              restored_from: 8,
              problems: [],
            } satisfies Schemas['MenuRestored'],
          },
    );
    const { calls } = renderApp(historyPath, (route) =>
      route === 'GET /v1/menu/versions'
        ? {
            status: 200,
            body: { data: [version(9), version(8)], page: { next_cursor: null, has_more: false } },
          }
        : restore(route),
    );
    for (let i = 0; i < 2; i++) {
      await userEvent.click(await screen.findByRole('button', { name: 'Restaurar la versión 8' }));
      await userEvent.click(
        within(await screen.findByRole('alertdialog')).getByRole('button', {
          name: 'Restaurar la versión 8',
        }),
      );
      await waitFor(() => {
        expect(attempts).toBe(i + 1);
      });
    }
    expect(
      await screen.findByText(/Listo: el menú quedó como en la versión 8/),
    ).toBeInTheDocument();
    const keys = calls
      .filter((c) => c.method === 'POST' && c.path === '/v1/menu/versions/8/restore')
      .map(idempotencyKeyOf);
    expect(keys).toHaveLength(2);
    expect(keys[0]).not.toBeNull();
    expect(keys[1]).toBe(keys[0]);
  });
});
