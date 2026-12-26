package realtime

import (
	"context" // Detener el reparto.
	"slices"  // Ver si una conexión escucha alguno de los canales.
	"time"    // Reintentar y respaldar los avisos.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/events"
)

// pageSize es cuántos eventos se leen de la base por vez al repartir.
const pageSize = 200

// feed reparte los eventos de UNA empresa entre sus conexiones. Existe mientras haya alguna.
//
// Cómo funciona: todo lo suyo (el último número repartido, quién está conectado y a qué canales) lo toca una sola goroutine,
// la de run. Las demás no leen ni cambian nada directamente: le mandan una función por el canal work, y run la ejecuta entre
// un reparto y otro (do).
//
// Por qué así, y no con un candado: el orden es la garantía. Suscribirse, reenviar lo perdido y repartir lo nuevo son pasos
// de una misma fila, y nada se cuela a la mitad. Con un candado habría que acordarse de tomarlo en cada lugar y de no
// soltarlo entre dos pasos que van juntos.
//
// Concepto — «confinar» datos a una goroutine: si solo una los toca, no hace falta protegerlos. En Go se dice «no
// comuniques compartiendo memoria; comparte memoria comunicando».
type feed struct {
	hub       *Hub
	companyID uuid.UUID
	ctx       context.Context
	stop      context.CancelFunc

	// work recibe lo que las conexiones le piden al feed. Sin búfer: quien manda espera a que run lo tome.
	work chan func()
	// wake avisa que hay eventos por leer. Con lugar para UNO: si ya hay un aviso esperando, otro no agrega nada, porque al
	// atenderlo se lee todo lo que haya. Así mil avisos seguidos son una o dos lecturas.
	wake chan struct{}
	// users cuenta quién usa el feed; lo protege hub.mu.
	users int

	// Desde aquí, solo la goroutine de run.

	started bool             // Si ya se leyó desde dónde empezar.
	members map[*conn]member // Quién está conectado.
	last    int64            // El último número repartido.
}

// member es una conexión dentro del feed.
type member struct {
	viewer   viewer // Qué puede ver. Vacío en un cliente.
	channels []string
}

func newFeed(h *Hub, companyID uuid.UUID) *feed {
	ctx, stop := context.WithCancel(h.ctx)
	return &feed{hub: h, companyID: companyID, ctx: ctx, stop: stop, work: make(chan func()), wake: make(chan struct{}, 1), members: map[*conn]member{}}
}

// run es la goroutine del feed. Termina cuando se cancela su contexto.
//
// Concepto — select: espera varias cosas a la vez y atiende la primera que llegue. Si hay varias listas, escoge una al azar.
func (f *feed) run() {
	// Un respaldo: si un aviso de PostgreSQL se perdió, los eventos salen de todos modos en el siguiente latido.
	backup := time.NewTicker(f.hub.opts.Heartbeat)
	defer backup.Stop()
	for {
		select {
		case job := <-f.work:
			job()
		case <-f.wake:
			f.pump()
		case <-backup.C:
			f.pump()
		case <-f.ctx.Done():
			return
		}
	}
}

// do le pide a la goroutine del feed que ejecute job y espera a que termine. False si el feed ya se detuvo.
//
// Nunca se llama desde la propia goroutine del feed: se esperaría a sí misma para siempre.
func (f *feed) do(job func()) bool {
	done := make(chan struct{})
	select {
	case f.work <- func() { defer close(done); job() }:
		<-done // Cerrar un canal avisa a quien esté esperando en él.
		return true
	case <-f.ctx.Done():
		return false
	}
}

// signal despierta al feed, sin esperar. Si ya había un aviso pendiente, este sobra.
func (f *feed) signal() {
	select {
	case f.wake <- struct{}{}:
	default: // El canal está lleno: con default, select no espera.
	}
}

// add mete una conexión y le manda el saludo. La primera vez lee desde qué número empieza a repartir.
func (f *feed) add(c *conn, v viewer) (err error) {
	ok := f.do(func() {
		if !f.started {
			ctx, cancel := context.WithTimeout(f.ctx, queryTimeout)
			defer cancel()
			if f.last, err = f.hub.deps.Events.LastEventSeq(ctx, f.companyID); err != nil {
				return
			}
			f.started = true
		}
		f.members[c] = member{viewer: v}
		f.push(c, helloMessage{Type: "hello", ConnectionID: c.id, ServerTime: f.hub.now().UTC(), HeadSeq: f.headFor(c),
			HeartbeatSeconds: int(f.hub.opts.Heartbeat / time.Second)})
	})
	if !ok {
		return errClosed
	}
	return err
}

