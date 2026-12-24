/**
 * La vista previa de precio de Umami (ADR-0004, ADR-0022): cuánto cuesta un artículo (`priceItem`) y qué opciones se le
 * ofrecen al cliente con una selección a medias (`offeredOptions`).
 *
 * El precio que vale es el del servidor (`catalog.Quote` en Go, `POST …/quotes`): esto es para que la pantalla
 * responda al instante mientras el cliente arma su platillo. Para que nunca diga otra cosa que el servidor, pasa **los
 * mismos casos** de `contracts/examples/pricing/` que Go y que la calculadora de referencia
 * (`price-calculator.mjs`), con las mismas reglas, en el mismo orden y con los mismos códigos de error.
 *
 * Cómo funciona: no habla con la API. Recibe un `PricingMenu` (el modelo de `catalog` en Go, con ids) y responde. Las
 * apps lo arman con `fromPublicMenu` a partir de lo que devuelve `GET /v1/branches/{branch_id}/menu`.
 *
 * @packageDocumentation
 */

import type { ErrorCode, Schemas } from '@umami/api-client';

/** Un id del contrato (UUIDv7 en la API; en las pruebas, las llaves de los catálogos de ejemplo). */
export type Id = string;

/**
 * Una condición de una regla de precio sobre un grupo de opciones.
 *
 * Concepto — unión con discriminante: el tipo es «una cosa u otra» y el campo `kind` dice cuál. Después de revisar
 * `if (c.kind === 'includes')`, TypeScript sabe que `c.optionId` existe; en la otra rama sabe que existe `c.n`.
 */
export type Condition =
  | { readonly kind: 'includes'; readonly groupId: Id; readonly optionId: Id }
  | { readonly kind: 'count' | 'count_at_least'; readonly groupId: Id; readonly n: number };

/** Cuánto cuesta una combinación: si se cumplen todas sus condiciones, cuesta `priceCents` (IVA incluido). */
export interface PriceRule {
  readonly id: Id;
  /** La presentación a la que aplica; `null` = cualquiera. */
  readonly variantId: Id | null;
  readonly priceCents: number;
  readonly conditions: readonly Condition[];
}

/** Una respuesta posible de un grupo, con su recargo (0 si no cambia el precio). */
export interface Option {
  readonly id: Id;
  readonly priceDeltaCents: number;
}

/** Una pregunta al pedir: cuántas respuestas pide (de `min` a `max`) y cuáles hay. */
export interface OptionGroup {
  readonly id: Id;
  readonly min: number;
  readonly max: number;
  /** La respuesta que ya viene elegida si el cliente no elige ninguna; `null` si no hay. */
  readonly defaultOptionId: Id | null;
  /** Si la misma respuesta se puede elegir varias veces («3 de pastor» en un combo). */
  readonly allowRepeats: boolean;
  /** Las presentaciones en las que se hace la pregunta; `null` = en todas. */
  readonly variantIds: readonly Id[] | null;
  readonly options: readonly Option[];
}

/** Un producto con sus presentaciones, preguntas y reglas de precio activas. */
export interface Product {
  readonly id: Id;
  /** `false` si el producto se quitó del menú por ahora: no se vende (NOT_OFFERED). */
  readonly active: boolean;
  readonly variantIds: readonly Id[];
  readonly groups: readonly OptionGroup[];
  readonly rules: readonly PriceRule[];
}

/** Los ajustes de una sucursal: qué no vende, sus precios propios y lo agotado del día. */
export interface BranchAdjustments {
  readonly disabledProducts: ReadonlySet<Id>;
  /** Precio propio de la sucursal por id de regla. */
  readonly priceOverrides: ReadonlyMap<Id, number>;
  readonly soldOutProducts: ReadonlySet<Id>;
  readonly soldOutOptions: ReadonlySet<Id>;
}

/**
 * El menú con el que se calcula: los productos por id y los ajustes de cada sucursal.
 *
 * Concepto — `ReadonlyMap`: un diccionario (llave → valor) que esta función promete no cambiar. Un `Map` busca por
 * llave sin recorrer la lista, y `Readonly…` hace que TypeScript marque como error un `set` o un `delete`.
 */
export interface PricingMenu {
  readonly products: ReadonlyMap<Id, Product>;
  readonly branches: ReadonlyMap<Id, BranchAdjustments>;
}

