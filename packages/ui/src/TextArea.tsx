// TextArea.tsx — texto de varias líneas («Descripción» del platillo), con contador de caracteres.

import {
  FieldError,
  Label,
  Text,
  TextArea as AriaTextArea,
  TextField as AriaTextField,
} from 'react-aria-components';
import type { TextFieldProps as AriaTextFieldProps } from 'react-aria-components';

import { cx } from './cx';
import { Icon } from './icons';

/** Props de {@link TextArea}. */
export interface TextAreaProps extends Omit<AriaTextFieldProps, 'className' | 'children'> {
  /** Qué se escribe aquí. OBLIGATORIO, igual que en {@link TextField}. */
  label: string;
  /** Ejemplo dentro del campo vacío. */
  placeholder?: string;
  /** Ayuda debajo. Se oculta mientras hay un error. */
  description?: string;
  /** El error, en español y diciendo qué hacer. Marca el campo como inválido. */
  errorMessage?: string;
  /** Cuántas líneas se ven sin desplazarse. Por omisión, 3. */
  rows?: number;
  /** Clases extra para el contenedor. */
  className?: string;
}

/**
 * Campo de varias líneas sobre `TextField` y `TextArea` de React Aria, con la misma etiqueta, ayuda y error que
 * {@link TextField}.
 *
 * Con `maxLength` y `value` (campo controlado), muestra a la derecha cuántos caracteres van («120 / 500»), contados como los cuenta el servidor:
 * por caracteres, no por unidades de JavaScript (`[...texto].length`; «ñ» cuenta uno, igual que un emoji).
 *
 * Concepto — `[...texto]`: separar un texto con `...` lo recorre carácter por carácter (por «puntos de código»), a
 * diferencia de `texto.length`, que cuenta unidades de 16 bits y daría 2 para un emoji.
 */
export function TextArea({
  label,
  placeholder,
  description,
  errorMessage,
  rows = 3,
  className,
  isInvalid,
  maxLength,
  value,
  ...rest
}: TextAreaProps) {
  const invalid = isInvalid ?? errorMessage !== undefined;
  // Se cuentan puntos de código a propósito, como el servidor (Go cuenta runas): un emoji compuesto cuenta varios, igual
  // que allá. Contar «letras que se ven» (Intl.Segmenter) daría menos que el servidor y dejaría pasar un texto que
  // después se rechaza.
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- ver el comentario de arriba.
  const used = value === undefined ? null : [...value].length;
  return (
    <AriaTextField
      {...rest}
      value={value}
      maxLength={maxLength}
      isInvalid={invalid}
      className={cx('group grid gap-1', className)}
    >
      <span className="flex items-baseline justify-between gap-2">
        <Label className="text-sm font-semibold text-ink-secondary">{label}</Label>
        {maxLength !== undefined && used !== null && (
          // aria-hidden: el lector de pantalla ya anuncia el máximo del campo; el contador es para la vista.
          <span aria-hidden="true" className="font-numeric text-xs text-ink-muted tabular-nums">
            {used} / {maxLength}
          </span>
        )}
      </span>
      <AriaTextArea
        rows={rows}
        placeholder={placeholder}
        className={cx(
          'w-full resize-y rounded-md border border-border-strong bg-surface-sunken px-3 py-2 text-base text-ink',
          'group-data-disabled:opacity-50 group-data-invalid:border-error placeholder:text-ink-muted',
          // Como en TextField: en un campo de texto se escribe con el teclado, así que el foco siempre se ve.
          'outline-none focus:outline-3 focus:outline-offset-2 focus:outline-border-focus focus:outline-solid',
        )}
      />
      {!invalid && description !== undefined && (
        <Text slot="description" className="text-sm text-ink-muted">
          {description}
        </Text>
      )}
      <FieldError className="flex items-center gap-1 text-sm font-semibold text-error-text">
        {(validation) => (
          <>
            <Icon name="error" size={16} />
            {errorMessage ?? validation.validationErrors.join(' ')}
          </>
        )}
      </FieldError>
    </AriaTextField>
  );
}
