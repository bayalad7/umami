/**
 * Las rutas de apps/pedidos (TanStack Router, ADR-0007).
 *
 * Cómo funciona: como en apps/web, las rutas se escriben en código (`createRoute`). La página de una sucursal pide sus
 * datos en el `loader`, que corre **antes** de pintar: si la dirección no existe, el router muestra «No encontramos esta
 * página» sin pintar una página vacía primero.
 *
 * El mapa:
 *
 * | Ruta | Qué es |
 * |---|---|
 * | `/` | Sin restaurante: explica que hay que abrir el enlace que compartió el restaurante |
 * | `/$slug` | La página de pedidos de una sucursal por su dirección pública (`/la-ola-centro`, ADR-0029) |
 * | `/$slug?producto=<id>` | La misma página con la hoja de un platillo abierta encima (CU-042, ADR-0029 §7) |
 *
 * @packageDocumentation
 */

import type { UmamiClient } from '@umami/api-client';
import { QueryClientProvider, useSuspenseQuery, type QueryClient } from '@tanstack/react-query';
import {
  createRootRouteWithContext,
  createRoute,
  createRouter,
  notFound,
  Outlet,
  RouterProvider,
  useRouter,
  useRouterState,
  type RouterHistory,
} from '@tanstack/react-router';
import { Button } from '@umami/ui';
import { useState } from 'react';

import { OrderProvider, useOrder } from './order/order';
import { StorefrontError, storefrontKey, storefrontQuery, type Storefront } from './storefront/api';
import { readEmbeddedStorefront } from './storefront/embedded';
import { ProductSheet } from './storefront/ProductSheet';
import { POWERED_BY, StorefrontPage } from './storefront/StorefrontPage';

/** Lo que el router le pasa a cada ruta: el cliente de la API y la caché de Query. */
export interface RouterContext {
  readonly api: UmamiClient;
  readonly queryClient: QueryClient;
}

/**
 * La raíz: solo pinta la ruta que toque. `createRootRouteWithContext<RouterContext>()` le dice a TypeScript qué trae el
 * contexto (los dobles paréntesis: el primero fija el tipo y el segundo crea la ruta).
 */
const rootRoute = createRootRouteWithContext<RouterContext>()({
  component: Outlet,
  notFoundComponent: NotFoundScreen,
});

/** `/`: sin dirección no hay restaurante que mostrar. */
const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: HomeScreen,
});

/** `/$slug`: la página de una sucursal. `$slug` es la parte variable de la dirección. */
const storefrontRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '$slug',
  // Concepto — `validateSearch`: revisa lo que viene después de `?` en la dirección y dice qué forma tiene. Aquí solo
  // importa `producto` (el id del platillo abierto); cualquier otra cosa se ignora. Con esto, `useSearch()` y los
  // `Link` saben que existe `producto` y que es un texto.
  validateSearch: (search: Record<string, unknown>): { producto?: string } =>
    typeof search.producto === 'string' ? { producto: search.producto } : {},
  loader: async ({ context, params }) => {
    const { api, queryClient } = context;
    // Si la API escribió los datos de esta misma dirección en el HTML (producción, ADR-0029 §4), se guardan en la caché
    // y no se espera otra petición. Solo si la caché no tiene ya esa página (al volver a ella, manda lo que ya hay).
    const embedded = readEmbeddedStorefront(document, params.slug);
    if (
      embedded !== undefined &&
      queryClient.getQueryData(storefrontKey(params.slug)) === undefined
    ) {
      queryClient.setQueryData(storefrontKey(params.slug), embedded);
    }
    try {
      // Concepto — `queryClient.query`: usa la caché si la página guardada sigue fresca (un minuto); si no, la pide y
      // espera.
      await queryClient.query(storefrontQuery(api, params.slug));
    } catch (error) {
      // Una dirección que no existe es «no encontrado», no un error: lo pinta `NotFoundScreen`.
      if (error instanceof StorefrontError && error.status === 404) {
        throw notFound();
      }
      throw error;
    }
  },
  component: StorefrontRouteComponent,
  errorComponent: LoadErrorScreen,
  notFoundComponent: NotFoundScreen,
});

/**
 * Pinta la página con lo que dejó el `loader` en la caché y, si la dirección trae `?producto=<id>`, la hoja de ese
 * platillo encima.
 *
 * Cómo se cierra la hoja: si se abrió desde una tarjeta del menú, se regresa en el historial (igual que el botón
 * «atrás» del celular, que también la cierra); si alguien llegó con el enlace del platillo, se quita `?producto` sin
 * salir de la página (regresar lo sacaría del restaurante). Ninguno de los dos mueve la página: el cliente sigue donde
 * iba en el menú.
 */
