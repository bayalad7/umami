package realtime

import (
	"context"       // Límites de tiempo al escribir.
	"encoding/json" // Los mensajes viajan en JSON.
	"errors"        // Reconocer el fin de una sesión.
	"log/slog"      // Un mensaje que no se pudo convertir.
	"sync"          // sync.Once: cerrar una sola vez.
	"time"          // El latido.

	"github.com/coder/websocket" // El protocolo WebSocket (ADR-0006).

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
)

// Los códigos de cierre del contrato: le dicen a la app si volver a conectarse.
const (
	statusSessionEnded  = websocket.StatusNormalClosure   // 1000: no se reconecta.
	statusGoingAway     = websocket.StatusGoingAway       // 1001: el servidor se apaga.
	statusBadMessage    = websocket.StatusPolicyViolation // 1008: la app mandó algo que no es del contrato.
	statusTooMany       = websocket.StatusPolicyViolation // 1008: se abrió otra y esta era la más antigua.
	statusInternalError = websocket.StatusInternalError   // 1011: algo falló aquí.
	statusTooSlow       = websocket.StatusTryAgainLater   // 1013: no alcanza a leer.
)

const (
	// queryTimeout es lo que puede tardar una consulta a la base.
	queryTimeout = 5 * time.Second
	// writeTimeout es lo que puede tardar en salir un mensaje.
	writeTimeout = 10 * time.Second
	// maxMessageBytes es lo más grande que puede mandar la app.
	maxMessageBytes = 16 << 10 // 16 KiB: << 10 multiplica por 1024.
	// maxMessagesPerBeat es cuántos mensajes puede mandar entre dos latidos. Una app normal manda uno por conexión; sin
	// tope, una descompuesta tendría a la base releyendo eventos sin parar.
	maxMessagesPerBeat = 30
)

// conn es una conexión abierta: una pantalla del personal o la página de seguimiento de un cliente.
//
// Cómo funciona: la atienden dos goroutines. read espera los mensajes de la app; write es la única que escribe en el
// WebSocket: lo que el feed deja en out, los latidos y la despedida. Una lectura puede tardar minutos sin que eso detenga
// los avisos.
type conn struct {
	hub *Hub
	id  uuid.UUID
	ws  *websocket.Conn
	// turn es su lugar en el orden en que llegaron: la de menor número es la más antigua. Lo pone hub.join.
	turn int64

	// Uno de los dos: la sesión del personal o el pedido del cliente.
	session *auth.Principal
	order   *auth.TicketOrder

	// out es la fila de lo que falta por mandar, en grupos. Con búfer: el feed deja el mensaje y sigue, sin esperar a que
	// una red lenta lo reciba.
	out chan [][]byte
	// recheck avisa que hay que revisar la sesión ya, sin esperar al latido. Con lugar para uno, como feed.wake.
	recheck chan struct{}

	// closed se cierra cuando la conexión tiene que terminar; code y reason dicen por qué. once hace que solo cuente la
	// primera razón: varias goroutines pueden pedirlo a la vez.
	closed chan struct{}
	once   sync.Once
	code   websocket.StatusCode
	reason string
}

func newConn(h *Hub, ws *websocket.Conn) *conn {
	return &conn{hub: h, id: uuid.NewV7(), ws: ws, out: make(chan [][]byte, h.opts.Queue), recheck: make(chan struct{}, 1), closed: make(chan struct{})}
}

// close pide terminar la conexión, sin esperar: quien la termina de verdad es write.
//
// Concepto — sync.Once: ejecuta la función la primera vez y nunca más. Los cambios que hizo los ve cualquier goroutine que
// después reciba de closed, así que code y reason no necesitan candado.
func (c *conn) close(code websocket.StatusCode, reason string) {
	c.once.Do(func() {
		c.code, c.reason = code, reason
		close(c.closed)
	})
}

// enqueue pone mensajes en la fila. Si está llena, la app no alcanza a leer: se cierra la conexión, y al volver pide lo que le
// falta. Esperarla detendría los avisos de toda la empresa.
//
// Si ya se está cerrando no acepta nada más, aunque haya lugar: después de un mensaje que no cupo, mandar el siguiente le
// haría creer a la app que ya tiene los dos, y al volver no pediría el que falta. Solo la goroutine del feed llama aquí, así
// que nada se cuela entre la pregunta y el envío.
func (c *conn) enqueue(batch [][]byte) {
	if c.closing() {
		return
	}
	select {
	case c.out <- batch:
	default:
		c.close(statusTooSlow, "no alcanzas a leer; vuelve a conectarte")
	}
}

// closing dice si ya se pidió terminar la conexión.
func (c *conn) closing() bool {
	select {
	case <-c.closed:
		return true
	default:
		return false
	}
}

// sameOwner dice si dos conexiones son de la misma sesión, o del mismo pedido.
func (c *conn) sameOwner(other *conn) bool {
	if c.order != nil {
		return other.order != nil && c.order.OrderID == other.order.OrderID
	}
	return other.session != nil && c.session.SessionID == other.session.SessionID
}

