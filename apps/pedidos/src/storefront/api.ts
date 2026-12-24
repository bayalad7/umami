/**
 * Cómo pide la web de pedidos la página de una sucursal (`GET /v1/storefronts/{slug}`, contrato 0.7.0, ADR-0029).
 *
 * Cómo funciona: {@link storefrontQuery} guarda la respuesta en la caché de TanStack Query bajo
 * `['storefront', <dirección>]`. La API responde con `ETag`; el navegador guarda la respuesta y, la siguiente vez,
 * pregunta con `If-None-Match` y recibe `304` si nada cambió, sin que este código haga nada.
 *
 * @packageDocumentation
 */

import type { Schemas, UmamiClient } from '@umami/api-client';
import { queryOptions } from '@tanstack/react-query';

/** La página de pedidos de una sucursal: el restaurante, la sucursal, sus otras sucursales y el menú del día. */
export type Storefront = Schemas['Storefront'];
/** Un producto del menú público, con su «precio desde» (lo calcula el servidor). */
export type PublicProduct = Schemas['PublicProduct'];
/** Una sección del menú público con sus productos. */
export type PublicCategory = Schemas['PublicMenu']['categories'][number];

/**
 * El error de pedir la página: el código HTTP (404 si la dirección no existe, 0 si no hubo respuesta) y el problema
 * que mandó la API, si mandó uno.
 *
 * Concepto — `class … extends Error`: un error propio que lleva más datos que el mensaje; `instanceof` lo distingue de
 * cualquier otro error.
 */
export class StorefrontError extends Error {
  constructor(
    readonly status: number,
    readonly problem: unknown,
  ) {
    super(`La página de pedidos respondió ${String(status)}`);
    this.name = 'StorefrontError';
  }
}

/**
 * La llave de una página en la caché. La dirección va en minúsculas: la API no distingue mayúsculas
 * (`/La-Ola-Centro` es la misma página que `/la-ola-centro`), así que la caché tampoco.
 */
export function storefrontKey(slug: string) {
  return ['storefront', slug.toLowerCase()] as const;
}

/** Cuánto tiempo se da por buena una página sin volver a preguntar: un minuto (lo agotado cambia durante el día). */
export const STOREFRONT_STALE_MS = 60_000;

/**
 * La consulta de la página de una sucursal por su dirección.
 *
 * Lanza un {@link StorefrontError} si la API no responde 200; el router convierte el 404 en «No encontramos esta
 * página» (`router.tsx`).
 */
export function storefrontQuery(api: UmamiClient, slug: string) {
  return queryOptions({
    queryKey: storefrontKey(slug),
    queryFn: async (): Promise<Storefront> => {
      const result = await api.GET('/v1/storefronts/{slug}', { params: { path: { slug } } });
      if (result.data === undefined) {
        throw new StorefrontError(result.response.status, result.error);
      }
      return result.data;
    },
    staleTime: STOREFRONT_STALE_MS,
  });
}
