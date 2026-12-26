// El seguimiento con la conexión de tiempo real (CU-003, ADR-0034): se entera al instante, deja de preguntar mientras está
// conectada y vuelve a preguntar si la conexión falla. Cómo se reconecta lo prueba `@umami/api-client`.

import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { savedTracking } from '../test/fixtures';
import { problem, renderApp, type FakeAnswer } from '../test/render-app';
import { TRACKING_REFRESH_MS, type Tracking } from './api';

const token = `umr_${'a'.repeat(43)}`;
const ok = (change: Partial<Tracking> = {}): FakeAnswer => ({
  status: 200,
  body: { ...savedTracking, ...change },
});

/** El WebSocket falso del navegador: la prueba hace de servidor. */
class FakeSocket {
  static opened: FakeSocket[] = [];
  onmessage: ((event: { data: string }) => void) | null = null;
  onclose: ((event: { code: number }) => void) | null = null;
  readonly sent: string[] = [];
  closed = false;
  constructor(readonly url: string) {
    FakeSocket.opened.push(this);
  }
  send(data: string) {
    this.sent.push(data);
  }
  close() {
    this.closed = true;
  }
  say(message: object) {
    act(() => {
      this.onmessage?.({ data: JSON.stringify(message) });
    });
  }
  cut() {
    act(() => {
      this.onclose?.({ code: 1006 });
    });
  }
}

const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

/** Abre el seguimiento con una API que da boletos. `server.answer` se cambia a la mitad. */
async function open(ticket?: () => FakeAnswer) {
  const server = { answer: ok() };
  const app = renderApp(
    `/seguimiento/${token}`,
    () => server.answer,
    ticket ?? (() => ({ status: 201, body: { ticket: 'umt_x', expires_at: savedTracking.now } })),
  );
  await screen.findByText('1 × Combo taquero');
  await pass(0);
  return { ...app, server };
}

/** Deja suscrita la conexión más nueva. */
async function goLive() {
  const socket = FakeSocket.opened.at(-1);
  if (socket === undefined) throw new Error('No se abrió ninguna conexión');
  socket.say({ type: 'hello', head_seq: null, heartbeat_seconds: 25 });
  socket.say({ type: 'subscribed', channels: [`tracking.${token}`], rejected: [] });
  await pass(0);
  return socket;
}

const changed = (revision: number) => ({
  type: 'tracking.updated',
  data: { status: 'preparing', revision },
});

beforeEach(() => {
  FakeSocket.opened = [];
  vi.stubGlobal('WebSocket', FakeSocket);
  vi.useFakeTimers({ shouldAdvanceTime: true });
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe('con conexión', () => {
  it('se suscribe a su pedido, enseña el cambio al instante y no pregunta cada 15 segundos', async () => {
    const { requests, server } = await open();
    const socket = await goLive();
    expect(socket.url).toBe('ws://localhost:3000/v1/realtime?ticket=umt_x');
    expect(JSON.parse(socket.sent[0] ?? '')).toEqual({
      type: 'subscribe',
      channels: [`tracking.${token}`],
    });

    let asked = requests.length;
    for (let i = 0; i < 4; i += 1) {
      await pass(TRACKING_REFRESH_MS);
      socket.say({ type: 'heartbeat', head_seq: null });
    }
    expect(requests).toHaveLength(asked);

    server.answer = ok({ status: 'preparing', revision: 2 });
    socket.say(changed(2));
    await pass(0);
    expect(await screen.findByText('Tu pedido ya está en preparación.')).toBeInTheDocument();

    asked = requests.length;
    socket.say(changed(2)); // El mismo aviso otra vez: ya lo tiene.
    await pass(0);
    expect(requests).toHaveLength(asked);
  });

  it('si la consulta del aviso falla, vuelve a preguntar hasta que pueda', async () => {
    const { server } = await open();
    const socket = await goLive();
    server.answer = 'offline';
    socket.say(changed(2));
    expect(await screen.findByText(/No pudimos actualizar tu pedido/)).toBeInTheDocument();
    server.answer = ok({ status: 'preparing', revision: 2 });
    await pass(TRACKING_REFRESH_MS);
    expect(await screen.findByText('Tu pedido ya está en preparación.')).toBeInTheDocument();
  });

  it('cuando el pedido termina, cierra la conexión', async () => {
    const { server } = await open();
    const socket = await goLive();
    server.answer = ok({ status: 'delivered', revision: 5 });
    socket.say(changed(5));
    expect(await screen.findByText(/Buen provecho/)).toBeInTheDocument();
    expect(socket.closed).toBe(true);
    await pass(10 * 60_000);
    expect(FakeSocket.opened).toHaveLength(1);
  });

  it('al salir de la página, cierra la conexión', async () => {
    const { unmount } = await open();
    const socket = await goLive();
    unmount();
    expect(socket.closed).toBe(true);
  });
});

describe('sin conexión', () => {
  it('si se corta, pregunta mientras vuelve, y al volver se pone al día', async () => {
    const { requests, server } = await open();
    const socket = await goLive();
    // Toda conexión nueva falla: el WebSocket está bloqueado.
    socket.cut();
    const asked = requests.length;
    await pass(TRACKING_REFRESH_MS);
    expect(requests.length).toBeGreaterThan(asked);

    server.answer = ok({ status: 'confirmed', revision: 2 }); // Cambió mientras estaba cortada.
    await goLive();
    expect(await screen.findByText('Tu pedido ya está confirmado.')).toBeInTheDocument();
  });

  it.each([
    ['el límite de boletos', 429],
    ['una falla del servidor', 500],
  ])('con %s sigue funcionando como antes', async (_, status) => {
    const { server } = await open(() => ({ status, body: problem(status, 'X') }));
    server.answer = ok({ status: 'preparing', revision: 2 });
    await pass(TRACKING_REFRESH_MS);
    expect(await screen.findByText('Tu pedido ya está en preparación.')).toBeInTheDocument();
    expect(FakeSocket.opened).toHaveLength(0);
  });
});
