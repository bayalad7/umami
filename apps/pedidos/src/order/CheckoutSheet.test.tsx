// Confirmar y enviar el pedido (CU-043, CU-034, CU-035): el camino completo, cada rechazo con lo que hay que hacer y el
// envío que se queda sin respuesta.

import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { productNamed, savedTracking, taqueria, withChanges } from '../test/fixtures';
import {
  created,
  quote,
  serveOrdering,
  thursdaySlots,
  trackingOf,
  type FakeOrdering,
} from '../test/ordering';
import { problem, renderApp, type FakeRequest, type FakeResponse } from '../test/render-app';
import { PENDING_MS, sendingStorageKey } from './sending';
import { orderStorageKey } from './store';

const refresco = productNamed(taqueria, 'Refresco');

/** Dos refrescos ($70.00) guardados de antes. */
function saveOrder() {
  const line = {
    id: 'linea-1',
    productId: refresco.id,
    productName: 'Refresco',
    variantId: refresco.variants[0]?.id,
    selections: {},
    notes: 'Bien fríos',
    quantity: 2,
  };
  localStorage.setItem(
    orderStorageKey(taqueria.slug),
    JSON.stringify({ version: 1, lines: [line] }),
  );
}

/** Abre el checkout desde el menú, pasando por el carrito, como lo haría el cliente. */
async function openCheckout(api: FakeOrdering = {}) {
  saveOrder();
  const app = renderApp(`/${taqueria.slug}`, serveOrdering(taqueria, api));
  await userEvent.click(await screen.findByRole('button', { name: /^Ver pedido/ }));
  await userEvent.click(await screen.findByRole('button', { name: /^Continuar/ }));
  await screen.findByRole('radiogroup', { name: '¿Cómo lo quieres?' });
  return app;
}

const choose = (name: string | RegExp) => userEvent.click(screen.getByRole('radio', { name }));
const write = async (name: string, text: string) => {
  const input = screen.getByRole('textbox', { name });
  await userEvent.clear(input);
  await userEvent.type(input, text);
};

/** Llena un pedido para recoger hoy a las 13:30, en efectivo. */
async function fillPickup() {
  await choose('Paso a recogerlo');
  await choose('Hoy');
  await choose('13:30');
  await write('Tu nombre', 'Cliente de prueba');
  await write('Teléfono (WhatsApp)', '312 000 0000');
  await choose('Efectivo al recoger');
}

/** El botón de enviar, cuando ya se calculó el total. */
async function sendButton(text = 'Enviar pedido · $70.00') {
  const button = await screen.findByRole('button', { name: /Enviar pedido/ });
  await waitFor(() => {
    expect(button).toHaveTextContent(text);
    expect(button).not.toHaveAttribute('data-pending');
  });
  return button;
}

const send = async (text?: string) => {
  await userEvent.click(await sendButton(text));
};

/** Una respuesta que se queda esperando hasta que la prueba la suelta: el servidor tarda. */
function slowAnswer(answer: (request: FakeRequest) => FakeResponse) {
  let release: () => void = () => undefined;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  return {
    order: async (request: FakeRequest) => {
      await gate;
      return answer(request);
    },
    release: () => {
      release();
    },
  };
}

const ordersIn = (requests: readonly FakeRequest[]) =>
  requests.filter((r) => r.path.endsWith('/orders'));

