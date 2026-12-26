/**
 * El pedido en React: {@link OrderProvider} comparte lo que vive por encima de las pantallas (el pedido guardado, el envío
 * y lo que se lleva escrito en el checkout) y los hooks dan lo de una sucursal. Cada sucursal tiene lo suyo: pasar a otra
 * con «También en» no mezcla los platillos de las dos.
 *
 * @packageDocumentation
 */

import { newId, type UmamiClient } from '@umami/api-client';
import { createContext, useContext, useState, useSyncExternalStore, type ReactNode } from 'react';

import { afterOrder, createAddressBook, type SavedAddress } from './addresses';
import {
  EMPTY_FORM,
  addressOf,
  formOfInput,
  rejectionOf,
  type CheckoutForm,
  type Field,
  type Rejection,
} from './checkout';
import { browserStorage, type PersistedStore } from './persisted';
import {
  RECEIVED_MS,
  createSendingStore,
  expire,
  sendOrder,
  sweepStorage,
  type PendingOrder,
  type SendResult,
  type SendingState,
} from './sending';
import { createOrderStore, type NewOrderLine, type OrderState, type OrderStore } from './store';

export type { NewOrderLine, OrderLine } from './store';

/**
 * Qué está pasando con el envío de una sucursal. Vive en memoria y por encima de las hojas: si el cliente cierra el checkout
 * mientras se envía, el resultado no se pierde.
 */
interface Activity {
  /** Desde dónde se está mandando: el formulario o el reintento; `null` si no se está mandando nada. */
  readonly sendingFrom: 'form' | 'retry' | null;
  /** Cuántas veces se repitió un envío sin tener respuesta. */
  readonly failedRetries: number;
  /** Por qué el servidor no aceptó el último envío; `null` si no lo rechazó. */
  readonly rejection: Rejection | null;
  /** Si se acaba de recibir una orden y el cliente no ha vuelto a abrir el carrito. */
  readonly justReceived: boolean;
}

const QUIET: Activity = {
  sendingFrom: null,
  failedRetries: 0,
  rejection: null,
  justReceived: false,
};

/** Lo que comparte {@link OrderProvider}. */
interface OrderContextValue {
  readonly orders: OrderStore;
  readonly sending: PersistedStore<SendingState>;
  /** Los domicilios que el cliente pidió recordar. */
  readonly addresses: PersistedStore<readonly SavedAddress[]>;
  /** Lo escrito en el checkout de cada sucursal. Solo en memoria: son datos personales. */
  readonly forms: Readonly<Record<string, CheckoutForm>>;
  readonly setForm: (slug: string, change: (form: CheckoutForm) => CheckoutForm) => void;
  readonly activities: Readonly<Record<string, Activity>>;
  readonly setActivity: (slug: string, change: Partial<Activity>) => void;
}

const OrderContext = createContext<OrderContextValue | null>(null);

/** Comparte el pedido con toda la app. Va una sola vez, alrededor del router. */
export function OrderProvider({ children }: { children: ReactNode }) {
  // `useState` con una función: crea los almacenes una sola vez, en la primera pintada.
  const [stores] = useState(() => {
    const storage = browserStorage();
    sweepStorage(storage, Date.now()); // Antes de leer nada: lo caducado ya no se debe ver.
    return {
      orders: createOrderStore(storage),
      sending: createSendingStore(storage),
      addresses: createAddressBook(storage),
    };
  });
  const [forms, setForms] = useState<Readonly<Record<string, CheckoutForm>>>({});
  const [activities, setActivities] = useState<Readonly<Record<string, Activity>>>({});
  return (
    <OrderContext.Provider
      value={{
        ...stores,
        forms,
        // Las dos reciben el valor anterior del momento (`previous`): un envío termina segundos después de empezar, y lo
        // que había cuando empezó ya puede ser viejo.
        setForm: (slug, change) => {
          setForms((previous) => ({ ...previous, [slug]: change(previous[slug] ?? EMPTY_FORM) }));
        },
        activities,
        setActivity: (slug, change) => {
          setActivities((previous) => ({
            ...previous,
            [slug]: { ...(previous[slug] ?? QUIET), ...change },
          }));
        },
      }}
    >
      {children}
    </OrderContext.Provider>
  );
}

