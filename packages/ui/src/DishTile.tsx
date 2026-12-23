// DishTile.tsx — mosaico de un platillo para capturar rápido (mesero y mostrador).

import { Button as AriaButton } from 'react-aria-components';
import type { ButtonProps as AriaButtonProps } from 'react-aria-components';

import { cx } from './cx';
import { FOCUS_RING } from './focus';
import { Icon } from './icons';
import { Money } from './Money';

/**
 * Props de {@link DishTile}.
 *
 * Toma las props del botón de React Aria (`onPress`, `aria-describedby`…) menos las que este componente maneja.
 */
export interface DishTileProps extends Omit<
  AriaButtonProps,
  'className' | 'children' | 'isDisabled'
> {
  /** El nombre del platillo. */
  name: string;
  /** El precio que se muestra, en centavos («desde», si el platillo tiene opciones que lo cambian). */
  cents: number;
  /** Agotado hoy en esta sucursal: se ve «Agotado» y no se puede tocar. */
  soldOut?: boolean;
  /** Clases extra. */
  className?: string;
}

/**
 * Mosaico de un platillo: un botón grande con nombre y precio, o con «Agotado».
 *
 * Cómo funciona: es un botón de React Aria; tocarlo llama a `onPress` (agregar el platillo o abrir sus opciones).
 * Agotado, el botón queda deshabilitado: React Aria ignora los toques y el lector de pantalla lo anuncia como no
 * disponible, con «Agotado» en su nombre.
 *
 * Por qué así: agotado NO es transparente. Una opacidad baja el contraste del texto debajo de 4.5:1 (revisión de la
 * sesión 0.2.5: «Agotado» quedaba en 2.5:1); se marca con fondo hundido, tinta secundaria (7:1) y la palabra con su
 * ícono, nunca solo con color.
 *
 * @example <DishTile name="Aguachile verde" cents={30000} onPress={agregar} />
 */
export function DishTile({ name, cents, soldOut = false, className, ...rest }: DishTileProps) {
  return (
    <AriaButton
      {...rest}
      isDisabled={soldOut}
      className={cx(
        'grid min-h-24 cursor-pointer content-between gap-1 rounded-lg border p-4 text-left',
        soldOut
          ? 'cursor-not-allowed border-border-subtle bg-surface-sunken text-ink-secondary'
          : 'border-border-subtle bg-surface-raised text-ink data-hovered:border-border-strong data-pressed:bg-surface-sunken',
        FOCUS_RING,
        className,
      )}
    >
      <span className={cx('text-lg font-bold', soldOut && 'text-ink-secondary')}>{name}</span>
      {soldOut ? (
        <span className="flex items-center gap-1 text-sm font-semibold">
          <Icon name="warning" size={16} />
          Agotado
        </span>
      ) : (
        <Money cents={cents} className="text-ink-secondary" />
      )}
    </AriaButton>
  );
}
