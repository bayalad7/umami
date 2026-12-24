/**
 * Lo que el editor del menú necesita además de la tabla de precios (sesión 1.3.5, CU-022): la vista previa del precio
 * de un producto mientras se edita (`previewMenuOf`) y el resumen de lo que cambia antes de guardar
 * (`summarizeChanges` y `describeChanges`, CU-022 paso 4).
 *
 * @packageDocumentation
 */

import type { EditorProduct, EditorRule } from './price-table';
import { groupFromContract, ruleFromContract } from './pricing';
import type { BranchAdjustments, Id, PricingMenu, Product } from './pricing';

// ---------------------------------------------------------------------------------------------------------------
// Vista previa
// ---------------------------------------------------------------------------------------------------------------

/** El id con el que `previewMenuOf` guarda el producto en edición si no se le da otro (un producto nuevo no tiene). */
export const EDITING_PRODUCT_ID = 'editing';

/** Opciones de `previewMenuOf`. */
export interface PreviewOptions {
  /** El id del producto (el guardado, si ya existe); `EDITING_PRODUCT_ID` si se omite. */
  readonly productId?: Id;
  /** Una sucursal con sus ajustes (precios propios, agotados), para ver el precio como en esa sucursal. */
  readonly branch?: { readonly id: Id; readonly adjustments: BranchAdjustments };
}

/**
 * El producto en edición como el cálculo de precio lo usa (sin nombres ni datos que no cambian el precio).
 */
export function pricingProductOf(doc: EditorProduct, productId: Id = EDITING_PRODUCT_ID): Product {
  return {
    id: productId,
    active: doc.active,
    variantIds: doc.variants.map((v) => v.id),
    groups: doc.option_groups.map(groupFromContract),
    rules: doc.price_rules.map(ruleFromContract),
  };
}

/**
 * Un menú de un solo producto, el que se está editando, para que la vista previa del cliente calcule su precio en vivo
 * con `priceItem` y `offeredOptions`: lo mismo que calculará el servidor cuando se guarde, porque pasa los mismos casos
 * de `contracts/examples/pricing/`.
 *
 * Por qué no se pide al servidor: la vista previa cambia con cada tecla, y un producto sin guardar no tiene cotización
 * (`POST …/quotes` cotiza el menú publicado). Lo que sí se pide al servidor es la validación (`validateProduct`).
 */
export function previewMenuOf(doc: EditorProduct, options: PreviewOptions = {}): PricingMenu {
  const product = pricingProductOf(doc, options.productId);
  const branches = new Map<Id, BranchAdjustments>();
  if (options.branch !== undefined) branches.set(options.branch.id, options.branch.adjustments);
  return { products: new Map([[product.id, product]]), branches };
}

// ---------------------------------------------------------------------------------------------------------------
// Resumen de cambios
// ---------------------------------------------------------------------------------------------------------------

/** Cuántas piezas de un tipo se agregan, se quitan o cambian. */
export interface PieceChanges {
  readonly added: number;
  readonly removed: number;
  readonly changed: number;
}

/** Los datos del producto que pueden cambiar, aparte de sus piezas y precios. */
export type ProductField =
  'name' | 'description' | 'category' | 'station' | 'tax' | 'image' | 'active' | 'sort';

/** Las listas del producto que tienen un orden: el cliente las ve y las responde en él. */
export type OrderedList = 'variants' | 'groups' | 'options';

/** Lo que cambia entre lo guardado y lo que se va a guardar. */
export interface ProductChanges {
  /** `true` si el producto es nuevo (no hay nada guardado). */
  readonly isNew: boolean;
  /** Los datos del producto que cambian, en el orden de `ProductField`. */
  readonly fields: readonly ProductField[];
  readonly variants: PieceChanges;
  readonly groups: PieceChanges;
  readonly options: PieceChanges;
  /**
   * Las listas cuyas piezas de antes cambiaron de lugar entre sí. Agregar o quitar una pieza no cuenta: las demás
   * siguen en el mismo orden.
   */
  readonly reordered: readonly OrderedList[];
  /**
   * Los precios: `changed` son reglas que conservan su combinación con otro precio; `reshaped`, reglas que cambian de
   * combinación (el servidor las reemplaza por una nueva, ADR-0022); `added` y `removed`, combinaciones que ganan o
   * pierden su precio.
   */
  readonly prices: PieceChanges & { readonly reshaped: number };
}

