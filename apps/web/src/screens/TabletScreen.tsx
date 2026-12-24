/**
 * La tablet de la sucursal (CU-023, ADR-0026 §5): emparejarla con el código del administrador y, ya emparejada,
 * «¿Quién eres?»: la persona toca su nombre y escribe su PIN.
 *
 * Cómo funciona:
 * 1. Pregunta si este navegador está emparejado (`GET /v1/device`, {@link deviceQuery}).
 * 2. Si no: pide el código (`POST /v1/devices/pair`). La API deja la cookie del dispositivo y la pantalla pasa al paso 3.
 * 3. Si sí: la lista del personal con PIN de la sucursal (`GET /v1/device/staff`). Al elegir a alguien aparece el
 *    teclado del PIN (`POST /v1/device/sessions`). Con PIN temporal, la raíz la lleva a cambiarlo; si no, a su sucursal.
 *
 * Por qué así: en la sucursal varias personas comparten la tablet; cambiar de usuario tiene que tomar dos toques y un
 * PIN, no un correo y una contraseña. La tablet queda emparejada aunque nadie tenga sesión.
 *
 * @packageDocumentation
 */

import type { Schemas } from '@umami/api-client';
import { Button, Card, Icon, Logo, PinPad, TextField } from '@umami/ui';
import { useMutation, useQuery } from '@tanstack/react-query';
import { Link, useNavigate, useRouteContext } from '@tanstack/react-router';
import { useEffect, useState, type SubmitEvent } from 'react';

import { deviceKey, deviceQuery, type PairedDevice } from '../device';
import { ApiError, networkMessage, waitText } from '../messages';
import { replaceSession } from '../session';
import { CenteredPage, Notice, PendingScreen } from './common';
import { rolesText } from './roles';

/** Una persona que puede entrar con PIN en esta tablet. */
type StaffMember = Schemas['DeviceStaffMember'];

/** La pantalla de la tablet: según el dispositivo, emparejar o «¿Quién eres?». */
export function TabletScreen() {
  const { api } = useRouteContext({ from: '__root__' });
  const device = useQuery(deviceQuery(api));

  if (device.isPending) {
    return <PendingScreen />;
  }
  // Solo si nunca hubo respuesta: si ya se sabe qué dispositivo es y falla una actualización de fondo (la red se cortó
  // un segundo), se sigue con lo que hay en lugar de quitarle a la persona el teclado del PIN.
  if (device.data === undefined) {
    return (
      <Notice icon="error" title="No pudimos revisar esta tablet">
        <p>{networkMessage}</p>
        <Button variant="secondary" onPress={() => void device.refetch()}>
          Reintentar
        </Button>
      </Notice>
    );
  }
  return device.data === null ? <PairDevice /> : <WhoAreYou device={device.data} />;
}

/** El mensaje de un emparejamiento fallido. */
export function pairErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'INVALID_PAIRING_CODE') {
      return 'El código no es válido, ya se usó o venció. Pide uno nuevo al administrador.';
    }
    if (error.code === 'RATE_LIMITED') {
      return `Demasiados intentos. Espera ${waitText(error.retryAfter)} y vuelve a intentarlo.`;
    }
  }
  return networkMessage;
}

/** Emparejar esta tablet con el código que dio el administrador. */
function PairDevice() {
  const { api, queryClient } = useRouteContext({ from: '__root__' });
  const [code, setCode] = useState('');
  const [triedEmpty, setTriedEmpty] = useState(false);

  const pair = useMutation({
    mutationFn: async (pairingCode: string) => {
      const { data, error, response } = await api.POST('/v1/devices/pair', {
        body: { pairing_code: pairingCode },
      });
      if (data === undefined) {
        throw new ApiError(error, response.headers.get('Retry-After'));
      }
      return data;
    },
    onSuccess: (device) => {
      // La respuesta ya es el dispositivo: se guarda y la pantalla pasa sola a «¿Quién eres?».
      // El personal guardado se olvida: pudo ser de otra sucursal donde esta tablet estuvo antes.
      queryClient.removeQueries({ queryKey: staffKey });
      queryClient.setQueryData(deviceKey, device);
    },
  });

  const onSubmit = (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmed = code.trim();
    if (trimmed === '') {
      setTriedEmpty(true);
      return;
    }
    pair.mutate(trimmed);
  };

  return (
    <CenteredPage title="Emparejar esta tablet">
      <p className="text-ink-secondary">
        Pide al administrador el código de emparejamiento de este dispositivo y escríbelo aquí. Solo
        se hace una vez.
      </p>
      <form className="grid gap-4" onSubmit={onSubmit} noValidate>
        <TextField
          label="Código de emparejamiento"
          placeholder="Por ejemplo: K7QX-3M9P"
          description="8 letras y números; el guion es opcional"
          autoComplete="off"
          value={code}
          onChange={setCode}
          errorMessage={triedEmpty && code.trim() === '' ? 'Escribe el código.' : undefined}
        />
        {pair.isError ? (
          <p role="alert" className="text-error-text">
            {pairErrorMessage(pair.error)}
          </p>
        ) : null}
        <Button type="submit" isPending={pair.isPending} className="w-full">
          Emparejar tablet
        </Button>
      </form>
      <Link to="/entrar" className="font-semibold text-accent-text underline">
        Entrar con correo y contraseña
      </Link>
    </CenteredPage>
  );
}

