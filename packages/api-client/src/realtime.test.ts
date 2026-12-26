// La conexión de tiempo real con un WebSocket falso y el reloj en manos de la prueba (ADR-0034): qué manda, qué entrega y
// cómo se recupera. Que el servidor cumpla su parte lo prueban las pruebas de Go, con conexiones de verdad.

import { readFileSync } from 'node:fs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  RECONNECT_WAITS_MS,
  openRealtime,
  realtimeUrl,
  type RealtimeOptions,
  type RealtimeState,
  type WebSocketLike,
} from './realtime';

/** Un WebSocket falso: guarda lo que manda la app y deja que la prueba haga de servidor. */
class FakeSocket implements WebSocketLike {
  onmessage: WebSocketLike['onmessage'] = null;
  onclose: WebSocketLike['onclose'] = null;
  readonly sent: unknown[] = [];
  closed = false;
  constructor(readonly url: string) {}
  send(data: string) {
    this.sent.push(JSON.parse(data));
  }
  close() {
    this.closed = true;
  }
  /** El servidor manda un mensaje. */
  say(message: object) {
    this.onmessage?.({ data: JSON.stringify(message) });
  }
  /** El servidor cierra, o la red se corta (1006). */
  cut(code = 1006) {
    this.onclose?.({ code });
  }
}

const CHANNEL = 'branch.b.orders';
const hello = (head: number | null) => ({ type: 'hello', head_seq: head, heartbeat_seconds: 25 });
const subscribed = (channels = [CHANNEL], rejected: object[] = []) => ({
  type: 'subscribed',
  channels,
  rejected,
});
const event = (seq: number) => ({ type: 'order.received', seq, data: { folio: String(seq) } });

/** Abre una conexión y regresa lo que se necesita para seguirla. */
function open(change: Partial<RealtimeOptions> = {}) {
  const sockets: FakeSocket[] = [];
  const states: RealtimeState[] = [];
  const events: unknown[] = [];
  const onSync = vi.fn();
  let tickets = 0;
  const connection = openRealtime({
    url: 'wss://umami.test/v1/realtime',
    getTicket: () => Promise.resolve(`umt_${String((tickets += 1))}`),
    channels: [CHANNEL],
    onEvent: (e) => events.push('seq' in e ? e.seq : e.data),
    onSync,
    onState: (s) => states.push(s),
    createSocket: (url) => {
      const socket = new FakeSocket(url);
      sockets.push(socket);
      return socket;
    },
    ...change,
  });
  /** El socket más nuevo, cuando ya se pidió su boleto. */
  const latest = async () => {
    await vi.advanceTimersByTimeAsync(0);
    const socket = sockets.at(-1);
    if (socket === undefined) throw new Error('Todavía no se abre ninguno');
    return socket;
  };
  return { connection, sockets, states, events, onSync, latest };
}

/** Abre y deja suscrita a una pantalla del personal, con el servidor en el evento 10. */
async function live(change: Partial<RealtimeOptions> = {}) {
  const app = open(change);
  const socket = await app.latest();
  socket.say(hello(10));
  socket.say(subscribed());
  return { ...app, socket };
}

