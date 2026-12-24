/**
 * Aceptar una invitación por correo (CU-040, ADR-0026 §4): la pantalla que abre el enlace
 * `<UMAMI_WEB_URL>/invitacion#umi_…`.
 *
 * Cómo funciona:
 * 1. Lee el token de lo que va después de `#` (el navegador no lo manda al servidor web ni en `Referer`) y pide la
 *    invitación (`GET /v1/invitations/{token}`): quién invita, a qué empresa y sucursal, con qué rol.
 * 2. Ofrece dos caminos, porque la API **no dice** si el correo ya tiene cuenta:
 *    - «Es mi primera vez en Umami»: nombre y contraseña; la cuenta se crea al aceptar.
 *    - «Ya tengo cuenta»: la contraseña de siempre; primero entra (`POST /v1/auth/login`) y después acepta.
 *    Si ya hay una sesión con ese mismo correo, solo pide confirmar.
 * 3. Acepta (`POST /v1/invitations/{token}/accept`): la API responde una sesión ya en la empresa que invita; la pantalla
 *    la guarda y va a la raíz, sin dejar el enlace en el historial (`replace`).
 *
 * Por qué así: si «crear mi contraseña» choca con un correo que ya tiene cuenta, la API responde como un inicio de
 * sesión fallido (`401 INVALID_CREDENTIALS`) y la pantalla pasa a «Ya tengo cuenta»; nunca se le dice a nadie más si
 * un correo existe.
 *
 * @packageDocumentation
 */

import type { Schemas } from '@umami/api-client';
import { Button, Choice, ChoiceGroup, TextField } from '@umami/ui';
import { useMutation, useQuery } from '@tanstack/react-query';
import { useLocation, useNavigate, useRouteContext } from '@tanstack/react-router';
import { useState, type SubmitEvent } from 'react';

import type { Session } from '../access';
import { ApiError, firstFieldMessage, networkMessage, waitText } from '../messages';
import { closeSession, replaceSession, sessionKey, sessionQuery } from '../session';
import { CenteredPage, Notice, PendingScreen } from './common';
import { logoutErrorMessage } from './LogoutButton';
import { loginErrorMessage } from './LoginScreen';
import { rolesText } from './roles';

/** Lo que muestra el enlace: quién invita, a dónde y con qué rol. */
type Preview = Schemas['InvitationPreview'];

/** Un token de invitación: el prefijo `umi_` y 43 caracteres (32 bytes en base64url, ADR-0026 §1). */
const TOKEN = /^umi_[A-Za-z0-9_-]{43}$/;

/** El token de la dirección, o `null` si lo que hay después de `#` no tiene la forma de uno. */
export function invitationToken(hash: string): string | null {
  // TanStack Router da el fragmento sin «#»; por si acaso, se quita si viene.
  const value = hash.startsWith('#') ? hash.slice(1) : hash;
  return TOKEN.test(value) ? value : null;
}

/**
 * La contraseña nueva: de 15 a 128 caracteres (ADR-0026 §2), contados como los cuenta la API: caracteres (puntos de
 * código) después de normalizar a NFC, no bytes. La API vuelve a revisar (y además rechaza las comunes).
 */
export function passwordProblem(password: string): string | undefined {
  // `Array.from` separa el texto en puntos de código, como `utf8.RuneCountInString` en Go.
  const length = Array.from(password.normalize('NFC')).length;
  if (length < 15 || length > 128) {
    return 'La contraseña lleva de 15 a 128 caracteres. Una frase de tres o cuatro palabras sirve.';
  }
  return undefined;
}

/** La pantalla de la invitación. */
export function InvitationScreen() {
  const { api } = useRouteContext({ from: '__root__' });
  const hash = useLocation({ select: (location) => location.hash });
  const token = invitationToken(hash);

  const preview = useQuery({
    queryKey: ['invitation', token],
    // `enabled`: sin token válido ni siquiera se pregunta a la API.
    enabled: token !== null,
    queryFn: async (): Promise<Preview | null> => {
      if (token === null) return null;
      const { data, response } = await api.GET('/v1/invitations/{invitation_token}', {
        params: { path: { invitation_token: token } },
      });
      if (data !== undefined) return data;
      // 404: no existe, ya se usó, venció o la reemplazó otra (la API no dice cuál, a propósito).
      if (response.status === 404) return null;
      throw new Error(`No se pudo leer la invitación (HTTP ${String(response.status)})`);
    },
    // Un enlace que no sirve no se vuelve a intentar.
    retry: false,
  });
  const session = useQuery(sessionQuery(api));

  if (token === null || preview.data === null) {
    return <LinkNotValid />;
  }
  if (preview.isPending || session.isPending) {
    return <PendingScreen />;
  }
  // Solo si nunca hubo respuesta: al volver a la pestaña (de copiar la contraseña, por ejemplo) se pregunta otra vez, y
  // si esa vez falla no se le borra a la persona lo que ya escribió.
  if (preview.data === undefined || session.data === undefined) {
    return (
      <Notice icon="error" title="No pudimos abrir la invitación">
        <p>{networkMessage}</p>
      </Notice>
    );
  }
  return <Invitation token={token} preview={preview.data} session={session.data} />;
}

