// StatusBadge.tsx — la insignia de un estado de operación (pendiente, en preparación, listo…).

import { cx } from './cx';
import { Icon } from './icons';
import type { AppIconName } from './icons';

/**
 * Los seis estados de operación de un pedido o platillo (ux/sistema-diseno.md §Estados).
 *
 * Concepto — unión de textos literales: el tipo solo acepta exactamente estos seis textos. Un `switch` o un objeto
 * indexado por este tipo obliga a cubrirlos todos.
 */
export type OperationStatus =
  'pending' | 'preparing' | 'ready' | 'delivered' | 'cancelled' | 'late';

/**
 * Cómo se ve y se dice cada estado: texto en español, ícono y clases de color.
 *
 * Por qué las clases están escritas completas (`'bg-status-ready text-status-ready-on'`) y no armadas con el
 * nombre del estado: Tailwind encuentra las clases leyendo el código como texto; una clase armada al vuelo
 * (`bg-status-${status}`) no la vería y no la generaría.
 *
 * Concepto — `Record<OperationStatus, {...}>`: un objeto con UNA llave por cada estado. Si falta uno, es error.
 */
const STATUS: Record<OperationStatus, { label: string; icon: AppIconName; className: string }> = {
  pending: {
    label: 'Pendiente',
    icon: 'pending',
    className: 'bg-status-pending text-status-pending-on',
  },
  preparing: {
    label: 'En preparación',
    icon: 'preparing',
    className: 'bg-status-preparing text-status-preparing-on',
  },
  ready: { label: 'Listo', icon: 'ready', className: 'bg-status-ready text-status-ready-on' },
  delivered: {
    label: 'Entregado',
    icon: 'delivered',
    className: 'bg-status-delivered text-status-delivered-on',
  },
  cancelled: {
    label: 'Cancelado',
    icon: 'cancelled',
    className: 'bg-status-cancelled text-status-cancelled-on',
  },
  late: { label: 'Retrasado', icon: 'late', className: 'bg-status-late text-status-late-on' },
};

/** El texto en español de cada estado, para quien lo necesite fuera de la insignia (por ejemplo, un filtro). */
export const statusLabels: Readonly<Record<OperationStatus, string>> = Object.fromEntries(
  Object.entries(STATUS).map(([k, v]) => [k, v.label]),
) as Record<OperationStatus, string>;

/** Props de {@link StatusBadge}. */
export interface StatusBadgeProps {
  /** El estado que se muestra. */
  status: OperationStatus;
  /** `md` para listas y tarjetas; `lg` para la pantalla de cocina, que se lee a un metro. Por omisión, `md`. */
  size?: 'md' | 'lg';
  /** Clases extra. */
  className?: string;
}

/**
 * Insignia de un estado de operación: color, ícono y texto, siempre los tres.
 *
 * Cómo funciona: toma el estado del mapa `STATUS` y pinta una píldora con el color sólido del estado, su ícono del
 * vocabulario y su texto. El texto lo dice todo; el ícono y el color ayudan a reconocerlo de un vistazo.
 *
 * Por qué así: un estado nunca se comunica solo con color (ADR-0010): una persona que no distingue el rojo del verde,
 * o una pantalla de cocina con reflejos, tiene que poder leerlo. Por eso el texto no se puede quitar.
 *
 * @example <StatusBadge status="ready" />
 */
export function StatusBadge({ status, size = 'md', className }: StatusBadgeProps) {
  const s = STATUS[status];
  return (
    <span
      className={cx(
        'inline-flex items-center gap-1 rounded-full font-semibold whitespace-nowrap',
        size === 'md' ? 'py-1 pr-3 pl-2 text-sm' : 'py-1.5 pr-4 pl-3 text-lg',
        s.className,
        className,
      )}
    >
      <Icon name={s.icon} size={size === 'md' ? 16 : 22} />
      {s.label}
    </span>
  );
}
