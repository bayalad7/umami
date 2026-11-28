// Logo.tsx — el logo de Umami como componente: el isotipo («Los cinco sabores») solo, o con el nombre escrito.

import { horizontalLogotype, stackedLogotype } from './logotype-paths';

/**
 * Centro (x, y) y radio de cada punto del isotipo, en una caja de 64 × 64 (los mismos números que
 * `src/brand/isotipo-claro.svg`). El primero, arriba y más grande, es el punto de acento: el umami.
 *
 * Concepto — tupla: `[number, number, number]` es un arreglo de exactamente tres números (x, y, radio).
 * `readonly` impide modificarlo por error.
 */
const DOTS: readonly (readonly [number, number, number])[] = [
  [32, 13.5, 8.5],
  [49.1, 26.4, 6.5],
  [42.6, 46.6, 6.5],
  [21.4, 46.6, 6.5],
  [14.9, 26.4, 6.5],
];

/**
 * Qué versión del logo se pinta (ux/sistema-diseno.md §Logo):
 * - `isotipo`: los cinco puntos solos (favicon, avatar, barras estrechas).
 * - `horizontal`: isotipo + «umami» a la derecha. El logotipo PRINCIPAL.
 * - `apilado`: isotipo arriba y «umami» abajo. Secundario: solo espacios cuadrados de 48 px o más de alto.
 */
export type LogoVariant = 'isotipo' | 'horizontal' | 'apilado';

/** Props de {@link Logo}. */
export interface LogoProps {
  /** Versión del logo. Por omisión, `isotipo`. */
  variant?: LogoVariant;
  /**
   * Alto en píxeles; el ancho sale solo, según la versión. Por omisión, 32.
   * Mínimos: isotipo 24 (abajo de eso, el favicon), horizontal 20, apilado 48.
   */
  size?: number;
  /**
   * `color` (por omisión): puntos y nombre en tinta y el quinto punto en pitaya, tomados de los tokens.
   * `mono`: todo del color del texto que lo rodea (`currentColor`), para fondos donde solo cabe una tinta.
   */
  tone?: 'color' | 'mono';
  /**
   * Nombre para el lector de pantalla. Por omisión «Umami». Si el logo va junto al nombre escrito en texto, pasa
   * `title={null}` para que no se lea dos veces.
   *
   * Concepto — `string | null`: un texto, o `null` («a propósito, nada»).
   */
  title?: string | null;
  /** Clases extra. */
  className?: string;
}

/**
 * El logo de Umami. Cambia de tema SOLO: sus colores son los tokens `--color-ink` y `--color-accent`, que valen
 * distinto en claro, oscuro y cocina.
 *
 * Cómo funciona: dibuja los cinco círculos y, en `horizontal` y `apilado`, el nombre «umami» como un trazo
 * (`logotype-paths.ts`, generado desde la fuente por `scripts/logotipo.py`). El `fill` es una variable de CSS de
 * tokens.css, así el navegador elige el color del tema donde esté el logo, sin que el componente sepa cuál es.
 *
 * Por qué así: un solo componente sirve en los tres temas y las tres versiones. Los archivos SVG de `src/brand/`
 * siguen existiendo para donde no hay CSS (favicon, ícono de app, tickets, documentos).
 *
 * @example <Logo variant="horizontal" size={28} />
 */
export function Logo({
  variant = 'isotipo',
  size = 32,
  tone = 'color',
  title = 'Umami',
  className,
}: LogoProps) {
  const ink = tone === 'color' ? 'var(--color-ink)' : 'currentColor';
  const accent = tone === 'color' ? 'var(--color-accent)' : 'currentColor';

  // Medidas de la caja (viewBox) de cada versión, y dónde va el isotipo dentro de ella.
  const box =
    variant === 'horizontal'
      ? {
          w: horizontalLogotype.width,
          h: horizontalLogotype.height,
          isoDx: 0,
          text: horizontalLogotype.text,
        }
      : variant === 'apilado'
        ? {
            w: stackedLogotype.width,
            h: stackedLogotype.height,
            isoDx: stackedLogotype.isoDx,
            text: stackedLogotype.text,
          }
        : { w: 64, h: 64, isoDx: 0, text: null };

  return (
    <svg
      viewBox={`0 0 ${String(box.w)} ${String(box.h)}`}
      height={size}
      width={(size * box.w) / box.h}
      className={className}
      // Con título es una imagen con nombre; sin título, decoración que el lector de pantalla salta.
      role={title === null ? undefined : 'img'}
      aria-hidden={title === null ? true : undefined}
      aria-label={title ?? undefined}
    >
      {/* .map recorre los puntos y regresa un <circle> por cada uno. `key` le ayuda a React a seguirlos. */}
      {DOTS.map(([cx, cy, r], i) => (
        <circle key={i} cx={box.isoDx + cx} cy={cy} r={r} fill={i === 0 ? accent : ink} />
      ))}
      {box.text !== null && <path d={box.text} fill={ink} />}
    </svg>
  );
}
