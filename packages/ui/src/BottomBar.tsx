// BottomBar.tsx — la barra inferior fija de una pantalla de celular.

import type { ReactNode } from 'react';

import { cx } from './cx';

/** Props de {@link BottomBar}. */
export interface BottomBarProps {
  /** La acción principal de la pantalla (normalmente un solo `Button` con `className="w-full"`). */
  children: ReactNode;
  /** Clases extra. */
  className?: string;
}

/**
 * Barra inferior fija: la acción principal siempre al alcance del pulgar («Ver pedido · $830.00»).
 *
 * Cómo funciona: `sticky bottom-0` la deja pegada al borde de abajo mientras el contenido se desplaza por detrás; la
 * sombra la separa de lo que pasa debajo.
 *
 * Por qué así: el cliente usa el celular con una mano (reglas de diseño); el botón que avanza el pedido no debe
 * obligarlo a subir el dedo ni a buscarlo al final de la lista.
 *
 * @example <BottomBar><Button size="customer" className="w-full">Continuar</Button></BottomBar>
 */
export function BottomBar({ children, className }: BottomBarProps) {
  return (
    <div
      className={cx(
        'sticky bottom-0 border-t border-border-subtle bg-surface-raised p-4 shadow-lg',
        className,
      )}
    >
      {children}
    </div>
  );
}
