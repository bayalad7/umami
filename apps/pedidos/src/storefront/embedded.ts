/**
 * Los datos de la página que la API escribe dentro del HTML (ADR-0029 §4, tramo C de la 1.4.1).
 *
 * Cómo funciona: en producción, la API sirve el `index.html` de esta app con la respuesta de
 * `GET /v1/storefronts/{slug}` dentro de `<script id="umami-storefront" type="application/json">`. Si está y es de la
 * misma dirección, la página la usa y no espera otra petición. Si no está (en desarrollo, con Vite) o es de otra
 * dirección, se pide a la API como siempre.
 *
 * Por qué `type="application/json"`: el navegador no ejecuta ese `<script>`, solo guarda su texto; aquí se lee con
 * `JSON.parse`.
 *
 * @packageDocumentation
 */

import type { Storefront } from './api';

/** El `id` del `<script>` con los datos. La API (Go) usa el mismo nombre. */
export const EMBEDDED_STOREFRONT_ID = 'umami-storefront';

/**
 * Lee los datos de la página que vienen en el HTML, si son de `slug`. Regresa `undefined` si no hay, si no se pueden
 * leer o si son de otra dirección (por ejemplo, el cliente pasó a otra sucursal con un enlace de la página).
 *
 * Solo revisa la dirección, no todo el contenido: los escribe la misma API que respondería la petición.
 */
export function readEmbeddedStorefront(doc: Document, slug: string): Storefront | undefined {
  const text = doc.getElementById(EMBEDDED_STOREFRONT_ID)?.textContent;
  if (text == null || text.trim() === '') return undefined;
  try {
    // `JSON.parse` regresa `any`: se trata como `unknown` y se revisa lo mínimo antes de usarlo.
    const data: unknown = JSON.parse(text);
    if (
      typeof data === 'object' &&
      data !== null &&
      (data as { slug?: unknown }).slug === slug.toLowerCase()
    ) {
      return data as Storefront;
    }
  } catch {
    // Un HTML dañado no rompe la página: se pide a la API.
  }
  return undefined;
}
