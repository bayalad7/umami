// El pedido en palabras del cliente (CU-003), en las dos modalidades.

import { describe, expect, it } from 'vitest';

import { savedOnTheWay, savedRejected, savedTracking } from '../test/fixtures';
import {
  TRACKING_LATER_REFRESH_MS,
  TRACKING_REFRESH_MS,
  newTrackingToken,
  refreshEvery,
} from './api';
import type { Tracking, TrackingStatus } from './api';
import {
  STATUS_VIEW,
  describeItem,
  momentText,
  orderMessage,
  promiseText,
  statusMessage,
  stepsOf,
  totalOf,
  whatsappLink,
  whenOf,
} from './describe';

/** El pedido guardado, con cambios. */
const order = (change: Partial<Tracking> = {}): Tracking => ({ ...savedTracking, ...change });

describe('el enlace', () => {
  it('tiene la forma del contrato y nunca se repite', () => {
    const tokens = Array.from({ length: 200 }, newTrackingToken);
    for (const token of tokens) expect(token).toMatch(/^umr_[A-Za-z0-9_-]{43}$/);
    expect(new Set(tokens).size).toBe(200);
  });
});

describe('cada cuánto se pregunta', () => {
  it.each<[string, Partial<Tracking>, number | false]>([
    ['es para hoy', {}, TRACKING_REFRESH_MS],
    ['es para otro día', { delivery_date: '2026-12-03' }, TRACKING_LATER_REFRESH_MS],
    // Las 23:30 del día 2 en la sucursal ya son el día 3 en UTC: manda la zona de la sucursal.
    ['«hoy» es el de la sucursal', { now: '2026-12-03T05:30:00Z' }, TRACKING_REFRESH_MS],
    ['ya se entregó y se pagó', { status: 'delivered', due_cents: 0 }, false],
    [
      'se entregó y falta la transferencia',
      { status: 'delivered', due_cents: 5000 },
      TRACKING_REFRESH_MS,
    ],
    ['lo rechazaron', { status: 'rejected' }, false],
    ['se canceló', { status: 'cancelled' }, false],
  ])('%s', (_, change, expected) => {
    expect(refreshEvery(order(change))).toBe(expected);
  });
});

describe('qué se dice de cada estado', () => {
  const priced = { delivery_fee_cents: 6000, total_cents: 19000, due_cents: 19000 };
  const pickup = { service_mode: 'pickup' as const, delivery_fee_cents: 0, due_cents: 13000 };
  it.each<[TrackingStatus, Partial<Tracking>, string, number]>([
    ['received', {}, 'El restaurante va a confirmar tu pedido.', 1],
    ['confirmed', {}, 'Tu pedido ya está confirmado.', 1],
    ['preparing', {}, 'Tu pedido ya está en preparación.', 2],
    ['ready_for_pickup', pickup, 'Tu pedido está listo. Ya puedes pasar por él.', 3],
    [
      'ready_awaiting_courier',
      {},
      'Tu pedido ya está listo. En cuanto salga el repartidor te avisamos.',
      2,
    ],
    ['on_the_way', {}, 'Tu pedido va en camino.', 3],
    ['delivered', {}, '¡Buen provecho! Gracias por tu pedido.', 4],
  ])('%s', (status, change, message, done) => {
    const tracking = order({ ...change, status });
    expect(statusMessage(tracking)).toBe(message);
    expect(stepsOf(tracking).filter((s) => s.done)).toHaveLength(done);
    expect(STATUS_VIEW[status].label).not.toBe('');
  });

  it('esperando la transferencia dice cuánto, si ya se sabe el envío', () => {
    const tracking = order({
      status: 'awaiting_transfer',
      delivery_fee_cents: 6000,
      total_cents: 71000,
      due_cents: 71000,
    });
    expect(statusMessage(tracking)).toBe(
      'Tu pedido espera tu transferencia de $710.00. En cuanto la veamos, lo preparamos.',
    );
    expect(statusMessage({ ...tracking, delivery_fee_cents: null, due_cents: null })).not.toContain(
      '$',
    );
  });

  it('rechazado o cancelado no enseña pasos, y a quien paga por transferencia le dice qué hacer', () => {
    for (const status of ['rejected', 'cancelled'] as const) {
      expect(stepsOf(order({ status }))).toEqual([]);
      expect(statusMessage(order({ status }))).toContain('Si ya transferiste');
      const cash = { method: 'cash', timing: 'on_receipt' } as const;
      expect(statusMessage(order({ status, payment: cash }))).not.toContain('transferiste');
    }
  });

  it('el tercer paso depende de la modalidad', () => {
    expect(stepsOf(order())[2]?.label).toBe('En camino');
    expect(stepsOf(order(pickup))[2]?.label).toBe('Listo para recoger');
  });

  it('cada paso hecho lleva su hora, y los que faltan no', () => {
    const steps = {
      ...savedTracking.steps,
      confirmed_at: '2026-12-02T19:41:00Z',
      preparing_at: '2026-12-02T19:45:00Z',
      ready_at: '2026-12-02T20:01:00Z',
      out_at: '2026-12-02T20:05:00Z',
    };
    const times = (change: Partial<Tracking>) =>
      stepsOf(order({ steps, ...change })).map((s) => s.time);
    expect(times({ status: 'on_the_way' })).toEqual(['13:40', '13:45', '14:05', null]);
    expect(times({ ...pickup, status: 'ready_for_pickup' })).toEqual([
      '13:40',
      '13:45',
      '14:01',
      null,
    ]);
    // Listo, pero todavía no sale: «En camino» sigue pendiente.
    expect(times({ status: 'ready_awaiting_courier' })).toEqual(['13:40', '13:45', null, null]);
  });

  const cash = { payment: { method: 'cash', timing: 'on_receipt' } } as const;
  const later = { payment: { method: 'transfer', timing: 'on_receipt' } } as const;
  it.each<[string, Partial<Tracking>, string, number, boolean]>([
    ['sin saber el envío', {}, 'Total sin el envío', 13000, false],
    ['por adelantado', priced, 'Total a transferir', 19000, false],
    [
      'en marcha sin haber pagado',
      { ...priced, status: 'preparing' },
      'Total a transferir',
      19000,
      false,
    ],
    ['ya pagado', { ...priced, status: 'preparing', due_cents: 0 }, 'Total', 19000, true],
    ['cancelado', { ...priced, status: 'cancelled', due_cents: 0 }, 'Total', 19000, false],
    ['en efectivo a domicilio', { ...priced, ...cash }, 'Total a pagar al recibir', 19000, false],
    ['en efectivo al recoger', { ...pickup, ...cash }, 'Total a pagar al recoger', 13000, false],
    [
      'entregado sin transferir',
      { ...priced, ...later, status: 'delivered' },
      'Te falta pagar',
      19000,
      false,
    ],
  ])('el total dice lo que falta pagar: %s', (_, change, label, cents, isPaid) => {
    expect(totalOf(order(change))).toEqual({ label, cents, isPaid });
  });
});

