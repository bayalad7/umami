/**
 * Los días y horas en que la sucursal recibe pedidos, en palabras del cliente (CU-002, CU-035; ADR-0030).
 *
 * El servidor decide qué se puede elegir y por qué falta un día (`GET …/order-slots`); aquí solo se dice en español. Nada
 * usa el reloj del celular: «hoy» y «mañana» salen de la hora del servidor (`now`) en la zona horaria de la sucursal.
 *
 * @packageDocumentation
 */

import type { Schemas, UmamiClient } from '@umami/api-client';
import { queryOptions } from '@tanstack/react-query';

/** Lo que el cliente puede elegir al pedir. */
export type OrderSlots = Schemas['OrderSlots'];
/** Lo que se puede elegir en una modalidad (para recoger o a domicilio). */
export type ModeSlots = OrderSlots['modes'][number];
/** Para recoger o a domicilio. */
export type ServiceMode = ModeSlots['service_mode'];

/** La llave de los horarios de una sucursal en la caché. */
export function slotsKey(branchId: string) {
  return ['order-slots', branchId] as const;
}

/** Cada cuánto se vuelven a pedir los horarios mientras se ven: cambian con la hora. */
export const SLOTS_REFRESH_MS = 60_000;

/** La consulta de los horarios de una sucursal. */
export function slotsQuery(api: UmamiClient, branchId: string) {
  return queryOptions({
    queryKey: slotsKey(branchId),
    queryFn: async (): Promise<OrderSlots> => {
      const { data, response } = await api.GET('/v1/branches/{branch_id}/order-slots', {
        params: { path: { branch_id: branchId } },
      });
      if (data === undefined)
        throw new Error(`Los horarios respondieron ${String(response.status)}`);
      return data;
    },
    staleTime: SLOTS_REFRESH_MS,
  });
}

/** Suma días a una fecha «2026-12-24». */
function addDays(date: string, days: number): string {
  const d = new Date(`${date}T00:00:00Z`);
  d.setUTCDate(d.getUTCDate() + days);
  return d.toISOString().slice(0, 10);
}

/**
 * La fecha del calendario («2026-12-24») de un instante en la sucursal.
 *
 * Concepto — `Intl.DateTimeFormat`: el navegador sabe escribir fechas en cualquier idioma y zona horaria. El formato de
 * Suecia (`sv-SE`) es justo «2026-12-24», y con `timeZone` no importa en qué zona esté el celular.
 */
