/**
 * @umami/ui — el sistema de diseño de Umami en código (ADR-0010).
 *
 * Qué trae:
 * - Componentes de presentación: {@link Button}, {@link IconButton}, {@link StatusBadge}, {@link Money},
 *   {@link Logo} e {@link Icon}. No hablan con la API ni guardan estado global (CLAUDE.md, reglas de diseño).
 * - {@link formatMoney}: el formato de dinero de Umami.
 * - Los tokens como datos de TypeScript (`colors`, `text`, `space`…) para React Native.
 * - CSS aparte: `@umami/ui/styles.css` (Tailwind + tokens) y `@umami/ui/tokens.css` (solo tokens).
 *
 * Concepto — `export … from`: este archivo no define nada; reúne lo público de cada archivo para que las apps
 * importen todo de un solo lugar: `import { Button, Money } from '@umami/ui'`.
 */

export { Button, IconButton } from './Button';
export type { ButtonProps, ButtonSize, ButtonVariant, IconButtonProps } from './Button';
export { Icon, appIcons } from './icons';
export type { AppIconName, IconProps } from './icons';
export { Logo } from './Logo';
export type { LogoProps, LogoVariant } from './Logo';
export { Money } from './Money';
export type { MoneyProps } from './Money';
// formatMoney vive en @umami/domain desde la 1.3.3 (es lógica sin pantalla); se vuelve a exportar aquí para que nada
// que ya lo importe de @umami/ui cambie.
export { formatMoney } from '@umami/domain';
export { StatusBadge, statusLabels } from './StatusBadge';
export type { OperationStatus, StatusBadgeProps } from './StatusBadge';
export { cx } from './cx';
export type { ClassValue } from './cx';
export * from './tokens';