function StorefrontRouteComponent() {
  const { slug } = storefrontRoute.useParams();
  const { producto } = storefrontRoute.useSearch();
  const { api } = storefrontRoute.useRouteContext();
  const navigate = storefrontRoute.useNavigate();
  const router = useRouter();
  const order = useOrder();
  // `useRouterState` lee el estado del router; `select` toma solo lo que importa, para no volver a pintar por lo demás.
  const openedFromMenu = useRouterState({
    select: (state) => state.location.state.openedFromMenu === true,
  });
  // `useSuspenseQuery`: los datos ya están (el `loader` esperó), así que nunca se ve un «cargando». Si la página se
  // vuelve vieja (un minuto), Query la vuelve a pedir en segundo plano y la pinta al llegar.
  const { data } = useSuspenseQuery(storefrontQuery(api, slug));

  const closeSheet = () => {
    if (openedFromMenu) router.history.back();
    else void navigate({ search: {}, replace: true, resetScroll: false });
  };
  // Un id que no está en el menú (un enlace viejo) o un platillo agotado no abren nada: se ve el menú.
  const product = producto === undefined ? undefined : findProduct(data, producto);
  // Pero si el platillo se agota con la hoja ya abierta (la página se actualiza sola cada minuto), la hoja se queda:
  // desaparecer sin decir nada confundiría al cliente. Al tocar «Agregar al pedido» dice «Se agotó por hoy».
  // Concepto — ajustar el estado mientras se pinta: React permite llamar a `setOpenId` aquí si es con una condición que
  // deja de cumplirse en la siguiente pintada (si no, se repetiría sin fin). Es la forma que recomienda React para
  // «recordar algo de la pintada anterior» sin un efecto.
  const [openId, setOpenId] = useState<string | undefined>(undefined);
  const canOpen = product !== undefined && !product.sold_out;
  const nextOpenId = canOpen ? product.id : producto === undefined ? undefined : openId;
  if (nextOpenId !== openId) setOpenId(nextOpenId);
  const showSheet = product !== undefined && (canOpen || openId === product.id);
  return (
    <>
      <StorefrontPage page={data} sheetOpen={showSheet} />
      {showSheet && (
        // `key`: otro platillo empieza con su hoja de cero (sin lo elegido en el anterior).
        <ProductSheet
          key={product.id}
          page={data}
          product={product}
          onClose={closeSheet}
          onAdd={(line) => {
            order.add(data.slug, line);
            closeSheet();
          }}
        />
      )}
    </>
  );
}

/** Busca un platillo del menú de la página por su id. */
function findProduct(page: Storefront, productId: string) {
  for (const category of page.menu.categories) {
    const product = category.products.find((p) => p.id === productId);
    if (product !== undefined) return product;
  }
  return undefined;
}

/** El árbol de rutas. */
const routeTree = rootRoute.addChildren([homeRoute, storefrontRoute]);

/** Crea el router. `history` permite a las pruebas usar un historial en memoria. */
export function createAppRouter({
  api,
  queryClient,
  history,
}: RouterContext & { history?: RouterHistory }) {
  return createRouter({
    routeTree,
    context: { api, queryClient },
    history,
    // Al pasar de una página a otra, el router no pide otra vez lo que Query ya tiene fresco.
    defaultPreloadStaleTime: 0,
    scrollRestoration: true,
  });
}

/** El tipo del router de esta app (para el registro de abajo). */
type AppRouter = ReturnType<typeof createAppRouter>;

// Concepto — «declaration merging»: se agrega el tipo del router a TanStack Router para que `Link` y `useParams`
// conozcan las rutas de esta app y revisen sus parámetros al compilar.
declare module '@tanstack/react-router' {
  interface Register {
    router: AppRouter;
  }
  // Lo que la app guarda en cada paso del historial, además de la dirección: si la hoja del platillo se abrió desde una
  // tarjeta del menú (para cerrarla regresando en el historial).
  interface HistoryState {
    openedFromMenu?: boolean;
  }
}

/** La app: la caché de Query alrededor del router. */
export function App({ router, queryClient }: { router: AppRouter; queryClient: QueryClient }) {
  return (
    <QueryClientProvider client={queryClient}>
      {/* El pedido vive aquí, por encima de las rutas: pasar de una sucursal a otra no lo borra. */}
      <OrderProvider>
        <RouterProvider router={router} />
      </OrderProvider>
    </QueryClientProvider>
  );
}

/** El marco de las pantallas sin restaurante: un mensaje centrado y el pie de Umami. */
function MessageScreen({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col bg-surface-canvas text-ink">
      <main className="mx-auto grid w-full max-w-md flex-1 content-center gap-4 px-4 py-8">
        <h1 className="text-2xl font-bold">{title}</h1>
        {children}
      </main>
      <footer className="px-4 py-6 text-center text-xs text-ink-muted">{POWERED_BY}</footer>
    </div>
  );
}

/** `/`: la dirección no trae restaurante. */
function HomeScreen() {
  return (
    <MessageScreen title="Pedidos en línea">
      <p className="text-lg text-ink-secondary">
        Abre el enlace que te compartió el restaurante para ver su menú.
      </p>
    </MessageScreen>
  );
}

/** Una dirección que no existe (o una sucursal que ya no tiene página). */
export function NotFoundScreen() {
  return (
    <MessageScreen title="No encontramos esta página">
      <p className="text-lg text-ink-secondary">
        Revisa el enlace que te compartió el restaurante: puede que haya cambiado.
      </p>
    </MessageScreen>
  );
}

/** No se pudo cargar la página (sin red o un error de la API): se puede reintentar. */
function LoadErrorScreen() {
  const router = useRouter();
  return (
    <MessageScreen title="No pudimos cargar el menú">
      <p className="text-lg text-ink-secondary">Revisa tu conexión e inténtalo otra vez.</p>
      {/* `invalidate` vuelve a correr el `loader` de la página. */}
      <Button onPress={() => void router.invalidate()}>Reintentar</Button>
    </MessageScreen>
  );
}
