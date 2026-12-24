/**
 * Los enlaces de la cuenta dentro de una sucursal: cambiar de sucursal y cambiar el PIN.
 *
 * @packageDocumentation
 */

import { cx, focusRingNative } from '@umami/ui';
import { Link } from '@tanstack/react-router';

import type { Session } from '../access';

const accountLink = cx(
  'flex min-h-touch-staff items-center rounded-md font-medium text-ink-secondary hover:bg-surface-sunken',
  focusRingNative,
);

/**
 * «Cambiar sucursal» (quien trabaja en varias) y «Cambiar mi PIN» (sesión de PIN). Van en la columna de la computadora
 * y, en celular y tablet vertical, en la portada: ahí no hay columna y sin ellos no habría cómo llegar.
 */
export function AccountLinks({ session }: { session: Session }) {
  return (
    <>
      {session.branches.length > 1 ? (
        <Link to="/sucursal" className={accountLink}>
          Cambiar sucursal
        </Link>
      ) : null}
      {session.kind === 'pin' ? (
        <Link to="/tablet/cambiar-pin" className={accountLink}>
          Cambiar mi PIN
        </Link>
      ) : null}
    </>
  );
}
