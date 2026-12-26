/**
 * El envío del pedido, sin duplicarlo aunque se repita (CU-034, ADR-0031).
 *
 * Cómo funciona: antes de mandar el pedido se guarda en el dispositivo **exactamente lo que se va a mandar** y su llave de
 * idempotencia ({@link PendingOrder}). Después:
 * - si el servidor responde algo definitivo (la orden creada, o por qué no), se borra;
 * - si no hay respuesta, o el servidor falló, se queda. No se sabe si la orden se creó, así que lo único seguro es repetir
 *   lo mismo con la misma llave: si ya existe, el servidor devuelve esa.
 *
 * Mientras haya un envío pendiente no se puede cambiar el pedido: con otro contenido, la misma llave es un error; y con
 * otra llave podrían quedar dos órdenes. Sobrevive a recargar la página, que es lo que hace la gente cuando algo no
 * responde.
 *
 * Mientras la página está abierta se repite solo (`auto-retry.ts`), hasta {@link PendingOrder.automaticUntil}.
 *
 * Un envío pendiente **caduca** ({@link expiryOf}): repetir a los dos días un «lo antes posible» que nunca llegó crearía una
 * orden para hoy. Al caducar ya no se puede repetir; queda solo qué era y su enlace de seguimiento ({@link ExpiredOrder}),
 * con el que se le pregunta al servidor si el pedido sí llegó (ADR-0033).
 *
 * Datos personales: el nombre, el teléfono, la dirección y su punto en el mapa están aquí solo mientras el envío está
 * pendiente. Al caducar se borran, aunque el cliente no vuelva a esa página: se revisa al abrir la de cualquier restaurante
 * ({@link sweepStorage}). Lo único que se guarda por más tiempo es el domicilio, y solo si el cliente lo pide
 * (`addresses.ts`).
 *
 * @packageDocumentation
 */

import {
  isProblem,
  newId,
  withIdempotencyKey,
  type Problem,
  type Schemas,
  type UmamiClient,
} from '@umami/api-client';

import { newTrackingToken } from '../tracking/api';
import { inputTotal, type OrderDraft, type OrderInput } from './checkout';
import { createPersistedStore, isRecord, parseJson, type PersistedStore } from './persisted';
import type { SentLine } from './store';

/** Un pedido enviado del que todavía no se sabe si llegó. */
export interface PendingOrder {
  /** La llave de idempotencia: la misma en cada reintento. */
  readonly key: string;
  readonly branchId: string;
  /** Lo que se mandó, tal cual, con su enlace de seguimiento (`tracking_token`): el mismo en cada reintento. */
  readonly input: OrderInput;
  /** Los platillos que iban, para quitarlos del carrito cuando se confirme. */
  readonly lines: readonly SentLine[];
  /** Para cuándo era, en palabras. */
  readonly when: string;
  /** Si, al recibirse, su domicilio se recuerda en el dispositivo (`addresses.ts`). */
  readonly rememberAddress: boolean;
  /** Hasta cuándo se puede repetir, en el reloj del celular (milisegundos). */
  readonly expiresAt: number;
  /** Hasta cuándo se repite solo; después hace falta que el cliente lo toque. Nunca pasa de `expiresAt`. */
  readonly automaticUntil: number;
}

/** Un envío que caducó sin respuesta: lo que era, sin datos del cliente. */
export interface ExpiredOrder {
  readonly when: string;
  readonly totalCents: number;
  /** Con él se pregunta si el pedido sí llegó. */
  readonly trackingToken: string;
  /** Los platillos que iban, para quitarlos del carrito si resulta que sí llegó. */
  readonly lines: readonly SentLine[];
  /** Hasta cuándo se recuerda (milisegundos): mientras el enlace sirve para saber si llegó. */
  readonly expiresAt: number;
}

/** Lo que se enseña de la última orden recibida. No lleva datos del cliente. */
export type ReceivedOrder = Pick<
  Schemas['OnlineOrder'],
  'folio' | 'service_mode' | 'payment' | 'items_total_cents' | 'delivery_fee_cents' | 'total_cents'
> & {
  /** El enlace de seguimiento: de ahí salen los artículos, la cuenta para transferir y el estado. */
  readonly trackingToken: string;
  /** Para cuándo es, en palabras («hoy, lo antes posible»). Se guarda escrito: después ya no se sabe qué era «hoy». */
  readonly when: string;
  /** Hasta cuándo se recuerda en el dispositivo (milisegundos). */
  readonly expiresAt: number;
};

/** El envío de una sucursal. */
export interface SendingState {
  readonly pending: PendingOrder | null;
  readonly expired: ExpiredOrder | null;
  readonly received: ReceivedOrder | null;
}

/** Cuánto se puede repetir un envío sin respuesta (decisión de Benjamín, revisión de la 1.4.4). */
export const PENDING_MS = 3 * 60 * 60 * 1000;
/**
 * Cuánto se repite solo un pedido para «lo antes posible» (decisión de Benjamín, plan de la 1.4.6). Más tarde el cliente ya
 * pudo haber comido en otro lado: que aparezca una orden nueva sin que nadie la toque sería una sorpresa.
 */