/** Lo que se cotiza: un producto, en una sucursal y presentación, con sus respuestas y cuántos. */
export interface ItemRequest {
  readonly productId: Id;
  /** La sucursal (para sus ajustes); sin sucursal, el menú de la empresa sin ajustes. */
  readonly branchId?: Id;
  /** La presentación; sin ella, la única que tenga el producto (si tiene varias, MISSING_VARIANT). */
  readonly variantId?: Id;
  /** Las respuestas por grupo: id del grupo → ids de las opciones elegidas. */
  readonly selections?: Readonly<Record<Id, readonly Id[]>>;
  /** Cuántos: un entero de 1 a MAX_QUANTITY (1 si se omite). */
  readonly quantity?: number;
}

/**
 * Cantidad máxima de un artículo (MAX_QUANTITY de la calculadora de referencia y `catalog.MaxQuantity` en Go): más es
 * un error de captura o un abuso, y con el tope el total nunca se sale de los enteros seguros.
 */
export const MAX_QUANTITY = 999;

/**
 * Cuántas combinaciones completas se revisan como máximo al buscar qué se ofrece (`catalog.MaxCombinations` en Go), para
 * que un producto enorme no congele la pantalla. Si un producto tiene más, no se puede saber qué tiene precio:
 * `offeredOptions` ofrece TODAS las opciones que caben y la cotización del servidor decide.
 */
export const MAX_COMBINATIONS = 200_000;

/**
 * Los códigos de error de precio: los del contrato que pueden salir de aquí.
 *
 * Concepto — `Extract`: de la unión de todos los `ErrorCode` del contrato, se queda solo con los que aparecen en la
 * lista. Si el contrato quita uno, este tipo deja de compilar.
 */
export type PricingErrorCode = Extract<
  ErrorCode,
  | 'UNKNOWN_PRODUCT'
  | 'UNKNOWN_BRANCH'
  | 'INVALID_QUANTITY'
  | 'MISSING_VARIANT'
  | 'UNKNOWN_VARIANT'
  | 'UNKNOWN_GROUP'
  | 'OPTION_NOT_APPLICABLE'
  | 'UNKNOWN_OPTION'
  | 'DUPLICATE_OPTION'
  | 'MISSING_REQUIRED_OPTION'
  | 'TOO_MANY_OPTIONS'
  | 'PRODUCT_UNAVAILABLE'
  | 'NOT_OFFERED'
  | 'AMBIGUOUS_RULES'
>;

/** Un error de precio: su código y, si ayuda, el grupo, la opción o las reglas involucradas. */
export interface PricingError {
  readonly code: PricingErrorCode;
  readonly groupId?: Id;
  readonly optionId?: Id;
  readonly ruleIds?: readonly Id[];
}

/**
 * El precio de un artículo, o por qué no tiene.
 *
 * Concepto — resultado como unión: en vez de lanzar una excepción, la función devuelve `{ ok: true, … }` o
 * `{ ok: false, error }`. Quien llama tiene que revisar `ok` antes de leer el precio: TypeScript no lo deja olvidar.
 */
export type ItemPrice =
  | {
      readonly ok: true;
      readonly unitPriceCents: number;
      readonly lineTotalCents: number;
      readonly ruleId: Id;
    }
  | { readonly ok: false; readonly error: PricingError };

/** Lo que se ofrece con una selección a medias, o por qué no se puede revisar. */
export type OfferedOptions =
  | {
      readonly ok: true;
      /** Por grupo que aplica a la presentación, las opciones que se pueden elegir, en el orden del menú. */
      readonly offered: ReadonlyMap<Id, readonly Id[]>;
      /** Si lo elegido hasta ahora (con las opciones por omisión) ya tiene precio. */
      readonly complete: boolean;
    }
  | { readonly ok: false; readonly error: PricingError };

// ---------------------------------------------------------------------------------------------------------------
// Revisar la petición (lo que comparten priceItem y offeredOptions)
// ---------------------------------------------------------------------------------------------------------------

/** Lo que queda de una petición revisada: el producto, la presentación y los grupos que aplican, sin lo agotado. */
interface Resolved {
  readonly product: Product;
  readonly branch: BranchAdjustments | null;
  readonly variantId: Id;
  readonly groups: readonly OptionGroup[];
  readonly asked: Readonly<Record<Id, readonly Id[]>>;
}

