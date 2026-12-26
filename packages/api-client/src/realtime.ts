/**
 * El tiempo real: una conexión de WebSocket que se recupera sola (ADR-0034). El contrato de los mensajes es
 * `contracts/asyncapi.yaml`.
 *
 * Cómo funciona: {@link openRealtime} pide un boleto, abre la conexión, dice en qué canales quiere estar y entrega los
 * eventos. Si se corta, vuelve a empezar, con esperas que crecen, y le dice al servidor cuál fue el último evento que
 * recibió para que le reenvíe los que faltaron.
 *
 * Lo que le toca a la pantalla son dos cosas:
 * - `onSync`: pedir el estado completo por la API. Se llama al quedar suscrita y cuando faltaron demasiados eventos.
 * - `onEvent`: algo cambió.
 *
 * Por qué no lo hace cada app: reconectarse bien tiene detalles que no se ven hasta que fallan (una red que se cae sin
 * avisar, un evento repetido, cien pantallas que vuelven a la vez cuando el servidor se reinicia). Aquí están una vez y con
 * sus pruebas.
 *
 * @packageDocumentation
 */

import type { components } from './events';

type EventSchemas = components['schemas'];

/** Un evento de la operación, para el personal: una orden, un artículo, una comanda, una cuenta… */
export type StaffEvent =
  | EventSchemas['OrderEvent']
  | EventSchemas['ItemEvent']
  | EventSchemas['TicketEvent']
  | EventSchemas['CheckEvent']
  | EventSchemas['PaymentEvent']
  | EventSchemas['DeliveryEvent']
  | EventSchemas['ShiftEvent']
  | EventSchemas['ApprovalEvent'];

/** El aviso al cliente de que su pedido cambió. */
export type TrackingEvent = EventSchemas['TrackingEvent'];

/** Un evento, del personal o de un cliente. */
export type RealtimeEvent = StaffEvent | TrackingEvent;

/** Los mensajes de control del servidor. Los demás son eventos. */
type ControlMessage =
  | EventSchemas['HelloPayload']
  | EventSchemas['HeartbeatPayload']
  | EventSchemas['SubscribedPayload']
  | EventSchemas['ResyncRequiredPayload']
  | EventSchemas['SessionEndedPayload'];

/** Un canal que el servidor no dio, y por qué. */
export type RejectedChannel = EventSchemas['SubscribedPayload']['rejected'][number];

/** Por qué terminó la sesión. */
export type SessionEndReason = EventSchemas['SessionEndedPayload']['reason'];

/**
 * En qué está la conexión.
 *
 * - `connecting`: abriéndose por primera vez o volviendo.
 * - `live`: suscrita; lo que pase llega.
 * - `waiting`: se cortó y espera para volver a intentarlo.
 * - `ended`: terminó y no vuelve sola. `reason` dice por qué, si fue por la sesión.
 *
 * Concepto — unión discriminada: cada forma tiene el mismo campo (`status`) con un valor distinto. Al preguntar por él,
 * TypeScript sabe cuáles son los demás campos: `reason` solo existe en `ended`.
 */
export type RealtimeState =
  | { readonly status: 'connecting' }
  | { readonly status: 'live' }
  | { readonly status: 'waiting' }
  | { readonly status: 'ended'; readonly reason: SessionEndReason | null };

/** Lo que se usa de un WebSocket. El del navegador lo cumple; las pruebas pasan uno falso. */
export interface WebSocketLike {
  onmessage: ((event: { data: unknown }) => void) | null;
  onclose: ((event: { code: number }) => void) | null;
  send(data: string): void;
  close(code?: number): void;
}

