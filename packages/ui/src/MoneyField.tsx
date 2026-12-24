// MoneyField.tsx — escribir un importe en pesos (un precio, un recargo) y entregarlo en centavos.

import { useState } from 'react';
import { FieldError, Input, Label, Text, TextField as AriaTextField } from 'react-aria-components';

import { formatMoneyInput, parseMoney } from '@umami/domain';

import { cx } from './cx';
import { Icon } from './icons';
import type { ControlSize } from './TextField';

/** Props de {@link MoneyField}. */
export interface MoneyFieldProps {
  /**
   * Qué importe es: «Precio de Pescado, Litro». OBLIGATORIO aunque no se vea (`hideLabel`): es lo que lee el lector de
   * pantalla en cada celda de una tabla.
   */
  label: string;
  /** El importe en centavos; `null` = vacío (una celda de la tabla sin precio). */
  valueCents: number | null;
  /** El importe cambió: centavos, o `null` si se vació (solo con `allowEmpty`). */
  onChange: (cents: number | null) => void;
  /** Si se puede dejar vacío. Por omisión, no. */
  allowEmpty?: boolean;
  /** El mínimo en centavos: 1 para un precio (nunca es cero), 0 para un recargo. Por omisión, 0. */
  minCents?: number;
  /** Oculta la etiqueta a la vista (la tabla ya la dice en su fila y su columna). El lector de pantalla la sigue leyendo. */
  hideLabel?: boolean;
  /** Ayuda debajo. */
  description?: string;
  /** Un error de afuera (por ejemplo, el problema que marcó la validación del servidor). El de formato va primero. */
  errorMessage?: string;
  /** Para quién es. Por omisión, `staff` (48 px). */
  size?: ControlSize;
  isDisabled?: boolean;
  /** Clases extra para el contenedor. */
  className?: string;
}

/**
 * Campo de dinero: muestra un `$` fijo y deja escribir los pesos con o sin centavos («230», «230.50», «1,250»).
 *
 * Cómo funciona:
 * - Lo escrito se guarda como texto en el estado del campo, y cada vez que es un importe (`parseMoney` de
 *   `@umami/domain`) se avisa en centavos con `onChange`. Mientras no lo es («230.5.»), no se avisa y abajo dice cómo
 *   escribirlo; el valor de la pantalla se queda con el último importe bueno.
 * - Si el valor cambia desde afuera (otra pantalla, un «deshacer»), el texto se rehace con `formatMoneyInput`
 *   («1250.00»). Si cambia porque se escribió, el texto se queda como se escribió.
 * - Al salir del campo, el texto se rehace también, para que «230.5» se vea «230.50».
 *
 * Por qué así: el dinero se escribe como texto y se convierte sin punto flotante (ADR-0012). El teclado del celular es
 * el numérico con punto (`inputMode="decimal"`).
 *
 * Concepto — ajustar el estado durante el render: guardar el último valor recibido (`seen`) y compararlo al pintar es
 * la forma que recomienda React para que un estado siga a una prop sin un efecto (`useEffect`) que pinte dos veces.
 */
export function MoneyField({
  label,
  valueCents,
  onChange,
  allowEmpty = false,
  minCents = 0,
  hideLabel = false,
  description,
  errorMessage,
  size = 'staff',
  isDisabled,
  className,
}: MoneyFieldProps) {
  const toText = (cents: number | null) => (cents === null ? '' : formatMoneyInput(cents));
  const [text, setText] = useState(() => toText(valueCents));
  const [seen, setSeen] = useState(valueCents);
  if (seen !== valueCents) {
    // El valor cambió: si no fue por lo escrito, el texto se rehace.
    setSeen(valueCents);
    if (readText(text, allowEmpty) !== valueCents) setText(toText(valueCents));
  }

  const parsed = readText(text, allowEmpty);
  // El error de formato o de mínimo es del campo; el de afuera, si no hay otro.
  const localError =
    parsed === undefined
      ? text.trim() === ''
        ? 'Escribe el importe.'
        : 'Escribe el importe en pesos, por ejemplo 230.50.'
      : parsed !== null && parsed < minCents
        ? minCents === 1
          ? 'El precio tiene que ser mayor que cero.'
          : `El mínimo es ${formatMoneyInput(minCents)}.`
        : undefined;
  const shownError = localError ?? errorMessage;

  return (
    <AriaTextField
      value={text}
      onChange={(next) => {
        setText(next);
        const cents = readText(next, allowEmpty);
        if (cents !== undefined && (cents === null || cents >= minCents) && cents !== valueCents) {
          setSeen(cents); // Este cambio sale de lo escrito: el texto no se rehace.
          onChange(cents);
        }
      }}
      onBlur={() => {
        if (parsed !== undefined) setText(toText(parsed));
      }}
      inputMode="decimal"
      autoComplete="off"
      isInvalid={shownError !== undefined}
      isDisabled={isDisabled}
      className={cx('group grid gap-1', className)}
    >
      <Label className={cx('text-sm font-semibold text-ink-secondary', hideLabel && 'sr-only')}>
        {label}
      </Label>
      <span
        className={cx(
          'flex items-center gap-1 rounded-md border border-border-strong bg-surface-sunken px-3',
          'group-data-disabled:opacity-50 group-data-invalid:border-error',
          'focus-within:outline-3 focus-within:outline-offset-2 focus-within:outline-solid',
          'focus-within:outline-border-focus',
          size === 'staff' ? 'min-h-touch-staff' : 'min-h-touch-customer',
        )}
      >
        <span aria-hidden="true" className="font-numeric text-ink-muted">
          $
        </span>
        <Input className="font-numeric min-w-0 flex-1 self-stretch bg-transparent text-right text-base text-ink tabular-nums outline-none" />
      </span>
      {shownError === undefined && description !== undefined && (
        <Text slot="description" className="text-sm text-ink-muted">
          {description}
        </Text>
      )}
      <FieldError className="flex items-center gap-1 text-sm font-semibold text-error-text">
        <Icon name="error" size={16} />
        {shownError}
      </FieldError>
    </AriaTextField>
  );
}

/**
 * Lee el texto del campo: centavos, `null` si está vacío y se permite, o `undefined` si no es un importe.
 *
 * Concepto — tres resultados distintos: `null` («sin precio», válido) no es lo mismo que `undefined` («no se
 * entiende»); TypeScript obliga a revisar los dos antes de usar el número.
 */
function readText(text: string, allowEmpty: boolean): number | null | undefined {
  if (text.trim() === '') return allowEmpty ? null : undefined;
  return parseMoney(text) ?? undefined;
}
