/**
 * `useWrite`: una escritura del menú que repite su `Idempotency-Key` cuando se reintenta lo mismo (ADR-0013).
 *
 * @packageDocumentation
 */

import { isProblem, newId } from '@umami/api-client';
import { useMutation } from '@tanstack/react-query';
import { useRef } from 'react';

import { ApiError } from '../messages';

/**
 * Una escritura: qué es (`id`, que cambia si cambia lo que se manda) y cómo se hace con su llave (`run`).
 *
 * Concepto — genérico `<T>`: lo que regresa `run` (la respuesta de la API) es lo que recibe `onSuccess`.
 */
export interface Write<T> {
  /** Lo que se escribe, como texto: «crear sección Postres», «archivar estación <id>». Mismo id = misma escritura. */
  readonly id: string;
  readonly run: (key: string) => Promise<T>;
}

/**
 * Si un error es una respuesta definitiva de la API: un `4xx` que no sea «la primera sigue en curso». Con una respuesta
 * así, la llave ya quedó guardada con ella en el servidor y repetirla devolvería la misma respuesta para siempre (por
 * ejemplo, «la sección tiene productos» aunque ya se hayan movido). Sin respuesta (la red se cortó), con un `5xx` o con
 * `409 IDEMPOTENCY_IN_PROGRESS`, el servidor no guardó nada definitivo: conviene repetir la llave.
 */
export function isFinalAnswer(error: unknown): boolean {
  if (!(error instanceof ApiError) || !isProblem(error.problem)) return false;
  return error.problem.status < 500 && error.problem.code !== 'IDEMPOTENCY_IN_PROGRESS';
}

/**
 * Una mutación de TanStack Query para escrituras con llave de idempotencia.
 *
 * Cómo funciona: guarda la última escritura que no terminó en una respuesta definitiva ({@link isFinalAnswer}). Si la
 * siguiente es la misma (mismo `id`), usa la misma llave: si la primera sí llegó y solo se perdió la respuesta, el
 * servidor responde lo que ya hizo en lugar de hacerlo dos veces (crear dos secciones, restaurar dos veces). Si es otra
 * escritura, o si la anterior terminó, lleva una llave nueva.
 *
 * @param onSettled Lo que se hace al terminar, bien o mal (volver a pedir lo que cambió).
 */
export function useWrite<T = unknown>(onSettled: () => Promise<unknown>) {
  // Concepto — `useRef`: una caja que conserva su valor entre renders sin volver a pintar la pantalla.
  const pending = useRef<{ readonly id: string; readonly key: string } | null>(null);
  return useMutation({
    mutationFn: (write: Write<T>) => {
      if (pending.current?.id !== write.id) pending.current = { id: write.id, key: newId() };
      return write.run(pending.current.key);
    },
    onSuccess: () => {
      pending.current = null;
    },
    onError: (error) => {
      if (isFinalAnswer(error)) pending.current = null;
    },
    onSettled,
  });
}
