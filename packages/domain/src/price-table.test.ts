// Pruebas de la tabla de precios del editor (sesión 1.3.5, ADR-0028), con los 21 productos de los dos catálogos de
// ejemplo (El Machín y la taquería): ida y vuelta sin perder reglas, la forma de la tabla del ceviche (CU-022 paso 2),
// cambiar celdas y «crear filas faltantes».

import { describe, expect, it } from 'vitest';

import {
  addMissingRows,
  addRow,
  ANY_VARIANT,
  cellOfRule,
  conditionLabels,
  MAX_PRICE_ROWS,
  priceTableOf,
  reconcileTable,
  removeRow,
  rulesOfTable,
  ruleIdForCell,
  setCell,
  type EditorProduct,
  type EditorRule,
} from './price-table';
import {
  businesses,
  groupId,
  loadEditorProducts,
  optionId,
  ruleId,
  variantId,
} from './test/catalog-file';

/** Una regla como texto, con sus condiciones ordenadas: para comparar reglas sin importar el orden. */
function ruleText(r: EditorRule): string {
  const conditions = r.conditions
    .map((c) =>
      c.kind === 'includes'
        ? `${c.group_id}=${c.option_id}`
        : `${c.group_id}${c.kind}${String(c.n)}`,
    )
    .sort();
  return `${r.id} ${String(r.variant_id)} ${String(r.price_cents)} [${conditions.join(',')}]`;
}

/** Las reglas de un producto como textos ordenados. */
const rulesText = (rules: readonly EditorRule[]) => rules.map(ruleText).sort();

/** Un contador de ids para las filas nuevas. */
function counter(prefix = 'fila'): () => string {
  let n = 0;
  return () => `${prefix}-${String(++n)}`;
}

/** Los productos de los dos catálogos: [negocio/producto, documento]. */
const all: [string, EditorProduct][] = businesses().flatMap((b) =>
  [...loadEditorProducts(b)].map(([key, doc]): [string, EditorProduct] => [`${b}/${key}`, doc]),
);

describe('priceTableOf y rulesOfTable', () => {
  it('hay productos de los dos catálogos', () => {
    expect(all.length).toBe(21);
  });

  // Ida y vuelta: cada regla regresa con su id, presentación, precio y condiciones.
  it.each(all)('%s: de las reglas a la tabla y de regreso no se pierde nada', (_, doc) => {
    const table = priceTableOf(doc);
    expect(rulesText(rulesOfTable(table))).toEqual(rulesText(doc.price_rules));
    // Y la tabla de las reglas que regresan es la misma tabla.
    expect(priceTableOf({ ...doc, price_rules: rulesOfTable(table) })).toEqual(table);
  });

  it('el ceviche: tres presentaciones y una fila por marisco más la del mixto (CU-022 paso 2)', () => {
    const ceviche = loadEditorProducts('el-machin').get('ceviche');
    if (ceviche === undefined) throw new Error('falta el ceviche');
    const table = priceTableOf(ceviche);
    expect(table.columns.map((c) => c.key)).toEqual(ceviche.variants.map((v) => v.id));
    expect(table.rows.map((r) => conditionLabels(r.conditions, ceviche).join(' · '))).toEqual([
      'Pescado · Marisco: 1',
      'Camarón cocido en limón · Marisco: 1',
      'Camarón cocido en agua · Marisco: 1',
      'Pulpo · Marisco: 1',
      'Marisco: 2 o más',
    ]);
    // Todas las celdas tienen precio: 5 filas × 3 presentaciones = 15 reglas.
    expect(table.rows.every((r) => Object.keys(r.cells).length === 3)).toBe(true);
  });

  it('la torta: una celda vacía a propósito se queda vacía', () => {
    const torta = loadEditorProducts('taqueria').get('torta');
    if (torta === undefined) throw new Error('falta la torta');
    const table = priceTableOf(torta);
    const cells = table.rows.reduce((sum, r) => sum + Object.keys(r.cells).length, 0);
    expect(cells).toBe(torta.price_rules.length);
    expect(cells).toBeLessThan(table.rows.length * table.columns.length);
  });

  it('una regla para cualquier presentación abre la columna «Cualquiera» al final', () => {
    const doc = docWith([{ id: 'r1', variant_id: null, price_cents: 3500, conditions: [] }]);
    const table = priceTableOf(doc);
    expect(table.columns.at(-1)).toEqual({ key: ANY_VARIANT, variantId: null, known: true });
    expect(rulesOfTable(table)[0]?.variant_id).toBeNull();
  });

  it('una regla de una presentación borrada no se pierde: su columna sale marcada', () => {
    const doc = docWith([{ id: 'r1', variant_id: 'v:borrada', price_cents: 3500, conditions: [] }]);
    const table = priceTableOf(doc);
    expect(table.columns.find((c) => c.key === 'v:borrada')?.known).toBe(false);
    expect(rulesText(rulesOfTable(table))).toEqual(rulesText(doc.price_rules));
  });

  it('dos reglas iguales (AMBIGUOUS_RULES) quedan en dos filas, sin perder ninguna', () => {
    const doc = docWith([
      { id: 'r1', variant_id: 'v:unica', price_cents: 3500, conditions: [] },
      { id: 'r2', variant_id: 'v:unica', price_cents: 4000, conditions: [] },
    ]);
    const table = priceTableOf(doc);
    expect(table.rows).toHaveLength(2);
    expect(rulesText(rulesOfTable(table))).toEqual(rulesText(doc.price_rules));
  });
});

