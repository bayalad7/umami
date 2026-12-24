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
 * | `/tablet` | La tablet de la sucursal: emparejarla, «¿Quién eres?» y el PIN |
 * | `/tablet/cambiar-pin` | Cambiar el PIN (obligatorio si es temporal, `PIN_CHANGE_REQUIRED`) |
 * | `/invitacion#<token>` | Aceptar una invitación por correo (CU-040) |
 * | `/empresa` | Elegir empresa (quien trabaja en varias) |
 * | `/sucursal` | Elegir sucursal (quien trabaja en varias) |
 * | `/s/$branchId` | La portada de la sucursal: sus áreas |
 * | `/s/$branchId/<área>` | Administración, caja, mesas, cocina y reparto |
 * | `/s/$branchId/admin/menu` | El menú de la empresa: secciones y productos (sesión 1.3.5) |
 * | `/s/$branchId/admin/menu/nuevo?seccion=<id>` | Dar de alta un producto en una sección |
 * | `/s/$branchId/admin/menu/$productId` | El editor de un producto |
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
import { ChangePinScreen } from './screens/ChangePinScreen';
import { InvitationScreen } from './screens/InvitationScreen';
import { LoginScreen } from './screens/LoginScreen';
import { TabletScreen } from './screens/TabletScreen';
import { deviceQuery } from './device';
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
 * Si este navegador es un dispositivo emparejado de la sucursal (la respuesta guardada dura 5 minutos). Solo se pregunta
 * cuando no hay sesión, para decidir entre «¿Quién eres?» y la entrada con correo.
 */
async function isPaired(context: RouterContext): Promise<boolean> {
  return (await context.queryClient.query(deviceQuery(context.api))) !== null;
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
      // En una tablet emparejada, a «¿Quién eres?»; en otro equipo, a la entrada, y después de entrar regresa a donde
      // iba (`location.href` es la ruta con su búsqueda, sin el dominio).
      if (await isPaired(context)) {
        throw redirect({ to: '/tablet' });
      }
      throw redirect({ to: '/entrar', search: { redirect: location.href } });
    case 'pin-change':
      throw redirect({ to: '/tablet/cambiar-pin' });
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
    const session = await currentSession(context);
    const target = landing(session, session === null && (await isPaired(context)));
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

/**
 * `/entrar`: la entrada con correo y contraseña. Con sesión, se va a la raíz. También se puede usar en una tablet
 * emparejada (el administrador entra con su contraseña desde ahí).
 */
export const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: 'entrar',
  // `validateSearch` convierte la búsqueda de la dirección (texto) en datos con tipo; lo que no sirve se descarta.
  validateSearch: (search: Record<string, unknown>): LoginSearch =>
    typeof search.redirect === 'string' ? { redirect: search.redirect } : {},
  beforeLoad: async ({ context }) => {
    if ((await currentSession(context)) !== null) {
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
    // Sin sesión o con PIN temporal, la raíz decide a dónde va (entrada, tablet o cambiar el PIN).
    if (session === null || session.must_change_pin) {
      throw redirect({ to: '/' });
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
      throw redirect({ to: '/' });
    }
    if (session.company === null) {
      throw redirect({ to: '/empresa' });
    }
    return { session };
  },
  component: ChooseBranch,
});

/**
 * `/tablet`: la tablet de la sucursal. Sin guarda: la pantalla pregunta si este navegador está emparejado y muestra el
 * código para emparejarlo o «¿Quién eres?» con el PIN. Con una sesión abierta también se entra (cambiar de usuario).
 */
const tabletRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: 'tablet',
  component: TabletScreen,
});

/** `/tablet/cambiar-pin`: cambiar el PIN. Pide una sesión de PIN (en una sesión con contraseña no hay PIN que cambiar). */
const changePinRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: 'tablet/cambiar-pin',
  beforeLoad: async ({ context }) => {
    const session = await currentSession(context);
    if (session?.kind !== 'pin') {
      throw redirect({ to: '/' });
    }
    return { session };
  },
  component: ChangePinScreen,
});

/**
 * `/invitacion#<token>`: aceptar una invitación (CU-040). Sin guarda: se abre con o sin sesión. El token va después de
 * `#` (el navegador no lo manda al servidor web ni en `Referer`, ADR-0026 §4) y lo lee la pantalla.
 */
const invitationRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: 'invitacion',
  component: InvitationScreen,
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
function areaRoute(area: Exclude<AreaId, 'admin'>) {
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

/**
 * `/s/$branchId/admin`: la administración. Desde la 1.3.5 tiene pantallas propias, así que su ruta solo revisa el rol
 * y pinta la hija que toque (sin `component`, el router pinta un `<Outlet />`).
 */
const adminRoute = createRoute({
  getParentRoute: () => branchRoute,
  path: 'admin',
  beforeLoad: ({ context, location, params }) =>
    guardBranch(context, location, params.branchId, 'admin'),
  errorComponent: AreaError,
});

/** `/s/$branchId/admin/`: la portada de la administración. */
const adminIndexRoute = createRoute({
  getParentRoute: () => adminRoute,
  path: '/',
  component: lazyRouteComponent(areaModules.admin),
});

/** Lo que acepta el menú en la búsqueda: si se ven también las secciones y los productos archivados. */
export interface MenuSearch {
  readonly archivados?: boolean;
}

/**
 * `/s/$branchId/admin/menu`: las secciones y los productos del menú de la empresa.
 *
 * Concepto — `lazyRouteComponent(import, 'Nombre')`: el segundo argumento dice qué exportación del archivo es la
 * pantalla, cuando no es la `default`.
 */
const menuRoute = createRoute({
  getParentRoute: () => adminRoute,
  path: 'menu',
  validateSearch: (search: Record<string, unknown>): MenuSearch =>
    search.archivados === true ? { archivados: true } : {},
  component: lazyRouteComponent(() => import('./areas/admin/MenuScreen'), 'MenuScreen'),
});

/** Lo que acepta «producto nuevo» en la búsqueda: en qué sección se crea. */
export interface NewProductSearch {
  readonly seccion?: string;
}

/** `/s/$branchId/admin/menu/nuevo`: dar de alta un producto. */
const newProductRoute = createRoute({
  getParentRoute: () => adminRoute,
  path: 'menu/nuevo',
  validateSearch: (search: Record<string, unknown>): NewProductSearch =>
    typeof search.seccion === 'string' ? { seccion: search.seccion } : {},
  component: lazyRouteComponent(() => import('./areas/admin/ProductEditor'), 'NewProductScreen'),
});

/** Lo que acepta el editor en la búsqueda: si el producto se acaba de crear (para decirlo). */
export interface ProductSearch {
  readonly creado?: boolean;
}

/** `/s/$branchId/admin/menu/$productId`: editar un producto. «nuevo» gana sobre `$productId` (es una ruta fija). */
const productRoute = createRoute({
  getParentRoute: () => adminRoute,
  path: 'menu/$productId',
  validateSearch: (search: Record<string, unknown>): ProductSearch =>
    search.creado === true ? { creado: true } : {},
  component: lazyRouteComponent(() => import('./areas/admin/ProductEditor'), 'EditProductScreen'),
});

/** `/s/$branchId/admin/menu/historial`: las versiones guardadas del menú, con «Restaurar». Fija, gana sobre `$productId`. */
const historyRoute = createRoute({
  getParentRoute: () => adminRoute,
  path: 'menu/historial',
  component: lazyRouteComponent(() => import('./areas/admin/HistoryScreen'), 'HistoryScreen'),
});

/** `/s/$branchId/admin/estaciones`: las estaciones de la sucursal (basta con ser administrador de ella). */
const stationsRoute = createRoute({
  getParentRoute: () => adminRoute,
  path: 'estaciones',
  component: lazyRouteComponent(() => import('./areas/admin/StationsScreen'), 'StationsScreen'),
});

/** El árbol completo de rutas. */
const routeTree = rootRoute.addChildren([
  indexRoute,
  loginRoute,
  tabletRoute,
  changePinRoute,
  invitationRoute,
  companyRoute,
  branchChoiceRoute,
  branchRoute.addChildren([
    branchIndexRoute,
    adminRoute.addChildren([
      adminIndexRoute,
      menuRoute,
      newProductRoute,
      productRoute,
      historyRoute,
      stationsRoute,
    ]),
    // Concepto — filtro que estrecha el tipo: `(a): a is …` le dice a TypeScript que lo que queda ya no es 'admin'.
    ...areaIds.filter((a): a is Exclude<AreaId, 'admin'> => a !== 'admin').map(areaRoute),
  ]),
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
