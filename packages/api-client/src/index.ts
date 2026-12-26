/**
 * `@umami/api-client`: el cliente de la API de Umami y los tipos del contrato (ADR-0005, ADR-0024).
 *
 * - `createUmamiClient` y `UmamiClient`: el cliente tipado (openapi-fetch).
 * - `Schemas`, `Problem`, `ErrorCode`: los tipos del contrato por nombre.
 * - `paths`, `components`, `operations`: los tipos generados tal cual (src/schema.ts).
 * - `openRealtime`: la conexión de tiempo real, que se recupera sola (ADR-0034), con los eventos de src/events.ts.
 * - `newId` y `withIdempotencyKey`: un UUIDv7 nuevo y los encabezados de una escritura (ADR-0013).
 *
 * @packageDocumentation
 */

export { createUmamiClient, isProblem, newId, withIdempotencyKey } from './client';
export type { ErrorCode, Problem, Schemas, UmamiClient, UmamiClientOptions } from './client';
export type { components, operations, paths } from './schema';
export { RECONNECT_WAITS_MS, openRealtime, realtimeUrl } from './realtime';
export type {
  RealtimeConnection,
  RealtimeEvent,
  RealtimeOptions,
  RealtimeState,
  RejectedChannel,
  SessionEndReason,
  StaffEvent,
  TrackingEvent,
  WebSocketLike,
} from './realtime';
