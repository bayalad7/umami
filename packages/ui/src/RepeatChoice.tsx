// RepeatChoice.tsx — opciones que se pueden elegir varias veces («3 tacos: 2 de pastor y 1 de suadero»):
// `RepeatChoiceGroup` y `RepeatChoice`.

import { createContext, useContext, useId } from 'react';
import type { ReactNode } from 'react';

import { cx } from './cx';
import { Icon } from './icons';
import { Money } from './Money';
import { Stepper } from './Stepper';
import type { ControlSize } from './TextField';

/**
 * Lo que el grupo le pasa a cada opción: cuántas lleva cada una, cuántas faltan para el máximo y cómo cambiar una.
 * `null` fuera de un grupo: una {@link RepeatChoice} suelta no tiene sentido y lo dice con un error claro.
 */
interface RepeatContextValue {
  /** Cuántas veces está elegida cada opción, por su `value`. */
  readonly counts: ReadonlyMap<string, number>;
  /** Cuántas se pueden agregar todavía en todo el grupo (el máximo menos las elegidas). */
  readonly remaining: number;
  /** Pone la opción `option` en `count` veces. */
  readonly setCount: (option: string, count: number) => void;
  readonly size: ControlSize;
  readonly isDisabled: boolean;
}

const RepeatContext = createContext<RepeatContextValue | null>(null);

/** Props de {@link RepeatChoiceGroup}. */
export interface RepeatChoiceGroupProps {
  /** El nombre del grupo («Tacos (3)»). OBLIGATORIO: nombra al grupo para el lector de pantalla. */
  label: string;
  /** La regla del grupo, al lado del nombre y en tinta tenue («Elige 3 · puedes repetir»). */
  description?: string;
  /** Cuántas opciones se pueden elegir en total, contando las repetidas. */
  max: number;
  /**
   * Lo elegido: el `value` de cada opción, repetido tantas veces como se eligió (`['pastor', 'pastor', 'suadero']`).
   * Es la misma forma con que `@umami/domain` y la API reciben las respuestas de un grupo que permite repetir.
   */
  value: readonly string[];
  /** Se llama con la lista nueva cada vez que cambia un contador. */
  onChange: (value: string[]) => void;
  /** Para quién es: `staff` (48 px, por omisión) o `customer` (44 px). */
  size?: ControlSize;
  /** Ningún contador se puede tocar. */
  isDisabled?: boolean;
  /** Las opciones: una {@link RepeatChoice} por cada una. */
  children: ReactNode;
  /** Clases extra para el contenedor. */
  className?: string;
}

/**
 * Grupo de opciones que se pueden repetir: cada opción tiene su contador (− número +) y entre todas no pasan de `max`.
 * Es lo que se usa en una pregunta con `allow_repeats` (el combo taquero: «3 tacos, de los que quieras»).
 *
 * Cómo funciona:
 * - Lo elegido es una lista con repetidos (`value`); el grupo cuenta cuántas veces sale cada opción y se lo pasa a cada
 *   {@link RepeatChoice} por contexto, junto con cuántas faltan para el máximo.
 * - Cada contador es un {@link Stepper} que va de 0 a lo que ya tiene más lo que falta: al llegar al máximo del grupo,
 *   todos los botones de «Agregar uno» se apagan solos, y los de «Quitar uno» siguen funcionando.
 * - El grupo es un `role="group"` con nombre y descripción, y dice «Llevas 2 de 3» en una región `aria-live`: el lector
 *   de pantalla lo anuncia cada vez que cambia, sin mover el foco.
 *
 * Por qué así y no casillas: una casilla solo dice sí o no; «2 de pastor» necesita un número. Y por qué un contador
 * por opción y no repetir la opción en la lista: se ve de un vistazo cuántas lleva cada una y se corrige con un toque.
 *
 * @example
 * <RepeatChoiceGroup label="Tacos (3)" description="Elige 3 · puedes repetir" max={3} value={tacos} onChange={setTacos}>
 *   <RepeatChoice value="pastor" label="Pastor" />
 *   <RepeatChoice value="bistec" label="Bistec" extraCents={1000} />
 * </RepeatChoiceGroup>
 */