/** El contexto. Solo existe dentro de {@link OrderProvider}; afuera es un error de programación. */
function useOrderContext(): OrderContextValue {
  const value = useContext(OrderContext);
  if (value === null) throw new Error('El pedido va dentro de OrderProvider');
  return value;
}

/** El pedido de una sucursal y cómo cambiarlo. */
export interface Order extends OrderState {
  /** Regresa `false`, sin agregarlo, si el pedido ya está lleno. */
  readonly add: (line: NewOrderLine) => boolean;
  readonly replace: (id: string, line: NewOrderLine) => void;
  readonly setQuantity: (id: string, quantity: number) => void;
  readonly remove: (id: string) => void;
}

/**
 * El pedido de la sucursal `slug`.
 *
 * Concepto — `useSyncExternalStore`: conecta React con datos que viven fuera de él. Recibe cómo enterarse de un cambio
 * (`subscribe`) y cómo leer el valor de ahora; React vuelve a pintar cuando ese valor es otro objeto. Por eso `get`
 * regresa siempre el mismo objeto mientras nada cambie: si creara uno nuevo en cada lectura, se pintaría sin fin.
 */
export function useOrder(slug: string): Order {
  const { orders } = useOrderContext();
  const state = useSyncExternalStore(orders.subscribe, () => orders.get(slug));
  return {
    ...state,
    add: (line) => orders.add(slug, line),
    replace: (id, line) => {
      orders.replace(slug, id, line);
    },
    setQuantity: (id, quantity) => {
      orders.setQuantity(slug, id, quantity);
    },
    remove: (id) => {
      orders.remove(slug, id);
    },
  };
}

/** El envío de una sucursal: en qué va y lo que se puede hacer con él. */
export interface Sending extends SendingState, Activity {
  /** Guarda un envío nuevo y lo manda. */
  readonly send: (api: UmamiClient, pending: PendingOrder) => Promise<SendResult>;
  /** Repite el envío pendiente, con su misma llave. Si ya caducó, no lo manda. */
  readonly retry: (api: UmamiClient) => Promise<SendResult | null>;
  /** Deja de intentar: borra el envío pendiente y los datos del cliente. */
  readonly giveUp: () => void;
  /** Quita lo que ya caducó. */
  readonly expireNow: () => void;
  /** El cliente ya leyó que su envío caducó. */
  readonly dismissExpired: () => void;
  /** Quita del rechazo lo de unos campos, porque el cliente los cambió. */
  readonly clearRejection: (fields: ReadonlySet<Field>) => void;
  /** El cliente ya vio por qué se rechazó. */
  readonly markRejectionSeen: () => void;
  /** El cliente volvió a abrir el carrito: la última orden ya no es «la que acaba de hacer». */
  readonly startOver: () => void;
}

/**
 * El envío de la sucursal `address`.
 *
 * Por qué no vive en la hoja del checkout: mandar tarda, y el cliente puede cerrarla mientras tanto. Si el resultado fuera
 * de la hoja, un rechazo se perdería y él creería que ya pidió (revisión de la 1.4.4).
 */