beforeEach(() => {
  vi.useFakeTimers();
  vi.spyOn(Math, 'random').mockReturnValue(1); // Las esperas son las completas.
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('la primera vez', () => {
  it('se suscribe sin pedir lo anterior, y pide el estado cuando ya está escuchando', async () => {
    const app = open();
    const socket = await app.latest();
    expect(socket.url).toBe('wss://umami.test/v1/realtime?ticket=umt_1');
    expect(socket.sent).toEqual([]); // Espera el saludo.
    socket.say(hello(10));
    expect(socket.sent).toEqual([{ type: 'subscribe', channels: [CHANNEL] }]);
    expect(app.onSync).not.toHaveBeenCalled();
    socket.say(subscribed());
    expect(app.onSync).toHaveBeenCalledTimes(1);
    socket.say(event(11));
    expect(app.events).toEqual([11]);
    expect(app.states.map((s) => s.status)).toEqual(['connecting', 'live']);
  });

  it('la dirección sale de la de la API', () => {
    expect(realtimeUrl('https://pedidos.example')).toBe('wss://pedidos.example/v1/realtime');
    expect(realtimeUrl('http://127.0.0.1:8090')).toBe('ws://127.0.0.1:8090/v1/realtime');
  });
});

describe('cuando se corta', () => {
  it('vuelve con otro boleto, dice cuál fue el último y no repite ninguno', async () => {
    const { socket, latest, events, onSync } = await live();
    socket.say(event(11));
    socket.say(event(14));
    socket.cut();
    await vi.advanceTimersByTimeAsync(RECONNECT_WAITS_MS[0]);
    const next = await latest();
    expect(next.url).toMatch(/umt_2$/);
    next.say(hello(20));
    expect(next.sent).toEqual([{ type: 'subscribe', channels: [CHANNEL], since_seq: 14 }]);
    next.say(subscribed());
    for (const seq of [14, 15, 18]) next.say({ ...event(seq), replayed: true });
    next.say(event(21));
    expect(events).toEqual([11, 14, 15, 18, 21]);
    expect(onSync).toHaveBeenCalledTimes(1); // No hizo falta pedir todo otra vez.
  });

  it('un latido adelanta desde dónde reanudar, y lo que llegó antes de suscribirse no se pierde', async () => {
    const { socket, latest } = await live();
    socket.say({ type: 'heartbeat', head_seq: 40 });
    socket.cut();
    await vi.advanceTimersByTimeAsync(RECONNECT_WAITS_MS[0]);
    const next = await latest();
    // Se corta otra vez después del saludo, sin haber quedado suscrita: el número del saludo no cuenta.
    next.say(hello(90));
    next.cut();
    await vi.advanceTimersByTimeAsync(RECONNECT_WAITS_MS[1]);
    const third = await latest();
    third.say(hello(95));
    expect(third.sent).toEqual([{ type: 'subscribe', channels: [CHANNEL], since_seq: 40 }]);
  });

  it('un latido que llega antes de quedar suscrita no hace descartar lo reenviado', async () => {
    const { socket, latest, events } = await live();
    socket.cut();
    await vi.advanceTimersByTimeAsync(RECONNECT_WAITS_MS[0]);
    const next = await latest();
    next.say(hello(12));
    next.say({ type: 'heartbeat', head_seq: 12 }); // El servidor todavía no lee `subscribe`.
    next.say(subscribed());
    next.say(event(11));
    next.say(event(12));
    expect(events).toEqual([11, 12]);
  });

  it('si faltaron demasiados, pide el estado completo y sigue desde ahí', async () => {
    const { socket, onSync, events } = await live();
    socket.say({ type: 'resync_required', reason: 'gap_too_large', head_seq: 5000 });
    expect(onSync).toHaveBeenCalledTimes(2);
    socket.say(event(4999)); // Ya viene en lo que se acaba de pedir.
    socket.say(event(5001));
    expect(events).toEqual([5001]);
  });

  it('espera cada vez más, y al quedar suscrita vuelve a empezar la cuenta', async () => {
    const { socket, sockets, latest } = await live();
    socket.cut();
    for (const [i, wait] of [...RECONNECT_WAITS_MS, 30_000].entries()) {
      await vi.advanceTimersByTimeAsync(wait - 1);
      expect(sockets).toHaveLength(i + 1);
      await vi.advanceTimersByTimeAsync(1);
      expect(sockets).toHaveLength(i + 2);
      sockets.at(-1)?.cut(1001);
    }
    await vi.advanceTimersByTimeAsync(30_000);
    const back = await latest();
    back.say(hello(10));
    back.say(subscribed());
    back.cut();
    const before = sockets.length;
    await vi.advanceTimersByTimeAsync(RECONNECT_WAITS_MS[0]);
    expect(sockets).toHaveLength(before + 1);
  });

  it('las esperas varían, para que cien pantallas no vuelvan a la vez', async () => {
    vi.mocked(Math.random).mockReturnValue(0);
    const { socket, sockets } = await live();
    socket.cut();
    await vi.advanceTimersByTimeAsync(RECONNECT_WAITS_MS[0] / 2);
    expect(sockets).toHaveLength(2);
  });

  it('sin boleto por falta de red, lo intenta más tarde', async () => {
    let offline = true;
    const app = open({
      getTicket: () =>
        offline ? Promise.reject(new TypeError('sin red')) : Promise.resolve('umt_x'),
    });
    await vi.advanceTimersByTimeAsync(0);
    expect(app.states.at(-1)).toEqual({ status: 'waiting' });
    offline = false;
    await vi.advanceTimersByTimeAsync(RECONNECT_WAITS_MS[0]);
    expect(app.sockets).toHaveLength(1);
  });
});

describe('cuando la red se cae sin avisar', () => {
  it('dos latidos sin nada y se reconecta; con latidos, no', async () => {
    const { socket, sockets, states } = await live();
    for (let i = 0; i < 4; i += 1) {
      await vi.advanceTimersByTimeAsync(25_000);
      socket.say({ type: 'heartbeat', head_seq: 10 });
    }
    expect(states.at(-1)).toEqual({ status: 'live' });
    await vi.advanceTimersByTimeAsync(50_000);
    expect(socket.closed).toBe(true);
    expect(states.at(-1)).toEqual({ status: 'waiting' });
    await vi.advanceTimersByTimeAsync(RECONNECT_WAITS_MS[0]);
    expect(sockets).toHaveLength(2);
  });

  it('un servidor que abre y no saluda no la deja esperando', async () => {
    const { sockets, latest } = open();
    await latest();
    await vi.advanceTimersByTimeAsync(10_000 + RECONNECT_WAITS_MS[0]);
    expect(sockets).toHaveLength(2);
  });

  it('wake: si esperaba, intenta ya; si está viva, la deja; si lleva mucho callada, la cambia', async () => {
    const { connection, socket, sockets, latest } = await live();
    connection.wake();
    expect(sockets).toHaveLength(1);
    socket.cut();
    connection.wake();
    const next = await latest();
    expect(sockets).toHaveLength(2);
    next.say(hello(10));
    next.say(subscribed());
    // El celular durmió una hora: pasó el tiempo, pero no corrió ningún temporizador.
    vi.setSystemTime(Date.now() + 3_600_000);
    connection.wake();
    await latest();
    expect(next.closed).toBe(true);
    expect(sockets).toHaveLength(3);
  });
});

describe('cuando termina', () => {
  it.each([
    [
      'la sesión se cerró',
      (s: FakeSocket) => {
        s.say({ type: 'session_ended', reason: 'device_revoked' });
      },
      'device_revoked',
    ],
    [
      'el servidor se despide (1000)',
      (s: FakeSocket) => {
        s.cut(1000);
      },
      null,
    ],
    [
      'la app mandó algo mal (1008)',
      (s: FakeSocket) => {
        s.cut(1008);
      },
      null,
    ],
  ])('si %s, no vuelve', async (_, finish, reason) => {
    const { socket, sockets, states, connection } = await live();
    finish(socket);
    expect(states.at(-1)).toEqual({ status: 'ended', reason });
    connection.wake();
    await vi.advanceTimersByTimeAsync(3_600_000);
    expect(sockets).toHaveLength(1);
  });

  it('sin boleto que dar (404), o sin ningún canal, no insiste', async () => {
    const gone = open({ getTicket: () => Promise.resolve(null) });
    await vi.advanceTimersByTimeAsync(3_600_000);
    expect(gone.sockets).toHaveLength(0);
    expect(gone.states.at(-1)).toEqual({ status: 'ended', reason: null });

    const onRejected = vi.fn();
    const outsider = open({ onRejected });
    const socket = await outsider.latest();
    socket.say(hello(1));
    socket.say(subscribed([], [{ channel: CHANNEL, code: 'FORBIDDEN' }]));
    expect(onRejected).toHaveBeenCalledWith([{ channel: CHANNEL, code: 'FORBIDDEN' }]);
    expect(outsider.states.at(-1)).toEqual({ status: 'ended', reason: null });
    expect(outsider.onSync).not.toHaveBeenCalled();
  });

  it('al cerrarla ya no llama a nada, aunque el boleto llegue después', async () => {
    const app = open();
    app.connection.close();
    await vi.advanceTimersByTimeAsync(3_600_000);
    expect(app.sockets).toHaveLength(0);
    expect(app.states).toEqual([{ status: 'connecting' }]);

    const { connection, socket, events } = await live();
    connection.close();
    socket.say(event(11));
    socket.cut();
    await vi.advanceTimersByTimeAsync(3_600_000);
    expect(events).toEqual([]);
    expect(socket.closed).toBe(true);
  });
});

describe('el seguimiento de un cliente', () => {
  it('no ve números: se pone al día cada vez que vuelve', async () => {
    const app = open();
    const socket = await app.latest();
    socket.say(hello(null));
    socket.say(subscribed());
    socket.say({ type: 'heartbeat', head_seq: null });
    socket.say({ type: 'tracking.updated', data: { status: 'confirmed', revision: 2 } });
    expect(app.events).toEqual([{ status: 'confirmed', revision: 2 }]);
    socket.cut();
    await vi.advanceTimersByTimeAsync(RECONNECT_WAITS_MS[0]);
    const next = await app.latest();
    next.say(hello(null));
    expect(next.sent).toEqual([{ type: 'subscribe', channels: [CHANNEL] }]); // Sin since_seq.
    next.say(subscribed());
    expect(app.onSync).toHaveBeenCalledTimes(2);
  });
});

it('entiende los mensajes que de verdad manda el servidor', async () => {
  // Los guarda TestRealtimeOverHTTP (Go) en contracts/fixtures/, y el contrato los revisa.
  const file = new URL('../../../contracts/fixtures/realtime-messages.json', import.meta.url);
  const saved = JSON.parse(readFileSync(file, 'utf8')) as { message: string; payload: object }[];
  const staff = saved.slice(0, saved.findIndex((m) => m.message === 'session_ended') + 1);
  const onRejected = vi.fn();
  const app = open({ onRejected });
  const socket = await app.latest();
  for (const { payload } of staff) socket.say(payload);
  expect(app.events).toEqual([1]);
  expect(onRejected).toHaveBeenCalledTimes(1);
  expect(app.states.at(-1)).toEqual({ status: 'ended', reason: 'logged_out' });
});
