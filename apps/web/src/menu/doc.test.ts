// Pruebas de las operaciones sobre el documento del producto (sesión 1.3.5): quitar una pieza quita sus precios, copiar
// un grupo le da ids nuevos, mover respeta las orillas y nada cambia el documento que se recibió.

import type { EditorProduct } from '@umami/domain';
import { describe, expect, it } from 'vitest';

import {
  addGroup,
  addOption,
  blankProduct,
  copyGroup,
  groupRuleText,
  move,
  moveGroup,
  removeGroup,
  removeOption,
  removeVariant,
} from './doc';

/** Un contador de ids para las piezas nuevas. */
function counter(): () => string {
  let n = 0;
  return () => `nuevo-${String(++n)}`;
}

/** Un ceviche chico: litro y kilo, el grupo de marisco (pescado y pulpo) con picor solo en el litro, y tres precios. */
function ceviche(): EditorProduct {
  return {
    category_id: 'c:ceviches',
    name: 'Ceviche',
    description: null,
    station_kind: 'cold',
    tax_profile_id: 't:iva',
    image_url: null,
    active: true,
    sort: 0,
    variants: [
      { id: 'v:litro', name: 'Litro', unit: 'size' },
      { id: 'v:kilo', name: 'Kilo', unit: 'size' },
    ],
    option_groups: [
      {
        id: 'g:marisco',
        name: 'Marisco',
        min: 1,
        max: 1,
        default_option_id: 'o:pescado',
        allow_repeats: false,
        variant_ids: null,
        options: [
          { id: 'o:pescado', name: 'Pescado', price_delta_cents: 0 },
          { id: 'o:pulpo', name: 'Pulpo', price_delta_cents: 0 },
        ],
      },
      {
        id: 'g:picor',
        name: 'Picor',
        min: 0,
        max: 1,
        default_option_id: null,
        allow_repeats: false,
        variant_ids: ['v:litro'],
        options: [{ id: 'o:chile', name: 'Con chile', price_delta_cents: 0 }],
      },
    ],
    price_rules: [
      {
        id: 'r:pescado-litro',
        variant_id: 'v:litro',
        price_cents: 23000,
        conditions: [{ group_id: 'g:marisco', kind: 'includes', option_id: 'o:pescado' }],
      },
      {
        id: 'r:pulpo-litro',
        variant_id: 'v:litro',
        price_cents: 30000,
        conditions: [{ group_id: 'g:marisco', kind: 'includes', option_id: 'o:pulpo' }],
      },
      {
        id: 'r:pescado-kilo',
        variant_id: 'v:kilo',
        price_cents: 69000,
        conditions: [{ group_id: 'g:marisco', kind: 'includes', option_id: 'o:pescado' }],
      },
    ],
  };
}

describe('quitar una pieza quita sus precios', () => {
  it('sin el litro: se van sus precios y el picor vuelve a aplicar a todas (no a ninguna)', () => {
    const before = ceviche();
    const after = removeVariant(before, 'v:litro');
    expect(after.variants.map((v) => v.id)).toEqual(['v:kilo']);
    expect(after.price_rules.map((r) => r.id)).toEqual(['r:pescado-kilo']);
    expect(after.option_groups[1]?.variant_ids).toBeNull();
    // El documento de antes no cambió.
    expect(before).toEqual(ceviche());
  });

  it('sin el pescado: se van sus precios y el grupo se queda sin opción por omisión', () => {
    const after = removeOption(ceviche(), 'g:marisco', 'o:pescado');
    expect(after.price_rules.map((r) => r.id)).toEqual(['r:pulpo-litro']);
    expect(after.option_groups[0]?.default_option_id).toBeNull();
  });

  it('sin el grupo de marisco: se van todos los precios que lo piden', () => {
    const after = removeGroup(ceviche(), 'g:marisco');
    expect(after.option_groups.map((g) => g.id)).toEqual(['g:picor']);
    expect(after.price_rules).toEqual([]);
  });
});

describe('copyGroup', () => {
  it('copia el grupo con ids nuevos, la opción por omisión apuntando a su copia y en todas las presentaciones', () => {
    const source = ceviche().option_groups[0];
    if (source === undefined) throw new Error('falta el grupo');
    const target = blankProduct('c:aguachiles', 't:iva', 0, counter());
    const after = copyGroup(target, source, counter());
    const copy = after.option_groups[0];
    expect(copy?.name).toBe('Marisco');
    expect(copy?.id).not.toBe(source.id);
    expect(copy?.options.map((o) => o.name)).toEqual(['Pescado', 'Pulpo']);
    expect(copy?.options.some((o) => o.id === 'o:pescado')).toBe(false);
    expect(copy?.default_option_id).toBe(copy?.options[0]?.id);
    expect(copy?.variant_ids).toBeNull();
    expect(after.price_rules).toEqual([]);
  });

  it('si el nombre ya existe, la copia lo dice', () => {
    const doc = ceviche();
    const source = doc.option_groups[1];
    if (source === undefined) throw new Error('falta el grupo');
    expect(copyGroup(doc, source, counter()).option_groups[2]?.name).toBe('Picor (copia)');
  });
});

describe('mover y agregar', () => {
  it('mover respeta las orillas', () => {
    const list = [{ id: 'a' }, { id: 'b' }, { id: 'c' }];
    expect(move(list, 'b', -1).map((x) => x.id)).toEqual(['b', 'a', 'c']);
    expect(move(list, 'a', -1).map((x) => x.id)).toEqual(['a', 'b', 'c']);
    expect(move(list, 'c', 1).map((x) => x.id)).toEqual(['a', 'b', 'c']);
    expect(moveGroup(ceviche(), 'g:picor', -1).option_groups.map((g) => g.id)).toEqual([
      'g:picor',
      'g:marisco',
    ]);
  });

  it('un grupo nuevo es obligatorio de 1 y una opción nueva no tiene recargo', () => {
    const make = counter();
    const withGroup = addGroup(blankProduct('c:1', 't:1', 0, make), make);
    const group = withGroup.option_groups[0];
    if (group === undefined) throw new Error('falta el grupo');
    expect(groupRuleText(group)).toBe('Obligatorio · elige 1');
    const withOption = addOption(withGroup, group.id, make);
    expect(withOption.option_groups[0]?.options).toEqual([
      { id: 'nuevo-3', name: '', price_delta_cents: 0 },
    ]);
  });

  it.each([
    [1, 1, 'Obligatorio · elige 1'],
    [0, 3, 'Opcional · hasta 3'],
    [1, 2, 'Obligatorio · elige de 1 a 2'],
    [0, 0, 'Opcional · elige 0'],
  ])('un grupo de %i a %i se lee «%s»', (min, max, text) => {
    expect(groupRuleText({ min, max })).toBe(text);
  });
});