export const AUTOMATIC_ASAP_MS = 30 * 60 * 1000;
/**
 * Cuánto se recuerda un envío caducado. El enlace vence 7 días después del día de entrega; con 6, «no existe» siempre
 * quiere decir que el pedido no llegó, y nunca que el enlace venció.
 */
export const EXPIRED_MS = 6 * 24 * 60 * 60 * 1000;
/** Cuánto se recuerda la última orden recibida: lo que suele poder programarse, más un día. */
export const RECEIVED_MS = 15 * 24 * 60 * 60 * 1000;

/**
 * La versión de lo guardado: la 2 agregó el enlace de seguimiento (1.4.6). Lo de la 1 se descarta: sin enlace, el servidor ya
 * no acepta el envío, y la página todavía no tenía clientes.
 */
const VERSION = 2;
const NOTHING: SendingState = { pending: null, expired: null, received: null };
const KEY_PREFIX = 'umami.envio.';

/** Dónde se guarda el envío de una sucursal. */
export function sendingStorageKey(slug: string): string {
  return `${KEY_PREFIX}${slug.toLowerCase()}`;
}

/** Si un valor guardado es una lista de platillos enviados. */
function isSentLines(value: unknown): value is SentLine[] {
  return (
    Array.isArray(value) &&
    value.every((l) => isRecord(l) && typeof l.id === 'string' && typeof l.quantity === 'number')
  );
}

/** Si un valor guardado es un envío pendiente. Lo de adentro del pedido lo revisa el servidor, como en cualquier envío. */
function isPending(value: unknown): value is PendingOrder {
  return (
    isRecord(value) &&
    typeof value.key === 'string' &&
    typeof value.branchId === 'string' &&
    typeof value.when === 'string' &&
    typeof value.rememberAddress === 'boolean' &&
    typeof value.expiresAt === 'number' &&
    typeof value.automaticUntil === 'number' &&
    isRecord(value.input) &&
    typeof value.input.tracking_token === 'string' &&
    isSentLines(value.lines)
  );
}

/** Si un valor guardado es un envío que caducó. */
function isExpired(value: unknown): value is ExpiredOrder {
  return (
    isRecord(value) &&
    typeof value.when === 'string' &&
    typeof value.totalCents === 'number' &&
    typeof value.trackingToken === 'string' &&
    typeof value.expiresAt === 'number' &&
    isSentLines(value.lines)
  );
}

/** Si un valor guardado es la última orden recibida. */
function isReceived(value: unknown): value is ReceivedOrder {
  return (
    isRecord(value) &&
    typeof value.folio === 'string' &&
    typeof value.trackingToken === 'string' &&
    (value.service_mode === 'pickup' || value.service_mode === 'delivery') &&
    typeof value.when === 'string' &&
    typeof value.expiresAt === 'number' &&
    isRecord(value.payment) &&
    typeof value.items_total_cents === 'number' &&
    (value.delivery_fee_cents === null || typeof value.delivery_fee_cents === 'number') &&
    typeof value.total_cents === 'number'
  );
}

/** Lee un envío guardado. Lo que no se entiende es como no tener nada. */
function parseSending(text: string | null): SendingState {
  const saved = parseJson(text);
  if (!isRecord(saved) || saved.version !== VERSION) return NOTHING;
  return {
    pending: isPending(saved.pending) ? saved.pending : null,
    expired: isExpired(saved.expired) ? saved.expired : null,
    received: isReceived(saved.received) ? saved.received : null,
  };
}

/** El texto que se guarda; `null` si no hay nada que recordar. */
function serializeSending(state: SendingState): string | null {
  const { pending, expired, received } = state;
  if (pending === null && expired === null && received === null) return null;
  return JSON.stringify({ version: VERSION, pending, expired, received });
}

/** El mismo envío a una hora dada: lo que ya caducó, sin sus datos. Regresa el mismo objeto si nada caducó. */
export function expire(state: SendingState, now: number): SendingState {
  const { pending, received } = state;
  const pendingIsOver = pending !== null && pending.expiresAt <= now;
  const receivedIsOver = received !== null && received.expiresAt <= now;
  const expired: ExpiredOrder | null = pendingIsOver
    ? {
        when: pending.when,
        totalCents: inputTotal(pending.input),
        trackingToken: pending.input.tracking_token,
        lines: pending.lines,
        expiresAt: pending.expiresAt + EXPIRED_MS,
      }
    : state.expired;
  const expiredIsOver = expired !== null && expired.expiresAt <= now;
  if (!pendingIsOver && !receivedIsOver && !expiredIsOver) return state;
  return {
    pending: pendingIsOver ? null : pending,
    expired: expiredIsOver ? null : expired,
    received: receivedIsOver ? null : received,
  };
}

/**
 * Borra del dispositivo lo que ya caducó en **todas** las sucursales, no solo en la que se abre: alguien pudo dejar un
 * envío pendiente en un restaurante al que no va a volver.
 */
