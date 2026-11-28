// kit.tsx — piezas de los bocetos que TODAVÍA no existen en @umami/ui (campos, opciones, contador, tarjetas).
//
// Por qué aquí y no en @umami/ui: son bocetos; estas piezas se prueban primero en las pantallas. Las que sirvan pasan
// a @umami/ui en la sesión 1.3, con React Aria, pruebas y su ficha en el Design System. Mientras tanto son solo de
// presentación: no guardan estado ni hacen nada al tocarlas.
//
// Concepto de React — composición: un componente puede recibir otros componentes como `children` y envolverlos
// (por ejemplo, `<Card>` pone el fondo y el borde, y lo de adentro lo decide quien lo usa).

import { Icon, IconButton, Money, cx } from '@umami/ui';
import type { AppIconName } from '@umami/ui';
import type { ReactNode } from 'react';

/** Tarjeta: superficie elevada con borde sutil. `children` es lo que va adentro. */
export function Card({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <div className={cx('rounded-lg border border-border-subtle bg-surface-raised p-4', className)}>
      {children}
    </div>
  );
}

/** Título de sección pequeño, en tinta secundaria. */
export function SectionTitle({ children, aside }: { children: ReactNode; aside?: ReactNode }) {
  return (
    <div className="flex items-baseline justify-between gap-3">
      <h2 className="text-lg font-bold">{children}</h2>
      {aside !== undefined && <span className="text-sm text-ink-muted">{aside}</span>}
    </div>
  );
}

/**
 * Campo de texto (solo presentación): etiqueta arriba, valor o marcador adentro, ayuda o error abajo.
 *
 * `icon` (opcional) va a la izquierda, en tinta tenue, para reconocer el campo de un vistazo (lupa, teléfono,
 * ubicación). Es decorativo: la etiqueta ya dice qué es, así que el lector de pantalla no lo repite.
 */
export function Field({
  label,
  value,
  placeholder,
  hint,
  error,
  icon,
  size = 'customer',
}: {
  label: string;
  value?: string;
  placeholder?: string;
  hint?: string;
  error?: string;
  icon?: AppIconName;
  size?: 'staff' | 'customer';
}) {
  return (
    <label className="grid gap-1">
      <span className="text-sm font-semibold text-ink-secondary">{label}</span>
      <span
        className={cx(
          'flex items-center gap-2 rounded-md border bg-surface-sunken px-3 text-base',
          size === 'staff' ? 'min-h-touch-staff' : 'min-h-touch-customer',
          error === undefined ? 'border-border-strong' : 'border-error',
        )}
      >
        {icon !== undefined && <Icon name={icon} className="shrink-0 text-ink-muted" />}
        {value ?? <span className="text-ink-muted">{placeholder}</span>}
      </span>
      {error !== undefined ? (
        <span className="flex items-center gap-1 text-sm font-semibold text-error-text">
          <Icon name="error" size={16} />
          {error}
        </span>
      ) : (
        hint !== undefined && <span className="text-sm text-ink-muted">{hint}</span>
      )}
    </label>
  );
}

/** Una opción elegible (tamaño, marisco, picor): marcada se ve con borde y fondo de acento y una palomita. */
export function Choice({
  label,
  selected,
  extra,
}: {
  label: string;
  selected: boolean;
  extra?: number;
}) {
  return (
    <span
      className={cx(
        'inline-flex min-h-touch-customer items-center gap-2 rounded-md border px-3 text-base',
        selected
          ? 'border-accent bg-accent-subtle font-semibold text-ink'
          : 'border-border-strong text-ink',
      )}
    >
      {selected && <Icon name="ready" size={18} className="text-accent-text" />}
      {label}
      {extra !== undefined && (
        <span className="text-sm text-ink-secondary">
          + <Money cents={extra} />
        </span>
      )}
    </span>
  );
}

/** Contador de cantidad: − número +. */
export function Stepper({ qty, size = 'customer' }: { qty: number; size?: 'staff' | 'customer' }) {
  return (
    <span className="inline-flex items-center gap-1 rounded-md border border-border-strong">
      <IconButton icon="subtract" label="Quitar uno" size={size} />
      <span className="min-w-8 text-center text-lg font-bold tabular-nums">{qty}</span>
      <IconButton icon="add" label="Agregar uno" size={size} />
    </span>
  );
}

/** Renglón de un resumen: etiqueta a la izquierda, importe a la derecha. */
export function SumRow({
  label,
  cents,
  strong,
}: {
  label: ReactNode;
  cents: number;
  strong?: boolean;
}) {
  return (
    <div
      className={cx(
        'flex justify-between gap-3',
        strong === true ? 'text-xl font-bold' : 'text-base',
      )}
    >
      <span>{label}</span>
      <Money cents={cents} />
    </div>
  );
}

/** Barra inferior fija de una pantalla de celular: la acción principal, siempre al alcance del pulgar. */
export function BottomBar({ children }: { children: ReactNode }) {
  return (
    <div className="sticky bottom-0 border-t border-border-subtle bg-surface-raised p-4 shadow-lg">
      {children}
    </div>
  );
}

/**
 * Mosaico de un platillo para capturar rápido (mesero y mostrador): nombre y precio, o «Agotado».
 *
 * Agotado NO es transparente: una opacidad baja el contraste del texto debajo de 4.5:1 (revisión de la sesión 0.2.5:
 * «Agotado» quedaba en 2.5:1). Se marca con fondo hundido, tinta secundaria (7:1) y la palabra con su ícono.
 */
export function DishTile({
  name,
  cents,
  soldOut,
}: {
  name: string;
  cents: number;
  soldOut?: boolean;
}) {
  if (soldOut === true) {
    return (
      <div className="grid min-h-24 content-between gap-1 rounded-lg border border-border-subtle bg-surface-sunken p-4">
        <p className="text-lg font-bold text-ink-secondary">{name}</p>
        <p className="flex items-center gap-1 text-sm font-semibold text-ink-secondary">
          <Icon name="warning" size={16} />
          Agotado
        </p>
      </div>
    );
  }
  return (
    <Card className="grid min-h-24 content-between gap-1">
      <p className="text-lg font-bold">{name}</p>
      <Money cents={cents} className="text-ink-secondary" />
    </Card>
  );
}
