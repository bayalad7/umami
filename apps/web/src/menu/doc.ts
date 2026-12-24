/**
 * El documento que edita el editor del menú (`ProductInput` del contrato) y lo que se le hace: agregar, quitar, cambiar
 * y mover presentaciones, grupos y opciones, y copiar un grupo de otro producto. Son funciones puras: reciben el
 * documento y regresan otro, sin tocar el que recibieron; así se prueban con datos y React sabe qué volver a pintar.
 *
 * Cómo funciona con los ids: cada pieza nueva recibe su id aquí (un UUIDv7 que da `makeId`, ADR-0013), antes de
 * guardar: una regla de precio puede apuntar a una opción que todavía no existe en el servidor (contrato,
 * `ProductInput`). Las pruebas pasan un contador en lugar de `newId`.
 *
 * Por qué quitar una pieza también quita sus reglas: una regla que apunta a una presentación u opción que ya no está
 * sería un problema de la validación (`RULE_UNKNOWN_VARIANT`, `CONDITION_UNKNOWN_OPTION`) que la persona no podría
 * arreglar desde la tabla. La confirmación de «Guardar» dice cuántos precios se quitan.
 *
 * @packageDocumentation
 */

import type { EditorProduct } from '@umami/domain';

import type { MenuProduct } from './api';

/** Una presentación del documento. */
export type EditorVariant = EditorProduct['variants'][number];
/** Un grupo de opciones del documento. */
export type EditorGroup = EditorProduct['option_groups'][number];
/** Una opción de un grupo. */
export type EditorOption = EditorGroup['options'][number];

/** Da el id de una pieza nueva. */
export type MakeId = () => string;

/**
 * El documento de un producto guardado: lo mismo sin lo que no se manda (su id, si está archivado y su último
 * guardado). Copia cada lista, para que editar el documento nunca cambie la respuesta guardada en la caché.
 */
export function docOfProduct(p: MenuProduct): EditorProduct {
  return {
    category_id: p.category_id,
    name: p.name,
    description: p.description,
    station_kind: p.station_kind,
    tax_profile_id: p.tax_profile_id,
    image_url: p.image_url,
    active: p.active,
    sort: p.sort,
    variants: p.variants.map((v) => ({ ...v })),
    option_groups: p.option_groups.map((g) => ({
      id: g.id,
      name: g.name,
      min: g.min,
      max: g.max,
      default_option_id: g.default_option_id,
      allow_repeats: g.allow_repeats,
      variant_ids: g.variant_ids === null ? null : [...g.variant_ids],
      options: g.options.map((o) => ({
        id: o.id,
        name: o.name,
        price_delta_cents: o.price_delta_cents,
      })),
    })),
    price_rules: p.price_rules.map((r) => ({
      ...r,
      conditions: r.conditions.map((c) => ({ ...c })),
    })),
  };
}

/**
 * Un producto nuevo: sin nombre, en la sección y con el perfil de impuestos dados, a la venta, con una sola
 * presentación («Normal», de uno en uno) y sin grupos ni precios. La tabla de precios queda con una celda por llenar.
 */
export function blankProduct(
  categoryId: string,
  taxProfileId: string,
  sort: number,
  makeId: MakeId,
): EditorProduct {
  return {
    category_id: categoryId,
    name: '',
    description: null,
    station_kind: 'hot',
    tax_profile_id: taxProfileId,
    image_url: null,
    active: true,
    sort,
    variants: [{ id: makeId(), name: 'Normal', unit: 'unit' }],
    option_groups: [],
    price_rules: [],
  };
}

/**
 * Mueve un elemento de una lista un lugar hacia arriba (`-1`) o hacia abajo (`+1`). Si ya está en la orilla, regresa
 * la lista igual.
 *
 * Concepto — genérico con restricción: `T extends { id: string }` acepta listas de cualquier cosa que tenga `id`.
 */
export function move<T extends { readonly id: string }>(
  list: readonly T[],
  id: string,
  delta: -1 | 1,
): T[] {
  const from = list.findIndex((x) => x.id === id);
  const to = from + delta;
  if (from < 0 || to < 0 || to >= list.length) return [...list];
  const out = [...list];
  const a = out[from];
  const b = out[to];
  // Con `noUncheckedIndexedAccess`, leer una posición puede dar `undefined`; aquí ya se revisó que las dos existen.
  if (a === undefined || b === undefined) return out;
  out[from] = b;
  out[to] = a;
  return out;
}

// ---------------------------------------------------------------------------------------------------------------
// Presentaciones
// ---------------------------------------------------------------------------------------------------------------

/** Agrega una presentación vacía al final. */
export function addVariant(doc: EditorProduct, makeId: MakeId): EditorProduct {
  return { ...doc, variants: [...doc.variants, { id: makeId(), name: '', unit: 'size' }] };
}

/** Cambia el nombre o la unidad de una presentación. */
export function updateVariant(
  doc: EditorProduct,
  id: string,
  patch: Partial<Omit<EditorVariant, 'id'>>,
): EditorProduct {
  return { ...doc, variants: doc.variants.map((v) => (v.id === id ? { ...v, ...patch } : v)) };
}

/**
 * Quita una presentación, sus precios y su mención en los grupos que aplican solo a algunas. Si un grupo se quedaba sin
 * presentaciones, vuelve a aplicar a todas (`variant_ids` nulo): el contrato no admite una lista vacía.
 */
export function removeVariant(doc: EditorProduct, id: string): EditorProduct {
  return {
    ...doc,
    variants: doc.variants.filter((v) => v.id !== id),
    option_groups: doc.option_groups.map((g) => {
      if (!g.variant_ids?.includes(id)) return g;
      const rest = g.variant_ids.filter((v) => v !== id);
      return { ...g, variant_ids: rest.length === 0 ? null : rest };
    }),
    price_rules: doc.price_rules.filter((r) => r.variant_id !== id),
  };
}

