// price-calculator.mjs — calculadora de REFERENCIA del precio de un artículo (y del desglose de IVA).
//
// Esto NO es el código de producción: el cálculo real se escribe en Go en la sesión 1.1.5 (ADR-0004) y la vista previa
// de las apps en TypeScript en la 1.3.3 (`packages/domain`). Ambos tienen que dar lo mismo que este archivo en cada
// caso de `contracts/examples/pricing/*.json` (ADR-0005). Sirve para tres cosas:
//   1. comprobar que el modelo de `conceptos/modelo-de-datos.md` alcanza para todo el menú de El Machín;
//   2. fijar, con código, la letra chica de las reglas (qué se valida primero, cuándo una combinación «no se ofrece»);
//   3. que los casos de precio no puedan estar equivocados: `verify.mjs` los corre todos.
//
// Cómo funciona `priceItem` (el orden importa; el primer error que se encuentra es el que se devuelve):
//   producto → sucursal (no lo vende, o está agotado) → cantidad → variante → opciones (conocidas, sin repetir, no
//   agotadas, que apliquen a la variante, mínimo y máximo)
//   → regla de precio (exactamente UNA debe coincidir) → precio = regla + recargos de opciones, por la cantidad.
//
// Por qué «exactamente una regla»: así el precio no depende del orden en que se escribieron las reglas. Si dos reglas
// coinciden, el catálogo está mal configurado y el administrador no puede guardarlo (error `AMBIGUOUS_RULES`).
//
// Todo importe es un entero en centavos (ADR-0012). Aquí no hay `float`.

/**
 * Cantidad máxima de un artículo en un pedido. Más que eso es un error de captura o un abuso, y con un tope el total
 * (precio × cantidad) nunca se sale de los enteros que maneja cada lenguaje. Go usa el mismo tope (`catalog.MaxQuantity`).
 */
export const MAX_QUANTITY = 999;

/** Un error de negocio: un código estable (el contrato lo repite) y, si ayuda, el grupo u opción involucrado. */
function fail(code, extra = {}) {
  return { error: { code, ...extra } };
}

/**
 * Cuenta cuántas opciones de `group` eligió el cliente, contando la opción por omisión si no eligió ninguna.
 *
 * Concepto — `??`: devuelve lo de la derecha solo si lo de la izquierda es `null` o `undefined`.
 */
function chosenOf(group, options) {
  const chosen = options[group.key] ?? [];
  if (chosen.length === 0 && group.default) return [group.default];
  return chosen;
}

/**
 * Lo agotado ese día en la sucursal (P-058, sesión 1.3.2): `branches.<llave>.sold_out_products` (productos) y
 * `branches.<llave>.sold_out_options` (`{ <producto>: { <grupo>: [opciones] } }`). Sin sucursal no hay nada agotado.
 *
 * Regla: lo agotado no se vende ni se ofrece. Un producto agotado o una opción agotada que se pidió es
 * `PRODUCT_UNAVAILABLE`; una opción agotada que no se pidió desaparece del grupo (no se ofrece y, si era la opción por
 * omisión, no se pone sola).
 */
function soldOutOptions(branch, product, group) {
  return branch?.sold_out_options?.[product.key]?.[group.key] ?? [];
}

/** El grupo sin sus opciones agotadas; si la opción por omisión está agotada, el grupo se queda sin opción por omisión. */
function availableGroup(group, soldOut) {
  if (soldOut.length === 0) return group;
  return {
    ...group,
    options: group.options.filter((o) => !soldOut.includes(o.key)),
    default: group.default && soldOut.includes(group.default) ? null : group.default,
  };
}

/** ¿Se cumple esta condición de una regla con las opciones elegidas? */
function holds(condition, selection) {
  const n = (selection[condition.group] ?? []).length;
  if (condition.includes !== undefined)
    return (selection[condition.group] ?? []).includes(condition.includes);
  if (condition.count !== undefined) return n === condition.count;
  if (condition.count_at_least !== undefined) return n >= condition.count_at_least;
  throw new Error(`Condición desconocida: ${JSON.stringify(condition)}`);
}

