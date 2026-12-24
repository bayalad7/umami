// Select.tsx — elegir una opción de una lista que se abre («Sección», «Estación», «Perfil de impuestos»).

import {
  Button as AriaButton,
  FieldError,
  Label,
  ListBox,
  ListBoxItem,
  Popover,
  Select as AriaSelect,
  SelectValue,
  Text,
} from 'react-aria-components';
import type { Key } from 'react-aria-components';

import { cx } from './cx';
import { FOCUS_RING } from './focus';
import { Icon } from './icons';
import type { ControlSize } from './TextField';

/** Una opción de {@link Select}. */
export interface SelectOption {
  /** Su id (lo que recibe `onChange`). */
  readonly id: string;
  /** Lo que se lee: «Ceviches», «Barra fría». */
  readonly label: string;
  /** Una línea de ayuda debajo («Archivada», «IVA 16 % incluido»). */
  readonly description?: string;
  /** No se puede elegir (por ejemplo, una sección archivada). */
  readonly isDisabled?: boolean;
}

/** Props de {@link Select}. */
export interface SelectProps {
  /** Qué se elige. OBLIGATORIO, igual que en {@link TextField}. */
  label: string;
  /** Las opciones, en el orden en que se muestran. */
  options: readonly SelectOption[];
  /** El id elegido; `null` si todavía no se elige nada. */
  value: string | null;
  /** Se eligió otra opción. */
  onChange: (id: string) => void;
  /** Lo que dice mientras no hay nada elegido. Por omisión, «Elige una opción». */
  placeholder?: string;
  /** Ayuda debajo. Se oculta mientras hay un error. */
  description?: string;
  /** El error, en español y diciendo qué hacer. Marca el campo como inválido. */
  errorMessage?: string;
  /** Para quién es. Por omisión, `staff` (48 px). */
  size?: ControlSize;
  isDisabled?: boolean;
  /** Clases extra para el contenedor. */
  className?: string;
}

/**
 * Lista desplegable sobre `Select` de React Aria.
 *
 * Cómo funciona: el botón muestra la opción elegida (`SelectValue`); al tocarlo, `Popover` abre la lista (`ListBox`)
 * junto al botón. Con el teclado: las flechas recorren la lista, Enter elige y Esc cierra. Un `<select>` oculto lleva
 * el valor para los formularios y el autocompletado del navegador.
 *
 * Por qué no el `<select>` del navegador: su lista no se puede pintar con los tokens (en el tema de cocina saldría
 * blanca) y cada navegador la dibuja distinto.
 *
 * Concepto — `Key`: React Aria nombra cada opción con una llave (`string | number`). Aquí siempre es el `id` de la
 * opción, así que se convierte a texto con `String(key)` al avisar el cambio.
 */
export function Select({
  label,
  options,
  value,
  onChange,
  placeholder = 'Elige una opción',
  description,
  errorMessage,
  size = 'staff',
  isDisabled,
  className,
}: SelectProps) {
  const invalid = errorMessage !== undefined;
  return (
    <AriaSelect
      value={value}
      onChange={(key: Key | null) => {
        if (key !== null) onChange(String(key));
      }}
      placeholder={placeholder}
      isInvalid={invalid}
      isDisabled={isDisabled}
      disabledKeys={options.filter((o) => o.isDisabled === true).map((o) => o.id)}
      className={cx('group grid gap-1', className)}
    >
      <Label className="text-sm font-semibold text-ink-secondary">{label}</Label>
      <AriaButton
        className={cx(
          FOCUS_RING,
          'flex items-center gap-2 rounded-md border border-border-strong bg-surface-sunken px-3 text-left text-base',
          'text-ink group-data-invalid:border-error data-disabled:opacity-50',
          size === 'staff' ? 'min-h-touch-staff' : 'min-h-touch-customer',
        )}
      >
        <SelectValue className="min-w-0 flex-1 truncate data-placeholder:text-ink-muted" />
        <Icon name="expand" className="shrink-0 text-ink-muted" />
      </AriaButton>
      {!invalid && description !== undefined && (
        <Text slot="description" className="text-sm text-ink-muted">
          {description}
        </Text>
      )}
      <FieldError className="flex items-center gap-1 text-sm font-semibold text-error-text">
        <Icon name="error" size={16} />
        {errorMessage}
      </FieldError>
      {/* La lista abierta: tan ancha como el botón (--trigger-width lo pone React Aria). */}
      <Popover className="w-(--trigger-width) overflow-auto rounded-md border border-border-subtle bg-surface-overlay shadow-md">
        <ListBox className="grid p-1 outline-none">
          {options.map((o) => (
            <ListBoxItem
              key={o.id}
              id={o.id}
              textValue={o.label}
              className={cx(
                FOCUS_RING,
                'grid cursor-default rounded-sm px-3 py-2 text-base text-ink',
                'data-disabled:opacity-50 data-focused:bg-surface-sunken data-selected:font-semibold',
                size === 'staff' ? 'min-h-touch-staff' : 'min-h-touch-customer',
              )}
            >
              <Text slot="label">{o.label}</Text>
              {o.description !== undefined && (
                <Text slot="description" className="text-sm text-ink-muted">
                  {o.description}
                </Text>
              )}
            </ListBoxItem>
          ))}
        </ListBox>
      </Popover>
    </AriaSelect>
  );
}
