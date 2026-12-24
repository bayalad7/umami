// catalog-file.ts — lee los catálogos y los casos de contracts/examples/pricing/ para las pruebas (el equivalente de
// catalogfile en Go). No es parte del paquete: solo lo usan las pruebas.
//
// Cómo funciona: los catálogos de ejemplo usan llaves de texto («ceviche», «seafood», «pescado»); el menú de Umami usa
// ids. Aquí cada llave se vuelve un id con un prefijo por tipo («p:ceviche», «g:ceviche/seafood»…), para que no se
// confundan, por ejemplo, la opción «pastor» del taco con la del combo. Las respuestas se traducen de vuelta a llaves
// para compararlas con lo que espera cada caso.

import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import type { EditorProduct } from '../price-table';
import type {
  BranchAdjustments,
  Condition,
  ItemRequest,
  PricingError,
  PricingMenu,
  Product,
} from '../pricing';

/** La carpeta de los casos, vista desde este archivo. */
export const pricingDir = fileURLToPath(
  new URL('../../../../contracts/examples/pricing/', import.meta.url),
);

// ---- Las formas de los archivos (solo lo que se lee) ----

interface JsonCondition {
  group: string;
  includes?: string;
  count?: number;
  count_at_least?: number;
}
interface JsonProduct {
  key: string;
  name: string;
  station: 'cold' | 'hot' | 'bar';
  variants: { key: string; name: string; unit: 'size' | 'piece' | 'unit' }[];
  option_groups: {
    key: string;
    name: string;
    min: number;
    max: number;
    default: string | null;
    applies_to_variants: string[] | null;
    allow_repeats: boolean;
    options: { key: string; name: string; price_delta_cents: number }[];
  }[];
  price_rules: {
    key: string;
    variant: string | null;
    when: JsonCondition[];
    price_cents: number;
  }[];
}
interface JsonBranch {
  price_overrides?: Record<string, number>;
  disabled_products?: string[];
  sold_out_products?: string[];
  sold_out_options?: Record<string, Record<string, string[]>>;
}
interface JsonCatalog {
  products: JsonProduct[];
  branches?: Record<string, JsonBranch>;
}

/** La entrada de un caso de precio u opciones ofrecidas. */
export interface CaseInput {
  product: string;
  branch?: string;
  variant?: string;
  options?: Record<string, string[]>;
  quantity?: number;
}

/** Un caso: su id, su entrada y lo que se espera (su forma depende del tipo de archivo). */
export interface Case {
  id: string;
  input: CaseInput;
  expected: unknown;
}

/** Un archivo de casos. */
export interface CaseFile {
  name: string;
  /**
   * `from_price` (el «precio desde», ADR-0029) lo calcula solo el servidor: `@umami/domain` no lo implementa y sus
   * pruebas se saltan esos archivos.
   */
  kind: 'price' | 'offered_options' | 'tax_breakdown' | 'from_price';
  cases: Case[];
}

// ---- Las llaves con prefijo ----

export const productId = (p: string) => `p:${p}`;
export const variantId = (p: string, v: string) => `v:${p}/${v}`;
export const groupId = (p: string, g: string) => `g:${p}/${g}`;
export const optionId = (p: string, g: string, o: string) => `o:${p}/${g}/${o}`;
export const ruleId = (r: string) => `r:${r}`;
export const branchId = (b: string) => `b:${b}`;

/** La llave del catálogo de un id: lo que va después del último «/» (o del prefijo, si no hay «/»). */
const keyOf = (id: string) => id.slice(Math.max(id.lastIndexOf('/'), id.indexOf(':')) + 1);
/** La llave de una regla: todo lo que va después de «r:» (las llaves de regla llevan «/»). */
const ruleKeyOf = (id: string) => id.slice(2);

/** Lee un JSON sin tipo; quien llama dice su forma con `as` (los archivos de ejemplo son de confianza). */
function readJson(path: string): unknown {
  return JSON.parse(readFileSync(path, 'utf8'));
}

/** Arma el menú de un catálogo de ejemplo. */
export function loadCatalog(business: string): PricingMenu {
  const cat = readJson(`${pricingDir}${business}/catalog.json`) as JsonCatalog;
  const products = new Map<string, Product>();
  for (const p of cat.products) {
    products.set(productId(p.key), {
      id: productId(p.key),
      active: true,
      variantIds: p.variants.map((v) => variantId(p.key, v.key)),
      groups: p.option_groups.map((g) => ({
        id: groupId(p.key, g.key),
        min: g.min,
        max: g.max,
        defaultOptionId: g.default === null ? null : optionId(p.key, g.key, g.default),
        allowRepeats: g.allow_repeats,
        variantIds:
          g.applies_to_variants === null
            ? null
            : g.applies_to_variants.map((v) => variantId(p.key, v)),
        options: g.options.map((o) => ({
          id: optionId(p.key, g.key, o.key),
          priceDeltaCents: o.price_delta_cents,
        })),
      })),
      rules: p.price_rules.map((r) => ({
        id: ruleId(r.key),
        variantId: r.variant === null ? null : variantId(p.key, r.variant),
        priceCents: r.price_cents,
        conditions: r.when.map((c): Condition => {
          const g = groupId(p.key, c.group);
          if (c.includes !== undefined)
            return { kind: 'includes', groupId: g, optionId: optionId(p.key, c.group, c.includes) };
          if (c.count !== undefined) return { kind: 'count', groupId: g, n: c.count };
          return { kind: 'count_at_least', groupId: g, n: c.count_at_least ?? 0 };
        }),
      })),
    });
  }
  const branches = new Map<string, BranchAdjustments>();
  for (const [key, b] of Object.entries(cat.branches ?? {})) {
    const soldOutOptions = new Set<string>();
    for (const [p, groups] of Object.entries(b.sold_out_options ?? {})) {
      for (const [g, opts] of Object.entries(groups))
        for (const o of opts) soldOutOptions.add(optionId(p, g, o));
    }
    branches.set(branchId(key), {
      disabledProducts: new Set((b.disabled_products ?? []).map(productId)),
      priceOverrides: new Map(
        Object.entries(b.price_overrides ?? {}).map(([r, cents]) => [ruleId(r), cents]),
      ),
      soldOutProducts: new Set((b.sold_out_products ?? []).map(productId)),
      soldOutOptions,
    });
  }
  return { products, branches };
}