/** Cuenta cuántos elementos se agregan, se quitan y cambian, comparando por id. */
function compareById<T extends { readonly id: Id }>(
  before: readonly T[],
  after: readonly T[],
  same: (a: T, b: T) => boolean,
): PieceChanges {
  const old = new Map(before.map((x) => [x.id, x]));
  let added = 0;
  let changed = 0;
  for (const x of after) {
    const was = old.get(x.id);
    if (was === undefined) added++;
    else if (!same(was, x)) changed++;
    old.delete(x.id); // Lo que quede al final es lo que se quitó.
  }
  return { added, removed: old.size, changed };
}

/**
 * Si las piezas que están en las dos listas cambiaron de lugar entre sí.
 *
 * Concepto — `Set`: un conjunto; `has` responde de inmediato si un id está, sin recorrer la lista.
 */
function orderChanged(
  before: readonly { readonly id: Id }[],
  after: readonly { readonly id: Id }[],
): boolean {
  const was = new Set(before.map((x) => x.id));
  const is = new Set(after.map((x) => x.id));
  const old = before.filter((x) => is.has(x.id));
  const now = after.filter((x) => was.has(x.id));
  return old.some((x, i) => x.id !== now[i]?.id);
}

/** Si dos listas tienen los mismos elementos (en cualquier orden), comparados como texto. */
function sameItems(a: readonly string[] | null, b: readonly string[] | null): boolean {
  if (a === null || b === null) return a === b;
  return a.length === b.length && [...a].sort().join('|') === [...b].sort().join('|');
}

/** Si dos reglas piden la misma combinación (presentación y condiciones, en cualquier orden): `sameShape` en Go. */
function sameShape(a: EditorRule, b: EditorRule): boolean {
  const key = (r: EditorRule) =>
    r.conditions.map((c) =>
      c.kind === 'includes'
        ? `${c.group_id}|i|${c.option_id}`
        : `${c.group_id}|${c.kind}|${String(c.n)}`,
    );
  return a.variant_id === b.variant_id && sameItems(key(a), key(b));
}

/**
 * Compara el producto guardado con el que se va a guardar y cuenta qué cambia, para la confirmación de «Guardar»
 * (CU-022 paso 4: «3 precios cambian, 1 opción nueva»). Compara las piezas por id, como el servidor (`PlanProductSave`).
 *
 * @param before El producto como está guardado; `null` si es nuevo.
 * @param after El documento que se va a guardar.
 */
export function summarizeChanges(
  before: EditorProduct | null,
  after: EditorProduct,
): ProductChanges {
  const empty: EditorProduct = { ...after, variants: [], option_groups: [], price_rules: [] };
  const was = before ?? empty;
  const fields: ProductField[] = [];
  if (before !== null) {
    // Concepto — tupla: cada elemento es [campo, ¿cambió?]; filter y map se quedan con los que cambiaron.
    const checks: [ProductField, boolean][] = [
      ['name', before.name !== after.name],
      ['description', (before.description ?? '') !== (after.description ?? '')],
      ['category', before.category_id !== after.category_id],
      ['station', before.station_kind !== after.station_kind],
      ['tax', before.tax_profile_id !== after.tax_profile_id],
      ['image', (before.image_url ?? '') !== (after.image_url ?? '')],
      ['active', before.active !== after.active],
      ['sort', before.sort !== after.sort],
    ];
    for (const [field, changed] of checks) if (changed) fields.push(field);
  }
  const optionsOf = (p: EditorProduct) => p.option_groups.flatMap((g) => g.options);
  const prices = compareById(
    was.price_rules,
    after.price_rules,
    (a, b) => !sameShape(a, b) || a.price_cents === b.price_cents,
  );
  const reshaped = compareById(was.price_rules, after.price_rules, sameShape).changed;
  // El orden de las reglas no cuenta (el servidor no lo usa); el de las presentaciones, grupos y opciones sí: es el
  // orden en que el cliente los ve, y el servidor lo guarda (`sort`).
  const reordered: OrderedList[] = [];
  if (orderChanged(was.variants, after.variants)) reordered.push('variants');
  if (orderChanged(was.option_groups, after.option_groups)) reordered.push('groups');
  const groupsBefore = new Map(was.option_groups.map((g) => [g.id, g.options]));
  if (after.option_groups.some((g) => orderChanged(groupsBefore.get(g.id) ?? [], g.options)))
    reordered.push('options');
  return {
    isNew: before === null,
    fields,
    variants: compareById(
      was.variants,
      after.variants,
      (a, b) => a.name === b.name && a.unit === b.unit,
    ),
    groups: compareById(
      was.option_groups,
      after.option_groups,
      (a, b) =>
        a.name === b.name &&
        a.min === b.min &&
        a.max === b.max &&
        a.default_option_id === b.default_option_id &&
        a.allow_repeats === b.allow_repeats &&
        sameItems(a.variant_ids, b.variant_ids),
    ),
    options: compareById(
      optionsOf(was),
      optionsOf(after),
      (a, b) => a.name === b.name && a.price_delta_cents === b.price_delta_cents,
    ),
    reordered,
    prices: { ...prices, reshaped },
  };
}