/** Las formas de terminar un grupo a partir de lo ya elegido (`chosen`), respetando su mínimo y su máximo. */
function finishes(group, chosen) {
  const out = [];
  const keys = group.options.map((o) => o.key);
  // extend(start, current): agrega opciones a `current` sin volver atrás en la lista (así no sale dos veces la
  // misma combinación). Con `allow_repeats` se puede volver a tomar la misma opción.
  function extend(start, current) {
    if (current.length >= group.min) out.push(current);
    if (current.length === group.max) return;
    for (let i = start; i < keys.length; i += 1) {
      if (!group.allow_repeats && current.includes(keys[i])) continue;
      extend(group.allow_repeats ? i : i + 1, [...current, keys[i]]);
    }
  }
  extend(0, chosen);
  // Un grupo que se queda vacío toma su opción por omisión (igual que `priceItem`): «vacío» no es otra
  // posibilidad, es la opción por omisión.
  if (chosen.length === 0 && group.default) {
    return [...out.filter((f) => f.length > 0), [group.default]];
  }
  return out;
}

/**
 * Precio de un artículo.
 *
 * @param catalog  El catálogo (formato de `catalog.json`).
 * @param input    `{ product, branch?, variant?, options?, quantity? }`; las opciones van por grupo: `{ seafood: ['pescado'] }`.
 * @returns        `{ unit_price_cents, line_total_cents, matched_rule }` o `{ error: { code, ... } }`.
 */
export function priceItem(catalog, input) {
  const product = catalog.products.find((p) => p.key === input.product);
  if (!product) return fail('UNKNOWN_PRODUCT');

  // Sucursal (opcional): el menú es de la EMPRESA y cada sucursal puede quitar productos y cambiar precios
  // (ADR-0022). Sin `catalog.branches` el catálogo no tiene ajustes por sucursal.
  let branch = null;
  if (input.branch !== undefined) {
    branch = catalog.branches?.[input.branch] ?? null;
    if (branch === null) return fail('UNKNOWN_BRANCH');
    if ((branch.disabled_products ?? []).includes(product.key)) return fail('NOT_OFFERED');
    if ((branch.sold_out_products ?? []).includes(product.key)) return fail('PRODUCT_UNAVAILABLE');
  }

  const quantity = input.quantity ?? 1;
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > MAX_QUANTITY)
    return fail('INVALID_QUANTITY');

  // Variante: si el producto tiene una sola, se toma sola; si tiene varias, hay que elegir.
  let variantKey = input.variant;
  if (variantKey === undefined && product.variants.length === 1)
    variantKey = product.variants[0].key;
  if (variantKey === undefined) return fail('MISSING_VARIANT');
  if (!product.variants.some((v) => v.key === variantKey)) return fail('UNKNOWN_VARIANT');

  // Opciones.
  const given = input.options ?? {};
  for (const groupKey of Object.keys(given)) {
    if (!product.option_groups.some((g) => g.key === groupKey))
      return fail('UNKNOWN_GROUP', { group: groupKey });
  }
  const selection = {};
  let surcharge = 0;
  for (const group of product.option_groups) {
    const applies =
      group.applies_to_variants === null || group.applies_to_variants.includes(variantKey);
    const asked = given[group.key] ?? [];
    if (!applies) {
      if (asked.length > 0) return fail('OPTION_NOT_APPLICABLE', { group: group.key });
      continue; // el grupo no existe para esta variante: ni se pide ni se valida
    }
    for (const option of asked) {
      if (!group.options.some((o) => o.key === option))
        return fail('UNKNOWN_OPTION', { group: group.key, option });
    }
    // Un grupo con `allow_repeats` admite la misma opción varias veces («3 tacos de pastor» en un combo).
    if (!group.allow_repeats && new Set(asked).size !== asked.length) {
      return fail('DUPLICATE_OPTION', { group: group.key });
    }
    const soldOut = soldOutOptions(branch, product, group);
    const unavailable = asked.find((option) => soldOut.includes(option));
    if (unavailable !== undefined)
      return fail('PRODUCT_UNAVAILABLE', { group: group.key, option: unavailable });
    const chosen = chosenOf(availableGroup(group, soldOut), given);
    if (chosen.length < group.min) return fail('MISSING_REQUIRED_OPTION', { group: group.key });
    if (chosen.length > group.max) return fail('TOO_MANY_OPTIONS', { group: group.key });
    selection[group.key] = chosen;
    for (const key of chosen)
      surcharge += group.options.find((o) => o.key === key).price_delta_cents;
  }

  // Regla de precio: exactamente una coincide.
  const matching = product.price_rules.filter(
    (rule) =>
      (rule.variant === null || rule.variant === variantKey) &&
      rule.when.every((c) => holds(c, selection)),
  );
  if (matching.length === 0) return fail('NOT_OFFERED');
  if (matching.length > 1) return fail('AMBIGUOUS_RULES', { rules: matching.map((r) => r.key) });

  // El precio de la regla puede cambiar en una sucursal (`branches.<llave>.price_overrides`), con las mismas condiciones.
  const base = branch?.price_overrides?.[matching[0].key] ?? matching[0].price_cents;
  const unit = base + surcharge;
  return {
    unit_price_cents: unit,
    line_total_cents: unit * quantity,
    matched_rule: matching[0].key,
  };
}

