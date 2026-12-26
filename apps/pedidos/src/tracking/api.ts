/**
 * El enlace de seguimiento de un pedido y cómo se consulta (CU-003, ADR-0033).
 *
 * El enlace lo genera **el celular**, junto con la llave de idempotencia, y lo manda con el pedido; el servidor solo guarda
 * su huella. Así un reintento lleva el mismo enlace, y aunque la respuesta nunca llegue, con él se puede preguntar si el
 * pedido existe.
 *
 * @packageDocumentation
 */

import type { Schemas, UmamiClient } from '@umami/api-client';
import { queryOptions } from '@tanstack/react-query';

import { calendarDate } from '../order/slots';

/** El pedido como lo ve quien tiene su enlace: sin datos de la persona. */
export type Tracking = Schemas['OrderTracking'];
/** En qué va el pedido, para el cliente. */
export type TrackingStatus = Tracking['status'];

/**
 * Crea un enlace nuevo: `umr_` y 32 bytes al azar escritos en base64url (43 caracteres).
 *
 * Concepto — `crypto.getRandomValues`: llena una lista de bytes con el generador seguro del navegador. `Math.random` no
 * sirve aquí: se puede predecir, y quien adivine un enlace ve el pedido de otro.
 *
 * Concepto — base64url: escribe bytes con letras, números, «-» y «_», que caben en una dirección sin cambiar. `btoa` hace
 * el base64 normal, que usa «+», «/» y un «=» final; se cambian por los de la dirección.
 */
export function newTrackingToken(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(32));
  const base64 = btoa(String.fromCharCode(...bytes));
  return `umr_${base64.replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '')}`;
}

/** El servidor respondió, pero no con el pedido. Sin red, el error es otro (`TypeError`). */
export class TrackingError extends Error {
  constructor(readonly status: number) {
    super(`El seguimiento respondió ${String(status)}`);
    this.name = 'TrackingError';
  }
}

/** Si el servidor dijo que no hay un pedido con ese enlace (o que ya venció). */
export function isNotFound(error: unknown): boolean {
  return error instanceof TrackingError && error.status === 404;
}

/** Cada cuánto se pregunta por un pedido de hoy mientras no hay conexión de tiempo real (`live.ts`). */
export const TRACKING_REFRESH_MS = 15_000;
/** Cada cuánto, si es para otro día: hoy solo puede cambiar que lo confirmen. */
export const TRACKING_LATER_REFRESH_MS = 60_000;

/** Los estados que ya no cambian: no hay nada más que preguntar. */
const FINAL: readonly TrackingStatus[] = ['rejected', 'delivered', 'cancelled'];

/** Si el pedido ya terminó, bien o mal. */
export function isFinal(status: TrackingStatus): boolean {
  return FINAL.includes(status);
}

/**
 * Si ya no hay nada que esperar: el pedido terminó y no falta pagar. Quien transfiere al recibir su pedido todavía debe
 * cuando ya se lo entregaron: su página sigue al día hasta que el restaurante vea el dinero.
 */
export function isSettled(tracking: Pick<Tracking, 'status' | 'due_cents'>): boolean {
  return isFinal(tracking.status) && (tracking.due_cents ?? 0) === 0;
}

/** Cada cuánto se vuelve a preguntar por un pedido; `false` si ya no hace falta. */
export function refreshEvery(tracking: Tracking): number | false {
  if (isSettled(tracking)) return false;
  // Las fechas «2026-12-24» se comparan bien como texto. «Hoy» sale de la hora del servidor, no de la del celular.
  const today = calendarDate(tracking.now, tracking.timezone);
  return tracking.delivery_date > today ? TRACKING_LATER_REFRESH_MS : TRACKING_REFRESH_MS;
}

/** Cada cuánto se repite la consulta, según lo último que se supo; `false` si ya no tiene caso. */
export function nextRefresh(data: Tracking | undefined, error: unknown): number | false {
  if (isNotFound(error)) return false;
  return data === undefined ? TRACKING_REFRESH_MS : refreshEvery(data);
}

/**
 * Cuánto se espera una respuesta. Con mala señal, una petición puede quedarse colgada sin fallar nunca, y mientras tanto Query
 * no manda otra: la página se quedaría con lo viejo sin decirlo.
 */
export const TRACKING_TIMEOUT_MS = 10_000;

/** La llave de un pedido en la caché. */
export function trackingKey(token: string) {
  return ['tracking', token] as const;
}

/**
 * La consulta de un pedido por su enlace. Las pantallas usan `useTracking` (`live.ts`), que además escucha los cambios; esta sola
 * es la que pregunta cada cierto tiempo. Se repite sola mientras la página está a la vista (Query se detiene cuando no) y
 * al volver la señal o la pantalla.
 *
 * - **Nunca regresa a un estado anterior:** una respuesta que se atrasó en la red puede llegar después de otra más nueva. Si
 *   su `revision` es menor a la que ya se enseña, se descarta.
 * - **No se reintenta al instante** (`retry: false`): la siguiente vuelta ya es el reintento.
 * - **`networkMode: 'always'`:** de fábrica, Query no pide nada si el navegador dice que no hay red, y la pantalla se
 *   quedaría en «Buscando tu pedido…». Así falla y lo dice.
 */
export function trackingQuery(api: UmamiClient, token: string) {
  return queryOptions({
    queryKey: trackingKey(token),
    queryFn: async ({ client, queryKey }): Promise<Tracking> => {
      const { data, response } = await api.GET('/v1/tracking/{tracking_token}', {
        params: { path: { tracking_token: token } },
        signal: AbortSignal.timeout(TRACKING_TIMEOUT_MS),
      });
      if (data === undefined) throw new TrackingError(response.status);
      const known = client.getQueryData<Tracking>(queryKey);
      return known !== undefined && known.revision > data.revision ? known : data;
    },
    networkMode: 'always',
    refetchOnReconnect: true,
    retry: false,
    refetchInterval: ({ state }) => nextRefresh(state.data, state.error),
  });
}
