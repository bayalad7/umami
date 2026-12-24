// Pruebas del color del restaurante (situación 8 de ux/referentes.md, sesión 1.4.1).

import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

import { describe, expect, it } from 'vitest';

import {
  MIN_TEXT_CONTRAST,
  MIN_UI_CONTRAST,
  contrastRatio,
  restaurantTheme,
} from './restaurant-theme';
import { colors } from './tokens';

/** Un caso compartido (ver contracts/examples/brand-color/README.md). */
interface BrandCase {
  readonly color: string | null;
  readonly mode: 'solid' | 'decorative' | 'none';
  readonly on_brand: string | null;
  readonly why: string;
}

/**
 * Los casos compartidos con Go. `readFileSync` + `JSON.parse` y no `import … from '….json'`: el archivo vive fuera del
 * paquete y así no entra en lo que compila tsc. `import.meta.dirname` es la carpeta de este archivo.
 */
const brandCases = JSON.parse(
  readFileSync(
    resolve(import.meta.dirname, '../../../contracts/examples/brand-color/cases.json'),
    'utf8',
  ),
) as {
  readonly rules: {
    readonly min_text_contrast: number;
    readonly min_ui_contrast: number;
    readonly text_candidates: readonly string[];
    readonly canvas: string;
  };
  readonly cases: readonly BrandCase[];
};

/** El valor de un token del tema claro por su nombre en los casos («color-on-accent» → «#FFFFFF»). */
function token(name: string): string {
  const key = name.replace(/^color-/, '');
  // `in`: ¿el objeto tiene esa llave? Después de comprobarlo, la llave sí es un nombre de token.
  if (!(key in colors.light)) throw new Error(`El caso nombra un token que no existe: ${name}`);
  return colors.light[key as keyof typeof colors.light];
}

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
  // Prueba de tabla con los casos compartidos con Go (contracts/examples/brand-color/cases.json): la API escribe la
  // página en HTML con la misma regla (storefront.ThemeFor) y lo que después pinta React tiene que verse igual.
  // `$why` en el título: cada caso dice por qué (Vitest lo toma del objeto del caso).
  it.each(brandCases.cases)('$color es $mode ($why)', ({ color, mode, on_brand }) => {
    const theme = restaurantTheme(color);
    expect(theme.mode).toBe(mode);
    if (mode === 'solid') {
      const brand = (color ?? '').toLowerCase();
      expect(theme.style).toEqual({
        '--color-brand': brand,
        '--color-on-brand': token(on_brand ?? ''),
        '--color-brand-stripe': brand,
      });
    } else if (mode === 'decorative') {
      // De adorno: el encabezado y los botones conservan la tinta (no se toca --color-brand).
      expect(theme.style).toEqual({ '--color-brand-stripe': color });
    } else {
      expect(theme.style).toEqual({});
    }
  });

  it('usa las mismas reglas que dicen los casos compartidos', () => {
    expect(MIN_TEXT_CONTRAST).toBe(brandCases.rules.min_text_contrast);
    expect(MIN_UI_CONTRAST).toBe(brandCases.rules.min_ui_contrast);
    expect(brandCases.rules.text_candidates.map(token)).toEqual([
      colors.light['on-accent'],
      colors.light.ink,
    ]);
    expect(token(brandCases.rules.canvas)).toBe(colors.light['surface-canvas']);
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
