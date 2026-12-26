/**
 * @umami/ui — el sistema de diseño de Umami en código (ADR-0010).
 *
 * Qué trae:
 * - Componentes de presentación: {@link Button}, {@link IconButton}, {@link StatusBadge}, {@link LateBadge},
 *   {@link Money}, {@link Logo} e {@link Icon}; los controles {@link TextField}, {@link ChoiceGroup} con
 *   {@link Choice} y {@link Stepper}; y las piezas de pantalla {@link Card}, {@link SectionTitle}, {@link SumRow},
 *   {@link BottomBar} y {@link DishTile} (sesión 1.3.4, P-028); el teclado del PIN, {@link PinPad} (1.3.4); y lo que pide
 *   el editor del menú (1.3.5): {@link ConfirmDialog}, {@link Select}, {@link Switch}, {@link TextArea} y
 *   {@link MoneyField}; y el color del restaurante en su página de pedidos, {@link restaurantTheme} (1.4.1); y {@link RepeatChoiceGroup} con {@link RepeatChoice}, las opciones
 *   que se pueden repetir, y {@link Sheet}, la hoja a pantalla completa (1.4.2); y {@link Notice}, el aviso dentro de una pantalla (1.4.4); y {@link LinkButton}, un
 *   enlace con aspecto de botón (1.4.6). No hablan con la API ni guardan estado global
 *   (CLAUDE.md, reglas de diseño).
 * - {@link formatMoney}: el formato de dinero de Umami.
 * - Los tokens como datos de TypeScript (`colors`, `text`, `space`…) para React Native.
 * - CSS aparte: `@umami/ui/styles.css` (Tailwind + tokens) y `@umami/ui/tokens.css` (solo tokens).
 *
 * Concepto — `export … from`: este archivo no define nada; reúne lo público de cada archivo para que las apps
 * importen todo de un solo lugar: `import { Button, Money } from '@umami/ui'`.
 */

export { Button, IconButton, LinkButton } from './Button';
export type {
  ButtonProps,
  ButtonSize,
  ButtonVariant,
  IconButtonProps,
  LinkButtonProps,
} from './Button';
export { Icon, appIcons } from './icons';
export type { AppIconName, IconProps } from './icons';
export { Logo } from './Logo';
export type { LogoProps, LogoVariant } from './Logo';
export { Money } from './Money';
export type { MoneyProps } from './Money';
// formatMoney vive en @umami/domain desde la 1.3.3 (es lógica sin pantalla); se vuelve a exportar aquí para que nada
// que ya lo importe de @umami/ui cambie.
export { formatMoney } from '@umami/domain';
export { LateBadge, StatusBadge, statusLabels } from './StatusBadge';
export type { LateBadgeProps, OperationStatus, StatusBadgeProps } from './StatusBadge';
export { BottomBar } from './BottomBar';
export type { BottomBarProps } from './BottomBar';
export { Card, SectionTitle } from './Card';
export type { CardProps, SectionTitleProps } from './Card';
export { Choice, ChoiceGroup } from './Choice';
export type { ChoiceGroupProps, ChoiceProps, ChoiceSelectionMode } from './Choice';
export { DishTile } from './DishTile';
export type { DishTileProps } from './DishTile';
export { Notice } from './Notice';
export type { NoticeProps, NoticeTone } from './Notice';
export { PinPad } from './PinPad';
export type { PinPadProps } from './PinPad';
export { Stepper } from './Stepper';
export type { StepperProps } from './Stepper';
export { RepeatChoice, RepeatChoiceGroup } from './RepeatChoice';
export { Sheet } from './Sheet';
export type { SheetProps } from './Sheet';
export type { RepeatChoiceGroupProps, RepeatChoiceProps } from './RepeatChoice';
export { SumRow } from './SumRow';
export type { SumRowProps } from './SumRow';
export { TextField } from './TextField';
export type { ControlSize, TextFieldProps } from './TextField';
// Lo que pide el editor del menú (sesión 1.3.5).
export { ConfirmDialog } from './ConfirmDialog';
export type { ConfirmDialogProps } from './ConfirmDialog';
export { MoneyField } from './MoneyField';
export type { MoneyFieldProps } from './MoneyField';
export { Select } from './Select';
export type { SelectOption, SelectProps } from './Select';
export { Switch } from './Switch';
export type { SwitchProps } from './Switch';
export { TextArea } from './TextArea';
export type { TextAreaProps } from './TextArea';
// El color del restaurante en su página de pedidos, sin perder lo legible (sesión 1.4.1, situación 8).
export {
  MIN_TEXT_CONTRAST,
  MIN_UI_CONTRAST,
  contrastRatio,
  restaurantTheme,
} from './restaurant-theme';
export type { BrandMode, RestaurantTheme } from './restaurant-theme';
// Los anillos de foco, para que las apps marquen el foco igual que los componentes (por ejemplo, en los enlaces).
export { FOCUS_RING as focusRing, FOCUS_RING_NATIVE as focusRingNative } from './focus';
export { cx } from './cx';
export type { ClassValue } from './cx';
export * from './tokens';