/** El enlace no sirve: no existe, ya se usó, venció o lo reemplazó otro. */
function LinkNotValid() {
  return (
    <Notice icon="warning" title="Este enlace ya no sirve">
      <p>
        Puede que ya se haya usado, que haya vencido (dura 7 días) o que te hayan mandado uno más
        nuevo. Pide al administrador que te invite otra vez.
      </p>
    </Notice>
  );
}

/** La invitación válida: el resumen y el camino que toque según la sesión. */
function Invitation({
  token,
  preview,
  session,
}: {
  token: string;
  preview: Preview;
  session: Session | null;
}) {
  const { api, queryClient } = useRouteContext({ from: '__root__' });
  const navigate = useNavigate();

  /** Acepta con lo que haya (sesión o nombre y contraseña) y entra con la sesión nueva. */
  const accept = async (body: Schemas['InvitationAccept']): Promise<Session> => {
    const { data, error, response } = await api.POST('/v1/invitations/{invitation_token}/accept', {
      params: { path: { invitation_token: token } },
      body,
    });
    if (data === undefined) {
      throw new ApiError(error, response.headers.get('Retry-After'));
    }
    return data;
  };

  /** Después de aceptar: se olvida lo anterior, se guarda la sesión nueva y se va a la raíz sin dejar el enlace atrás. */
  const enter = async (next: Session) => {
    replaceSession(queryClient, next);
    await navigate({ to: '/', replace: true });
  };

  /** Si la API dice que el enlace ya no sirve (otra persona lo usó mientras tanto), se muestra eso. */
  const onLinkGone = (error: unknown) => {
    if (error instanceof ApiError && error.code === 'NOT_FOUND') {
      queryClient.setQueryData(['invitation', token], null);
    }
  };

  const sameEmail =
    session !== null &&
    session.kind === 'password' &&
    session.user.email?.toLowerCase() === preview.email.toLowerCase();

  return (
    <CenteredPage title={`Te invitan a ${preview.company.name}`}>
      <div className="grid gap-1">
        <p>
          {preview.invited_by.name} te invita a trabajar en <strong>{preview.branch_name}</strong>{' '}
          como {rolesText(preview.roles)}.
        </p>
        <p className="text-sm text-ink-secondary">
          Invitación para {preview.email} · vence el{' '}
          {new Intl.DateTimeFormat('es-MX', { dateStyle: 'long' }).format(
            new Date(preview.expires_at),
          )}
        </p>
      </div>
      {sameEmail ? (
        <AcceptWithSession accept={accept} enter={enter} onLinkGone={onLinkGone} />
      ) : session !== null ? (
        <SignedInAsSomeoneElse session={session} email={preview.email} />
      ) : (
        <AcceptWithoutSession
          email={preview.email}
          accept={accept}
          enter={enter}
          onLinkGone={onLinkGone}
        />
      )}
    </CenteredPage>
  );
}

/** Lo que comparten los caminos para aceptar. */
interface AcceptProps {
  readonly accept: (body: Schemas['InvitationAccept']) => Promise<Session>;
  readonly enter: (next: Session) => Promise<void>;
  readonly onLinkGone: (error: unknown) => void;
}

/** Ya entró con el correo de la invitación: solo confirma. */
function AcceptWithSession({ accept, enter, onLinkGone }: AcceptProps) {
  const { queryClient } = useRouteContext({ from: '__root__' });
  const mutation = useMutation({
    mutationFn: () => accept({}),
    onSuccess: enter,
    onError: (error) => {
      onLinkGone(error);
      // La sesión venció o cambió en otra pestaña: se vuelve a preguntar y la pantalla ofrece el camino que toque.
      if (error instanceof ApiError && error.code !== 'NOT_FOUND') {
        void queryClient.invalidateQueries({ queryKey: sessionKey });
      }
    },
  });
  const failure =
    mutation.error instanceof ApiError && mutation.error.code === 'RATE_LIMITED'
      ? `Demasiados intentos. Espera ${waitText(mutation.error.retryAfter)} y vuelve a intentarlo.`
      : networkMessage;
  return (
    <>
      {mutation.isError ? (
        <p role="alert" className="text-error-text">
          {failure}
        </p>
      ) : null}
      <Button
        className="w-full"
        isPending={mutation.isPending}
        onPress={() => {
          mutation.mutate();
        }}
      >
        Aceptar invitación
      </Button>
    </>
  );
}

/** Hay una sesión de otra persona (u otra cuenta, o de PIN): tiene que salir para aceptar con la suya. */
function SignedInAsSomeoneElse({ session, email }: { session: Session; email: string }) {
  const { api, queryClient } = useRouteContext({ from: '__root__' });
  const logout = useMutation({
    mutationFn: () => closeSession(api),
    // Se queda en esta pantalla: sin sesión, ofrece los dos caminos. Si no se pudo cerrar, lo dice: con la cookie de la
    // otra persona todavía viva, la API rechazaría crear la cuenta.
    onSuccess: () => {
      queryClient.setQueryData(sessionKey, null);
    },
  });
  return (
    <>
      <p role="status" className="rounded-md bg-warning-subtle p-3 text-warning-text">
        Entraste como {session.user.email ?? session.user.name}. Esta invitación es para {email}.
      </p>
      <Button
        variant="secondary"
        className="w-full"
        isPending={logout.isPending}
        onPress={() => {
          logout.mutate();
        }}
      >
        Salir para aceptarla
      </Button>
      {logout.isError ? (
        <p role="alert" className="text-error-text">
          {logoutErrorMessage}
        </p>
      ) : null}
    </>
  );
}

