/**
 * La tabla de precios del editor del menú (sesión 1.3.5, CU-022): las reglas de precio de un producto (ADR-0022) vistas
 * como una tabla que una persona entiende y llena.
 *
 * - **Columnas:** las presentaciones del producto (½ litro, litro, kilo), en su orden. Si alguna regla vale para
 *   cualquier presentación (`variant_id` nulo), una columna «Cualquiera» al final; si alguna apunta a una presentación
 *   que ya no está en el producto, una columna para ella (marcada `known: false`), para no perder la regla sin avisar.
 * - **Filas:** cada conjunto distinto de condiciones («Pescado · Marisco: 1», «Marisco: 2 o más»). Un producto sin
 *   preguntas tiene una sola fila, sin condiciones.
 * - **Celdas:** el precio de la regla con esas condiciones en esa presentación. Una celda vacía es una combinación que
 *   no se vende (o que falta: eso lo dice la validación del servidor).
 *
 * Cómo funciona: `priceTableOf` arma la tabla con las reglas del documento y `rulesOfTable` regresa de la tabla a las
 * reglas; entre las dos, la pantalla solo cambia celdas (`setCell`) y agrega filas (`addMissingRows`). Ida y vuelta no
 * pierde nada: cada regla conserva su id, su presentación, su precio y sus condiciones (quizá en otro orden, que el
 * servidor no distingue). Se prueba con los productos de los dos catálogos de ejemplo.
 *
 * Por qué así: las reglas son la forma exacta del precio (sirven para el ceviche, el combo y lo que venga), pero
 * editarlas una por una es difícil; la tabla es como Benjamín ya piensa su menú (CU-022 paso 2). Ver ADR-0028.
 *
 * @packageDocumentation
 */

import type { Schemas } from '@umami/api-client';

import type { Id } from './pricing';

/** El producto como lo edita el editor: el `ProductInput` del contrato (lo que se manda al guardar). */
export type EditorProduct = Schemas['ProductInput'];

/** Una regla de precio del contrato (`PriceRule`). */
export type EditorRule = Schemas['PriceRule'];

/** Una condición de una regla, como viaja en el contrato (`PriceCondition`). */
export type EditorCondition = Schemas['PriceCondition'];

/** La llave de la columna «Cualquiera» (reglas con `variant_id` nulo). Un id nunca es «*». */
export const ANY_VARIANT = '*';

/** Cuántas filas puede tener una tabla: tantas como reglas caben en un producto (`price_rules`, hasta 500). */
export const MAX_PRICE_ROWS = 500;

/** Una columna de la tabla: una presentación, o «Cualquiera». */
export interface PriceColumn {
  /** La llave de la columna: el id de la presentación, o `ANY_VARIANT`. */
  readonly key: string;
  /** La presentación de las reglas de esta columna; `null` = cualquiera. */
  readonly variantId: Id | null;
  /** `false` si las reglas apuntan a una presentación que ya no está en el producto (la validación lo marca). */
  readonly known: boolean;
}

/** Una celda con precio: la regla que la llena. */
export interface PriceCell {
  readonly ruleId: Id;
  readonly priceCents: number;
}

/** Una fila: un conjunto de condiciones y su precio en cada columna. */
export interface PriceRow {
  /** Una llave estable para la pantalla (el id de su primera regla, o uno nuevo si la fila se agregó). */
  readonly id: string;
  /** Las condiciones, en orden: por grupo (en el orden del producto) y, dentro del grupo, «incluye» primero. */
  readonly conditions: readonly EditorCondition[];
  /** Las celdas con precio, por llave de columna. Una columna que no está aquí es una celda vacía. */
  readonly cells: Readonly<Record<string, PriceCell>>;
}

/** La tabla completa de un producto. */
export interface PriceTable {
  readonly columns: readonly PriceColumn[];
  readonly rows: readonly PriceRow[];
}

// ---------------------------------------------------------------------------------------------------------------
// Ordenar y comparar condiciones
// ---------------------------------------------------------------------------------------------------------------

/** El orden de los tipos de condición dentro de un grupo: primero qué se eligió, después cuántas. */
const KIND_ORDER: Readonly<Record<EditorCondition['kind'], number>> = {
  includes: 0,
  count: 1,
  count_at_least: 2,
};

/**
 * Las posiciones de los grupos y las opciones del producto, para ordenar condiciones como se ven en el editor.
 *
 * Concepto — `Map`: un diccionario con llaves de cualquier tipo. `new Map(lista)` lo arma con pares [llave, valor].
 */