export function RepeatChoiceGroup({
  label,
  description,
  max,
  value,
  onChange,
  size = 'staff',
  isDisabled = false,
  children,
  className,
}: RepeatChoiceGroupProps) {
  // Concepto de React — `useId`: un id único y estable para conectar el grupo con su nombre y su descripción
  // (`aria-labelledby`, `aria-describedby`) sin inventar ids que choquen si hay dos grupos en la pantalla.
  const labelId = useId();
  const descriptionId = useId();

  const counts = new Map<string, number>();
  for (const option of value) counts.set(option, (counts.get(option) ?? 0) + 1);
  const remaining = Math.max(0, max - value.length);

  const setCount = (option: string, count: number) => {
    const current = counts.get(option) ?? 0;
    if (count === current) return;
    if (count > current) {
      // Agregar: las nuevas van al final. El orden no cambia el precio (las reglas cuentan, no miran el orden).
      onChange([...value, ...Array.from({ length: count - current }, () => option)]);
      return;
    }
    // Quitar: se quitan las últimas de esa opción y las demás se quedan como estaban.
    let toRemove = current - count;
    const next = [...value];
    for (let i = next.length - 1; i >= 0 && toRemove > 0; i--) {
      if (next[i] === option) {
        next.splice(i, 1);
        toRemove--;
      }
    }
    onChange(next);
  };

  return (
    <RepeatContext.Provider value={{ counts, remaining, setCount, size, isDisabled }}>
      <div
        role="group"
        aria-labelledby={labelId}
        aria-describedby={description === undefined ? undefined : descriptionId}
        className={cx('grid gap-2', className)}
      >
        <div className="flex items-baseline justify-between gap-3">
          <span id={labelId} className="text-lg font-bold">
            {label}
          </span>
          {description !== undefined && (
            <span id={descriptionId} className="text-sm text-ink-muted">
              {description}
            </span>
          )}
        </div>
        <div className="grid gap-2">{children}</div>
        {/* `aria-live="polite"`: el lector de pantalla lee el cambio cuando termina lo que estaba diciendo. */}
        <p aria-live="polite" className="text-sm font-semibold text-ink-secondary">
          Llevas {value.length} de {max}
        </p>
      </div>
    </RepeatContext.Provider>
  );
}

/** Props de {@link RepeatChoice}. */
export interface RepeatChoiceProps {
  /** Lo que identifica a la opción dentro del grupo (por ejemplo, el id de la opción del menú). */
  value: string;
  /** Lo que lee la persona («Pastor»). También nombra a su contador para el lector de pantalla. */
  label: string;
  /** Lo que suma cada una al precio, en centavos; se muestra como «+ $10.00». */
  extraCents?: number;
  /**
   * Si se puede agregar una más con lo elegido hasta ahora (por omisión, sí). En `false`, su «Agregar uno» se apaga,
   * pero se puede quitar lo que ya lleva. Lo decide quien usa el grupo (por ejemplo, con `offeredOptions` de
   * `@umami/domain`).
   */
  canAdd?: boolean;
  /** Agotada por hoy: se dice con texto e ícono, con fondo hundido (nunca solo con color ni transparencia). */
  soldOut?: boolean;
}

/**
 * Una opción de un {@link RepeatChoiceGroup}: su nombre, su recargo y su contador.
 *
 * Cómo funciona: lee del grupo cuántas lleva y cuántas faltan, y pinta un {@link Stepper} de 0 a `lleva + faltan` (o
 * solo hasta `lleva` si no se puede agregar o está agotada). El recargo o «Agotado por hoy» van como descripción del
 * contador: el lector de pantalla dice «Bistec, más 10 pesos» al llegar a él.
 */
export function RepeatChoice({
  value,
  label,
  extraCents,
  canAdd = true,
  soldOut = false,
}: RepeatChoiceProps) {
  const group = useContext(RepeatContext);
  if (group === null) throw new Error('RepeatChoice va dentro de un RepeatChoiceGroup');
  const count = group.counts.get(value) ?? 0;
  const max = count + (canAdd && !soldOut ? group.remaining : 0);

  let description: ReactNode;
  if (soldOut) {
    description = (
      <span className="inline-flex items-center gap-1 font-semibold">
        <Icon name="warning" size={16} />
        Agotado por hoy
      </span>
    );
  } else if (extraCents !== undefined && extraCents !== 0) {
    description = (
      <>
        + <Money cents={extraCents} />
      </>
    );
  }

  return (
    <Stepper
      label={label}
      description={description}
      strongLabel
      size={group.size}
      minValue={0}
      maxValue={max}
      value={count}
      // Si la persona borra el número y sale del campo, React Aria manda NaN: cuenta como 0.
      onChange={(n) => {
        group.setCount(value, Number.isNaN(n) ? 0 : n);
      }}
      isDisabled={group.isDisabled}
      className={cx(
        'rounded-md border border-border-subtle px-3 py-2',
        soldOut ? 'bg-surface-sunken text-ink-secondary' : 'bg-surface-raised',
      )}
    />
  );
}
