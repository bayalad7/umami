// TextField.tsx — campo de texto de Umami: etiqueta arriba, ayuda o error abajo.

import { FieldError, Input, Label, Text, TextField as AriaTextField } from 'react-aria-components';
import type { TextFieldProps as AriaTextFieldProps } from 'react-aria-components';

import { cx } from './cx';
import { Icon } from './icons';
import type { AppIconName } from './icons';

/**
 * Tamaños de un control: por QUIÉN lo toca, igual que los botones (ADR-0010).
 * - `staff`: personal, al menos 48 px de alto.
 * - `customer`: comensal en su celular, al menos 44 px.
 */
export type ControlSize = 'staff' | 'customer';

/**
 * Props de {@link TextField}.
 *
 * Toma las props del campo de React Aria (`value`, `defaultValue`, `onChange`, `name`, `type`, `isRequired`,
 * `isDisabled`, `autoComplete`…) menos las que este componente maneja a su manera.
 */
export interface TextFieldProps extends Omit<AriaTextFieldProps, 'className' | 'children'> {
  /** Qué se escribe aquí («Teléfono», «Nombre para llamar»). OBLIGATORIO: un campo sin etiqueta no se entiende. */
  label: string;
  /** Ejemplo dentro del campo vacío («Por ejemplo: sin cebolla»). No sustituye a la etiqueta. */
  placeholder?: string;
  /** Ayuda debajo del campo («10 dígitos»). Se oculta mientras hay un error. */
  description?: string;
  /**
   * El error que se muestra debajo, en español y diciendo qué hacer («Escribe los 10 dígitos»). Si viene, el campo
   * se marca como inválido (`aria-invalid`) y el lector de pantalla lo lee junto con la etiqueta.
   */
  errorMessage?: string;
  /** Ícono decorativo a la izquierda (lupa, teléfono, ubicación) para reconocer el campo de un vistazo. */
  icon?: AppIconName;
  /** Para quién es. Por omisión, `staff` (48 px), igual que {@link Button}. */
  size?: ControlSize;
  /** Clases extra para el contenedor (por ejemplo, para ocupar una columna de una cuadrícula). */
  className?: string;
}

/**
 * Campo de texto sobre React Aria Components.
 *
 * Cómo funciona:
 * - React Aria une la etiqueta, la ayuda y el error con el `<input>` (`aria-labelledby`, `aria-describedby`): el
 *   lector de pantalla los lee juntos y tocar la etiqueta enfoca el campo.
 * - Con `errorMessage`, el campo pasa a inválido: React Aria pone `data-invalid` en el contenedor y el borde cambia
 *   al color de sistema `error` con la variante `group-data-invalid:` de Tailwind (`group` marca al contenedor como el
 *   «grupo» cuyos atributos miran los hijos).
 * - El anillo de foco se dibuja alrededor de todo el recuadro (`focus-within:`), con ícono incluido, en cuanto el
 *   campo recibe el foco: en un campo de texto se escribe con el teclado, así que el foco siempre debe verse.
 *
 * Por qué así: los errores dicen qué hacer y nunca solo con color (llevan ícono y texto). El tamaño mínimo de 48 px
 * (personal) o 44 px (cliente) es el mismo de los botones.
 *
 * @example <TextField label="Teléfono" type="tel" icon="phone" description="10 dígitos" />
 */
export function TextField({
  label,
  placeholder,
  description,
  errorMessage,
  icon,
  size = 'staff',
  className,
  isInvalid,
  ...rest
}: TextFieldProps) {
  // Con un mensaje de error, el campo es inválido aunque quien lo usa no pase `isInvalid`.
  const invalid = isInvalid ?? errorMessage !== undefined;
  return (
    <AriaTextField {...rest} isInvalid={invalid} className={cx('group grid gap-1', className)}>
      <Label className="text-sm font-semibold text-ink-secondary">{label}</Label>
      <span
        className={cx(
          'flex items-center gap-2 rounded-md border border-border-strong bg-surface-sunken px-3',
          'group-data-disabled:opacity-50 group-data-invalid:border-error',
          'focus-within:outline-3 focus-within:outline-offset-2 focus-within:outline-solid',
          'focus-within:outline-border-focus',
          size === 'staff' ? 'min-h-touch-staff' : 'min-h-touch-customer',
        )}
      >
        {icon !== undefined && <Icon name={icon} className="shrink-0 text-ink-muted" />}
        <Input
          placeholder={placeholder}
          className="min-w-0 flex-1 self-stretch bg-transparent text-base text-ink outline-none placeholder:text-ink-muted"
        />
      </span>
      {/* La ayuda solo cuando no hay error: abajo cabe un mensaje a la vez. */}
      {!invalid && description !== undefined && (
        <Text slot="description" className="text-sm text-ink-muted">
          {description}
        </Text>
      )}
      {/* FieldError solo se pinta cuando el campo es inválido. Si no hay mensaje propio, usa el de la validación del
          navegador (por ejemplo, un campo obligatorio vacío): así el ícono nunca queda solo. */}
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
