/**
 * La portada de una sucursal: saluda y muestra, como tarjetas grandes, las áreas que la persona puede abrir aquí.
 *
 * @packageDocumentation
 */

import { cx, focusRingNative, Icon } from '@umami/ui';
import { Link, useRouteContext } from '@tanstack/react-router';

import { areas, areasOf } from '../access';
import { AccountLinks } from './AccountLinks';
import { rolesText } from './roles';

/** La portada de la sucursal. */
export function BranchHome() {
  const { session, branch } = useRouteContext({ from: '/s/$branchId' });
  const mine = areasOf(branch);

  return (
    <div className="grid gap-6 p-4 lg:p-8">
      <div className="grid gap-1">
        <h1 className="text-2xl font-bold">Hola, {session.user.name}</h1>
        <p className="text-ink-secondary">
          {rolesText(branch.roles)} en {branch.name}
        </p>
      </div>
      {/* Una columna en el celular, dos en tablet y tres en computadora. */}
      <ul className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
        {mine.map((area) => (
          <li key={area}>
            <Link
              to={`/s/$branchId/${area}`}
              params={{ branchId: branch.id }}
              className={cx(
                'flex h-full items-start gap-3 rounded-lg border border-border-subtle bg-surface-raised p-4 hover:bg-surface-sunken',
                focusRingNative,
              )}
            >
              <Icon name={areas[area].icon} size={28} className="text-accent-text" />
              <span className="grid gap-1">
                <span className="text-lg font-semibold">{areas[area].label}</span>
                <span className="text-sm text-ink-secondary">{areas[area].description}</span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
      {/* En computadora estos enlaces ya están en la columna de la izquierda (BranchLayout). */}
      <div className="grid justify-items-start lg:hidden">
        <AccountLinks session={session} />
      </div>
    </div>
  );
}