/** La llave del personal con PIN de este dispositivo en la caché de Query. */
const staffKey = [...deviceKey, 'staff'] as const;

/** Cada cuánto se revisa la lista del personal mientras la tablet espera en «¿Quién eres?». */
const REFRESH_MS = 60_000;

/**
 * La hora actual, que se actualiza sola cada `everyMs`.
 *
 * Por qué: React solo vuelve a pintar cuando algo cambia, y que pase el tiempo no es un cambio. Sin esto, un PIN
 * bloqueado hasta las 14:05 seguiría deshabilitado a las 14:10 en una tablet que nadie ha tocado.
 *
 * Concepto — `useEffect`: corre código al aparecer el componente (aquí, poner un reloj con `setInterval`); la función que
 * regresa corre al desaparecer (quitar el reloj, para que no siga andando sin pantalla).
 */
function useNow(everyMs: number): Date {
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const timer = setInterval(() => {
      setNow(new Date());
    }, everyMs);
    return () => {
      clearInterval(timer);
    };
  }, [everyMs]);
  return now;
}

/** Hasta qué hora está bloqueado un PIN, como «14:05». */
function timeOf(iso: string): string {
  return new Intl.DateTimeFormat('es-MX', { timeStyle: 'short' }).format(new Date(iso));
}

/** Si una persona puede intentar su PIN ahora, o por qué no. */
function blockedReason(member: StaffMember, now: Date): string | undefined {
  if (member.pin_disabled) {
    return 'PIN deshabilitado: pide uno nuevo al administrador';
  }
  if (member.locked_until !== null && new Date(member.locked_until) > now) {
    return `Bloqueado hasta las ${timeOf(member.locked_until)}`;
  }
  return undefined;
}

/** «¿Quién eres?»: la lista del personal de la sucursal y, al elegir a alguien, su PIN. */
function WhoAreYou({ device }: { device: PairedDevice }) {
  const { api, queryClient } = useRouteContext({ from: '__root__' });
  const [chosen, setChosen] = useState<StaffMember | null>(null);

  const now = useNow(REFRESH_MS);

  const staff = useQuery({
    queryKey: staffKey,
    // La tablet pasa horas en esta pantalla: así se entera de un alta, un PIN nuevo o que la dieron de baja.
    refetchInterval: REFRESH_MS,
    queryFn: async () => {
      // 100 es el máximo por página del contrato; una sucursal no tiene tanto personal con PIN.
      const { data, response } = await api.GET('/v1/device/staff', {
        params: { query: { limit: 100 } },
      });
      if (data !== undefined) {
        return data.data;
      }
      if (response.status === 401) {
        // El administrador dio de baja esta tablet: se olvida el dispositivo y vuelve a pedir el código.
        queryClient.setQueryData(deviceKey, null);
        return [];
      }
      throw new Error(`No se pudo leer el personal (HTTP ${String(response.status)})`);
    },
  });

  return (
    <main className="grid min-h-dvh content-start gap-6 bg-surface-canvas p-4 lg:p-8">
      <header className="flex items-center gap-3">
        <Logo size={32} title={null} />
        <div className="grid min-w-0 flex-1">
          <span className="truncate font-bold">{device.branch.name}</span>
          <span className="truncate text-sm text-ink-secondary">
            {device.device.name} · {device.company.name}
          </span>
        </div>
        <Link to="/entrar" className="text-sm font-semibold text-accent-text underline">
          Entrar con correo
        </Link>
      </header>

      {chosen === null ? (
        <section className="grid gap-4">
          <h1 className="text-2xl font-bold">¿Quién eres?</h1>
          {staff.isPending ? <PendingScreen /> : null}
          {staff.isError ? (
            <p role="alert" className="text-error-text">
              {networkMessage}
            </p>
          ) : null}
          {staff.data?.length === 0 ? (
            <p className="text-ink-secondary">
              Todavía no hay personal con PIN en esta sucursal. El administrador lo da de alta.
            </p>
          ) : null}
          {/* Dos columnas en tablet, tres en pantallas grandes: los nombres se tocan con el dedo. */}
          <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {staff.data?.map((member) => {
              const blocked = blockedReason(member, now);
              return (
                <li key={member.user_id}>
                  <Button
                    variant="secondary"
                    className="min-h-20 w-full justify-start text-left"
                    isDisabled={blocked !== undefined}
                    onPress={() => {
                      setChosen(member);
                    }}
                  >
                    <span className="grid">
                      <span className="text-lg">{member.name}</span>
                      <span className="font-normal text-sm text-ink-secondary">
                        {blocked ?? rolesText(member.roles)}
                      </span>
                    </span>
                  </Button>
                </li>
              );
            })}
          </ul>
        </section>
      ) : (
        <PinEntry
          member={chosen}
          onBack={() => {
            setChosen(null);
            // Al volver a la lista, se pide otra vez: un PIN equivocado pudo bloquear a alguien.
            void staff.refetch();
          }}
        />
      )}
    </main>
  );
}

