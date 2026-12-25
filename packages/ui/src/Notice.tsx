// Notice.tsx — un aviso dentro de la pantalla: algo que conviene saber o que hay que corregir.

import type { ReactNode } from 'react';

import { cx } from './cx';
import { Icon } from './icons';
import type { AppIconName } from './icons';

/** Qué tan importante es un aviso: su papel, no su color. */
export type NoticeTone = 'info' | 'warning' | 'error' | 'success';

/** Props de {@link Notice}. */
export interface NoticeProps {
  /** `info` (por omisión), `warning`, `error` o `success`. */
  tone?: NoticeTone;
  /** El mensaje: qué pasó y qué hacer. Puede traer un botón. */
  children: ReactNode;
  /**
   * Si el lector de pantalla lo lee en cuanto aparece, interrumpiendo y sin mover el foco. Para lo que pasa por una acción de la persona
   * («El precio cambió»); un aviso que ya estaba al abrir la pantalla no lo necesita.
   */
  isLive?: boolean;
  /** Clases extra. */
  className?: string;
}

/** Fondo, tinta e ícono de cada papel. La tinta sobre su fondo la comprueba `scripts/contrast.mjs`. */
const TONE: Record<NoticeTone, { readonly box: string; readonly icon: AppIconName }> = {
  info: { box: 'bg-info-subtle text-info-text', icon: 'info' },
  warning: { box: 'bg-warning-subtle text-warning-text', icon: 'warning' },
  error: { box: 'bg-error-subtle text-error-text', icon: 'error' },
  success: { box: 'bg-success-subtle text-success-text', icon: 'success' },
};

/**
 * Aviso en un recuadro con su ícono: nunca se comunica solo con color.
 *
 * Por qué no sirve para el error de un campo: ese va en el campo (`errorMessage` de {@link TextField}), junto a lo que hay
 * que corregir. El aviso es para lo que toca a toda la pantalla.
 *
 * @example <Notice tone="warning">Por ahora no recibimos pedidos.</Notice>
 */
export function Notice({ tone = 'info', children, isLive = false, className }: NoticeProps) {
  const { box, icon } = TONE[tone];
  return (
    <div
      // `alert` y no `status`: un `status` que aparece ya con su texto casi nunca se lee, porque el lector solo anuncia los
      // cambios de una región que ya conocía. Un `alert` sí se lee al aparecer.
      role={isLive ? 'alert' : undefined}
      className={cx('flex items-start gap-2 rounded-md p-3 text-base', box, className)}
    >
      <Icon name={icon} className="mt-0.5 shrink-0" />
      <div className="grid min-w-0 flex-1 gap-1">{children}</div>
    </div>
  );
}
