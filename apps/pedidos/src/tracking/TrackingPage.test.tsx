// La página de seguimiento por el router (CU-003), con la respuesta real del servidor.

import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { savedTracking } from '../test/fixtures';
import { problem, renderApp, type FakeAnswer } from '../test/render-app';
import { TRACKING_REFRESH_MS, TRACKING_TIMEOUT_MS, type Tracking } from './api';

const token = `umr_${'a'.repeat(43)}`;
const ok = (change: Partial<Tracking> = {}): FakeAnswer => ({
  status: 200,
  body: { ...savedTracking, ...change },
});

/** Abre el enlace. `server.answer` se lee en cada petición: una prueba lo cambia a la mitad. */
function open(answer: FakeAnswer = ok()) {
  const server: { answer: FakeAnswer | Promise<FakeAnswer> } = { answer };
  const app = renderApp(`/seguimiento/${token}`, (path) =>
    path === `/v1/tracking/${token}`
      ? server.answer
      : { status: 404, body: problem(404, 'NOT_FOUND') },
  );
  const refresh = () => act(() => app.queryClient.refetchQueries({ queryKey: ['tracking'] }));
  return { ...app, server, refresh };
}

afterEach(() => {
  document.title = '';
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('la página de seguimiento', () => {
  it('enseña el folio, el estado, los pasos y lo que se pidió', async () => {
    open();
    expect(
      await screen.findByRole('heading', { level: 1, name: /CEN-20261202-001/ }),
    ).toBeInTheDocument();
    expect(screen.getByText('Taquería (ficticia)')).toBeInTheDocument();
    // El estado está en una región que el lector de pantalla vigila.
    expect(screen.getByText('El restaurante va a confirmar tu pedido.').parentElement).toHaveRole(
      'status',
    );
    const steps = within(screen.getByRole('list', { name: 'Pasos de tu pedido' }));
    expect(steps.getAllByRole('listitem').map((s) => s.textContent)).toEqual([
      'Recibido13:40',
      'En preparación',
      'En camino',
      'Entregado',
    ]);
    // El ícono también se lee: un paso no se distingue solo por su color.
    expect(steps.getAllByRole('img', { name: 'Hecho:' })).toHaveLength(1);
    expect(screen.getByText('1 × Combo taquero')).toBeInTheDocument();
    expect(document.title).toBe('Pedido CEN-20261202-001 · Taquería (ficticia)');
    // Sin facturación todavía no se ofrece (3.1), y sin página pública no hay menú que abrir.
    expect(screen.queryByText(/factura/i)).toBeNull();
    expect(screen.queryByRole('link', { name: 'Ver el menú' })).toBeNull();
    const chat = screen.getByRole('link', { name: 'Escribir por WhatsApp' });
    expect(decodeURIComponent(chat.getAttribute('href') ?? '')).toContain(
      'por mi pedido CEN-20261202-001',
    );
  });

  it('cambia sola con el estado y nunca regresa a uno anterior', async () => {
    const { server, refresh } = open(ok({ revision: 2, status: 'confirmed' }));
    expect(await screen.findByText('Tu pedido ya está confirmado.')).toBeInTheDocument();
    server.answer = ok({ revision: 3, status: 'preparing' });
    await refresh();
    expect(await screen.findByText('Tu pedido ya está en preparación.')).toBeInTheDocument();
    server.answer = ok({ revision: 2, status: 'confirmed' }); // Una respuesta que se atrasó.
    await refresh();
    expect(screen.getByText('Tu pedido ya está en preparación.')).toBeInTheDocument();
  });

  it('sin señal deja lo último que supo y lo dice; al volver, el aviso se quita', async () => {
    const { server, refresh } = open();
    await screen.findByText('1 × Combo taquero');
    server.answer = 'offline';
    await refresh();
    expect(await screen.findByText(/No pudimos actualizar tu pedido/)).toBeInTheDocument();
    expect(screen.getByText('1 × Combo taquero')).toBeInTheDocument();
    server.answer = ok();
    await refresh();
    await waitFor(() => {
      expect(screen.queryByText(/No pudimos actualizar tu pedido/)).toBeNull();
    });
  });

  it('una consulta que no responde se cancela: lo dice y vuelve a preguntar', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    // Los relojes falsos no mueven `AbortSignal.timeout`: aquí se hace con un `setTimeout`, que sí.
    vi.spyOn(AbortSignal, 'timeout').mockImplementation((ms) => {
      const controller = new AbortController();
      setTimeout(() => {
        controller.abort(new DOMException('Tardó demasiado', 'TimeoutError'));
      }, ms);
      return controller.signal;
    });
    const { server, requests } = open();
    await screen.findByText('1 × Combo taquero');
    server.answer = new Promise<never>(() => undefined);
    await act(() => vi.advanceTimersByTimeAsync(TRACKING_REFRESH_MS + TRACKING_TIMEOUT_MS));
    expect(await screen.findByText(/No pudimos actualizar tu pedido/)).toBeInTheDocument();
    const before = requests.length;
    server.answer = ok();
    await act(() => vi.advanceTimersByTimeAsync(TRACKING_REFRESH_MS));
    expect(requests.length).toBeGreaterThan(before);
    expect(screen.queryByText(/No pudimos actualizar tu pedido/)).toBeNull();
  });

  it('si el enlace vence con la página abierta, no promete volver a intentarlo', async () => {
    const { server, refresh } = open();
    await screen.findByText('1 × Combo taquero');
    server.answer = { status: 404, body: problem(404, 'NOT_FOUND') };
    await refresh();
    expect(await screen.findByText(/El enlace de este pedido ya venció/)).toBeInTheDocument();
    expect(screen.queryByText(/lo volvemos a intentar/)).toBeNull();
  });

  it('un enlace que no existe o ya venció lo dice', async () => {
    open({ status: 404, body: problem(404, 'NOT_FOUND') });
    expect(
      await screen.findByRole('heading', { name: 'No encontramos este pedido' }),
    ).toBeInTheDocument();
  });

  it('si no carga la primera vez, se puede reintentar', async () => {
    const { server } = open('offline');
    await screen.findByRole('heading', { name: 'No pudimos cargar tu pedido' });
    server.answer = ok();
    await userEvent.click(screen.getByRole('button', { name: 'Reintentar' }));
    expect(await screen.findByText('1 × Combo taquero')).toBeInTheDocument();
  });

  it('sin WhatsApp ofrece el teléfono, y con página pública, su menú', async () => {
    const branch = { ...savedTracking.branch, whatsapp_phone: null, phone: '3120000000' };
    open(ok({ branch: { ...branch, slug: 'tacos-del-centro' } }));
    expect(await screen.findByRole('link', { name: '3120000000' })).toHaveAttribute(
      'href',
      'tel:3120000000',
    );
    expect(screen.queryByRole('link', { name: /WhatsApp/ })).toBeNull();
    expect(screen.getByRole('link', { name: 'Ver el menú' })).toHaveAttribute(
      'href',
      '/tacos-del-centro',
    );
  });
});

describe('los datos para transferir', () => {
  it('copia la CLABE sin espacios, y dice si no pudo', async () => {
    const user = userEvent.setup(); // Pone un portapapeles falso.
    open(ok({ delivery_fee_cents: 6000, total_cents: 19000 }));
    expect(await screen.findByText(/^Transfiere \$190\.00/)).toBeInTheDocument();
    expect(screen.getByText('Titular de prueba')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Copiar CLABE' }));
    expect(await navigator.clipboard.readText()).toBe('000000123456789014');
    const copied = await screen.findByRole('button', { name: 'CLABE copiada' });
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('No'));
    await user.click(copied);
    expect(await screen.findByText(/No pudimos copiarla/)).toBeInTheDocument();
  });

  it('con el envío por confirmar pide esperar el total', async () => {
    open();
    expect(await screen.findByText(/Todavía no transfieras/)).toBeInTheDocument();
  });

  it('si la sucursal no ha puesto su cuenta, dice quién manda los datos', async () => {
    open(ok({ transfer_account: null }));
    expect(await screen.findByText(/te manda los datos para transferir/)).toBeInTheDocument();
  });

  it('a quien paga en efectivo no le enseña nada', async () => {
    open(ok({ payment: { method: 'cash', timing: 'on_receipt' }, transfer_account: null }));
    await screen.findByText('1 × Combo taquero');
    expect(screen.queryByText(/transferir/)).toBeNull();
  });
});
