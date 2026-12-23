/**
 * `@umami/domain`: la lógica sin pantalla de Umami, la que comparten la web, el escritorio y la app móvil (ADR-0007,
 * ADR-0009).
 *
 * - Dinero (ADR-0012): `formatMoney` y `taxBreakdown`.
 * - Vista previa de precio (ADR-0022): `priceItem`, `offeredOptions` y `fromPublicMenu`. Pasa los mismos casos de
 *   `contracts/examples/pricing/` que el servidor.
 *
 * @packageDocumentation
 */

export { formatMoney, taxBreakdown } from './money';
export type { TaxBreakdown } from './money';
export {
  fromPublicMenu,
  MAX_COMBINATIONS,
  MAX_QUANTITY,
  offeredOptions,
  priceItem,
} from './pricing';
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
