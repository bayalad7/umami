/**
 * Una API falsa para las pruebas de apps/web: un cliente de verdad (`createUmamiClient`) con un `fetch` que responde lo
 * que diga cada prueba, sin red ni servidor.
 *
 * @packageDocumentation
 */

import { createUmamiClient, type Schemas, type UmamiClient } from '@umami/api-client';

import type { BranchRole, Session } from '../access';

/** Lo que responde la API falsa a una petición: estado, cuerpo JSON y encabezados. */
export interface FakeResponse {
  readonly status: number;
  readonly body?: unknown;
  readonly headers?: Record<string, string>;
}

/** Una petición que recibió la API falsa (para revisar qué mandó la pantalla). */
export interface FakeCall {
  readonly method: string;
  readonly path: string;
  readonly body: unknown;
}

/**
 * La `Idempotency-Key` de cada petición. Va aparte de {@link FakeCall} para que las pruebas que comparan la petición
 * completa (`toContainEqual({ method, path, body })`) no tengan que repetirla.
 *
 * Concepto — `WeakMap`: un diccionario cuyas llaves son objetos; cuando la petición ya no se usa, su entrada se va sola.
 */
const idempotencyKeys = new WeakMap<FakeCall, string | null>();

/** La `Idempotency-Key` con la que llegó una petición, o `null` si no llevó (para ver que un reintento la repite). */
export function idempotencyKeyOf(call: FakeCall): string | null {
  return idempotencyKeys.get(call) ?? null;
}

/** Cómo responde la API falsa: una función que recibe «MÉTODO /ruta» y el cuerpo, y regresa la respuesta. */
export type FakeHandler = (route: string, body: unknown) => FakeResponse | undefined;

/**
 * Crea el cliente con la API falsa. Lo que el manejador no conoce responde como {@link fallback}.
 *
 * `baseUrl` es un dominio inventado (`.test`, reservado para pruebas): en Node, una petición necesita una dirección
 * completa.
 */
export function fakeApi(handler: FakeHandler): { api: UmamiClient; calls: FakeCall[] } {
  const calls: FakeCall[] = [];
  const api = createUmamiClient({
    baseUrl: 'https://umami.test',
    fetch: async (request) => {
      const path = new URL(request.url).pathname;
      const text = await request.text();
      const body: unknown = text === '' ? undefined : JSON.parse(text);
      const call: FakeCall = { method: request.method, path, body };
      idempotencyKeys.set(call, request.headers.get('Idempotency-Key'));
      calls.push(call);
      const route = `${request.method} ${path}`;
      const answer = handler(route, body) ?? fallback(route);
      return new Response(answer.body === undefined ? null : JSON.stringify(answer.body), {
        status: answer.status,
        headers: { 'Content-Type': 'application/json', ...answer.headers },
      });
    },
  });
  return { api, calls };
}

/**
 * Lo que responde la API falsa a lo que la prueba no maneja: este navegador no es un dispositivo emparejado (como
 * cualquier computadora) y todo lo demás no existe.
 */
function fallback(route: string): FakeResponse {
  if (route === 'GET /v1/device') {
    return { status: 401, body: problem(401, 'UNAUTHENTICATED') };
  }
  return { status: 404, body: problem(404, 'NOT_FOUND') };
}

/** Un Problem Details (RFC 9457) como los de la API. */
export function problem(status: number, code: Schemas['ErrorCode']): Schemas['Problem'] {
  return {
    type: 'about:blank',
    title: code,
    status,
    code,
    detail: code,
    instance: '/v1/test',
    request_id: 'req-test',
  };
}

/** Ids fijos de las pruebas. */
export const ids = {
  company: '019350a4-6000-7000-8000-000000000010',
  otherCompany: '019350a4-6000-7000-8000-000000000020',
  centro: '019350a4-6c1e-7b3a-9d2f-4e8a1c5b7f60',
  playa: '019350a4-6c1e-7b3a-9d2f-4e8a1c5b7f61',
  user: '019350a4-7a00-7000-8000-0000000000a1',
} as const;

/**
 * Una sesión de contraseña de ejemplo: una empresa y la sucursal Centro con los roles dados. `overrides` cambia lo que
 * haga falta (más sucursales, sin empresa…).
 */
export function sessionWith(roles: BranchRole[], overrides: Partial<Session> = {}): Session {
  return {
    kind: 'password',
    user: { id: ids.user, name: 'Ana Ficticia', email: 'ana@ejemplo.test' },
    company: { id: ids.company, name: 'Mariscos de ejemplo' },
    companies: [{ id: ids.company, name: 'Mariscos de ejemplo' }],
    branches: [{ id: ids.centro, name: 'Centro', roles, can_take_orders: false }],
    device_id: null,
    must_change_pin: false,
    idle_expires_at: '2026-12-23T20:40:00Z',
    expires_at: '2026-12-24T07:40:00Z',
    ...overrides,
  };
}
