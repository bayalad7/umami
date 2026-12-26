/**
 * El pedido de un cliente, al día (CU-003, ADR-0033, ADR-0034): con la conexión de tiempo real, la página se entera al
 * instante y deja de preguntar; sin ella, pregunta cada cierto tiempo, como siempre.
 *
 * Por qué las dos: en una red de restaurante o de oficina un WebSocket puede estar bloqueado. El seguimiento tiene que servir
 * igual, solo que más despacio.
 *
 * @packageDocumentation
 */

import { openRealtime, realtimeUrl, type UmamiClient } from '@umami/api-client';
import { useQuery, useQueryClient, type UseQueryResult } from '@tanstack/react-query';
import { useEffect, useState } from 'react';

import {
  TRACKING_TIMEOUT_MS,
  TrackingError,
  isFinal,
  isNotFound,
  nextRefresh,
  trackingKey,
  trackingQuery,
  type Tracking,
} from './api';

/** Pide un boleto para el pedido de un enlace; `null` si el enlace ya no abre nada, y entonces no hay que insistir. */
async function trackingTicket(api: UmamiClient, token: string): Promise<string | null> {
  const { data, response } = await api.POST('/v1/tracking/{tracking_token}/realtime-tickets', {
    params: { path: { tracking_token: token } },
    signal: AbortSignal.timeout(TRACKING_TIMEOUT_MS),
  });
  if (data !== undefined) return data.ticket;
  if (response.status === 404) return null;
  throw new TrackingError(response.status);
}

/**
 * El pedido de un enlace, que se actualiza solo mientras la pantalla que lo usa esté abierta.
 *
 * El aviso solo dice que hay una revisión nueva; el pedido se vuelve a pedir por la API. Así hay una sola forma de leerlo, y
 * un aviso perdido no deja nada a medias: al volver la conexión también se pide.
 */
export function useTracking(api: UmamiClient, token: string): UseQueryResult<Tracking> {
  const queryClient = useQueryClient();
  const [isLive, setLive] = useState(false);
  const result = useQuery({
    ...trackingQuery(api, token),
    // Con la conexión viva no hace falta preguntar, salvo que la última consulta fallara: el aviso ya pasó y no se repite.
    refetchInterval: ({ state }) =>
      isLive && state.status === 'success' ? false : nextRefresh(state.data, state.error),
  });
  // Un pedido que ya terminó no cambia, y un enlace vencido no tiene qué avisar: ninguno necesita conexión.
  const isOver =
    isNotFound(result.error) || (result.data !== undefined && isFinal(result.data.status));

  useEffect(() => {
    if (isOver) return;
    const refresh = () => {
      void queryClient.invalidateQueries({ queryKey: trackingKey(token) });
    };
    const connection = openRealtime({
      url: realtimeUrl(window.location.origin), // La página y la API son el mismo origen.
      getTicket: () => trackingTicket(api, token),
      channels: [`tracking.${token}`],
      onSync: refresh,
      onEvent: (event) => {
        if (event.type !== 'tracking.updated') return;
        const known = queryClient.getQueryData<Tracking>(trackingKey(token));
        if (known === undefined || event.data.revision > known.revision) refresh();
      },
      onState: ({ status }) => {
        setLive(status === 'live');
      },
    });
    // Al volver la red o la pantalla, no se espera a que toque el siguiente intento.
    const wake = () => {
      if (document.visibilityState !== 'hidden') connection.wake();
    };
    window.addEventListener('online', wake);
    document.addEventListener('visibilitychange', wake);
    return () => {
      window.removeEventListener('online', wake);
      document.removeEventListener('visibilitychange', wake);
      connection.close();
      setLive(false);
    };
  }, [api, token, queryClient, isOver]);

  return result;
}