/** Cómo se abre {@link openRealtime}. */
export interface RealtimeOptions {
  /**
   * La dirección del WebSocket sin el boleto (`wss://…/v1/realtime`). Ver {@link realtimeUrl}.
   */
  readonly url: string;
  /**
   * Pide un boleto nuevo: uno por intento, porque sirven una sola vez. `null` si ya no tiene caso insistir (la sesión
   * terminó o el enlace venció). Si lanza un error, se intenta otra vez más tarde.
   */
  readonly getTicket: () => Promise<string | null>;
  /** Los canales en los que quiere estar, como `branch.<id>.orders`. */
  readonly channels: readonly string[];
  /** Algo cambió. No se repite un evento, y llegan en orden. */
  readonly onEvent: (event: RealtimeEvent) => void;
  /**
   * Hay que pedir el estado completo por la API: es la primera vez, o faltaron demasiados eventos. Se llama ya suscrita: lo
   * que pase mientras se pide también llega.
   */
  readonly onSync: () => void;
  /** Cambió el estado de la conexión. */
  readonly onState?: (state: RealtimeState) => void;
  /** Canales que el servidor no dio o quitó, porque a la persona no le tocan. */
  readonly onRejected?: (rejected: readonly RejectedChannel[]) => void;
  /** Cómo se crea un WebSocket; el del navegador, por omisión. */
  readonly createSocket?: (url: string) => WebSocketLike;
}

/** Una conexión abierta por {@link openRealtime}. */
export interface RealtimeConnection {
  /**
   * Revisa la conexión ahora, sin esperar: para cuando vuelve la red o el celular se desbloquea. Si estaba esperando,
   * intenta de inmediato; si el servidor lleva demasiado callado, la da por perdida.
   */
  readonly wake: () => void;
  /** Cierra y no vuelve. Después ya no se llama a nada. */
  readonly close: () => void;
}

/** Cuánto se espera antes de cada intento. Después del último, siempre ese tiempo. */
export const RECONNECT_WAITS_MS = [1_000, 2_000, 5_000, 10_000, 30_000] as const;

/** Cuánto puede tardar en saludar el servidor. */
export const HELLO_TIMEOUT_MS = 10_000;

/**
 * Códigos de cierre con los que no hay que volver: la sesión terminó (1000); o la app mandó algo mal y lo volvería a mandar, o
 * esta era la más antigua de demasiadas y al volver sacaría a otra (1008).
 */
const FINAL_CODES: readonly number[] = [1000, 1008];

/**
 * La dirección del WebSocket de una API: cambia `http` por `ws` (y `https` por `wss`). En el navegador, `base` es el origen de
 * la página (`location.origin`), porque la API está en el mismo.
 */
export function realtimeUrl(base: string): string {
  return `${base.replace(/^http/, 'ws')}/v1/realtime`;
}

