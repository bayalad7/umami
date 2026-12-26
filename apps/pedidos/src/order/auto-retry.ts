/**
 * Repetir solo un envío sin respuesta mientras la página está abierta (CU-034, ADR-0033).
 *
 * Cómo funciona: se intenta otra vez al volver la señal, al volver a la página y, si nada de eso pasa, con esperas que
 * crecen ({@link WAITS_MS}). Siempre es el mismo envío, con la misma llave y el mismo enlace: si ya había llegado, el
 * servidor devuelve esa orden.
 *
 * Por qué solo con la página abierta: repetirlo en segundo plano pediría un «service worker», y el cliente se enteraría de
 * un pedido creado mientras hacía otra cosa.
 *
 * @packageDocumentation
 */

import type { UmamiClient } from '@umami/api-client';
import { useEffect, useRef, useState } from 'react';

import type { Sending } from './order';
import type { SendResult } from './sending';

/** Cuánto se espera antes de cada intento. Después del último, siempre ese tiempo. */
export const WAITS_MS = [5_000, 15_000, 30_000, 60_000, 120_000] as const;

/** La espera antes del intento número `attempt` (el primero es 0). */
function waitFor(attempt: number): number {
  return WAITS_MS[Math.min(attempt, WAITS_MS.length - 1)] ?? 0;
}

/**
 * Repite solo el envío pendiente y avisa cómo terminó cada intento (`onResult`). Regresa si todavía se está intentando solo:
 * `false` cuando ya pasó su tiempo (`automaticUntil`) y hace falta que el cliente toque «Reintentar envío».
 */
export function useAutoRetry(
  api: UmamiClient,
  sending: Pick<Sending, 'pending' | 'sendingFrom' | 'retry'>,
  onResult: (result: SendResult | null) => void,
): boolean {
  const { pending, sendingFrom } = sending;
  const key = pending?.key;
  const automaticUntil = pending?.automaticUntil ?? 0;
  const isSending = sendingFrom !== null;
  // Cuántas veces se ha repetido solo este envío, y el envío que ya no se repite solo.
  const [attempts, setAttempts] = useState<{ readonly key: string; readonly count: number }>();
  const [stopped, setStopped] = useState<string>();
  const attempt = attempts?.key === key ? (attempts?.count ?? 0) : 0;

  // Lo que cambia en cada pintada va en una caja: el efecto de abajo no tiene que empezar de nuevo por eso.
  const run = useRef<() => Promise<void>>(() => Promise.resolve());
  useEffect(() => {
    run.current = async () => {
      onResult(await sending.retry(api, 'auto'));
    };
  });

  // Deja de intentarlo al pasar su tiempo.
  useEffect(() => {
    if (key === undefined) return;
    const timer = setTimeout(
      () => {
        setStopped(key);
      },
      Math.max(0, automaticUntil - Date.now()),
    );
    return () => {
      clearTimeout(timer);
    };
  }, [key, automaticUntil]);

  const isAutomatic = key !== undefined && stopped !== key;
  useEffect(() => {
    if (!isAutomatic || isSending) return;
    // La señal y la pantalla pueden volver en el mismo instante: basta un intento.
    let started = false;
    const tryNow = () => {
      if (started || document.visibilityState === 'hidden' || Date.now() >= automaticUntil) return;
      started = true;
      setAttempts({ key, count: attempt + 1 });
      void run.current();
    };
    const timer = setTimeout(tryNow, waitFor(attempt));
    // `online`: el navegador recuperó la red. `visibilitychange`: el cliente volvió a esta pestaña o desbloqueó el celular.
    window.addEventListener('online', tryNow);
    document.addEventListener('visibilitychange', tryNow);
    return () => {
      clearTimeout(timer);
      window.removeEventListener('online', tryNow);
      document.removeEventListener('visibilitychange', tryNow);
    };
  }, [key, isAutomatic, isSending, attempt, automaticUntil]);

  return isAutomatic;
}
