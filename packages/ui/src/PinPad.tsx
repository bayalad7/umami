// PinPad.tsx — el teclado del PIN para las tablets y pantallas de la sucursal (CU-023).

import type { KeyboardEvent } from 'react';

import { Button, IconButton } from './Button';
import { cx } from './cx';
import { FOCUS_RING_NATIVE } from './focus';
import { Icon } from './icons';

/** Props de {@link PinPad}. */
export interface PinPadProps {
  /** Qué PIN se escribe («PIN de Lupe», «PIN nuevo»). OBLIGATORIO: nombra al teclado para el lector de pantalla. */
  label: string;
  /** Los números escritos hasta ahora, como texto (para no perder los ceros a la izquierda). */
  value: string;
  /** Se llama con el valor nuevo cada vez que se toca un número o se borra. */
  onChange: (value: string) => void;
  /** Se llama al tocar el botón de enviar (solo se puede con al menos `minLength` números). */
  onSubmit: () => void;
  /** El texto del botón de enviar: verbo + objeto («Entrar», «Cambiar PIN»). Por omisión, «Entrar». */
  submitLabel?: string;
  /** Cuántos números como mínimo. Por omisión, 4 (CU-023). */
  minLength?: number;
  /** Cuántos números como máximo. Por omisión, 6 (CU-023). */
  maxLength?: number;
  /** El error, en español y diciendo qué hacer («PIN incorrecto. Vuelve a intentarlo.»). */
  errorMessage?: string;
  /** Mientras se revisa el PIN: el botón de enviar gira e ignora más toques. */
  isPending?: boolean;
  /** Todo el teclado deshabilitado (por ejemplo, un PIN bloqueado). */
  isDisabled?: boolean;
  /** Clases extra para el contenedor. */
  className?: string;
}

/** Los números del teclado, en el orden de un teléfono: 1 2 3 arriba. */
const DIGITS = ['1', '2', '3', '4', '5', '6', '7', '8', '9'] as const;

/** Las clases de una tecla de número: grande, con cifras tabulares, y nunca menos de 48 px (`size="staff"`). */
const KEY = 'min-h-16 text-2xl';

/**
 * Teclado numérico para escribir un PIN de 4 a 6 números.
 *
 * Cómo funciona:
 * - Es **controlado**: quien lo usa guarda el valor (`value`) y lo cambia en `onChange`. Así la pantalla decide cuándo
 *   borrarlo (después de un PIN equivocado, por ejemplo).
 * - Arriba muestra un punto por cada lugar: lleno si ya se escribió, vacío si no. **Nunca muestra los números**: en una
 *   tablet compartida, cualquiera que pase vería el PIN. Para el lector de pantalla dice «3 de 6 números».
 * - Las teclas son {@link Button} de React Aria (toque, ratón y teclado). Con el foco dentro del teclado también se
 *   puede escribir con un teclado físico: los números agregan y la tecla de retroceso borra.
 * - Enviar se habilita con `minLength` números; al llegar a `maxLength` ya no agrega más.
 *
 * Por qué así: el personal lo usa de pie, con prisa y a veces con las manos húmedas: teclas de 64 px de alto (más que
 * los 48 px mínimos, ADR-0010), separadas, y el error con ícono y texto, no solo con color.
 *
 * @example
 * <PinPad label="PIN de Lupe" value={pin} onChange={setPin} onSubmit={entrar} isPending={entrando} />
 */
export function PinPad({
  label,
  value,
  onChange,
  onSubmit,
  submitLabel = 'Entrar',
  minLength = 4,
  maxLength = 6,
  errorMessage,
  isPending = false,
  isDisabled = false,
  className,
}: PinPadProps) {
  const full = value.length >= maxLength;
  const add = (digit: string) => {
    if (!full) {
      onChange(value + digit);
    }
  };
  const removeLast = () => {
    onChange(value.slice(0, -1));
  };

  /** El teclado físico: un número agrega y el retroceso borra. Enter lo maneja el botón que tenga el foco. */
  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (isDisabled || isPending) {
      return;
    }
    if (/^[0-9]$/.test(event.key)) {
      event.preventDefault();
      add(event.key);
    } else if (event.key === 'Backspace') {
      event.preventDefault();
      removeLast();
    }
  };

  const keysDisabled = isDisabled || isPending;

  return (
    // role="group" con su etiqueta: el lector de pantalla anuncia «PIN de Lupe, grupo» al entrar. tabIndex={0} deja
    // enfocar el teclado completo para escribir con un teclado físico.
    <div
      role="group"
      aria-label={label}
      tabIndex={0}
      onKeyDown={onKeyDown}
      className={cx('grid gap-4 rounded-lg', FOCUS_RING_NATIVE, className)}
    >
      <div className="flex justify-center gap-3" aria-hidden="true">
        {/* Array.from({ length }) crea una lista de `maxLength` lugares para pintar un punto por cada uno. */}
        {Array.from({ length: maxLength }, (_, index) => (
          <span
            key={index}
            className={cx(
              'size-4 rounded-full border-2 border-ink',
              index < value.length ? 'bg-ink' : 'bg-transparent',
            )}
          />
        ))}
      </div>
      {/* sr-only: invisible en pantalla, pero el lector la lee cada vez que cambia (aria-live). */}
      <p className="sr-only" aria-live="polite">
        {value.length} de {maxLength} números
      </p>

      {errorMessage === undefined ? null : (
        <p role="alert" className="flex items-center justify-center gap-2 text-error-text">
          <Icon name="error" />
          {errorMessage}
        </p>
      )}

      <div className="grid grid-cols-3 gap-2">
        {DIGITS.map((digit) => (
          <Button
            key={digit}
            variant="secondary"
            className={KEY}
            isDisabled={keysDisabled || full}
            onPress={() => {
              add(digit);
            }}
          >
            {digit}
          </Button>
        ))}
        <IconButton
          icon="backspace"
          label="Borrar un número"
          variant="ghost"
          className={KEY}
          isDisabled={keysDisabled || value === ''}
          onPress={removeLast}
        />
        <Button
          variant="secondary"
          className={KEY}
          isDisabled={keysDisabled || full}
          onPress={() => {
            add('0');
          }}
        >
          0
        </Button>
        <IconButton
          icon="close"
          label="Borrar todo"
          variant="ghost"
          className={KEY}
          isDisabled={keysDisabled || value === ''}
          onPress={() => {
            onChange('');
          }}
        />
      </div>

      <Button
        className="w-full"
        isPending={isPending}
        isDisabled={isDisabled || value.length < minLength}
        onPress={onSubmit}
      >
        {submitLabel}
      </Button>
    </div>
  );
}
