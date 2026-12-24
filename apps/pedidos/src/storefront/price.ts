/**
 * Qué precio se muestra en la tarjeta de un producto. El precio lo calcula el servidor (`from_price_cents`,
 * ADR-0029 §5); aquí solo se decide **cómo decirlo**.
 *
 * @packageDocumentation
 */

import type { PublicProduct } from './api';

/**
 * El precio de la tarjeta:
 * - `sold-out`: «Agotado por hoy» (CU-011); no se puede pedir.
 * - `exact`: un solo precio posible (una presentación y sin preguntas): «$45.00».
 * - `from`: el precio cambia según lo que se elija: «Desde $150.00».
 * - `unknown`: el servidor no lo pudo calcular (demasiadas combinaciones): se dice que depende de lo que se elija.
 *
 * Concepto — unión discriminada: cada caso trae `kind` con un texto fijo y solo los campos que le tocan; al revisar
 * `kind`, TypeScript sabe si hay `cents`.
 */
export type PriceLabel =
  | { readonly kind: 'sold-out' }
  | { readonly kind: 'exact'; readonly cents: number }
  | { readonly kind: 'from'; readonly cents: number }
  | { readonly kind: 'unknown' };

/**
 * Decide el precio de la tarjeta de un producto.
 *
 * Por qué «exacto» solo sin preguntas: con una presentación y sin grupos de opciones, el producto tiene un solo precio
 * y «Desde» confundiría («¿desde $45, y luego cuánto?»). Con presentaciones o preguntas, alguna puede cambiar el precio
 * (el litro, el marisco «Mixto»), así que se dice «Desde», aunque en algún producto todas cuesten lo mismo.
 */
export function priceLabel(product: PublicProduct): PriceLabel {
  if (product.sold_out) return { kind: 'sold-out' };
  if (product.from_price_cents === null) return { kind: 'unknown' };
  const fixed = product.variants.length === 1 && product.option_groups.length === 0;
  return { kind: fixed ? 'exact' : 'from', cents: product.from_price_cents };
}