export function sweepStorage(storage: Storage | undefined, now: number): void {
  try {
    if (storage === undefined) return;
    // Primero se juntan las llaves: borrar mientras se recorre `localStorage` se saltaría algunas.
    const keys = Array.from({ length: storage.length }, (_, i) => storage.key(i) ?? '');
    for (const key of keys.filter((k) => k.startsWith(KEY_PREFIX))) {
      const text = serializeSending(expire(parseSending(storage.getItem(key)), now));
      if (text === null) storage.removeItem(key);
      else storage.setItem(key, text);
    }
  } catch {
    // El navegador no deja usar el almacenamiento: tampoco hay nada guardado.
  }
}

/** Crea el almacén de los envíos. */
export function createSendingStore(storage: Storage | undefined): PersistedStore<SendingState> {
  return createPersistedStore<SendingState>({
    storage,
    keyOf: sendingStorageKey,
    parse: parseSending,
    serialize: serializeSending,
  });
}

/**
 * Hasta cuándo se puede repetir un envío hecho ahora: 3 horas, o hasta la hora elegida si llega antes.
 *
 * El celular puede tener mal la hora, así que lo que falta para la hora elegida se mide con el reloj del servidor
 * (`serverNow`) y se suma al del celular: las dos cuentas usan cada una su propio reloj y no se mezclan.
 */
export function expiryOf(
  scheduledFor: string | null,
  serverNow: string,
  deviceNow: number,
): number {
  const untilSlot =
    scheduledFor === null ? Infinity : Date.parse(scheduledFor) - Date.parse(serverNow);
  return deviceNow + Math.max(0, Math.min(PENDING_MS, untilSlot));
}

/**
 * Arma un envío nuevo, con su llave, su enlace de seguimiento, hasta cuándo se puede repetir y hasta cuándo se repite solo.
 * `serverNow` es la hora del servidor.
 */
export function newPending(
  details: Omit<PendingOrder, 'key' | 'input' | 'expiresAt' | 'automaticUntil'> & {
    readonly input: OrderDraft;
  },
  serverNow: string,
): PendingOrder {
  const now = Date.now();
  const expiresAt = expiryOf(details.input.scheduled_for, serverNow, now);
  return {
    ...details,
    key: newId(),
    input: { ...details.input, tracking_token: newTrackingToken() },
    expiresAt,
    automaticUntil: details.input.scheduled_for === null ? now + AUTOMATIC_ASAP_MS : expiresAt,
    lines: details.lines.map(({ id, quantity }) => ({ id, quantity })),
  };
}

/** Lo que se recuerda de una orden que existe, venga de la respuesta al envío o de su enlace de seguimiento. */
export function receivedFrom(
  order: Omit<ReceivedOrder, 'trackingToken' | 'when' | 'expiresAt'>,
  trackingToken: string,
  when: string,
): ReceivedOrder {
  return {
    folio: order.folio,
    service_mode: order.service_mode,
    payment: order.payment,
    items_total_cents: order.items_total_cents,
    delivery_fee_cents: order.delivery_fee_cents,
    total_cents: order.total_cents,
    trackingToken,
    when,
    expiresAt: Date.now() + RECEIVED_MS,
  };
}

/**
 * Cómo terminó un envío:
 * - `created`: la orden existe (nueva, o la misma de un intento anterior).
 * - `rejected`: el servidor dijo que no, y por qué. No creó nada.
 * - `unknown`: no se sabe. Hay que repetir el mismo envío.
 */
export type SendResult =
  | { readonly kind: 'created'; readonly order: Schemas['OnlineOrder'] }
  | { readonly kind: 'rejected'; readonly problem: Problem }
  | { readonly kind: 'unknown' };

/** Cuánto se espera una respuesta. Con mala señal, una petición puede quedarse colgada sin fallar nunca. */
export const SEND_TIMEOUT_MS = 20_000;

/**
 * Manda (o repite) un envío. Nunca lanza un error: sin respuesta, el resultado es `unknown`.
 *
 * Un `5xx`, «la primera sigue en curso» o «demasiados intentos» tampoco son definitivos: el servidor no dijo que no. Es la
 * misma regla de `isFinalAnswer` en apps/web (ADR-0028).
 */
export async function sendOrder(api: UmamiClient, pending: PendingOrder): Promise<SendResult> {
  try {
    const { data, error } = await api.POST('/v1/branches/{branch_id}/orders', {
      params: { path: { branch_id: pending.branchId }, header: withIdempotencyKey(pending.key) },
      body: pending.input,
      // Concepto — `AbortSignal.timeout`: cancela la petición si pasa ese tiempo; `await` lanza entonces un error.
      signal: AbortSignal.timeout(SEND_TIMEOUT_MS),
    });
    if (data !== undefined) return { kind: 'created', order: data };
    if (
      isProblem(error) &&
      error.status < 500 &&
      error.code !== 'IDEMPOTENCY_IN_PROGRESS' &&
      error.code !== 'RATE_LIMITED'
    )
      return { kind: 'rejected', problem: error };
    return { kind: 'unknown' };
  } catch {
    return { kind: 'unknown' };
  }
}
