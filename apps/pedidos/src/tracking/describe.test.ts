// El pedido en palabras del cliente (CU-003), en las dos modalidades.

import { describe, expect, it } from 'vitest';

import { savedTracking } from '../test/fixtures';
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
  statusMessage,
  stepsOf,
  totalLabel,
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
    ['ya se entregó', { status: 'delivered' }, false],
    ['lo rechazaron', { status: 'rejected' }, false],
    ['se canceló', { status: 'cancelled' }, false],
  ])('%s', (_, change, expected) => {
    expect(refreshEvery(order(change))).toBe(expected);
  });
});

describe('qué se dice de cada estado', () => {
  const priced = { delivery_fee_cents: 6000 };
  const pickup = { service_mode: 'pickup' as const, delivery_fee_cents: 0 };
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
    });
    expect(statusMessage(tracking)).toBe(
      'Tu pedido espera tu transferencia de $710.00. En cuanto la veamos, lo preparamos.',
    );
    expect(statusMessage({ ...tracking, delivery_fee_cents: null })).not.toContain('$');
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

  it.each<[Partial<Tracking>, string]>([
    [{}, 'Total sin el envío'],
    [{ ...priced }, 'Total a transferir'],
    [{ ...priced, status: 'preparing' }, 'Total'],
    [{ status: 'cancelled' }, 'Total'],
    [{ ...priced, payment: { method: 'cash', timing: 'on_receipt' } }, 'Total a pagar al recibir'],
    [
      { ...pickup, status: 'preparing', payment: { method: 'cash', timing: 'on_receipt' } },
      'Total a pagar al recoger',
    ],
  ])('el total se llama según lo que falta pagar (%j)', (change, label) => {
    expect(totalLabel(order(change))).toBe(label);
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
