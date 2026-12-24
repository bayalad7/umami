// Qué precio dice la tarjeta de cada producto, con las páginas reales de la taquería y de El Machín.

import { describe, expect, it } from 'vitest';

import { elMachin, productNamed, taqueria, withChanges } from '../test/fixtures';
import { priceLabel } from './price';

describe('priceLabel', () => {
  // Prueba de tabla con los dos catálogos: [página, producto, lo que dice la tarjeta].
  it.each([
    ['taquería', taqueria, 'Taco', { kind: 'from', cents: 2500 }], // 3 preguntas (tortilla, guiso…)
    ['taquería', taqueria, 'Torta', { kind: 'from', cents: 6500 }], // 2 presentaciones
    ['taquería', taqueria, 'Refresco', { kind: 'exact', cents: 3500 }], // una presentación, sin preguntas
    ['taquería', taqueria, 'Combo taquero', { kind: 'from', cents: 12000 }],
    ['El Machín', elMachin, 'Ceviche', { kind: 'from', cents: 15000 }], // medio litro con pescado
    ['El Machín', elMachin, 'Coca Cola', { kind: 'exact', cents: 4500 }],
    ['El Machín', elMachin, 'Plato desechable', { kind: 'exact', cents: 250 }],
    ['El Machín', elMachin, 'Tostiaguachile', { kind: 'sold-out' }], // agotada en la respuesta guardada
  ] as const)('%s: «%s» → %o', (_business, page, name, expected) => {
    expect(priceLabel(productNamed(page, name))).toEqual(expected);
  });

  it('sin precio desde y sin estar agotado (demasiadas combinaciones), dice que depende de lo que se elija', () => {
    const page = withChanges(taqueria, (copy) => {
      productNamed(copy, 'Taco').from_price_cents = null;
    });
    expect(priceLabel(productNamed(page, 'Taco'))).toEqual({ kind: 'unknown' });
  });
});
