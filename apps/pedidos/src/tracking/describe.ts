/**
 * El pedido en palabras del cliente (CU-003): qué significa cada estado, qué pidió, cuánto debe y qué se le escribe al
 * restaurante por WhatsApp. Sin pantalla, para poder probarlo solo.
 *
 * @packageDocumentation
 */

import { formatMoney } from '@umami/domain';
import type { AppIconName, OperationStatus } from '@umami/ui';

import { paymentName } from '../order/checkout';
import { calendarDate, localTime, longDate, whenText } from '../order/slots';
import type { Tracking, TrackingStatus } from './api';

/** Cómo se ve un estado: el color sale del estado de operación; el texto es el del cliente. */
export interface StatusView {
  readonly status: OperationStatus;
  readonly label: string;
  readonly icon?: AppIconName;
}

/**
 * La insignia de cada estado.
 *
 * Concepto — `Record<TrackingStatus, …>`: una entrada por cada estado del contrato. Si el contrato agrega uno, esto deja de
 * compilar hasta que se diga cómo se ve.
 */
export const STATUS_VIEW: Readonly<Record<TrackingStatus, StatusView>> = {
  received: { status: 'pending', label: 'Recibido' },
  rejected: { status: 'cancelled', label: 'Rechazado' },
  awaiting_transfer: { status: 'pending', label: 'Esperando tu transferencia' },
  confirmed: { status: 'pending', label: 'Confirmado', icon: 'ready' },
  preparing: { status: 'preparing', label: 'En preparación' },
  ready_for_pickup: { status: 'ready', label: 'Listo para recoger' },
  ready_awaiting_courier: { status: 'ready', label: 'Listo' },
  on_the_way: { status: 'ready', label: 'En camino', icon: 'delivery' },
  delivered: { status: 'delivered', label: 'Entregado' },
  cancelled: { status: 'cancelled', label: 'Cancelado' },
};

/** Si el pedido ya no se va a entregar. */
export function isOff(status: TrackingStatus): boolean {
  return status === 'rejected' || status === 'cancelled';
}

/** Qué está pasando y qué sigue, en una frase (los textos de CU-003, sin el folio: la pantalla ya lo enseña grande). */
export function statusMessage(tracking: Tracking): string {
  // De un pedido que no se va a entregar el servidor no dice si ya estaba pagado (`due_cents` es 0 de todos modos): se le dice
  // qué hacer si transfirió.
  const byTransfer = tracking.payment.method === 'transfer';
  switch (tracking.status) {
    case 'received':
      return 'El restaurante va a confirmar tu pedido.';
    case 'awaiting_transfer':
      return tracking.due_cents === null
        ? 'Tu pedido espera tu transferencia. En cuanto la veamos, lo preparamos.'
        : `Tu pedido espera tu transferencia de ${formatMoney(tracking.due_cents)}. En cuanto la veamos, lo preparamos.`;
    case 'confirmed':
      return 'Tu pedido ya está confirmado.';
    case 'preparing':
      return 'Tu pedido ya está en preparación.';
    case 'ready_for_pickup':
      return 'Tu pedido está listo. Ya puedes pasar por él.';
    case 'ready_awaiting_courier':
      return 'Tu pedido ya está listo. En cuanto salga el repartidor te avisamos.';
    case 'on_the_way':
      return 'Tu pedido va en camino.';
    case 'delivered':
      return '¡Buen provecho! Gracias por tu pedido.';
    case 'rejected':
      return `El restaurante no pudo aceptar tu pedido.${byTransfer ? ' Si ya transferiste, escríbele.' : ''}`;
    case 'cancelled':
      return `Tu pedido se canceló.${byTransfer ? ' Si ya transferiste, escríbele al restaurante.' : ''}`;
  }
}

/** Los estados en que la hora estimada le sirve al cliente. */
const EXPECTING: readonly TrackingStatus[] = [
  'confirmed',
  'preparing',
  'ready_awaiting_courier',
  'on_the_way',
];

