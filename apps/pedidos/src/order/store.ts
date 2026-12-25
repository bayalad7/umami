/**
 * El pedido que el cliente va armando, guardado en su dispositivo por sucursal (CU-043, ADR-0031): qué se guarda y cómo
 * cambia. Dónde y cuándo se guarda es de `persisted.ts`.
 *
 * Qué NO se guarda: el precio (se calcula con el menú del momento) ni los datos del cliente.
 *
 * @packageDocumentation
 */

import { newId } from '@umami/api-client';

import { createPersistedStore, isRecord, parseJson } from './persisted';

/** Un platillo del pedido, como se cotiza (`QuoteItem` del contrato) más su nota y su nombre para mostrarlo. */
export interface OrderLine {
  /** Un id propio de la línea (dos ceviches iguales pueden ser dos líneas con notas distintas). */
  readonly id: string;
  readonly productId: string;
  /** El nombre del producto, para poder decir cuál es aunque ya no esté en el menú. */
  readonly productName: string;
  readonly variantId: string;
  /** Las respuestas por pregunta: id del grupo → ids de las opciones (repetidas si el grupo lo permite). */
  readonly selections: Readonly<Record<string, readonly string[]>>;
  /** La nota para la cocina, sin espacios en las orillas; vacía si no hay. */
  readonly notes: string;
  readonly quantity: number;
}

/** Un platillo sin su id: lo que arma la hoja del platillo. */
export type NewOrderLine = Omit<OrderLine, 'id'>;

/** El pedido de una sucursal. */
export interface OrderState {
  /** Los platillos, en el orden en que se agregaron. */
  readonly lines: readonly OrderLine[];
  /**
   * Lo último que se agregó, para decir «Agregaste 2 × Ceviche». Es `null` al abrir la página (nadie acaba de agregar
   * nada) y después de cambiar o quitar un platillo.
   */
  readonly added: { readonly productName: string; readonly quantity: number } | null;
}

/** La cantidad más grande de un platillo en una línea (el máximo de `Stepper` y de la hoja del platillo). */
export const MAX_LINE_QUANTITY = 99;

/** Cuántas líneas lleva un pedido como máximo (`OnlineOrderInput.items` del contrato). */
export const MAX_LINES = 100;
/** Lo que se dice al querer pasar de ahí. */
export const FULL_ORDER = `Tu pedido ya lleva ${String(MAX_LINES)} platillos distintos. Quita alguno para agregar otro.`;

/** La versión de lo guardado. Si la forma cambia, sube, y lo guardado con la anterior se descarta. */
const VERSION = 1;

const EMPTY: OrderState = { lines: [], added: null };

/** Dónde se guarda el pedido de una sucursal. La dirección va en minúsculas, como la caché de la página. */
export function orderStorageKey(slug: string): string {
  return `umami.pedido.${slug.toLowerCase()}`;
}

/** Si un valor es una lista de textos. */
function isStringList(value: unknown): value is string[] {
  return Array.isArray(value) && value.every((v) => typeof v === 'string');
}

/**
 * Si un valor leído del dispositivo es de verdad un platillo del pedido.
 *
 * Concepto — «type guard» (`value is OrderLine`): lo que sale de `JSON.parse` puede ser cualquier cosa: lo guardó una
 * versión anterior de la página, o alguien lo cambió. TypeScript no puede saberlo, así que se recibe como `unknown` y se
 * revisa campo por campo; si la función dice `true`, TypeScript lo trata como `OrderLine` de ahí en adelante.
 */
function isOrderLine(value: unknown): value is OrderLine {
  return (
    isRecord(value) &&
    typeof value.id === 'string' &&
    typeof value.productId === 'string' &&
    typeof value.productName === 'string' &&
    typeof value.variantId === 'string' &&
    typeof value.notes === 'string' &&
    isRecord(value.selections) &&
    Object.values(value.selections).every(isStringList) &&
    typeof value.quantity === 'number' &&
    Number.isInteger(value.quantity) &&
    value.quantity >= 1 &&
    value.quantity <= MAX_LINE_QUANTITY
  );
}

/**
 * Lee los platillos de un texto guardado. Lo que no se entiende se descarta sin quejarse: es mejor un pedido vacío que
 * una página que no abre. Si solo un platillo está mal, se conservan los demás.
 */