export function useSending(address: string): Sending {
  const slug = address.toLowerCase();
  const { orders, sending, addresses, setForm, activities, setActivity } = useOrderContext();
  const state = useSyncExternalStore(sending.subscribe, () => sending.get(slug));
  const activity = activities[slug] ?? QUIET;

  const deliver = async (
    api: UmamiClient,
    pending: PendingOrder,
    from: 'form' | 'retry',
  ): Promise<SendResult> => {
    setActivity(slug, { sendingFrom: from, rejection: null });
    const result = await sendOrder(api, pending);
    const { received } = sending.get(slug);
    switch (result.kind) {
      case 'created': {
        const { order } = result;
        sending.set(slug, {
          pending: null,
          expired: null,
          received: {
            folio: order.folio,
            service_mode: order.service_mode,
            payment: order.payment,
            items_total_cents: order.items_total_cents,
            delivery_fee_cents: order.delivery_fee_cents,
            total_cents: order.total_cents,
            when: pending.when,
            expiresAt: Date.now() + RECEIVED_MS,
          },
        });
        orders.removeSent(slug, pending.lines);
        // Hasta que la orden existe: un domicilio que el restaurante rechazó no se recuerda.
        if (pending.input.delivery !== undefined) {
          const saved = addresses.get(ALL_BRANCHES);
          const used = addressOf(formOfInput(pending.input, pending.rememberAddress));
          const next = afterOrder(saved, used, pending.rememberAddress);
          if (next !== saved) addresses.set(ALL_BRANCHES, next);
        }
        setForm(slug, () => EMPTY_FORM); // Los datos del cliente no se quedan.
        setActivity(slug, { sendingFrom: null, failedRetries: 0, justReceived: true });
        break;
      }
      case 'rejected':
        sending.set(slug, { pending: null, expired: null, received });
        // Tras recargar la página el formulario está vacío: se recupera de lo que se mandó.
        setForm(slug, (form) =>
          form === EMPTY_FORM ? formOfInput(pending.input, pending.rememberAddress) : form,
        );
        setActivity(slug, {
          sendingFrom: null,
          failedRetries: 0,
          rejection: rejectionOf(newId(), result.problem, pending.input),
        });
        break;
      case 'unknown':
        // El envío sigue guardado: la única opción es repetirlo.
        setActivity(slug, {
          sendingFrom: null,
          failedRetries: from === 'retry' ? activity.failedRetries + 1 : 0,
        });
    }
    return result;
  };

  const expireNow = () => {
    const current = sending.get(slug);
    const next = expire(current, Date.now());
    if (next !== current) sending.set(slug, next);
  };

  return {
    ...state,
    ...activity,
    send: (api, pending) => {
      // Se guarda ANTES de mandar: si la página se cierra a la mitad, al volver se sabe que hay un envío sin respuesta.
      sending.set(slug, { ...sending.get(slug), pending, expired: null });
      return deliver(api, pending, 'form');
    },
    retry: async (api) => {
      expireNow();
      const { pending } = sending.get(slug);
      return pending === null ? null : deliver(api, pending, 'retry');
    },
    giveUp: () => {
      sending.set(slug, { ...sending.get(slug), pending: null });
      setActivity(slug, { failedRetries: 0 });
    },
    expireNow,
    dismissExpired: () => {
      sending.set(slug, { ...sending.get(slug), expired: null });
    },
    clearRejection: (fields) => {
      const { rejection } = activity;
      if (rejection === null) return;
      const errors = Object.fromEntries(
        Object.entries(rejection.errors).filter(([field]) => !fields.has(field as Field)),
      );
      // El envío de antes ya no se compara si ahora es otro domicilio u otro día: no «cambió», lo cambió él.
      const isOtherDelivery = (['mode', 'day', 'location'] as const).some((f) => fields.has(f));
      const previousFee = isOtherDelivery ? null : rejection.previousFee;
      setActivity(slug, { rejection: { ...rejection, errors, failure: null, previousFee } });
    },
    markRejectionSeen: () => {
      const { rejection } = activity;
      if (rejection?.seen === false) setActivity(slug, { rejection: { ...rejection, seen: true } });
    },
    startOver: () => {
      setActivity(slug, { justReceived: false });
    },
  };
}

/** Los domicilios recordados son del dispositivo: el almacén pide una sucursal y siempre es la misma. */
const ALL_BRANCHES = '';

/** Los domicilios que el cliente pidió recordar, y cómo borrarlos. */
export function useAddresses(): {
  readonly addresses: readonly SavedAddress[];
  readonly forget: () => void;
} {
  const { addresses } = useOrderContext();
  return {
    addresses: useSyncExternalStore(addresses.subscribe, () => addresses.get(ALL_BRANCHES)),
    forget: () => {
      addresses.set(ALL_BRANCHES, []);
    },
  };
}

/** Lo que el cliente lleva escrito en el checkout: se conserva al regresar al carrito, no al recargar. */
export function useCheckoutForm(address: string): [CheckoutForm, (form: CheckoutForm) => void] {
  const slug = address.toLowerCase();
  const { forms, setForm } = useOrderContext();
  return [
    forms[slug] ?? EMPTY_FORM,
    (form) => {
      setForm(slug, () => form);
    },
  ];
}
