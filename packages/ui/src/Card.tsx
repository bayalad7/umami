// Card.tsx — la tarjeta (superficie elevada) y el título de una sección.
//
// Concepto de React — composición: un componente puede recibir otros componentes como `children` y envolverlos.
// `<Card>` pone el fondo, el borde y el espacio; lo de adentro lo decide quien lo usa.

import type { ReactNode } from 'react';

import { cx } from './cx';

/** Props de {@link Card}. */
export interface CardProps {
  /** Lo que va adentro de la tarjeta. */
  children: ReactNode;
  /** Clases extra, por ejemplo para acomodar el contenido (`grid gap-3`). */
  className?: string;
}

/**
 * Tarjeta: superficie elevada con borde sutil y espacio interior.
 *
 * Por qué así: es solo presentación (un `<div>`); no se puede tocar. Si toda la tarjeta tiene que responder al toque,
 * lo que se usa es un botón con este aspecto (por ejemplo {@link DishTile}), no una tarjeta con `onClick`, que el
 * teclado y el lector de pantalla no sabrían usar.
 *
 * @example <Card className="grid gap-3">…</Card>
 */
export function Card({ children, className }: CardProps) {
  return (
    <div className={cx('rounded-lg border border-border-subtle bg-surface-raised p-4', className)}>
      {children}
    </div>
  );
}

/** Props de {@link SectionTitle}. */
export interface SectionTitleProps {
  /** El título: un sustantivo corto («Cuenta», «Formas de pago»). */
  children: ReactNode;
  /** Un dato al lado, en tinta tenue («4 personas · 41 min», «IVA incluido»). */
  aside?: ReactNode;
  /** Nivel del encabezado: `2` (por omisión) para las secciones de una pantalla, `3` dentro de ellas. */
  level?: 2 | 3;
}

/**
 * Título de una sección, con un dato opcional a la derecha.
 *
 * Por qué es un encabezado de verdad (`<h2>` o `<h3>`): el lector de pantalla deja saltar de sección en sección por
 * sus encabezados; un texto grande en un `<p>` no se podría encontrar así.
 *
 * Concepto — `const Heading = level === 2 ? 'h2' : 'h3'`: en JSX, una variable con el nombre de una etiqueta
 * (`'h2'`) se puede usar como componente (`<Heading>`), siempre que empiece con mayúscula.
 *
 * @example <SectionTitle aside="Turno 42">Orden de mostrador</SectionTitle>
 */
export function SectionTitle({ children, aside, level = 2 }: SectionTitleProps) {
  const Heading = level === 2 ? 'h2' : 'h3';
  return (
    <div className="flex items-baseline justify-between gap-3">
      <Heading className="text-lg font-bold">{children}</Heading>
      {aside !== undefined && <span className="text-sm text-ink-muted">{aside}</span>}
    </div>
  );
}