describe('setCell', () => {
  const ceviche = loadEditorProducts('el-machin').get('ceviche');
  if (ceviche === undefined) throw new Error('falta el ceviche');
  const table = priceTableOf(ceviche);
  const fishLiter = ruleId('ceviche/liter/seafood=pescado/seafood#1');
  const at = cellOfRule(table, fishLiter);
  if (at === null) throw new Error('falta la regla del ceviche de litro con pescado');

  it('cambiar un precio conserva el id de la regla (el servidor la conserva: ADR-0022)', () => {
    const next = setCell(table, at.rowId, at.columnKey, 24000, 'nueva');
    const rule = rulesOfTable(next).find((r) => r.id === fishLiter);
    expect(rule?.price_cents).toBe(24000);
    expect(rulesOfTable(next)).toHaveLength(15);
    // La tabla de antes no cambió (datos inmutables).
    expect(rulesOfTable(table).find((r) => r.id === fishLiter)?.price_cents).toBe(23000);
  });

  it('vaciar una celda quita la regla; llenarla otra vez crea una con el id nuevo', () => {
    const empty = setCell(table, at.rowId, at.columnKey, null, 'no-se-usa');
    expect(rulesOfTable(empty).some((r) => r.id === fishLiter)).toBe(false);
    const again = setCell(empty, at.rowId, at.columnKey, 23000, 'r:nueva');
    const rule = rulesOfTable(again).find((r) => r.id === 'r:nueva');
    expect(rule?.variant_id).toBe(variantId('ceviche', 'liter'));
    expect(rule?.conditions).toEqual(table.rows.find((r) => r.id === at.rowId)?.conditions);
  });

  it.each([0, -100, 12.5])('un precio de %d centavos es un error del programa', (cents) => {
    expect(() => setCell(table, at.rowId, at.columnKey, cents, 'x')).toThrow(RangeError);
  });
});

