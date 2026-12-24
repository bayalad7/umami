// icons.tsx — el vocabulario de íconos de Umami (`appIcons`) y el componente `Icon`.

import {
  Archive,
  ArchiveRestore,
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  Banknote,
  Bike,
  Check,
  CheckCheck,
  ChefHat,
  ChevronDown,
  CircleCheck,
  CircleX,
  Clock,
  Copy,
  CreditCard,
  Delete,
  Flame,
  History,
  ImageIcon,
  Info,
  LoaderCircle,
  MapPin,
  Menu,
  MessageCircle,
  Minus,
  Pencil,
  Phone,
  Plus,
  Printer,
  Receipt,
  Search,
  Send,
  Settings,
  Split,
  ShoppingBag,
  Store,
  Trash2,
  TriangleAlert,
  User,
  Utensils,
  X,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';

/**
 * El vocabulario de íconos de Umami: un nombre por SIGNIFICADO, con su ícono de Lucide.
 *
 * Cómo funciona: las pantallas piden `<Icon name="ready" />`, nunca el ícono de Lucide directo. Así un mismo
 * significado tiene siempre el mismo dibujo («listo» es siempre la palomita) y cambiarlo es cambiar una línea aquí.
 *
 * Por qué así: los estados de operación se reconocen por ícono y texto, no solo por color (ADR-0010); si cada
 * pantalla eligiera su ícono, la palomita de «listo» podría aparecer también como «pagado» y confundir.
 *
 * Conceptos:
 * - `LucideIcon` es el TIPO de un componente de ícono de Lucide; `import type` trae solo el tipo, sin código.
 * - `satisfies Record<string, LucideIcon>`: TypeScript comprueba que cada valor sea un ícono, SIN olvidar los nombres
 *   exactos de las llaves (a diferencia de escribir `: Record<string, LucideIcon>`, que los borraría).
 * - `as const`: los valores no cambian; junto con `satisfies`, las llaves se vuelven una unión de nombres fijos.
 */
export const appIcons = {
  // Estados de operación (ux/sistema-diseno.md §Estados).
  pending: Clock,
  preparing: Flame,
  ready: Check,
  delivered: CheckCheck,
  cancelled: X,
  late: TriangleAlert,
  // Estados del sistema.
  success: CircleCheck,
  warning: TriangleAlert,
  error: CircleX,
  info: Info,
  loading: LoaderCircle,
  // Acciones.
  add: Plus,
  subtract: Minus,
  delete: Trash2,
  edit: Pencil,
  copy: Copy,
  // Ordenar una lista con botones (el editor del menú, 1.3.5): sube o baja un lugar.
  moveUp: ArrowUp,
  moveDown: ArrowDown,
  // Archivar y regresar (secciones y productos del menú) y el historial de versiones con «Restaurar».
  archive: Archive,
  unarchive: ArchiveRestore,
  history: History,
  // El último carácter escrito (teclado del PIN): la tecla de retroceso, no el bote de basura de `delete`.
  backspace: Delete,
  close: X,
  back: ArrowLeft,
  forward: ArrowRight,
  search: Search,
  send: Send,
  print: Printer,
  // Dinero.
  cash: Banknote,
  card: CreditCard,
  receipt: Receipt,
  split: Split,
  // Operación del restaurante.
  kitchen: ChefHat,
  dineIn: Utensils,
  pickup: ShoppingBag,
  delivery: Bike,
  counter: Store,
  phone: Phone,
  location: MapPin,
  message: MessageCircle,
  // ImageIcon: el mismo dibujo que `Image` de Lucide, con un nombre que no tapa al `Image` del navegador.
  image: ImageIcon,
  // Navegación.
  menu: Menu,
  // Abre una lista para elegir (Select).
  expand: ChevronDown,
  user: User,
  settings: Settings,
} as const satisfies Record<string, LucideIcon>;

/**
 * El nombre de un ícono del vocabulario: `'pending' | 'ready' | 'cash' | …`.
 *
 * Concepto — `keyof typeof appIcons`: `typeof` toma el tipo del objeto `appIcons`; `keyof` saca la unión de sus
 * llaves. Escribir `<Icon name="redy" />` es un error al compilar.
 */
export type AppIconName = keyof typeof appIcons;

/** Props de {@link Icon}. */
export interface IconProps {
  /** Qué significa el ícono (vocabulario {@link appIcons}). */
  name: AppIconName;
  /**
   * Texto para lectores de pantalla. Si el ícono va junto a un texto que ya dice lo mismo (lo normal), se omite y
   * el ícono queda oculto para el lector. Si el ícono va solo, se escribe: `label="Cerrar"`.
   */
  label?: string;
  /** Tamaño en píxeles. Por omisión, 20. */
  size?: number;
  /** Clases extra (por ejemplo, un color: `className="text-status-ready-text"`). */
  className?: string;
}

/**
 * Un ícono del vocabulario de Umami.
 *
 * Cómo funciona: busca el componente de Lucide en {@link appIcons} y lo pinta con trazo de 2 px y el color del texto
 * que lo rodea (`currentColor`), así toma el color del botón o la insignia donde esté.
 *
 * @example <Icon name="ready" />            junto a «Listo»: oculto para el lector de pantalla
 * @example <Icon name="close" label="Cerrar" />   solo: el lector dice «Cerrar»
 *
 * Concepto — `size = 20`: valor por omisión de una prop; si no se pasa, vale 20.
 * Concepto — una variable con mayúscula inicial (`Glyph`) se puede usar como etiqueta de JSX: `<Glyph />`.
 */
export function Icon({ name, label, size = 20, className }: IconProps) {
  const Glyph = appIcons[name];
  // Con texto: el ícono es una imagen con nombre. Sin texto: es decoración y el lector de pantalla lo salta.
  // `{...objeto}` (spread) pasa cada campo del objeto como un atributo.
  const a11y =
    label === undefined
      ? { 'aria-hidden': true as const }
      : { role: 'img' as const, 'aria-label': label };
  return <Glyph size={size} strokeWidth={2} className={className} focusable={false} {...a11y} />;
}
