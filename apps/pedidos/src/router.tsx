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
 * | `/$slug?paso=pedido` | La misma página con el carrito abierto encima (CU-043, ADR-0031) |
 * | `/$slug?paso=confirmar` | «Confirmar pedido»: cuándo, datos, pago y envío |
 * | `/$slug?paso=mapa` | El mapa para marcar el domicilio, encima del checkout (CU-044, ADR-0032) |
 * | `/$slug?paso=listo` | «Recibimos tu pedido»: la última orden recibida, con su folio, la cuenta y WhatsApp |
 * | `/$slug?producto=<id>&linea=<id>` | La hoja del platillo para cambiar uno que ya está en el pedido |
 * | `/seguimiento/$token` | Cómo va un pedido, por su enlace privado (CU-003, ADR-0033) |
 *
 * @packageDocumentation
 */

import type { UmamiClient } from '@umami/api-client';
import {
  QueryClientProvider,
  useQuery,
  useQueryClient,
  useSuspenseQuery,
  type QueryClient,
} from '@tanstack/react-query';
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
import { useEffect, useRef, useState } from 'react';

import { useAutoRetry } from './order/auto-retry';
import { findProduct } from './order/cart';
import { CartSheet } from './order/CartSheet';
import { CheckoutSheet } from './order/CheckoutSheet';
import { deliveryQuotesKey } from './order/delivery-quote';
import { MapSheet, type MapStart } from './order/MapSheet';
import { OrderProvider, useCheckoutForm, useOrder, useSending } from './order/order';
import { ExpiredSheet, PendingSheet } from './order/PendingSheet';
import { quotesKey, type QuoteResult } from './order/quote';
import { ReceivedSheet } from './order/ReceivedSheet';
import type { SendResult } from './order/sending';
import { orderingNotice, slotsKey, slotsQuery } from './order/slots';
import { FULL_ORDER } from './order/store';
import { StorefrontError, storefrontKey, storefrontQuery } from './storefront/api';
import { readEmbeddedStorefront } from './storefront/embedded';
import { ProductSheet } from './storefront/ProductSheet';
import { POWERED_BY, StorefrontPage } from './storefront/StorefrontPage';
import { TrackingPage } from './tracking/TrackingPage';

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

/**
 * `/seguimiento/$token`: cómo va un pedido. No espera los datos (sin `loader`): el enlace se abre muchas veces con mala señal,
 * y la página dice «Buscando tu pedido…» y se sigue actualizando. Ninguna sucursal puede llamarse «seguimiento»
 * (`storefront.go`), así que no choca con `/$slug`.
 */
const trackingRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: 'seguimiento/$token',
  component: TrackingRouteComponent,
});

/** Pinta el seguimiento. `key`: otro enlace es otro pedido, y empieza de cero. */
function TrackingRouteComponent() {
  const { token } = trackingRoute.useParams();
  const { api } = trackingRoute.useRouteContext();
  return <TrackingPage key={token} api={api} token={token} />;
}

/** Los pasos del pedido que puede decir la dirección. */
const STEPS = ['pedido', 'confirmar', 'mapa', 'listo'] as const;
type Step = (typeof STEPS)[number];

/** Lo que puede traer la dirección de una página después de `?`: qué hoja está abierta encima del menú. */
interface StorefrontSearch {
  /** El id del platillo abierto. */
  readonly producto?: string;
  /** Con `producto`: el platillo del pedido que se está cambiando. */
  readonly linea?: string;
  /** El paso del pedido: el carrito, el checkout, el mapa o el folio de lo que ya se envió. */
  readonly paso?: Step;
}

