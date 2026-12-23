// Pruebas del cliente con un fetch falso: no hace falta el servidor. Lo que se prueba es lo que agrega Umami encima de
// openapi-fetch (la llave de idempotencia, el token, las cookies y leer un Problem); que las rutas, los cuerpos y los
// encabezados obligatorios cuadren con el contrato lo revisa el compilador.

import { describe, expect, it } from 'vitest';

import { createUmamiClient, isProblem, newId, withIdempotencyKey } from './index';

/** Un fetch falso: guarda cada petición y responde lo que se le diga. */
function fakeFetch(status: number, body: unknown, contentType = 'application/json') {
  const requests: Request[] = [];
  const fn = (request: Request) => {
    requests.push(request);
    return Promise.resolve(
      new Response(JSON.stringify(body), { status, headers: { 'Content-Type': contentType } }),
    );
  };
  return { fn, requests };
}

/** Un UUIDv7: la versión es el 13.º carácter («7») y la variante, 8, 9, a o b. */
const UUIDV7 = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

describe('createUmamiClient', () => {
  it('manda la Idempotency-Key de cada escritura: nueva en cada acción, la misma al reintentar', async () => {
    const f = fakeFetch(201, { menu_version: 1, category: {} });
    const api = createUmamiClient({ baseUrl: 'https://api.ejemplo.mx', fetch: f.fn });
    const key = newId();
    await api.POST('/v1/menu/categories', {
      params: { header: withIdempotencyKey(key) },
      body: { name: 'Postres' },
    });
    await api.POST('/v1/menu/categories', {
      params: { header: withIdempotencyKey(key) },
      body: { name: 'Postres' },
    });
    await api.POST('/v1/menu/categories', {
      params: { header: withIdempotencyKey() },
      body: { name: 'Bebidas' },
    });
    const [first, retry, other] = f.requests;
    expect(first?.headers.get('Idempotency-Key')).toBe(key);
    expect(retry?.headers.get('Idempotency-Key')).toBe(key);
    expect(other?.headers.get('Idempotency-Key')).toMatch(UUIDV7);
    expect(other?.headers.get('Idempotency-Key')).not.toBe(key);
  });

  it('manda el token Bearer sin cookies (Expo) o las cookies del mismo origen (web), nunca las dos', async () => {
    const f = fakeFetch(200, {});
    await createUmamiClient({
      baseUrl: 'https://api.ejemplo.mx',
      bearerToken: 'ums_abc',
      fetch: f.fn,
    }).GET('/v1/auth/session');
    await createUmamiClient({ baseUrl: 'https://api.ejemplo.mx', fetch: f.fn }).GET(
      '/v1/auth/session',
    );
    expect(f.requests[0]?.headers.get('Authorization')).toBe('Bearer ums_abc');
    expect(f.requests[0]?.credentials).toBe('omit');
    expect(f.requests[1]?.headers.has('Authorization')).toBe(false);
    expect(f.requests[1]?.credentials).toBe('same-origin');
  });

  it('devuelve el Problem de un error, con su código', async () => {
    const problem = {
      type: '/problems/edit-conflict',
      title: 'Alguien guardó antes',
      status: 412,
      code: 'EDIT_CONFLICT',
    };
    const f = fakeFetch(412, problem, 'application/problem+json');
    const api = createUmamiClient({ baseUrl: 'https://api.ejemplo.mx', fetch: f.fn });
    const { data, error } = await api.GET('/v1/menu');
    expect(data).toBeUndefined();
    expect(isProblem(error)).toBe(true);
    if (isProblem(error)) {
      expect(error.code).toBe('EDIT_CONFLICT');
    }
  });
});

describe('isProblem y newId', () => {
  it.each([
    [null, false],
    ['texto', false],
    [{ code: 'X' }, false],
    [{ code: 'NOT_FOUND', status: 404 }, true],
  ])('isProblem(%j) = %s', (value, expected) => {
    expect(isProblem(value)).toBe(expected);
  });

  it('newId da UUIDv7 distintos y en orden de creación', () => {
    const a = newId();
    const b = newId();
    expect(a).toMatch(UUIDV7);
    expect(a).not.toBe(b);
    expect(a < b).toBe(true);
  });
});
