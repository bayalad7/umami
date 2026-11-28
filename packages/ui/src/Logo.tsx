// Logo.tsx — el isotipo de Umami («Los cinco sabores») como componente.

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

/** Props de {@link Logo}. */
export interface LogoProps {
  /** Tamaño en píxeles (ancho y alto). Por omisión, 32. Mínimo 24; abajo de eso, usa el favicon (ux/sistema-diseno.md). */
  size?: number;
  /**
   * `color` (por omisión): puntos en tinta y el quinto en pitaya, tomados de los tokens.
   * `mono`: los cinco puntos del color del texto que lo rodea (`currentColor`), para fondos donde solo cabe una tinta.
   */
  tone?: 'color' | 'mono';
  /**
   * Nombre para el lector de pantalla. Por omisión «Umami». Si el logo va junto al nombre escrito, pasa `title={null}`
   * para que no se lea dos veces.
   *
   * Concepto — `string | null`: un texto, o `null` («a propósito, nada»).
   */
  title?: string | null;
  /** Clases extra. */
  className?: string;
}

/**
 * El isotipo de Umami. Cambia de tema SOLO: sus colores son los tokens `--color-ink` y `--color-accent`, que valen
 * distinto en claro, oscuro y cocina.
 *
 * Cómo funciona: dibuja los cinco círculos en un SVG; el `fill` de cada uno es una variable de CSS de tokens.css, así
 * el navegador elige el color del tema donde esté el logo, sin que el componente sepa cuál es.
 *
 * Por qué así: un solo componente sirve en los tres temas y no hay que elegir archivo. Los archivos SVG de
 * `src/brand/` siguen existiendo para donde no hay CSS (favicon, ícono de app, tickets).
 *
 * Pendiente: el logotipo con el nombre escrito llega con P-025 (después de la búsqueda de la marca en el IMPI).
 *
 * @example <Logo size={40} />
 */
export function Logo({ size = 32, tone = 'color', title = 'Umami', className }: LogoProps) {
  const ink = tone === 'color' ? 'var(--color-ink)' : 'currentColor';
  const accent = tone === 'color' ? 'var(--color-accent)' : 'currentColor';
  return (
    <svg
      viewBox="0 0 64 64"
      width={size}
      height={size}
      className={className}
      // Con título es una imagen con nombre; sin título, decoración que el lector de pantalla salta.
      role={title === null ? undefined : 'img'}
      aria-hidden={title === null ? true : undefined}
      aria-label={title ?? undefined}
    >
      {/* .map recorre los puntos y regresa un <circle> por cada uno. `key` le ayuda a React a seguirlos. */}
      {DOTS.map(([cx, cy, r], i) => (
        <circle key={i} cx={cx} cy={cy} r={r} fill={i === 0 ? accent : ink} />
      ))}
    </svg>
  );
}
