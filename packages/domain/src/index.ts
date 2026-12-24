/**
 * `@umami/domain`: la lógica sin pantalla de Umami, la que comparten la web, el escritorio y la app móvil (ADR-0007,
 * ADR-0009).
 *
 * - Dinero (ADR-0012): `formatMoney` y `taxBreakdown`.
 * - Vista previa de precio (ADR-0022): `priceItem`, `offeredOptions` y `fromPublicMenu`. Pasa los mismos casos de
 *   `contracts/examples/pricing/` que el servidor.
 * - Editor del menú (sesión 1.3.5, ADR-0028): `parseMoney` y `formatMoneyInput` (el campo de precio), la tabla de precios
 *   (`priceTableOf`, `rulesOfTable`, `setCell`, `addMissingRows`, `reconcileTable`, `addRow`, `removeRow`,
 *   `conditionLabels`), la vista previa del producto en
 *   edición (`previewMenuOf`) y el resumen de cambios para la confirmación (`summarizeChanges`, `describeChanges`).
 *
 * @packageDocumentation
 */

export { formatMoney, formatMoneyInput, parseMoney, taxBreakdown } from './money';
export type { TaxBreakdown } from './money';
export {
  fromPublicMenu,
  groupFromContract,
  MAX_COMBINATIONS,
  MAX_QUANTITY,
  offeredOptions,
  priceItem,
  ruleFromContract,
} from './pricing';
export {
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
} from './price-table';
export type {
  EditorCondition,
  EditorProduct,
  EditorRule,
  MissingRowsResult,
  PriceCell,
  PriceColumn,
  PriceRow,
  PriceTable,
} from './price-table';
export {
  describeChanges,
  EDITING_PRODUCT_ID,
  pricingProductOf,
  previewMenuOf,
  summarizeChanges,
} from './product-editor';
export type {
  OrderedList,
  PieceChanges,
  PreviewOptions,
  ProductChanges,
  ProductField,
} from './product-editor';
export type {
  BranchAdjustments,
  Condition,
  Id,
  ItemPrice,
  ItemRequest,
  OfferedOptions,
  Option,
  OptionGroup,
  PriceRule,
  PricingError,
  PricingErrorCode,
  PricingMenu,
  Product,
} from './pricing';
