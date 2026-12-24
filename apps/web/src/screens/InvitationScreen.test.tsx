// Pruebas de la pantalla para aceptar una invitación (CU-040): los dos caminos, la cuenta que ya existe y el enlace
// que ya no sirve.

import type { Schemas } from '@umami/api-client';
import { focusManager } from '@tanstack/react-query';
import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import type { Session } from '../access';
import { ids, problem, sessionWith, type FakeResponse } from '../test/fake-api';
import { renderApp } from '../test/render-app';
import { invitationToken, passwordProblem } from './InvitationScreen';

/** Un token con la forma de uno de verdad (prefijo y 43 caracteres), inventado. */
const token = `umi_${'A'.repeat(43)}`;
const link = `/invitacion#${token}`;
const acceptPath = `/v1/invitations/${token}/accept`;

const preview: Schemas['InvitationPreview'] = {
  email: 'nora@ejemplo.test',
  company: { id: ids.company, name: 'Mariscos de ejemplo' },
  branch_name: 'Centro',
  invited_by: { id: ids.user, name: 'Ana Ficticia' },
  roles: ['MES'],
  expires_at: '2026-12-30T18:00:00Z',
};

/** La sesión de Nora después de aceptar: mesera en Centro. */
const nora = sessionWith(['MES'], {
  user: { id: ids.user, name: 'Nora Ficticia', email: 'nora@ejemplo.test' },
});

/**
 * La API falsa de la invitación. `existing`: el correo ya tiene cuenta (su contraseña es «contraseña de siempre
 * 2026»). `session`: la sesión con la que llega.
 */
function invitationWorld({
  existing = false,
  session = null,
}: {
  existing?: boolean;
  session?: Session | null;
}) {
  const state = { session, used: false };
  const handler = (route: string, body: unknown): FakeResponse | undefined => {
    switch (route) {
      case `GET /v1/invitations/${token}`:
        return state.used
          ? { status: 404, body: problem(404, 'NOT_FOUND') }
          : { status: 200, body: preview };
      case 'GET /v1/auth/session':
        return state.session === null
          ? { status: 401, body: problem(401, 'UNAUTHENTICATED') }
          : { status: 200, body: state.session };
      case 'POST /v1/auth/login': {
        const { password } = body as { password: string };
        if (!existing || password !== 'contraseña de siempre 2026') {
          return { status: 401, body: problem(401, 'INVALID_CREDENTIALS') };
        }
        state.session = sessionWith([], { user: nora.user, company: null, branches: [] });
        return { status: 200, body: state.session };
      }
      case `POST ${acceptPath}`: {
        const withAccount = (body as { password?: string }).password !== undefined;
        if (withAccount && existing)
          return { status: 401, body: problem(401, 'INVALID_CREDENTIALS') };
        if (!withAccount && state.session === null)
          return { status: 401, body: problem(401, 'UNAUTHENTICATED') };
        state.used = true;
        state.session = nora;
        return { status: 200, body: nora };
      }
      case 'POST /v1/auth/logout':
        state.session = null;
        return { status: 204 };
    }
    return undefined;
  };
  return { state, handler };
}

