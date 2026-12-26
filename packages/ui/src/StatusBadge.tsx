// StatusBadge.tsx — la insignia de un estado de operación (pendiente, en preparación, listo…) y la de la condición
// «retrasado» (LateBadge), que va junto a ella.

import { cx } from './cx';
import { Icon } from './icons';
import type { AppIconName } from './icons';

/**
 * Los cinco estados de operación de un pedido o platillo (ux/sistema-diseno.md §Estados).
 *
 * «Retrasado» no está aquí: es una CONDICIÓN que se suma a un estado (un platillo puede estar «En preparación» y
 * retrasado a la vez), no un estado más (conceptos/estados.md). Se muestra con {@link LateBadge}, junto a esta
 * insignia.
 *
 * Concepto — unión de textos literales: el tipo solo acepta exactamente estos cinco textos. Un `switch` o un objeto
 * indexado por este tipo obliga a cubrirlos todos.
 */
export type OperationStatus = 'pending' | 'preparing' | 'ready' | 'delivered' | 'cancelled';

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
};

/** Forma y tamaño de las insignias (estado y retraso): las dos se ven iguales y se alinean juntas. */
const PILL = 'inline-flex items-center gap-1 rounded-full font-semibold whitespace-nowrap';
const PILL_SIZE = { md: 'py-1 pr-3 pl-2 text-sm', lg: 'py-1.5 pr-4 pl-3 text-lg' } as const;
const PILL_ICON = { md: 16, lg: 22 } as const;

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
  /**
   * Otro texto para el mismo estado, cuando quien lo lee lo llama distinto: para la cocina un pedido está «Listo»; para el
   * cliente, «Listo para recoger». Por omisión, el del vocabulario ({@link statusLabels}).
   */
  label?: string;
  /** Otro ícono, si el texto dice algo más preciso («En camino», con la bicicleta). */
  icon?: AppIconName;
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
export function StatusBadge({ status, size = 'md', label, icon, className }: StatusBadgeProps) {
  const s = STATUS[status];
  return (
    <span className={cx(PILL, PILL_SIZE[size], s.className, className)}>
      <Icon name={icon ?? s.icon} size={PILL_ICON[size]} />
      {label ?? s.label}
    </span>
  );
}

/** Props de {@link LateBadge}. */
export interface LateBadgeProps {
  /**
   * Cuántos minutos va pasado de su tiempo, si se sabe: se lee «Retrasado · +8 min». Solo se muestra si es un número
   * entero mayor que cero; si no, la insignia dice solo «Retrasado».
   */
  minutes?: number;
  /** `md` para listas y tarjetas; `lg` para la pantalla de cocina. Por omisión, `md`. */
  size?: 'md' | 'lg';
  /** Clases extra. */
  className?: string;
}

/**
 * Insignia de la condición «retrasado»: ícono de alerta, texto y, si se sabe, los minutos de retraso.
 *
 * Cómo funciona: se pone JUNTO a la {@link StatusBadge} del estado («En preparación» + «Retrasado · +8 min»). Usa los
 * tokens `status-late*`, con el mismo contraste que las insignias de estado.
 *
 * Por qué así: retrasado no es un estado sino una condición que se suma a uno (conceptos/estados.md); con una sola
 * insignia habría que elegir entre decir «en preparación» o «retrasado», y las dos cosas importan en la cocina.
 *
 * @example <LateBadge minutes={8} size="lg" />
 */
export function LateBadge({ minutes, size = 'md', className }: LateBadgeProps) {
  const showMinutes = minutes !== undefined && Number.isInteger(minutes) && minutes > 0;
  return (
    <span className={cx(PILL, PILL_SIZE[size], 'bg-status-late text-status-late-on', className)}>
      <Icon name="late" size={PILL_ICON[size]} />
      {showMinutes ? `Retrasado · +${String(minutes)} min` : 'Retrasado'}
    </span>
  );
}
