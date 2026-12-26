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
  // Con lo que hay hoy no se sabe si ya pagó (1.5.2): se le dice qué hacer si lo hizo.
  const byTransfer = tracking.payment.method === 'transfer';
  switch (tracking.status) {
    case 'received':
      return 'El restaurante va a confirmar tu pedido.';
    case 'awaiting_transfer':
      return tracking.delivery_fee_cents === null
        ? 'Tu pedido espera tu transferencia. En cuanto la veamos, lo preparamos.'
        : `Tu pedido espera tu transferencia de ${formatMoney(tracking.total_cents)}. En cuanto la veamos, lo preparamos.`;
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

/** Un paso del pedido en la lista del seguimiento. */
export interface Step {
  readonly label: string;
  readonly done: boolean;
  /** A qué hora ocurrió; `null` si todavía no, o si no se sabe (las horas de los demás pasos llegan en la 1.5.2). */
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
  const third = tracking.service_mode === 'pickup' ? 'Listo para recoger' : 'En camino';
  return ['Recibido', 'En preparación', third, 'Entregado'].map((label, i) => ({
    label,
    done: i < REACHED[tracking.status],
    time: i === 0 ? momentText(tracking, tracking.created_at) : null,
  }));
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
 * Cómo se llama el total: lo que falta pagar, si falta. Cuánto se ha pagado de verdad lo dirá el servidor en la 1.5.2; hasta
 * entonces, un pedido que se paga por adelantado y ya se está preparando solo dice «Total».
 */
export function totalLabel(tracking: Tracking): string {
  const { status, payment, service_mode } = tracking;
  if (isOff(status) || status === 'delivered') return 'Total';
  // «Total a transferir $35.00» junto a «todavía no transfieras» se contradirían.
  if (tracking.delivery_fee_cents === null) return 'Total sin el envío';
  if (payment.timing === 'on_receipt')
    return `Total a pagar al ${service_mode === 'pickup' ? 'recoger' : 'recibir'}`;
  return status === 'received' || status === 'awaiting_transfer' ? 'Total a transferir' : 'Total';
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
