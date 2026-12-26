// El envío a domicilio (CU-044, CU-001, ADR-0032): marcar el punto con el mapa o el GPS, ver el costo antes de enviar, qué
// pasa cuando cambia o no se puede saber, y los domicilios que el cliente pidió recordar.
//
// El mapa es falso: jsdom no dibuja. El de verdad se prueba en el navegador.

import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { productNamed, taqueria, withChanges } from '../test/fixtures';
import {
  created,
  deliveryQuote,
  quote,
  serveOrdering,
  thursdaySlots,
  type FakeOrdering,
} from '../test/ordering';
import { problem, renderApp, type FakeRequest } from '../test/render-app';
import { ADDRESSES_KEY } from './addresses';
import type { GeoPoint } from './location';
import type { DeliveryMapOptions } from './map-engine';
import { orderStorageKey } from './store';

const restaurant = { lat: 32.5, lng: -117 };
const home = { lat: 32.55, lng: -117 };
const page = withChanges(taqueria, (copy) => {
  copy.branch.location = restaurant;
});

/** Lo que recuerda el mapa falso. */
interface FakeMap {
  answer: 'ready' | 'fail' | 'throw';
  center: GeoPoint;
  opened: { center: GeoPoint; zoom: number }[];
  destroyed: number;
  move: () => void;
}

/**
 * El mapa falso: qué responde, dónde está su centro y con qué se abrió.
 *
 * Concepto — `vi.hoisted`: Vitest sube los `vi.mock` al principio del archivo, antes que todo lo demás; lo que usan tiene que
 * subir con ellos.
 */
const map = vi.hoisted<FakeMap>(() => ({
  answer: 'ready',
  center: { lat: 0, lng: 0 },
  opened: [],
  destroyed: 0,
  move: () => undefined,
}));
vi.mock('./map-engine', () => ({
  createDeliveryMap: ({ center, zoom, onReady, onMove, onFail }: DeliveryMapOptions) => {
    map.opened.push({ center, zoom });
    if (map.answer === 'throw') throw new Error('Sin WebGL');
    map.center = center;
    map.move = onMove;
    const handle = {
      center: () => map.center,
      zoomBy: () => undefined,
      destroy: () => {
        map.destroyed += 1;
      },
    };
    const { answer } = map;
    queueMicrotask(() => {
      if (answer === 'ready') onReady(handle);
      else onFail();
    });
    return handle;
  },
}));

/** Un GPS falso: `answer` recibe las dos funciones de `getCurrentPosition`. */
function fakeGps(
  answer: (
    found: (lat: number, lng: number, accuracy: number) => void,
    fail: (code: number) => void,
  ) => void,
) {
  // jsdom no dice si la página es segura; el GPS solo se ofrece si lo es.
  Object.defineProperty(window, 'isSecureContext', { configurable: true, value: true });
  Object.defineProperty(navigator, 'geolocation', {
    configurable: true,
    value: {
      getCurrentPosition: (success: PositionCallback, error: PositionErrorCallback) => {
        answer(
          (latitude, longitude, accuracy) => {
            success({ coords: { latitude, longitude, accuracy } } as GeolocationPosition);
          },
          (code) => {
            error({ code, PERMISSION_DENIED: 1 } as GeolocationPositionError);
          },
        );
      },
    },
  });
}

beforeEach(() => {
  Object.assign(map, { answer: 'ready', opened: [], destroyed: 0 });
});
afterEach(() => {
  Reflect.deleteProperty(navigator, 'geolocation');
  Reflect.deleteProperty(window, 'isSecureContext');
});

const write = async (name: string, text: string) => {
  const input = screen.getByRole('textbox', { name });
  await userEvent.clear(input);
  await userEvent.type(input, text);
};
const press = async (name: string | RegExp) => {
  await userEvent.click(await screen.findByRole('button', { name }));
};

