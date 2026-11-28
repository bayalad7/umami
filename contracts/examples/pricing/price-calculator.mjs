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
//   producto → sucursal → cantidad → variante → opciones (conocidas, sin repetir, que apliquen a la variante, mínimo y máximo)
//   → regla de precio (exactamente UNA debe coincidir) → precio = regla + recargos de opciones, por la cantidad.
//
// Por qué «exactamente una regla»: así el precio no depende del orden en que se escribieron las reglas. Si dos reglas
// coinciden, el catálogo está mal configurado y el administrador no puede guardarlo (error `AMBIGUOUS_RULES`).
//
// Todo importe es un entero en centavos (ADR-0012). Aquí no hay `float`.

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

/** ¿Se cumple esta condición de una regla con las opciones elegidas? */
function holds(condition, selection) {
  const n = (selection[condition.group] ?? []).length;
  if (condition.includes !== undefined)
    return (selection[condition.group] ?? []).includes(condition.includes);
  if (condition.count !== undefined) return n === condition.count;
  if (condition.count_at_least !== undefined) return n >= condition.count_at_least;
  throw new Error(`Condición desconocida: ${JSON.stringify(condition)}`);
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
  }

  const quantity = input.quantity ?? 1;
  if (!Number.isInteger(quantity) || quantity < 1) return fail('INVALID_QUANTITY');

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
    const chosen = chosenOf(group, given);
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