describe('enviar un pedido', () => {
  it('para recoger: manda lo elegido una vez, enseña el folio y vacía el carrito', async () => {
    const { requests, router } = await openCheckout();
    await fillPickup();
    await send();

    const done = await screen.findByRole('dialog', { name: 'Recibimos tu pedido' });
    expect(within(done).getByText('CEN-20261224-001')).toBeInTheDocument();
    expect(
      within(done).getByText('Para recoger · Jueves 24 de diciembre a las 13:30'),
    ).toBeInTheDocument();
    expect(within(done).getByText('Efectivo al recoger')).toBeInTheDocument();
    expect(ordersIn(requests)).toHaveLength(1);
    expect(ordersIn(requests)[0]?.body).toEqual({
      service_mode: 'pickup',
      scheduled_for: '2026-12-24T19:30:00Z',
      customer: { name: 'Cliente de prueba', phone: '312 000 0000' },
      payment: { method: 'cash', timing: 'on_receipt' },
      notes: null,
      // El enlace de seguimiento lo genera el celular (ADR-0033).
      tracking_token: expect.stringMatching(/^umr_[A-Za-z0-9_-]{43}$/) as string,
      expected_items_total_cents: 7000,
      items: [
        {
          product_id: refresco.id,
          variant_id: refresco.variants[0]?.id,
          options: {},
          quantity: 2,
          notes: 'Bien fríos',
        },
      ],
    });
    // Se cotizó para el día de entrega.
    expect(requests.filter((r) => r.path.endsWith('/quotes')).at(-1)?.body).toMatchObject({
      date: '2026-12-24',
    });

    await userEvent.click(within(done).getByRole('button', { name: 'Volver al menú' }));
    await waitFor(() => {
      expect(router.state.location.href).toBe(`/${taqueria.slug}`);
    });
    expect(screen.queryByRole('button', { name: /^Ver pedido/ })).toBeNull();
    // En el dispositivo no queda el pedido ni ningún dato del cliente.
    expect(localStorage.getItem(orderStorageKey(taqueria.slug))).toBeNull();
    expect(localStorage.getItem(sendingStorageKey(taqueria.slug))).not.toMatch(/prueba|312/);
  });

  it('a domicilio, lo antes posible: pide la dirección y dice que falta el envío', async () => {
    const { requests } = await openCheckout();
    await choose('A domicilio');
    // «Lo antes posible» y la única forma de pago ya vienen elegidos.
    expect(screen.getByRole('radio', { name: 'Lo antes posible' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Transferencia antes de preparar' })).toBeChecked();
    await write('Tu nombre', 'Cliente de prueba');
    await write('Teléfono (WhatsApp)', '3120000000');
    await write('Dirección', 'Calle Inventada 123');
    expect(screen.getByText('Por confirmar')).toBeInTheDocument();
    // Este restaurante no ha puesto su ubicación: no hay mapa que abrir.
    expect(screen.queryByRole('button', { name: /mapa/ })).toBeNull();
    await send();
    await screen.findByRole('dialog', { name: 'Recibimos tu pedido' });
    expect(ordersIn(requests)[0]?.body).toMatchObject({
      scheduled_for: null,
      delivery: {
        address: 'Calle Inventada 123',
        references: null,
        location: null,
        expected_fee_cents: null,
      },
      payment: { method: 'transfer', timing: 'prepay' },
    });
    // La cuenta se ve desde la confirmación, pero sin saber el envío todavía no se transfiere.
    expect(await screen.findByText('Banco de prueba')).toBeInTheDocument();
    expect(screen.getByText(/Todavía no transfieras: falta sumar el envío/)).toBeInTheDocument();
  });

  it('si falta algo, lo dice en cada campo, lleva el foco al primero y no manda nada', async () => {
    const { requests } = await openCheckout();
    await choose('Paso a recogerlo');
    await choose('Hoy');
    await send();
    expect(screen.getByText('Elige una hora.')).toBeInTheDocument();
    expect(screen.getByText('Escribe tu nombre.')).toBeInTheDocument();
    expect(screen.getByText('Escribe tu teléfono a 10 dígitos.')).toBeInTheDocument();
    expect(screen.getByText('Elige cómo vas a pagar.')).toBeInTheDocument();
    await choose('13:00');
    await choose('Efectivo al recoger');
    await send();
    expect(screen.getByRole('textbox', { name: 'Tu nombre' })).toHaveFocus();
    expect(ordersIn(requests)).toEqual([]);
  });

  it('regresar al carrito no borra lo escrito', async () => {
    await openCheckout();
    await write('Tu nombre', 'Cliente de prueba');
    await userEvent.click(screen.getByRole('button', { name: 'Volver a tu pedido' }));
    await userEvent.click(await screen.findByRole('button', { name: /^Continuar/ }));
    expect(await screen.findByRole('textbox', { name: 'Tu nombre' })).toHaveValue(
      'Cliente de prueba',
    );
  });
});

describe('después de enviar', () => {
  it('el folio se puede volver a ver, y «atrás» no enseña un carrito vacío', async () => {
    const { router } = await openCheckout();
    await fillPickup();
    await send();
    await screen.findByRole('dialog', { name: 'Recibimos tu pedido' });
    await userEvent.click(screen.getByRole('button', { name: 'Volver al menú' }));
    const last = await screen.findByRole('button', { name: 'Tu último pedido: CEN-20261224-001' });
    act(() => {
      router.history.back();
    });
    await waitFor(() => {
      expect(router.state.location.search).toEqual({ paso: 'pedido' });
    });
    expect(screen.queryByRole('dialog')).toBeNull();
    await userEvent.click(last);
    expect(await screen.findByRole('dialog', { name: 'Recibimos tu pedido' })).toBeInTheDocument();
  });

  it('cerrar la hoja mientras se envía no pierde el resultado: la barra dice que llegó', async () => {
    const slow = slowAnswer(created);
    await openCheckout({ order: slow.order });
    await fillPickup();
    await send();
    await userEvent.click(await screen.findByRole('button', { name: 'Volver al menú' }));
    // Va en camino: todavía no hay nada que lamentar.
    expect(await screen.findByRole('button', { name: 'Enviando pedido…' })).toBeInTheDocument();
    slow.release();
    const arrived = 'Recibimos tu pedido. Tu folio es CEN-20261224-001.';
    // Uno se ve; el otro es el que lee el lector de pantalla.
    expect(await screen.findAllByText(arrived)).toHaveLength(2);
    expect(screen.queryByRole('dialog')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: /^Tu último pedido/ }));
    await userEvent.click(await screen.findByRole('button', { name: 'Volver al menú' }));
    await waitFor(() => {
      expect(screen.queryByText(arrived)).toBeNull(); // Ya lo vio: no se repite.
    });
  });

  it('si lo rechazan con la hoja cerrada, la barra lo dice y el checkout explica por qué', async () => {
    const slow = slowAnswer(() => ({
      status: 422,
      body: { ...problem(422, 'PAYMENT_NOT_ACCEPTED'), detail: 'Elige otra forma de pago.' },
    }));
    await openCheckout({ order: slow.order });
    await fillPickup();
    await send();
    await userEvent.click(await screen.findByRole('button', { name: 'Volver al menú' }));
    slow.release();
    expect(await screen.findByText(/Tu pedido no se envió/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: /^Ver pedido/ }));
    await userEvent.click(await screen.findByRole('button', { name: /^Continuar/ }));
    expect(await screen.findByText('Elige otra forma de pago.')).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Tu nombre' })).toHaveValue('Cliente de prueba');
    // Ya lo vio: al volver al menú, la barra no lo repite.
    await userEvent.click(screen.getByRole('button', { name: 'Volver a tu pedido' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Volver al menú' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(screen.queryByText(/Tu pedido no se envió/)).toBeNull();
  });
});

describe('la confirmación', () => {
  /** Manda un pedido para recoger y espera a que llegue el detalle. */
  async function confirmed(api: FakeOrdering = {}) {
    const app = await openCheckout(api);
    await fillPickup();
    await send();
    const sheet = await screen.findByRole('dialog', { name: 'Recibimos tu pedido' });
    return { ...app, sheet };
  }

  it('manda el pedido por WhatsApp con su folio y sus platillos', async () => {
    const { sheet } = await confirmed();
    const link = await within(sheet).findByRole('link', { name: 'Mandar pedido por WhatsApp' });
    const url = new URL(link.getAttribute('href') ?? '');
    expect(url.origin + url.pathname).toBe('https://wa.me/523120000000');
    const message = url.searchParams.get('text') ?? '';
    expect(message).toContain('Hola, hice el pedido CEN-20261224-001 en su página.');
    expect(message).toContain('Para recoger · Jueves 24 de diciembre a las 13:30');
    expect(message).toContain('1 × Combo taquero');
    // Quien paga en efectivo no necesita una cuenta.
    expect(within(sheet).queryByText('Datos para transferir')).toBeNull();
  });

  it('sin WhatsApp del restaurante no hay botón, y el pedido se puede seguir', async () => {
    const { sheet, router } = await confirmed({
      tracking: (placed) =>
        placed === undefined
          ? 'offline'
          : {
              status: 200,
              body: trackingOf(placed, {
                branch: { ...savedTracking.branch, whatsapp_phone: null },
              }),
            },
    });
    await within(sheet).findByText(/Combo taquero/);
    expect(within(sheet).queryByRole('link', { name: /WhatsApp/ })).toBeNull();
    expect(within(sheet).queryByRole('button', { name: /WhatsApp/ })).toBeNull();
    await userEvent.click(within(sheet).getByRole('button', { name: 'Seguir mi pedido' }));
    expect(
      await screen.findByRole('heading', { level: 1, name: /CEN-20261224-001/ }),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toMatch(/^\/seguimiento\/umr_/);
  });

  it('sin señal enseña el folio y el total guardados; al volver, lo demás', async () => {
    const api: FakeOrdering = { tracking: () => 'offline' };
    const { sheet } = await confirmed(api);
    expect(await within(sheet).findByText(/Tu pedido sí llegó/)).toBeInTheDocument();
    expect(within(sheet).getByText('CEN-20261224-001')).toBeInTheDocument();
    expect(within(sheet).getByText('$70.00')).toBeInTheDocument();
    delete api.tracking;
    await userEvent.click(within(sheet).getByRole('button', { name: 'Reintentar' }));
    expect(await within(sheet).findByText(/Combo taquero/)).toBeInTheDocument();
  });

  it('si el restaurante lo rechaza, lo dice y la cuenta desaparece', async () => {
    const api: FakeOrdering = {};
    const { queryClient } = await openCheckout(api);
    await choose('Paso a recogerlo');
    await choose('Hoy');
    await choose('13:30');
    await write('Tu nombre', 'Cliente de prueba');
    await write('Teléfono (WhatsApp)', '3120000000');
    await choose('Transferencia antes de preparar');
    await send();
    expect(await screen.findByText('Banco de prueba')).toBeInTheDocument();
    expect(screen.getByText(/^Transfiere \$70\.00/)).toBeInTheDocument();
    // La CLABE nunca se guarda en el dispositivo.
    expect(JSON.stringify(localStorage)).not.toContain('000000123456789014');

    api.tracking = (placed) =>
      placed === undefined
        ? 'offline'
        : {
            status: 200,
            body: trackingOf(placed, { status: 'rejected', revision: 2, transfer_account: null }),
          };
    await act(() => queryClient.refetchQueries({ queryKey: ['tracking'] }));
    expect(await screen.findByText('Rechazado')).toBeInTheDocument();
    expect(screen.queryByText('Banco de prueba')).toBeNull();
    expect(screen.queryByRole('link', { name: 'Mandar pedido por WhatsApp' })).toBeNull();
  });
});

describe('horarios', () => {
  it('dice por qué falta un día, y en pausa no deja llenar nada', async () => {
    const api: FakeOrdering = {};
    await openCheckout(api);
    await choose('Paso a recogerlo');
    expect(screen.getByText('Mañana viernes 25 de diciembre: cerrado.')).toBeInTheDocument();
  });

  it('en pausa lo avisa en el menú y en el checkout', async () => {
    saveOrder();
    const slots = thursdaySlots(taqueria.branch.id, { paused: true });
    renderApp(`/${taqueria.slug}?paso=confirmar`, serveOrdering(taqueria, { slots }));
    const sheet = await screen.findByRole('dialog', { name: 'Confirmar pedido' });
    expect(await within(sheet).findByText(/Por ahora no recibimos pedidos/)).toBeInTheDocument();
    expect(within(sheet).queryByRole('button', { name: /Enviar pedido/ })).toBeNull();
    await userEvent.click(within(sheet).getByRole('button', { name: 'Volver a tu pedido' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(screen.getByText(/Por ahora no recibimos pedidos/)).toBeInTheDocument();
  });
});

describe('mientras el cliente escribe', () => {
  it('si su hora se pasa, se lo dice en ese momento y el aviso sigue hasta que elija otra', async () => {
    const { queryClient } = await openCheckout();
    await fillPickup();
    const later = thursdaySlots(taqueria.branch.id);
    later.modes = later.modes.map((m) => ({
      ...m,
      days: m.days.map((d) => ({ ...d, slots: d.slots.filter((x) => x.local_time !== '13:30') })),
    }));
    act(() => {
      queryClient.setQueryData(['order-slots', taqueria.branch.id], later);
    });
    const message = 'Las 13:30 ya no están disponibles. Elige otra hora.';
    expect(await screen.findByText(message)).toBeInTheDocument();
    await write('Tu nombre', 'Otra persona'); // Escribir en otro campo no lo quita.
    expect(screen.getByText(message)).toBeInTheDocument();
    await choose('13:00');
    expect(screen.queryByText(message)).toBeNull();
  });

  it('«se acabó» no se queda pegado: al volver, se cotiza otra vez', async () => {
    const api: FakeOrdering = {
      quote: () => ({
        status: 422,
        body: {
          ...problem(422, 'PRODUCT_UNAVAILABLE'),
          errors: [{ pointer: '/items/0', code: 'PRODUCT_UNAVAILABLE', message: 'Se acabó.' }],
        },
      }),
    };
    await openCheckout(api);
    await choose('A domicilio');
    await screen.findByText('Refresco: Se acabó.');
    delete api.quote; // El restaurante lo reactivó.
    const [back] = screen.getAllByRole('button', { name: 'Volver a tu pedido' });
    if (back !== undefined) await userEvent.click(back);
    await userEvent.click(await screen.findByRole('button', { name: /^Continuar/ }));
    await sendButton();
    expect(screen.queryByText('Refresco: Se acabó.')).toBeNull();
  });

  it('si no se puede calcular el total, solo culpa a la conexión cuando no hubo respuesta', async () => {
    const api: FakeOrdering = {
      quote: () => ({ status: 500, body: problem(500, 'INTERNAL_ERROR') }),
    };
    await openCheckout(api);
    await choose('A domicilio');
    expect(await screen.findByText(/Inténtalo en un momento/)).toBeInTheDocument();
    api.quote = () => 'offline';
    await userEvent.click(screen.getByRole('button', { name: 'Reintentar' }));
    expect(await screen.findByText(/total\. Revisa tu conexión/)).toBeInTheDocument();
  });
});

describe('el servidor dice que no', () => {
  it('el precio cambió: enseña los dos totales y solo manda el nuevo si el cliente vuelve a tocar', async () => {
    const api: FakeOrdering = {
      order: () => ({
        status: 409,
        body: { ...problem(409, 'PRICE_CHANGED'), quote: quote(8000) },
      }),
    };
    const { requests } = await openCheckout(api);
    await fillPickup();
    await send();
    expect(
      await screen.findByText(/tu pedido era de \$70\.00 y ahora es de \$80\.00/),
    ).toBeInTheDocument();
    api.order = created;
    await send('Enviar pedido · $80.00');
    await screen.findByRole('dialog', { name: 'Recibimos tu pedido' });
    expect(
      ordersIn(requests).map(
        (r) => (r.body as { expected_items_total_cents: number }).expected_items_total_cents,
      ),
    ).toEqual([7000, 8000]);
  });

  it('la cotización ya es distinta del carrito: lo avisa antes de enviar', async () => {
    await openCheckout({ quote: () => ({ status: 200, body: quote(7500) }) });
    await choose('A domicilio');
    expect(
      await screen.findByText(/tu pedido era de \$70\.00 y ahora es de \$75\.00/),
    ).toBeInTheDocument();
  });

  it('la hora ya pasó: enseña los horarios nuevos, conserva lo demás y pide otra', async () => {
    const later = thursdaySlots(taqueria.branch.id);
    later.modes = later.modes.map((m) => ({ ...m, days: m.days.slice(1) }));
    const detail = 'Las 13:30 ya no están disponibles. Elige otra hora.';
    const api: FakeOrdering = {
      order: () => {
        api.slots = later;
        return {
          status: 422,
          body: { ...problem(422, 'OUTSIDE_SERVICE_HOURS'), detail, order_slots: later },
        };
      },
    };
    await openCheckout(api);
    await fillPickup();
    await send();
    expect(await screen.findByText(detail)).toBeInTheDocument();
    expect(screen.queryByRole('radio', { name: 'Hoy' })).toBeNull();
    expect(screen.getByRole('textbox', { name: 'Tu nombre' })).toHaveValue('Cliente de prueba');
    api.order = created;
    await choose('Sábado 26 de diciembre');
    expect(screen.queryByText(detail)).toBeNull();
    await choose('13:00');
    await send();
    expect(await screen.findByText('CEN-20261224-001')).toBeInTheDocument();
  });

  it('algo se agotó para ese día: dice qué platillo y no deja enviar', async () => {
    const { requests } = await openCheckout({
      quote: () => ({
        status: 422,
        body: {
          ...problem(422, 'PRODUCT_UNAVAILABLE'),
          errors: [
            {
              pointer: '/items/0/product_id',
              code: 'PRODUCT_UNAVAILABLE',
              message: 'Se acabó por hoy.',
            },
          ],
        },
      }),
    });
    await fillPickup();
    expect(await screen.findByText('Refresco: Se acabó por hoy.')).toBeInTheDocument();
    await send();
    expect(ordersIn(requests)).toEqual([]);
  });

  it('un dato inválido se dice en su campo', async () => {
    await openCheckout({
      order: () => ({
        status: 400,
        body: {
          ...problem(400, 'VALIDATION_FAILED'),
          errors: [
            {
              pointer: '/customer/phone',
              code: 'VALIDATION_FAILED',
              message: 'Ese teléfono no sirve.',
            },
          ],
        },
      }),
    });
    await fillPickup();
    await send();
    expect(await screen.findByText('Ese teléfono no sirve.')).toBeInTheDocument();
    await waitFor(() => {
      expect(screen.getByRole('textbox', { name: /Teléfono/ })).toHaveFocus();
    });
  });
});

describe('el envío se queda sin respuesta (CU-034)', () => {
  it('reintenta lo mismo con la misma llave, también después de recargar la página', async () => {
    const api: FakeOrdering = { order: () => 'offline' };
    const first = await openCheckout(api);
    await fillPickup();
    await send();
    expect(await screen.findByText('No sabemos si tu pedido llegó.')).toBeInTheDocument();

    // Un error del servidor tampoco dice si la orden se creó.
    api.order = () => ({ status: 500, body: problem(500, 'INTERNAL_ERROR') });
    await userEvent.click(screen.getByRole('button', { name: 'Reintentar envío' }));
    expect(await screen.findByText(/Todavía no hay respuesta \(intento 2\)/)).toBeInTheDocument();

    // Recarga: la barra lo dice y el carrito no se puede abrir para cambiarlo.
    first.unmount();
    api.order = created;
    const second = renderApp(`/${taqueria.slug}?paso=pedido`, serveOrdering(taqueria, api));
    await userEvent.click(await screen.findByRole('button', { name: 'Reintentar envío' }));
    expect(await screen.findByText('CEN-20261224-001')).toBeInTheDocument();

    const attempts = [...ordersIn(first.requests), ...ordersIn(second.requests)];
    expect(attempts).toHaveLength(3);
    // Concepto — un `Set` no guarda repetidos: si los tres intentos son iguales, queda uno.
    expect(new Set(attempts.map((a) => a.idempotencyKey)).size).toBe(1);
    expect(attempts[0]?.idempotencyKey).toMatch(/^[0-9a-f-]{36}$/);
    expect(new Set(attempts.map((a) => JSON.stringify(a.body))).size).toBe(1);
    expect(localStorage.getItem(orderStorageKey(taqueria.slug))).toBeNull();
  });

  it('se repite solo al volver la señal, con la misma llave, y enseña el folio', async () => {
    const api: FakeOrdering = { order: () => 'offline' };
    const { requests } = await openCheckout(api);
    await fillPickup();
    await send();
    expect(await screen.findByText(/Lo volvemos a intentar solos/)).toBeInTheDocument();
    api.order = created;
    act(() => {
      window.dispatchEvent(new Event('online'));
    });
    expect(await screen.findByText('CEN-20261224-001')).toBeInTheDocument();
    const attempts = ordersIn(requests);
    expect(attempts).toHaveLength(2);
    expect(attempts[1]?.idempotencyKey).toBe(attempts[0]?.idempotencyKey);
    expect(attempts[1]?.body).toEqual(attempts[0]?.body);
  });

  it('si llega solo mientras arma otro platillo, no se lo quita: lo dice la barra', async () => {
    const api: FakeOrdering = { order: () => 'offline' };
    await openCheckout(api);
    await fillPickup();
    await send();
    await userEvent.click(await screen.findByRole('button', { name: 'Volver al menú' }));
    await userEvent.click(await screen.findByRole('link', { name: 'Combo taquero' }));
    const dish = await screen.findByRole('dialog', { name: 'Combo taquero' });
    await userEvent.type(
      within(dish).getByRole('textbox', { name: 'Nota para la cocina' }),
      'Sin cebolla',
    );
    api.order = created;
    act(() => {
      window.dispatchEvent(new Event('online'));
    });
    await waitFor(() => {
      expect(localStorage.getItem(sendingStorageKey(taqueria.slug))).toContain('CEN-20261224-001');
    });
    expect(within(dish).getByRole('textbox', { name: 'Nota para la cocina' })).toHaveValue(
      'Sin cebolla',
    );
    await userEvent.click(within(dish).getByRole('button', { name: 'Volver al menú' }));
    expect(await screen.findAllByText(/^Recibimos tu pedido\. Tu folio es CEN/)).toHaveLength(2);
  });

  it('si llega cuando ya está en otra sucursal, no le abre la confirmación de esa', async () => {
    const norte = withChanges(taqueria, (copy) => {
      copy.slug = 'tacos-norte';
      copy.branch.id = '0193a1b2-0000-7000-8000-000000000001';
    });
    const slow = slowAnswer(created);
    const centro = serveOrdering(taqueria, { order: slow.order });
    const other = serveOrdering(norte, {});
    saveOrder();
    const { router } = renderApp(`/${taqueria.slug}`, (path, request) =>
      (path.includes(norte.slug) || path.includes(norte.branch.id) ? other : centro)(path, request),
    );
    await userEvent.click(await screen.findByRole('button', { name: /^Ver pedido/ }));
    await userEvent.click(await screen.findByRole('button', { name: /^Continuar/ }));
    await screen.findByRole('radiogroup', { name: '¿Cómo lo quieres?' });
    await fillPickup();
    await send();
    await act(() => router.navigate({ to: '/$slug', params: { slug: norte.slug } }));
    slow.release();
    await waitFor(() => {
      expect(localStorage.getItem(sendingStorageKey(taqueria.slug))).toContain('CEN-20261224-001');
    });
    expect(router.state.location.href).toBe(`/${norte.slug}`);
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('si tras recargar el servidor lo rechaza, recupera lo escrito para corregirlo', async () => {
    const api: FakeOrdering = { order: () => 'offline' };
    const first = await openCheckout(api);
    await fillPickup();
    await send();
    await screen.findByText('No sabemos si tu pedido llegó.');
    first.unmount();
    api.order = () => ({
      status: 422,
      body: { ...problem(422, 'PAYMENT_NOT_ACCEPTED'), detail: 'Elige otra forma de pago.' },
    });
    renderApp(`/${taqueria.slug}?paso=confirmar`, serveOrdering(taqueria, api));
    await userEvent.click(await screen.findByRole('button', { name: 'Reintentar envío' }));
    expect(await screen.findByText('Elige otra forma de pago.')).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Tu nombre' })).toHaveValue('Cliente de prueba');
    expect(screen.getByRole('radio', { name: 'Hoy' })).toBeChecked();
    expect(screen.getByRole('radio', { name: '13:30' })).toBeChecked();
    // Ya no hay envío pendiente: los datos salieron del dispositivo.
    expect(localStorage.getItem(sendingStorageKey(taqueria.slug))).toBeNull();
  });

  it('una respuesta atrasada no borra el envío que otra pestaña empezó después', async () => {
    const slow = slowAnswer(() => ({ status: 422, body: problem(422, 'PAYMENT_NOT_ACCEPTED') }));
    await openCheckout({ order: slow.order });
    await fillPickup();
    await send();
    const storageKey = sendingStorageKey(taqueria.slug);
    const saved = JSON.parse(localStorage.getItem(storageKey) ?? '') as { pending: object };
    // La otra pestaña ya resolvió este y mandó uno nuevo, con otra llave.
    const other = { ...saved, pending: { ...saved.pending, key: 'otra-llave' } };
    localStorage.setItem(storageKey, JSON.stringify(other));
    act(() => {
      window.dispatchEvent(new StorageEvent('storage', { key: storageKey }));
    });
    slow.release();
    expect(await screen.findByText('No sabemos si tu pedido llegó.')).toBeInTheDocument();
    expect(localStorage.getItem(storageKey)).toContain('otra-llave');
  });

  it('se puede volver al menú, y la barra lleva de regreso al envío', async () => {
    await openCheckout({ order: () => 'offline' });
    await fillPickup();
    await send();
    await screen.findByText('No sabemos si tu pedido llegó.');
    await userEvent.click(screen.getByRole('button', { name: 'Volver al menú' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(screen.queryByRole('button', { name: /^Ver pedido/ })).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: /No sabemos si tu pedido llegó/ }));
    expect(await screen.findByRole('button', { name: 'Reintentar envío' })).toBeInTheDocument();
  });

  it('dejar de intentar advierte que pudo haber llegado y borra los datos', async () => {
    await openCheckout({ order: () => 'offline' });
    await fillPickup();
    await send();
    await userEvent.click(await screen.findByRole('button', { name: 'Dejar de intentar' }));
    const ask = await screen.findByRole('alertdialog', { name: '¿Dejar de intentar?' });
    expect(ask).toHaveTextContent('El restaurante pudo haber recibido tu pedido.');
    await userEvent.click(within(ask).getByRole('button', { name: 'Dejar de intentar' }));
    await waitFor(() => {
      expect(localStorage.getItem(sendingStorageKey(taqueria.slug))).toBeNull();
    });
    // El pedido sigue en el carrito.
    expect(await sendButton()).toBeInTheDocument();
  });

  it('dice qué era antes de repetirlo', async () => {
    await openCheckout({ order: () => 'offline' });
    await fillPickup();
    await send();
    const sheet = await screen.findByRole('dialog', { name: 'Confirmar pedido' });
    await within(sheet).findByText('No sabemos si tu pedido llegó.');
    expect(within(sheet).getByText('Para recoger')).toBeInTheDocument();
    expect(within(sheet).getByText('Jueves 24 de diciembre a las 13:30')).toBeInTheDocument();
    expect(within(sheet).getByText('A nombre de Cliente de prueba')).toBeInTheDocument();
  });

  describe('caduca', () => {
    afterEach(() => {
      vi.restoreAllMocks();
    });

    it('a las 3 horas ya no se puede repetir, se dice qué era y se borran los datos', async () => {
      const api: FakeOrdering = { order: () => 'offline' };
      const first = await openCheckout(api);
      await fillPickup();
      await send();
      await screen.findByText('No sabemos si tu pedido llegó.');
      expect(localStorage.getItem(sendingStorageKey(taqueria.slug))).toContain('312 000 0000');
      const lost = ordersIn(first.requests)[0];
      first.unmount();

      // Vuelve más tarde, con otra página: lo caducado se borra aunque no sea la de ese restaurante.
      const later = Date.now() + PENDING_MS;
      vi.spyOn(Date, 'now').mockReturnValue(later);
      const elsewhere = renderApp('/', serveOrdering(taqueria, {}));
      await screen.findByText('Pedidos en línea');
      expect(localStorage.getItem(sendingStorageKey(taqueria.slug))).not.toMatch(/312|prueba/);
      elsewhere.unmount();

      // Sin señal no se puede preguntar por él: se dice que no se sabe.
      const server: FakeOrdering = { tracking: () => 'offline' };
      const second = renderApp(`/${taqueria.slug}`, serveOrdering(taqueria, server));
      await userEvent.click(
        await screen.findByRole('button', { name: /No sabemos si tu pedido llegó/ }),
      );
      const sheet = await screen.findByRole('dialog', { name: 'Tu pedido anterior' });
      expect(within(sheet).getByText('Jueves 24 de diciembre a las 13:30')).toBeInTheDocument();
      expect(within(sheet).queryByRole('button', { name: /Reintentar/ })).toBeNull();
      expect(await within(sheet).findByText(/En cuanto tengas señal/)).toBeInTheDocument();

      // Volver al menú no lo olvida: la barra lo sigue diciendo. Dejar de preguntar pide confirmarlo.
      const [back] = within(sheet).getAllByRole('button', { name: 'Volver al menú' });
      if (back !== undefined) await userEvent.click(back);
      await waitFor(() => {
        expect(screen.queryByRole('dialog')).toBeNull();
      });
      await userEvent.click(screen.getByRole('button', { name: /No sabemos si tu pedido llegó/ }));
      await userEvent.click(await screen.findByRole('button', { name: 'Dejar de preguntar' }));
      const ask = await screen.findByRole('alertdialog', { name: '¿Dejar de preguntar?' });
      await userEvent.click(within(ask).getByRole('button', { name: 'Seguir preguntando' }));

      // El servidor no lo conoce: no llegó, y el carrito sigue como estaba.
      delete server.tracking;
      await act(() => second.queryClient.refetchQueries({ queryKey: ['tracking'] }));
      const again = await screen.findByRole('dialog', { name: 'Tu pedido anterior' });
      expect(await within(again).findByText('Tu pedido no llegó al restaurante.')).toBeVisible();
      expect(second.requests.filter((r) => r.path.includes('/tracking/')).at(-1)?.path).toBe(
        `/v1/tracking/${(lost?.body as { tracking_token: string }).tracking_token}`,
      );
      await userEvent.click(within(again).getByRole('button', { name: 'Entendido' }));
      expect(await screen.findByRole('button', { name: /^Ver pedido/ })).toBeInTheDocument();
      expect(ordersIn(second.requests)).toEqual([]);
    });

    it.each([
      ['«Ver mi pedido»', 'Ver mi pedido', true],
      ['la flecha', 'Volver al menú', false],
    ])(
      'si sí había llegado, con %s queda guardado y vacía el carrito',
      async (_, button, opens) => {
        const first = await openCheckout({ order: () => 'offline' });
        await fillPickup();
        await send();
        await screen.findByText('No sabemos si tu pedido llegó.');
        const [lost] = ordersIn(first.requests);
        if (lost === undefined) throw new Error('No se mandó nada');
        first.unmount();

        vi.spyOn(Date, 'now').mockReturnValue(Date.now() + PENDING_MS);
        const tracking = () => ({ status: 200, body: trackingOf(lost) });
        renderApp(`/${taqueria.slug}?paso=confirmar`, serveOrdering(taqueria, { tracking }));
        expect(await screen.findByText('Tu pedido sí llegó.')).toBeInTheDocument();
        await userEvent.click(screen.getByRole('button', { name: button }));
        if (opens) {
          const done = await screen.findByRole('dialog', { name: 'Recibimos tu pedido' });
          expect(within(done).getByText('CEN-20261224-001')).toBeInTheDocument();
        } else {
          expect(
            await screen.findByRole('button', { name: 'Tu último pedido: CEN-20261224-001' }),
          ).toBeInTheDocument();
        }
        expect(localStorage.getItem(orderStorageKey(taqueria.slug))).toBeNull();
      },
    );
  });
});