/**
 * Desglose de un importe con IVA incluido en base y traslado (ADR-0012).
 *
 * Regla propuesta (ADR-0022; se confirma contra la validación del PAC en la sesión 3.1):
 *   base = total × 10 000 / (10 000 + tasa), redondeado a centavo con «mitad hacia arriba»;  impuesto = total − base.
 * Así base + impuesto es SIEMPRE el total (la suma de las partes es el total) y no hay cálculo con decimales:
 * todo es aritmética entera. `rate_bps` son puntos base: 1600 = 16 %.
 */
export function taxBreakdown(totalCents, rateBps) {
  const numerator = totalCents * 10_000; // total × 10 000
  const denominator = 10_000 + rateBps; // 10 000 + tasa
  // Mitad hacia arriba con enteros: (2n + d) / 2d, división entera.
  const base = Math.floor((2 * numerator + denominator) / (2 * denominator));
  return { base_cents: base, tax_cents: totalCents - base };
}

/**
 * Qué opciones se ofrecen al cliente, dada una selección a medias («solo se ofrece lo que tiene precio», ADR-0022).
 *
 * Sirve para que la pantalla de pedido no muestre combinaciones imposibles: con el ½ litro elegido, la torta de
 * milanesa (que solo se vende grande) no aparece.
 *
 * Regla: una opción se ofrece si, al elegirla, todavía existe al menos UNA forma de completar el pedido que tenga
 * precio (exactamente una regla coincide). «Al elegirla» depende del grupo:
 *   - si el grupo admite una sola opción (`max` 1), elegir otra REEMPLAZA a la elegida (como un botón de radio);
 *   - si admite varias, se AGREGA a las elegidas, si cabe (si el grupo ya está lleno y no la tiene, no se ofrece);
 *   - una opción ya elegida se ofrece si lo elegido hasta ahora todavía se puede completar con precio.
 * «Completar» = agregar opciones a cualquier grupo hasta su máximo (o tomar la opción por omisión de un grupo vacío).
 *
 * Revisa lo mismo que `priceItem` antes de calcular (producto, sucursal, variante, grupos y opciones conocidos, sin
 * repetir, que apliquen a la variante y sin pasar del máximo), con los mismos códigos de error. No exige el mínimo:
 * la selección está a medias.
 *
 * @param catalog  El catálogo (formato de `catalog.json`).
 * @param input    `{ product, branch?, variant?, options? }`; la cantidad no importa aquí.
 * @returns        `{ offered: { <grupo>: [opciones] }, complete }` o `{ error: { code, ... } }`. `offered` trae solo
 *                 los grupos que aplican a la variante, con las opciones en el orden del catálogo; `complete` dice si lo
 *                 elegido hasta ahora (con las opciones por omisión) ya tiene precio.
 */
