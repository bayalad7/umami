// Switch.tsx — prender o apagar algo al momento («A la venta», «Avisar si se retrasa»).

import { SwitchButton, SwitchField, Text } from 'react-aria-components';

import { cx } from './cx';
import { FOCUS_RING } from './focus';

/** Props de {@link Switch}. */
export interface SwitchProps {
  /** Qué se prende: «A la venta en esta sucursal». OBLIGATORIO. */
  label: string;
  /** Si está prendido. */
  isSelected: boolean;
  /** Se prendió o se apagó. */
  onChange: (isSelected: boolean) => void;
  /** Una línea debajo de la etiqueta que dice qué pasa («Los clientes lo ven en el menú»). */
  description?: string;
  isDisabled?: boolean;
  /** Clases extra para el contenedor. */
  className?: string;
}

/**
 * Interruptor sobre `SwitchField` y `SwitchButton` de React Aria: un `<input type="checkbox" role="switch">` oculto que
 * el lector de pantalla anuncia como «interruptor, activado» y que se cambia con la barra espaciadora; encima, la pista
 * y la perilla que se ven. La descripción va unida al interruptor (`aria-describedby`).
 *
 * Cómo funciona: `SwitchButton` es lo que se toca (la pista, la perilla y la etiqueta, al menos 48 px de alto); React
 * Aria le pone `data-selected` cuando está prendido, y las clases `group-data-selected:` mueven la perilla y pintan la
 * pista con el acento.
 *
 * Por qué no solo color: además de la perilla a la derecha y el acento, el texto «Sí» o «No» dice el estado, para quien
 * no distingue los colores (ux/sistema-diseno.md).
 */
export function Switch({
  label,
  isSelected,
  onChange,
  description,
  isDisabled,
  className,
}: SwitchProps) {
  return (
    <SwitchField
      isSelected={isSelected}
      onChange={onChange}
      isDisabled={isDisabled}
      className={cx('grid gap-1', className)}
    >
      <SwitchButton
        className={cx(
          FOCUS_RING,
          'group flex min-h-touch-staff cursor-default items-center gap-3 rounded-md data-disabled:opacity-50',
        )}
      >
        {/* La pista y la perilla: solo se ven (el input oculto es lo que lee el lector de pantalla). */}
        <span
          aria-hidden="true"
          className={cx(
            'flex h-7 w-12 shrink-0 items-center rounded-full border border-border-strong bg-surface-sunken p-0.5',
            'transition-colors duration-(--duration-fast) group-data-selected:border-accent group-data-selected:bg-accent',
            'motion-reduce:transition-none',
          )}
        >
          <span
            className={cx(
              'size-5 rounded-full bg-ink-muted shadow-sm transition-transform duration-(--duration-fast)',
              'group-data-selected:translate-x-5 group-data-selected:bg-on-accent motion-reduce:transition-none',
            )}
          />
        </span>
        <span className="flex-1 text-base text-ink">{label}</span>
        <span aria-hidden="true" className="text-sm font-semibold text-ink-secondary">
          {isSelected ? 'Sí' : 'No'}
        </span>
      </SwitchButton>
      {description !== undefined && (
        <Text slot="description" className="text-sm text-ink-muted">
          {description}
        </Text>
      )}
    </SwitchField>
  );
}