// remove saca una conexión.
func (f *feed) remove(c *conn) { f.do(func() { delete(f.members, c) }) }

// headFor es el último número repartido, o nil para un cliente: le diría cuánto se mueve el restaurante.
func (f *feed) headFor(c *conn) *int64 {
	if c.order != nil {
		return nil
	}
	head := f.last // Una copia: f.last va a seguir cambiando.
	return &head
}

// beat le manda un latido. Sale de aquí, y no de la conexión, por el orden: head_seq le promete a la app que ya tiene todo
// hasta ese número, así que tiene que ir en la fila detrás de esos eventos.
func (f *feed) beat(c *conn) {
	f.do(func() {
		f.push(c, heartbeatMessage{Type: "heartbeat", ServerTime: f.hub.now().UTC(), HeadSeq: f.headFor(c)})
	})
}

// subscribe pone a una conexión en los canales que pide y puede, se lo confirma y, si dijo desde dónde, le reenvía lo que se
// perdió. Todo en un paso: ningún evento nuevo se cuela antes de los viejos.
//
// ownLink dice si «tracking.<enlace>» es del pedido de este cliente; lo revisa antes la conexión, porque hay que ir a la base.
func (f *feed) subscribe(c *conn, m subscribeMessage, ownLink func(link string) bool) {
	f.do(func() {
		if m.SinceSeq != nil {
			// Primero, al día: la app pudo recibir de otro servidor un evento que este todavía no reparte. Va antes de darle
			// los canales, para que esto le llegue en la fila de lo reenviado.
			f.pump()
		}
		me := f.members[c]
		me.channels = nil // La lista nueva reemplaza a la anterior.
		reply := subscribedMessage{Type: "subscribed", Channels: []string{}, Rejected: []rejectedChannel{}}
		for _, address := range m.Channels {
			ch, ok := parseChannel(address)
			switch {
			case !ok:
				reply.Rejected = append(reply.Rejected, rejectedChannel{address, codeValidationFailed})
			case c.order != nil && ch.kind == channelTracking && ownLink(ch.link), c.order == nil && me.viewer.mayJoin(ch):
				if !slices.Contains(me.channels, address) {
					me.channels = append(me.channels, address)
				}
			default:
				reply.Rejected = append(reply.Rejected, rejectedChannel{address, codeForbidden})
			}
		}
		reply.Channels = append(reply.Channels, me.channels...)
		f.members[c] = me
		f.push(c, reply)
		if m.SinceSeq != nil {
			f.replay(c, me, *m.SinceSeq)
		}
	})
}

// limit actualiza lo que puede ver una persona. Si perdió algún canal, la saca de él y se lo dice.
func (f *feed) limit(c *conn, v viewer) {
	f.do(func() {
		me := f.members[c]
		me.viewer = v
		var lost []rejectedChannel
		me.channels = slices.DeleteFunc(slices.Clone(me.channels), func(address string) bool {
			ch, _ := parseChannel(address) // Ya se leyó bien al suscribirse.
			if v.mayJoin(ch) {
				return false
			}
			lost = append(lost, rejectedChannel{address, codeForbidden})
			return true
		})
		f.members[c] = me
		if len(lost) > 0 {
			f.push(c, subscribedMessage{Type: "subscribed", Channels: append([]string{}, me.channels...), Rejected: lost})
		}
	})
}

