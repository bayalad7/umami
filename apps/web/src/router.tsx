/**
 * Las rutas de apps/web y sus guardas (TanStack Router, ADR-0007).
 *
 * Cómo funciona:
 * - Las rutas se escriben en código (`createRoute`), no se descubren por archivos: así no hace falta el complemento de
 *   Vite del router y todo el árbol se lee en un solo lugar.
 * - Cada ruta protegida revisa la sesión en `beforeLoad`, que corre **antes** de pintar y antes de descargar el código
 *   del área. Si no puede entrar, lanza una redirección (`redirect`), un «no encontrado» (`notFound`) o un
 *   {@link AccessDeniedError}, y el router muestra la pantalla que toca.
 * - La sucursal va en la dirección (`/s/<branchId>/caja`): un enlace o un marcador abre la misma sucursal, y dos
 *   pestañas pueden estar en sucursales distintas.
 * - Cada área se carga bajo demanda (`lazyRouteComponent`): un mesero no descarga la administración.
 *
 * El mapa:
 *
 * | Ruta | Qué es |
 * |---|---|
 * | `/` | Lleva a donde toca según la sesión ({@link landing}) |
 * | `/entrar` | Entrar con correo y contraseña |
 * | `/empresa` | Elegir empresa (quien trabaja en varias) |
 * | `/sucursal` | Elegir sucursal (quien trabaja en varias) |
 * | `/s/$branchId` | La portada de la sucursal: sus áreas |
 * | `/s/$branchId/<área>` | Administración, caja, mesas, cocina y reparto |
 *
 * @packageDocumentation
 */

import type { UmamiClient } from '@umami/api-client';
import { QueryClientProvider, type QueryClient } from '@tanstack/react-query';
import {
  createRootRouteWithContext,
  createRoute,
  createRouter,
  lazyRouteComponent,
  notFound,
  redirect,
  RouterProvider,
  type ParsedLocation,
  type RouterHistory,
} from '@tanstack/react-router';
import type { JSX } from 'react';

import {
  areaIds,
  canEnter,
  landing,
  type AreaId,
  type Session,
  type SessionBranch,
} from './access';
import {
  AccessDeniedError,
  AreaError,
  ErrorScreen,
  NotFoundScreen,
  PendingScreen,
  RootLayout,
} from './screens/common';
import { BranchHome } from './screens/BranchHome';
import { BranchLayout } from './screens/BranchLayout';
import { ChooseBranch } from './screens/ChooseBranch';
import { ChooseCompany } from './screens/ChooseCompany';
import { LoginScreen } from './screens/LoginScreen';
import { sessionQuery } from './session';

/**
 * Lo que toda ruta recibe en su `context`: el cliente de la API y la caché de Query. Se pasan al crear el router (y no
 * se importan de un módulo) para que las pruebas usen un cliente con un `fetch` falso.
 */
export interface RouterContext {
  readonly api: UmamiClient;
  readonly queryClient: QueryClient;
}

/**
 * La sesión para una guarda: la de la caché si tiene menos de 30 s (`staleTime` de {@link sessionQuery}); si no, la
 * pide a la API y espera la respuesta. Así una guarda nunca decide con roles de hace más de 30 s.
 *
 * Concepto — `queryClient.query`: lee de la caché o pide, según qué tan vieja sea la respuesta guardada; es la forma de
 * usar Query fuera de un componente (aquí, en una guarda del router).
 */
function currentSession(context: RouterContext): Promise<Session | null> {
  return context.queryClient.query(sessionQuery(context.api));
}

/**
 * La guarda de las rutas de una sucursal: deja pasar y entrega la sesión y la sucursal, o lanza lo que corresponde.
 *
 * Concepto — `throw redirect(…)`: en TanStack Router, `beforeLoad` «lanza» una redirección o un «no encontrado» como si
 * fuera un error; el router lo atrapa y navega o pinta la pantalla de ese caso. Así la ruta no llega a cargarse.
 */
async function guardBranch(
  context: RouterContext,
  location: ParsedLocation,
  branchId: string,
  area?: AreaId,
): Promise<{ session: Session; branch: SessionBranch }> {
  const result = canEnter(await currentSession(context), branchId, area);
  if (result.ok) {
    return { session: result.session, branch: result.branch };
  }
  switch (result.reason) {
    case 'no-session':
      // Después de entrar, regresa a donde iba (`location.href` es la ruta con su búsqueda, sin el dominio).
      throw redirect({ to: '/entrar', search: { redirect: location.href } });
    case 'pin-change':
      // El cambio del PIN temporal es de la tablet (tramo C2): mientras, a la entrada.
      throw redirect({ to: '/entrar' });
    case 'no-company':
      throw redirect({ to: '/empresa' });
    case 'no-branch':
      throw notFound();
    case 'no-role':
      throw new AccessDeniedError();
  }
}

/** La raíz: el contexto, el marco común y las pantallas de error y de «no encontrado». */
const rootRoute = createRootRouteWithContext<RouterContext>()({
  component: RootLayout,
  notFoundComponent: NotFoundScreen,
  errorComponent: ErrorScreen,
});

/** `/`: no pinta nada, solo redirige según la sesión. */
const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  beforeLoad: async ({ context }) => {
    const target = landing(await currentSession(context));
    if (target.to === '/s/$branchId') {
      throw redirect({ to: target.to, params: { branchId: target.branchId } });
    }
    throw redirect({ to: target.to });
  },
});

