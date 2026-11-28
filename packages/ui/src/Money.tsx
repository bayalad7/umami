// Money.tsx — muestra un importe. Es el primer componente de React del proyecto: aquí se explican los conceptos de
// React la primera vez que aparecen.
//
// Concepto — archivo .tsx: TypeScript con JSX. JSX es la sintaxis parecida a HTML (`<span>…</span>`) que React
// convierte en elementos de la pantalla.

import { cx } from './cx';
import { formatMoney } from './format-money';

/**
 * Las props (propiedades) que recibe `Money`.
 *
 * Concepto — `interface`: describe la forma de un objeto: qué campos tiene y de qué tipo. Un componente de React
 * recibe un solo objeto con todas sus props.
 * Concepto — `?`: el campo es opcional; si no se pasa, vale `undefined`.
 */
export interface MoneyProps {
  /** Importe en centavos enteros (ADR-0012). `125000` se muestra como `$1 250.00`. */
  cents: number;
  /** Clases extra, por ejemplo el tamaño: `className="text-5xl font-bold"` para el total en caja. */
  className?: string;
}

/**
 * Muestra un importe con el formato de Umami (`$1 250.00`) y cifras tabulares, para que las columnas de números se
 * alineen.
 *
 * Cómo funciona: formatea con {@link formatMoney} y lo pinta en un `<span>` con la clase `tabular-nums` de Tailwind
 * (activa la función «tnum» de la fuente: todas las cifras miden lo mismo).
 *
 * Por qué así: los precios se CALCULAN en el servidor; este componente solo los MUESTRA (CLAUDE.md). Recibe centavos
 * para que nadie le pase pesos con decimales.
 *
 * Si `cents` no es un entero (un error del programa o de la API), NO rompe la pantalla: muestra «—», avisa a los
 * lectores de pantalla que el importe no está disponible y deja el error en la consola. Así una caja en plena hora
 * pico no se queda en blanco por un solo importe malo; {@link formatMoney}, en cambio, sí falla, y las pruebas lo
 * detectan.
 *
 * @example <Money cents={125000} className="text-5xl font-bold" />
 *
 * Conceptos de React:
 * - Un componente es una función que recibe props y regresa lo que se va a ver (JSX).
 * - `{ cents, className }`: desestructuración; saca esos dos campos del objeto de props en variables con su nombre.
 * - Las llaves `{…}` dentro del JSX meten un valor de JavaScript en el HTML.
 * - `className` es el atributo `class` de HTML (en JavaScript «class» es una palabra reservada).
 */
export function Money({ cents, className }: MoneyProps) {
  // Concepto — `let` con tipo: la variable cambia según el resultado de `try`.
  let text: string;
  try {
    text = formatMoney(cents);
  } catch (error) {
    // El error queda registrado para quien desarrolla; la persona que usa la caja ve «—».
    console.error('Money recibió un importe que no es de centavos enteros:', cents, error);
    return (
      <span className={cx('tabular-nums', className)} aria-label="Importe no disponible">
        —
      </span>
    );
  }
  return <span className={cx('tabular-nums', className)}>{text}</span>;
}
