// Choice.tsx — opciones elegibles en grupo (tamaño, marisco, picor, forma de pago): `ChoiceGroup` y `Choice`.

import { createContext, useContext, useState } from 'react';
import type { ReactNode } from 'react';
import {
  CheckboxButton,
  CheckboxField,
  CheckboxGroup,
  Label,
  RadioButton,
  RadioField,
  RadioGroup,
  Text,
} from 'react-aria-components';

import { cx } from './cx';
import { FOCUS_RING } from './focus';
import { Icon } from './icons';
import { Money } from './Money';
import type { ControlSize } from './TextField';

/**
 * Cuántas opciones del grupo se pueden elegir: `single` (una, como el tamaño) o `multiple` (varias, como los
 * extras o los canales donde se vende un platillo).
 */
export type ChoiceSelectionMode = 'single' | 'multiple';

/**
 * Lo que el grupo le dice a cada opción: si es de una o de varias, y su tamaño.
 *
 * Concepto de React — contexto (`createContext` y `useContext`): un valor que un componente «pone» para todos los
 * que están adentro, a cualquier profundidad, sin pasarlo de prop en prop. Aquí `ChoiceGroup` lo pone y cada
 * `Choice` lo lee para saber si se pinta como opción única (radio) o múltiple (casilla).
 */
const GroupContext = createContext<{ mode: ChoiceSelectionMode; size: ControlSize }>({
  mode: 'single',
  size: 'staff',
});

/** Props de {@link ChoiceGroup}. */
export interface ChoiceGroupProps {
  /** El nombre del grupo («Tamaño», «Formas de pago»). OBLIGATORIO, aunque se oculte con `hideLabel`. */
  label: string;
  /** La regla del grupo, al lado del nombre y en tinta tenue («Obligatorio · elige 1»). */
  description?: string;
  /**
   * Oculta el nombre a la vista y lo deja para el lector de pantalla. Para cuando la pantalla ya lo dice con un
   * título propio justo arriba.
   */
  hideLabel?: boolean;
  /** `single` (por omisión) o `multiple`. */
  selectionMode?: ChoiceSelectionMode;
  /**
   * Solo en `single`: la opción elegida se puede quitar tocándola otra vez, para las preguntas opcionales («¿Con
   * queso? + $10.00»). Las opciones se pintan como casillas, porque un radio no se desmarca, y elegir otra reemplaza a
   * la anterior: nunca quedan dos.
   */
  isClearable?: boolean;
  /**
   * Las opciones elegidas (los `value` de cada {@link Choice}), cuando quien lo usa guarda la elección. Es una lista
   * también en `single` (de cero o un elemento), para que los dos modos se usen igual.
   */
  value?: readonly string[];
  /** Las opciones elegidas al inicio, cuando el grupo guarda la elección por su cuenta. */
  defaultValue?: readonly string[];
  /** Se llama con la elección nueva cada vez que cambia. */
  onChange?: (value: string[]) => void;
  /** Hay que elegir al menos una opción. */
  isRequired?: boolean;
  /** Ninguna opción se puede tocar. */
  isDisabled?: boolean;
  /** Para quién es: `staff` (48 px, por omisión) o `customer` (44 px). */
  size?: ControlSize;
  /** Las opciones: un {@link Choice} por cada una. */
  children: ReactNode;
  /** Clases extra para el contenedor. */
  className?: string;
}

/**
 * Grupo de opciones elegibles, de una o de varias, sobre React Aria Components.
 *
 * Cómo funciona:
 * - En `single` es un `RadioGroup` de React Aria y en `multiple` un `CheckboxGroup`. Los dos se manejan con el
 *   teclado (flechas en el de una, Tab y espacio en el de varias) y el lector de pantalla anuncia el nombre del grupo,
 *   cuántas opciones tiene y cuáles están elegidas.
 * - Hacia afuera los dos modos se usan igual: la elección siempre es una lista de textos (`value`, `onChange`). Por
 *   dentro, el de una opción guarda un texto o `null`; aquí se traduce de un lado al otro.
 * - Con `isClearable`, el de una opción se pinta como casillas para que la elegida se pueda quitar; elegir otra
 *   reemplaza a la anterior.
 *
 * Por qué así: así se arman los modificadores de un platillo, que vienen de la API como grupos de una o de varias
 * opciones (`@umami/domain` decide cuáles se ofrecen); la pantalla solo elige el modo.
 *
 * @example
 * <ChoiceGroup label="Tamaño" description="Obligatorio · elige 1" defaultValue={['half']}>
 *   <Choice value="half" label="Medio kilo" />
 *   <Choice value="kilo" label="Kilo" extraCents={25000} />
 * </ChoiceGroup>
 */
