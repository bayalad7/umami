// fromPublicMenu contra respuestas REALES del servidor: las que guardan las pruebas de Go en contracts/fixtures/
// responses/ (y que check-responses.mjs valida contra el contrato). Con el menú público de la sucursal norte de la
// taquería, la vista previa tiene que dar lo mismo que la cotización que respondió el servidor para el mismo carrito
// (post-quotes-200.json): así se comprueba la cadena completa, del JSON de la API al precio en pantalla.

import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import type { Schemas } from '@umami/api-client';
import { describe, expect, it } from 'vitest';

import { fromPublicMenu, offeredOptions, priceItem } from './pricing';

/** Lee el cuerpo de una respuesta guardada (sin tipo: quien llama dice cuál es, con `as`). */
function fixtureBody(name: string): unknown {
  const path = fileURLToPath(
    new URL(`../../../contracts/fixtures/responses/${name}.json`, import.meta.url),
  );
  return (JSON.parse(readFileSync(path, 'utf8')) as { body: unknown }).body;
}

// `as` le dice a TypeScript qué forma tiene el JSON: aquí es de confianza (check-responses.mjs lo valida contra el contrato).
const publicMenu = fixtureBody('get-branch-menu-200') as Schemas['PublicMenu'];
const quote = fixtureBody('post-quotes-200') as Schemas['Quote'];
const menu = fromPublicMenu(publicMenu);
const branchId = publicMenu.branch_id;

/** Busca un id por nombre en el menú público (los ids de las respuestas guardadas son fijos, pero los nombres se leen). */
function find(product: string, group?: string, option?: string, variant?: string) {
  const p = publicMenu.categories.flatMap((c) => c.products).find((x) => x.name === product);
  if (p === undefined) throw new Error(`no está el producto ${product}`);
  const g = group === undefined ? undefined : p.option_groups.find((x) => x.name === group);
  const o = option === undefined ? undefined : g?.options.find((x) => x.name === option);
  const v = variant === undefined ? undefined : p.variants.find((x) => x.name === variant);
  return { productId: p.id, groupId: g?.id ?? '', optionId: o?.id ?? '', variantId: v?.id };
}

describe('fromPublicMenu con el menú público real de la sucursal norte', () => {
  it('da el mismo precio que la cotización del servidor para el mismo carrito', () => {
    // El carrito de post-quotes-200: 2 tacos de pastor con queso y un agua grande de jamaica.
    const pastor = find('Taco', 'Proteína', 'Pastor');
    const queso = find('Taco', 'Extras', 'Queso');
    const agua = find('Agua fresca', 'Sabor', 'Jamaica', 'Grande');
    const tacos = priceItem(menu, {
      productId: pastor.productId,
      branchId,
      selections: { [pastor.groupId]: [pastor.optionId], [queso.groupId]: [queso.optionId] },
      quantity: 2,
    });
    const water = priceItem(menu, {
      productId: agua.productId,
      branchId,
      ...(agua.variantId === undefined ? {} : { variantId: agua.variantId }),
      selections: { [agua.groupId]: [agua.optionId] },
    });
    expect(tacos.ok && water.ok).toBe(true);
    if (!tacos.ok || !water.ok) return;
    expect([tacos.unitPriceCents, tacos.lineTotalCents]).toEqual([
      quote.items[0]?.unit_price_cents,
      quote.items[0]?.line_total_cents,
    ]);
    expect(water.lineTotalCents).toBe(quote.items[1]?.line_total_cents);
    expect(tacos.lineTotalCents + water.lineTotalCents).toBe(quote.subtotal_cents);
  });

  it('el suadero agotado hoy no se vende ni se ofrece', () => {
    const suadero = find('Taco', 'Proteína', 'Suadero');
    const priced = priceItem(menu, {
      productId: suadero.productId,
      branchId,
      selections: { [suadero.groupId]: [suadero.optionId] },
    });
    expect(priced).toEqual({
      ok: false,
      error: { code: 'PRODUCT_UNAVAILABLE', groupId: suadero.groupId, optionId: suadero.optionId },
    });
    const offered = offeredOptions(menu, { productId: suadero.productId, branchId });
    expect(offered.ok && offered.offered.get(suadero.groupId)?.includes(suadero.optionId)).toBe(
      false,
    );
  });
});