/** `/$slug`: la página de una sucursal. `$slug` es la parte variable de la dirección. */
const storefrontRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '$slug',
  // Concepto — `validateSearch`: revisa lo que viene después de `?` en la dirección y dice qué forma tiene. Con esto,
  // `useSearch()` y los `Link` saben qué puede venir. Lo que no se conoce se ignora: una dirección mal copiada abre el
  // menú, no un error.
  validateSearch: (search: Record<string, unknown>): StorefrontSearch => ({
    // `...(condición && { … })`: agrega el campo solo si vino bien; así la dirección no lleva campos vacíos.
    ...(typeof search.producto === 'string' && { producto: search.producto }),
    ...(typeof search.linea === 'string' && { linea: search.linea }),
    ...(STEPS.includes(search.paso as Step) && { paso: search.paso as Step }),
  }),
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
 * Pinta la página con lo que dejó el `loader` en la caché y la hoja que diga la dirección encima: la de un platillo
 * (`?producto=<id>`) o la del carrito (`?paso=pedido`).
 *
 * Cómo se cierra una hoja: si se abrió desde la app, se regresa en el historial (igual que el botón «atrás» del celular,
 * que también la cierra); si alguien llegó con el enlace directo, se quita lo que sigue a `?` sin salir de la página
 * (regresar lo sacaría del restaurante). Ninguno de los dos mueve la página: el cliente sigue donde iba en el menú.
 */