export function parseLines(text: string | null): OrderLine[] {
  const saved = parseJson(text);
  if (!isRecord(saved) || saved.version !== VERSION || !Array.isArray(saved.lines)) return [];
  return saved.lines.filter(isOrderLine).slice(0, MAX_LINES);
}

/** Si dos platillos son el mismo: igual presentación, opciones y nota (la cantidad no cuenta). */
function isSameDish(a: NewOrderLine, b: NewOrderLine): boolean {
  const identity = (l: NewOrderLine) =>
    JSON.stringify([l.productId, l.variantId, l.selections, l.notes]);
  return identity(a) === identity(b);
}

/** El almacén del pedido. */
export interface OrderStore {
  /** El pedido de una sucursal. Regresa el mismo objeto mientras no cambie. */
  readonly get: (slug: string) => OrderState;
  /** Avisa con cada cambio; regresa cómo dejar de avisar. */
  readonly subscribe: (listener: () => void) => () => void;
  /**
   * Agrega un platillo; si ya hay uno igual, suma la cantidad. Regresa `false`, sin agregarlo, si el pedido ya lleva
   * {@link MAX_LINES} platillos distintos.
   */
  readonly add: (slug: string, line: NewOrderLine) => boolean;
  /** Cambia un platillo por otro armado de nuevo, en el mismo lugar. */
  readonly replace: (slug: string, id: string, line: NewOrderLine) => void;
  readonly setQuantity: (slug: string, id: string, quantity: number) => void;
  readonly remove: (slug: string, id: string) => void;
  /**
   * Quita lo que ya se envió: de cada platillo, la cantidad enviada. Lo que se agregó después del envío (en otra pestaña,
   * por ejemplo) se queda.
   */
  readonly removeSent: (slug: string, sent: readonly SentLine[]) => void;
}

/** Un platillo enviado: cuál y cuántos. */
export type SentLine = Pick<OrderLine, 'id' | 'quantity'>;

/** Crea el almacén del pedido. `storage` es `undefined` si el navegador no deja guardar. */
export function createOrderStore(storage: Storage | undefined): OrderStore {
  const saved = createPersistedStore<OrderState>({
    storage,
    keyOf: orderStorageKey,
    parse: (text) => {
      const lines = parseLines(text);
      return lines.length === 0 ? EMPTY : { lines, added: null };
    },
    serialize: ({ lines }) =>
      lines.length === 0 ? null : JSON.stringify({ version: VERSION, lines }),
  });
  /** Cambia los platillos. Nadie «acaba de agregar» nada, salvo que se diga. */
  const update = (
    slug: string,
    change: (lines: readonly OrderLine[]) => readonly OrderLine[],
    added: OrderState['added'] = null,
  ) => {
    saved.set(slug, { lines: change(saved.get(slug).lines), added });
  };

  return {
    get: saved.get,
    subscribe: saved.subscribe,
    add: (slug, line) => {
      const { lines } = saved.get(slug);
      const same = lines.find(
        (l) => isSameDish(l, line) && l.quantity + line.quantity <= MAX_LINE_QUANTITY,
      );
      if (same === undefined && lines.length >= MAX_LINES) return false;
      const added = { productName: line.productName, quantity: line.quantity };
      update(
        slug,
        () =>
          same === undefined
            ? [...lines, { ...line, id: newId() }]
            : lines.map((l) => (l === same ? { ...l, quantity: l.quantity + line.quantity } : l)),
        added,
      );
      return true;
    },
    replace: (slug, id, line) => {
      update(slug, (lines) => lines.map((l) => (l.id === id ? { ...line, id } : l)));
    },
    setQuantity: (slug, id, quantity) => {
      update(slug, (lines) => lines.map((l) => (l.id === id ? { ...l, quantity } : l)));
    },
    remove: (slug, id) => {
      update(slug, (lines) => lines.filter((l) => l.id !== id));
    },
    removeSent: (slug, sent) => {
      update(slug, (lines) =>
        lines.flatMap((l) => {
          const quantity = l.quantity - (sent.find((s) => s.id === l.id)?.quantity ?? 0);
          return quantity > 0 ? [{ ...l, quantity }] : [];
        }),
      );
    },
  };
}