/** Arma un error (para escribir `fail('NOT_OFFERED')` en vez del objeto completo). */
function fail(
  code: PricingErrorCode,
  extra: Omit<PricingError, 'code'> = {},
): { ok: false; error: PricingError } {
  return { ok: false, error: { code, ...extra } };
}

/** El grupo sin sus opciones agotadas; una opción por omisión agotada no se pone sola. */
function available(group: OptionGroup, soldOut: ReadonlySet<Id>): OptionGroup {
  if (soldOut.size === 0) return group;
  const defaultOptionId =
    group.defaultOptionId !== null && soldOut.has(group.defaultOptionId)
      ? null
      : group.defaultOptionId;
  // `{ ...group, … }` copia el grupo y cambia dos campos: el menú, que se comparte, no se toca.
  return { ...group, options: group.options.filter((o) => !soldOut.has(o.id)), defaultOptionId };
}

/** Lo que eligió el cliente en un grupo o, si no eligió nada, su opción por omisión. */
function effective(group: OptionGroup, asked: readonly Id[]): readonly Id[] {
  if (asked.length === 0 && group.defaultOptionId !== null) return [group.defaultOptionId];
  return asked;
}

/**
 * Revisa la petición en el orden de la calculadora de referencia y devuelve el primer error: producto → sucursal (que
 * no lo vende, inactivo o agotado) → cantidad → presentación → grupos desconocidos → por cada grupo, en orden: que
 * aplique, opciones conocidas, sin repetir, no agotadas, mínimo y máximo. Con `complete` en false (offeredOptions) no
 * exige el mínimo ni revisa la cantidad.
 */
function check(
  menu: PricingMenu,
  req: ItemRequest,
  complete: boolean,
): Resolved | { ok: false; error: PricingError } {
  const product = menu.products.get(req.productId);
  if (product === undefined) return fail('UNKNOWN_PRODUCT');

  let branch: BranchAdjustments | null = null;
  if (req.branchId !== undefined) {
    branch = menu.branches.get(req.branchId) ?? null;
    if (branch === null) return fail('UNKNOWN_BRANCH');
    if (branch.disabledProducts.has(product.id)) return fail('NOT_OFFERED');
  }
  if (!product.active) return fail('NOT_OFFERED');
  if (branch?.soldOutProducts.has(product.id)) return fail('PRODUCT_UNAVAILABLE');

  if (complete) {
    const quantity = req.quantity ?? 1;
    if (!Number.isInteger(quantity) || quantity < 1 || quantity > MAX_QUANTITY)
      return fail('INVALID_QUANTITY');
  }

  // Presentación: si el producto tiene una sola, se toma sola.
  let variantId = req.variantId;
  if (variantId === undefined && product.variantIds.length === 1) variantId = product.variantIds[0];
  if (variantId === undefined) return fail('MISSING_VARIANT');
  if (!product.variantIds.includes(variantId)) return fail('UNKNOWN_VARIANT');

  const asked = req.selections ?? {};
  // Object.keys da las llaves en el orden en que se escribieron: el primer grupo desconocido es el que se reporta.
  for (const groupId of Object.keys(asked)) {
    if (!product.groups.some((g) => g.id === groupId)) return fail('UNKNOWN_GROUP', { groupId });
  }

  const soldOut = branch?.soldOutOptions ?? new Set<Id>();
  const groups: OptionGroup[] = [];
  for (const group of product.groups) {
    const chosen = asked[group.id] ?? [];
    const applies = group.variantIds === null || group.variantIds.includes(variantId);
    if (!applies) {
      if (chosen.length > 0) return fail('OPTION_NOT_APPLICABLE', { groupId: group.id });
      continue; // El grupo no existe para esta presentación: ni se pide ni se valida.
    }
    for (const optionId of chosen) {
      if (!group.options.some((o) => o.id === optionId))
        return fail('UNKNOWN_OPTION', { groupId: group.id, optionId });
    }
    // Un Set guarda cada valor una vez: si mide menos que la lista, algo se repitió.
    if (!group.allowRepeats && new Set(chosen).size !== chosen.length) {
      return fail('DUPLICATE_OPTION', { groupId: group.id });
    }
    const unavailable = chosen.find((optionId) => soldOut.has(optionId));
    if (unavailable !== undefined)
      return fail('PRODUCT_UNAVAILABLE', { groupId: group.id, optionId: unavailable });
    // De aquí en adelante, el grupo sin lo agotado.
    const g = available(group, soldOut);
    if (complete && effective(g, chosen).length < g.min)
      return fail('MISSING_REQUIRED_OPTION', { groupId: g.id });
    if (chosen.length > g.max) return fail('TOO_MANY_OPTIONS', { groupId: g.id });
    groups.push(g);
  }
  return { product, branch, variantId, groups, asked };
}

