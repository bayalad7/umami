/**
 * La sesión en apps/web: cómo se pide a la API y dónde se guarda (la caché de TanStack Query).
 *
 * Cómo funciona: la sesión vive en la cookie `__Host-umami_session`, que JavaScript no puede leer (`HttpOnly`,
 * ADR-0026 §7). Para saber quién está dentro, la app pregunta `GET /v1/auth/session`: `200` es la sesión, `401` es que
 * no hay. La respuesta se guarda en la caché de Query con la llave {@link sessionKey}; entrar, elegir empresa y salir la
 * reemplazan ahí mismo con lo que respondió la API, sin volver a pedirla.
 *
 * Por qué así: una sola fuente de verdad para toda la app (las guardas del router y las pantallas leen lo mismo) y nada
 * guardado en `localStorage`, donde un script inyectado la podría leer.
 *
 * @packageDocumentation
 */

import type { UmamiClient } from '@umami/api-client';
import { queryOptions, type QueryClient } from '@tanstack/react-query';

import type { Session } from './access';
import { deviceKey } from './device';
import { ApiError } from './messages';

/**
 * La llave de la sesión en la caché de Query.
 *
 * Concepto — llave de consulta: Query guarda cada dato bajo un arreglo; dos pantallas que piden la misma llave
 * comparten el mismo dato y la misma petición.
 */
export const sessionKey = ['session'] as const;

/**
 * Pide la sesión a la API: la sesión, `null` si no hay (`401`), o un error si la API no respondió como se esperaba.
 *
 * Concepto — `async`/`await`: la función regresa una promesa (un valor que llegará después); `await` espera a que
 * llegue sin bloquear la página.
 */
export async function fetchSession(api: UmamiClient): Promise<Session | null> {
  // openapi-fetch no lanza errores por un 4xx: devuelve `data` (si fue 2xx), `error` (el cuerpo si no) y `response`.
  const { data, error, response } = await api.GET('/v1/auth/session');
  if (data !== undefined) {
    return data;
  }
  if (response.status === 401) {
    return null;
  }
  // Cualquier otra cosa (500, la API apagada…) es un error de verdad: Query lo reintenta y la pantalla lo muestra.
  throw new Error(`No se pudo leer la sesión (HTTP ${String(response.status)})`, { cause: error });
}

/**
 * Las opciones de la consulta de la sesión, para `useQuery`, `ensureQueryData` o `setQueryData`.
 *
 * - `staleTime` de 30 s: dentro de ese tiempo, cambiar de pantalla no vuelve a preguntar. Pasado, se vuelve a pedir
 *   (los roles se leen frescos en la API, ADR-0026 §1: si el administrador quita uno, la app se entera).
 * - `retry`: un `401` no es un error (es `null`), así que solo se reintenta lo que de verdad falló.
 *
 * Concepto — `queryOptions`: arma el objeto de opciones con sus tipos; así `queryClient.getQueryData(…queryKey)` sabe
 * que lo guardado es `Session | null`.
 */
export function sessionQuery(api: UmamiClient) {
  return queryOptions({
    queryKey: sessionKey,
    queryFn: () => fetchSession(api),
    staleTime: 30_000,
  });
}

/**
 * Cambia la sesión guardada por otra (o por `null`, sin sesión) y olvida todo lo que se guardó con la anterior: la
 * siguiente persona, u otra empresa, no debe ver nada de la de antes. Lo del dispositivo se queda: la tablet sigue
 * emparejada, entre quien entre.
 *
 * Por qué una sola función: entrar con correo, con PIN, elegir empresa, aceptar una invitación y salir hacen lo mismo;
 * si cada pantalla lo hiciera a su manera, bastaría que una olvidara borrar para mostrar datos de otra persona.
 */
export function replaceSession(queryClient: QueryClient, session: Session | null): void {
  queryClient.removeQueries({
    predicate: ({ queryKey }) => queryKey[0] !== deviceKey[0] && queryKey[0] !== sessionKey[0],
  });
  queryClient.setQueryData(sessionKey, session);
}

/**
 * Cierra la sesión en la API (`POST /v1/auth/logout`). Si no se pudo, lanza un {@link ApiError}.
 *
 * Por qué la falla no se ignora: la cookie de la sesión es `HttpOnly` y solo la API la puede quitar. Si la petición no
 * llegó, la sesión SIGUE abierta aunque la pantalla diga lo contrario, y la siguiente persona que abra la app en ese
 * equipo entraría con la cuenta anterior. Un `401` sí cuenta como cerrada: esa sesión ya no existía.
 */
export async function closeSession(api: UmamiClient): Promise<void> {
  const { error, response } = await api.POST('/v1/auth/logout');
  if (!response.ok && response.status !== 401) {
    throw new ApiError(error, response.headers.get('Retry-After'));
  }
}
