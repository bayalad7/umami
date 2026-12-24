/**
 * El dispositivo emparejado (tablet o pantalla de la sucursal, ADR-0026 §5): cómo sabe la app si este navegador lo es.
 *
 * Cómo funciona: al emparejarse, la API deja la cookie `__Host-umami_device` (dura 400 días, `HttpOnly`). La app no la
 * puede leer, así que pregunta `GET /v1/device`: `200` es el dispositivo, `401` es que este navegador no está
 * emparejado (o el administrador lo dio de baja). Se guarda en la caché de Query con la llave {@link deviceKey}.
 *
 * Por qué importa: sin sesión, una tablet emparejada va a «¿Quién eres?» (`/tablet`) y una computadora cualquiera va a
 * la entrada con correo (`/entrar`).
 *
 * @packageDocumentation
 */

import type { Schemas, UmamiClient } from '@umami/api-client';
import { queryOptions } from '@tanstack/react-query';

/** El dispositivo, su sucursal y su empresa. */
export type PairedDevice = Schemas['PairedDevice'];

/** La llave del dispositivo en la caché de Query. */
export const deviceKey = ['device'] as const;

/** Pide el dispositivo a la API: el dispositivo, `null` si este navegador no está emparejado, o un error. */
export async function fetchDevice(api: UmamiClient): Promise<PairedDevice | null> {
  const { data, error, response } = await api.GET('/v1/device');
  if (data !== undefined) {
    return data;
  }
  if (response.status === 401) {
    return null;
  }
  throw new Error(`No se pudo leer el dispositivo (HTTP ${String(response.status)})`, {
    cause: error,
  });
}

/**
 * Las opciones de la consulta del dispositivo. `staleTime` de 5 minutos: un emparejamiento cambia muy poco (si el
 * administrador da de baja la tablet, la siguiente petición con su token responde `401` y la app lo nota).
 */
export function deviceQuery(api: UmamiClient) {
  return queryOptions({
    queryKey: deviceKey,
    queryFn: () => fetchDevice(api),
    staleTime: 5 * 60_000,
  });
}