/** Abre una conexión y la mantiene abierta hasta que se cierre o termine la sesión. */
export function openRealtime(options: RealtimeOptions): RealtimeConnection {
  const { url, getTicket, channels, onEvent, onSync, onState, onRejected } = options;
  // El `WebSocket` del navegador entrega más datos en cada evento de los que se usan aquí.
  const createSocket =
    options.createSocket ?? ((address) => new WebSocket(address) as unknown as WebSocketLike);

  let state: RealtimeState = { status: 'connecting' };
  let socket: WebSocketLike | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  // Cuántos intentos seguidos han fallado. Vuelve a cero al quedar suscrita, no al abrir: un servidor que acepta y cierra
  // no cuenta como que funcionó.
  let failures = 0;
  // Cada intento tiene su número. Lo que llegue de uno anterior (un boleto que tardó, un socket que se cerró) se ignora.
  let attempt = 0;
  // Cuánto puede callar el servidor, y cuándo habló por última vez.
  let silenceMs = HELLO_TIMEOUT_MS;
  let heardAt = 0;
  // El último evento que esta app conoce; `null` si todavía no se suscribe, o en un cliente, que no lo ve.
  let known: number | null = null;
  let hasSynced = false;

  const setState = (next: RealtimeState) => {
    state = next;
    onState?.(next);
  };

  /** Suelta el socket sin que avise nada más. */
  const drop = () => {
    attempt += 1;
    clearTimeout(timer);
    if (socket === null) return;
    socket.onmessage = null;
    socket.onclose = null;
    socket.close();
    socket = null;
  };

  const end = (reason: SessionEndReason | null) => {
    drop();
    setState({ status: 'ended', reason });
  };

  /** Se cortó: vuelve a intentarlo en un rato. */
  const retryLater = () => {
    drop();
    const wait = RECONNECT_WAITS_MS[Math.min(failures, RECONNECT_WAITS_MS.length - 1)] ?? 0;
    failures += 1;
    // Entre la mitad y el total, al azar: si el servidor se reinicia, cien pantallas no vuelven en el mismo instante.
    timer = setTimeout(connect, wait * (0.5 + Math.random() / 2));
    setState({ status: 'waiting' });
  };

  /** Empieza a contar otra vez el silencio del servidor. */
  const listen = () => {
    heardAt = Date.now();
    clearTimeout(timer);
    timer = setTimeout(retryLater, silenceMs);
  };

  const receive = (message: ControlMessage | RealtimeEvent) => {
    switch (message.type) {
      case 'hello':
        // Dos latidos sin nada quieren decir que la conexión se perdió, aunque el navegador no lo sepa.
        silenceMs = message.heartbeat_seconds * 2_000;
        listen();
        send(known);
        // La primera vez se parte de lo que diga el saludo. Lo anterior lo trae onSync.
        known ??= message.head_seq;
        return;
      case 'heartbeat':
        // El servidor promete que ya mandó todo hasta aquí. Antes de quedar suscrita no vale: lo que se le pidió de atrás
        // todavía viene en camino, y se tomaría por repetido.
        if (state.status === 'live' && known !== null && message.head_seq !== null)
          known = Math.max(known, message.head_seq);
        return;
      case 'subscribed':
        if (message.rejected.length > 0) onRejected?.(message.rejected);
        if (message.channels.length === 0) {
          end(null); // No le toca ninguno: insistir daría lo mismo.
          return;
        }
        failures = 0;
        setState({ status: 'live' });
        // Quien no puede pedir lo perdido (un cliente) se pone al día cada vez que vuelve.
        if (!hasSynced || known === null) {
          hasSynced = true;
          onSync();
        }
        return;
      case 'resync_required':
        known = message.head_seq;
        onSync();
        return;
      case 'session_ended':
        end(message.reason);
        return;
      default:
        if ('seq' in message) {
          if (known !== null && message.seq <= known) return; // Ya lo tenía.
          known = message.seq;
        }
        onEvent(message);
    }
  };

  const send = (since: number | null) => {
    const subscribe: EventSchemas['SubscribePayload'] = {
      type: 'subscribe',
      channels: [...channels],
      ...(since !== null && { since_seq: since }),
    };
    socket?.send(JSON.stringify(subscribe));
  };

  function connect() {
    drop();
    const mine = attempt;
    setState({ status: 'connecting' });
    getTicket().then(
      (ticket) => {
        if (mine !== attempt) return; // Se cerró, o ya hay otro intento.
        if (ticket === null) {
          end(null);
          return;
        }
        const opened = createSocket(`${url}?ticket=${ticket}`);
        socket = opened;
        silenceMs = HELLO_TIMEOUT_MS;
        listen();
        opened.onmessage = ({ data }) => {
          listen();
          // Lo que manda el servidor cumple el contrato: lo revisan las pruebas de Go y `pnpm --filter @umami/contracts test`.
          receive(JSON.parse(String(data)) as ControlMessage | RealtimeEvent);
        };
        opened.onclose = ({ code }) => {
          if (FINAL_CODES.includes(code)) end(null);
          else retryLater();
        };
      },
      () => {
        if (mine === attempt) retryLater();
      },
    );
  }

  connect();
  return {
    wake: () => {
      if (state.status === 'waiting') connect();
      // Los relojes de una página dormida se detienen: el silencio se mide con la hora, no con el temporizador.
      else if (state.status !== 'ended' && socket !== null && Date.now() - heardAt > silenceMs)
        connect();
    },
    close: () => {
      if (state.status === 'ended') return;
      drop();
      state = { status: 'ended', reason: null };
    },
  };
}
