// format-money.ts — formato de dinero para mostrar en pantalla (ADR-0012). No calcula precios: solo los escribe.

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
