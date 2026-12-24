// money.ts — dinero en centavos (ADR-0012): cómo se escribe en pantalla (formatMoney) y cómo se desglosa el IVA de un
// importe con IVA incluido (taxBreakdown). Vivía en @umami/ui (sesión 0.2.4); desde la 1.3.3 está aquí porque es lógica
// sin pantalla que también usará la app móvil, y @umami/ui lo vuelve a exportar.

/**
 * Espacio que no se parte (U+00A0). Separa los miles: `$1 250.00`.
 *
 * Por qué no un espacio normal: el navegador podría cortar la línea entre «$1» y «250.00». Este espacio lo impide.
 */
const NBSP = ' ';

/** Signo menos tipográfico (U+2212), más ancho y legible que el guion «-». */
const MINUS = '−';

/**
 * Convierte centavos en el texto que se muestra: `125000` → `$1 250.00`.
 *
 * Cómo funciona:
 * 1. Comprueba que `cents` sea un entero seguro (ADR-0012: el dinero viaja en centavos enteros, nunca con decimales).
 * 2. Separa pesos y centavos con aritmética de enteros (`Math.trunc` y `%`), sin pasar por decimales.
 * 3. Agrupa los pesos de tres en tres con un espacio que no se parte y pone el signo menos si hace falta.
 *
 * Por qué así: el formato de México que usa Umami (`ux/sistema-diseno.md`) no es exactamente el de
 * `Intl.NumberFormat('es-MX')` (que usa coma para los miles); escribirlo a mano deja el resultado igual en todos los
 * navegadores y en Node.
 *
 * @param cents Cantidad en centavos, entera (por ejemplo `125000` para mil doscientos cincuenta pesos).
 * @returns El texto con signo de pesos, miles separados por espacio y dos decimales.
 * @throws {RangeError} Si `cents` no es un entero seguro: es un error del programa (alguien pasó pesos con
 *   decimales o un cálculo con `float`), y es mejor verlo en las pruebas que mostrar un importe equivocado.
 *
 * Concepto — `number`: en TypeScript (y JavaScript) todos los números son del mismo tipo. Un entero es «seguro»
 * hasta 2^53 − 1 (unos 90 billones de pesos en centavos), más que suficiente para un restaurante.
 */
export function formatMoney(cents: number): string {
  if (!Number.isSafeInteger(cents)) {
    throw new RangeError(`formatMoney espera centavos enteros; recibió ${String(cents)}`);
  }
  // Math.abs quita el signo; se guarda aparte para ponerlo al final.
  const negative = cents < 0;
  const abs = Math.abs(cents);
  // Pesos y centavos con aritmética entera: 125000 → 1250 pesos y 0 centavos.
  const pesos = Math.trunc(abs / 100);
  const centavos = abs % 100;
  // Agrupar miles: la expresión regular pone el espacio antes de cada grupo de tres cifras contado desde la derecha.
  const grouped = String(pesos).replace(/\B(?=(\d{3})+(?!\d))/g, NBSP);
  // padStart(2, '0'): 5 centavos se escribe «05».
  const text = `$${grouped}.${String(centavos).padStart(2, '0')}`;
  return negative ? `${MINUS}${text}` : text;
}

/** El desglose de un importe con IVA incluido: base + impuesto = total, siempre. */
export interface TaxBreakdown {
  /** La base (el importe sin el impuesto), en centavos. */
  readonly baseCents: number;
  /** El impuesto trasladado, en centavos: lo que falta de la base al total. */
  readonly taxCents: number;
}

/**
 * Desglosa un importe con IVA incluido en base e impuesto (ADR-0012), con la misma regla que el servidor
 * (`money.TaxBreakdown` en Go) y que la calculadora de referencia (`contracts/examples/pricing/price-calculator.mjs`):
 *
 *   base = total × 10 000 / (10 000 + tasa), redondeada al centavo con «mitad hacia arriba»;  impuesto = total − base.
 *
 * Por qué así: todo es aritmética de enteros (nada de `0.16 * total`, que en punto flotante da décimas de centavo) y la
 * suma de las partes es siempre el total. La regla se confirma con el PAC en la sesión 3.1 (P-041).
 *
 * @param totalCents El importe con IVA incluido, en centavos (entero, cero o más).
 * @param rateBps La tasa en puntos base: 1600 = 16 %.
 * @throws {RangeError} Si los datos no son enteros, son negativos o el cálculo se sale de los enteros seguros.
 */
