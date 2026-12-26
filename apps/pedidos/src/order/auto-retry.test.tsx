// El reintento automático (CU-034, ADR-0033): cuándo se repite solo un envío y cuándo deja de hacerlo.

import { act, renderHook } from '@testing-library/react';
import { createUmamiClient } from '@umami/api-client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { WAITS_MS, useAutoRetry } from './auto-retry';
import type { OrderDraft } from './checkout';
import { AUTOMATIC_ASAP_MS, PENDING_MS, newPending, type PendingOrder } from './sending';

const serverNow = '2026-12-24T16:00:00Z';
const api = createUmamiClient({ baseUrl: 'https://umami.test' });

/** Un envío sin respuesta; `scheduledFor` es la hora elegida (`null`: lo antes posible). */
function pendingFor(scheduledFor: string | null): PendingOrder {
  const input = {
    scheduled_for: scheduledFor,
    expected_items_total_cents: 7000,
  } as OrderDraft;
  return newPending(
    { branchId: 'sucursal', input, lines: [], when: '', rememberAddress: false },
    serverNow,
  );
}

/** Corre el hook con un envío; `retry` siempre se queda sin respuesta. */
function start(pending: PendingOrder) {
  const retry = vi.fn(() => Promise.resolve({ kind: 'unknown' as const }));
  const onResult = vi.fn();
  const hook = renderHook(() => useAutoRetry(api, { pending, sendingFrom: null, retry }, onResult));
  return { ...hook, retry, onResult };
}

/** Deja pasar el tiempo, con lo que React tenga que hacer. */
const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

/** Esconde o enseña la pestaña, como al cambiar de app. */
function setVisibility(state: DocumentVisibilityState) {
  vi.spyOn(document, 'visibilityState', 'get').mockReturnValue(state);
  act(() => {
    document.dispatchEvent(new Event('visibilitychange'));
  });
}

beforeEach(() => {
  // Concepto — relojes falsos: la prueba decide cuánto tiempo pasa, sin esperarlo de verdad.
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('useAutoRetry', () => {
  it('repite con esperas que crecen y avisa cómo terminó cada intento', async () => {
    const { retry, onResult } = start(pendingFor(null));
    let expected = 0;
    for (const wait of [...WAITS_MS, WAITS_MS[4]]) {
      await pass(wait - 1);
      expect(retry).toHaveBeenCalledTimes(expected);
      await pass(1);
      expected += 1;
      expect(retry).toHaveBeenCalledTimes(expected);
    }
    expect(retry).toHaveBeenLastCalledWith(api, 'auto');
    expect(onResult).toHaveBeenCalledTimes(expected);
  });

  it('con la pantalla apagada espera; al volver, lo intenta de inmediato', async () => {
    const { retry } = start(pendingFor(null));
    setVisibility('hidden');
    await pass(60_000);
    expect(retry).not.toHaveBeenCalled();
    setVisibility('visible');
    expect(retry).toHaveBeenCalledTimes(1);
  });

  it('si la señal y la pantalla vuelven juntas, es un solo intento', () => {
    const { retry } = start(pendingFor(null));
    act(() => {
      window.dispatchEvent(new Event('online'));
      document.dispatchEvent(new Event('visibilitychange'));
    });
    expect(retry).toHaveBeenCalledTimes(1);
  });

  it('«lo antes posible» deja de repetirse a los 30 minutos', async () => {
    const { result, retry } = start(pendingFor(null));
    expect(result.current).toBe(true);
    await pass(AUTOMATIC_ASAP_MS);
    expect(result.current).toBe(false);
    const before = retry.mock.calls.length;
    act(() => {
      window.dispatchEvent(new Event('online'));
    });
    await pass(PENDING_MS);
    expect(retry).toHaveBeenCalledTimes(before);
  });

  it('con hora elegida sigue mientras el envío se pueda repetir', async () => {
    const { result } = start(pendingFor('2026-12-24T18:00:00Z')); // En 2 horas.
    await pass(AUTOMATIC_ASAP_MS + 60_000);
    expect(result.current).toBe(true);
    await pass(2 * 60 * 60_000);
    expect(result.current).toBe(false);
  });
});