interface Positions {
  readonly groups: ReadonlyMap<Id, number>;
  readonly options: ReadonlyMap<Id, number>;
}

function positionsOf(doc: EditorProduct): Positions {
  const options = new Map<Id, number>();
  for (const g of doc.option_groups) g.options.forEach((o, i) => options.set(o.id, i));
  return { groups: new Map(doc.option_groups.map((g, i) => [g.id, i])), options };
}

/**
 * Compara dos condiciones para ordenarlas: por grupo, por tipo y por opción (o por número). Los grupos y las opciones
 * que el producto no tiene van al final, ordenados por id, para que el orden no dependa de cómo llegaron.
 *
 * Concepto — función de comparación: `lista.sort(f)` llama a `f(a, b)` y espera un número negativo si `a` va antes,
 * positivo si va después y 0 si da igual.
 */
function compareConditions(p: Positions, a: EditorCondition, b: EditorCondition): number {
  const ga = p.groups.get(a.group_id) ?? Number.MAX_SAFE_INTEGER;
  const gb = p.groups.get(b.group_id) ?? Number.MAX_SAFE_INTEGER;
  if (ga !== gb) return ga - gb;
  if (a.group_id !== b.group_id) return a.group_id < b.group_id ? -1 : 1;
  if (a.kind !== b.kind) return KIND_ORDER[a.kind] - KIND_ORDER[b.kind];
  // Concepto — estrechar una unión: después de `a.kind === 'includes'`, TypeScript sabe que `a` trae option_id.
  if (a.kind === 'includes' && b.kind === 'includes') {
    const oa = p.options.get(a.option_id) ?? Number.MAX_SAFE_INTEGER;
    const ob = p.options.get(b.option_id) ?? Number.MAX_SAFE_INTEGER;
    if (oa !== ob) return oa - ob;
    return a.option_id < b.option_id ? -1 : a.option_id > b.option_id ? 1 : 0;
  }
  if (a.kind !== 'includes' && b.kind !== 'includes') return a.n - b.n;
  return 0;
}

/** Las condiciones en el orden del editor (una copia: no cambia la lista que recibe). */
function sortConditions(p: Positions, conditions: readonly EditorCondition[]): EditorCondition[] {
  return [...conditions].sort((a, b) => compareConditions(p, a, b));
}

/** Una condición como texto, para comparar conjuntos de condiciones. */
function conditionKey(c: EditorCondition): string {
  return c.kind === 'includes'
    ? `${c.group_id}|includes|${c.option_id}`
    : `${c.group_id}|${c.kind}|${String(c.n)}`;
}

/** La firma de un conjunto de condiciones ya ordenado: dos filas con la misma firma piden lo mismo. */
function signature(sorted: readonly EditorCondition[]): string {
  return sorted.map(conditionKey).join('&');
}

/** La llave de columna de una regla. */
function columnKeyOf(variantId: Id | null): string {
  return variantId ?? ANY_VARIANT;
}

// ---------------------------------------------------------------------------------------------------------------
// De las reglas a la tabla y de regreso
// ---------------------------------------------------------------------------------------------------------------

/**
 * Arma la tabla de precios de un producto con sus reglas.
 *
 * Cómo funciona: recorre las reglas en orden. Cada una va a la primera fila con sus mismas condiciones que tenga libre
 * la celda de su presentación; si no hay, abre una fila nueva. Así dos reglas iguales (un error que la validación marca
 * como `AMBIGUOUS_RULES`) quedan en dos filas y ninguna se pierde.
 */
export function priceTableOf(doc: EditorProduct): PriceTable {
  const p = positionsOf(doc);
  // Las columnas: las presentaciones del producto, y después las que usan las reglas y el producto ya no tiene.
  const columns: PriceColumn[] = doc.variants.map((v) => ({
    key: v.id,
    variantId: v.id,
    known: true,
  }));
  const seen = new Set(columns.map((c) => c.key));
  let usesAny = false;
  for (const r of doc.price_rules) {
    if (r.variant_id === null) usesAny = true;
    else if (!seen.has(r.variant_id)) {
      seen.add(r.variant_id);
      columns.push({ key: r.variant_id, variantId: r.variant_id, known: false });
    }
  }
  if (usesAny) columns.push({ key: ANY_VARIANT, variantId: null, known: true });

  // Las filas. Concepto — objeto mutable mientras se arma: `cells` se llena aquí y se entrega como solo lectura.
  const rows: {
    id: string;
    conditions: EditorCondition[];
    sig: string;
    cells: Record<string, PriceCell>;
  }[] = [];
  for (const r of doc.price_rules) {
    const conditions = sortConditions(p, r.conditions);
    const sig = signature(conditions);
    const column = columnKeyOf(r.variant_id);
    const cell = { ruleId: r.id, priceCents: r.price_cents };
    const row = rows.find((x) => x.sig === sig && x.cells[column] === undefined);
    if (row === undefined) rows.push({ id: r.id, conditions, sig, cells: { [column]: cell } });
    else row.cells[column] = cell;
  }
  return {
    columns,
    rows: rows.map(({ id, conditions, cells }) => ({ id, conditions, cells })),
  };
}