export function taxBreakdown(totalCents: number, rateBps: number): TaxBreakdown {
  if (
    !Number.isSafeInteger(totalCents) ||
    totalCents < 0 ||
    !Number.isSafeInteger(rateBps) ||
    rateBps < 0
  ) {
    throw new RangeError(
      `taxBreakdown espera centavos y puntos base enteros; recibió ${String(totalCents)} y ${String(rateBps)}`,
    );
  }
  const numerator = totalCents * 10_000; // total × 10 000 (el «_» solo separa cifras para leerlas)
  if (!Number.isSafeInteger(2 * numerator)) {
    throw new RangeError(`taxBreakdown: el total ${String(totalCents)} es demasiado grande`);
  }
  const denominator = 10_000 + rateBps;
  // Mitad hacia arriba con enteros: floor((2n + d) / 2d).
  const baseCents = Math.floor((2 * numerator + denominator) / (2 * denominator));
  return { baseCents, taxCents: totalCents - baseCents };
}

/**
 * Lee un importe que escribió una persona y lo convierte en centavos: `'230.50'` → `23050`. Es lo contrario de
 * `formatMoney`, y acepta también lo que esta escribe (`'$1 250.00'` → `125000`).
 *
 * Qué acepta:
 * - pesos sin decimales (`'230'`), con uno (`'230.5'` = 230 pesos 50 centavos) o con dos (`'230.05'`); el punto puede ir
 *   sin decimales (`'230.'`) o sin pesos (`'.50'`);
 * - el signo de pesos al principio y espacios en cualquier lugar (también el que no se parte, U+00A0);
 * - comas de miles solo bien puestas, de tres en tres (`'1,250.00'`). `'1,5'` no se adivina: en México la coma no
 *   separa decimales, y tomarla como miles daría mil cinco pesos.
 *
 * Qué rechaza (devuelve `null`): un texto vacío, letras, más de dos decimales, negativos y cantidades que no caben en
 * un entero seguro. Quien llama decide el mensaje («Escribe el precio en pesos, por ejemplo 230.50»).
 *
 * Cómo funciona: nunca convierte el texto a un número con decimales. Separa los pesos y los centavos como texto y los
 * junta con aritmética de enteros: `230.5` en punto flotante es exacto, pero `0.1 + 0.2` no lo es, y con dinero un
 * centavo de diferencia ya es un error (ADR-0012).
 *
 * @param text Lo que escribió la persona.
 * @returns Los centavos (un entero cero o mayor), o `null` si el texto no es un importe.
 *
 * Concepto — expresión regular con grupos: `/^(\d*)(?:\.(\d{0,2}))?$/` pide «cifras, y quizá un punto con hasta dos
 * cifras». Los paréntesis guardan lo que coincidió (`match[1]`, los pesos; `match[2]`, los centavos); `(?:…)` agrupa
 * sin guardar.
 */
export function parseMoney(text: string): number | null {
  // Quita el signo de pesos del principio y todos los espacios (\s incluye el que no se parte).
  const compact = text.trim().replace(/^\$/, '').replace(/\s/g, '');
  // Con comas: tienen que ir de tres en tres (1,250 o 12,500,000); después se quitan.
  if (compact.includes(',') && !/^\d{1,3}(?:,\d{3})+(?:\.\d*)?$/.test(compact)) return null;
  const match = /^(\d*)(?:\.(\d{0,2}))?$/.exec(compact.replaceAll(',', ''));
  if (match === null) return null;
  const pesosText = match[1] ?? '';
  const centsText = match[2] ?? '';
  if (pesosText === '' && centsText === '') return null; // «», «.» o «$»: no dice cuánto.
  // padEnd: un solo decimal son decenas de centavos («.5» = 50 centavos).
  const cents = Number(pesosText || '0') * 100 + Number(centsText.padEnd(2, '0'));
  return Number.isSafeInteger(cents) ? cents : null;
}

/**
 * El texto con el que un campo de precio muestra un importe para editarlo: `125000` → `'1250.00'`. Sin signo de pesos
 * ni separador de miles, para que se pueda corregir cifra por cifra; `parseMoney` lo lee de vuelta igual.
 *
 * @throws {RangeError} Si `cents` no es un entero seguro de cero o más (un precio nunca es negativo).
 */
export function formatMoneyInput(cents: number): string {
  if (!Number.isSafeInteger(cents) || cents < 0) {
    throw new RangeError(
      `formatMoneyInput espera centavos enteros de cero o más; recibió ${String(cents)}`,
    );
  }
  return `${String(Math.trunc(cents / 100))}.${String(cents % 100).padStart(2, '0')}`;
}