/**
 * Los productos de un catálogo de ejemplo como los edita el editor (`ProductInput`), con los mismos ids con prefijo
 * que `loadCatalog`: la llave del producto → su documento.
 */
export function loadEditorProducts(business: string): Map<string, EditorProduct> {
  const cat = readJson(`${pricingDir}${business}/catalog.json`) as JsonCatalog;
  const out = new Map<string, EditorProduct>();
  cat.products.forEach((p, sort) => {
    const doc: EditorProduct = {
      category_id: 'c:ejemplo',
      name: p.name,
      description: null,
      station_kind: p.station,
      tax_profile_id: 't:iva16',
      image_url: null,
      active: true,
      sort,
      variants: p.variants.map((v) => ({
        id: variantId(p.key, v.key),
        name: v.name,
        unit: v.unit,
      })),
      option_groups: p.option_groups.map((g) => ({
        id: groupId(p.key, g.key),
        name: g.name,
        min: g.min,
        max: g.max,
        default_option_id: g.default === null ? null : optionId(p.key, g.key, g.default),
        allow_repeats: g.allow_repeats,
        variant_ids:
          g.applies_to_variants === null
            ? null
            : g.applies_to_variants.map((v) => variantId(p.key, v)),
        options: g.options.map((o) => ({
          id: optionId(p.key, g.key, o.key),
          name: o.name,
          price_delta_cents: o.price_delta_cents,
        })),
      })),
      price_rules: p.price_rules.map((r) => ({
        id: ruleId(r.key),
        variant_id: r.variant === null ? null : variantId(p.key, r.variant),
        price_cents: r.price_cents,
        conditions: r.when.map((c) => {
          const g = groupId(p.key, c.group);
          if (c.includes !== undefined)
            return {
              group_id: g,
              kind: 'includes' as const,
              option_id: optionId(p.key, c.group, c.includes),
            };
          if (c.count !== undefined) return { group_id: g, kind: 'count' as const, n: c.count };
          return { group_id: g, kind: 'count_at_least' as const, n: c.count_at_least ?? 0 };
        }),
      })),
    };
    out.set(p.key, doc);
  });
  return out;
}

/** Los negocios de ejemplo (cada carpeta con un catalog.json). */
export function businesses(): string[] {
  return readdirSync(pricingDir, { withFileTypes: true })
    .filter((d) => d.isDirectory())
    .map((d) => d.name)
    .sort();
}

/** Los archivos de casos de una carpeta ('' = la raíz, con el desglose de IVA), en orden alfabético. */
export function caseFiles(folder: string): CaseFile[] {
  const dir = `${pricingDir}${folder}${folder === '' ? '' : '/'}`;
  return readdirSync(dir)
    .filter((f) => f.endsWith('.json') && f !== 'catalog.json')
    .sort()
    .map((f) => {
      const doc = readJson(`${dir}${f}`) as { kind?: CaseFile['kind']; cases: Case[] };
      return { name: f.replace(/\.json$/, ''), kind: doc.kind ?? 'price', cases: doc.cases };
    });
}

/** Convierte la entrada de un caso en una petición con ids. */
export function requestOf(input: CaseInput): ItemRequest {
  const selections: Record<string, string[]> = {};
  for (const [g, opts] of Object.entries(input.options ?? {})) {
    selections[groupId(input.product, g)] = opts.map((o) => optionId(input.product, g, o));
  }
  return {
    productId: productId(input.product),
    ...(input.branch === undefined ? {} : { branchId: branchId(input.branch) }),
    ...(input.variant === undefined ? {} : { variantId: variantId(input.product, input.variant) }),
    selections,
    ...(input.quantity === undefined ? {} : { quantity: input.quantity }),
  };
}

/** Un error de precio con llaves, en la forma de los casos: `{ error: { code, group, option, rules } }`. */
export function errorAsCase(error: PricingError): unknown {
  return {
    error: {
      code: error.code,
      ...(error.groupId === undefined ? {} : { group: keyOf(error.groupId) }),
      ...(error.optionId === undefined ? {} : { option: keyOf(error.optionId) }),
      ...(error.ruleIds === undefined ? {} : { rules: error.ruleIds.map(ruleKeyOf) }),
    },
  };
}

/** Un precio en la forma de los casos. */
export function priceAsCase(unit: number, line: number, rule: string): unknown {
  return { unit_price_cents: unit, line_total_cents: line, matched_rule: ruleKeyOf(rule) };
}

/** Las opciones ofrecidas en la forma de los casos (llaves de grupo → llaves de opción). */
export function offeredAsCase(
  offered: ReadonlyMap<string, readonly string[]>,
  complete: boolean,
): unknown {
  const out: Record<string, string[]> = {};
  for (const [g, opts] of offered) out[keyOf(g)] = opts.map(keyOf);
  return { offered: out, complete };
}