/** Lo que acepta `/entrar` en la búsqueda: a dónde regresar después de entrar. */
export interface LoginSearch {
  readonly redirect?: string;
}

/** `/entrar`: la entrada con correo y contraseña. Con sesión, se va a la raíz. */
export const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: 'entrar',
  // `validateSearch` convierte la búsqueda de la dirección (texto) en datos con tipo; lo que no sirve se descarta.
  validateSearch: (search: Record<string, unknown>): LoginSearch =>
    typeof search.redirect === 'string' ? { redirect: search.redirect } : {},
  beforeLoad: async ({ context }) => {
    const session = await currentSession(context);
    if (session !== null && landing(session).to !== '/entrar') {
      throw redirect({ to: '/' });
    }
  },
  component: LoginScreen,
});

/** `/empresa`: elegir empresa. Pide sesión; quien ya eligió también entra aquí para cambiar. */
const companyRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: 'empresa',
  beforeLoad: async ({ context }) => {
    const session = await currentSession(context);
    if (session === null || session.must_change_pin) {
      throw redirect({ to: '/entrar' });
    }
    return { session };
  },
  component: ChooseCompany,
});

/** `/sucursal`: elegir sucursal. Pide sesión con empresa. */
const branchChoiceRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: 'sucursal',
  beforeLoad: async ({ context }) => {
    const session = await currentSession(context);
    if (session === null || session.must_change_pin) {
      throw redirect({ to: '/entrar' });
    }
    if (session.company === null) {
      throw redirect({ to: '/empresa' });
    }
    return { session };
  },
  component: ChooseBranch,
});

/** `/s/$branchId`: el marco de una sucursal (encabezado y navegación por áreas). Pide trabajar en ella. */
const branchRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: 's/$branchId',
  // Lo que regresa `beforeLoad` se suma al `context` de esta ruta y de sus hijas.
  beforeLoad: ({ context, location, params }) => guardBranch(context, location, params.branchId),
  component: BranchLayout,
});

/** `/s/$branchId/`: la portada de la sucursal, con las áreas que la persona puede abrir. */
const branchIndexRoute = createRoute({
  getParentRoute: () => branchRoute,
  path: '/',
  component: BranchHome,
});

/**
 * Cómo se carga el código de cada área. `import()` con una ruta fija le dice a Vite que haga un archivo aparte para
 * cada una: el navegador lo descarga la primera vez que alguien entra al área.
 */
const areaModules = {
  admin: () => import('./areas/admin'),
  caja: () => import('./areas/caja'),
  mesas: () => import('./areas/mesas'),
  cocina: () => import('./areas/cocina'),
  reparto: () => import('./areas/reparto'),
} satisfies Record<AreaId, () => Promise<{ default: () => JSX.Element }>>;

/** Una ruta por área: revisa el rol antes de descargar su código. */
function areaRoute(area: AreaId) {
  return createRoute({
    getParentRoute: () => branchRoute,
    path: area,
    beforeLoad: ({ context, location, params }) =>
      guardBranch(context, location, params.branchId, area),
    component: lazyRouteComponent(areaModules[area]),
    // Un 403 (o cualquier error del área) se pinta dentro del marco de la sucursal, con su navegación.
    errorComponent: AreaError,
  });
}

/** El árbol completo de rutas. */
const routeTree = rootRoute.addChildren([
  indexRoute,
  loginRoute,
  companyRoute,
  branchChoiceRoute,
  branchRoute.addChildren([branchIndexRoute, ...areaIds.map(areaRoute)]),
]);

/** Cómo se crea el router: el contexto y, en las pruebas, un historial en memoria. */
export interface AppRouterOptions extends RouterContext {
  /** El historial; por omisión, el del navegador. Las pruebas pasan `createMemoryHistory`. */
  readonly history?: RouterHistory;
}

/**
 * Crea el router de apps/web.
 *
 * - `defaultPendingComponent`: lo que se ve mientras una guarda espera a la API o se descarga un área.
 * - `defaultPreload: 'intent'`: al pasar el ratón o el dedo sobre un enlace, empieza a cargar su ruta.
 */
export function createAppRouter({ history, ...context }: AppRouterOptions) {
  return createRouter({
    routeTree,
    context,
    ...(history === undefined ? {} : { history }),
    defaultPendingComponent: PendingScreen,
    defaultPreload: 'intent',
  });
}

/** El tipo del router de la app. */
export type AppRouter = ReturnType<typeof createAppRouter>;

/**
 * Registra el router en TanStack Router para que `Link`, `useNavigate` y `useRouteContext` conozcan las rutas de esta
 * app y revisen sus parámetros al compilar (un enlace a una ruta que no existe es un error de TypeScript).
 *
 * Concepto — `declare module`: agrega un campo a una interfaz de otra librería («aumentar el módulo»). La librería
 * deja `Register` vacía a propósito para esto.
 */
declare module '@tanstack/react-router' {
  interface Register {
    router: AppRouter;
  }
}

/** La app completa: la caché de Query y el router. La usan `main.tsx` y las pruebas. */
export function App({ router, queryClient }: { router: AppRouter; queryClient: QueryClient }) {
  return (
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  );
}
