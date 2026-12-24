// Pruebas de la tablet: emparejar, «¿Quién eres?», el PIN y el cambio obligatorio del PIN temporal (CU-023).

import type { Schemas } from '@umami/api-client';
import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';

import type { Session } from '../access';
import { ids, problem, sessionWith, type FakeResponse } from '../test/fake-api';
import { ApiError } from '../messages';
import { renderApp } from '../test/render-app';
import { changePinFailure } from './ChangePinScreen';

const lupe = '019350a4-7a00-7000-8000-0000000000b2';
const mario = '019350a4-7a00-7000-8000-0000000000b3';
const pedro = '019350a4-7a00-7000-8000-0000000000b4';

/** La tablet de sala de la sucursal Centro, ya emparejada. */
const device: Schemas['PairedDevice'] = {
  device: {
    id: '019350a4-7d00-7000-8000-0000000000d1',
    branch_id: ids.centro,
    name: 'Tablet de sala',
    kind: 'tablet',
    paired: true,
    last_seen_at: null,
    archived_at: null,
    created_at: '2026-12-01T12:00:00Z',
  },
  branch: { id: ids.centro, name: 'Centro' },
  company: { id: ids.company, name: 'Mariscos de ejemplo' },
};

/** El personal con PIN: Lupe puede entrar, Mario está bloqueado y Pedro tiene el PIN deshabilitado. */
const staff: Schemas['DeviceStaffMember'][] = [
  { user_id: lupe, name: 'Lupe Ficticia', roles: ['MES'], locked_until: null, pin_disabled: false },
  {
    user_id: mario,
    name: 'Mario Ficticio',
    roles: ['MES'],
    locked_until: '2099-01-01T20:05:00Z',
    pin_disabled: false,
  },
  {
    user_id: pedro,
    name: 'Pedro Ficticio',
    roles: ['COC'],
    locked_until: null,
    pin_disabled: true,
  },
];

/** La sesión de PIN de Lupe; con `temporary`, todavía tiene que cambiar el PIN. */
function lupeSession(temporary: boolean): Session {
  return sessionWith(['MES'], {
    kind: 'pin',
    user: { id: lupe, name: 'Lupe Ficticia', email: null },
    device_id: device.device.id,
    must_change_pin: temporary,
  });
}

/**
 * Una API falsa con estado: emparejada o no, y la sesión actual. El PIN de Lupe es «4826» (temporal) y, después de
 * cambiarlo, el nuevo.
 */
function tabletWorld({ paired, session = null }: { paired: boolean; session?: Session | null }) {
  const state = { paired, session, pin: '4826' };
  const handler = (route: string, body: unknown): FakeResponse | undefined => {
    switch (route) {
      case 'GET /v1/device':
        return state.paired
          ? { status: 200, body: device }
          : { status: 401, body: problem(401, 'UNAUTHENTICATED') };
      case 'POST /v1/devices/pair':
        if ((body as { pairing_code: string }).pairing_code !== 'K7QX-3M9P') {
          return { status: 401, body: problem(401, 'INVALID_PAIRING_CODE') };
        }
        state.paired = true;
        return { status: 200, body: device };
      case 'GET /v1/device/staff':
        return { status: 200, body: { data: staff, page: { next_cursor: null, has_more: false } } };
      case 'GET /v1/auth/session':
        return state.session === null
          ? { status: 401, body: problem(401, 'UNAUTHENTICATED') }
          : { status: 200, body: state.session };
      case 'POST /v1/device/sessions': {
        const { pin } = body as { pin: string };
        if (pin !== state.pin) return { status: 401, body: problem(401, 'INVALID_PIN') };
        state.session = lupeSession(state.pin === '4826');
        return { status: 200, body: state.session };
      }
      case 'PUT /v1/device/session/pin': {
        const { current_pin, new_pin } = body as { current_pin: string; new_pin: string };
        if (current_pin !== state.pin) return { status: 401, body: problem(401, 'INVALID_PIN') };
        if (new_pin === '1234') {
          return {
            status: 400,
            body: {
              ...problem(400, 'VALIDATION_FAILED'),
              errors: [
                {
                  pointer: '/new_pin',
                  code: 'PIN_TOO_SIMPLE',
                  message: 'Elige un PIN menos obvio.',
                },
              ],
            },
          };
        }
        state.pin = new_pin;
        state.session = lupeSession(false);
        return { status: 200, body: state.session };
      }
      case 'POST /v1/auth/logout':
        state.session = null;
        return { status: 204 };
    }
    return undefined;
  };
  return { state, handler };
}