// ---------------------------------------------------------------------------------------------------------------
// Grupos y opciones
// ---------------------------------------------------------------------------------------------------------------

/** Agrega un grupo vacío al final: obligatorio, elige 1, en todas las presentaciones. */
export function addGroup(doc: EditorProduct, makeId: MakeId): EditorProduct {
  const group: EditorGroup = {
    id: makeId(),
    name: '',
    min: 1,
    max: 1,
    default_option_id: null,
    allow_repeats: false,
    variant_ids: null,
    options: [],
  };
  return { ...doc, option_groups: [...doc.option_groups, group] };
}

/** Cambia los datos de un grupo (no sus opciones: para eso, las funciones de opciones). */
export function updateGroup(
  doc: EditorProduct,
  id: string,
  patch: Partial<Omit<EditorGroup, 'id' | 'options'>>,
): EditorProduct {
  return {
    ...doc,
    option_groups: doc.option_groups.map((g) => (g.id === id ? { ...g, ...patch } : g)),
  };
}

/** Quita un grupo y los precios que dependen de él (sus condiciones ya no se podrían cumplir). */
export function removeGroup(doc: EditorProduct, id: string): EditorProduct {
  return {
    ...doc,
    option_groups: doc.option_groups.filter((g) => g.id !== id),
    price_rules: doc.price_rules.filter((r) => !r.conditions.some((c) => c.group_id === id)),
  };
}

/** Cambia el orden de los grupos (el orden en que el cliente responde). */
export function moveGroup(doc: EditorProduct, id: string, delta: -1 | 1): EditorProduct {
  return { ...doc, option_groups: move(doc.option_groups, id, delta) };
}

/** Cambia las opciones de un grupo con `change`. */
function withOptions(
  doc: EditorProduct,
  groupId: string,
  change: (options: readonly EditorOption[]) => EditorOption[],
): EditorProduct {
  return {
    ...doc,
    option_groups: doc.option_groups.map((g) =>
      g.id === groupId ? { ...g, options: change(g.options) } : g,
    ),
  };
}

/** Agrega una opción vacía, sin recargo, al final de un grupo. */
export function addOption(doc: EditorProduct, groupId: string, makeId: MakeId): EditorProduct {
  return withOptions(doc, groupId, (options) => [
    ...options,
    { id: makeId(), name: '', price_delta_cents: 0 },
  ]);
}

/** Cambia el nombre o el recargo de una opción. */
export function updateOption(
  doc: EditorProduct,
  groupId: string,
  id: string,
  patch: Partial<Omit<EditorOption, 'id'>>,
): EditorProduct {
  return withOptions(doc, groupId, (options) =>
    options.map((o) => (o.id === id ? { ...o, ...patch } : o)),
  );
}

/** Cambia el orden de las opciones de un grupo. */
export function moveOption(
  doc: EditorProduct,
  groupId: string,
  id: string,
  delta: -1 | 1,
): EditorProduct {
  return withOptions(doc, groupId, (options) => move(options, id, delta));
}

/**
 * Quita una opción, los precios que piden esa opción y, si era la que venía elegida, deja el grupo sin opción por
 * omisión.
 */
export function removeOption(doc: EditorProduct, groupId: string, id: string): EditorProduct {
  const next = withOptions(doc, groupId, (options) => options.filter((o) => o.id !== id));
  return {
    ...next,
    option_groups: next.option_groups.map((g) =>
      g.id === groupId && g.default_option_id === id ? { ...g, default_option_id: null } : g,
    ),
    price_rules: next.price_rules.filter(
      (r) => !r.conditions.some((c) => c.kind === 'includes' && c.option_id === id),
    ),
  };
}

/**
 * Copia un grupo de otro producto al final de este («Picor» es igual en el ceviche y en el aguachile): con ids nuevos
 * para el grupo y cada opción (las piezas de otro producto no se comparten), la opción por omisión apuntando a su copia
 * y en todas las presentaciones (las del otro producto no son de este). Si ya hay un grupo con ese nombre, la copia
 * se llama «Picor (copia)»: los nombres de los grupos de un producto no se repiten.
 *
 * No copia precios: la tabla de precios de este producto es suya.
 */
export function copyGroup(doc: EditorProduct, source: EditorGroup, makeId: MakeId): EditorProduct {
  const ids = new Map(source.options.map((o) => [o.id, makeId()]));
  const taken = new Set(doc.option_groups.map((g) => g.name));
  const copy: EditorGroup = {
    id: makeId(),
    name: taken.has(source.name) ? `${source.name} (copia)` : source.name,
    min: source.min,
    max: source.max,
    default_option_id:
      source.default_option_id === null ? null : (ids.get(source.default_option_id) ?? null),
    allow_repeats: source.allow_repeats,
    variant_ids: null,
    options: source.options.map((o) => ({
      id: ids.get(o.id) ?? makeId(),
      name: o.name,
      price_delta_cents: o.price_delta_cents,
    })),
  };
  return { ...doc, option_groups: [...doc.option_groups, copy] };
}

/** «Obligatorio · elige 1», «Opcional · hasta 3», «Obligatorio · elige de 1 a 2»: cómo se lee la regla de un grupo. */
export function groupRuleText(g: Pick<EditorGroup, 'min' | 'max'>): string {
  const kind = g.min > 0 ? 'Obligatorio' : 'Opcional';
  if (g.min === g.max) return `${kind} · elige ${String(g.max)}`;
  if (g.min === 0) return `${kind} · hasta ${String(g.max)}`;
  return `${kind} · elige de ${String(g.min)} a ${String(g.max)}`;
}
