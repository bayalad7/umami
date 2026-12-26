/**
 * El costo del envío (`POST …/delivery-quotes`, ADR-0032): lo calcula el servidor con el punto que marcó el cliente y el día
 * de entrega. La página nunca calcula distancias ni precios de envío.
 *
 * @packageDocumentation
 */

import type { Schemas, UmamiClient } from '@umami/api-client';
import { queryOptions } from '@tanstack/react-query';

import type { GeoPoint } from './location';
import { QuoteError } from './quote';

/** El costo del envío a un punto, o por qué queda por confirmar. */
export type DeliveryQuote = Schemas['DeliveryQuote'];

/** La llave de todos los envíos cotizados de una sucursal, para volver a pedirlos. */
export function deliveryQuotesKey(branchId: string) {
  return ['delivery-quote', branchId] as const;
}

/**
 * La consulta del envío. Sin punto o sin día no se pide: el envío queda por confirmar.
 *
 * Igual que el total de los platillos (`quote.ts`), no se repite sola: si el costo cambiara mientras el cliente va a tocar
 * «Enviar», aceptaría uno que no vio. Si ya es otro, el servidor lo dice al enviar (`DELIVERY_FEE_CHANGED`).
 */
export function deliveryQuoteQuery(
  api: UmamiClient,
  branchId: string,
  date: string | undefined,
  location: GeoPoint | null,
) {
  return queryOptions({
    queryKey: [...deliveryQuotesKey(branchId), date ?? '', location?.lat, location?.lng] as const,
    enabled: date !== undefined && location !== null,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    queryFn: async (): Promise<DeliveryQuote> => {
      // `enabled` ya lo evita; TypeScript no lo sabe.
      if (location === null) throw new Error('Falta el punto del envío');
      const { data, response } = await api.POST('/v1/branches/{branch_id}/delivery-quotes', {
        params: { path: { branch_id: branchId } },
        body: { location, date },
      });
      if (data === undefined) throw new QuoteError(response.status);
      return data;
    },
  });
}

/** El renglón del envío: «Envío (8 km, tarifa de lluvia)». La lluvia se dice porque explica por qué cuesta más. */
export function feeLabel(quote: DeliveryQuote): string {
  const details = [
    ...(quote.charged_km === null ? [] : [`${String(quote.charged_km)} km`]),
    ...(quote.rate === 'rain' ? ['tarifa de lluvia'] : []),
  ];
  return details.length === 0 ? 'Envío' : `Envío (${details.join(', ')})`;
}