/** Toca las teclas de un PIN y el botón de enviar. */
async function typePin(digits: string, submit: string) {
  for (const digit of digits) {
    await userEvent.click(screen.getByRole('button', { name: digit }));
  }
  await userEvent.click(screen.getByRole('button', { name: submit }));
}

afterEach(() => {
  // Por si una prueba usó el reloj falso.
  vi.useRealTimers();
});

describe('la tablet', () => {
  it('cuando vence un bloqueo, la persona se puede elegir sin recargar la tablet', async () => {
    // Reloj falso: `advanceTimersByTimeAsync` adelanta siete minutos sin esperarlos.
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const { handler } = tabletWorld({ paired: true });
    const locked = {
      user_id: mario,
      name: 'Mario Ficticio',
      roles: ['MES'],
      locked_until: new Date(Date.now() + 5 * 60_000).toISOString(),
      pin_disabled: false,
    };
    renderApp('/tablet', (route, body) =>
      route === 'GET /v1/device/staff'
        ? { status: 200, body: { data: [locked], page: { next_cursor: null, has_more: false } } }
        : handler(route, body),
    );
    expect(await screen.findByRole('button', { name: /Mario Ficticio/ })).toBeDisabled();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(7 * 60_000);
    });
    expect(screen.getByRole('button', { name: /Mario Ficticio/ })).toBeEnabled();
  });

  it('elegir el mismo PIN que ya se tiene se dice sin llamar a la API', async () => {
    const { handler } = tabletWorld({ paired: true, session: lupeSession(true) });
    const { calls } = renderApp('/tablet/cambiar-pin', handler);
    await screen.findByRole('heading', { name: 'Cambia tu PIN temporal' });
    await typePin('4826', 'Siguiente');
    await typePin('4826', 'Siguiente');
    expect(await screen.findByRole('alert')).toHaveTextContent('Ese es el PIN que ya tienes');
    expect(calls.some((call) => call.method === 'PUT')).toBe(false);
  });

  it('si la sesión vence mientras cambia el PIN, vuelve a «¿Quién eres?»', async () => {
    const { handler, state } = tabletWorld({ paired: true, session: lupeSession(true) });
    renderApp('/tablet/cambiar-pin', (route, body) =>
      route === 'PUT /v1/device/session/pin'
        ? { status: 401, body: problem(401, 'UNAUTHENTICATED') }
        : handler(route, body),
    );
    await screen.findByRole('heading', { name: 'Cambia tu PIN temporal' });
    state.session = null;
    await typePin('4826', 'Siguiente');
    await typePin('602815', 'Siguiente');
    await typePin('602815', 'Cambiar PIN');
    expect(await screen.findByRole('heading', { name: '¿Quién eres?' })).toBeInTheDocument();
  });

  it.each([
    { status: 403, code: 'PIN_DISABLED' as const, says: 'se deshabilitó' },
    { status: 429, code: 'PIN_LOCKED' as const, says: 'Espera 5 minutos' },
    { status: 429, code: 'RATE_LIMITED' as const, says: 'en esta tablet' },
  ])(
    'al cambiar el PIN, $code dice qué hacer, no «revisa la conexión»',
    ({ status, code, says }) => {
      const failure = changePinFailure(new ApiError(problem(status, code), '300'));
      expect(failure.step).toBe('current');
      expect(failure.message).toContain(says);
    },
  );

  it('sin emparejar pide el código; uno inventado no sirve y el bueno lleva a «¿Quién eres?»', async () => {
    const { handler } = tabletWorld({ paired: false });
    renderApp('/tablet', handler);
    const code = await screen.findByLabelText('Código de emparejamiento');
    await userEvent.type(code, 'AAAA-BBBB');
    await userEvent.click(screen.getByRole('button', { name: 'Emparejar tablet' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('El código no es válido');
    await userEvent.clear(code);
    await userEvent.type(code, 'K7QX-3M9P');
    await userEvent.click(screen.getByRole('button', { name: 'Emparejar tablet' }));
    expect(await screen.findByRole('heading', { name: '¿Quién eres?' })).toBeInTheDocument();
  });

  it('emparejada y sin sesión, la raíz lleva a «¿Quién eres?» y no deja elegir a quien está bloqueado', async () => {
    const { handler } = tabletWorld({ paired: true });
    const { router } = renderApp('/', handler);
    expect(await screen.findByRole('heading', { name: '¿Quién eres?' })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/tablet');
    // La lista llega después del encabezado: `findBy` espera a que aparezca.
    expect(await screen.findByRole('button', { name: /Lupe Ficticia/ })).toBeEnabled();
    expect(screen.getByRole('button', { name: /Mario Ficticio/ })).toBeDisabled();
    expect(screen.getByText(/Bloqueado hasta las/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Pedro Ficticio/ })).toBeDisabled();
    expect(screen.getByText(/PIN deshabilitado/)).toBeInTheDocument();
  });

  it('sin sesión, un área en una tablet emparejada lleva a «¿Quién eres?», no a la entrada con correo', async () => {
    const { handler } = tabletWorld({ paired: true });
    const { router } = renderApp(`/s/${ids.centro}/mesas`, handler);
    await screen.findByRole('heading', { name: '¿Quién eres?' });
    expect(router.state.location.pathname).toBe('/tablet');
  });

  it('PIN equivocado, luego el temporal: obliga a cambiarlo y después entra a su sucursal', async () => {
    const { handler, state } = tabletWorld({ paired: true });
    const { router } = renderApp('/tablet', handler);
    await userEvent.click(await screen.findByRole('button', { name: /Lupe Ficticia/ }));

    await typePin('1111', 'Entrar');
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'PIN incorrecto. Vuelve a intentarlo.',
    );

    await typePin('4826', 'Entrar');
    expect(
      await screen.findByRole('heading', { name: 'Cambia tu PIN temporal' }),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/tablet/cambiar-pin');

    // Actual, un nuevo muy fácil (la API lo rechaza y regresa a ese paso), y luego uno bueno que no coincide.
    await typePin('4826', 'Siguiente');
    await typePin('1234', 'Siguiente');
    await typePin('1234', 'Cambiar PIN');
    expect(await screen.findByRole('alert')).toHaveTextContent('Ese PIN es fácil de adivinar');
    await typePin('602815', 'Siguiente');
    await typePin('602816', 'Cambiar PIN');
    expect(await screen.findByRole('alert')).toHaveTextContent('Los dos PIN nuevos no coinciden');
    await typePin('602815', 'Siguiente');
    await typePin('602815', 'Cambiar PIN');

    expect(await screen.findByRole('heading', { name: 'Hola, Lupe Ficticia' })).toBeInTheDocument();
    expect(state.pin).toBe('602815');
  });

  it('«Cambiar de usuario» cierra la sesión de PIN y vuelve a «¿Quién eres?»', async () => {
    const { handler, state } = tabletWorld({ paired: true, session: lupeSession(false) });
    renderApp(`/s/${ids.centro}`, handler);
    await screen.findByRole('heading', { name: 'Hola, Lupe Ficticia' });
    const [change] = screen.getAllByRole('button', { name: 'Cambiar de usuario' });
    if (change === undefined) throw new Error('falta «Cambiar de usuario»');
    await userEvent.click(change);
    expect(await screen.findByRole('heading', { name: '¿Quién eres?' })).toBeInTheDocument();
    expect(state.session).toBeNull();
  });
});
