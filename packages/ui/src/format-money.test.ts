// Pruebas del formato de dinero (ADR-0012 y ux/sistema-diseno.md: «$1 250.00»).

import { describe, expect, it } from 'vitest';

import { formatMoney } from './format-money';

/** El espacio que no se parte entre miles (U+00A0), para escribir los casos esperados de forma legible. */
const S = ' ';

describe('formatMoney', () => {
  // Prueba de tabla: cada fila es [centavos, texto esperado, qué se comprueba].
  // `it.each` corre la misma prueba una vez por fila; `$2` en el nombre se reemplaza por la columna 3.
  it.each([
    [0, '$0.00', 'cero'],
    [1, '$0.01', 'un centavo lleva cero a la izquierda'],
    [5, '$0.05', 'centavos de una cifra'],
    [100, '$1.00', 'un peso'],
    [18500, '$185.00', 'un platillo'],
    [99999, '$999.99', 'justo antes de los miles'],
    [100000, `$1${S}000.00`, 'mil pesos lleva separador'],
    [125000, `$1${S}250.00`, 'el ejemplo del sistema de diseño'],
    [123456789, `$1${S}234${S}567.89`, 'millones: un separador por grupo'],
    [-35000, `−$350.00`, 'negativo con signo menos tipográfico (reembolso)'],
  ])('formatMoney(%i) muestra %s: %s', (cents, expected) => {
    expect(formatMoney(cents)).toBe(expected);
  });

  // Prueba de tabla de errores: valores que no son centavos enteros son un error del programa.
  it.each([
    [12.5, 'pesos con decimales en lugar de centavos'],
    [Number.NaN, 'un cálculo que salió mal'],
    [Number.POSITIVE_INFINITY, 'infinito'],
    [2 ** 53, 'fuera del rango de enteros seguros'],
  ])('formatMoney(%s) lanza RangeError: %s', (cents) => {
    expect(() => formatMoney(cents)).toThrow(RangeError);
  });
});