/**
 * La hora estimada: «Llega entre 13:40 y 13:50», con el día si no es hoy; `null` si no hay o ya no viene al caso (lista para
 * recoger: ya puede pasar; esperando su transferencia: depende de ella).
 *
 * `isPast` es si esa hora ya pasó. Entonces se dice en pasado y nada más: a esta página no le consta por qué, y «llega entre
 * 13:40 y 13:50» a las 14:20 sería falso.
 */
export function promiseText(tracking: Tracking, isPast: boolean): string | null {
  const { promised, status, timezone, now, service_mode } = tracking;
  if (promised === null || !EXPECTING.includes(status)) return null;
  const from = localTime(promised.from, timezone);
  const to = localTime(promised.to, timezone);
  const hours = from === to ? `cerca de las ${from}` : `entre ${from} y ${to}`;
  const day = calendarDate(promised.from, timezone);
  const when = day === calendarDate(now, timezone) ? hours : `el ${longDate(day)} ${hours}`;
  if (isPast) return `La hora estimada era ${when}.`;
  return `${service_mode === 'pickup' ? 'Estará listo' : 'Llega'} ${when}.`;
}

/** Un paso del pedido en la lista del seguimiento. */
export interface Step {
  readonly label: string;
  readonly done: boolean;
  /** A qué hora ocurrió; `null` si todavía no. */
  readonly time: string | null;
}

/** Hasta qué paso llegó cada estado. */
const REACHED: Readonly<Record<TrackingStatus, number>> = {
  rejected: 0,
  cancelled: 0,
  received: 1,
  awaiting_transfer: 1,
  confirmed: 1,
  preparing: 2,
  ready_awaiting_courier: 2,
  ready_for_pickup: 3,
  on_the_way: 3,
  delivered: 4,
};

/**
 * Los cuatro pasos del boceto (`ux/bocetos/cliente-seguimiento.png`); el tercero depende de la modalidad. Vacío si el pedido
 * se rechazó o se canceló: unos pasos a medias parecerían que sigue en marcha.
 */
export function stepsOf(tracking: Tracking): Step[] {
  if (isOff(tracking.status)) return [];
  const { steps } = tracking;
  // Cada paso con su hora. `[string, string | null][]`: una lista de parejas.
  const all: [string, string | null][] = [
    ['Recibido', tracking.created_at],
    ['En preparación', steps.preparing_at],
    tracking.service_mode === 'pickup'
      ? ['Listo para recoger', steps.ready_at]
      : ['En camino', steps.out_at],
    ['Entregado', steps.delivered_at],
  ];
  return all.map(([label, at], i) => {
    const done = i < REACHED[tracking.status];
    // Un pedido que regresó a preparación pudo haber pasado ya por otro paso: sin palomita, no hay hora.
    return { label, done, time: done && at !== null ? momentText(tracking, at) : null };
  });
}

/** Una hora de la sucursal: «13:02», o «23 dic, 13:02» si no fue hoy. */
export function momentText(tracking: Pick<Tracking, 'now' | 'timezone'>, instant: string): string {
  const { now, timezone } = tracking;
  const time = localTime(instant, timezone);
  if (calendarDate(instant, timezone) === calendarDate(now, timezone)) return time;
  const day = new Intl.DateTimeFormat('es-MX', {
    timeZone: timezone,
    day: 'numeric',
    month: 'short',
  }).format(new Date(instant));
  return `${day}, ${time}`;
}

/** Para cuándo es: «Jueves 24 de diciembre a las 13:30» o «Lo antes posible, jueves 24 de diciembre». */
export function whenOf(tracking: Tracking): string {
  const when = whenText(tracking, tracking.scheduled_for);
  return tracking.scheduled_for === null ? `${when}, ${longDate(tracking.delivery_date)}` : when;
}

/** «Para recoger» o «A domicilio». */
export function modeName(mode: Tracking['service_mode']): string {
  return mode === 'pickup' ? 'Para recoger' : 'A domicilio';
}

/**
 * La presentación y las opciones de un artículo: «Combo · 2 Pastor, Bistec · Refresco». Las respuestas de una misma pregunta
 * van juntas, como en el carrito.
 */
