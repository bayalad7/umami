/**
 * Las reglas sin pantalla del carrito (CU-043): qué dice cada platillo con el menú de ahora, cuánto suma el pedido y qué
 * extras se sugieren. Los precios son la vista previa de `@umami/domain`, con los mismos casos que el servidor.
 *
 * @packageDocumentation
 */

import { priceItem, type PricingMenu } from '@umami/domain';

import type { PublicProduct, Storefront } from '../storefront/api';
import { groupsFor } from '../storefront/product';
import type { OrderLine } from './store';

/**
 * Cómo está un platillo del pedido con el menú de ahora. El pedido se guarda en el dispositivo, así que el menú pudo
 * cambiar desde que se armó:
 * - `ok`: se puede pedir, y cuánto cuesta.
 * - `sold-out`: el platillo o una de sus opciones se agotó por hoy.
 * - `changed`: sigue en el menú, pero ya no así (se quitó una opción o esa combinación ya no tiene precio).
 * - `gone`: ya no está en el menú.
 */
export type LineStatus =
  | { readonly kind: 'ok'; readonly cents: number }
  | { readonly kind: 'sold-out' }
  | { readonly kind: 'changed' }
  | { readonly kind: 'gone' };

/** Un platillo del pedido listo para pintarse. */
export interface CartLine {
  readonly line: OrderLine;
  /** El producto del menú de ahora; `undefined` si ya no está. */
  readonly product: PublicProduct | undefined;
  /** El nombre que tiene ahora en el menú o, si ya no está, el que tenía al agregarlo. */
  readonly name: string;
  /** La presentación y las opciones: «Litro · Pescado, Camarón · Sin picante»; vacío si no hay nada que decir. */
  readonly detail: string;
  readonly status: LineStatus;
}

/** Busca un platillo del menú de la página por su id. */
export function findProduct(page: Storefront, productId: string): PublicProduct | undefined {
  for (const category of page.menu.categories) {
    const product = category.products.find((p) => p.id === productId);
    if (product !== undefined) return product;
  }
  return undefined;
}

/**
 * La presentación y las opciones de un platillo en una línea. Las respuestas van en el orden del menú y una repetida
 * lleva su número: «2 Pastor, Bistec · Refresco». La presentación solo se dice si había de dónde elegir.
 */
export function describeLine(product: PublicProduct, line: OrderLine): string {
  const parts: string[] = [];
  const variant = product.variants.find((v) => v.id === line.variantId);
  if (variant !== undefined && product.variants.length > 1) parts.push(variant.name);
  for (const group of groupsFor(product, line.variantId)) {
    const chosen = line.selections[group.id] ?? [];
    const names = group.options.flatMap((o) => {
      const times = chosen.filter((id) => id === o.id).length;
      if (times === 0) return [];
      return [times === 1 ? o.name : `${String(times)} ${o.name}`];
    });
    if (names.length > 0) parts.push(names.join(', '));
  }
  return parts.join(' · ');
}

/** El pedido con el menú de ahora: cada platillo, cuántos se pueden pedir y cuánto suman. */
export interface Cart {
  readonly lines: readonly CartLine[];
  /** Cuántos platillos se pueden pedir (con sus cantidades). Los agotados o que ya no están no cuentan. */
  readonly count: number;
  readonly totalCents: number;
}

/** Arma el carrito. `menu` es el de la página, ya convertido con `fromPublicMenu`. */
export function buildCart(page: Storefront, menu: PricingMenu, lines: readonly OrderLine[]): Cart {
  let count = 0;
  let totalCents = 0;
  const cartLines = lines.map((line): CartLine => {
    const product = findProduct(page, line.productId);
    if (product === undefined)
      return { line, product, name: line.productName, detail: '', status: { kind: 'gone' } };
    const price = priceItem(menu, {
      productId: line.productId,
      branchId: page.menu.branch_id,
      variantId: line.variantId,
      selections: line.selections,
      quantity: line.quantity,
    });
    let status: LineStatus;
    if (price.ok) {
      count += line.quantity;
      totalCents += price.lineTotalCents;
      status = { kind: 'ok', cents: price.lineTotalCents };
    } else if (product.sold_out || price.error.code === 'PRODUCT_UNAVAILABLE') {
      status = { kind: 'sold-out' };
    } else {
      status = { kind: 'changed' };
    }
    return { line, product, name: product.name, detail: describeLine(product, line), status };
  });
  return { lines: cartLines, count, totalCents };
}

/** Una sección de extras sugeridos. */
export interface ExtraSection {
  readonly id: string;
  readonly name: string;
  readonly products: readonly { readonly product: PublicProduct; readonly cents: number }[];
}

/** Cuántas secciones y cuántos productos de cada una se sugieren: son para completar el pedido, no otro menú. */
export const MAX_EXTRA_SECTIONS = 3;
export const MAX_EXTRAS_PER_SECTION = 6;

/**
 * Los extras que se sugieren al revisar el pedido: lo que se agrega con un toque, por sección y en el orden del menú.
 *
 * Un extra es un producto a la venta con una sola presentación y sin preguntas (tostadas, un refresco) que el pedido
 * todavía no lleva. Se deduce del menú: el restaurante no marca nada, y sirve igual para una marisquería que para una
 * taquería.
 */
export function suggestedExtras(page: Storefront, lines: readonly OrderLine[]): ExtraSection[] {
  const inOrder = new Set(lines.map((l) => l.productId));
  const sections: ExtraSection[] = [];
  for (const category of page.menu.categories) {
    const products = category.products.flatMap((product) =>
      !product.sold_out &&
      product.from_price_cents !== null &&
      product.variants.length === 1 &&
      product.option_groups.length === 0 &&
      !inOrder.has(product.id)
        ? [{ product, cents: product.from_price_cents }]
        : [],
    );
    if (products.length > 0)
      sections.push({
        id: category.id,
        name: category.name,
        products: products.slice(0, MAX_EXTRAS_PER_SECTION),
      });
  }
  return sections.slice(0, MAX_EXTRA_SECTIONS);
}