// requestCheck pide revisar la sesión ahora.
func (c *conn) requestCheck() {
	select {
	case c.recheck <- struct{}{}:
	default: // Ya hay una revisión pedida.
	}
}

// read atiende los mensajes de la app hasta que la conexión se cierre. Corre en la goroutine de la petición.
func (c *conn) read(f *feed) {
	c.ws.SetReadLimit(maxMessageBytes)
	received, since := 0, time.Now()
	for {
		// context.Background: cancelar el contexto de una lectura rompe la conexión sin despedirse. Cuando write la cierra,
		// Read termina con un error.
		kind, raw, err := c.ws.Read(context.Background())
		if err != nil {
			c.close(statusGoingAway, "") // Se fue la app. Si ya se estaba cerrando, esto no hace nada.
			return
		}
		if time.Since(since) > c.hub.opts.Heartbeat {
			received, since = 0, time.Now()
		}
		received++
		m, err := parseSubscribe(raw)
		if err != nil || kind != websocket.MessageText || received > maxMessagesPerBeat || (c.order != nil && m.SinceSeq != nil) {
			c.close(statusBadMessage, "el mensaje no es de este contrato")
			return
		}
		f.subscribe(c, m, c.ownLink(m.Channels))
	}
}

// ownLink averigua cuáles de los enlaces pedidos son del pedido de este cliente. Va antes de entrar al feed para que la
// consulta no detenga el reparto.
func (c *conn) ownLink(addresses []string) func(string) bool {
	own := map[string]bool{}
	if c.order != nil {
		for _, address := range addresses {
			ch, ok := parseChannel(address)
			if !ok || ch.kind != channelTracking || !auth.WellFormed(auth.PrefixTracking, ch.link) {
				continue
			}
			ctx, cancel := context.WithTimeout(c.hub.ctx, queryTimeout)
			order, found, err := c.hub.deps.Orders.OrderOfLink(ctx, auth.HashToken(ch.link))
			cancel()
			if err != nil {
				c.hub.logger.Error("tiempo real: no se pudo revisar un enlace", "error", err)
			}
			own[ch.link] = err == nil && found && order == *c.order
			if own[ch.link] {
				break // Un cliente tiene un solo enlace: los demás no pueden ser suyos.
			}
		}
	}
	return func(link string) bool { return own[link] }
}

// write manda todo lo que sale por la conexión, hasta que se cierra. Es la única goroutine que escribe.
func (c *conn) write(f *feed) {
	beat := time.NewTicker(c.hub.opts.Heartbeat)
	defer beat.Stop()
	for {
		select {
		case batch := <-c.out:
			for _, message := range batch {
				if err := c.send(message); err != nil {
					c.close(statusGoingAway, "")
					c.ws.CloseNow() //nolint:errcheck // Ya falló al escribir: no hay a quién despedir.
					return
				}
			}
		case <-beat.C:
			if !c.check(f) {
				return
			}
			f.beat(c)
		case <-c.recheck:
			if !c.check(f) {
				return
			}
		case <-c.closed:
			c.ws.Close(c.code, c.reason) //nolint:errcheck // Si la app ya no está, no hay nada que hacer.
			return
		}
	}
}

// send escribe un mensaje, con límite de tiempo.
func (c *conn) send(message []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	return c.ws.Write(ctx, websocket.MessageText, message)
}

// check revisa que la sesión siga abierta y qué puede ver ahora. Si terminó, se despide con el motivo y devuelve false.
//
// Si la base no contesta, la conexión sigue como estaba y se vuelve a revisar en el siguiente latido: echar a todo el
// restaurante por una falla de un segundo sería peor, y sin base tampoco hay eventos que se puedan ver de más.
func (c *conn) check(f *feed) bool {
	if c.session == nil {
		return true // El enlace de un cliente no se cierra ni cambia de permisos.
	}
	_, v, err := c.hub.lookUp(c.session.SessionID)
	var ended *sessionEnd
	switch {
	case errors.As(err, &ended):
		c.goodbye(ended.reason)
		return false
	case err != nil:
		c.hub.logger.Error("tiempo real: no se pudo revisar una sesión", "session_id", c.session.SessionID, "error", err)
	default:
		f.limit(c, v)
	}
	return true
}

// goodbye avisa que la sesión terminó y cierra. La app no se reconecta: va a la entrada.
func (c *conn) goodbye(reason string) {
	c.close(statusSessionEnded, "la sesión terminó")
	if err := c.send(encode(c.hub.logger, sessionEndedMessage{Type: "session_ended", Reason: reason})); err != nil {
		c.ws.CloseNow() //nolint:errcheck // No se pudo avisar: se corta y ya.
		return
	}
	c.ws.Close(c.code, c.reason) //nolint:errcheck // Si la app ya no está, no hay nada que hacer.
}

// encode convierte un mensaje a JSON. Los tipos de messages.go siempre se pueden convertir: si falla, es un error del código.
func encode(logger *slog.Logger, m any) []byte {
	raw, err := json.Marshal(m)
	if err != nil {
		logger.Error("tiempo real: un mensaje no se pudo convertir a JSON", "error", err)
	}
	return raw
}