describe('la invitación', () => {
  it('quien no tiene cuenta pone su nombre y su contraseña, acepta y llega a su sucursal', async () => {
    const { handler } = invitationWorld({});
    const { calls, router } = renderApp(link, handler);
    expect(
      await screen.findByRole('heading', { name: 'Te invitan a Mariscos de ejemplo' }),
    ).toBeInTheDocument();
    expect(screen.getByText(/Ana Ficticia te invita a trabajar en/)).toHaveTextContent(
      'como Mesero',
    );
    await userEvent.type(screen.getByLabelText('Tu nombre'), 'Nora Ficticia');
    await userEvent.type(screen.getByLabelText('Crea tu contraseña'), 'ceviche de pescado fresco');
    await userEvent.click(screen.getByRole('button', { name: 'Crear mi cuenta y aceptar' }));
    expect(await screen.findByRole('heading', { name: 'Hola, Nora Ficticia' })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe(`/s/${ids.centro}`);
    expect(calls).toContainEqual({
      method: 'POST',
      path: acceptPath,
      body: { name: 'Nora Ficticia', password: 'ceviche de pescado fresco' },
    });
  });

  it('una contraseña corta se dice en el campo y no llama a la API', async () => {
    const { handler } = invitationWorld({});
    const { calls } = renderApp(link, handler);
    await userEvent.type(await screen.findByLabelText('Tu nombre'), 'Nora');
    await userEvent.type(screen.getByLabelText('Crea tu contraseña'), 'corta');
    await userEvent.click(screen.getByRole('button', { name: 'Crear mi cuenta y aceptar' }));
    expect(screen.getByText(/La contraseña lleva de 15 a 128 caracteres/)).toBeInTheDocument();
    expect(calls.some((call) => call.path === acceptPath)).toBe(false);
  });

  it('si el correo ya tiene cuenta, pasa a «Ya tengo cuenta»: entra con su contraseña y acepta', async () => {
    const { handler } = invitationWorld({ existing: true });
    renderApp(link, handler);
    await userEvent.type(await screen.findByLabelText('Tu nombre'), 'Nora');
    await userEvent.type(screen.getByLabelText('Crea tu contraseña'), 'otra frase cualquiera');
    await userEvent.click(screen.getByRole('button', { name: 'Crear mi cuenta y aceptar' }));
    expect(await screen.findByText(/Ese correo ya tiene cuenta en Umami/)).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText('Tu contraseña'), 'contraseña de siempre 2026');
    await userEvent.click(screen.getByRole('button', { name: 'Entrar y aceptar' }));
    expect(await screen.findByRole('heading', { name: 'Hola, Nora Ficticia' })).toBeInTheDocument();
  });

  it('con la sesión del mismo correo solo pide confirmar', async () => {
    const { handler } = invitationWorld({
      existing: true,
      session: sessionWith(['CAJ'], {
        user: nora.user,
        company: { id: ids.otherCompany, name: 'Tacos de ejemplo' },
      }),
    });
    const { calls } = renderApp(link, handler);
    await userEvent.click(await screen.findByRole('button', { name: 'Aceptar invitación' }));
    expect(await screen.findByRole('heading', { name: 'Hola, Nora Ficticia' })).toBeInTheDocument();
    expect(calls).toContainEqual({ method: 'POST', path: acceptPath, body: {} });
  });

  it('con la sesión de otra persona, pide salir y después ofrece los dos caminos', async () => {
    const { handler, state } = invitationWorld({ session: sessionWith(['ADM']) });
    renderApp(link, handler);
    // Se busca por el texto: «Cargando…» también es un `status`.
    expect(
      await screen.findByText(/Esta invitación es para nora@ejemplo.test/),
    ).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Salir para aceptarla' }));
    expect(await screen.findByLabelText('Tu nombre')).toBeInTheDocument();
    expect(state.session).toBeNull();
  });

  it('si no se pudo cerrar la sesión de la otra persona, lo dice y no ofrece crear la cuenta', async () => {
    const { handler } = invitationWorld({ session: sessionWith(['ADM']) });
    renderApp(link, (route, body) =>
      route === 'POST /v1/auth/logout'
        ? { status: 500, body: problem(500, 'INTERNAL_ERROR') }
        : handler(route, body),
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Salir para aceptarla' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('sigue abierta en este equipo');
    expect(screen.queryByLabelText('Tu nombre')).not.toBeInTheDocument();
  });

  it('si al volver a la pestaña falla la actualización, no se pierde lo escrito', async () => {
    const { handler } = invitationWorld({});
    const state = { limited: false };
    const { calls } = renderApp(link, (route, body) =>
      state.limited && route.startsWith('GET /v1/invitations/')
        ? { status: 429, body: problem(429, 'RATE_LIMITED') }
        : handler(route, body),
    );
    await userEvent.type(await screen.findByLabelText('Tu nombre'), 'Nora');
    state.limited = true;
    const before = calls.length;
    // `focusManager` es como Query se entera de que la pestaña volvió a verse; aquí se simula irse y regresar.
    act(() => {
      focusManager.setFocused(false);
      focusManager.setFocused(true);
    });
    await waitFor(() => {
      expect(calls.length).toBeGreaterThan(before);
    });
    focusManager.setFocused(undefined);
    expect(await screen.findByLabelText('Tu nombre')).toHaveValue('Nora');
    expect(screen.queryByText('No pudimos abrir la invitación')).not.toBeInTheDocument();
  });

  it('un enlace usado, vencido o reemplazado dice que ya no sirve', async () => {
    const { handler, state } = invitationWorld({});
    state.used = true;
    renderApp(link, handler);
    expect(
      await screen.findByRole('heading', { name: 'Este enlace ya no sirve' }),
    ).toBeInTheDocument();
  });

  it('sin token, o con uno que no tiene la forma, ni siquiera pregunta a la API', async () => {
    const { handler } = invitationWorld({});
    const { calls } = renderApp('/invitacion#umi_corto', handler);
    expect(
      await screen.findByRole('heading', { name: 'Este enlace ya no sirve' }),
    ).toBeInTheDocument();
    expect(calls.some((call) => call.path.startsWith('/v1/invitations/'))).toBe(false);
  });
});

describe('invitationToken y passwordProblem', () => {
  it.each([
    { hash: token, ok: true },
    { hash: `#${token}`, ok: true },
    { hash: '', ok: false },
    { hash: `ums_${'A'.repeat(43)}`, ok: false },
    { hash: `${token}x`, ok: false },
  ])('«$hash» → $ok', ({ hash, ok }) => {
    expect(invitationToken(hash) !== null).toBe(ok);
  });

  it('cuenta caracteres como la API: 15 con acentos sirven, 14 no', () => {
    expect(passwordProblem('ñandú camarónes')).toBeUndefined();
    expect(passwordProblem('ñandú camarone')).toBeDefined();
  });
});