describe('addMissingRows', () => {
  // Solo agrega filas vacías: las reglas no cambian, y las filas que ya había siguen en su orden.
  it.each(all)('%s: no cambia las reglas ni las filas que ya había', (_, doc) => {
    const before = priceTableOf(doc);
    const result = addMissingRows(before, doc, counter());
    expect(rulesText(rulesOfTable(result.table))).toEqual(rulesText(doc.price_rules));
    expect(result.table.rows.filter((r) => !r.id.startsWith('fila-'))).toEqual(before.rows);
    expect(
      result.table.rows
        .filter((r) => r.id.startsWith('fila-'))
        .every((r) => Object.keys(r.cells).length === 0),
    ).toBe(true);
  });

  it('el aguachile mariposa no tiene precio con pulpo: propone esa fila, vacía', () => {
    const mariposa = loadEditorProducts('el-machin').get('aguachile_mariposa');
    if (mariposa === undefined) throw new Error('falta el aguachile mariposa');
    const result = addMissingRows(priceTableOf(mariposa), mariposa, counter());
    expect(result.added).toBe(1);
    const fresh = result.table.rows.find((r) => r.id === 'fila-1');
    expect(fresh === undefined ? [] : conditionLabels(fresh.conditions, mariposa)).toEqual([
      'Pulpo',
      'Marisco: 1',
    ]);
  });

  it('una opción nueva en el ceviche («Callo») da una fila vacía después del último marisco', () => {
    const ceviche = loadEditorProducts('el-machin').get('ceviche');
    if (ceviche === undefined) throw new Error('falta el ceviche');
    const seafood = groupId('ceviche', 'seafood');
    const withCallo: EditorProduct = {
      ...ceviche,
      option_groups: ceviche.option_groups.map((g) =>
        g.id === seafood
          ? {
              ...g,
              options: [...g.options, { id: 'o:callo', name: 'Callo', price_delta_cents: 0 }],
            }
          : g,
      ),
    };
    const result = addMissingRows(priceTableOf(withCallo), withCallo, counter());
    expect(result.added).toBe(1);
    const labels = result.table.rows.map((r) =>
      conditionLabels(r.conditions, withCallo).join(' · '),
    );
    expect(labels).toEqual([
      'Pescado · Marisco: 1',
      'Camarón cocido en limón · Marisco: 1',
      'Camarón cocido en agua · Marisco: 1',
      'Pulpo · Marisco: 1',
      'Callo · Marisco: 1',
      'Marisco: 2 o más',
    ]);
    const callo = result.table.rows[4];
    expect(callo?.id).toBe('fila-1');
    expect(callo?.cells).toEqual({}); // Vacía: falta ponerle precio.
  });

  it('el taco: quitar la fila de una proteína y volver a crearla', () => {
    const taco = loadEditorProducts('taqueria').get('taco');
    if (taco === undefined) throw new Error('falta el taco');
    const table = priceTableOf(taco);
    const without = { ...table, rows: table.rows.slice(1) };
    const result = addMissingRows(without, taco, counter());
    expect(result.added).toBe(1);
    const first = table.rows[0];
    const recreated = result.table.rows.find((r) => r.id === 'fila-1');
    expect(recreated?.conditions).toEqual(first?.conditions);
  });

  it('con dos grupos completa todas las combinaciones', () => {
    const doc = docWith(
      [
        {
          id: 'r1',
          variant_id: 'v:unica',
          price_cents: 5000,
          conditions: [
            { group_id: 'g:a', kind: 'includes', option_id: 'o:a1' },
            { group_id: 'g:b', kind: 'includes', option_id: 'o:b1' },
          ],
        },
      ],
      [group('g:a', ['o:a1', 'o:a2']), group('g:b', ['o:b1', 'o:b2', 'o:b3'])],
    );
    const result = addMissingRows(priceTableOf(doc), doc, counter());
    expect(result.added).toBe(5); // 2 × 3 = 6 combinaciones; una ya tenía fila.
    const combos = result.table.rows.map((r) =>
      r.conditions.map((c) => (c.kind === 'includes' ? c.option_id : '')).join('+'),
    );
    expect(new Set(combos).size).toBe(6);
  });

  it('no pasa de MAX_PRICE_ROWS filas', () => {
    const options = Array.from({ length: MAX_PRICE_ROWS + 10 }, (_, i) => `o:${String(i)}`);
    const doc = docWith(
      [
        {
          id: 'r1',
          variant_id: 'v:unica',
          price_cents: 5000,
          conditions: [{ group_id: 'g:a', kind: 'includes', option_id: 'o:0' }],
        },
      ],
      [group('g:a', options)],
    );
    const result = addMissingRows(priceTableOf(doc), doc, counter());
    expect(result.truncated).toBe(true);
    expect(result.table.rows).toHaveLength(MAX_PRICE_ROWS);
  });

  it('las opciones de prueba existen en el catálogo (los ids con prefijo coinciden)', () => {
    const taco = loadEditorProducts('taqueria').get('taco');
    expect(taco?.option_groups[0]?.options[0]?.id).toBe(optionId('taco', 'protein', 'pastor'));
  });
});

