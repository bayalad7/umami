/**
 * El cliente de la API de Umami: `openapi-fetch` tipado con los tipos que genera `openapi-typescript` desde
 * `contracts/openapi.yaml` (ADR-0024). Las apps solo hablan con la API por aquí (CLAUDE.md: «Nada de `fetch` suelto»).
 *
 * @packageDocumentation
 */

// `import createClient` trae lo que el módulo exporta «por omisión» (export default); `type Middleware` es solo un
// tipo, por eso va con `type` (verbatimModuleSyntax).
import createClient, { type Client } from 'openapi-fetch';
import { v7 as uuidv7 } from 'uuid';

import type { components, paths } from './schema';

/** Los esquemas del contrato por nombre: `Schemas['PublicMenu']`, `Schemas['Problem']`… */
export type Schemas = components['schemas'];

/** Un error de la API en Problem Details (RFC 9457), con el `code` estable con el que deciden las apps. */
export type Problem = Schemas['Problem'];

/** Los códigos de error del contrato (`ErrorCode`): las apps deciden por el código, no por el texto. */
export type ErrorCode = Schemas['ErrorCode'];

/**
 * El cliente tipado de la API: `client.GET('/v1/menu')`, `client.POST('/v1/menu/categories', { params, body })`…
 * TypeScript revisa la ruta, sus parámetros, el cuerpo y la respuesta contra el contrato.
 */
export type UmamiClient = Client<paths>;

/** Cómo se crea el cliente. */
export interface UmamiClientOptions {
  /**
   * Dónde está la API: `https://api.ejemplo.mx`, o `""` en el navegador si la API se sirve desde el mismo origen (web y
   * escritorio): entonces las rutas quedan relativas (`/v1/menu`). Fuera del navegador (Node, Expo) va la dirección
   * completa: ahí una petición no tiene «origen» al que pegar la ruta.
   */
  readonly baseUrl: string;
  /**
   * La sesión por `Authorization: Bearer ums_…` (Expo, ADR-0026). En web y escritorio se deja vacío: la sesión viaja en la
   * cookie `__Host-umami_session` (ver `credentials`).
   */
  readonly bearerToken?: string;
  /**
   * Si se mandan las cookies. De fábrica: `same-origin` (la sesión va en la cookie) o, si hay `bearerToken`, `omit`: el
   * servidor rechaza una petición con las dos credenciales (`400 MULTIPLE_CREDENTIALS`, ADR-0026 §7).
   */
  readonly credentials?: RequestCredentials;
  /**
   * El `fetch` que se usa; las pruebas pasan uno falso. Por omisión, el del navegador o de Node. Recibe la petición ya
   * armada (un `Request`), que es como lo llama openapi-fetch.
   */
  readonly fetch?: (request: Request) => Promise<Response>;
}

/**
 * Genera un id nuevo: un UUIDv7 en minúsculas (ADR-0013). Lo usan las llaves de idempotencia y el editor del menú,
 * que pone el id de cada pieza nueva (una regla puede apuntar a una opción nueva en el mismo documento).
 *
 * Por qué una librería (`uuid`, P-011): los navegadores solo traen `crypto.randomUUID()`, que da la versión 4 (al azar,
 * sin orden). La 7 empieza con la hora, así que los ids se ordenan por creación, como los del servidor.
 */
export function newId(): string {
  return uuidv7();
}

/**
 * Los encabezados de una escritura con su `Idempotency-Key` (ADR-0013): un UUIDv7 nuevo, o la llave de un intento
 * anterior para **reintentar** la misma acción (después de que se cortó la red, el servidor devuelve la respuesta
 * guardada en vez de repetir la acción).
 *
 * Por qué a mano y no sola: el contrato declara la llave como obligatoria en cada escritura, así que los tipos generados
 * ya exigen que venga. La pantalla guarda la llave mientras la acción no termina y la vuelve a mandar si reintenta; una
 * llave nueva escondida en el cliente haría que el reintento repitiera la acción.
 *
 * @example
 * const key = newId();
 * await api.POST('/v1/menu/categories', { params: { header: withIdempotencyKey(key) }, body: { name: 'Postres' } });
 */
export function withIdempotencyKey(key: string = newId()): { 'Idempotency-Key': string } {
  return { 'Idempotency-Key': key };
}

/**
 * Crea el cliente de la API.
 *
 * Cómo funciona: `openapi-fetch` arma cada petición con la ruta y los tipos de `paths`, y TypeScript revisa que lleve
 * lo que el contrato pide (sus parámetros, su cuerpo y, en las escrituras, `Idempotency-Key`).
 *
 * @example
 * const api = createUmamiClient({ baseUrl: '' });
 * const { data, error } = await api.GET('/v1/branches/{branch_id}/menu', { params: { path: { branch_id } } });
 */
export function createUmamiClient(options: UmamiClientOptions): UmamiClient {
  const headers: Record<string, string> = {};
  if (options.bearerToken) {
    headers.Authorization = `Bearer ${options.bearerToken}`;
  }
  // `??` usa lo de la derecha solo si lo de la izquierda es `undefined` o `null`.
  return createClient<paths>({
    baseUrl: options.baseUrl,
    credentials: options.credentials ?? (options.bearerToken ? 'omit' : 'same-origin'),
    headers,
    // Se pasa una función (y no `fetch` directo) para que se use el fetch del momento.
    fetch: options.fetch ?? ((request: Request) => globalThis.fetch(request)),
  });
}

/**
 * Dice si un error que respondió la API es un Problem Details del contrato (tiene `code` y `status`). Sirve para leer
 * el `error` que devuelve el cliente sin suponer su forma:
 *
 * @example
 * const { error } = await api.PUT('/v1/menu/products/{product_id}', …);
 * if (isProblem(error) && error.code === 'EDIT_CONFLICT') { … }
 */
export function isProblem(value: unknown): value is Problem {
  // `typeof x === 'object'` también es verdadero para null: por eso se revisa aparte.
  return (
    typeof value === 'object' &&
    value !== null &&
    typeof (value as { code?: unknown }).code === 'string' &&
    typeof (value as { status?: unknown }).status === 'number'
  );
}