function StorefrontRouteComponent() {
  const { slug } = storefrontRoute.useParams();
  const { producto, linea, paso } = storefrontRoute.useSearch();
  const { api } = storefrontRoute.useRouteContext();
  const navigate = storefrontRoute.useNavigate();
  const router = useRouter();
  // `useRouterState` lee el estado del router; `select` toma solo lo que importa, para no volver a pintar por lo demás.
  const openedInApp = useRouterState({
    select: (state) => state.location.state.openedInApp === true,
  });
  // `useSuspenseQuery`: los datos ya están (el `loader` esperó), así que nunca se ve un «cargando». Si la página se
  // vuelve vieja (un minuto), Query la vuelve a pedir en segundo plano y la pinta al llegar.
  const { data } = useSuspenseQuery(storefrontQuery(api, slug));
  const order = useOrder(data.slug);
  const sending = useSending(data.slug);
  const { pending, expired, received, sendingFrom, expireNow } = sending;
  const [form, setForm] = useCheckoutForm(data.slug);
  // Dónde se abre el mapa. Vive en memoria: tras recargar no hay nada escrito que completar, y se ve el checkout.
  const [mapStart, setMapStart] = useState<MapStart | null>(null);
  const queryClient = useQueryClient();
  // Los horarios no detienen la página: si tardan o fallan, el menú se ve igual y el checkout los vuelve a pedir.
  const { data: slots } = useQuery(slotsQuery(api, data.branch.id));

  // Un envío sin respuesta caduca aunque la página siga abierta. `expireNow` cambia en cada pintada, así que se guarda en una
  // caja: el efecto solo depende de cuándo caduca, y no vuelve a empezar la cuenta con cada pintada.
  const expireRef = useRef(expireNow);
  useEffect(() => {
    expireRef.current = expireNow;
  });
  const expiresAt = pending?.expiresAt;
  useEffect(() => {
    if (expiresAt === undefined) return;
    const timer = setTimeout(
      () => {
        expireRef.current();
      },
      Math.max(0, expiresAt - Date.now()),
    );
    // Lo que regresa un efecto se corre antes del siguiente o al quitar la pantalla: aquí, cancelar la cuenta.
    return () => {
      clearTimeout(timer);
    };
  }, [expiresAt]);

  const closeSheet = () => {
    if (openedInApp) router.history.back();
    else void navigate({ search: {}, replace: true, resetScroll: false });
  };
  /** Abre una hoja: agrega un paso al historial, para que «atrás» la cierre. */
  const openSheet = (search: StorefrontSearch) => {
    void navigate({ search, state: { openedInApp: true }, resetScroll: false });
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
  // El platillo del pedido que se cambia. Si ya no está (se quitó en otra pestaña), la hoja sirve para agregar uno nuevo.
  const editing = order.lines.find((l) => l.id === linea && l.productId === product?.id);
  // Con un envío sin respuesta, el carrito tampoco se abre: cambiar el pedido podría terminar en dos.
  let step = showSheet ? undefined : paso;
  if (step !== undefined && (pending !== null || expired !== null)) step = 'confirmar';
  // «Atrás» después de enviar pasa por el carrito, que quedó vacío: se ve el menú, no «Tu pedido está vacío».
  if (step === 'pedido' && order.lines.length === 0 && sending.justReceived) step = undefined;
  const { location: restaurant } = data.branch;
  const showMap = step === 'mapa' && mapStart !== null && restaurant !== null;
  // El mapa va encima del checkout, que se queda abierto: al cerrarlo, el cliente sigue donde iba.
  if (step === 'mapa') step = 'confirmar';
  const showReceived = step === 'listo' && received !== null;
  /** Vuelve al menú sin dejar la hoja en el historial: «atrás» no regresa a un pedido que ya se envió. */
  const backToMenu = () => {
    void navigate({ search: {}, replace: true, resetScroll: false });
  };
  /**
   * Si el cliente está viendo el envío de esta sucursal **ahora**. Se lee del router y no de esta pintada: la respuesta llega
   * segundos después, y para entonces pudo cerrar la hoja, abrir un platillo o pasar a otra sucursal. Moverlo de ahí le
   * quitaría lo que estaba haciendo, o le enseñaría la confirmación de otra sucursal.
   */
  const isWatchingTheSend = () => {
    const { pathname, search } = router.state.location;
    const { producto: dish, paso: current } = search as StorefrontSearch;
    return (
      pathname.toLowerCase() === `/${data.slug.toLowerCase()}` &&
      current !== undefined &&
      dish === undefined
    );
  };
  // Con la confirmación abierta, la barra ya no tiene que decir que el pedido llegó.
  useEffect(() => {
    if (showReceived && sending.receivedUnseen) sending.markReceivedSeen();
  });
  /** Lo que sigue cuando el servidor respondió: enseñar el folio, o volver a pedir lo que la página creía saber. */
  const finish = (result: SendResult | null) => {
    if (result?.kind === 'created') {
      // Si está haciendo otra cosa, se lo dice la barra (`receivedUnseen`).
      if (isWatchingTheSend())
        void navigate({ search: { paso: 'listo' }, replace: true, resetScroll: false });
      return;
    }
    if (result?.kind !== 'rejected') return;
    const { order_slots: newSlots, quote: newQuote, delivery_quote: newFee } = result.problem;
    // El rechazo por la hora ya trae los horarios de ahora; con los demás, se vuelven a pedir.
    if (newSlots === undefined)
      void queryClient.invalidateQueries({ queryKey: slotsKey(data.branch.id) });
    else queryClient.setQueryData(slotsKey(data.branch.id), newSlots);
    // Si el precio cambió, el rechazo ya trae la cotización nueva: es la de la que se está viendo (`active`).
    const quotes = quotesKey(data.branch.id);
    if (newQuote === undefined) void queryClient.invalidateQueries({ queryKey: quotes });
    else {
      queryClient.removeQueries({ queryKey: quotes, type: 'inactive' });
      const fresh: QuoteResult = { ok: true, totalCents: newQuote.subtotal_cents };
      queryClient.setQueriesData({ queryKey: quotes, type: 'active' }, () => fresh);
    }
    // Lo mismo con el envío.
    const fees = deliveryQuotesKey(data.branch.id);
    if (newFee === undefined) void queryClient.invalidateQueries({ queryKey: fees });
    else {
      queryClient.removeQueries({ queryKey: fees, type: 'inactive' });
      queryClient.setQueriesData({ queryKey: fees, type: 'active' }, () => newFee);
    }
    void queryClient.invalidateQueries({ queryKey: storefrontKey(data.slug) });
  };
  // Un envío sin respuesta se repite solo mientras esta página esté abierta. Lo que sigue es lo mismo que al tocar el botón.
  const isAutomatic = useAutoRetry(api, sending, finish);
  return (
    <>
      <StorefrontPage
        page={data}
        sheetOpen={showSheet || step === 'pedido' || step === 'confirmar' || showReceived}
        notice={slots === undefined ? null : (orderingNotice(slots)?.message ?? null)}
        onOpenPending={() => {
          openSheet({ paso: 'confirmar' });
        }}
        onOpenOrder={() => {
          sending.startOver();
          openSheet({ paso: 'pedido' });
        }}
        onOpenReceived={() => {
          openSheet({ paso: 'listo' });
        }}
      />
      {step === 'confirmar' &&
        (expired !== null ? (
          <ExpiredSheet
            api={api}
            expired={expired}
            onFound={(tracking, open) => {
              sending.recover(tracking);
              if (!open) backToMenu();
              else void navigate({ search: { paso: 'listo' }, replace: true, resetScroll: false });
            }}
            phone={data.branch.phone}
            onClose={backToMenu}
            onForget={() => {
              sending.dismissExpired();
              backToMenu();
            }}
          />
        ) : pending !== null && sendingFrom !== 'form' ? (
          <PendingSheet
            pending={pending}
            phone={data.branch.phone}
            isSending={sendingFrom !== null}
            isAutomatic={isAutomatic}
            failedRetries={sending.failedRetries}
            onRetry={() => void sending.retry(api).then(finish)}
            onGiveUp={sending.giveUp}
            // El carrito está cerrado: regresar a él mostraría esta misma hoja otra vez.
            onClose={backToMenu}
          />
        ) : (
          <CheckoutSheet
            api={api}
            page={data}
            onClose={pending === null ? closeSheet : backToMenu}
            onOpenMap={(start) => {
              setMapStart(start);
              openSheet({ paso: 'mapa' });
            }}
            onSend={(envelope) => void sending.send(api, envelope).then(finish)}
          />
        ))}
      {showMap && pending === null && (
        <MapSheet
          start={mapStart}
          restaurant={restaurant}
          onClose={closeSheet}
          onConfirm={(location) => {
            setForm({ ...form, location });
            sending.clearRejection(new Set(['location']));
            closeSheet();
          }}
        />
      )}
      {showReceived && (
        <ReceivedSheet
          api={api}
          received={received}
          onClose={openedInApp ? closeSheet : backToMenu}
          onFollow={() => {
            void router.navigate({
              to: '/seguimiento/$token',
              params: { token: received.trackingToken },
            });
          }}
        />
      )}
      {step === 'pedido' && (
        <CartSheet
          page={data}
          onClose={closeSheet}
          onContinue={() => {
            openSheet({ paso: 'confirmar' });
          }}
          onEdit={({ line }) => {
            openSheet({ producto: line.productId, linea: line.id });
          }}
        />
      )}
      {showSheet && (
        // `key`: otro platillo empieza con su hoja de cero (sin lo elegido en el anterior).
        <ProductSheet
          key={`${product.id}/${editing?.id ?? ''}`}
          page={data}
          product={product}
          editing={editing}
          onClose={closeSheet}
          onSave={(line) => {
            if (editing !== undefined) order.replace(editing.id, line);
            else if (!order.add(line)) return FULL_ORDER;
            closeSheet();
            return null;
          }}
        />
      )}
    </>
  );
}

/** El árbol de rutas. */
const routeTree = rootRoute.addChildren([homeRoute, trackingRoute, storefrontRoute]);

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
  // Lo que la app guarda en cada paso del historial, además de la dirección: si la hoja se abrió desde la misma app
  // (para cerrarla regresando en el historial).
  interface HistoryState {
    openedInApp?: boolean;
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
