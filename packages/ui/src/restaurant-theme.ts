// restaurant-theme.ts — el color del restaurante en su página de pedidos, sin perder lo legible (situación 8).

import type { CSSProperties } from 'react';

import { colors } from './tokens';

/** Contraste mínimo de un texto contra su fondo (WCAG 2.2, criterio 1.4.3, nivel AA para texto normal). */
export const MIN_TEXT_CONTRAST = 4.5;

/** Contraste mínimo de una pieza de la interfaz contra lo que la rodea (WCAG 2.2, criterio 1.4.11). */
export const MIN_UI_CONTRAST = 3;

/**
 * Cómo se usa el color del restaurante:
 * - `'solid'`: se lee bien; llena el encabezado y el botón principal (`--color-brand`), con su texto encima.
 * - `'decorative'`: tiene poco contraste; solo va de adorno (`--color-brand-stripe`) y lo demás conserva la tinta.
 * - `'none'`: el restaurante no tiene color o el que tiene no es un `#rrggbb`; todo con la tinta de Umami.
 */
export type BrandMode = 'solid' | 'decorative' | 'none';

/** Lo que devuelve {@link restaurantTheme}. */
export interface RestaurantTheme {
  /** Cómo se usa el color (ver {@link BrandMode}). */
  readonly mode: BrandMode;
  /**
   * Las variables de CSS que cambian, para el atributo `style` del contenedor de la página. Vacío con `'none'`: valen
   * las de fábrica de tokens.css.
   */
  readonly style: CSSProperties;
}

/** Un color `#rrggbb` (mayúsculas o minúsculas). El servidor lo guarda así (ADR-0029); aquí se vuelve a revisar. */
const HEX = /^#[0-9a-f]{6}$/i;

/**
 * La luminancia relativa de un color `#rrggbb`, de 0 (negro) a 1 (blanco), con la fórmula de WCAG 2.2.
 *
 * Cómo funciona: cada canal (rojo, verde y azul) pasa de 0–255 a 0–1, se «deshace» la curva de sRGB (la pantalla guarda
 * los colores comprimidos para el ojo) y se suman con el peso que el ojo le da a cada uno (el verde pesa más).
 */
function luminance(hex: string): number {
  // `[1, 3, 5]`: dónde empieza cada par de dígitos en «#rrggbb». `parseInt(…, 16)` lee hexadecimal.
  const [r, g, b] = [1, 3, 5].map((start) => {
    const channel = parseInt(hex.slice(start, start + 2), 16) / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  // `?? 0`: con `noUncheckedIndexedAccess`, TypeScript no sabe que el arreglo tiene tres elementos.
  return 0.2126 * (r ?? 0) + 0.7152 * (g ?? 0) + 0.0722 * (b ?? 0);
}

/**
 * El contraste entre dos colores `#rrggbb`, de 1 (iguales) a 21 (negro y blanco), como lo define WCAG 2.2:
 * (la luminancia del más claro + 0.05) / (la del más oscuro + 0.05).
 *
 * @example contrastRatio('#000000', '#ffffff') // 21
 */
export function contrastRatio(a: string, b: string): number {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return ((light ?? 0) + 0.05) / ((dark ?? 0) + 0.05);
}

/**
 * Decide cómo usar el color del restaurante en su página de pedidos y devuelve las variables de CSS que lo ponen.
 *
 * Cómo funciona:
 * 1. Para el texto encima, elige entre el blanco y la tinta de Umami (tema claro) el que tenga más contraste con el
 *    color del restaurante.
 * 2. Si ese texto llega a {@link MIN_TEXT_CONTRAST} **y** el color se distingue del lienzo claro con
 *    {@link MIN_UI_CONTRAST}, es `'solid'`: `--color-brand` y `--color-on-brand` toman el color y su texto.
 * 3. Si no, es `'decorative'`: solo `--color-brand-stripe` toma el color; el encabezado y los botones siguen con la
 *    tinta, que siempre se lee.
 *
 * Por qué así: la situación 8 de `ux/referentes.md` pide que un color con poco contraste (un amarillo, un verde claro)
 * no deje botones ilegibles. Las dos reglas son las de WCAG 2.2 y las mismas que `scripts/contrast.mjs` revisa para los
 * tokens. Se compara con el tema claro porque la página de pedidos usa siempre el tema claro (los logos de los
 * restaurantes casi siempre vienen sobre fondo blanco). El color llega de los datos del restaurante, no de una
 * pantalla: no es un color escrito a mano (reglas de diseño).
 *
 * @param brandColor el color del restaurante (`restaurant.brand_color` de la API), o `null` si no tiene.
 * @example
 * const theme = restaurantTheme(page.restaurant.brand_color);
 * return <div style={theme.style}>…</div>;
 */
export function restaurantTheme(brandColor: string | null | undefined): RestaurantTheme {
  if (brandColor == null || !HEX.test(brandColor)) {
    return { mode: 'none', style: {} };
  }
  const color = brandColor.toLowerCase();
  const light = colors.light;
  // El texto que mejor se lee sobre el color: blanco (`on-accent` en claro) o la tinta.
  const candidates = [light['on-accent'], light.ink];
  const onBrand = candidates.reduce((best, candidate) =>
    contrastRatio(color, candidate) > contrastRatio(color, best) ? candidate : best,
  );
  const readable = contrastRatio(color, onBrand) >= MIN_TEXT_CONTRAST;
  const visible = contrastRatio(color, light['surface-canvas']) >= MIN_UI_CONTRAST;
  if (readable && visible) {
    // Concepto — `as CSSProperties`: el tipo de `style` de React no conoce las variables de CSS («--color-brand»);
    // la conversión le dice a TypeScript que este objeto sí va en `style`.
    return {
      mode: 'solid',
      style: {
        '--color-brand': color,
        '--color-on-brand': onBrand,
        '--color-brand-stripe': color,
      } as CSSProperties,
    };
  }
  return { mode: 'decorative', style: { '--color-brand-stripe': color } as CSSProperties };
}