describe('conditionLabels', () => {
  it('lee los conteos en español y avisa de lo borrado', () => {
    const doc = docWith([], [group('g:extras', ['o:queso'], 'Extras')]);
    expect(
      conditionLabels(
        [
          { group_id: 'g:extras', kind: 'count', n: 0 },
          { group_id: 'g:extras', kind: 'count_at_least', n: 2 },
          { group_id: 'g:extras', kind: 'includes', option_id: 'o:otra' },
          { group_id: 'g:otro', kind: 'count', n: 1 },
        ],
        doc,
      ),
    ).toEqual(['Extras: ninguno', 'Extras: 2 o más', '(opción borrada)', '(grupo borrado): 1']);
  });
});

describe('reconcileTable', () => {
  const load = () => {
    const ceviche = loadEditorProducts('el-machin').get('ceviche');
    if (ceviche === undefined) throw new Error('falta el ceviche');
    return ceviche;
  };

  it('sin cambios, es la misma tabla', () => {
    const doc = load();
    const table = priceTableOf(doc);
    expect(reconcileTable(table, doc)).toEqual(table);
  });

  it('una fila que se quedó sin precios no desaparece', () => {
    const doc = load();
    let table = priceTableOf(doc);
    const row = table.rows[0];
    if (row === undefined) throw new Error('faltan filas');
    for (const column of table.columns) table = setCell(table, row.id, column.key, null, 'x');
    const after = reconcileTable(table, { ...doc, price_rules: rulesOfTable(table) });
    expect(after.rows[0]).toEqual({ ...row, cells: {} });
    expect(after.rows).toHaveLength(5);
  });

  it('quitar una presentación quita su columna y conserva los ids de las filas', () => {
    const doc = load();
    const table = priceTableOf(doc);
    const kilo = variantId('ceviche', 'kilo');
    const next = {
      ...doc,
      variants: doc.variants.filter((v) => v.id !== kilo),
      price_rules: doc.price_rules.filter((r) => r.variant_id !== kilo),
    };
    const after = reconcileTable(table, next);
    expect(after.columns.map((c) => c.key)).not.toContain(kilo);
    expect(after.rows.map((r) => r.id)).toEqual(table.rows.map((r) => r.id));
  });

  it('mover un grupo o una opción no parte las filas: cada precio sigue en la suya', () => {
    const conditions = (first: string, second: string) => [
      { group_id: 'g:a', kind: 'includes' as const, option_id: first },
      { group_id: 'g:b', kind: 'includes' as const, option_id: second },
    ];
    const doc = docWith(
      [
        { id: 'r:1', variant_id: null, price_cents: 1000, conditions: conditions('o:1', 'o:3') },
        { id: 'r:2', variant_id: null, price_cents: 2000, conditions: conditions('o:2', 'o:3') },
      ],
      [group('g:a', ['o:1', 'o:2']), group('g:b', ['o:3'])],
    );
    const table = priceTableOf(doc);
    // El grupo b pasa a ser el primero: las condiciones se leen en otro orden, pero piden lo mismo.
    const moved = reconcileTable(table, {
      ...doc,
      option_groups: [...doc.option_groups].reverse(),
    });
    expect(moved.rows.map((r) => r.id)).toEqual(table.rows.map((r) => r.id));
    expect(moved.rows.every((r) => Object.keys(r.cells).length === 1)).toBe(true);
    expect(moved.rows[0]?.conditions.map((c) => c.group_id)).toEqual(['g:b', 'g:a']);
    // Una fila vacía también se reordena, para que «Crear filas faltantes» la reconozca.
    const empty = addRow(table, doc, conditions('o:2', 'o:3').slice(1), 'f1');
    const after = reconcileTable(empty, {
      ...doc,
      option_groups: [...doc.option_groups].reverse(),
    });
    expect(after.rows.map((r) => r.id)).toEqual(['r:1', 'r:2', 'f1']);
  });

  it('una fila vacía cuya opción se quitó sale de la tabla', () => {
    const doc = docWith([], [group('g:a', ['o:1', 'o:2'])]);
    const table = addRow(
      priceTableOf(doc),
      doc,
      [{ group_id: 'g:a', kind: 'includes', option_id: 'o:2' }],
      'f1',
    );
    const without = { ...doc, option_groups: [group('g:a', ['o:1'])] };
    expect(reconcileTable(table, without).rows).toEqual([]);
    expect(reconcileTable(table, doc).rows.map((r) => r.id)).toEqual(['f1']);
  });

  it('agregar y quitar una fila', () => {
    const doc = docWith([]);
    const table = addRow(priceTableOf(doc), doc, [], 'f1');
    expect(table.rows).toEqual([{ id: 'f1', conditions: [], cells: {} }]);
    expect(removeRow(table, 'f1').rows).toEqual([]);
  });
});

