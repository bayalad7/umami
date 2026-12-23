// Stepper.tsx — contador de cantidad: − número +.

import { Group, Input, Label, NumberField } from 'react-aria-components';
import type { NumberFieldProps } from 'react-aria-components';

import { IconButton } from './Button';
import { cx } from './cx';
import type { ControlSize } from './TextField';

/**
 * Props de {@link Stepper}.
 *
 * Toma las props del campo numérico de React Aria (`value`, `defaultValue`, `onChange`, `minValue`, `maxValue`,
 * `isDisabled`, `name`…) menos las que este componente fija.
 */
export interface StepperProps extends Omit<
  NumberFieldProps,
  'className' | 'children' | 'formatOptions' | 'step'
> {
  /** Qué se cuenta («Cantidad», «Cantidad de Ceviche de pescado»). OBLIGATORIO, aunque se oculte. */
  label: string;
  /** Oculta la etiqueta a la vista y la deja para el lector de pantalla (cuando la tarjeta ya dice qué platillo es). */
  hideLabel?: boolean;
  /** Para quién es: `staff` (48 px, por omisión) o `customer` (44 px). */
  size?: ControlSize;
  /** Clases extra para el contenedor. */
  className?: string;
}

/**
 * Contador de cantidad sobre el `NumberField` de React Aria: botón de quitar uno, el número y botón de agregar uno.
 *
 * Cómo funciona:
 * - React Aria guarda el número, lo mantiene entre `minValue` y `maxValue` (por omisión, de 1 a 99: es una cantidad
 *   de platillos) y deshabilita el botón que ya no puede avanzar.
 * - Los dos botones son {@link IconButton} con `slot="decrement"` y `slot="increment"`: el `slot` le dice a React Aria
 *   qué botón resta y cuál suma, y él les conecta la acción. Se puede escribir el número y usar las flechas ↑ ↓.
 * - Siempre cuenta de uno en uno y sin decimales.
 *
 * Por qué así: los botones miden lo mismo que cualquier botón táctil (48 px o 44 px). Pasar de 1 a 0 no borra el
 * platillo: quitarlo del pedido es una acción aparte y explícita, para que un toque de más no lo pierda.
 *
 * @example <Stepper label="Cantidad" defaultValue={1} size="customer" />
 */
export function Stepper({
  label,
  hideLabel = false,
  size = 'staff',
  minValue = 1,
  maxValue = 99,
  className,
  ...rest
}: StepperProps) {
  return (
    <NumberField
      {...rest}
      minValue={minValue}
      maxValue={maxValue}
      step={1}
      // Sin separador de miles ni decimales: es una cantidad.
      formatOptions={{ maximumFractionDigits: 0, useGrouping: false }}
      className={cx('flex items-center justify-between gap-3', className)}
    >
      <Label className={cx('text-ink-secondary', hideLabel && 'sr-only')}>{label}</Label>
      <Group className="inline-flex items-center gap-1 rounded-md border border-border-strong">
        <IconButton slot="decrement" icon="subtract" label="Quitar uno" size={size} />
        <Input className="w-10 rounded-sm bg-transparent text-center text-lg font-bold text-ink tabular-nums outline-none data-focused:outline-2 data-focused:outline-border-focus data-focused:outline-solid" />
        <IconButton slot="increment" icon="add" label="Agregar uno" size={size} />
      </Group>
    </NumberField>
  );
}
