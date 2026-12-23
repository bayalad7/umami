// La prueba central de @umami/domain («Terminada cuando» de la 1.3.3): la vista previa de precio pasa EXACTAMENTE los
// mismos casos de contracts/examples/pricing/ que el servidor en Go (catalog.TestSharedPricingCases) y que la
// calculadora de referencia (verify.mjs): precio de un artículo, opciones ofrecidas y desglose de IVA, en todos los
// negocios de ejemplo. Si TypeScript diera otra cosa en un solo caso, la pantalla y el servidor no coincidirían.

import { describe, expect, it } from 'vitest';

import { taxBreakdown } from './money';
import { offeredOptions, priceItem } from './pricing';
import {
  businesses,
  caseFiles,
  errorAsCase,
  loadCatalog,
  offeredAsCase,
  priceAsCase,
  requestOf,
  type Case,
} from './test/catalog-file';

/** Los casos que corre la calculadora de referencia (`node contracts/examples/pricing/verify.mjs`). */
const REFERENCE_CASES = 92;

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
    for (const file of caseFiles(business)) {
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

  it('corrió todos los casos de la referencia, en al menos dos negocios', () => {
    expect(businesses().length).toBeGreaterThanOrEqual(2);
    expect(ran).toBe(REFERENCE_CASES);
  });
});