describe('ruleIdForCell', () => {
  // Vaciar una celda y volver a escribirla es cambiar el precio: la regla guardada conserva su id. Se prueba con los
  // dos catálogos de ejemplo (regla 10 de CLAUDE.md).
  it.each(businesses())(
    '%s: una celda vaciada y vuelta a llenar recupera el id de su regla guardada',
    (business) => {
      for (const doc of loadEditorProducts(business).values()) {
        const saved = doc.price_rules;
        const first = saved[0];
        if (first === undefined) continue;
        let table = priceTableOf(doc);
        const where = cellOfRule(table, first.id);
        if (where === null)
          throw new Error(`${business}: la regla ${first.id} no está en la tabla`);
        table = setCell(table, where.rowId, where.columnKey, null, 'nunca');
        const id = ruleIdForCell(table, saved, where.rowId, where.columnKey, 'nueva');
        expect(id).toBe(first.id);
      }
    },
  );

  it('una celda con precio conserva su regla; una combinación que no estaba guardada lleva un id nuevo', () => {
    const doc = loadEditorProducts('el-machin').get('ceviche');
    if (doc === undefined) throw new Error('falta el ceviche');
    const table = priceTableOf(doc);
    const row = table.rows[0];
    const column = table.columns[0];
    if (row === undefined || column === undefined) throw new Error('tabla vacía');
    const cell = row.cells[column.key];
    if (cell === undefined) throw new Error('celda vacía');
    expect(ruleIdForCell(table, doc.price_rules, row.id, column.key, 'nueva')).toBe(cell.ruleId);
    // Un producto nuevo no tiene reglas guardadas: siempre id nuevo.
    const empty = setCell(table, row.id, column.key, null, 'x');
    expect(ruleIdForCell(empty, [], row.id, column.key, 'nueva')).toBe('nueva');
  });

  it('no reutiliza un id que ya usa otra celda', () => {
    const doc = docWith([]);
    let table = addRow(priceTableOf(doc), doc, [], 'f1');
    const column = table.columns[0];
    if (column === undefined) throw new Error('sin columnas');
    const key = column.key;
    const saved: EditorRule[] = [
      { id: 'r1', variant_id: column.variantId, price_cents: 100, conditions: [] },
    ];
    table = setCell(table, 'f1', key, 100, 'r1');
    table = addRow(table, doc, [], 'f2');
    expect(ruleIdForCell(table, saved, 'f2', key, 'nueva')).toBe('nueva');
  });
});

// ---- Ayudantes ----

/** Un grupo de prueba con esas opciones (los nombres son los ids). */
function group(id: string, options: string[], name = id): EditorProduct['option_groups'][number] {
  return {
    id,
    name,
    min: 0,
    max: 1,
    default_option_id: null,
    allow_repeats: false,
    variant_ids: null,
    options: options.map((o) => ({ id: o, name: o, price_delta_cents: 0 })),
  };
}

/** Un producto de prueba de una presentación con esas reglas y grupos. */
function docWith(
  price_rules: EditorRule[],
  option_groups: EditorProduct['option_groups'] = [],
): EditorProduct {
  return {
    category_id: 'c:1',
    name: 'Prueba',
    description: null,
    station_kind: 'hot',
    tax_profile_id: 't:1',
    image_url: null,
    active: true,
    sort: 0,
    variants: [{ id: 'v:unica', name: 'Única', unit: 'unit' }],
    option_groups,
    price_rules,
  };
}
