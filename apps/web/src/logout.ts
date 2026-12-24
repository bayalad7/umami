/**
 * Cerrar la sesión (`POST /v1/auth/logout`): la usan la portada de la sucursal y las pantallas de elegir. En una sesión
 * de PIN es «Cambiar de usuario»: la tablet sigue emparejada y vuelve a «¿Quién eres?».
 *
 * @packageDocumentation
 */

import { useMutation } from '@tanstack/react-query';
import { useNavigate, useRouteContext } from '@tanstack/react-router';

import type { Session } from './access';
import { sessionKey } from './session';

/**
 * Cierra la sesión en la API y limpia todo lo que la app guardaba de ella.
 *
 * Cómo funciona: la API cierra la sesión y vence la cookie. Pase lo que pase con la petición (aunque la red falle), la
 * app olvida todo lo guardado en Query (`clear`): en una computadora compartida, la siguiente persona no debe ver nada de
 * la anterior. Después marca «sin sesión» y va a la entrada, o a «¿Quién eres?» si era una sesión de PIN.
 *
 * Concepto — hook propio: una función que empieza con `use` y usa otros hooks; así varias pantallas comparten la misma
 * lógica sin repetirla.
 */
export function useLogout() {
  const { api, queryClient } = useRouteContext({ from: '__root__' });
  const navigate = useNavigate();
  return useMutation({
    mutationFn: async () => {
      // El resultado no cambia lo que sigue: si la red falló, la cookie vencerá sola y la app igual olvida la sesión.
      await api.POST('/v1/auth/logout');
    },
    onSettled: async () => {
      // Antes de olvidar todo, se mira qué tipo de sesión era para saber a dónde volver.
      const wasPin = queryClient.getQueryData<Session | null>(sessionKey)?.kind === 'pin';
      queryClient.clear();
      queryClient.setQueryData(sessionKey, null);
      await navigate({ to: wasPin ? '/tablet' : '/entrar' });
    },
  });
}
