/**
 * El marco de una sucursal: quién está dentro, en qué sucursal, la navegación por áreas y la salida.
 *
 * Cómo se adapta (solo con clases de Tailwind sobre los tokens, sin medidas a mano):
 * - **Celular y tablet vertical:** arriba, el encabezado con la sucursal y «Salir»; debajo, las áreas en una fila que
 *   se desliza de lado si no caben.
 * - **Tablet horizontal y computadora (`lg:`):** una columna a la izquierda con el encabezado, las áreas una debajo de
 *   otra y, al final, la persona, «Cambiar sucursal» y «Salir».
 *
 * La navegación solo muestra las áreas que la persona puede abrir en esta sucursal ({@link areasOf}); las demás ni
 * aparecen. Cada enlace mide al menos 48 px de alto (`min-h-touch-staff`, ADR-0010).
 *
 * @packageDocumentation
 */

import { Button, cx, focusRingNative, Icon, Logo } from '@umami/ui';
import { Link, Outlet, useRouteContext } from '@tanstack/react-router';

import { areas, areasOf } from '../access';
import { useLogout } from '../logout';
import { rolesText } from './roles';

/**
 * Las clases de un enlace de la navegación. El router pone `data-status="active"` en el enlace de la pantalla actual
 * (y `aria-current="page"` para el lector de pantalla); la variante `data-[status=active]:` lo resalta sin JavaScript.
 */
const navLink = cx(
  'flex min-h-touch-staff shrink-0 items-center gap-2 rounded-md px-3 font-medium text-ink-secondary',
  'hover:bg-surface-sunken data-[status=active]:bg-accent-subtle data-[status=active]:text-accent-text',
  focusRingNative,
);

/** El marco de la sucursal, con la pantalla del área dentro (`<Outlet />`). */
export function BranchLayout() {
  // `session` y `branch` los dejó la guarda de `/s/$branchId` en el contexto: aquí ya se sabe que trabaja aquí.
  const { session, branch } = useRouteContext({ from: '/s/$branchId' });
  const logout = useLogout();
  const severalBranches = session.branches.length > 1;
  // En una tablet (sesión de PIN), salir es «Cambiar de usuario»: la tablet sigue emparejada (ADR-0026 §5).
  const pin = session.kind === 'pin';

  const exit = (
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
  );

  return (
    <div className="flex min-h-dvh flex-col bg-surface-canvas lg:flex-row">
      <aside className="border-b border-border-subtle bg-surface-raised lg:flex lg:w-64 lg:flex-col lg:border-r lg:border-b-0">
        <header className="flex items-center gap-3 p-3">
          <Logo size={32} title={null} />
          <div className="grid min-w-0 flex-1">
            {/* truncate: un nombre largo se corta con «…» en lugar de romper el encabezado. */}
            <span className="truncate font-bold">{branch.name}</span>
            <span className="truncate text-sm text-ink-secondary">{session.company?.name}</span>
          </div>
          <div className="lg:hidden">{exit}</div>
        </header>

        <nav aria-label="Áreas de la sucursal">
          <ul className="flex gap-1 overflow-x-auto px-3 pb-3 lg:flex-col lg:overflow-visible">
            <li>
              {/* `activeOptions.exact`: «Inicio» solo se marca en la portada, no en cada área. */}
              <Link
                to="/s/$branchId"
                params={{ branchId: branch.id }}
                activeOptions={{ exact: true }}
                className={navLink}
              >
                <Icon name="menu" />
                Inicio
              </Link>
            </li>
            {areasOf(branch).map((area) => (
              <li key={area}>
                <Link
                  to={`/s/$branchId/${area}`}
                  params={{ branchId: branch.id }}
                  className={navLink}
                >
                  <Icon name={areas[area].icon} />
                  {areas[area].label}
                </Link>
              </li>
            ))}
          </ul>
        </nav>

        <div className="hidden gap-2 border-t border-border-subtle p-3 lg:mt-auto lg:grid">
          <div className="grid">
            <span className="font-semibold">{session.user.name}</span>
            <span className="text-sm text-ink-secondary">{rolesText(branch.roles)}</span>
          </div>
          {severalBranches ? (
            <Link to="/sucursal" className={cx(navLink, 'px-0')}>
              Cambiar sucursal
            </Link>
          ) : null}
          {pin ? (
            <Link to="/tablet/cambiar-pin" className={cx(navLink, 'px-0')}>
              Cambiar mi PIN
            </Link>
          ) : null}
          {exit}
        </div>
      </aside>

      <main className="min-w-0 flex-1">
        <Outlet />
      </main>
    </div>
  );
}
