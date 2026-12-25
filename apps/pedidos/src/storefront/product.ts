/**
 * Las reglas sin pantalla de la hoja del platillo (CU-042): qué dice cada pregunta, qué está elegido y qué falta. El
 * precio y lo que se ofrece los calcula `@umami/domain` (`priceItem` y `offeredOptions`), con los mismos casos que el
 * servidor; aquí solo se decide cómo decirlo.
 *
 * @packageDocumentation
 */

import type { ItemPrice } from '@umami/domain';

import type { PublicProduct } from './api';

/** Una pregunta del menú público (marisco, sabor, picor). */
export type PublicGroup = PublicProduct['option_groups'][number];

/** Cuántas respuestas puede tener una nota para la cocina (en caracteres, como los cuenta `TextArea`). */
export const MAX_NOTE_LENGTH = 200;

/**
 * La regla de una pregunta, como se dice junto a su nombre (boceto `cliente-platillo.png`):
 *
 * | Mínimo y máximo | Dice |
 * |---|---|
 * | 1 y 1 | «Elige 1» |
 * | 3 y 3 | «Elige 3» |
 * | 1 y 4 | «Obligatorio · hasta 4» |
 * | 2 y 4 | «Elige de 2 a 4» |
 * | 0 y 1 | «Opcional» |
 * | 0 y 2 | «Opcional · hasta 2» |
 *
 * Si la pregunta deja repetir una respuesta, se agrega «puedes repetir».
 *
 * Por qué «Obligatorio · hasta 4» y no «Elige hasta 4»: «hasta» se lee como «de cero a cuatro», y el cliente se
 * enteraría de que tenía que elegir uno hasta tocar «Agregar al pedido». Así se lee a la par de «Opcional · hasta 2».
 */
export function groupRule(group: Pick<PublicGroup, 'min' | 'max' | 'allow_repeats'>): string {
  const { min, max } = group;
  let rule: string;
  if (min === 0) rule = max === 1 ? 'Opcional' : `Opcional · hasta ${String(max)}`;
  else if (min === max) rule = `Elige ${String(max)}`;
  else if (min === 1) rule = `Obligatorio · hasta ${String(max)}`;
  else rule = `Elige de ${String(min)} a ${String(max)}`;
  return group.allow_repeats ? `${rule} · puedes repetir` : rule;
}

/**
 * El nombre de la pregunta de la presentación: «Tamaño» si todas son tamaños (½ litro, litro, kilo), si no
 * «Presentación» (sencilla, con camarón).
 */
export function variantQuestion(product: PublicProduct): string {
  return product.variants.every((v) => v.unit === 'size') ? 'Tamaño' : 'Presentación';
}

/** Las preguntas que se hacen en una presentación (las que no dicen a cuáles aplican se hacen en todas). */
export function groupsFor(product: PublicProduct, variantId: string): PublicGroup[] {
  return product.option_groups.filter(
    (g) => g.variant_ids === null || g.variant_ids.includes(variantId),
  );
}

/**
 * Lo elegido en cada pregunta de la presentación: lo que tocó el cliente o, si no ha tocado esa pregunta, su respuesta
 * por omisión (como el picor «Sin picante» del ceviche). Las preguntas de otras presentaciones no cuentan: al cambiar
 * de tamaño, lo que se eligió en una pregunta que ya no aplica no viaja con el platillo.
 *
 * Lo agotado nunca cuenta como elegido: si una respuesta se agota con la hoja abierta (la página se actualiza sola cada
 * minuto) o la respuesta por omisión está agotada, se quita. Si se quedara, el cliente no podría quitarla, porque una
 * opción agotada no se puede tocar, y la hoja diría que la combinación no se puede pedir sin decir por qué.
 */
export function selectionsFor(
  groups: readonly PublicGroup[],
  picked: Readonly<Record<string, readonly string[]>>,
): Record<string, string[]> {
  const selections: Record<string, string[]> = {};
  for (const g of groups) {
    const soldOut = new Set(g.options.filter((o) => o.sold_out).map((o) => o.id));
    const chosen = picked[g.id] ?? (g.default_option_id === null ? [] : [g.default_option_id]);
    selections[g.id] = chosen.filter((id) => !soldOut.has(id));
  }
  return selections;
}

/**
 * Lo elegido en un platillo guardado, con el menú de ahora: para volver a abrir su hoja y cambiarlo. El menú pudo cambiar
 * desde que se guardó, así que se quitan las preguntas y las respuestas que ya no existen; si se quedaran, la hoja diría
 * que falta algo que el cliente no puede ver.
 */
export function pickedFromSaved(
  product: PublicProduct,
  saved: Readonly<Record<string, readonly string[]>>,
): Record<string, string[]> {
  const picked: Record<string, string[]> = {};
  for (const g of product.option_groups) {
    const chosen = saved[g.id];
    if (chosen === undefined) continue;
    const known = new Set(g.options.map((o) => o.id));
    picked[g.id] = chosen.filter((id) => known.has(id));
  }
  return picked;
}

/**
 * Por qué todavía no se puede agregar, en palabras del cliente, y en qué pregunta (para llevarlo ahí). `null` si ya se
 * puede: el precio salió bien.
 */
export function whatIsMissing(
  price: ItemPrice,
  groups: readonly PublicGroup[],
): { readonly message: string; readonly groupId?: string } | null {
  if (price.ok) return null;
  const group = groups.find((g) => g.id === price.error.groupId);
  switch (price.error.code) {
    case 'MISSING_REQUIRED_OPTION':
      return group === undefined
        ? { message: 'Falta elegir una opción.' }
        : { message: `Falta elegir ${group.name}.`, groupId: group.id };
    case 'TOO_MANY_OPTIONS':
      return group === undefined
        ? { message: 'Elegiste más opciones de las que se pueden.' }
        : { message: `En ${group.name} elegiste de más.`, groupId: group.id };
    case 'PRODUCT_UNAVAILABLE':
      return { message: 'Se agotó por hoy: ya no se puede pedir.' };
    default:
      // NOT_OFFERED y lo demás: la hoja solo deja elegir lo que tiene precio, así que no debería pasar.
      return { message: 'Esta combinación no se puede pedir. Cambia alguna opción.' };
  }
}