describe('la hora estimada', () => {
  const promised = { from: '2026-12-02T20:00:00Z', to: '2026-12-02T20:10:00Z' };
  const tomorrow = { from: '2026-12-03T19:30:00Z', to: '2026-12-03T19:40:00Z' };
  const pickup = { service_mode: 'pickup' } as const;
  it.each<[TrackingStatus, Partial<Tracking>, boolean, string | null]>([
    ['confirmed', {}, false, 'Llega entre 14:00 y 14:10.'],
    ['on_the_way', {}, false, 'Llega entre 14:00 y 14:10.'],
    ['preparing', pickup, false, 'Estará listo entre 14:00 y 14:10.'],
    [
      'confirmed',
      { promised: tomorrow },
      false,
      'Llega el jueves 3 de diciembre entre 13:30 y 13:40.',
    ],
    [
      'confirmed',
      { promised: { ...promised, to: promised.from } },
      false,
      'Llega cerca de las 14:00.',
    ],
    ['on_the_way', {}, true, 'La hora estimada era entre 14:00 y 14:10.'],
    ['confirmed', { promised: null }, false, null],
    ['awaiting_transfer', {}, false, null],
    ['ready_for_pickup', pickup, false, null],
    ['delivered', {}, true, null],
    ['cancelled', {}, false, null],
  ])('%s %j, pasada: %s', (status, change, isPast, text) => {
    expect(promiseText(order({ promised, ...change, status }), isPast)).toBe(text);
  });

  it('los pedidos guardados del servidor traen lo que la página enseña', () => {
    expect(promiseText(savedOnTheWay, false)).toBe('Llega cerca de las 13:40.');
    expect(stepsOf(savedOnTheWay).map((s) => s.time)).toEqual(['13:40', '13:40', '13:40', null]);
    expect(totalOf(savedOnTheWay)).toEqual({ label: 'Total', cents: 11900, isPaid: true });
    expect(savedRejected.reason).toBe('El cliente no contesta');
    expect(totalOf(savedRejected).isPaid).toBe(false);
  });
});

describe('fechas', () => {
  it('dice para cuándo es, también lo antes posible', () => {
    expect(whenOf(order())).toBe('Miércoles 2 de diciembre a las 13:40');
    expect(whenOf(order({ scheduled_for: null }))).toBe(
      'Lo antes posible, miércoles 2 de diciembre',
    );
  });

  it('la hora de un paso lleva el día si no fue hoy', () => {
    expect(momentText(savedTracking, '2026-12-02T19:02:00Z')).toBe('13:02');
    expect(momentText(savedTracking, '2026-12-01T19:02:00Z')).toBe('1 dic, 13:02');
  });
});

describe('el mensaje de WhatsApp', () => {
  it('junta las respuestas de cada pregunta', () => {
    const [item] = savedTracking.items;
    if (item === undefined) throw new Error('La respuesta guardada no trae artículos');
    expect(describeItem(item)).toBe('Combo · 2 Pastor, Bistec · Refresco');
  });

  it('empieza con el folio y dice todo lo del pedido', () => {
    expect(orderMessage(savedTracking).split('\n')).toEqual([
      'Hola, hice el pedido CEN-20261202-001 en su página.',
      'A domicilio · Miércoles 2 de diciembre a las 13:40',
      '',
      '1 × Combo taquero (Combo · 2 Pastor, Bistec · Refresco): $130.00',
      '',
      'Envío: por confirmar',
      'Total: $130.00 más el envío',
      'Transferencia antes de preparar',
    ]);
  });

  it('un pedido enorme dice cuántos platillos son en lugar de la lista', () => {
    const [item] = savedTracking.items;
    if (item === undefined) throw new Error('La respuesta guardada no trae artículos');
    const message = orderMessage(
      order({ items: Array.from({ length: 60 }, () => ({ ...item, quantity: 2 })) }),
    );
    expect(message.length).toBeLessThan(500);
    expect(message).toContain('120 platillos');
    expect(message).toContain('CEN-20261202-001');
  });

  it('la dirección lleva solo los dígitos y el texto escrito para una dirección', () => {
    expect(whatsappLink('+523120000000', 'Hola & adiós\n¿sí?')).toBe(
      'https://wa.me/523120000000?text=Hola%20%26%20adi%C3%B3s%0A%C2%BFs%C3%AD%3F',
    );
  });
});
