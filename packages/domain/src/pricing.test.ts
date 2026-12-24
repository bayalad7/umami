// La prueba central de @umami/domain («Terminada cuando» de la 1.3.3): la vista previa de precio pasa EXACTAMENTE los
// mismos casos de contracts/examples/pricing/ que el servidor en Go (catalog.TestSharedPricingCases) y que la
// calculadora de referencia (verify.mjs): precio de un artículo, opciones ofrecidas y desglose de IVA, en todos los
// negocios de ejemplo. Si TypeScript diera otra cosa en un solo caso, la pantalla y el servidor no coincidirían.

import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

import { describe, expect, it } from 'vitest';

import { taxBreakdown } from './money';
import { offeredOptions, priceItem, type Product } from './pricing';
import {
  businesses,
  caseFiles,
  errorAsCase,
  loadCatalog,
  offeredAsCase,
  priceAsCase,
  pricingDir,
  requestOf,
  type Case,
} from './test/catalog-file';

/**
 * Cuántos casos hay en contracts/examples/pricing/, contados aparte de `caseFiles`: recorre TODAS las carpetas y suma
 * los `cases` de cada JSON. Si el lector se saltara un archivo o una carpeta, los números no coincidirían; y agregar un
 * caso no obliga a cambiar esta prueba.
 */
function casesOnDisk(): number {
  return (
    readdirSync(pricingDir, { recursive: true, encoding: 'utf8' })
      .filter((f) => f.endsWith('.json'))
      .map(
        (f) =>
          JSON.parse(readFileSync(join(pricingDir, f), 'utf8')) as {
            kind?: string;
            cases?: unknown[];
          },
      )
      // El «precio desde» lo calcula solo el servidor (ADR-0029): esos casos no son de este paquete.
      .filter((doc) => doc.kind !== 'from_price')
      .reduce((sum, doc) => sum + (doc.cases?.length ?? 0), 0)
  );
}

let ran = 0;

describe('casos compartidos de precio', () => {
  for (const file of caseFiles('')) {
    describe(file.name, () => {
      it.each(file.cases.map((c): [string, Case] => [c.id, c]))('%s', (_, c) => {
        ran += 1;
        const input = c.input as unknown as { total_cents: number; rate_bps: number };
        const { baseCents, taxCents } = taxBreakdown(input.total_cents, input.rate_bps);
        expect({ base_cents: baseCents, tax_cents: taxCents }).toEqual(c.expected);
      });
    });
  }

  for (const business of businesses()) {
    const menu = loadCatalog(business);
    // El «precio desde» lo calcula solo el servidor (ADR-0029); la pantalla lo muestra tal cual.
    for (const file of caseFiles(business).filter((f) => f.kind !== 'from_price')) {
      describe(`${business}/${file.name}`, () => {
        it.each(file.cases.map((c): [string, Case] => [c.id, c]))('%s', (_, c) => {
          ran += 1;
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

  it('corrió todos los casos que hay en la carpeta, en al menos dos negocios', () => {
    expect(businesses().length).toBeGreaterThanOrEqual(2);
    expect(casesOnDisk()).toBeGreaterThan(0);
    expect(ran).toBe(casesOnDisk());
  });
});

describe('offeredOptions con grupos muy grandes', () => {
  /** Un producto con un solo grupo de `n` opciones y una regla que pide exactamente `priced` respuestas. */
  function bigProduct(n: number, min: number, max: number, allowRepeats: boolean, priced: number) {
    const options = Array.from({ length: n }, (_, i) => ({
      id: `o${String(i)}`,
      priceDeltaCents: 0,
    }));
    const product: Product = {
      id: 'p',
      active: true,
      variantIds: ['v'],
      groups: [
        { id: 'g', min, max, defaultOptionId: null, allowRepeats, variantIds: null, options },
      ],
      rules: [
        {
          id: 'r',
          variantId: null,
          priceCents: 100,
          conditions: [{ kind: 'count', groupId: 'g', n: priced }],
        },
      ],
    };
    return { products: new Map([['p', product]]), branches: new Map() };
  }

  it('elegir las 50 de 50 no congela la pantalla: hay una sola forma y todas se ofrecen', () => {
    const r = offeredOptions(bigProduct(50, 50, 50, false, 50), { productId: 'p' });
    expect(r.ok && r.offered.get('g')?.length).toBe(50);
  });

  it('si no se pueden revisar todas las combinaciones, ofrece todas las que caben, no solo las últimas', () => {
    // 15 opciones repetibles hasta 6 veces: cada opción se puede revisar, pero entre todas se acaba el presupuesto.
    // Antes salían las primeras 12 como «sin precio» y las últimas 3 como ofrecidas.
    const r = offeredOptions(bigProduct(15, 0, 6, true, 99), { productId: 'p' });
    expect(r.ok && r.offered.get('g')?.length).toBe(15);
  });
});