/**
 * Las reglas de una tabla, listas para el documento del producto (`price_rules`): fila por fila y, en cada fila,
 * columna por columna. Las celdas vacías no son reglas.
 */
export function rulesOfTable(table: PriceTable): EditorRule[] {
  const rules: EditorRule[] = [];
  for (const row of table.rows) {
    for (const column of table.columns) {
      const cell = row.cells[column.key];
      if (cell === undefined) continue;
      rules.push({
        id: cell.ruleId,
        variant_id: column.variantId,
        price_cents: cell.priceCents,
        // Una copia de cada condición: el documento no comparte objetos con la tabla.
        conditions: row.conditions.map((c) => ({ ...c })),
      });
    }
  }
  return rules;
}

/**
 * Cambia una celda: le pone precio (la regla conserva su id si ya existía; si no, se crea con `newRuleId`) o la vacía
 * (`priceCents` nulo: la regla sale del producto). Devuelve una tabla nueva; la que recibe no cambia.
 *
 * @throws {RangeError} Si el precio no es un entero de 1 o más centavos (`PriceRule.price_cents`, mínimo 1).
 *
 * Concepto — datos inmutables: en vez de cambiar la tabla, se arma otra con la fila cambiada. React compara la tabla
 * vieja con la nueva para saber qué volver a pintar, y eso solo funciona si la vieja sigue igual.
 */
export function setCell(
  table: PriceTable,
  rowId: string,
  columnKey: string,
  priceCents: number | null,
  newRuleId: Id,
): PriceTable {
  if (priceCents !== null && (!Number.isSafeInteger(priceCents) || priceCents < 1)) {
    throw new RangeError(
      `setCell espera centavos enteros de 1 o más; recibió ${String(priceCents)}`,
    );
  }
  return {
    columns: table.columns,
    rows: table.rows.map((row) => {
      if (row.id !== rowId) return row;
      // Concepto — desestructurar con resto: `{ [columnKey]: old, ...rest }` separa una llave del resto del objeto.
      const { [columnKey]: old, ...rest } = row.cells;
      if (priceCents === null) return { ...row, cells: rest };
      return {
        ...row,
        cells: { ...rest, [columnKey]: { ruleId: old?.ruleId ?? newRuleId, priceCents } },
      };
    }),
  };
}

/** La combinación de una regla o una celda como texto, sin importar el orden de sus condiciones. */
function shapeKey(variantId: Id | null, conditions: readonly EditorCondition[]): string {
  return `${columnKeyOf(variantId)}#${conditions.map(conditionKey).sort().join('&')}`;
}

/**
 * El id de regla para llenar una celda: el de su regla si ya tiene; si no, el de la regla **guardada** con la misma
 * combinación (si ninguna otra celda lo usa); si no, `newRuleId`.
 *
 * Por qué así: vaciar una celda y volver a escribirla es cambiar un precio, no quitar uno y crear otro. Con el mismo
 * id, el resumen de «Guardar» dice «1 precio cambia» y el servidor actualiza la regla en lugar de reemplazarla
 * (ADR-0022), como lo haría con cualquier otro cambio de precio.
 *
 * @param saved Las reglas del producto como está guardado (vacío si es nuevo).
 */
export function ruleIdForCell(
  table: PriceTable,
  saved: readonly EditorRule[],
  rowId: string,
  columnKey: string,
  newRuleId: Id,
): Id {
  const row = table.rows.find((r) => r.id === rowId);
  const column = table.columns.find((c) => c.key === columnKey);
  if (row === undefined || column === undefined) return newRuleId;
  const current = row.cells[columnKey];
  if (current !== undefined) return current.ruleId;
  const inUse = new Set(table.rows.flatMap((r) => Object.values(r.cells).map((c) => c.ruleId)));
  const shape = shapeKey(column.variantId, row.conditions);
  const match = saved.find(
    (r) => !inUse.has(r.id) && shapeKey(r.variant_id, r.conditions) === shape,
  );
  return match?.id ?? newRuleId;
}

