// Tipos del bundle de Umami UI (documentación para el Design System; el código fuente está en packages/ui/src).
import type * as React from 'react';

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost';
export type ButtonSize = 'staff' | 'customer';
export type OperationStatus = 'pending' | 'preparing' | 'ready' | 'delivered' | 'cancelled';
export type ControlSize = 'staff' | 'customer';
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
  | 'copy'
  | 'moveUp'
  | 'moveDown'
  | 'archive'
  | 'unarchive'
  | 'history'
  | 'backspace'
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
  | 'image'
  | 'menu'
  | 'expand'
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

/** La condición «retrasado», junto a la insignia del estado; `minutes` > 0 se lee «Retrasado · +8 min». */
export interface LateBadgeProps {
  minutes?: number;
  size?: 'md' | 'lg';
  className?: string;
}
export declare function LateBadge(props: LateBadgeProps): React.ReactElement;

/** Campo de texto con etiqueta, ayuda y error. */
export interface TextFieldProps {
  label: string;
  placeholder?: string;
  description?: string;
  errorMessage?: string;
  icon?: AppIconName;
  size?: ControlSize;
  type?: string;
  value?: string;
  defaultValue?: string;
  onChange?: (value: string) => void;
  isRequired?: boolean;
  isDisabled?: boolean;
  className?: string;
}
export declare function TextField(props: TextFieldProps): React.ReactElement;

/** Grupo de opciones de una (`single`) o de varias (`multiple`); la elección siempre es una lista. */
export interface ChoiceGroupProps {
  label: string;
  description?: string;
  hideLabel?: boolean;
  selectionMode?: 'single' | 'multiple';
  /** Solo en single: la elegida se puede quitar (casillas; elegir otra reemplaza a la anterior). */
  isClearable?: boolean;
  value?: readonly string[];
  defaultValue?: readonly string[];
  onChange?: (value: string[]) => void;
  isRequired?: boolean;
  isDisabled?: boolean;
  size?: ControlSize;
  children: React.ReactNode;
  className?: string;
}
export declare function ChoiceGroup(props: ChoiceGroupProps): React.ReactElement;

/** Una opción de un ChoiceGroup; `extraCents` se ve como «+ $24.00». */
export interface ChoiceProps {
  value: string;
  label: string;
  /** El recargo; con 0 no se escribe «+ $0.00». */
  extraCents?: number;
  isDisabled?: boolean;
  /** Agotada por hoy: deshabilitada, con ícono y «Agotado», fondo hundido (nunca transparencia). */
  soldOut?: boolean;
}
export declare function Choice(props: ChoiceProps): React.ReactElement;

/** Contador de cantidad (de 1 a 99 por omisión). */
export interface StepperProps {
  label: string;
  hideLabel?: boolean;
  /** Texto bajo la etiqueta que describe al campo («+ $10.00», «Agotado por hoy»). */
  description?: React.ReactNode;
  /** La etiqueta en tinta principal (el nombre de una opción) y no como rótulo. */
  strongLabel?: boolean;
  size?: ControlSize;
  value?: number;
  defaultValue?: number;
  onChange?: (value: number) => void;
  minValue?: number;
  maxValue?: number;
  isDisabled?: boolean;
  className?: string;
}
export declare function Stepper(props: StepperProps): React.ReactElement;

/** Opciones que se repiten («3 tacos»): un contador por opción y un máximo para el grupo. */
export interface RepeatChoiceGroupProps {
  label: string;
  description?: string;
  max: number;
  /** Lo elegido, con repetidos: ['pastor', 'pastor', 'suadero']. */
  value: readonly string[];
  onChange: (value: string[]) => void;
  size?: ControlSize;
  isDisabled?: boolean;
  children: React.ReactNode;
  className?: string;
}
export declare function RepeatChoiceGroup(props: RepeatChoiceGroupProps): React.ReactElement;

/** Una opción de un RepeatChoiceGroup: nombre, recargo y contador. */
export interface RepeatChoiceProps {
  value: string;
  label: string;
  extraCents?: number;
  /** Si se puede agregar otra con lo elegido (por omisión, sí). */
  canAdd?: boolean;
  /** Agotada por hoy: texto e ícono, fondo hundido. */
  soldOut?: boolean;
}
export declare function RepeatChoice(props: RepeatChoiceProps): React.ReactElement;

/** Teclado del PIN (4 a 6 números): un punto por lugar, nunca los números; teclas de 64 px. */
export interface PinPadProps {
  label: string;
  value: string;
  onChange: (value: string) => void;
  onSubmit: () => void;
  submitLabel?: string;
  minLength?: number;
  maxLength?: number;
  errorMessage?: string;
  isPending?: boolean;
  isDisabled?: boolean;
  className?: string;
}
export declare function PinPad(props: PinPadProps): React.ReactElement;

