/**
 * Las reglas sin pantalla del checkout (CU-043): qué escribió el cliente, qué falta y el pedido que se manda
 * (`OnlineOrderInput` del contrato).
 *
 * La pantalla revisa lo evidente (falta el nombre, el teléfono no tiene 10 dígitos) para decirlo sin esperar; el servidor
 * lo revisa todo otra vez y su respuesta es la que vale.
 *
 * @packageDocumentation
 */

import type { Problem, Schemas } from '@umami/api-client';

import type { SavedAddress } from './addresses';
import type { GeoPoint } from './location';
import type { ModeSlots, OrderSlots, ServiceMode } from './slots';
import type { OrderLine } from './store';

/** El pedido como lo recibe el servidor. */
export type OrderInput = Schemas['OnlineOrderInput'];
/** El pedido ya armado, todavía sin su enlace de seguimiento: lo pone `newPending` (`sending.ts`), igual que la llave. */
export type OrderDraft = Omit<OrderInput, 'tracking_token'>;
/** Una forma de pago de la sucursal en una modalidad. */
export type PaymentOption = OrderSlots['payment_options'][number];

/** «Lo antes posible», en lugar de un día. */
export const ASAP = 'asap';

/** Lo que el cliente lleva escrito. Lo que no ha elegido es un texto vacío. */
export interface CheckoutForm {
  readonly mode: ServiceMode | '';
  /** {@link ASAP} o la fecha elegida («2026-12-24»). */
  readonly day: string;
  /** La hora elegida: su `starts_at`. */
  readonly slot: string;
  readonly name: string;
  readonly phone: string;
  readonly address: string;
  readonly references: string;
  /** El punto marcado en el mapa; `null` si no lo marcó, y entonces el envío queda por confirmar. */
  readonly location: GeoPoint | null;
  /** Si pidió recordar el domicilio en su dispositivo. */
  readonly remember: boolean;
  /** La forma de pago elegida ({@link paymentId}). */
  readonly payment: string;
  readonly notes: string;
}

/** Un checkout sin nada escrito. */
export const EMPTY_FORM: CheckoutForm = {
  mode: '',
  day: '',
  slot: '',
  name: '',
  phone: '',
  address: '',
  references: '',
  location: null,
  remember: false,
  payment: '',
  notes: '',
};

/** Un campo del checkout. */
export type Field = keyof CheckoutForm;
/** El error de cada campo que lo tiene. */
export type FieldErrors = Partial<Record<Field, string>>;

/** Los topes de lo que se escribe, los mismos del contrato. */
export const MAX_NAME = 80;
export const MAX_ADDRESS = 300;
export const MAX_REFERENCES = 200;
export const MAX_NOTES = 200;

/** Lo que identifica a una forma de pago dentro de su modalidad: «transfer/prepay». */
export function paymentId(option: Pick<PaymentOption, 'method' | 'timing'>): string {
  return `${option.method}/${option.timing}`;
}

/** Una forma de pago en palabras del cliente. */
export function paymentName(option: PaymentOption): string {
  const how = option.method === 'cash' ? 'Efectivo' : 'Transferencia';
  if (option.timing === 'prepay') return `${how} antes de preparar`;
  return `${how} al ${option.service_mode === 'pickup' ? 'recoger' : 'recibir'}`;
}

/** Lo que se puede elegir con lo que ya se eligió. */
export interface CheckoutChoices {
  readonly modes: readonly ModeSlots[];
  readonly mode: ModeSlots | undefined;
  readonly day: ModeSlots['days'][number] | undefined;
  readonly payments: readonly PaymentOption[];
  readonly payment: PaymentOption | undefined;
  /**
   * Lo que el cliente había elegido y se acaba de pasar: una hora (su `starts_at`) o {@link ASAP}. La pantalla lo dice en
   * cuanto ocurre; si solo se desmarcara, se enteraría hasta tocar «Enviar».
   */
  readonly lost: string | undefined;
}

/**
 * Pone lo que se elige solo y quita lo que ya no se puede, con los horarios de ahora. Los horarios se actualizan mientras
 * el cliente escribe: si su hora ya pasó, se borra para que elija otra, en lugar de enviar una que se va a rechazar.
 *
 * Se elige solo lo que no tiene alternativa (una sola modalidad, una sola forma de pago) y «lo antes posible» si se puede:
 * es lo que más se pide.
 */
