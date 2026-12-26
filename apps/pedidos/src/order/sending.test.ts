// Cuánto dura un envío sin respuesta (ADR-0031): 3 horas o hasta la hora elegida, sin fiarse del reloj del celular.

import { describe, expect, it } from 'vitest';

import type { OrderDraft } from './checkout';
import {
  EXPIRED_MS,
  PENDING_MS,
  createSendingStore,
  expire,
  expiryOf,
  newPending,
  sendingStorageKey,
  sweepStorage,
} from './sending';

describe('expiryOf', () => {
  const serverNow = '2026-12-24T18:00:00Z';
  const device = 1_000_000; // Un celular con la hora totalmente mal.

  it('son 3 horas, o lo que falte para la hora elegida si es menos', () => {
    expect(expiryOf(null, serverNow, device)).toBe(device + PENDING_MS);
    expect(expiryOf('2026-12-26T18:00:00Z', serverNow, device)).toBe(device + PENDING_MS);
    expect(expiryOf('2026-12-24T18:30:00Z', serverNow, device)).toBe(device + 30 * 60_000);
    expect(expiryOf('2026-12-24T17:00:00Z', serverNow, device)).toBe(device);
  });
});

describe('expire', () => {
  it('al caducar conserva el enlace y los platillos, sin datos del cliente, y a los 6 días lo olvida', () => {
    const input = {
      scheduled_for: null,
      customer: { name: 'Cliente de prueba', phone: '3120000000' },
      expected_items_total_cents: 7000,
    } as OrderDraft;
    const lines = [{ id: 'linea-1', quantity: 2 }];
    const pending = newPending(
      { branchId: 'b', input, lines, when: 'Lo antes posible', rememberAddress: false },
      '2026-12-24T18:00:00Z',
    );
    const before = { pending, expired: null, received: null };
    expect(expire(before, pending.expiresAt - 1)).toBe(before);
    const after = expire(before, pending.expiresAt);
    expect(after).toEqual({
      pending: null,
      received: null,
      expired: {
        when: 'Lo antes posible',
        totalCents: 7000,
        trackingToken: pending.input.tracking_token,
        lines,
        expiresAt: pending.expiresAt + EXPIRED_MS,
      },
    });
    expect(expire(after, pending.expiresAt + EXPIRED_MS).expired).toBeNull();
  });
});

describe('sweepStorage', () => {
  it('borra lo que no se entiende y no toca lo que no es un envío', () => {
    localStorage.setItem(sendingStorageKey('vieja'), '{"version":1,"pending":{"phone":"312"}}');
    localStorage.setItem('umami.pedido.vieja', 'x');
    localStorage.setItem('otra.app', 'y');
    sweepStorage(localStorage, 0);
    expect(Object.keys(localStorage).sort()).toEqual(['otra.app', 'umami.pedido.vieja']);
    expect(createSendingStore(localStorage).get('vieja').pending).toBeNull();
  });
});