export function ChoiceGroup({
  label,
  description,
  hideLabel = false,
  selectionMode = 'single',
  isClearable = false,
  value,
  defaultValue,
  onChange,
  isRequired,
  isDisabled,
  size = 'staff',
  children,
  className,
}: ChoiceGroupProps) {
  // De una que se puede quitar: por dentro son casillas que guardan cuál está elegida (si quien lo usa no la guarda),
  // para saber cuál es la nueva cuando se toca otra.
  const clearable = selectionMode === 'single' && isClearable;
  const [own, setOwn] = useState<readonly string[]>(defaultValue ?? []);
  const current = value ?? own;
  const pickOne = (ids: string[]) => {
    // Al tocar otra opción, la casilla agrega la nueva a la elegida: se queda solo la nueva. Al tocar la elegida, la
    // lista queda vacía.
    const next = ids.length > 1 ? ids.filter((id) => !current.includes(id)) : ids;
    if (value === undefined) setOwn(next);
    onChange?.(next);
  };
  // El encabezado y las opciones son iguales en los dos modos; solo cambia el componente de React Aria que los envuelve.
  const content = (
    <>
      <div className={cx('flex items-baseline justify-between gap-3', hideLabel && 'sr-only')}>
        <Label className="text-lg font-bold">{label}</Label>
        {description !== undefined && (
          <Text slot="description" className="text-sm text-ink-muted">
            {description}
          </Text>
        )}
      </div>
      <div className="flex flex-wrap gap-2">{children}</div>
    </>
  );
  const groupClass = cx('grid gap-2', className);
  return (
    <GroupContext.Provider value={{ mode: clearable ? 'multiple' : selectionMode, size }}>
      {selectionMode === 'single' && !clearable ? (
        <RadioGroup
          className={groupClass}
          // De la lista de afuera al texto (o null) de adentro, y de regreso.
          value={value === undefined ? undefined : (value[0] ?? null)}
          defaultValue={defaultValue === undefined ? undefined : (defaultValue[0] ?? null)}
          onChange={(v) => onChange?.([v])}
          isRequired={isRequired}
          isDisabled={isDisabled}
          orientation="horizontal"
        >
          {content}
        </RadioGroup>
      ) : (
        <CheckboxGroup
          className={groupClass}
          // CheckboxGroup pide listas que pueda cambiar; se pasa una copia para no tocar la de afuera.
          value={clearable ? [...current] : value === undefined ? undefined : [...value]}
          defaultValue={clearable || defaultValue === undefined ? undefined : [...defaultValue]}
          onChange={clearable ? pickOne : onChange}
          isRequired={isRequired}
          isDisabled={isDisabled}
        >
          {content}
        </CheckboxGroup>
      )}
    </GroupContext.Provider>
  );
}

/** Props de {@link Choice}. */
export interface ChoiceProps {
  /** Lo que identifica a la opción dentro del grupo (por ejemplo, el id de la opción del menú). */
  value: string;
  /** Lo que lee la persona («Medio kilo», «Tarjeta»). */
  label: string;
  /** Lo que suma la opción al precio, en centavos; se muestra como «+ $25.00». */
  extraCents?: number;
  /** Esta opción no se puede tocar (por ejemplo, no tiene precio con lo elegido). */
  isDisabled?: boolean;
  /**
   * Agotada por hoy: no se puede tocar y lo dice con ícono y la palabra «Agotado» (nunca solo con color ni con
   * transparencia, `ux/pantallas.md` regla 7). El lector de pantalla lee «Pulpo Agotado».
   */
  soldOut?: boolean;
}

/**
 * Una opción de un {@link ChoiceGroup}: elegida se ve con borde y fondo de acento, en negritas y con una palomita.
 *
 * Cómo funciona: se pinta como opción única (`RadioField`) o como casilla (`CheckboxField`) de React Aria según el
 * modo del grupo (lo lee del contexto). React Aria esconde el control nativo y deja el que se ve; pone `data-selected` cuando está elegida y
 * Tailwind cambia el estilo con `data-selected:`.
 *
 * Por qué así: elegida no se comunica solo con color (la palomita y las negritas también lo dicen). El precio extra
 * llega calculado; la opción no suma nada.
 */
export function Choice({ value, label, extraCents, isDisabled, soldOut = false }: ChoiceProps) {
  const { mode, size } = useContext(GroupContext);
  const className = cx(
    'inline-flex cursor-pointer items-center gap-2 rounded-md border border-border-strong px-3 text-base text-ink',
    'data-selected:border-accent data-selected:bg-accent-subtle data-selected:font-semibold',
    'data-hovered:bg-surface-sunken data-selected:data-hovered:bg-accent-subtle',
    // Deshabilitada: fondo hundido y tinta secundaria, que se siguen leyendo (una opacidad bajaría el contraste).
    'data-disabled:cursor-not-allowed data-disabled:border-border-subtle data-disabled:bg-surface-sunken data-disabled:text-ink-secondary',
    size === 'staff' ? 'min-h-touch-staff' : 'min-h-touch-customer',
    FOCUS_RING,
  );
  // Concepto — función como `children` («render prop»): React Aria la llama con el estado de la opción
  // (`isSelected`…) y pinta lo que devuelve. Así la palomita aparece solo cuando está elegida.
  const children = ({ isSelected }: { isSelected: boolean }) => (
    <>
      {isSelected && <Icon name="ready" size={18} className="text-accent-text" />}
      {label}
      {/* Un espacio de texto: sin él, el lector de pantalla leería «PulpoAgotado» (el `gap` de CSS separa a la vista,
          no en el nombre). En un contenedor flex un espacio suelto no se dibuja. */}
      {soldOut || (extraCents !== undefined && extraCents !== 0) ? ' ' : null}
      {soldOut ? (
        <span className="inline-flex items-center gap-1 text-sm font-semibold">
          <Icon name="warning" size={16} />
          Agotado
        </span>
      ) : (
        extraCents !== undefined &&
        extraCents !== 0 && (
          <span className="font-normal text-sm text-ink-secondary">
            + <Money cents={extraCents} />
          </span>
        )
      )}
    </>
  );
  // React Aria separa cada opción en dos piezas: el «campo» (`RadioField`, `CheckboxField`), que lleva el valor y si
  // está deshabilitada, y el «botón» (`RadioButton`, `CheckboxButton`), que es lo que se toca y se ve.
  return mode === 'single' ? (
    <RadioField value={value} isDisabled={isDisabled === true || soldOut} className="flex">
      <RadioButton className={className}>{children}</RadioButton>
    </RadioField>
  ) : (
    <CheckboxField value={value} isDisabled={isDisabled === true || soldOut} className="flex">
      <CheckboxButton className={className}>{children}</CheckboxButton>
    </CheckboxField>
  );
}
