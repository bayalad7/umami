// Pruebas del formato de dinero (ADR-0012 y ux/sistema-diseno.md: «$1 250.00»).

import { describe, expect, it } from 'vitest';

import { formatMoney, formatMoneyInput, parseMoney, taxBreakdown } from './money';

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

describe('taxBreakdown', () => {
  it('base + impuesto es el total, también en los bordes de redondeo', () => {
    for (let total = 0; total <= 5_000; total += 1) {
      const { baseCents, taxCents } = taxBreakdown(total, 1600);
      expect(baseCents + taxCents).toBe(total);
    }
  });

  it.each([
    [-1, 1600],
    [10.5, 1600],
    [100, -1],
    [Number.MAX_SAFE_INTEGER, 1600],
  ])('taxBreakdown(%s, %s) lanza RangeError', (total, rate) => {
    expect(() => taxBreakdown(total, rate)).toThrow(RangeError);
  });
});

describe('parseMoney', () => {
  // Lo que una persona escribe en el campo de precio y los centavos que se guardan.
  it.each([
    ['230', 23000, 'pesos sin decimales'],
    ['230.50', 23050, 'con dos decimales'],
    ['230.5', 23050, 'un decimal son decenas de centavos'],
    ['230.05', 23005, 'cinco centavos'],
    ['230.', 23000, 'el punto sin decimales'],
    ['.50', 50, 'sin pesos'],
    ['0', 0, 'cero (un recargo puede ser cero)'],
    ['  $185 ', 18500, 'con signo de pesos y espacios'],
    [`$1${S}250.00`, 125000, 'lo que escribe formatMoney'],
    ['1,250.00', 125000, 'comas de miles bien puestas'],
    ['12,500,000', 1250000000, 'varios grupos de miles'],
    ['0.1', 10, 'sin errores de punto flotante (0.1 + 0.2)'],
    ['90071992547409.91', 9007199254740991, 'el entero seguro más grande'],
  ])('parseMoney(%j) = %i: %s', (text, cents) => {
    expect(parseMoney(text)).toBe(cents);
  });

  // Lo que no es un importe: null, y la pantalla dice cómo escribirlo.
  it.each([
    ['', 'vacío'],
    ['  ', 'solo espacios'],
    ['.', 'solo el punto'],
    ['$', 'solo el signo'],
    ['230.505', 'tres decimales'],
    ['-230', 'negativo'],
    ['−230', 'negativo con signo tipográfico'],
    ['1,5', 'coma como decimal: no se adivina'],
    ['12,50.00', 'comas mal puestas'],
    ['230 pesos', 'letras'],
    ['2.3.0', 'dos puntos'],
    ['1e3', 'notación científica'],
    ['90071992547409.92', 'no cabe en un entero seguro'],
  ])('parseMoney(%j) = null: %s', (text) => {
    expect(parseMoney(text)).toBeNull();
  });

  it('lee de vuelta todo lo que escribe formatMoney', () => {
    for (const cents of [0, 1, 99, 100, 23050, 125000, 123456789]) {
      expect(parseMoney(formatMoney(cents))).toBe(cents);
    }
  });
});

describe('formatMoneyInput', () => {
  it.each([
    [0, '0.00'],
    [5, '0.05'],
    [23050, '230.50'],
    [125000, '1250.00'],
  ])('formatMoneyInput(%i) = %s, y parseMoney lo lee de vuelta', (cents, text) => {
    expect(formatMoneyInput(cents)).toBe(text);
    expect(parseMoney(text)).toBe(cents);
  });

  it.each([-1, 1.5])('formatMoneyInput(%d) es un error del programa', (cents) => {
    expect(() => formatMoneyInput(cents)).toThrow(RangeError);
  });
});
