/**
 * El estado del editor de un producto: el documento que se va a guardar y su tabla de precios, siempre de acuerdo.
 *
 * Cómo funciona: lo que se guarda son las reglas del documento (`price_rules`); la tabla es cómo se ven y se editan
 * (`@umami/domain`, ADR-0028). Cada cambio pasa por una de dos puertas:
 * - {@link withDoc}: cambió el documento (una presentación, un grupo, una opción): la tabla se rehace con
 *   `reconcileTable`, que conserva las filas vacías y sus ids.
 * - {@link withTable}: cambió la tabla (un precio, una fila): las reglas del documento salen de ella con `rulesOfTable`.
 *
 * Por qué así: si la pantalla guardara el documento y la tabla por separado, tarde o temprano dirían cosas distintas y
 * se guardaría algo que la persona no vio.
 *
 * @packageDocumentation
 */

import {
  addRow,
  priceTableOf,
  reconcileTable,
  rulesOfTable,
  type EditorProduct,
  type PriceTable,
} from '@umami/domain';

/** Lo que se está editando. */
export interface EditorState {
  readonly doc: EditorProduct;
  readonly table: PriceTable;
}

/**
 * Asegura que la tabla tenga al menos una fila: sin filas no hay dónde escribir el primer precio. La fila nueva no
 * tiene condiciones («Cualquier combinación»): el precio de un producto sin preguntas.
 */
function withAtLeastOneRow(
  table: PriceTable,
  doc: EditorProduct,
  makeId: () => string,
): PriceTable {
  return table.rows.length > 0 ? table : addRow(table, doc, [], makeId());
}

/** El estado inicial de un documento (el guardado, o uno nuevo). */
export function editorStateOf(doc: EditorProduct, makeId: () => string): EditorState {
  return { doc, table: withAtLeastOneRow(priceTableOf(doc), doc, makeId) };
}

/** Cambió el documento: la tabla se rehace sin perder sus filas vacías. */
export function withDoc(state: EditorState, doc: EditorProduct, makeId: () => string): EditorState {
  return { doc, table: withAtLeastOneRow(reconcileTable(state.table, doc), doc, makeId) };
}

/** Cambió la tabla: las reglas del documento salen de ella. */
export function withTable(state: EditorState, table: PriceTable): EditorState {
  return { doc: { ...state.doc, price_rules: rulesOfTable(table) }, table };
}