/** El mensaje de un PIN fallido, según el código de la API. */
export function pinErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'INVALID_PIN':
        return 'PIN incorrecto. Vuelve a intentarlo.';
      case 'PIN_LOCKED':
        return `Demasiados intentos. Espera ${waitText(error.retryAfter)} o pide ayuda al administrador.`;
      case 'PIN_DISABLED':
        return 'Tu PIN se deshabilitó por demasiados intentos. Pide al administrador que te ponga uno nuevo.';
      case 'RATE_LIMITED':
        return `Demasiados intentos en esta tablet. Espera ${waitText(error.retryAfter)} y vuelve a intentarlo.`;
    }
  }
  return networkMessage;
}

/** El teclado del PIN de la persona elegida. */
function PinEntry({ member, onBack }: { member: StaffMember; onBack: () => void }) {
  const { api, queryClient } = useRouteContext({ from: '__root__' });
  const navigate = useNavigate();
  const [pin, setPin] = useState('');

  const enter = useMutation({
    mutationFn: async (value: string) => {
      const { data, error, response } = await api.POST('/v1/device/sessions', {
        body: { user_id: member.user_id, pin: value },
      });
      if (data === undefined) {
        throw new ApiError(error, response.headers.get('Retry-After'));
      }
      return data;
    },
    onSuccess: async (session) => {
      replaceSession(queryClient, session);
      // La raíz decide: cambiar el PIN temporal o su sucursal.
      await navigate({ to: '/' });
    },
    onError: (error) => {
      // El PIN equivocado se borra para escribirlo de nuevo.
      setPin('');
      if (error instanceof ApiError && error.code === 'UNAUTHENTICATED') {
        // El token de la tablet ya no sirve (la dieron de baja): vuelve a pedir el código.
        queryClient.setQueryData(deviceKey, null);
      }
    },
  });

  return (
    <section className="mx-auto grid w-full max-w-sm gap-4">
      <Button variant="ghost" icon="back" className="justify-self-start" onPress={onBack}>
        Cambiar de persona
      </Button>
      <Card className="grid gap-4 p-6">
        <h1 className="flex items-center gap-2 text-2xl font-bold">
          <Icon name="user" size={28} />
          {member.name}
        </h1>
        <PinPad
          label={`PIN de ${member.name}`}
          value={pin}
          onChange={(value) => {
            setPin(value);
            // Al escribir de nuevo, el error anterior ya no aplica.
            if (enter.isError) enter.reset();
          }}
          onSubmit={() => {
            enter.mutate(pin);
          }}
          isPending={enter.isPending}
          isDisabled={enter.error instanceof ApiError && enter.error.code === 'PIN_DISABLED'}
          errorMessage={enter.isError ? pinErrorMessage(enter.error) : undefined}
        />
      </Card>
    </section>
  );
}
