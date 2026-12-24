/**
 * Cambiar el PIN (`PUT /v1/device/session/pin`, CU-023). Es obligatorio cuando el PIN lo puso el administrador
 * (`must_change_pin`): mientras no se cambie, la API responde `403 PIN_CHANGE_REQUIRED` a todo lo demás, y las guardas
 * de la app traen aquí.
 *
 * Cómo funciona: tres pasos con el mismo teclado ({@link PinPad}): el PIN actual, el nuevo y el nuevo otra vez. Si los
 * dos nuevos no coinciden, se vuelve a pedir el nuevo sin llamar a la API. La API emite una sesión nueva (ya sin
 * `must_change_pin`) y cierra la anterior; la pantalla la guarda y va a la raíz, que lleva a la sucursal.
 *
 * Por qué así: pedir el nuevo dos veces evita quedarse con un PIN que la persona no sabe (no lo ve mientras lo
 * escribe). Si la API rechaza el nuevo (`PIN_TOO_SIMPLE`), se regresa a ese paso con el motivo.
 *
 * @packageDocumentation
 */

import { Card, PinPad } from '@umami/ui';
import { useMutation } from '@tanstack/react-query';
import { useNavigate, useRouteContext } from '@tanstack/react-router';
import { useState } from 'react';

import { ApiError, firstFieldCode, firstFieldMessage } from '../messages';
import { replaceSession, sessionKey } from '../session';
import { LogoutButton } from './LogoutButton';
import { pinErrorMessage } from './TabletScreen';

/** Los pasos del cambio. */
type Step = 'current' | 'new' | 'confirm';

/** Qué pide cada paso. */
const stepLabels: Readonly<Record<Step, string>> = {
  current: 'Tu PIN actual',
  new: 'Tu PIN nuevo',
  confirm: 'Escribe otra vez el PIN nuevo',
};

/**
 * Lo que respondió la API al cambiar el PIN: a qué paso hay que volver y con qué mensaje.
 *
 * @param error Lo que lanzó la petición.
 */
export function changePinFailure(error: unknown): { step: Step; message: string } {
  if (error instanceof ApiError) {
    if (error.code === 'INVALID_PIN') {
      return { step: 'current', message: 'Ese no es tu PIN actual. Vuelve a intentarlo.' };
    }
    if (error.code === 'VALIDATION_FAILED') {
      const field = firstFieldCode(error.problem);
      if (field === 'PIN_TOO_SIMPLE') {
        return {
          step: 'new',
          message: 'Ese PIN es fácil de adivinar (como 1234 o 0000). Elige otro.',
        };
      }
      if (field === 'PIN_INVALID_FORMAT') {
        return { step: 'new', message: 'El PIN lleva de 4 a 6 números.' };
      }
      return { step: 'new', message: firstFieldMessage(error.problem) ?? 'Elige otro PIN.' };
    }
  }
  // Bloqueado, deshabilitado, la tablet en pausa o sin red: los mismos mensajes que al entrar con PIN.
  return { step: 'current', message: pinErrorMessage(error) };
}

/** La pantalla para cambiar el PIN. */
export function ChangePinScreen() {
  const { api, queryClient, session } = useRouteContext({ from: '/tablet/cambiar-pin' });
  const navigate = useNavigate();

  const [step, setStep] = useState<Step>('current');
  const [current, setCurrent] = useState('');
  const [fresh, setFresh] = useState('');
  const [again, setAgain] = useState('');
  const [message, setMessage] = useState<string | undefined>(undefined);

  const change = useMutation({
    mutationFn: async () => {
      const { data, error, response } = await api.PUT('/v1/device/session/pin', {
        body: { current_pin: current, new_pin: fresh },
      });
      if (data === undefined) {
        throw new ApiError(error, response.headers.get('Retry-After'));
      }
      return data;
    },
    onSuccess: async (next) => {
      queryClient.setQueryData(sessionKey, next);
      await navigate({ to: '/' });
    },
    onError: async (error) => {
      if (error instanceof ApiError && error.code === 'UNAUTHENTICATED') {
        // La sesión venció mientras escribía: no hay PIN que corregir, hay que volver a entrar.
        replaceSession(queryClient, null);
        await navigate({ to: '/' });
        return;
      }
      const failure = changePinFailure(error);
      // Se borra desde el paso al que hay que volver: lo escrito después ya no sirve.
      if (failure.step === 'current') setCurrent('');
      setFresh('');
      setAgain('');
      setStep(failure.step);
      setMessage(failure.message);
    },
  });

  /** Lo que pasa al tocar «Siguiente» o «Cambiar PIN» en cada paso. */
  const next = () => {
    setMessage(undefined);
    if (step === 'current') {
      setStep('new');
    } else if (step === 'new' && fresh === current) {
      // La API también lo rechaza, pero con el mismo código que un PIN fácil de adivinar: aquí se dice cuál es el problema.
      setFresh('');
      setMessage('Ese es el PIN que ya tienes. Elige uno distinto.');
    } else if (step === 'new') {
      setStep('confirm');
    } else if (again !== fresh) {
      setFresh('');
      setAgain('');
      setStep('new');
      setMessage('Los dos PIN nuevos no coinciden. Escríbelo otra vez.');
    } else {
      change.mutate();
    }
  };

  const value = step === 'current' ? current : step === 'new' ? fresh : again;
  const setValue = step === 'current' ? setCurrent : step === 'new' ? setFresh : setAgain;

  return (
    <main className="grid min-h-dvh place-items-center bg-surface-canvas p-4">
      <Card className="grid w-full max-w-sm gap-4 p-6">
        <h1 className="text-2xl font-bold">
          {session.must_change_pin ? 'Cambia tu PIN temporal' : 'Cambiar mi PIN'}
        </h1>
        <p className="text-ink-secondary">
          {session.must_change_pin
            ? `Hola, ${session.user.name}. Tu PIN lo puso el administrador: cámbialo por uno que solo tú conozcas.`
            : 'Elige un PIN de 4 a 6 números que no sea fácil de adivinar.'}
        </p>
        <p className="font-semibold">{stepLabels[step]}</p>
        {/* `key={step}`: un teclado nuevo en cada paso, así el lector de pantalla anuncia la etiqueta nueva. */}
        <PinPad
          key={step}
          label={stepLabels[step]}
          value={value}
          onChange={(digits) => {
            setValue(digits);
            // Al escribir de nuevo, el mensaje anterior ya no aplica.
            setMessage(undefined);
          }}
          onSubmit={next}
          submitLabel={step === 'confirm' ? 'Cambiar PIN' : 'Siguiente'}
          isPending={change.isPending}
          errorMessage={message}
        />
        <LogoutButton kind={session.kind} />
      </Card>
    </main>
  );
}
