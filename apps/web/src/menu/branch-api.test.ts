// Pruebas de cómo se leen los ajustes de una sucursal para la vista previa del precio.

import type { Schemas } from '@umami/api-client';
import { describe, expect, it } from 'vitest';

import { adjustmentsOf, allPages } from './branch-api';

/** Un bloqueo de ejemplo; `archived` = ya se quitó. */
function block(
  productId: string | null,
  optionId: string | null,
  archived = false,
): Schemas['AvailabilityBlock'] {
  return {
    id: `b-${productId ?? optionId ?? ''}`,
    branch_id: 's1',
    product_id: productId,
    option_id: optionId,
    from_date: '2026-12-24',
    to_date: '2026-12-24',
    reason: null,
    created_by: null,
    created_at: '2026-12-24T18:00:00Z',
    archived_at: archived ? '2026-12-24T19:00:00Z' : null,
  };
}

describe('adjustmentsOf', () => {
  it('junta lo que no se vende, los precios propios y lo agotado; un bloqueo quitado no cuenta', () => {
    const settings: Schemas['BranchMenuSettings'] = {
      branch_id: 's1',
      menu_version: 3,
      products: [
        { product_id: 'p1', enabled: false, station_id: null, sort: null },
        { product_id: 'p2', enabled: true, station_id: 'st1', sort: 2 },
      ],
      price_overrides: [{ rule_id: 'r1', price_cents: 25000 }],
    };
    const adjustments = adjustmentsOf(settings, [
      block('p3', null),
      block(null, 'o1'),
      block(null, 'o2', true),
    ]);
    expect([...adjustments.disabledProducts]).toEqual(['p1']);
    expect([...adjustments.priceOverrides]).toEqual([['r1', 25000]]);
    expect([...adjustments.soldOutProducts]).toEqual(['p3']);
    expect([...adjustments.soldOutOptions]).toEqual(['o1']);
  });
});

describe('allPages', () => {
  it('pide las páginas una tras otra con el cursor de la anterior y las junta', async () => {
    const asked: (string | undefined)[] = [];
    const items = await allPages(async (cursor) => {
      asked.push(cursor);
      return Promise.resolve(
        cursor === undefined
          ? { data: ['a', 'b'], page: { next_cursor: 'p2', has_more: true } }
          : { data: ['c'], page: { next_cursor: null, has_more: false } },
      );
    });
    expect(items).toEqual(['a', 'b', 'c']);
    expect(asked).toEqual([undefined, 'p2']);
  });
});
