// Button.tsx — botones de Umami: `Button` (con texto), `IconButton` (solo ícono) y `LinkButton` (un enlace con aspecto de
// botón).

import { Button as AriaButton, Link as AriaLink } from 'react-aria-components';
import type {
  ButtonProps as AriaButtonProps,
  LinkProps as AriaLinkProps,
} from 'react-aria-components';
import type { ReactNode } from 'react';

import { cx } from './cx';
import { FOCUS_RING } from './focus';
import { Icon } from './icons';
import type { AppIconName } from './icons';

/** Variantes de botón: su papel en la pantalla, no su color. */
export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost';

/**
 * Tamaños: por QUIÉN lo toca, no por centímetros (ADR-0010).
 * - `staff`: personal (de pie, con prisa): al menos 48 px de alto.
 * - `customer`: comensal en su celular: al menos 44 px.
 */
export type ButtonSize = 'staff' | 'customer';

/**
 * Clases por variante. El color sale SIEMPRE de un token (`bg-accent`, `text-on-accent`…): ningún color escrito a
 * mano (CLAUDE.md, reglas de diseño).
 *
 * `data-hovered:`, `data-pressed:`, `data-focus-visible:`, `data-disabled:` son variantes de Tailwind que se activan
 * con los atributos que React Aria pone en el botón según lo que pasa (ratón encima, presionado, foco con teclado,
 * deshabilitado). Así el estilo responde al toque y al teclado igual.
 */
const VARIANT: Record<ButtonVariant, string> = {
  // La acción principal de la pantalla (una sola por pantalla): «Cobrar», «Enviar a cocina».
  // Bajo el ratón usa `accent-hover`, que se aleja de la tinta del botón: un filtro de brillo bajaba el contraste del
  // tema claro de 4.6:1 a cerca de 3.6:1 (revisión de la sesión 0.2.4).
  primary: 'bg-accent text-on-accent data-hovered:bg-accent-hover data-pressed:bg-accent-hover',
  // Acción secundaria: «Dividir cuenta», «Cancelar».
  secondary:
    'border border-border-strong bg-transparent text-ink data-hovered:bg-surface-sunken data-pressed:bg-surface-sunken',
  // Acción destructiva: «Cancelar pedido», «Borrar platillo». Usa el color de sistema `error`, no `status-cancelled`:
  // los colores `status-*` son solo para mostrar estados (ux/sistema-diseno.md).
  danger: 'bg-error text-error-on data-hovered:bg-error-hover data-pressed:bg-error-hover',
  // Acción discreta, sin fondo: barras de herramientas, «Ver más».
  ghost: 'bg-transparent text-ink data-hovered:bg-surface-sunken data-pressed:bg-surface-sunken',
};

const SIZE: Record<ButtonSize, string> = {
  staff: 'min-h-touch-staff px-5 text-base',
  customer: 'min-h-touch-customer px-4 text-base',
};

/**
 * Lo común a todos los botones: forma, foco visible y estado deshabilitado.
 *
 * El foco sale de {@link FOCUS_RING} (`focus.ts`), el mismo de todos los componentes que se pueden tocar.
 */
const BASE = cx(
  'inline-flex cursor-pointer items-center justify-center gap-2 rounded-md font-semibold tabular-nums',
  'select-none data-disabled:cursor-not-allowed data-disabled:opacity-50',
  FOCUS_RING,
);

/**
 * Props de {@link Button}.
 *
 * Concepto — `extends` y `Omit`: `ButtonProps` toma todas las props del botón de React Aria (`onPress`,
 * `isDisabled`, `type`…) MENOS (`Omit`) las que este componente maneja a su manera (`className` y `children`), y
 * agrega las suyas. Así quien usa el botón tiene todo lo de React Aria sin reescribirlo.
 */
export interface ButtonProps extends Omit<AriaButtonProps, 'className' | 'children'> {
  /** Papel del botón. Por omisión, `primary`. */
  variant?: ButtonVariant;
  /** Para quién es. Por omisión, `staff` (48 px). */
  size?: ButtonSize;
  /** Ícono opcional antes del texto. */
  icon?: AppIconName;
  /**
   * El texto del botón: verbo + objeto, en español de México («Enviar a cocina», «Cobrar $1 250.00»).
   *
   * Concepto — `ReactNode`: cualquier cosa que React puede pintar (texto, números, otros componentes).
   */
  children: ReactNode;
  /** Clases extra (por ejemplo, `w-full`). */
  className?: string;
}