export function settle(
  form: CheckoutForm,
  slots: OrderSlots,
): { readonly form: CheckoutForm; readonly choices: CheckoutChoices } {
  const modes = slots.modes.filter((m) => m.asap_available || m.days.length > 0);
  const mode =
    modes.find((m) => m.service_mode === form.mode) ?? (modes.length === 1 ? modes[0] : undefined);
  // Con la hora elegida pero sin el día (un envío que se recupera, `formOfInput`), el día es el de esa hora.
  const day = mode?.days.find((d) =>
    form.day === '' ? d.slots.some((s) => s.starts_at === form.slot) : d.date === form.day,
  );
  let dayValue = day?.date ?? '';
  if (day === undefined && mode?.asap_available === true && (form.day === '' || form.day === ASAP))
    dayValue = ASAP;
  const slot = day?.slots.find((s) => s.starts_at === form.slot);
  let lost: string | undefined;
  if (mode !== undefined && form.slot !== '' && slot === undefined) lost = form.slot;
  else if (mode !== undefined && form.day === ASAP && !mode.asap_available) lost = ASAP;
  const payments = slots.payment_options.filter((p) => p.service_mode === mode?.service_mode);
  const payment =
    payments.find((p) => paymentId(p) === form.payment) ??
    (payments.length === 1 ? payments[0] : undefined);
  return {
    form: {
      ...form,
      mode: mode?.service_mode ?? '',
      day: dayValue,
      slot: slot?.starts_at ?? '',
      payment: payment === undefined ? '' : paymentId(payment),
    },
    choices: { modes, mode, day, payments, payment, lost },
  };
}

/** Qué falta o está mal, campo por campo. Vacío si se puede enviar. */
export function validate(form: CheckoutForm): FieldErrors {
  const errors: FieldErrors = {};
  if (form.mode === '') errors.mode = 'Elige cómo lo quieres.';
  else {
    if (form.day === '') errors.day = 'Elige para cuándo lo quieres.';
    else if (form.day !== ASAP && form.slot === '') errors.slot = 'Elige una hora.';
    if (form.mode === 'delivery' && form.address.trim() === '')
      errors.address = 'Escribe a dónde lo llevamos.';
    if (form.payment === '') errors.payment = 'Elige cómo vas a pagar.';
  }
  if (form.name.trim() === '') errors.name = 'Escribe tu nombre.';
  // `\D` es cualquier cosa que no sea un dígito: espacios, guiones, paréntesis o el «+» de «+52».
  if (form.phone.replace(/\D/g, '').length < 10) errors.phone = 'Escribe tu teléfono a 10 dígitos.';
  return errors;
}

/** El día de entrega con el que se cotiza; `undefined` mientras el cliente no lo elige. */
export function deliveryDate(form: CheckoutForm, slots: OrderSlots): string | undefined {
  if (form.day === '') return undefined;
  return form.day === ASAP ? slots.business_date : form.day;
}

/** Los platillos como los recibe la cotización. */
export function quoteItems(lines: readonly OrderLine[]): Schemas['QuoteItem'][] {
  return lines.map((l) => ({
    product_id: l.productId,
    variant_id: l.variantId,
    // Una copia que se puede cambiar: el contrato pide listas normales y el pedido las guarda de solo lectura.
    options: Object.fromEntries(Object.entries(l.selections).map(([g, ids]) => [g, [...ids]])),
    quantity: l.quantity,
  }));
}

/**
 * El pedido que se manda, con lo que el cliente ya eligió (llamar solo si {@link validate} no encontró nada).
 * `totalCents` es el total de los platillos que está viendo y `feeCents`, el envío (`null` si dice «Por confirmar»): si los del
 * servidor son otros, no crea nada y avisa.
 */
export function orderInput(
  form: CheckoutForm,
  payment: PaymentOption,
  lines: readonly OrderLine[],
  totalCents: number,
  feeCents: number | null,
): OrderDraft {
  const items = quoteItems(lines);
  const optional = (text: string) => (text.trim() === '' ? null : text.trim());
  return {
    service_mode: payment.service_mode,
    scheduled_for: form.day === ASAP ? null : form.slot,
    customer: { name: form.name.trim(), phone: form.phone.trim() },
    ...(payment.service_mode === 'delivery' && {
      delivery: {
        address: form.address.trim(),
        references: optional(form.references),
        location: form.location,
        expected_fee_cents: feeCents,
      },
    }),
    payment: { method: payment.method, timing: payment.timing },
    notes: optional(form.notes),
    expected_items_total_cents: totalCents,
    items: items.map((item, i) => ({ ...item, notes: optional(lines[i]?.notes ?? '') })),
  };
}

/**
 * Lo escrito, sacado de un pedido ya mandado. Sirve cuando el cliente recargó la página con un envío pendiente y el
 * servidor lo rechaza: así corrige lo que haga falta sin escribir todo otra vez. `remember` es si había pedido recordar el
 * domicilio.
 */
