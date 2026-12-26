/**
 * Lo que responde la API a un pedido, para las pruebas del checkout. Las fechas de las respuestas guardadas están
 * normalizadas (todas dicen el mismo día), así que los horarios se escriben aquí, con el tipo del contrato.
 *
 * @packageDocumentation
 */

import type { DeliveryQuote } from '../order/delivery-quote';
import type { OrderSlots } from '../order/slots';
import type { Storefront } from '../storefront/api';
import type { Tracking } from '../tracking/api';
import { savedTracking } from './fixtures';
import {
  problem,
  type FakeAnswer,
  type FakeHandler,
  type FakeRequest,
  type FakeResponse,
} from './render-app';

/** Un jueves 24 de diciembre a las 10:00 en la Ciudad de México: se puede para hoy y para el sábado; el viernes cierra. */
export function thursdaySlots(branchId: string, change: Partial<OrderSlots> = {}): OrderSlots {
  const days = [
    {
      date: '2026-12-24',
      slots: [
        { starts_at: '2026-12-24T19:00:00Z', local_time: '13:00' },
        { starts_at: '2026-12-24T19:30:00Z', local_time: '13:30' },
      ],
    },
    { date: '2026-12-26', slots: [{ starts_at: '2026-12-26T19:00:00Z', local_time: '13:00' }] },
  ];
  const unavailable_days = [
    { date: '2026-12-25', reason: 'closed' as const, available_from: null },
  ];
  return {
    branch_id: branchId,
    timezone: 'America/Mexico_City',
    now: '2026-12-24T16:00:00Z',
    business_date: '2026-12-24',
    paused: false,
    cutoff_time: '21:00',
    payment_options: [
      { service_mode: 'pickup', method: 'cash', timing: 'on_receipt' },
      { service_mode: 'pickup', method: 'transfer', timing: 'prepay' },
      { service_mode: 'delivery', method: 'transfer', timing: 'prepay' },
    ],
    modes: [
      { service_mode: 'pickup', asap_available: false, days, unavailable_days },
      { service_mode: 'delivery', asap_available: true, days, unavailable_days },
    ],
    ...change,
  };
}

/** La cotización de un pedido con ese total. */
export function quote(totalCents: number) {
  return {
    currency: 'MXN',
    business_date: '2026-12-24',
    menu_version: 7,
    subtotal_cents: totalCents,
    items: [],
  };
}

/** El envío a un punto: 8 km con la tarifa normal, si no se dice otra cosa. */
export function deliveryQuote(
  feeCents: number | null,
  change: Partial<DeliveryQuote> = {},
): DeliveryQuote {
  return {
    currency: 'MXN',
    business_date: '2026-12-24',
    distance_m: 7784,
    charged_km: 8,
    rate: 'normal',
    fee_cents: feeCents,
    pending_reason: feeCents === null ? 'beyond_max_distance' : null,
    ...change,
  };
}

/** La orden que crearía el servidor con lo que se le mandó. */
export function created(request: FakeRequest, folio = 'CEN-20261224-001'): FakeResponse {
  const input = request.body as {
    service_mode: string;
    scheduled_for: string | null;
    payment: unknown;
    expected_items_total_cents: number;
    delivery?: { expected_fee_cents: number | null };
  };
  const fee = input.delivery === undefined ? 0 : input.delivery.expected_fee_cents;
  return {
    status: 201,
    body: {
      folio,
      status: 'received',
      service_mode: input.service_mode,
      scheduled_for: input.scheduled_for,
      payment: input.payment,
      notes: null,
      currency: 'MXN',
      items_total_cents: input.expected_items_total_cents,
      delivery_fee_cents: fee,
      total_cents: input.expected_items_total_cents + (fee ?? 0),
      created_at: '2026-12-24T16:00:00Z',
      items: [],
    },
  };
}

/** Lo que respondería el seguimiento de una orden que se acaba de crear con {@link created}. */
export function trackingOf(request: FakeRequest, change: Partial<Tracking> = {}): Tracking {
  const order = created(request).body as Pick<
    Tracking,
    | 'folio'
    | 'service_mode'
    | 'scheduled_for'
    | 'payment'
    | 'items_total_cents'
    | 'delivery_fee_cents'
    | 'total_cents'
  >;
  return {
    ...savedTracking,
    folio: order.folio,
    service_mode: order.service_mode,
    scheduled_for: order.scheduled_for,
    payment: order.payment,
    items_total_cents: order.items_total_cents,
    delivery_fee_cents: order.delivery_fee_cents,
    total_cents: order.total_cents,
    // Como el servidor: recién hecho se debe todo; con el envío por confirmar, todavía no se sabe cuánto.
    due_cents: order.delivery_fee_cents === null ? null : order.total_cents,
    now: '2026-12-24T16:00:00Z',
    created_at: '2026-12-24T16:00:00Z',
    delivery_date: '2026-12-24',
    // Como el servidor: la cuenta solo viene si paga así.
    transfer_account: order.payment.method === 'transfer' ? savedTracking.transfer_account : null,
    ...change,
  };
}

/** Las partes de la API que cada prueba cambia. */
export interface FakeOrdering {
  slots?: OrderSlots;
  quote?: (request: FakeRequest) => FakeAnswer;
  fee?: (request: FakeRequest) => FakeAnswer;
  order?: (request: FakeRequest) => FakeAnswer | Promise<FakeAnswer>;
  /** El seguimiento de un pedido. `placed` es la petición que lo creó; `undefined` si nadie lo ha creado. */
  tracking?: (placed: FakeRequest | undefined, token: string) => FakeAnswer;
}

/**
 * Una API falsa con la página, los horarios, la cotización, el envío y el seguimiento de lo que se haya creado. `api` se lee en cada petición: una prueba puede
 * cambiarlo a la mitad (el servidor vuelve a responder, el precio sube).
 */
export function serveOrdering(page: Storefront, api: FakeOrdering): FakeHandler {
  const branch = `/v1/branches/${page.branch.id}`;
  // Los pedidos creados, por su enlace: preguntar por otro es 404, como en el servidor.
  const placed = new Map<string, FakeRequest>();
  const place = async (request: FakeRequest) => {
    const answer = await (api.order?.(request) ?? created(request));
    if (answer !== 'offline' && answer.status === 201)
      placed.set((request.body as { tracking_token: string }).tracking_token, request);
    return answer;
  };
  return (path, request) => {
    const token = /^\/v1\/tracking\/(.+)$/.exec(path)?.[1];
    if (token !== undefined) {
      const order = placed.get(token);
      if (api.tracking !== undefined) return api.tracking(order, token);
      return order === undefined
        ? { status: 404, body: problem(404, 'NOT_FOUND') }
        : { status: 200, body: trackingOf(order) };
    }
    switch (path) {
      case `/v1/storefronts/${page.slug}`:
        return { status: 200, body: page };
      case `${branch}/order-slots`:
        return { status: 200, body: api.slots ?? thursdaySlots(page.branch.id) };
      case `${branch}/quotes`:
        return api.quote?.(request) ?? { status: 200, body: quote(7000) };
      case `${branch}/delivery-quotes`:
        return api.fee?.(request) ?? { status: 200, body: deliveryQuote(6900) };
      case `${branch}/orders`:
        return place(request);
      default:
        return { status: 404, body: problem(404, 'NOT_FOUND') };
    }
  };
}