/** ¿Se cumple la condición con la selección (grupo → elegidas)? */
function holds(condition: Condition, selection: ReadonlyMap<Id, readonly Id[]>): boolean {
  const chosen = selection.get(condition.groupId) ?? [];
  switch (condition.kind) {
    case 'includes':
      return chosen.includes(condition.optionId);
    case 'count':
      return chosen.length === condition.n;
    case 'count_at_least':
      return chosen.length >= condition.n;
  }
}

/** Las reglas de la presentación cuyas condiciones se cumplen todas. */
function matchingRules(
  product: Product,
  variantId: Id,
  selection: ReadonlyMap<Id, readonly Id[]>,
): PriceRule[] {
  return product.rules.filter(
    (r) =>
      (r.variantId === null || r.variantId === variantId) &&
      r.conditions.every((c) => holds(c, selection)),
  );
}

// ---------------------------------------------------------------------------------------------------------------
// Precio de un artículo
// ---------------------------------------------------------------------------------------------------------------

/**
 * El precio de un artículo (ADR-0022): la regla que coincide (exactamente una) con el precio de la sucursal si lo
 * tiene, más los recargos de las opciones, por la cantidad.
 *
 * @example
 * const price = priceItem(menu, { productId, branchId, variantId, selections: { [seafood]: [pescado] }, quantity: 2 });
 * if (price.ok) formatMoney(price.lineTotalCents);
 */
export function priceItem(menu: PricingMenu, req: ItemRequest): ItemPrice {
  const r = check(menu, req, true);
  if ('ok' in r) return r; // Solo el error trae `ok`: la revisión falló.

  const selection = new Map<Id, readonly Id[]>();
  let surcharge = 0;
  for (const g of r.groups) {
    const chosen = effective(g, r.asked[g.id] ?? []);
    selection.set(g.id, chosen);
    for (const id of chosen) {
      surcharge += g.options.find((o) => o.id === id)?.priceDeltaCents ?? 0;
    }
  }

  const matching = matchingRules(r.product, r.variantId, selection);
  const [rule] = matching; // La primera regla (o undefined si no hay).
  if (rule === undefined) return fail('NOT_OFFERED');
  if (matching.length > 1) return fail('AMBIGUOUS_RULES', { ruleIds: matching.map((m) => m.id) });

  const base = r.branch?.priceOverrides.get(rule.id) ?? rule.priceCents;
  const unit = base + surcharge;
  return {
    ok: true,
    unitPriceCents: unit,
    lineTotalCents: unit * (req.quantity ?? 1),
    ruleId: rule.id,
  };
}

// ---------------------------------------------------------------------------------------------------------------
// Opciones ofrecidas
// ---------------------------------------------------------------------------------------------------------------

/**
 * Las formas de terminar un grupo a partir de lo ya elegido, respetando su mínimo y su máximo: lo elegido más cero o
 * más opciones, sin volver atrás en la lista (así no sale dos veces la misma combinación). Un grupo que se queda vacío
 * toma su opción por omisión: «vacío» no es otra posibilidad.
 *
 * Devuelve `null` si hay más de MAX_COMBINATIONS. Ese límite cuenta resultados; para que también acote el trabajo, una
 * rama se abandona en cuanto ya no puede llegar al mínimo (un grupo de 30 opciones donde hay que elegir las 30 da un
 * solo resultado, pero sin esto obligaría a recorrer 2³⁰ ramas).
 */