export function calendarDate(instant: string, timeZone: string): string {
  return new Intl.DateTimeFormat('sv-SE', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(new Date(instant));
}

/**
 * Una fecha en palabras: «jueves 24 de diciembre». La fecha no tiene hora ni zona: se lee y se escribe en UTC, para que
 * no se recorra un día.
 */
export function longDate(date: string): string {
  return new Intl.DateTimeFormat('es-MX', {
    timeZone: 'UTC',
    weekday: 'long',
    day: 'numeric',
    month: 'long',
  })
    .format(new Date(`${date}T00:00:00Z`))
    .replace(',', '');
}

/**
 * Un día como lo diría una persona: «hoy», «mañana viernes 25 de diciembre» o «sábado 26 de diciembre».
 *
 * Entre la medianoche y la hora en que empieza el día de operación (un restaurante que cierra a las 02:00), «hoy» del
 * restaurante es «ayer» en el calendario y las dos palabras confundirían: ahí se dice solo la fecha.
 */
export function dayName(slots: OrderSlots, date: string): string {
  const today = slots.business_date;
  if (calendarDate(slots.now, slots.timezone) === today) {
    if (date === today) return 'hoy';
    if (date === addDays(today, 1)) return `mañana ${longDate(date)}`;
  }
  return longDate(date);
}

/** Un día dentro de una frase: «para hoy», «para mañana viernes…», «para el sábado 26 de diciembre». */
function forDay(slots: OrderSlots, date: string): string {
  const day = dayName(slots, date);
  return day === longDate(date) ? `para el ${day}` : `para ${day}`;
}

/** La misma frase con la primera letra en mayúscula. */
export function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/**
 * Una hora para elegir: «13:30». Si es de la madrugada siguiente (la 01:00 del viernes es del sábado en el calendario), lo
 * dice: «01:00 (madrugada del sábado)».
 */
export function slotName(
  slots: Pick<OrderSlots, 'timezone'>,
  date: string,
  slot: ModeSlots['days'][number]['slots'][number],
): string {
  const calendar = calendarDate(slot.starts_at, slots.timezone);
  if (calendar === date) return slot.local_time;
  const weekday = new Intl.DateTimeFormat('es-MX', { timeZone: 'UTC', weekday: 'long' }).format(
    new Date(`${calendar}T00:00:00Z`),
  );
  return `${slot.local_time} (madrugada del ${weekday})`;
}

/** Cuántos días que faltan se explican: con más, el cliente deja de leer. */
const MAX_EXPLAINED = 3;

/**
 * Por qué no se puede elegir un día que sí tiene horario, un renglón por día. El caso que más confunde es el corte: a las
 * 21:05 el día de mañana desaparece, y al amanecer vuelve a aparecer. Por eso se dicen las dos cosas.
 */
export function explainMissingDays(slots: OrderSlots, mode: ModeSlots): string[] {
  return mode.unavailable_days.slice(0, MAX_EXPLAINED).map(({ date, reason, available_from }) => {
    const day = dayName(slots, date);
    switch (reason) {
      case 'closed':
        return day === 'hoy' ? 'Hoy está cerrado.' : `${capitalize(day)}: cerrado.`;
      case 'no_slots_left':
        if (day !== 'hoy') return `${capitalize(day)}: ya no quedan horas.`;
        return mode.asap_available
          ? 'Para hoy solo queda «lo antes posible».'
          : 'Hoy ya no recibimos pedidos.';
      case 'past_cutoff': {
        const cutoff = slots.cutoff_time ?? '';
        const from =
          available_from === null
            ? ''
            : ` Desde las ${localTime(available_from, slots.timezone)} de ese día puedes pedir para ese mismo día.`;
        return `${capitalize(forDay(slots, date))} recibimos pedidos hasta las ${cutoff} del día anterior.${from}`;
      }
    }
  });
}

/** La hora del reloj de la sucursal en un instante: «05:00». */
export function localTime(instant: string, timeZone: string): string {
  // `hourCycle: 'h23'`: de 00 a 23; sin él, algunos navegadores escriben la medianoche como «24:00».
  return new Intl.DateTimeFormat('es-MX', {
    timeZone,
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(new Date(instant));
}

/** Una hora elegida en palabras: «jueves 24 de diciembre a las 13:30»; `null` es «lo antes posible». */
export function whenText(slots: Pick<OrderSlots, 'timezone'>, scheduledFor: string | null): string {
  if (scheduledFor === null) return 'Lo antes posible';
  const day = capitalize(longDate(calendarDate(scheduledFor, slots.timezone)));
  return `${day} a las ${localTime(scheduledFor, slots.timezone)}`;
}

/** Si se puede pedir algo en una modalidad: ahora mismo o para alguna hora. */
export function canOrder(mode: ModeSlots): boolean {
  return mode.asap_available || mode.days.length > 0;
}

/**
 * Lo que hay que avisar antes de que el cliente arme su pedido (CU-035); `null` si hoy se puede pedir con normalidad.
 *
 * `canOrder` dice si de todos modos vale la pena armarlo: con «programa para el viernes» sí; en pausa, no.
 */
export function orderingNotice(
  slots: OrderSlots,
): { readonly message: string; readonly canOrder: boolean } | null {
  if (slots.paused)
    return {
      message: 'Por ahora no recibimos pedidos. Puedes armar el tuyo y enviarlo más tarde.',
      canOrder: false,
    };
  const open = slots.modes.filter(canOrder);
  if (open.length === 0)
    return { message: 'Por ahora no hay horarios disponibles.', canOrder: false };
  const today = open.some(
    (m) => m.asap_available || m.days.some((d) => d.date === slots.business_date),
  );
  if (today) return null;
  // El primer día que se ofrece en cualquier modalidad. Las fechas «2026-12-24» se ordenan bien como texto.
  const first = open.flatMap((m) => m.days.map((d) => d.date)).sort()[0] ?? '';
  // «Ya no» solo si hoy había servicio y se acabó; un lunes sin servicio, simplemente «no».
  const isOver = slots.modes.some((m) =>
    m.unavailable_days.some((d) => d.date === slots.business_date && d.reason === 'no_slots_left'),
  );
  return {
    message: `Hoy ${isOver ? 'ya no' : 'no'} recibimos pedidos. Puedes programar ${forDay(slots, first)}.`,
    canOrder: true,
  };
}
