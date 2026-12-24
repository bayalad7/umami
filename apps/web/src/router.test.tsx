// Pruebas del router de apps/web con la app completa: las guardas deciden qué se pinta según la sesión que responde la
// API falsa. Es el criterio de la sesión 1.3.4: «se entra con un administrador y las rutas respetan los roles».

import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import type { Session } from './access';
import { ids, problem, sessionWith } from './test/fake-api';
import { renderApp } from './test/render-app';

/** Un manejador de la API falsa que responde siempre la misma sesión (o 401 si es `null`). */
function withSession(session: Session | null) {
  return (route: string) =>
    route === 'GET /v1/auth/session'
      ? session === null
        ? { status: 401, body: problem(401, 'UNAUTHENTICATED') }
        : { status: 200, body: session }
      : undefined;
}

describe('las guardas del router', () => {
  it('sin sesión, un área lleva a la entrada y recuerda a dónde iba', async () => {
    const { router } = renderApp(`/s/${ids.centro}/caja`, withSession(null));
    expect(await screen.findByRole('heading', { name: 'Entrar' })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/entrar');
    expect(router.state.location.search).toEqual({ redirect: `/s/${ids.centro}/caja` });
  });

  it('un administrador entra a la administración', async () => {
    renderApp(`/s/${ids.centro}/admin`, withSession(sessionWith(['ADM'])));
    // El área se carga bajo demanda: `findBy` espera a que llegue su código.
    expect(await screen.findByRole('heading', { name: 'Administración' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Menú/ })).toHaveAttribute(
      'href',
      `/s/${ids.centro}/admin/menu`,
    );
  });

  it('un mesero no entra a la administración: ve «sin acceso» dentro de su sucursal', async () => {
    // El «sin acceso» viaja como un error que atrapa el router; React y el router lo anuncian en la consola. Aquí es lo
    // esperado, así que se calla solo en esta prueba (`mockRestore` devuelve la consola como estaba).
    const quiet = [
      vi.spyOn(console, 'error').mockImplementation(() => undefined),
      vi.spyOn(console, 'warn').mockImplementation(() => undefined),
    ];
    renderApp(`/s/${ids.centro}/admin`, withSession(sessionWith(['MES'])));
    expect(
      await screen.findByRole('heading', { name: 'No tienes acceso a esta área' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /Secciones, productos/ })).not.toBeInTheDocument();
    // Sigue en el marco de la sucursal, con su navegación.
    expect(screen.getByRole('navigation', { name: 'Áreas de la sucursal' })).toBeInTheDocument();
    quiet.forEach((spy) => {
      spy.mockRestore();
    });
  });

  it('la navegación solo muestra las áreas de sus roles', async () => {
    renderApp(`/s/${ids.centro}`, withSession(sessionWith(['CAJ'])));
    const nav = await screen.findByRole('navigation', { name: 'Áreas de la sucursal' });
    expect(within(nav).getByRole('link', { name: 'Caja' })).toBeInTheDocument();
    expect(within(nav).queryByRole('link', { name: 'Administración' })).not.toBeInTheDocument();
    expect(within(nav).queryByRole('link', { name: 'Mesas' })).not.toBeInTheDocument();
  });

  it('una sucursal donde no trabaja es «no encontrada»', async () => {
    renderApp(`/s/${ids.playa}`, withSession(sessionWith(['ADM'])));
    expect(
      await screen.findByRole('heading', { name: 'No encontramos esta página' }),
    ).toBeInTheDocument();
  });

  it('con una sola sucursal, la raíz lleva directo a ella', async () => {
    const { router } = renderApp('/', withSession(sessionWith(['ADM'])));
    expect(await screen.findByRole('heading', { name: 'Hola, Ana Ficticia' })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe(`/s/${ids.centro}`);
  });

  it('con sesión, la entrada lleva a la raíz', async () => {
    const { router } = renderApp('/entrar', withSession(sessionWith(['CAJ'])));
    await waitFor(() => {
      expect(router.state.location.pathname).toBe(`/s/${ids.centro}`);
    });
  });

  it('quien trabaja en dos empresas elige una y llega a su sucursal', async () => {
    const twoCompanies = sessionWith([], {
      company: null,
      branches: [],
      companies: [
        { id: ids.company, name: 'Mariscos de ejemplo' },
        { id: ids.otherCompany, name: 'Tacos de ejemplo' },
      ],
    });
    const chosen = sessionWith(['CAJ'], { companies: twoCompanies.companies });
    let current: Session = twoCompanies;
    const { calls, router } = renderApp('/', (route, body) => {
      if (route === 'GET /v1/auth/session') return { status: 200, body: current };
      if (route === 'PUT /v1/auth/session/company') {
        current = chosen;
        return {
          status: 200,
          body: {
            ...chosen,
            company: {
              id: (body as { company_id: string }).company_id,
              name: 'Mariscos de ejemplo',
            },
          },
        };
      }
      return undefined;
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Mariscos de ejemplo' }));
    await screen.findByRole('heading', { name: 'Hola, Ana Ficticia' });
    expect(router.state.location.pathname).toBe(`/s/${ids.centro}`);
    expect(calls).toContainEqual({
      method: 'PUT',
      path: '/v1/auth/session/company',
      body: { company_id: ids.company },
    });
  });

  it('salir cierra la sesión en la API y vuelve a la entrada', async () => {
    let session: Session | null = sessionWith(['ADM']);
    const { calls, router } = renderApp(`/s/${ids.centro}`, (route) => {
      if (route === 'GET /v1/auth/session') {
        return session === null
          ? { status: 401, body: problem(401, 'UNAUTHENTICATED') }
          : { status: 200, body: session };
      }
      if (route === 'POST /v1/auth/logout') {
        session = null;
        return { status: 204 };
      }
      return undefined;
    });
    await screen.findByRole('heading', { name: 'Hola, Ana Ficticia' });
    // El botón «Salir» aparece dos veces (encabezado del celular y columna de la computadora); jsdom no aplica CSS y
    // los ve los dos: basta con el primero.
    const [exit] = screen.getAllByRole('button', { name: 'Salir' });
    if (exit === undefined) throw new Error('falta el botón «Salir»');
    await userEvent.click(exit);
    expect(await screen.findByRole('heading', { name: 'Entrar' })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/entrar');
    expect(calls.some((call) => call.method === 'POST' && call.path === '/v1/auth/logout')).toBe(
      true,
    );
  });

  it('si la API no pudo cerrar la sesión, no finge que salió: se queda y lo dice', async () => {
    // La cookie es HttpOnly: si la petición falla, la sesión sigue abierta y la siguiente persona entraría con ella.
    const { router } = renderApp(`/s/${ids.centro}`, (route) => {
      if (route === 'GET /v1/auth/session') return { status: 200, body: sessionWith(['ADM']) };
      if (route === 'POST /v1/auth/logout') {
        return { status: 500, body: problem(500, 'INTERNAL_ERROR') };
      }
      return undefined;
    });
    await screen.findByRole('heading', { name: 'Hola, Ana Ficticia' });
    const [exit] = screen.getAllByRole('button', { name: 'Salir' });
    if (exit === undefined) throw new Error('falta el botón «Salir»');
    await userEvent.click(exit);
    expect(await screen.findByRole('alert')).toHaveTextContent('sigue abierta en este equipo');
    expect(router.state.location.pathname).toBe(`/s/${ids.centro}`);
  });

  it('desde una sucursal ajena, «Ir al inicio» lleva a la suya', async () => {
    const { router } = renderApp(`/s/${ids.playa}/admin`, withSession(sessionWith(['ADM'])));
    await userEvent.click(await screen.findByRole('link', { name: 'Ir al inicio' }));
    await waitFor(() => {
      expect(router.state.location.pathname).toBe(`/s/${ids.centro}`);
    });
  });

  it('la portada ofrece cambiar de sucursal a quien trabaja en varias (en el celular no hay columna)', async () => {
    const several = sessionWith(['MES'], {
      branches: [
        { id: ids.centro, name: 'Centro', roles: ['MES'], can_take_orders: true },
        { id: ids.playa, name: 'Playa', roles: ['MES'], can_take_orders: true },
      ],
    });
    const { router } = renderApp(`/s/${ids.centro}`, withSession(several));
    await screen.findByRole('heading', { name: 'Hola, Ana Ficticia' });
    // `main` es la parte de la portada, sin la columna de la izquierda.
    const home = within(screen.getByRole('main'));
    expect(home.queryByRole('link', { name: 'Cambiar mi PIN' })).not.toBeInTheDocument();
    await userEvent.click(home.getByRole('link', { name: 'Cambiar sucursal' }));
    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/sucursal');
    });
  });
});