/** Los dos caminos sin sesión. */
type Path = 'new' | 'existing';

/** Sin sesión: «Es mi primera vez en Umami» (crear la cuenta) o «Ya tengo cuenta» (entrar y aceptar). */
function AcceptWithoutSession({
  email,
  accept,
  enter,
  onLinkGone,
}: AcceptProps & { email: string }) {
  const { api, queryClient } = useRouteContext({ from: '__root__' });
  const [path, setPath] = useState<Path>('new');
  const [name, setName] = useState('');
  const [password, setPassword] = useState('');
  const [tried, setTried] = useState(false);
  const [notice, setNotice] = useState<string | undefined>(undefined);

  const mutation = useMutation({
    mutationFn: async (): Promise<Session> => {
      if (path === 'new') {
        return accept({ name: name.trim(), password });
      }
      // «Ya tengo cuenta»: primero entra con su contraseña; con esa sesión (en la cookie), acepta.
      const { data, error, response } = await api.POST('/v1/auth/login', {
        body: { email, password },
      });
      if (data === undefined) {
        throw new ApiError(error, response.headers.get('Retry-After'));
      }
      return accept({});
    },
    onSuccess: enter,
    onError: (error) => {
      onLinkGone(error);
      // Si entró pero aceptar falló, la cookie ya trae su sesión: se vuelve a preguntar para mostrar el camino «con sesión».
      if (path === 'existing') {
        void queryClient.invalidateQueries({ queryKey: sessionKey });
      }
      if (path === 'new' && error instanceof ApiError && error.code === 'INVALID_CREDENTIALS') {
        // El correo ya tiene cuenta: se pasa a «Ya tengo cuenta» con lo que hay que hacer.
        setPath('existing');
        setPassword('');
        setNotice('Ese correo ya tiene cuenta en Umami: entra con tu contraseña de siempre.');
      }
    },
  });

  const nameMissing = path === 'new' && name.trim() === '';
  const passwordError =
    password === ''
      ? 'Escribe tu contraseña.'
      : path === 'new'
        ? passwordProblem(password)
        : undefined;

  const onSubmit = (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault();
    setTried(true);
    if (nameMissing || passwordError !== undefined) {
      return;
    }
    setNotice(undefined);
    mutation.mutate();
  };

  /** El error de la petición, si no se convirtió en el aviso de «ya tienes cuenta». */
  const failure = (() => {
    const error = mutation.error;
    if (error === null || notice !== undefined) return undefined;
    if (error instanceof ApiError) {
      if (error.code === 'VALIDATION_FAILED')
        return firstFieldMessage(error.problem) ?? networkMessage;
      if (error.code === 'INVALID_CREDENTIALS' || error.code === 'RATE_LIMITED') {
        return loginErrorMessage(error.problem, error.retryAfter);
      }
    }
    return networkMessage;
  })();

  return (
    <form className="grid gap-4" onSubmit={onSubmit} noValidate>
      <ChoiceGroup
        label="¿Ya usas Umami?"
        value={[path]}
        onChange={(value) => {
          const [chosen] = value;
          if (chosen === 'new' || chosen === 'existing') {
            setPath(chosen);
            setTried(false);
            setNotice(undefined);
            mutation.reset();
          }
        }}
      >
        <Choice value="new" label="Es mi primera vez: crear mi contraseña" />
        <Choice value="existing" label="Ya tengo cuenta" />
      </ChoiceGroup>

      {notice === undefined ? null : (
        <p role="status" className="rounded-md bg-info-subtle p-3 text-info-text">
          {notice}
        </p>
      )}

      {path === 'new' ? (
        <TextField
          label="Tu nombre"
          description="Como te verán tus compañeros"
          autoComplete="name"
          value={name}
          onChange={setName}
          errorMessage={tried && nameMissing ? 'Escribe tu nombre.' : undefined}
        />
      ) : null}
      <TextField
        label={path === 'new' ? 'Crea tu contraseña' : 'Tu contraseña'}
        type="password"
        autoComplete={path === 'new' ? 'new-password' : 'current-password'}
        description={path === 'new' ? 'De 15 a 128 caracteres; una frase sirve.' : `La de ${email}`}
        value={password}
        onChange={setPassword}
        errorMessage={tried ? passwordError : undefined}
      />
      {failure === undefined ? null : (
        <p role="alert" className="text-error-text">
          {failure}
        </p>
      )}
      <Button type="submit" className="w-full" isPending={mutation.isPending}>
        {path === 'new' ? 'Crear mi cuenta y aceptar' : 'Entrar y aceptar'}
      </Button>
    </form>
  );
}
