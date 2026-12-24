/**
 * Cerrar la sesión (`POST /v1/auth/logout`): la usa {@link LogoutButton} en la portada de la sucursal, en las pantallas
 * de elegir y al cambiar el PIN. En una sesión de PIN es «Cambiar de usuario»: la tablet sigue emparejada y vuelve a
 * «¿Quién eres?».
 *
 * @packageDocumentation
 */

import { useMutation } from '@tanstack/react-query';
import { useNavigate, useRouteContext } from '@tanstack/react-router';

import type { Session } from './access';
import { closeSession, replaceSession, sessionKey } from './session';

/**
 * Cierra la sesión en la API y, solo si se cerró, olvida lo que la app guardaba de ella y va a la entrada (o a «¿Quién
 * eres?» si era una sesión de PIN).
 *
 * Si la API no la pudo cerrar (la red falló), la persona se queda donde está y `isError` queda en verdadero: la
 * pantalla lo dice, para que no deje el equipo con su cuenta abierta ({@link closeSession}).
 *
 * Concepto — hook propio: una función que empieza con `use` y usa otros hooks; así varias pantallas comparten la misma
 * lógica sin repetirla.
 */
export function useLogout() {
  const { api, queryClient } = useRouteContext({ from: '__root__' });
  const navigate = useNavigate();
  return useMutation({
    mutationFn: () => closeSession(api),
    onSuccess: async () => {
      // Antes de olvidar todo, se mira qué tipo de sesión era para saber a dónde volver.
      const wasPin = queryClient.getQueryData<Session | null>(sessionKey)?.kind === 'pin';
      replaceSession(queryClient, null);
      await navigate({ to: wasPin ? '/tablet' : '/entrar' });
    },
  });
}
