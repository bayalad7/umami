// SumRow.tsx — un renglón de un resumen de importes (subtotal, descuento, propina, total).

import type { ReactNode } from 'react';

import { cx } from './cx';
import { Money } from './Money';

/** Props de {@link SumRow}. */
export interface SumRowProps {
  /** Qué es el importe («Subtotal», «Descuento 10 %»). Puede llevar más texto o un ícono. */
  label: ReactNode;
  /** El importe en centavos (ADR-0012). Un descuento va en negativo. */
  cents: number;
  /** El renglón del total: letra más grande y en negritas. */
  strong?: boolean;
}

/**
 * Renglón de un resumen: lo que es a la izquierda, el importe a la derecha, con cifras tabulares.
 *
 * Por qué así: el importe se pinta con {@link Money}, así que el formato es el mismo que en toda la app
 * (`$1 250.00`) y las cifras quedan alineadas renglón con renglón. Este componente no suma nada: los importes llegan
 * calculados (por la API o por `@umami/domain`), porque las pantallas no calculan precios por su cuenta.
 *
 * @example <SumRow label="Total" cents={35000} strong />
 */
export function SumRow({ label, cents, strong = false }: SumRowProps) {
  return (
    <div className={cx('flex justify-between gap-3', strong ? 'text-xl font-bold' : 'text-base')}>
      <span>{label}</span>
      <Money cents={cents} />
    </div>
  );
}
