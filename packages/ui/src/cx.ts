// cx.ts — une nombres de clases de CSS. Es el primer archivo de TypeScript del proyecto: aquí se explican los
// conceptos básicos la primera vez que aparecen.

/**
 * Lo que `cx` acepta como cada argumento: un texto con clases, o un valor «vacío» que se ignora.
 *
 * Concepto — `type` y uniones (`|`): `type` le pone nombre a un tipo. `string | false | null | undefined` es una
 * UNIÓN: el valor puede ser cualquiera de esos tipos. Sirve para escribir `cx('base', activo && 'activo')`: si
 * `activo` es `false`, la expresión vale `false` y se ignora.
 */
export type ClassValue = string | false | null | undefined;

/**
 * Une clases de CSS en un solo texto, saltándose las vacías.
 *
 * Cómo funciona: `cx('a', false, 'b', undefined)` → `'a b'`.
 *
 * Por qué así: los componentes arman sus clases según sus props (variante, tamaño, estado) y es más legible que
 * concatenar textos a mano. Es una función de cuatro líneas: no amerita una dependencia (CLAUDE.md, ADR-0020).
 * Prettier ordena las clases de Tailwind también dentro de `cx(...)` (`tailwindFunctions` en .prettierrc.json).
 *
 * Conceptos:
 * - `export`: la función se puede usar desde otros archivos con `import { cx } from './cx'`.
 * - `...values: ClassValue[]`: parámetro «rest»; recibe cualquier número de argumentos y los junta en un arreglo
 *   (`ClassValue[]` = arreglo de ClassValue).
 * - `: string` después de los paréntesis: el tipo de lo que regresa la función.
 * - `(v): v is string => …`: una función flecha que además es un «predicado de tipo»: le dice a TypeScript que,
 *   después del `filter`, el arreglo solo tiene textos.
 */
export function cx(...values: ClassValue[]): string {
  return values.filter((v): v is string => typeof v === 'string' && v.length > 0).join(' ');
}
