/**
 * Las páginas de pedidos de las pruebas: respuestas **reales** del servidor que guardan las pruebas de Go en
 * `contracts/fixtures/responses/` y que el contrato revisa (`pnpm --filter @umami/contracts test`). Así la web de pedidos
 * se prueba con lo que de verdad responde la API, con los dos catálogos de ejemplo:
 *
 * - `taqueria`: la taquería de `contracts/examples/pricing/taqueria` en su sucursal Centro, con un color que se lee
 *   (`#0e7490`) y otra sucursal con página (Norte). La guarda `TestStorefrontOverHTTP`.
 * - `elMachin`: el menú de El Machín (16 productos en 9 secciones), con un amarillo de poco contraste (`#facc15`) y la
 *   tostiaguachile agotada. La guarda `TestStorefrontPageWithTheElMachinMenu`.
 *
 * El pedido de `savedTracking` también es una respuesta real.
 *
 * @packageDocumentation
 */

import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

import type { Storefront } from '../storefront/api';
import type { Tracking } from '../tracking/api';

/**
 * Lee el cuerpo de una respuesta guardada. `import.meta.dirname` es la carpeta de este archivo en el disco (con jsdom,
 * `import.meta.url` no es una dirección `file:` y no sirve para leer archivos).
 */
function fixture(name: string): unknown {
  const path = resolve(
    import.meta.dirname,
    `../../../../contracts/fixtures/responses/${name}.json`,
  );
  // El archivo trae método, ruta, código y cuerpo; aquí solo importa el cuerpo.
  return (JSON.parse(readFileSync(path, 'utf8')) as { body: unknown }).body;
}

/** La página de la taquería (sucursal Centro, dirección `tacos-del-centro`). */
export const taqueria: Storefront = fixture('get-storefront-page-200') as Storefront;

/** La página de El Machín (sucursal Matriz, dirección `mariscos-ficticios`). */
export const elMachin: Storefront = fixture('get-storefront-page-el-machin-200') as Storefront;

/** Un pedido por su enlace: a domicilio, por transferencia y con el envío por confirmar (`TestTracking…` en httpapi). */
export const savedTracking: Tracking = fixture('get-tracking-200') as Tracking;

/** Otro ya en camino, pagado con transferencia y con su hora estimada (`TestEveryOrderActionOverHTTP`). */
export const savedOnTheWay: Tracking = fixture('get-tracking-on-the-way-200') as Tracking;

/** Uno para recoger que el restaurante rechazó, con su motivo (`TestEveryOrderActionOverHTTP`). */
export const savedRejected: Tracking = fixture('get-tracking-rejected-200') as Tracking;

/**
 * La página inventada que trae todo lo que las respuestas guardadas no: logo, domicilio, teléfono, fotos, descripciones,
 * los cuatro tipos de precio, una sección vacía, tinta sobre el color (`#2f9e44`) y texto con comillas y etiquetas.
 * Vive en `contracts/fixtures/pages/storefront-completa.json`; la usa la comparación con la primera vista de Go.
 */
export const completa: Storefront = JSON.parse(
  readFileSync(
    resolve(import.meta.dirname, '../../../../contracts/fixtures/pages/storefront-completa.json'),
    'utf8',
  ),
) as Storefront;

/**
 * La primera vista que escribe Go para una página (`contracts/fixtures/pages/<name>.html`, la guarda
 * `TestFirstViewMatchesTheSavedPages` con `-update`).
 */
export function firstView(name: 'taqueria' | 'el-machin' | 'completa'): string {
  return readFileSync(
    resolve(import.meta.dirname, `../../../../contracts/fixtures/pages/${name}.html`),
    'utf8',
  );
}

/**
 * Una copia de una página con cambios, para probar lo que las respuestas guardadas no traen (logo, foto, teléfono).
 * `structuredClone` copia todo el objeto, así una prueba no cambia la página de las demás.
 */
export function withChanges(page: Storefront, change: (copy: Storefront) => void): Storefront {
  const copy = structuredClone(page);
  change(copy);
  return copy;
}

/** Busca un producto por nombre en una página (falla la prueba si no existe). */
export function productNamed(page: Storefront, name: string) {
  for (const category of page.menu.categories) {
    const product = category.products.find((p) => p.name === name);
    if (product !== undefined) return product;
  }
  throw new Error(`La página no tiene el producto «${name}»`);
}