/** Dos refrescos ($70.00) guardados, y el checkout abierto a domicilio con los datos del cliente. */
async function openDelivery(api: FakeOrdering = {}) {
  const refresco = productNamed(page, 'Refresco');
  const line = {
    id: 'linea-1',
    productId: refresco.id,
    productName: 'Refresco',
    variantId: refresco.variants[0]?.id,
    selections: {},
    notes: '',
    quantity: 2,
  };
  localStorage.setItem(orderStorageKey(page.slug), JSON.stringify({ version: 1, lines: [line] }));
  const app = renderApp(`/${page.slug}`, serveOrdering(page, api));
  await press(/^Ver pedido/);
  await press(/^Continuar/);
  await userEvent.click(await screen.findByRole('radio', { name: 'A domicilio' }));
  await write('Tu nombre', 'Cliente de prueba');
  await write('Teléfono (WhatsApp)', '3120000000');
  await write('Dirección', 'Calle Inventada 123');
  return app;
}

/** Marca un punto en el mapa: lo abre, lo mueve y lo acepta. */
async function markOnMap(point = home) {
  await press(/en el mapa$/);
  await screen.findByRole('button', { name: 'Acercar el mapa' });
  map.center = point;
  await press('Usar este punto');
  await waitFor(() => {
    expect(screen.queryByRole('dialog', { name: 'Marca tu domicilio' })).toBeNull();
  });
}

const send = async (text: string) => {
  const button = await screen.findByRole('button', { name: /Enviar pedido/ });
  await waitFor(() => {
    expect(button).toHaveTextContent(text);
    expect(button).not.toHaveAttribute('data-pending');
  });
  await userEvent.click(button);
};

const bodies = (requests: readonly FakeRequest[], path: string) =>
  requests.filter((r) => r.path.endsWith(path)).map((r) => r.body);
const received = () => screen.findByRole('dialog', { name: 'Recibimos tu pedido' });

describe('marcar el domicilio en el mapa', () => {
  it('se abre en el restaurante, no acepta el marcador sin mover y cobra el envío del punto elegido', async () => {
    const { requests } = await openDelivery();
    await press('Marcar en el mapa');
    await screen.findByRole('button', { name: 'Acercar el mapa' });
    expect(map.opened).toEqual([{ center: restaurant, zoom: 14 }]);
    await press('Usar este punto');
    expect(screen.getByText(/El marcador sigue en el restaurante/)).toBeInTheDocument();
    expect(bodies(requests, '/delivery-quotes')).toEqual([]);

    act(() => {
      map.move();
    });
    expect(screen.queryByText(/El marcador sigue en el restaurante/)).toBeNull();
    map.center = { lat: 32.5500000004, lng: -117 };
    await press('Usar este punto');
    expect(await screen.findByText('Envío (8 km)')).toBeInTheDocument();
    expect(screen.getByText('Ya está marcado. Revisa que sea el de este pedido.')).toBeVisible();
    expect(screen.getByRole('textbox', { name: 'Dirección' })).toHaveValue('Calle Inventada 123');
    expect(map.destroyed).toBe(1);

    await send('Enviar pedido · $139.00');
    const done = await received();
    expect(within(done).getByText('$69.00')).toBeInTheDocument();
    expect(within(done).getByText('$139.00')).toBeInTheDocument();
    expect(bodies(requests, '/delivery-quotes')).toEqual([{ location: home, date: '2026-12-24' }]);
    expect(bodies(requests, '/orders')[0]).toMatchObject({
      expected_items_total_cents: 7000,
      delivery: { address: 'Calle Inventada 123', location: home, expected_fee_cents: 6900 },
    });
  });

  it('volver sin marcar no cambia nada, y al cambiarlo se abre donde estaba', async () => {
    await openDelivery();
    await press('Marcar en el mapa');
    await screen.findByRole('button', { name: 'Acercar el mapa' });
    map.center = home;
    await press('Volver sin marcar');
    expect(await screen.findByRole('button', { name: 'Marcar en el mapa' })).toBeInTheDocument();
    await markOnMap();
    await press('Cambiar en el mapa');
    expect(map.opened.at(-1)).toEqual({ center: home, zoom: 17 });
    await press('Volver sin marcar');
    await press('Quitar el punto');
    expect(await screen.findByText('Por confirmar')).toBeInTheDocument();
  });

  it.each(['fail', 'throw'] as const)(
    'si el mapa no se puede ver (%s), lo dice, deja reintentar y el pedido sigue sin él',
    async (answer) => {
      map.answer = answer;
      const { requests } = await openDelivery();
      await press('Marcar en el mapa');
      expect(await screen.findByText('No pudimos mostrar el mapa.')).toBeInTheDocument();
      await press('Reintentar');
      await waitFor(() => {
        expect(map.opened).toHaveLength(2);
      });
      await press('Seguir sin el mapa');
      await send('Enviar pedido · $70.00');
      await received();
      expect(bodies(requests, '/orders')[0]).toMatchObject({
        delivery: { location: null, expected_fee_cents: null },
      });
    },
  );

  it('una dirección con el mapa abierto, tras recargar, enseña el checkout', async () => {
    localStorage.clear();
    renderApp(`/${page.slug}?paso=mapa`, serveOrdering(page, {}));
    expect(await screen.findByRole('dialog', { name: 'Confirmar pedido' })).toBeInTheDocument();
    expect(screen.queryByRole('dialog', { name: 'Marca tu domicilio' })).toBeNull();
  });
});

