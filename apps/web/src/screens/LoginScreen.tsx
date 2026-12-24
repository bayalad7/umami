/**
 * La entrada con correo y contraseña (`POST /v1/auth/login`, ADR-0026 §3).
 *
 * Cómo funciona: la API responde la sesión y pone la cookie `__Host-umami_session` (la app nunca ve el token). La
 * pantalla guarda la sesión en la caché de Query y va a donde iba la persona (`?redirect=`) o a la raíz, que la lleva a
 * elegir empresa, sucursal o directo a su única sucursal.
 *
 * Por qué así: los mensajes de error no dicen si el correo existe (la API tampoco lo dice) y el de «demasiados
 * intentos» dice cuánto esperar, con el `Retry-After` de la API.
 *
 * @packageDocumentation
 */

import { isProblem, type Schemas } from '@umami/api-client';
import { Button, TextField } from '@umami/ui';
import { useMutation } from '@tanstack/react-query';
import { useNavigate, useRouteContext, useSearch } from '@tanstack/react-router';
import { useState, type SubmitEvent } from 'react';

import { isSafeRedirect } from '../access';
import { sessionKey } from '../session';
import { CenteredPage } from './common';

/** Lo que se escribe en la entrada. */
type Credentials = Schemas['LoginRequest'];

/**
 * El mensaje de error para la persona según lo que respondió la API.
 *
 * @param error El cuerpo del error (Problem Details) o lo que haya lanzado `fetch`.
 * @param retryAfter El encabezado `Retry-After` en segundos, si vino.
 */
export function loginErrorMessage(error: unknown, retryAfter: string | null): string {
  if (isProblem(error)) {
    if (error.code === 'INVALID_CREDENTIALS') {
      return 'El correo o la contraseña no coinciden.';
    }
    if (error.code === 'RATE_LIMITED') {
      // Se redondea hacia arriba: «espera 1 minuto» aunque falten 20 segundos.
      const minutes = Math.max(1, Math.ceil(Number(retryAfter ?? '60') / 60));
      return `Demasiados intentos. Espera ${String(minutes)} ${minutes === 1 ? 'minuto' : 'minutos'} y vuelve a intentarlo.`;
    }
  }
  return 'No pudimos entrar. Revisa la conexión e inténtalo otra vez.';
}

/** Error de la entrada con el encabezado `Retry-After` (para el mensaje de «demasiados intentos»). */
class LoginError extends Error {
  constructor(
    readonly problem: unknown,
    readonly retryAfter: string | null,
  ) {
    super('No se pudo entrar');
  }
}

/** La pantalla de entrada. */
export function LoginScreen() {
  // `useRouteContext({ from: '__root__' })`: el contexto de la raíz (el cliente de la API y la caché de Query).
  const { api, queryClient } = useRouteContext({ from: '__root__' });
  const { redirect } = useSearch({ from: '/entrar' });
  const navigate = useNavigate();

  // Estado local del formulario: lo que va escribiendo la persona y si intentó enviar con algo vacío.
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [triedEmpty, setTriedEmpty] = useState(false);

  /**
   * La petición de entrada.
   *
   * Concepto — `useMutation`: para escrituras (no se guardan en caché como las lecturas). Da `mutate` para lanzarla,
   * `isPending` mientras espera y `error` si falló.
   */
  const login = useMutation({
    mutationFn: async (credentials: Credentials) => {
      const { data, error, response } = await api.POST('/v1/auth/login', { body: credentials });
      if (data === undefined) {
        throw new LoginError(error, response.headers.get('Retry-After'));
      }
      return data;
    },
    onSuccess: async (session) => {
      queryClient.setQueryData(sessionKey, session);
      // A donde iba, si es de esta app; si no, a la raíz, que decide (empresa, sucursal o la única sucursal).
      await (isSafeRedirect(redirect) ? navigate({ href: redirect }) : navigate({ to: '/' }));
    },
  });

  const onSubmit = (event: SubmitEvent<HTMLFormElement>) => {
    // Sin esto, el navegador recargaría la página al enviar el formulario.
    event.preventDefault();
    if (email.trim() === '' || password === '') {
      setTriedEmpty(true);
      return;
    }
    login.mutate({ email: email.trim(), password });
  };

  const failure =
    login.error instanceof LoginError
      ? loginErrorMessage(login.error.problem, login.error.retryAfter)
      : login.error === null
        ? undefined
        : loginErrorMessage(login.error, null);

  return (
    <CenteredPage title="Entrar">
      {/* noValidate: los errores los dice la pantalla, en español y junto a su campo, no el globo del navegador. */}
      <form className="grid gap-4" onSubmit={onSubmit} noValidate>
        <TextField
          label="Correo"
          type="email"
          name="email"
          autoComplete="username"
          value={email}
          onChange={setEmail}
          errorMessage={triedEmpty && email.trim() === '' ? 'Escribe tu correo.' : undefined}
        />
        <TextField
          label="Contraseña"
          type="password"
          name="password"
          autoComplete="current-password"
          value={password}
          onChange={setPassword}
          errorMessage={triedEmpty && password === '' ? 'Escribe tu contraseña.' : undefined}
        />
        {failure === undefined ? null : (
          // role="alert": el lector de pantalla lo lee en cuanto aparece.
          <p role="alert" className="text-error-text">
            {failure}
          </p>
        )}
        <Button type="submit" isPending={login.isPending} className="w-full">
          Entrar
        </Button>
      </form>
    </CenteredPage>
  );
}
