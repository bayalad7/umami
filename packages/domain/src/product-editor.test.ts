// Pruebas de lo que el editor usa además de la tabla (sesión 1.3.5): la vista previa del producto en edición calcula
// lo mismo que el servidor (los casos compartidos de precio, sin ajustes de sucursal, con las reglas pasadas por la tabla
// de precios) y el resumen de cambios dice lo que cambia (CU-022 paso 4).

import { describe, expect, it } from 'vitest';

import { priceTableOf, rulesOfTable, setCell, type EditorProduct } from './price-table';
import { offeredOptions, priceItem } from './pricing';
import { describeChanges, previewMenuOf, summarizeChanges } from './product-editor';
import {
  businesses,
  caseFiles,
  errorAsCase,
  loadEditorProducts,
  offeredAsCase,
  priceAsCase,
  productId,
  requestOf,
  ruleId,
  type Case,
} from './test/catalog-file';

describe('previewMenuOf', () => {
  let ran = 0;
  for (const business of businesses()) {
    const products = loadEditorProducts(business);
    // El «precio desde» lo calcula solo el servidor (ADR-0029): el editor no lo necesita.
    for (const file of caseFiles(business).filter((f) => f.kind !== 'from_price')) {
      // Los casos de un producto del catálogo sin sucursal: los que el editor puede calcular con un solo producto.
      const cases = file.cases.filter(
        (c) => c.input.branch === undefined && products.has(c.input.product),
      );
      if (cases.length === 0) continue;
      describe(`${business}/${file.name}`, () => {
        it.each(cases.map((c): [string, Case] => [c.id, c]))('%s', (_, c) => {
          ran += 1;
          const doc = products.get(c.input.product);
          if (doc === undefined) throw new Error(`falta ${c.input.product}`);
          // Las reglas pasan por la tabla de precios, como en el editor.
          const edited = { ...doc, price_rules: rulesOfTable(priceTableOf(doc)) };
          const menu = previewMenuOf(edited, { productId: productId(c.input.product) });
          const req = requestOf(c.input);
          if (file.kind === 'offered_options') {
            const r = offeredOptions(menu, req);
            expect(r.ok ? offeredAsCase(r.offered, r.complete) : errorAsCase(r.error)).toEqual(
              c.expected,
            );
          } else {
            const r = priceItem(menu, req);
            expect(
              r.ok
                ? priceAsCase(r.unitPriceCents, r.lineTotalCents, r.ruleId)
                : errorAsCase(r.error),
            ).toEqual(c.expected);
          }
        });
      });
    }
  }
  it('corrió casos de los dos negocios', () => {
    expect(ran).toBeGreaterThan(50);
  });

  it('un precio cambiado en la tabla se ve al momento en la vista previa', () => {
    const ceviche = loadEditorProducts('el-machin').get('ceviche');
    if (ceviche === undefined) throw new Error('falta el ceviche');
    const table = priceTableOf(ceviche);
    const fish = ruleId('ceviche/liter/seafood=pescado/seafood#1');
    const row = table.rows.find((r) => Object.values(r.cells).some((c) => c.ruleId === fish));
    if (row === undefined) throw new Error('falta la fila del pescado');
    const liter = 'v:ceviche/liter';
    const next = {
      ...ceviche,
      price_rules: rulesOfTable(setCell(table, row.id, liter, 24000, 'x')),
    };
    const r = priceItem(previewMenuOf(next), {
      productId: 'editing',
      variantId: liter,
      selections: { 'g:ceviche/seafood': ['o:ceviche/seafood/pescado'] },
      quantity: 2,
    });
    expect(r.ok && r.lineTotalCents).toBe(48000);
  });
});

describe('summarizeChanges y describeChanges', () => {
  const ceviche = loadEditorProducts('el-machin').get('ceviche');
  if (ceviche === undefined) throw new Error('falta el ceviche');

  it('sin cambios no hay nada que decir', () => {
    expect(describeChanges(summarizeChanges(ceviche, structuredClone(ceviche)))).toEqual([]);
  });

  it('un producto nuevo dice cuántas presentaciones y precios trae', () => {
    expect(describeChanges(summarizeChanges(null, ceviche))).toEqual([
      'Producto nuevo con 3 presentaciones y 15 precios',
    ]);
  });

  it('cuenta precios, piezas y datos del producto (CU-022 paso 4)', () => {
    const after: EditorProduct = structuredClone(ceviche);
    // Tres precios suben, una regla cambia de condiciones y una sale.
    for (const r of after.price_rules.slice(0, 3)) r.price_cents += 1000;
    const reshaped = after.price_rules[3];
    if (reshaped === undefined) throw new Error('faltan reglas');
    reshaped.conditions = reshaped.conditions.slice(0, 1);
    after.price_rules.pop();
    // Una regla y una opción nuevas; una presentación renombrada; otro nombre y una foto.
    after.price_rules.push({ id: 'r:nueva', variant_id: null, price_cents: 5000, conditions: [] });
    after.option_groups[0]?.options.push({ id: 'o:callo', name: 'Callo', price_delta_cents: 0 });
    const half = after.variants[0];
    if (half === undefined) throw new Error('faltan presentaciones');
    half.name = 'Medio litro';
    after.name = 'Ceviche de la casa';
    after.image_url = 'https://fotos.example/ceviche.jpg';

    const changes = summarizeChanges(ceviche, after);
    expect(changes.prices).toEqual({ added: 1, removed: 1, changed: 3, reshaped: 1 });
    expect(describeChanges(changes)).toEqual([
      '3 precios cambian',
      '1 precio nuevo',
      '1 precio se quita',
      '1 precio cambia de combinación',
      '1 presentación cambia',
      '1 opción nueva',
      'Cambia: nombre y foto',
    ]);
  });

  it('mover una presentación, un grupo o una opción sí es un cambio: el cliente los ve en ese orden', () => {
    const after: EditorProduct = structuredClone(ceviche);
    after.variants.reverse();
    after.option_groups[0]?.options.reverse();
    const changes = summarizeChanges(ceviche, after);
    expect(changes.reordered).toEqual(['variants', 'options']);
    expect(describeChanges(changes)).toEqual(['Cambia el orden de: presentaciones y opciones']);
  });

  it('agregar o quitar una pieza no cuenta además como cambio de orden', () => {
    const after: EditorProduct = structuredClone(ceviche);
    after.variants.shift();
    after.option_groups[0]?.options.push({ id: 'o:callo', name: 'Callo', price_delta_cents: 0 });
    expect(summarizeChanges(ceviche, after).reordered).toEqual([]);
  });

  it('el orden de las condiciones o de las reglas no es un cambio', () => {
    const after: EditorProduct = structuredClone(ceviche);
    for (const r of after.price_rules) r.conditions.reverse();
    after.price_rules.reverse();
    expect(describeChanges(summarizeChanges(ceviche, after))).toEqual([]);
  });
});
