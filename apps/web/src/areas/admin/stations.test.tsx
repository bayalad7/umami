// Pruebas de la pantalla de estaciones de la sucursal (sesión 1.3.5) con la app completa y la API falsa.

import type { Schemas } from '@umami/api-client';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import type { Session } from '../../access';
import { ids, problem, sessionWith, type FakeResponse } from '../../test/fake-api';
import { renderApp } from '../../test/render-app';

const stationsPath = `/s/${ids.centro}/admin/estaciones`;
const apiPath = `/v1/branches/${ids.centro}/stations`;

/** Una estación de ejemplo. */
function station(id: string, name: string, kind: Schemas['StationKind']): Schemas['Station'] {
  return {
    id,
    branch_id: ids.centro,
    name,
    kind,
    late_enabled: true,
    late_after_minutes: 15,
    sort: 0,
    archived_at: null,
  };
}

/** Una API falsa de estaciones con estado. `archive` decide cómo responde archivar. */
function stationsApi(session: Session, archive: () => FakeResponse) {
  const list = [station('019350a4-8000-7000-8000-0000000000f5', 'Barra fría', 'cold')];
  return (route: string, body: unknown): FakeResponse | undefined => {
    if (route === 'GET /v1/auth/session') return { status: 200, body: session };
    if (route === `GET ${apiPath}`) {
      return { status: 200, body: { data: list, page: { next_cursor: null, has_more: false } } };
    }
    if (route === `POST ${apiPath}`) {
      const input = body as Schemas['StationInput'];
      const created = {
        ...station('019350a4-8000-7000-8000-0000000000f6', input.name, input.kind),
        sort: 1,
      };
      list.push(created);
      return { status: 201, body: created };
    }
    if (route.endsWith('/archive')) return archive();
    return undefined;
  };
}

describe('las estaciones de la sucursal', () => {
  it('lista las estaciones y crea una nueva del tipo elegido', async () => {
    const { calls } = renderApp(
      stationsPath,
      stationsApi(sessionWith(['ADM']), () => ({ status: 500 })),
    );
    expect(
      await screen.findByRole('heading', { name: 'Estaciones de Centro' }),
    ).toBeInTheDocument();
    expect(screen.getByDisplayValue('Barra fría')).toBeInTheDocument();

    await userEvent.type(screen.getByRole('textbox', { name: 'Estación nueva' }), 'Plancha');
    await userEvent.click(screen.getByRole('button', { name: /Tipo/ }));
    await userEvent.click(await screen.findByRole('option', { name: 'Caliente' }));
    await userEvent.click(screen.getByRole('button', { name: 'Agregar estación' }));
    expect(await screen.findByDisplayValue('Plancha')).toBeInTheDocument();
    expect(calls.find((c) => c.method === 'POST' && c.path === apiPath)?.body).toEqual({
      name: 'Plancha',
      kind: 'hot',
      late_enabled: true,
      late_after_minutes: 15,
    });
  });

  it('archivar una estación en uso explica qué hacer', async () => {
    renderApp(
      stationsPath,
      stationsApi(sessionWith(['ADM']), () => ({
        status: 409,
        body: problem(409, 'STATION_IN_USE'),
      })),
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Archivar «Barra fría»' }));
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(/La estación está en uso/);
    });
  });
});