describe('usar la ubicación del celular', () => {
  it('si es precisa, la acepta sin abrir el mapa y sin borrar lo que se escribió mientras tanto', async () => {
    let answer: () => void = () => undefined;
    fakeGps((found) => {
      answer = () => {
        found(home.lat, home.lng, 12);
      };
    });
    const { requests } = await openDelivery();
    await press('Usar mi ubicación actual');
    await write('Señas para encontrarla (opcional)', 'Portón azul');
    act(() => {
      answer();
    });
    expect(await screen.findByText('Envío (8 km)')).toBeInTheDocument();
    expect(map.opened).toEqual([]);
    await send('Enviar pedido · $139.00');
    await received();
    expect(bodies(requests, '/orders')[0]).toMatchObject({
      delivery: { references: 'Portón azul', location: home },
    });
  });

  it('si puede fallar por mucho, no la cobra: abre el mapa ahí para revisarla', async () => {
    fakeGps((found) => {
      found(home.lat, home.lng, 1830);
    });
    const { requests } = await openDelivery();
    await press('Usar mi ubicación actual');
    expect(await screen.findByText(/puede fallar por 2 km/)).toBeInTheDocument();
    await screen.findByRole('button', { name: 'Acercar el mapa' });
    expect(map.opened).toEqual([{ center: home, zoom: 16 }]);
    expect(bodies(requests, '/delivery-quotes')).toEqual([]);
    await press('Usar este punto');
    expect(await screen.findByText('Envío (8 km)')).toBeInTheDocument();
  });

  it.each([
    [1, /no nos dejó ver tu ubicación/],
    [3, /No pudimos encontrar tu ubicación/],
  ])('sin ubicación (código %i) dice por qué y ofrece el mapa', async (code, text) => {
    fakeGps((_, fail) => {
      fail(code);
    });
    await openDelivery();
    await press('Usar mi ubicación actual');
    expect(await screen.findByText(text)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Marcar en el mapa' })).toBeInTheDocument();
  });

  it('un navegador que no puede darla no enseña el botón', async () => {
    await openDelivery();
    expect(screen.queryByRole('button', { name: /mi ubicación/ })).toBeNull();
  });

  it('sin HTTPS tampoco: el navegador contestaría que el cliente no dio permiso', async () => {
    fakeGps(() => undefined);
    Object.defineProperty(window, 'isSecureContext', { configurable: true, value: false });
    await openDelivery();
    expect(screen.queryByRole('button', { name: /mi ubicación/ })).toBeNull();
  });
});

describe('una ubicación que llega tarde se ignora', () => {
  const work = { address: 'Trabajo 1', references: '', location: { lat: 32.52, lng: -117 } };

  /** Empieza a buscar la ubicación; `answer` la contesta cuando la prueba quiera, con ese margen de error. */
  async function startLocating(api: FakeOrdering = {}) {
    let answer: (accuracy: number) => void = () => undefined;
    fakeGps((found) => {
      answer = (accuracy) => {
        found(home.lat, home.lng, accuracy);
      };
    });
    const app = await openDelivery(api);
    await press('Usar mi ubicación actual');
    return {
      ...app,
      answer: async (accuracy: number) => {
        // `async`: la respuesta pasa por una promesa, y hay que darle su turno antes de revisar que no hizo nada.
        await act(async () => {
          answer(accuracy);
          await Promise.resolve();
        });
      },
    };
  }

  it('si ya eligió un domicilio guardado: se queda su punto', async () => {
    localStorage.setItem(ADDRESSES_KEY, JSON.stringify({ version: 1, addresses: [work] }));
    const { requests, answer } = await startLocating();
    await userEvent.click(screen.getByRole('radio', { name: 'Trabajo 1' }));
    await answer(12);
    await send('Enviar pedido · $139.00');
    await received();
    expect(bodies(requests, '/orders')[0]).toMatchObject({
      delivery: { address: 'Trabajo 1', location: work.location },
    });
  });

  it('si eligió uno guardado sin punto: no le pone el del celular', async () => {
    const noPoint = { ...work, location: null };
    localStorage.setItem(ADDRESSES_KEY, JSON.stringify({ version: 1, addresses: [noPoint] }));
    const { requests, answer } = await startLocating();
    await userEvent.click(screen.getByRole('radio', { name: 'Trabajo 1' }));
    await answer(12);
    expect(screen.getByRole('button', { name: 'Marcar en el mapa' })).toBeInTheDocument();
    expect(bodies(requests, '/delivery-quotes')).toEqual([]);
  });

  it('si ya abrió el mapa: ni lo reemplaza ni abre otro', async () => {
    const { requests, answer } = await startLocating();
    await press('Marcar en el mapa');
    await screen.findByRole('button', { name: 'Acercar el mapa' });
    await answer(12);
    await answer(1830);
    expect(map.opened).toHaveLength(1);
    expect(bodies(requests, '/delivery-quotes')).toEqual([]);
    await press('Volver sin marcar');
    // Un solo paso atrás regresa al checkout, listo para volver a preguntar.
    expect(await screen.findByRole('button', { name: 'Usar mi ubicación actual' })).toBeVisible();
  });

  it('si ya envió: no toca el pedido ni abre el mapa encima', async () => {
    const { requests, answer } = await startLocating({
      order: () => ({ status: 422, body: problem(422, 'PAYMENT_NOT_ACCEPTED') }),
    });
    await send('Enviar pedido · $70.00');
    await answer(1830);
    await waitFor(() => {
      expect(bodies(requests, '/orders')).toHaveLength(1);
    });
    expect(map.opened).toEqual([]);
    expect(screen.getByRole('button', { name: 'Marcar en el mapa' })).toBeInTheDocument();
  });
});

describe('el costo del envío', () => {
  it('demasiado lejos: lo explica y el pedido se manda con el envío por confirmar', async () => {
    const { requests } = await openDelivery({
      fee: () => ({ status: 200, body: deliveryQuote(null, { charged_km: 9 }) }),
    });
    await markOnMap();
    expect(await screen.findByText(/más lejos de lo que normalmente llevamos/)).toBeVisible();
    await send('Enviar pedido · $70.00');
    await received();
    expect(bodies(requests, '/orders')[0]).toMatchObject({
      delivery: { location: home, expected_fee_cents: null },
    });
  });

  it('se cotiza para el día elegido y dice cuando es la tarifa de lluvia', async () => {
    const { requests } = await openDelivery({
      fee: (request) => {
        const { date } = request.body as { date: string };
        return {
          status: 200,
          body: date === '2026-12-24' ? deliveryQuote(9600, { rate: 'rain' }) : deliveryQuote(6900),
        };
      },
    });
    await markOnMap();
    expect(await screen.findByText('Envío (8 km, tarifa de lluvia)')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('radio', { name: 'Sábado 26 de diciembre' }));
    expect(await screen.findByText('Envío (8 km)')).toBeInTheDocument();
    expect(bodies(requests, '/delivery-quotes')).toHaveLength(2);
  });

  it('cambió antes de enviar: no se crea, enseña el nuevo y solo se manda si lo acepta', async () => {
    const api: FakeOrdering = {
      order: () => ({
        status: 409,
        body: {
          ...problem(409, 'DELIVERY_FEE_CHANGED'),
          delivery_quote: deliveryQuote(9600, { rate: 'rain' }),
        },
      }),
    };
    const { requests } = await openDelivery(api);
    await markOnMap();
    await send('Enviar pedido · $139.00');
    expect(
      await screen.findByText(/El envío cambió: era de \$69\.00 y ahora es de \$96\.00/),
    ).toBeInTheDocument();
    api.order = created;
    await send('Enviar pedido · $166.00');
    await received();
    expect(
      bodies(requests, '/orders').map(
        (b) => (b as { delivery: { expected_fee_cents: number } }).delivery.expected_fee_cents,
      ),
    ).toEqual([6900, 9600]);
  });

  it('cambiaron el precio y el envío: los dos avisos, y se aceptan juntos', async () => {
    const api: FakeOrdering = {
      order: () => ({
        status: 409,
        body: {
          ...problem(409, 'PRICE_CHANGED'),
          quote: quote(8000),
          delivery_quote: deliveryQuote(9600),
        },
      }),
    };
    await openDelivery(api);
    await markOnMap();
    await send('Enviar pedido · $139.00');
    expect(await screen.findByText(/El envío cambió/)).toBeInTheDocument();
    expect(screen.getByText(/tu pedido era de \$70\.00 y ahora es de \$80\.00/)).toBeVisible();
    api.order = created;
    await send('Enviar pedido · $176.00');
    await received();
  });

  it('el aviso de que cambió se quita si el cliente elige otro domicilio', async () => {
    const api: FakeOrdering = {
      order: () => ({
        status: 409,
        body: { ...problem(409, 'DELIVERY_FEE_CHANGED'), delivery_quote: deliveryQuote(9600) },
      }),
    };
    await openDelivery(api);
    await markOnMap();
    await send('Enviar pedido · $139.00');
    await screen.findByText(/El envío cambió/);
    await markOnMap({ lat: 32.52, lng: -117 });
    await waitFor(() => {
      expect(screen.queryByText(/El envío cambió/)).toBeNull();
    });
  });

  it('si no se puede calcular, no detiene el pedido: el servidor dice cuánto es al enviarlo', async () => {
    const api: FakeOrdering = {
      fee: () => ({ status: 500, body: problem(500, 'INTERNAL_ERROR') }),
      order: () => ({
        status: 409,
        body: { ...problem(409, 'DELIVERY_FEE_CHANGED'), delivery_quote: deliveryQuote(6900) },
      }),
    };
    await openDelivery(api);
    await markOnMap();
    expect(await screen.findByText(/No pudimos calcular el envío/)).toBeInTheDocument();
    await send('Enviar pedido · $70.00');
    expect(await screen.findByText(/era por confirmar y ahora es de \$69\.00/)).toBeInTheDocument();
    api.order = created;
    await send('Enviar pedido · $139.00');
    await received();
  });

  it('sin respuesta, el envío guardado dice el total con el envío y conserva el punto si lo rechazan', async () => {
    const api: FakeOrdering = { order: () => 'offline' };
    const first = await openDelivery(api);
    await markOnMap();
    await send('Enviar pedido · $139.00');
    const sheet = await screen.findByRole('dialog', { name: 'Confirmar pedido' });
    await within(sheet).findByText('No sabemos si tu pedido llegó.');
    expect(within(sheet).getByText('$139.00')).toBeInTheDocument();
    first.unmount();
    api.order = () => ({
      status: 422,
      body: { ...problem(422, 'PAYMENT_NOT_ACCEPTED'), detail: 'Elige otra forma de pago.' },
    });
    renderApp(`/${page.slug}?paso=confirmar`, serveOrdering(page, api));
    await press('Reintentar envío');
    expect(await screen.findByText('Elige otra forma de pago.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Cambiar en el mapa' })).toBeInTheDocument();
    expect(await screen.findByText('Envío (8 km)')).toBeInTheDocument();
  });

  it('sin día elegido pide elegirlo en lugar de decir que queda por confirmar', async () => {
    const slots = thursdaySlots(page.branch.id);
    slots.modes = slots.modes.map((m) => ({ ...m, asap_available: false }));
    await openDelivery({ slots });
    await markOnMap();
    expect(await screen.findByText(/Elige para cuándo lo quieres y te decimos/)).toBeVisible();
  });
});

