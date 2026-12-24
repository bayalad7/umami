/**
 * Mensajes de error comunes a varias pantallas, en español de México y diciendo qué hacer (ux/voz.md).
 *
 * @packageDocumentation
 */

import { isProblem } from '@umami/api-client';

/**
 * «N minutos» a partir del encabezado `Retry-After` (segundos), redondeado hacia arriba: «1 minuto» aunque falten 20
 * segundos. Sin el encabezado, un minuto.
 */
export function waitText(retryAfter: string | null): string {
  const minutes = Math.max(1, Math.ceil(Number(retryAfter ?? '60') / 60));
  return `${String(minutes)} ${minutes === 1 ? 'minuto' : 'minutos'}`;
}

/** El primer mensaje de los datos inválidos de un `400 VALIDATION_FAILED` (la API ya lo escribe en español). */
export function firstFieldMessage(problem: unknown): string | undefined {
  return isProblem(problem) ? problem.errors?.[0]?.message : undefined;
}

/** El primer código de los datos inválidos de un `400 VALIDATION_FAILED` (`PIN_TOO_SIMPLE`…). */
export function firstFieldCode(problem: unknown): string | undefined {
  return isProblem(problem) ? problem.errors?.[0]?.code : undefined;
}

/**
 * Un error de una petición con lo que hace falta para el mensaje: el cuerpo (Problem Details) y el `Retry-After`.
 * Las pantallas lo lanzan dentro de `mutationFn` para leerlo después en `mutation.error`.
 */
export class ApiError extends Error {
  constructor(
    readonly problem: unknown,
    readonly retryAfter: string | null,
  ) {
    super(isProblem(problem) ? problem.code : 'La API no respondió');
    this.name = 'ApiError';
  }

  /** El código del problema, si lo hay (`INVALID_PIN`, `RATE_LIMITED`…). */
  get code(): string | undefined {
    return isProblem(this.problem) ? this.problem.code : undefined;
  }
}

/** El mensaje cuando la red o la API fallan sin un código que explique más. */
export const networkMessage =
  'No pudimos comunicarnos con Umami. Revisa la conexión e inténtalo otra vez.';
