// Los horarios en palabras (CU-035): el corte, los días cerrados, la madrugada y lo que se avisa en el menú.

import { describe, expect, it } from 'vitest';

import { thursdaySlots } from '../test/ordering';
import {
  dayName,
  explainMissingDays,
  orderingNotice,
  slotName,
  whenText,
  type ModeSlots,
  type OrderSlots,
} from './slots';

/** La primera modalidad de unos horarios. */
function firstMode(slots: OrderSlots): ModeSlots {
  const [mode] = slots.modes;
  if (mode === undefined) throw new Error('Los horarios no traen modalidades');
  return mode;
}

const base = thursdaySlots('sucursal');
const pickup = firstMode(base);

/** Los mismos horarios, solo para recoger, con cambios. */
function onlyPickup(mode: Partial<ModeSlots>, slots: Partial<OrderSlots> = {}): OrderSlots {
  return thursdaySlots('sucursal', { modes: [{ ...pickup, ...mode }], ...slots });
}

function explain(slots: OrderSlots): string[] {
  return explainMissingDays(slots, firstMode(slots));
}

describe('explainMissingDays', () => {
  it('después del corte dice hasta cuándo se podía y desde cuándo se puede otra vez', () => {
    // Miércoles 23 a las 21:05: el jueves desapareció.
    const slots = onlyPickup(
      {
        unavailable_days: [
          { date: '2026-12-24', reason: 'past_cutoff', available_from: '2026-12-24T11:00:00Z' },
        ],
      },
      { now: '2026-12-24T03:05:00Z', business_date: '2026-12-23' },
    );
    expect(explain(slots)).toEqual([
      'Para mañana jueves 24 de diciembre recibimos pedidos hasta las 21:00 del día anterior. Desde las 05:00 de ese día puedes pedir para ese mismo día.',
    ]);
  });

  it('dice los días cerrados y que hoy ya no quedan horas', () => {
    const missing = (reason: 'closed' | 'no_slots_left', date: string) => ({
      date,
      reason,
      available_from: null,
    });
    const days = [missing('no_slots_left', '2026-12-24'), missing('closed', '2026-12-25')];
    expect(explain(onlyPickup({ unavailable_days: days }))).toEqual([
      'Hoy ya no recibimos pedidos.',
      'Mañana viernes 25 de diciembre: cerrado.',
    ]);
    expect(explain(onlyPickup({ unavailable_days: days, asap_available: true }))[0]).toBe(
      'Para hoy solo queda «lo antes posible».',
    );
    expect(explain(onlyPickup({ unavailable_days: [missing('closed', '2026-12-24')] }))).toEqual([
      'Hoy está cerrado.',
    ]);
  });
});

describe('días y horas', () => {
  it('«hoy» y «mañana» son los de la sucursal, no los del celular', () => {
    expect(dayName(base, '2026-12-24')).toBe('hoy');
    expect(dayName(base, '2026-12-25')).toBe('mañana viernes 25 de diciembre');
    expect(dayName(base, '2026-12-26')).toBe('sábado 26 de diciembre');
    // Una taquería que cierra a las 02:00, el sábado a las 00:30: para ella sigue siendo viernes. Solo se dice la fecha.
    const night = { ...base, now: '2026-12-26T06:30:00Z', business_date: '2026-12-25' };
    expect(dayName(night, '2026-12-25')).toBe('viernes 25 de diciembre');
    expect(dayName(night, '2026-12-26')).toBe('sábado 26 de diciembre');
  });

  it('una hora de la madrugada dice de qué día es', () => {
    const slot = { starts_at: '2026-12-26T07:00:00Z', local_time: '01:00' };
    expect(slotName(base, '2026-12-25', slot)).toBe('01:00 (madrugada del sábado)');
    expect(
      slotName(base, '2026-12-24', { starts_at: '2026-12-24T19:00:00Z', local_time: '13:00' }),
    ).toBe('13:00');
  });

  it('lo elegido, en palabras', () => {
    expect(whenText(base, null)).toBe('Lo antes posible');
    expect(whenText(base, '2026-12-24T19:30:00Z')).toBe('Jueves 24 de diciembre a las 13:30');
  });
});

describe('orderingNotice', () => {
  it('no avisa nada si hoy se puede pedir', () => {
    expect(orderingNotice(base)).toBeNull();
    expect(orderingNotice(onlyPickup({ asap_available: true, days: [] }))).toBeNull();
  });

  it('avisa para cuándo se puede, la pausa y cuando no hay nada', () => {
    const later = { days: pickup.days.slice(1) };
    // Sin servicio hoy es «no»; con servicio que ya terminó, «ya no».
    expect(orderingNotice(onlyPickup(later))).toEqual({
      message: 'Hoy no recibimos pedidos. Puedes programar para el sábado 26 de diciembre.',
      canOrder: true,
    });
    const over = { date: '2026-12-24', reason: 'no_slots_left' as const, available_from: null };
    expect(orderingNotice(onlyPickup({ ...later, unavailable_days: [over] }))?.message).toMatch(
      /^Hoy ya no recibimos pedidos\./,
    );
    expect(orderingNotice(onlyPickup({ days: [] }, { paused: true }))).toMatchObject({
      canOrder: false,
    });
    expect(orderingNotice(onlyPickup({ days: [] }))).toEqual({
      message: 'Por ahora no hay horarios disponibles.',
      canOrder: false,
    });
    expect(orderingNotice(thursdaySlots('sucursal', { modes: [] }))?.canOrder).toBe(false);
  });
});
