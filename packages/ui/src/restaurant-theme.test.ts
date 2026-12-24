// Pruebas del color del restaurante (situación 8 de ux/referentes.md, sesión 1.4.1).

import { describe, expect, it } from 'vitest';

import {
  MIN_TEXT_CONTRAST,
  MIN_UI_CONTRAST,
  contrastRatio,
  restaurantTheme,
} from './restaurant-theme';
import { colors } from './tokens';

describe('contrastRatio', () => {
  it('da 21 entre negro y blanco, 1 entre dos iguales y no depende del orden', () => {
    expect(contrastRatio('#000000', '#ffffff')).toBeCloseTo(21, 5);
    expect(contrastRatio('#ffffff', '#000000')).toBeCloseTo(21, 5);
    expect(contrastRatio('#0e7490', '#0E7490')).toBeCloseTo(1, 5);
  });

  it('coincide con la tinta de Umami sobre el lienzo claro (14:1 o más, como dice tokens.mjs)', () => {
    expect(contrastRatio(colors.light.ink, colors.light['surface-canvas'])).toBeGreaterThan(14);
  });
});

describe('restaurantTheme', () => {
  // Prueba de tabla con colores de marca comunes: cuáles se leen y con qué texto encima.
  // `$why` en el título: cada fila dice por qué (Vitest lo toma del objeto de la fila).
  it.each([
    {
      color: '#0e7490',
      mode: 'solid',
      onBrand: colors.light['on-accent'],
      why: 'azul petróleo: blanco encima a 5.4:1',
    },
    {
      color: '#be123c',
      mode: 'solid',
      onBrand: colors.light['on-accent'],
      why: 'rojo: blanco encima a 6.3:1',
    },
    {
      color: '#000000',
      mode: 'solid',
      onBrand: colors.light['on-accent'],
      why: 'negro: blanco encima a 21:1',
    },
    {
      color: '#facc15',
      mode: 'decorative',
      onBrand: null,
      why: 'amarillo: la tinta se lee, pero no se distingue del lienzo (1.4:1)',
    },
    { color: '#f97316', mode: 'decorative', onBrand: null, why: 'naranja: 2.5:1 contra el lienzo' },
    {
      color: '#16a34a',
      mode: 'decorative',
      onBrand: null,
      why: 'verde: 3.3:1 con blanco y 2.98:1 contra el lienzo',
    },
    { color: '#ffffff', mode: 'decorative', onBrand: null, why: 'blanco: se pierde en el lienzo' },
  ] as const)('$color es $mode ($why)', ({ color, mode, onBrand }) => {
    const theme = restaurantTheme(color);
    expect(theme.mode).toBe(mode);
    if (mode === 'solid') {
      expect(theme.style).toEqual({
        '--color-brand': color,
        '--color-on-brand': onBrand,
        '--color-brand-stripe': color,
      });
    } else {
      // De adorno: el encabezado y los botones conservan la tinta (no se toca --color-brand).
      expect(theme.style).toEqual({ '--color-brand-stripe': color });
    }
  });

  it('cuando es sólido, cumple las dos reglas: texto a 4.5:1 y 3:1 contra el lienzo', () => {
    for (const color of ['#0e7490', '#be123c', '#1d4ed8', '#7c3aed', '#b45309']) {
      const style = restaurantTheme(color).style as Record<string, string>;
      if (restaurantTheme(color).mode !== 'solid') continue;
      const brand = style['--color-brand'] ?? '';
      expect(contrastRatio(brand, style['--color-on-brand'] ?? '')).toBeGreaterThanOrEqual(
        MIN_TEXT_CONTRAST,
      );
      expect(contrastRatio(brand, colors.light['surface-canvas'])).toBeGreaterThanOrEqual(
        MIN_UI_CONTRAST,
      );
    }
  });

  it('guarda el color en minúsculas, como lo guarda el servidor', () => {
    expect(restaurantTheme('#0E7490').style).toHaveProperty('--color-brand', '#0e7490');
  });

  it.each([null, undefined, '', 'azul', '#abc', '#0e749', 'rgb(0,0,0)'])(
    'sin color o con uno que no es #rrggbb (%s) no cambia nada',
    (color) => {
      expect(restaurantTheme(color)).toEqual({ mode: 'none', style: {} });
    },
  );
});