// replay le reenvía a una conexión los eventos después de since, hasta el último que ya se repartió. Los que se guardaron
// después le llegan como nuevos, en el siguiente reparto.
func (f *feed) replay(c *conn, me member, since int64) {
	gap := f.last - since
	if gap == 0 {
		return
	}
	// Un hueco negativo es una app que conoce un número que no existe: la base se restauró de un respaldo. También tiene que
	// empezar de nuevo.
	if gap < 0 || gap > int64(f.hub.opts.MaxReplay) {
		f.push(c, resyncMessage{Type: "resync_required", Reason: "gap_too_large", HeadSeq: f.last})
		return
	}
	ctx, cancel := context.WithTimeout(f.ctx, queryTimeout)
	defer cancel()
	missed, err := f.hub.deps.Events.EventsAfter(ctx, f.companyID, since, int(gap))
	if err != nil {
		f.hub.logger.Error("tiempo real: no se pudo leer lo perdido", "company_id", f.companyID, "error", err)
		c.close(statusInternalError, "vuelve a conectarte")
		return
	}
	if len(missed) != int(gap) { // Los viejos se limpiaron: ya no se pueden reenviar completos.
		f.push(c, resyncMessage{Type: "resync_required", Reason: "gap_too_large", HeadSeq: f.last})
		return
	}
	var batch []any
	for _, e := range missed {
		if f.wants(me, e) {
			batch = append(batch, toEventMessage(e, true))
		}
	}
	f.push(c, batch...) // «...» pasa los elementos de la lista como argumentos separados.
}

// pump lee los eventos nuevos y los reparte, hasta que no quede ninguno.
func (f *feed) pump() {
	if !f.started {
		return
	}
	for {
		ctx, cancel := context.WithTimeout(f.ctx, queryTimeout)
		page, err := f.hub.deps.Events.EventsAfter(ctx, f.companyID, f.last, pageSize)
		cancel()
		if err != nil {
			if f.ctx.Err() == nil { // Si se está apagando, no es una falla.
				f.hub.logger.Error("tiempo real: no se pudieron leer los eventos", "company_id", f.companyID, "error", err)
				// f.last no avanzó: nada se pierde. Se vuelve a intentar en un momento.
				time.AfterFunc(f.hub.opts.Retry, f.signal)
			}
			return
		}
		for _, e := range page {
			f.deliver(e)
			f.last = e.Seq
		}
		if len(page) < pageSize {
			return
		}
	}
}

// deliver manda un evento a las conexiones que lo esperan.
func (f *feed) deliver(e events.Stored) {
	var staff []byte // Se convierte a JSON una sola vez, aunque lo reciban cien pantallas.
	order, hasOrder := orderOf(e)
	var customer []byte
	asked := false // Si ya se leyó el pedido para sus clientes: una vez, aunque falle y aunque lo miren varios.
	for c, me := range f.members {
		switch {
		case c.order != nil:
			if !hasOrder || c.order.OrderID != order || len(me.channels) == 0 {
				continue
			}
			if !asked {
				customer, asked = f.customerMessage(e, *c.order), true
			}
			if customer == nil {
				// No se pudo leer. El aviso no se repite, así que se cierra: al volver, la página pide su pedido. Solo la suya:
				// las demás conexiones siguen recibiendo este evento.
				c.close(statusInternalError, "vuelve a conectarte")
				continue
			}
			c.enqueue([][]byte{customer})
		case f.wants(me, e):
			if staff == nil {
				staff = f.encode(toEventMessage(e, false))
			}
			c.enqueue([][]byte{staff})
		}
	}
}

// customerMessage es el aviso para el cliente de un pedido, con lo que ve ahora; nil si no se pudo leer.
func (f *feed) customerMessage(e events.Stored, order auth.TicketOrder) []byte {
	ctx, cancel := context.WithTimeout(f.ctx, queryTimeout)
	defer cancel()
	status, revision, err := f.hub.deps.Orders.CustomerStatus(ctx, order)
	if err != nil {
		f.hub.logger.Error("tiempo real: no se pudo leer el pedido de un cliente", "order_id", order.OrderID, "error", err)
		return nil
	}
	return f.encode(trackingMessage{ID: e.ID, Type: "tracking.updated", OccurredAt: e.OccurredAt, Version: events.Version,
		Data: trackingData{Status: status, Revision: revision}})
}

// wants dice si a una conexión del personal le toca un evento.
func (f *feed) wants(me member, e events.Stored) bool {
	return slices.ContainsFunc(addressesOf(e), func(address string) bool { return slices.Contains(me.channels, address) })
}

// push convierte mensajes a JSON y los pone, juntos, en la fila de una conexión.
func (f *feed) push(c *conn, messages ...any) {
	batch := make([][]byte, 0, len(messages))
	for _, m := range messages {
		batch = append(batch, f.encode(m))
	}
	if len(batch) > 0 {
		c.enqueue(batch)
	}
}

// encode convierte un mensaje a JSON.
func (f *feed) encode(m any) []byte { return encode(f.hub.logger, m) }
