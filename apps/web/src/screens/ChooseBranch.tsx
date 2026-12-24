/**
 * Elegir sucursal: para quien trabaja en varias sucursales de la empresa. Cada una es un enlace a `/s/<id>`, así que se
 * puede abrir en otra pestaña o guardar como marcador.
 *
 * @packageDocumentation
 */

import { Button, Icon } from '@umami/ui';
import { Link, useRouteContext } from '@tanstack/react-router';

import { useLogout } from '../logout';
import { CenteredPage } from './common';
import { rolesText } from './roles';

/** La pantalla para elegir sucursal. */
export function ChooseBranch() {
  const { session } = useRouteContext({ from: '/sucursal' });
  const logout = useLogout();

  return (
    <CenteredPage title="¿En qué sucursal?">
      <p className="text-ink-secondary">{session.company?.name}</p>
      {session.branches.length === 0 ? (
        <p>
          Todavía no tienes una sucursal asignada en esta empresa. Pídele al administrador que te
          asigne una.
        </p>
      ) : (
        <ul className="grid gap-2">
          {session.branches.map((branch) => (
            <li key={branch.id}>
              <Link
                to="/s/$branchId"
                params={{ branchId: branch.id }}
                className="flex min-h-touch-staff items-center justify-between gap-3 rounded-md border border-border-subtle bg-surface-raised px-4 py-2 hover:bg-surface-sunken"
              >
                <span className="grid">
                  <span className="font-semibold">{branch.name}</span>
                  <span className="text-sm text-ink-secondary">{rolesText(branch.roles)}</span>
                </span>
                <Icon name="forward" className="text-ink-muted" />
              </Link>
            </li>
          ))}
        </ul>
      )}
      {session.companies.length > 1 ? (
        <Link to="/empresa" className="font-semibold text-accent-text underline">
          Cambiar de empresa
        </Link>
      ) : null}
      <Button
        variant="ghost"
        onPress={() => {
          logout.mutate();
        }}
      >
        Salir
      </Button>
    </CenteredPage>
  );
}