describe('recordar el domicilio en el dispositivo', () => {
  const remember = () =>
    screen.getByRole('switch', { name: /^Recordar este domicilio en este dispositivo/ });

  it('de fábrica no guarda nada', async () => {
    await openDelivery();
    expect(remember()).not.toBeChecked();
    await markOnMap();
    await send('Enviar pedido · $139.00');
    await received();
    expect(localStorage.getItem(ADDRESSES_KEY)).toBeNull();
    const everything = Object.keys(localStorage).map((key) => localStorage.getItem(key));
    expect(everything.join()).not.toMatch(/Inventada|32\.55/);
  });

  it('si lo pide, se guarda cuando la orden existe, sin nombre ni teléfono, y se puede usar y borrar', async () => {
    const api: FakeOrdering = {
      order: () => ({ status: 422, body: problem(422, 'PAYMENT_NOT_ACCEPTED') }),
    };
    const first = await openDelivery(api);
    await markOnMap();
    await userEvent.click(remember());
    await send('Enviar pedido · $139.00');
    await waitFor(() => {
      expect(bodies(first.requests, '/orders')).toHaveLength(1);
    });
    expect(localStorage.getItem(ADDRESSES_KEY)).toBeNull(); // La rechazaron.
    api.order = created;
    await send('Enviar pedido · $139.00');
    await received();
    expect(localStorage.getItem(ADDRESSES_KEY)).toContain('Calle Inventada 123');
    expect(localStorage.getItem(ADDRESSES_KEY)).not.toMatch(/prueba|3120000000/);
    first.unmount();

    // El siguiente pedido: lo elige y ya trae su punto. `openDelivery` escribe la misma dirección, pero sin punto.
    const second = await openDelivery({});
    expect(screen.getByRole('radio', { name: 'Otro domicilio' })).toBeChecked();
    await userEvent.click(screen.getByRole('radio', { name: 'Calle Inventada 123' }));
    expect(await screen.findByText('Envío (8 km)')).toBeInTheDocument();
    expect(screen.queryByRole('switch')).toBeNull(); // Ya está guardado: no hay nada que preguntar.
    await userEvent.click(screen.getByRole('radio', { name: 'Otro domicilio' }));
    expect(screen.getByRole('textbox', { name: 'Dirección' })).toHaveValue('');
    expect(screen.getByRole('button', { name: 'Marcar en el mapa' })).toBeInTheDocument();
    await press('Borrar domicilios guardados');
    expect(screen.queryByRole('radio', { name: 'Calle Inventada 123' })).toBeNull();
    expect(localStorage.getItem(ADDRESSES_KEY)).toBeNull();
    second.unmount();
  });

  it('pedir a uno guardado lo sube, para que no sea el que se olvida', async () => {
    const saved = ['Uno', 'Dos', 'Casa de siempre'].map((address) => ({
      address,
      references: '',
      location: home,
    }));
    localStorage.setItem(ADDRESSES_KEY, JSON.stringify({ version: 1, addresses: saved }));
    await openDelivery();
    await userEvent.click(screen.getByRole('radio', { name: 'Casa de siempre' }));
    await send('Enviar pedido · $139.00');
    await received();
    expect(localStorage.getItem(ADDRESSES_KEY)).toMatch(/Casa de siempre.*Uno.*Dos/);
  });
});