/** Una opción de `Select`. */
export interface SelectOption {
  id: string;
  label: string;
  description?: string;
  isDisabled?: boolean;
}
/** Elegir uno de una lista corta; etiqueta obligatoria. */
export interface SelectProps {
  label: string;
  options: readonly SelectOption[];
  value: string | null;
  onChange: (id: string) => void;
  placeholder?: string;
  description?: string;
  errorMessage?: string;
  size?: ControlSize;
  isDisabled?: boolean;
  className?: string;
}
export declare function Select(props: SelectProps): React.ReactElement;

/** Sí o no que aplica de inmediato; dice «Sí» o «No» junto al interruptor. */
export interface SwitchProps {
  label: string;
  isSelected: boolean;
  onChange: (isSelected: boolean) => void;
  description?: string;
  isDisabled?: boolean;
  className?: string;
}
export declare function Switch(props: SwitchProps): React.ReactElement;

/** Texto de varias líneas con contador cuando hay `maxLength`. */
export interface TextAreaProps {
  label: string;
  value?: string;
  onChange?: (value: string) => void;
  maxLength?: number;
  placeholder?: string;
  description?: string;
  errorMessage?: string;
  rows?: number;
  isDisabled?: boolean;
  className?: string;
}
export declare function TextArea(props: TextAreaProps): React.ReactElement;

/** Importe en pesos; entrega centavos enteros o `null` (con `allowEmpty`). */
export interface MoneyFieldProps {
  label: string;
  valueCents: number | null;
  onChange: (cents: number | null) => void;
  allowEmpty?: boolean;
  minCents?: number;
  hideLabel?: boolean;
  description?: string;
  errorMessage?: string;
  size?: ControlSize;
  isDisabled?: boolean;
  className?: string;
}
export declare function MoneyField(props: MoneyFieldProps): React.ReactElement;

/** Pregunta antes de una acción que publica o no se deshace sola; «Cancelar» recibe el foco. */
export interface ConfirmDialogProps {
  isOpen: boolean;
  title: string;
  children?: React.ReactNode;
  confirmLabel: string;
  cancelLabel?: string;
  variant?: 'primary' | 'danger';
  isPending?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}
export declare function ConfirmDialog(props: ConfirmDialogProps): React.ReactElement;

/** Hoja a pantalla completa: flecha para volver y título arriba, contenido que se desliza y barra fija abajo. */
export interface SheetProps {
  isOpen: boolean;
  /** Nombra a la hoja para el lector de pantalla («Ceviche»). */
  title: string;
  /** La flecha de arriba o Esc. */
  onClose: () => void;
  /** Lo que dice la flecha al lector de pantalla (por omisión, «Volver»). */
  backLabel?: string;
  children: React.ReactNode;
  /** La acción principal, fija abajo. */
  footer?: React.ReactNode;
  size?: ButtonSize;
}
export declare function Sheet(props: SheetProps): React.ReactElement;

/** Tarjeta: superficie elevada con borde sutil. */
export interface CardProps {
  children: React.ReactNode;
  className?: string;
}
export declare function Card(props: CardProps): React.ReactElement;

/** Título de sección (h2 o h3) con un dato opcional a la derecha. */
export interface SectionTitleProps {
  children: React.ReactNode;
  aside?: React.ReactNode;
  level?: 2 | 3;
}
export declare function SectionTitle(props: SectionTitleProps): React.ReactElement;

/** Renglón de un resumen de importes, en centavos. */
export interface SumRowProps {
  label: React.ReactNode;
  cents: number;
  strong?: boolean;
}
export declare function SumRow(props: SumRowProps): React.ReactElement;

/** Barra inferior fija del celular con la acción principal. */
export interface BottomBarProps {
  children: React.ReactNode;
  className?: string;
}
export declare function BottomBar(props: BottomBarProps): React.ReactElement;

/** Mosaico de un platillo; agotado dice «Agotado» y no se puede tocar. */
export interface DishTileProps {
  name: string;
  cents: number;
  soldOut?: boolean;
  onPress?: () => void;
  className?: string;
}
export declare function DishTile(props: DishTileProps): React.ReactElement;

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
      LateBadge: typeof LateBadge;
      TextField: typeof TextField;
      ChoiceGroup: typeof ChoiceGroup;
      Choice: typeof Choice;
      Stepper: typeof Stepper;
      RepeatChoiceGroup: typeof RepeatChoiceGroup;
      RepeatChoice: typeof RepeatChoice;
      PinPad: typeof PinPad;
      Select: typeof Select;
      Switch: typeof Switch;
      TextArea: typeof TextArea;
      MoneyField: typeof MoneyField;
      ConfirmDialog: typeof ConfirmDialog;
      Sheet: typeof Sheet;
      Card: typeof Card;
      SectionTitle: typeof SectionTitle;
      SumRow: typeof SumRow;
      BottomBar: typeof BottomBar;
      DishTile: typeof DishTile;
      Money: typeof Money;
      Logo: typeof Logo;
      Icon: typeof Icon;
      formatMoney: typeof formatMoney;
      appIcons: Record<AppIconName, unknown>;
    };
  }
}
