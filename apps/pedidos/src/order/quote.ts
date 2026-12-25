/**
 * La cotización del pedido en el servidor para el día de entrega (`POST …/quotes`): el total que se le enseña al cliente
 * antes de confirmar. No guarda nada.
 *
 * @packageDocumentation
 */

import { isProblem, type Problem, type UmamiClient } from '@umami/api-client';
import { queryOptions } from '@tanstack/react-query';

import { quoteItems } from './checkout';
import type { OrderLine } from './store';

/** Una cotización: el total, o por qué no se puede vender algo ese día. */
export type QuoteResult =
  | { readonly ok: true; readonly totalCents: number }
  | { readonly ok: false; readonly problem: Problem };

/** El servidor respondió, pero con un error que no es de un platillo. Sin red, el error es otro (`TypeError`). */
export class QuoteError extends Error {
  constructor(status: number) {
    super(`La cotización respondió ${String(status)}`);
    this.name = 'QuoteError';
  }
}

/** La llave de todas las cotizaciones de una sucursal, para volver a pedirlas. */
export function quotesKey(branchId: string) {
  return ['quote', branchId] as const;
}

/**
 * La consulta de una cotización. `date` es el día de entrega; sin él todavía no se cotiza (`enabled: false`), porque el
 * precio es del menú de hoy pero lo agotado depende del día.
 *
 * Una cotización que salió bien no se repite sola (`staleTime: Infinity`). Si el precio cambia entre la cotización y el envío, el
 * servidor lo dice al enviar (`PRICE_CHANGED`) y la pantalla lo avisa; en cambio, si el total cambiara solo mientras el
 * cliente va a tocar el botón, podría aceptar uno que no vio. Una que trae un problema («Se acabó por hoy») sí se repite
 * al volver al checkout: el restaurante pudo reactivar el platillo.
 */
export function quoteQuery(
  api: UmamiClient,
  branchId: string,
  date: string | undefined,
  lines: readonly OrderLine[],
) {
  const items = quoteItems(lines);
  return queryOptions({
    queryKey: [...quotesKey(branchId), date ?? '', items] as const,
    enabled: date !== undefined && items.length > 0,
    staleTime: (query) => (query.state.data?.ok === false ? 0 : Infinity),
    refetchOnWindowFocus: false,
    queryFn: async (): Promise<QuoteResult> => {
      const { data, error, response } = await api.POST('/v1/branches/{branch_id}/quotes', {
        params: { path: { branch_id: branchId } },
        body: { date, items },
      });
      if (data !== undefined) return { ok: true, totalCents: data.subtotal_cents };
      // Un platillo que no se puede vender es una respuesta, no una falla: la pantalla dice cuál y por qué.
      if (isProblem(error) && response.status === 422) return { ok: false, problem: error };
      throw new QuoteError(response.status);
    },
  });
}