/** Cómo se llama cada dato del producto en el resumen. */
const FIELD_LABELS: Readonly<Record<ProductField, string>> = {
  name: 'nombre',
  description: 'descripción',
  category: 'sección',
  station: 'estación',
  tax: 'impuestos',
  image: 'foto',
  active: 'a la venta',
  sort: 'posición',
};

/** Cómo se llama cada lista en «Cambia el orden de: …». */
const LIST_LABELS: Readonly<Record<OrderedList, string>> = {
  variants: 'presentaciones',
  groups: 'grupos',
  options: 'opciones',
};

/** Una cantidad con su palabra en singular o plural: `count(1, 'precio', 'precios')` → «1 precio». */
function count(n: number, singular: string, plural: string): string {
  return `${String(n)} ${n === 1 ? singular : plural}`;
}

/** Une palabras como se dice en español: «a», «a y b», «a, b y c». */
function joinSpanish(words: readonly string[]): string {
  if (words.length <= 1) return words.join('');
  return `${words.slice(0, -1).join(', ')} y ${words[words.length - 1] ?? ''}`;
}

/** Las palabras de cada tipo de pieza: singular, plural y si es femenina (para «nueva» o «nuevo»). */
interface Noun {
  readonly one: string;
  readonly many: string;
  readonly feminine: boolean;
}
const VARIANT: Noun = { one: 'presentación', many: 'presentaciones', feminine: true };
const GROUP: Noun = { one: 'grupo', many: 'grupos', feminine: false };
const OPTION: Noun = { one: 'opción', many: 'opciones', feminine: true };
const PRICE: Noun = { one: 'precio', many: 'precios', feminine: false };

/** Las frases de un tipo de pieza: «2 opciones nuevas», «1 opción se quita», «3 opciones cambian». */
function pieceSentences(c: PieceChanges, noun: Noun, changedVerb = 'cambia'): string[] {
  const out: string[] = [];
  const isNew = (n: number) => (noun.feminine ? 'nueva' : 'nuevo') + (n === 1 ? '' : 's');
  const plural = (n: number, verb: string) => (n === 1 ? verb : `${verb}n`);
  if (c.changed > 0)
    out.push(`${count(c.changed, noun.one, noun.many)} ${plural(c.changed, changedVerb)}`);
  if (c.added > 0) out.push(`${count(c.added, noun.one, noun.many)} ${isNew(c.added)}`);
  if (c.removed > 0)
    out.push(`${count(c.removed, noun.one, noun.many)} se ${plural(c.removed, 'quita')}`);
  return out;
}

/**
 * El resumen en frases, para la confirmación de «Guardar»: primero los precios (lo que más importa al cobrar), después
 * las piezas, después su orden y al final los datos. Una lista vacía quiere decir que no hay nada que guardar.
 *
 * Ejemplo: `['3 precios cambian', '1 precio nuevo', '1 opción nueva', 'Cambia: nombre y foto']`.
 */
export function describeChanges(c: ProductChanges): string[] {
  if (c.isNew) {
    return [
      `Producto nuevo con ${count(c.variants.added, VARIANT.one, VARIANT.many)} y ${count(c.prices.added, PRICE.one, PRICE.many)}`,
    ];
  }
  const out = [...pieceSentences(c.prices, PRICE)];
  if (c.prices.reshaped > 0) {
    out.push(
      `${count(c.prices.reshaped, PRICE.one, PRICE.many)} ${c.prices.reshaped === 1 ? 'cambia' : 'cambian'} de combinación`,
    );
  }
  out.push(
    ...pieceSentences(c.variants, VARIANT),
    ...pieceSentences(c.groups, GROUP),
    ...pieceSentences(c.options, OPTION),
  );
  if (c.reordered.length > 0)
    out.push(`Cambia el orden de: ${joinSpanish(c.reordered.map((l) => LIST_LABELS[l]))}`);
  if (c.fields.length > 0) out.push(`Cambia: ${joinSpanish(c.fields.map((f) => FIELD_LABELS[f]))}`);
  return out;
}