export function describeItem(item: Tracking['items'][number]): string {
  const groups = new Map<string, string[]>();
  for (const { group_name, option_name, quantity } of item.options) {
    const names = groups.get(group_name) ?? [];
    names.push(quantity === 1 ? option_name : `${String(quantity)} ${option_name}`);
    groups.set(group_name, names);
  }
  return [item.variant_name, ...[...groups.values()].map((names) => names.join(', '))].join(' · ');
}

/**
 * El renglón del total: lo que falta pagar, si falta; si no, el total y si ya se pagó. Lo que falta lo dice el servidor
 * (`due_cents`), que es quien sabe si la transferencia llegó.
 */
export function totalOf(tracking: Tracking): {
  readonly label: string;
  readonly cents: number;
  readonly isPaid: boolean;
} {
  const { status, payment, service_mode, due_cents: due, total_cents: total } = tracking;
  // «Total a transferir $35.00» junto a «todavía no transfieras» se contradirían.
  if (due === null) return { label: 'Total sin el envío', cents: total, isPaid: false };
  // Rechazado o cancelado tampoco se debe nada, pero eso no quiere decir que se pagó.
  if (due === 0) return { label: 'Total', cents: total, isPaid: !isOff(status) };
  if (payment.timing === 'prepay')
    return { label: 'Total a transferir', cents: due, isPaid: false };
  if (status === 'delivered') return { label: 'Te falta pagar', cents: due, isPaid: false };
  const moment = service_mode === 'pickup' ? 'recoger' : 'recibir';
  return { label: `Total a pagar al ${moment}`, cents: due, isPaid: false };
}

/** Hasta cuántos caracteres lleva el mensaje de WhatsApp: una dirección muy larga no abre en algunos celulares. */
const MAX_MESSAGE = 1500;

/**
 * El mensaje con el que el cliente le manda su pedido al restaurante. El folio va primero: con él lo ubican. Si el pedido es
 * enorme, en lugar de los artículos dice cuántos son.
 */
export function orderMessage(tracking: Tracking): string {
  const { items, delivery_fee_cents: fee } = tracking;
  const lines = items.map(
    (i) =>
      `${String(i.quantity)} × ${i.product_name} (${describeItem(i)}): ${formatMoney(i.line_total_cents)}`,
  );
  const write = (what: readonly string[]) =>
    [
      `Hola, hice el pedido ${tracking.folio} en su página.`,
      `${modeName(tracking.service_mode)} · ${whenOf(tracking)}`,
      '',
      ...what,
      '',
      ...(tracking.service_mode === 'delivery'
        ? [`Envío: ${fee === null ? 'por confirmar' : formatMoney(fee)}`]
        : []),
      `Total: ${formatMoney(tracking.total_cents)}${fee === null ? ' más el envío' : ''}`,
      paymentName({ service_mode: tracking.service_mode, ...tracking.payment }),
    ].join('\n');
  const full = write(lines);
  if (full.length <= MAX_MESSAGE) return full;
  const count = items.reduce((sum, i) => sum + i.quantity, 0);
  return write([`${String(count)} platillos (la lista completa está en el pedido)`]);
}

/** El mensaje para preguntar por un pedido que ya se mandó. */
export function questionMessage(tracking: Tracking): string {
  return `Hola, te escribo por mi pedido ${tracking.folio}.`;
}

/**
 * La dirección que abre WhatsApp con un mensaje escrito; el cliente es quien toca «Enviar».
 *
 * Concepto — `encodeURIComponent`: escribe un texto de forma que quepa en una dirección (los espacios y saltos de línea no se
 * pueden poner tal cual).
 */
export function whatsappLink(phone: string, message: string): string {
  // `phone` viene con «+» y sin espacios («+523120000000»); WhatsApp lo quiere solo con dígitos.
  return `https://wa.me/${phone.replace(/\D/g, '')}?text=${encodeURIComponent(message)}`;
}

/** El título de la pestaña. */
export function trackingTitle(tracking: Tracking): string {
  return `Pedido ${tracking.folio} · ${tracking.restaurant.name}`;
}