function finishes(group: OptionGroup, chosen: readonly Id[]): (readonly Id[])[] | null {
  if (group.min > group.max) return []; // Grupo mal armado: ninguna cantidad de respuestas sirve.
  const out: (readonly Id[])[] = [];
  // Las opciones que todavía se pueden agregar. Sin repetir, se quitan una sola vez las ya elegidas; como el recorrido
  // solo avanza, ninguna otra puede salir dos veces.
  const pool = group.options
    .map((o) => o.id)
    .filter((id) => group.allowRepeats || !chosen.includes(id));
  const extend = (start: number, current: readonly Id[]): void => {
    if (out.length > MAX_COMBINATIONS) return;
    // Con lo que queda ya no se llega al mínimo. (Si se puede repetir, basta una opción, y siempre queda.)
    if (!group.allowRepeats && current.length + pool.length - start < group.min) return;
    if (current.length >= group.min) out.push(current);
    if (current.length >= group.max) return;
    // `slice(start)` da las que quedan; `entries()`, cada una con su posición (0, 1, 2…).
    for (const [i, id] of pool.slice(start).entries()) {
      extend(group.allowRepeats ? start + i : start + i + 1, [...current, id]);
    }
  };
  extend(0, chosen);
  if (out.length > MAX_COMBINATIONS) return null;
  if (chosen.length === 0 && group.defaultOptionId !== null) {
    return [...out.filter((f) => f.length > 0), [group.defaultOptionId]];
  }
  return out;
}

/**
 * Qué opciones se ofrecen con una selección a medias: «solo se ofrece lo que tiene precio» (ADR-0022). Una opción se
 * ofrece si, al elegirla, todavía hay al menos una forma de completar el pedido que tenga precio. En un grupo de una
 * sola respuesta, elegir otra REEMPLAZA a la elegida; en uno de varias, se AGREGA si cabe. Lo agotado no se ofrece.
 *
 * Revisa la petición como `priceItem` (mismos códigos), salvo el mínimo de cada grupo y la cantidad. Si el producto
 * tiene demasiadas combinaciones para revisarlas (MAX_COMBINATIONS), ofrece todas las opciones que caben.
 */
export function offeredOptions(menu: PricingMenu, req: ItemRequest): OfferedOptions {
  const r = check(menu, req, false);
  if ('ok' in r) return r;

  const priced = (selection: ReadonlyMap<Id, readonly Id[]>): boolean =>
    matchingRules(r.product, r.variantId, selection).length === 1;

  // El presupuesto es uno para toda la consulta. Si se acaba (queda en negativo), la respuesta ya no usa lo revisado a
  // medias: dependería del orden de las opciones (las primeras saldrían «sin precio» y las últimas no).
  let budget = MAX_COMBINATIONS;
  /** ¿Se puede completar la selección (con el grupo `groupId` cambiado a `next`) hasta tener precio? */
  const completable = (groupId: Id, next: readonly Id[]): boolean => {
    const choices: (readonly Id[])[][] = [];
    for (const g of r.groups) {
      const ways = finishes(g, g.id === groupId ? next : (r.asked[g.id] ?? []));
      if (ways === null) {
        budget = -1;
        return false;
      }
      choices.push(ways);
    }
    const selection = new Map<Id, readonly Id[]>();
    const walk = (i: number): boolean => {
      const g = r.groups[i];
      if (g === undefined) {
        budget -= 1;
        return budget >= 0 && priced(selection);
      }
      for (const finish of choices[i] ?? []) {
        selection.set(g.id, finish);
        if (walk(i + 1)) return true;
        if (budget < 0) return false; // Ya no tiene caso seguir.
      }
      return false;
    };
    return walk(0);
  };

  const offered = new Map<Id, readonly Id[]>();
  const fitting = new Map<Id, readonly Id[]>(); // Las que caben, tengan precio o no: la respuesta si se acaba el presupuesto.
  for (const g of r.groups) {
    const chosen = r.asked[g.id] ?? [];
    const ids: Id[] = [];
    const fits: Id[] = [];
    for (const o of g.options) {
      let next: readonly Id[];
      if (chosen.includes(o.id) && !g.allowRepeats) next = chosen;
      else if (g.max === 1) next = [o.id];
      else if (chosen.length < g.max) next = [...chosen, o.id];
      else continue; // El grupo está lleno y no tiene esta opción.
      fits.push(o.id);
      if (budget >= 0 && completable(g.id, next)) ids.push(o.id);
    }
    offered.set(g.id, ids);
    fitting.set(g.id, fits);
  }

  // ¿Lo elegido hasta ahora ya tiene precio? Con las mismas reglas que priceItem: mínimo y opción por omisión.
  const selection = new Map<Id, readonly Id[]>();
  let complete = true;
  for (const g of r.groups) {
    const chosen = effective(g, r.asked[g.id] ?? []);
    if (chosen.length < g.min) complete = false;
    selection.set(g.id, chosen);
  }
  return {
    ok: true,
    offered: budget < 0 ? fitting : offered,
    complete: complete && priced(selection),
  };
}

