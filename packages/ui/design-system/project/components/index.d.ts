// Tipos del bundle de Umami UI (documentación para el Design System; el código fuente está en packages/ui/src).
import type * as React from 'react';

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost';
export type ButtonSize = 'staff' | 'customer';
export type OperationStatus =
  'pending' | 'preparing' | 'ready' | 'delivered' | 'cancelled' | 'late';
export type AppIconName =
  | 'pending'
  | 'preparing'
  | 'ready'
  | 'delivered'
  | 'cancelled'
  | 'late'
  | 'success'
  | 'warning'
  | 'error'
  | 'info'
  | 'loading'
  | 'add'
  | 'subtract'
  | 'delete'
  | 'edit'
  | 'close'
  | 'back'
  | 'forward'
  | 'search'
  | 'send'
  | 'print'
  | 'cash'
  | 'card'
  | 'receipt'
  | 'split'
  | 'kitchen'
  | 'dineIn'
  | 'pickup'
  | 'delivery'
  | 'counter'
  | 'phone'
  | 'location'
  | 'message'
  | 'menu'
  | 'user'
  | 'settings';

/** Botón con texto (verbo + objeto). Mientras `isPending`, ignora más toques. */
export interface ButtonProps {
  variant?: ButtonVariant;
  size?: ButtonSize;
  icon?: AppIconName;
  children: React.ReactNode;
  onPress?: () => void;
  isPending?: boolean;
  isDisabled?: boolean;
  className?: string;
}
export declare function Button(props: ButtonProps): React.ReactElement;

/** Botón de solo ícono; `label` es obligatorio. */
export interface IconButtonProps {
  icon: AppIconName;
  label: string;
  variant?: ButtonVariant;
  size?: ButtonSize;
  onPress?: () => void;
  isDisabled?: boolean;
  className?: string;
}
export declare function IconButton(props: IconButtonProps): React.ReactElement;

/** Insignia de un estado de operación: color, ícono y texto. */
export interface StatusBadgeProps {
  status: OperationStatus;
  size?: 'md' | 'lg';
  className?: string;
}
export declare function StatusBadge(props: StatusBadgeProps): React.ReactElement;

/** Importe en centavos enteros, con formato $1 250.00 y cifras tabulares. */
export interface MoneyProps {
  cents: number;
  className?: string;
}
export declare function Money(props: MoneyProps): React.ReactElement;

/** Isotipo de Umami; cambia de tema solo. */
export interface LogoProps {
  variant?: 'isotipo' | 'horizontal' | 'apilado';
  size?: number;
  tone?: 'color' | 'mono';
  title?: string | null;
  className?: string;
}
export declare function Logo(props: LogoProps): React.ReactElement;

/** Ícono del vocabulario appIcons. Sin `label`, decorativo. */
export interface IconProps {
  name: AppIconName;
  label?: string;
  size?: number;
  className?: string;
}
export declare function Icon(props: IconProps): React.ReactElement;

/** Formato de dinero: 125000 → "$1 250.00". */
export declare function formatMoney(cents: number): string;

declare global {
  interface Window {
    UmamiUI: {
      React: typeof React;
      createRoot: (container: Element) => { render(node: React.ReactNode): void };
      Button: typeof Button;
      IconButton: typeof IconButton;
      StatusBadge: typeof StatusBadge;
      Money: typeof Money;
      Logo: typeof Logo;
      Icon: typeof Icon;
      formatMoney: typeof formatMoney;
      appIcons: Record<AppIconName, unknown>;
    };
  }
}
