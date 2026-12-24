// Pruebas de la pantalla de entrada (LoginScreen.tsx) con la API falsa.

import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import type { Session } from '../access';
import { ids, problem, sessionWith } from '../test/fake-api';
import { renderApp } from '../test/render-app';
import { loginErrorMessage } from './LoginScreen';

/** Escribe correo y contraseña y toca «Entrar». */
async function signIn(email: string, password: string) {
  await userEvent.type(await screen.findByLabelText('Correo'), email);
  await userEvent.type(screen.getByLabelText('Contraseña'), password);
  await userEvent.click(screen.getByRole('button', { name: 'Entrar' }));
}

describe('la entrada', () => {
  it('con la contraseña correcta entra y regresa a donde iba', async () => {
    let session: Session | null = null;
    const { calls, router } = renderApp(
      `/entrar?redirect=${encodeURIComponent(`/s/${ids.centro}/caja`)}`,
      (route) => {
        if (route === 'GET /v1/auth/session') {
          return session === null
            ? { status: 401, body: problem(401, 'UNAUTHENTICATED') }
            : { status: 200, body: session };
        }
        if (route === 'POST /v1/auth/login') {
          session = sessionWith(['CAJ']);
          return { status: 200, body: session };
        }
        return undefined;
      },
    );
    await signIn('ana@ejemplo.test', 'mariscos de la costa 2026');
    expect(await screen.findByRole('heading', { name: 'Caja' })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe(`/s/${ids.centro}/caja`);
    // La web pide la sesión en la cookie: no manda `delivery` (la API usa `cookie` por omisión) y nunca ve el token.
    expect(calls).toContainEqual({
      method: 'POST',
      path: '/v1/auth/login',
      body: { email: 'ana@ejemplo.test', password: 'mariscos de la costa 2026' },
    });
  });

  it('una contraseña equivocada dice que no coinciden, sin decir si el correo existe', async () => {
    renderApp('/entrar', (route) =>
      route === 'POST /v1/auth/login'
        ? { status: 401, body: problem(401, 'INVALID_CREDENTIALS') }
        : route === 'GET /v1/auth/session'
          ? { status: 401, body: problem(401, 'UNAUTHENTICATED') }
          : undefined,
    );
    await signIn('ana@ejemplo.test', 'no es esta');
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'El correo o la contraseña no coinciden.',
    );
  });

  it('con los campos vacíos lo dice junto a cada campo y no llama a la API', async () => {
    const { calls } = renderApp('/entrar', (route) =>
      route === 'GET /v1/auth/session'
        ? { status: 401, body: problem(401, 'UNAUTHENTICATED') }
        : undefined,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Entrar' }));
    expect(screen.getByText('Escribe tu correo.')).toBeInTheDocument();
    expect(screen.getByText('Escribe tu contraseña.')).toBeInTheDocument();
    expect(calls.some((call) => call.path === '/v1/auth/login')).toBe(false);
  });
});

describe('loginErrorMessage', () => {
  it.each([
    {
      name: 'demasiados intentos, con los minutos redondeados hacia arriba',
      retryAfter: '61',
      text: 'Espera 2 minutos',
    },
    { name: 'menos de un minuto dice «1 minuto»', retryAfter: '20', text: 'Espera 1 minuto y' },
    { name: 'sin Retry-After, un minuto', retryAfter: null, text: 'Espera 1 minuto y' },
  ])('$name', ({ retryAfter, text }) => {
    expect(loginErrorMessage(problem(429, 'RATE_LIMITED'), retryAfter)).toContain(text);
  });

  it('cualquier otro error pide revisar la conexión', () => {
    expect(loginErrorMessage(new TypeError('Failed to fetch'), null)).toBe(
      'No pudimos entrar. Revisa la conexión e inténtalo otra vez.',
    );
  });
});