export function offeredOptions(catalog, input) {
  const product = catalog.products.find((p) => p.key === input.product);
  if (!product) return fail('UNKNOWN_PRODUCT');
  let branch = null;
  if (input.branch !== undefined) {
    branch = catalog.branches?.[input.branch] ?? null;
    if (branch === null) return fail('UNKNOWN_BRANCH');
    if ((branch.disabled_products ?? []).includes(product.key)) return fail('NOT_OFFERED');
    if ((branch.sold_out_products ?? []).includes(product.key)) return fail('PRODUCT_UNAVAILABLE');
  }
  let variantKey = input.variant;
  if (variantKey === undefined && product.variants.length === 1)
    variantKey = product.variants[0].key;
  if (variantKey === undefined) return fail('MISSING_VARIANT');
  if (!product.variants.some((v) => v.key === variantKey)) return fail('UNKNOWN_VARIANT');

  const given = input.options ?? {};
  for (const groupKey of Object.keys(given)) {
    if (!product.option_groups.some((g) => g.key === groupKey))
      return fail('UNKNOWN_GROUP', { group: groupKey });
  }
  const groups = [];
  for (const group of product.option_groups) {
    const applies =
      group.applies_to_variants === null || group.applies_to_variants.includes(variantKey);
    const asked = given[group.key] ?? [];
    if (!applies) {
      if (asked.length > 0) return fail('OPTION_NOT_APPLICABLE', { group: group.key });
      continue;
    }
    for (const option of asked) {
      if (!group.options.some((o) => o.key === option))
        return fail('UNKNOWN_OPTION', { group: group.key, option });
    }
    if (!group.allow_repeats && new Set(asked).size !== asked.length)
      return fail('DUPLICATE_OPTION', { group: group.key });
    const soldOut = soldOutOptions(branch, product, group);
    const unavailable = asked.find((option) => soldOut.includes(option));
    if (unavailable !== undefined)
      return fail('PRODUCT_UNAVAILABLE', { group: group.key, option: unavailable });
    if (asked.length > group.max) return fail('TOO_MANY_OPTIONS', { group: group.key });
    // De aquí en adelante, el grupo sin lo agotado: no se ofrece ni sirve para completar.
    groups.push(availableGroup(group, soldOut));
  }

  const rules = product.price_rules.filter((r) => r.variant === null || r.variant === variantKey);
  /** ¿Exactamente una regla coincide con esta selección completa? */
  const priced = (selection) =>
    rules.filter((r) => r.when.every((c) => holds(c, selection))).length === 1;

  /** ¿Se puede completar esta selección (grupo → elegidas) hasta tener precio? Recorre las combinaciones. */
  function completable(selection) {
    const choices = groups.map((g) => finishes(g, selection[g.key] ?? []));
    function walk(i, picked) {
      if (i === groups.length) return priced(picked);
      for (const finish of choices[i]) {
        if (walk(i + 1, { ...picked, [groups[i].key]: finish })) return true;
      }
      return false;
    }
    return walk(0, {});
  }

  const offered = {};
  for (const group of groups) {
    const chosen = given[group.key] ?? [];
    offered[group.key] = group.options
      .map((o) => o.key)
      .filter((key) => {
        let next;
        if (chosen.includes(key) && !group.allow_repeats) next = chosen;
        else if (group.max === 1) next = [key];
        else if (chosen.length < group.max) next = [...chosen, key];
        else return false;
        return completable({ ...given, [group.key]: next });
      });
  }

  // ¿Lo elegido hasta ahora ya tiene precio? Mismas reglas que `priceItem`: mínimo, máximo y opción por omisión.
  const selection = {};
  let complete = true;
  for (const group of groups) {
    const chosen = chosenOf(group, given);
    if (chosen.length < group.min) complete = false;
    selection[group.key] = chosen;
  }
  complete = complete && priced(selection);
  return { offered, complete };
}