// ---------------------------------------------------------------------------------------------------------------
// Desde el menú público de la API
// ---------------------------------------------------------------------------------------------------------------

/**
 * Lo que se necesita de un grupo del contrato para calcular: lo comparten el menú público (`PublicOptionGroup`) y el
 * documento del editor (`OptionGroupInput`).
 *
 * Concepto — tipos estructurales: TypeScript acepta cualquier objeto que tenga estos campos, se llame como se llame su
 * tipo. Por eso una sola función sirve para los dos.
 */
interface ContractGroup {
  readonly id: Id;
  readonly min: number;
  readonly max: number;
  readonly default_option_id: Id | null;
  readonly allow_repeats: boolean;
  readonly variant_ids: readonly Id[] | null;
  readonly options: readonly { readonly id: Id; readonly price_delta_cents: number }[];
}

/** Un grupo del contrato (con nombres en snake_case) como lo usa el cálculo. */
export function groupFromContract(g: ContractGroup): OptionGroup {
  return {
    id: g.id,
    min: g.min,
    max: g.max,
    defaultOptionId: g.default_option_id,
    allowRepeats: g.allow_repeats,
    variantIds: g.variant_ids,
    options: g.options.map((o) => ({ id: o.id, priceDeltaCents: o.price_delta_cents })),
  };
}

/** Una regla del contrato (`PriceRule`) como la usa el cálculo. */
export function ruleFromContract(r: Schemas['PriceRule']): PriceRule {
  return {
    id: r.id,
    variantId: r.variant_id,
    priceCents: r.price_cents,
    // `'option_id' in c`: la condición «incluye» trae option_id; las de conteo traen n.
    conditions: r.conditions.map((c): Condition =>
      'option_id' in c
        ? { kind: 'includes', groupId: c.group_id, optionId: c.option_id }
        : { kind: c.kind, groupId: c.group_id, n: c.n },
    ),
  };
}

/**
 * Convierte el menú público de una sucursal (`GET /v1/branches/{branch_id}/menu`) en el menú con el que se calcula,
 * para la vista previa en la web de pedidos y en las pantallas del personal.
 *
 * Qué cambia respecto al servidor, y por qué no importa para la vista previa:
 * - Las reglas ya traen el precio de la sucursal, así que la sucursal queda sin precios propios.
 * - Lo que la sucursal no vende no viene en el menú: pedirlo es UNKNOWN_PRODUCT (el servidor diría NOT_OFFERED). La
 *   pantalla no lo puede mostrar, así que no lo puede pedir.
 * - Un producto marcado `sold_out` es PRODUCT_UNAVAILABLE, aunque esté agotado solo porque sus opciones agotadas no
 *   dejan combinaciones con precio (el servidor diría NOT_OFFERED al cotizar una sin agotados). En los dos casos, no se
 *   puede pedir.
 *
 * Usa `menu.branch_id` como sucursal: la petición tiene que llevar ese `branchId` para que cuente lo agotado.
 */
export function fromPublicMenu(menu: Schemas['PublicMenu']): PricingMenu {
  const products = new Map<Id, Product>();
  const soldOutProducts = new Set<Id>();
  const soldOutOptions = new Set<Id>();
  for (const category of menu.categories) {
    for (const p of category.products) {
      if (p.sold_out) soldOutProducts.add(p.id);
      products.set(p.id, {
        id: p.id,
        active: true,
        variantIds: p.variants.map((v) => v.id),
        groups: p.option_groups.map((g) => {
          for (const o of g.options) if (o.sold_out) soldOutOptions.add(o.id);
          return groupFromContract(g);
        }),
        rules: p.price_rules.map(ruleFromContract),
      });
    }
  }
  const branch: BranchAdjustments = {
    disabledProducts: new Set(),
    priceOverrides: new Map(),
    soldOutProducts,
    soldOutOptions,
  };
  return { products, branches: new Map([[menu.branch_id, branch]]) };
}