export function formOfInput(input: OrderInput, remember: boolean): CheckoutForm {
  return {
    mode: input.service_mode,
    day: input.scheduled_for === null ? ASAP : '',
    slot: input.scheduled_for ?? '',
    name: input.customer.name,
    phone: input.customer.phone,
    address: input.delivery?.address ?? '',
    references: input.delivery?.references ?? '',
    location: input.delivery?.location ?? null,
    remember,
    payment: paymentId(input.payment),
    notes: input.notes ?? '',
  };
}

/** El domicilio que lleva escrito, como se recuerda en el dispositivo. */
export function addressOf(form: CheckoutForm): SavedAddress {
  return {
    address: form.address.trim(),
    references: form.references.trim(),
    location: form.location,
  };
}

/** El total de un pedido ya armado: los platillos más el envío que vio el cliente, si ya se sabía. */
export function inputTotal(input: OrderInput): number {
  return input.expected_items_total_cents + (input.delivery?.expected_fee_cents ?? 0);
}

/** A qué campo de la pantalla corresponde cada dato del contrato. */
const FIELD_OF_POINTER: Readonly<Record<string, Field>> = {
  '/service_mode': 'mode',
  '/scheduled_for': 'slot',
  '/customer/name': 'name',
  '/customer/phone': 'phone',
  '/delivery': 'address',
  '/delivery/address': 'address',
  '/delivery/references': 'references',
  '/delivery/location': 'location',
  '/payment/method': 'payment',
  '/payment/timing': 'payment',
  '/notes': 'notes',
};

/** Los errores que mandó el servidor, junto a su campo. Los que no son de un campo no salen aquí. */
export function fieldErrorsOf(problem: Problem): FieldErrors {
  const errors: FieldErrors = {};
  for (const e of problem.errors ?? []) {
    const field = FIELD_OF_POINTER[e.pointer];
    // Dos errores del mismo campo: basta el primero.
    if (field !== undefined) errors[field] ??= e.message;
  }
  return errors;
}

/** Un platillo que el servidor no puede vender ese día, y por qué. */
export interface ItemIssue {
  readonly name: string;
  readonly message: string;
}

/** Los platillos con problema de una cotización o de un envío rechazado (`/items/0/options/…`), uno por platillo. */
export function itemIssuesOf(problem: Problem, lines: readonly OrderLine[]): ItemIssue[] {
  const issues = new Map<number, ItemIssue>();
  for (const e of problem.errors ?? []) {
    const index = /^\/items\/(\d+)/.exec(e.pointer)?.[1];
    if (index === undefined) continue;
    const line = lines[Number(index)];
    if (line !== undefined && !issues.has(Number(index)))
      issues.set(Number(index), { name: line.productName, message: e.message });
  }
  return [...issues.values()];
}

/** Por qué el servidor no aceptó un pedido, listo para enseñarse. */
export interface Rejection {
  /** Uno distinto por rechazo: dice cuándo llevar el foco a lo que hay que corregir. */
  readonly id: string;
  /** Lo que va junto a un campo. */
  readonly errors: FieldErrors;
  /** Lo que no es de un campo; `null` si no hay. */
  readonly failure: string | null;
  /** El total que veía el cliente, si el precio cambió. */
  readonly previousTotal: number | null;
  /** El envío que veía el cliente, si cambió (`cents: null` = decía «Por confirmar»); `null` si no cambió. */
  readonly previousFee: { readonly cents: number | null } | null;
  /** Si el cliente ya lo vio en el checkout. Si no (cerró la hoja mientras se enviaba), la barra lo dice. */
  readonly seen: boolean;
}

/** Traduce el rechazo del servidor a lo que se enseña. `sent` es lo que se mandó. */
export function rejectionOf(id: string, problem: Problem, sent: OrderInput): Rejection {
  const errors = fieldErrorsOf(problem);
  const message = problem.detail ?? problem.title;
  let failure: string | null = null;
  if (problem.code === 'OUTSIDE_SERVICE_HOURS') errors.day = message;
  else if (problem.code === 'PAYMENT_NOT_ACCEPTED') errors.payment = message;
  else if (
    problem.code !== 'PRICE_CHANGED' &&
    problem.code !== 'DELIVERY_FEE_CHANGED' &&
    Object.keys(errors).length === 0
  ) {
    // Los platillos con problema los dice la cotización, que se vuelve a pedir: aquí no se repite.
    const aboutItems = problem.errors?.some((e) => /^\/items\/\d/.test(e.pointer)) ?? false;
    if (!aboutItems) failure = message;
  }
  return {
    id,
    errors,
    failure,
    previousTotal: problem.code === 'PRICE_CHANGED' ? sent.expected_items_total_cents : null,
    // Si cambiaron los dos, el código es `PRICE_CHANGED` y también viene el envío nuevo: se aceptan juntos.
    previousFee:
      problem.delivery_quote === undefined || sent.delivery === undefined
        ? null
        : { cents: sent.delivery.expected_fee_cents },
    seen: false,
  };
}