/**
 * El «precio desde» de un producto (ADR-0029, sesión 1.4.1): el precio de uno más bajo entre todas las combinaciones
 * completas que se pueden pedir, en la sucursal si se da (con su precio propio y sin lo agotado). Es lo que la web de
 * pedidos muestra junto a cada producto; lo calcula solo el servidor (Go, `catalog.FromPrice`).
 *
 * Recorre cada variante y cada combinación completa (las formas de terminar cada grupo, sin lo agotado) y, en las que
 * tienen exactamente una regla, calcula el precio como `priceItem`: la regla (o el precio de la sucursal) más los
 * recargos de las opciones. No basta con la regla más barata: puede no cumplirse con lo que queda, o los recargos de
 * opciones obligatorias pueden subirla.
 *
 * @param catalog  El catálogo (formato de `catalog.json`).
 * @param input    `{ product, branch? }`.
 * @returns        `{ from_price_cents, sold_out }` o `{ error: { code } }` si el producto o la sucursal no existen, o la
 *                 sucursal no lo vende. `sold_out` es `true` si hoy no se puede pedir: el producto está agotado o lo
 *                 agotado no deja ninguna combinación con precio (por ejemplo, se acabaron todas las respuestas de una
 *                 pregunta obligatoria); entonces `from_price_cents` es nulo. Esta referencia revisa todas las
 *                 combinaciones; Go tiene además un límite (`MaxCombinations`) y, si lo pasa, manda el precio nulo con
 *                 `sold_out: false` («el precio depende de lo que elijas»).
 */
export function fromPrice(catalog, input) {
  const product = catalog.products.find((p) => p.key === input.product);
  if (!product) return fail('UNKNOWN_PRODUCT');
  let branch = null;
  if (input.branch !== undefined) {
    branch = catalog.branches?.[input.branch] ?? null;
    if (branch === null) return fail('UNKNOWN_BRANCH');
    if ((branch.disabled_products ?? []).includes(product.key)) return fail('NOT_OFFERED');
    if ((branch.sold_out_products ?? []).includes(product.key)) {
      return { from_price_cents: null, sold_out: true };
    }
  }

  let best = null;
  for (const variant of product.variants) {
    const groups = product.option_groups
      .filter((g) => g.applies_to_variants === null || g.applies_to_variants.includes(variant.key))
      .map((g) => availableGroup(g, soldOutOptions(branch, product, g)));
    const rules = product.price_rules.filter(
      (r) => r.variant === null || r.variant === variant.key,
    );
    const choices = groups.map((g) => finishes(g, []));

    // walk(i, picked, surcharge): elige una forma de terminar el grupo i y sigue con el siguiente.
    function walk(i, picked, surcharge) {
      if (i === groups.length) {
        const matching = rules.filter((r) => r.when.every((c) => holds(c, picked)));
        if (matching.length !== 1) return; // sin precio, o ambigua: no se puede pedir así
        const price =
          (branch?.price_overrides?.[matching[0].key] ?? matching[0].price_cents) + surcharge;
        if (best === null || price < best) best = price;
        return;
      }
      const group = groups[i];
      for (const finish of choices[i]) {
        const extra = finish.reduce(
          (sum, key) => sum + group.options.find((o) => o.key === key).price_delta_cents,
          0,
        );
        walk(i + 1, { ...picked, [group.key]: finish }, surcharge + extra);
      }
    }
    walk(0, {}, 0);
  }
  // Sin ninguna combinación con precio, el producto no se puede pedir hoy: se muestra como agotado.
  return { from_price_cents: best, sold_out: best === null };
}
