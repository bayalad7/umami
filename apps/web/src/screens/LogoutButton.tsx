/**
 * El botón para salir, con su aviso si la sesión no se pudo cerrar. Lo usan todas las pantallas que ofrecen salir.
 *
 * @packageDocumentation
 */

import { Button } from '@umami/ui';

import type { Session } from '../access';
import { useLogout } from '../logout';

/** El aviso cuando la API no pudo cerrar la sesión: sigue abierta, y hay que decirlo. */
export const logoutErrorMessage =
  'No pudimos cerrar tu sesión: sigue abierta en este equipo. Revisa la conexión e inténtalo otra vez.';

/**
 * «Salir», o «Cambiar de usuario» si es una sesión de PIN (la tablet sigue emparejada, ADR-0026 §5).
 *
 * @param kind El tipo de la sesión actual.
 */
export function LogoutButton({ kind }: { kind: Session['kind'] }) {
  const logout = useLogout();
  const pin = kind === 'pin';
  return (
    <div className="grid gap-2">
      <Button
        variant="ghost"
        icon={pin ? 'user' : 'back'}
        isPending={logout.isPending}
        onPress={() => {
          logout.mutate();
        }}
      >
        {pin ? 'Cambiar de usuario' : 'Salir'}
      </Button>
      {logout.isError ? (
        <p role="alert" className="text-sm text-error-text">
          {logoutErrorMessage}
        </p>
      ) : null}
    </div>
  );
}