/** Dónde está la regla `ruleId` en la tabla (para marcar la celda de un problema de la validación), o `null`. */
export function cellOfRule(
  table: PriceTable,
  ruleId: Id,
): { readonly rowId: string; readonly columnKey: string } | null {
  for (const row of table.rows) {
    for (const [columnKey, cell] of Object.entries(row.cells)) {
      if (cell.ruleId === ruleId) return { rowId: row.id, columnKey };
    }
  }
  return null;
}

// ---------------------------------------------------------------------------------------------------------------
// Crear filas faltantes
// ---------------------------------------------------------------------------------------------------------------

/** Lo que dejó `addMissingRows`. */
export interface MissingRowsResult {
  readonly table: PriceTable;
  /** Cuántas filas agregó (vacías: falta ponerles precio). */
  readonly added: number;
  /** `true` si dejó de agregar porque la tabla llegó a `MAX_PRICE_ROWS`. */
  readonly truncated: boolean;
}

/**
 * Agrega las filas que faltan: si unas filas solo se distinguen por la opción elegida de un grupo («Pescado · Marisco:
 * 1», «Pulpo · Marisco: 1»), agrega, con las mismas demás condiciones, una fila vacía por cada opción del grupo que no
 * tiene la suya («Camarón · Marisco: 1»). Sirve al agregar una opción nueva («Callo») o al armar un producto nuevo.
 *
 * Cómo funciona: grupo por grupo, en el orden del producto, junta las filas que tienen exactamente una condición
 * «incluye» de ese grupo por «lo demás» que piden (la «familia»). A cada familia le agrega las opciones que le faltan,
 * justo después de su última fila y en el orden de las opciones. Como el grupo siguiente ve también las filas nuevas,
 * con dos grupos se completan todas las combinaciones. Las filas sin «incluye» de un grupo («Marisco: 2 o más») no
 * forman familia: no se les agrega nada.
 *
 * @param newRowId Da el id de cada fila nueva (la pantalla pasa `newId`; las pruebas, un contador).
 */
export function addMissingRows(
  table: PriceTable,
  doc: EditorProduct,
  newRowId: () => string,
): MissingRowsResult {
  const p = positionsOf(doc);
  let rows = [...table.rows];
  let added = 0;
  let truncated = false;
  for (const group of doc.option_groups) {
    // Las familias de este grupo: firma de «lo demás» → las opciones que ya tienen fila y la última fila.
    const families = new Map<
      string,
      { rest: EditorCondition[]; covered: Set<Id>; lastRowId: string }
    >();
    for (const row of rows) {
      const mine = row.conditions.filter((c) => c.group_id === group.id && c.kind === 'includes');
      const only = mine[0];
      // `?.`: si no hay ninguna (only es undefined), la condición da undefined y no 'includes'.
      if (mine.length !== 1 || only?.kind !== 'includes') continue;
      const rest = row.conditions.filter((c) => c !== only);
      const sig = signature(rest);
      const family = families.get(sig) ?? { rest, covered: new Set<Id>(), lastRowId: row.id };
      family.covered.add(only.option_id);
      family.lastRowId = row.id;
      families.set(sig, family);
    }
    // Las filas nuevas de cada familia, justo después de su última fila. pending cuenta las de este grupo, que todavía
    // no están en rows.
    const after = new Map<string, PriceRow[]>();
    let pending = 0;
    for (const family of families.values()) {
      const fresh: PriceRow[] = [];
      for (const option of group.options) {
        if (family.covered.has(option.id)) continue;
        if (rows.length + pending >= MAX_PRICE_ROWS) {
          truncated = true;
          break;
        }
        const conditions = sortConditions(p, [
          ...family.rest,
          { group_id: group.id, kind: 'includes', option_id: option.id },
        ]);
        fresh.push({ id: newRowId(), conditions, cells: {} });
        pending++;
        added++;
      }
      if (fresh.length > 0) after.set(family.lastRowId, fresh);
    }
    if (after.size > 0) rows = rows.flatMap((row) => [row, ...(after.get(row.id) ?? [])]);
  }
  return { table: { columns: table.columns, rows }, added, truncated };
}

// ---------------------------------------------------------------------------------------------------------------
// Cómo se lee una fila
// ---------------------------------------------------------------------------------------------------------------