/**
 * Botón de Umami sobre React Aria Components.
 *
 * Cómo funciona:
 * - React Aria maneja la interacción: toque, clic, teclado (Enter y espacio), foco visible solo con teclado, y
 *   `onPress` (no `onClick`), que funciona igual con dedo, ratón y teclado.
 * - `isPending` (cargando): muestra un ícono girando, anuncia «ocupado» al lector de pantalla e IGNORA nuevos
 *   toques. Así un cajero que toca dos veces «Cobrar» no cobra dos veces.
 * - Variante y tamaño eligen las clases de los mapas `VARIANT` y `SIZE`.
 *
 * Por qué así: el personal toca la pantalla de pie y con prisa; los botones miden al menos 48 px (ADR-0010) y el
 * estado de carga evita dobles cobros. React Aria resuelve accesibilidad y tacto mejor de lo que lo haríamos a mano.
 *
 * @example <Button onPress={cobrar} isPending={cobrando}>Cobrar $1 250.00</Button>
 *
 * Concepto — `...rest`: guarda en `rest` todas las props que no se nombraron antes y luego `{...rest}` se las pasa
 * al botón de React Aria tal cual (por ejemplo `onPress` o `isDisabled`).
 */
export function Button({
  variant = 'primary',
  size = 'staff',
  icon,
  children,
  className,
  isPending,
  ...rest
}: ButtonProps) {
  return (
    <AriaButton
      {...rest}
      isPending={isPending}
      className={cx(BASE, VARIANT[variant], SIZE[size], className)}
    >
      {/* Mientras carga, el ícono de carga reemplaza al ícono del botón; el texto se queda para que no salte. */}
      {isPending === true ? (
        <Icon name="loading" className="animate-spin motion-reduce:animate-none" />
      ) : (
        icon !== undefined && <Icon name={icon} />
      )}
      {children}
    </AriaButton>
  );
}

/** Props de {@link IconButton}. */
export interface IconButtonProps extends Omit<AriaButtonProps, 'className' | 'children'> {
  /** El ícono (vocabulario `appIcons`). */
  icon: AppIconName;
  /**
   * Lo que hace el botón, en palabras: «Cerrar», «Agregar platillo». OBLIGATORIO: un botón sin texto visible
   * necesita nombre para el lector de pantalla y para las pruebas.
   */
  label: string;
  /** Papel del botón. Por omisión, `ghost`. */
  variant?: ButtonVariant;
  /** Para quién es: el botón es cuadrado de 48 px (`staff`) o 44 px (`customer`). Por omisión, `staff`. */
  size?: ButtonSize;
  /** Clases extra. */
  className?: string;
}

/**
 * Botón de solo ícono (cerrar, agregar, borrar), cuadrado y del tamaño táctil mínimo.
 *
 * Cómo funciona: es un {@link Button} sin texto visible; `label` va a `aria-label`, que leen el lector de pantalla y
 * las pruebas.
 *
 * @example <IconButton icon="close" label="Cerrar" onPress={cerrar} />
 */
export function IconButton({
  icon,
  label,
  variant = 'ghost',
  size = 'staff',
  className,
  ...rest
}: IconButtonProps) {
  return (
    <AriaButton
      {...rest}
      aria-label={label}
      className={cx(
        BASE,
        VARIANT[variant],
        size === 'staff' ? 'size-touch-staff' : 'size-touch-customer',
        className,
      )}
    >
      <Icon name={icon} size={22} />
    </AriaButton>
  );
}

/** Props de {@link LinkButton}. */
export interface LinkButtonProps extends Omit<AriaLinkProps, 'className' | 'children' | 'href'> {
  /** A dónde lleva. OBLIGATORIO: sin dirección no es un enlace, es un {@link Button}. */
  href: string;
  /** Papel del botón. Por omisión, `primary`. */
  variant?: ButtonVariant;
  /** Para quién es. Por omisión, `staff` (48 px). */
  size?: ButtonSize;
  /** Ícono opcional antes del texto. */
  icon?: AppIconName;
  /** El texto: verbo + objeto («Escribir por WhatsApp»). */
  children: ReactNode;
  /** Clases extra. */
  className?: string;
}

/**
 * Un enlace (`<a>`) con el aspecto de un {@link Button}: para salir de la app o abrir otra (WhatsApp, el mapa del
 * celular).
 *
 * Por qué no un botón que abre la dirección: el celular reconoce un enlace y abre la app instalada, deja copiar la
 * dirección al mantenerlo presionado, y el lector de pantalla avisa que se va a otro lado. Para hacer algo en esta misma
 * pantalla se usa {@link Button}.
 *
 * @example <LinkButton href="https://wa.me/520000000000" target="_blank" icon="message">Escribir por WhatsApp</LinkButton>
 */
export function LinkButton({
  variant = 'primary',
  size = 'staff',
  icon,
  children,
  className,
  ...rest
}: LinkButtonProps) {
  return (
    <AriaLink {...rest} className={cx(BASE, VARIANT[variant], SIZE[size], className)}>
      {icon !== undefined && <Icon name={icon} />}
      {children}
    </AriaLink>
  );
}