/**
 * Cómo se lee cada condición de una fila, en español: «Pescado» (se eligió esa opción), «Marisco: 1» (exactamente
 * una), «Marisco: 2 o más» y «Extras: ninguno». Una fila sin condiciones da una lista vacía: la pantalla dice
 * «Cualquier combinación». Un grupo o una opción que el producto ya no tiene se lee «(borrado)».
 */
export function conditionLabels(
  conditions: readonly EditorCondition[],
  doc: EditorProduct,
): string[] {
  const groups = new Map(doc.option_groups.map((g) => [g.id, g]));
  return conditions.map((c) => {
    const group = groups.get(c.group_id);
    if (c.kind === 'includes') {
      return group?.options.find((o) => o.id === c.option_id)?.name ?? '(opción borrada)';
    }
    const name = group?.name ?? '(grupo borrado)';
    if (c.kind === 'count') return c.n === 0 ? `${name}: ninguno` : `${name}: ${String(c.n)}`;
    return `${name}: ${String(c.n)} o más`;
  });
}

// ---------------------------------------------------------------------------------------------------------------
// Rehacer la tabla cuando cambia el producto
// ---------------------------------------------------------------------------------------------------------------

/**
 * Rehace la tabla con el documento cuando cambian sus piezas (una presentación nueva o quitada, una opción o un grupo
 * quitados con sus reglas), sin perder lo que solo vive en la tabla: las filas vacías (una fila recién creada, o una a
 * la que se le quitaron todos sus precios) y el id de cada fila, que la pantalla usa como llave.
 *
 * Cómo funciona: arma la tabla nueva con `priceTableOf(doc)` y recorre las filas de la anterior en su orden, con sus
 * condiciones puestas en el orden de ahora (si se movió un grupo o una opción, piden lo mismo pero se leen en otro
 * orden; sin esto, cada fila saldría dos veces: la vieja vacía y la nueva con sus precios). Cada una toma las celdas de la fila nueva con sus mismas condiciones (y conserva su id); una fila anterior sin pareja se
 * queda vacía si todas sus condiciones siguen teniendo sentido (su grupo y su opción existen), y si no, sale. Las filas
 * nuevas que no tenían pareja van al final.
 *
 * Por qué así: las reglas del documento son lo que se guarda, pero una fila sin precios no es una regla; sin esto,
 * quitar el último precio de una fila la haría desaparecer mientras la persona la está llenando.
 */
export function reconcileTable(previous: PriceTable, doc: EditorProduct): PriceTable {
  const fresh = priceTableOf(doc);
  const p = positionsOf(doc);
  const groups = new Map(doc.option_groups.map((g) => [g.id, new Set(g.options.map((o) => o.id))]));
  const stillMakesSense = (row: PriceRow) =>
    row.conditions.every((c) => {
      const options = groups.get(c.group_id);
      return options !== undefined && (c.kind !== 'includes' || options.has(c.option_id));
    });
  const pending = [...fresh.rows];
  const rows: PriceRow[] = [];
  for (const old of previous.rows) {
    const conditions = sortConditions(p, old.conditions);
    const sig = signature(conditions);
    const at = pending.findIndex((r) => signature(r.conditions) === sig);
    const match = at < 0 ? undefined : pending.splice(at, 1)[0];
    if (match !== undefined)
      rows.push({ id: old.id, conditions: match.conditions, cells: match.cells });
    else if (stillMakesSense(old)) rows.push({ id: old.id, conditions, cells: {} });
  }
  return { columns: fresh.columns, rows: [...rows, ...pending] };
}

/**
 * Agrega al final una fila vacía con esas condiciones (las ordena como el editor), si no pasa de `MAX_PRICE_ROWS`.
 * Con condiciones vacías es «Cualquier combinación»: el precio de un producto sin preguntas, o uno solo para todo.
 */
export function addRow(
  table: PriceTable,
  doc: EditorProduct,
  conditions: readonly EditorCondition[],
  rowId: string,
): PriceTable {
  if (table.rows.length >= MAX_PRICE_ROWS) return table;
  const row: PriceRow = {
    id: rowId,
    conditions: sortConditions(positionsOf(doc), conditions),
    cells: {},
  };
  return { columns: table.columns, rows: [...table.rows, row] };
}

/** Quita una fila y, con ella, sus precios. */
export function removeRow(table: PriceTable, rowId: string): PriceTable {
  return { columns: table.columns, rows: table.rows.filter((r) => r.id !== rowId) };
}
