// Package realtime avisa a las pantallas en el momento en que algo cambia, por WebSocket (ADR-0006, ADR-0034). El contrato
// de los mensajes es contracts/asyncapi.yaml.
//
// Cómo funciona, de afuera hacia adentro:
//   - Hub es el servidor de tiempo real: tiene las conexiones abiertas y escucha los avisos de PostgreSQL. Hay uno por
//     proceso; si algún día hay dos servidores, cada uno tiene el suyo y PostgreSQL les avisa a los dos.
//   - feed reparte los eventos de una empresa, en orden.
//   - conn es una conexión: lee lo que manda la app y le escribe lo que le toca.
//
// Por qué se leen los eventos de la base y no viajan en el aviso: así solo hay una fuente, con su orden y con RLS. Un aviso
// perdido o repetido no cambia nada, y quien se reconecta recibe lo que le faltó del mismo lugar.
//
// El capítulo 07 de la guía de Go explica goroutines, canales y select con este código.
package realtime

import (
	"context"  // Detener todo al apagar el servidor.
	"errors"   // Errores con nombre.
	"log/slog" // Registro.
	"sync"     // El candado del Hub y la espera al cerrar.
	"time"     // Latidos y reintentos.

	"github.com/coder/websocket" // El protocolo WebSocket (ADR-0006).

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/identity"
)

// EventSource lee los eventos guardados (*store.Store lo cumple).
type EventSource interface {
	EventsAfter(ctx context.Context, companyID uuid.UUID, after int64, limit int) ([]events.Stored, error)
	LastEventSeq(ctx context.Context, companyID uuid.UUID) (int64, error)
}

// NoticeSource escucha los avisos de la base hasta que se pierda la conexión o se cancele ctx (*store.Store lo cumple). ready
// se llama al empezar a escuchar; handle, por cada aviso.
type NoticeSource interface {
	Listen(ctx context.Context, ready func(), handle func(events.Notice)) error
}

// SessionChecker dice de quién es una sesión abierta (*auth.TicketService lo cumple).
type SessionChecker interface {
	CheckSession(ctx context.Context, id uuid.UUID) (auth.Principal, auth.RevokeReason, error)
}

// AccessSource lee los permisos de una persona (*store.Store lo cumple).
type AccessSource interface {
	LoadAccess(ctx context.Context, companyID, userID uuid.UUID) (identity.Access, error)
}

// OrderSource lee lo que ve un cliente de su pedido (*store.Store lo cumple).
type OrderSource interface {
	OrderOfLink(ctx context.Context, tokenHash string) (auth.TicketOrder, bool, error)
	CustomerStatus(ctx context.Context, order auth.TicketOrder) (status string, revision int, err error)
}

// Deps es lo que necesita el Hub.
type Deps struct {
	Events   EventSource
	Notices  NoticeSource
	Sessions SessionChecker
	Access   AccessSource
	Orders   OrderSource
	Logger   *slog.Logger
	// Now es el reloj de los mensajes; time.Now si es nil.
	Now func() time.Time
}

// Options son los tiempos y los topes. Las pruebas usan otros para no esperar.
type Options struct {
	// Heartbeat es cada cuánto se manda un latido y se revisa la sesión.
	Heartbeat time.Duration
	// Retry es cuánto se espera antes de volver a intentar algo que falló.
	Retry time.Duration
	// MaxReplay es cuántos eventos se reenvían como mucho a quien se reconecta.
	MaxReplay int
	// Queue es cuántos grupos de mensajes puede tener pendientes una conexión antes de darla por lenta.
	Queue int
	// MaxPerOwner es cuántas conexiones puede tener a la vez una sesión, o el pedido de un cliente.
	MaxPerOwner int
}

// DefaultOptions son los valores del contrato: latido cada 25 segundos, hasta 1 000 eventos y hasta 10 conexiones por sesión o
// por pedido.
var DefaultOptions = Options{Heartbeat: 25 * time.Second, Retry: time.Second, MaxReplay: 1000, Queue: 64, MaxPerOwner: 10}

// errClosed: el Hub se está apagando.
var errClosed = errors.New("realtime: el servidor se está apagando")

// sessionEnd es el error de una sesión que ya terminó, con el motivo del contrato.
type sessionEnd struct{ reason string }

// Error cumple la interfaz error de Go: un tipo con un método Error() string es un error.
func (e *sessionEnd) Error() string { return "realtime: la sesión terminó: " + e.reason }

// Hub es el servidor de tiempo real de este proceso.
type Hub struct {
	deps   Deps
	opts   Options
	logger *slog.Logger
	now    func() time.Time

	// ctx es la vida del Hub: al cancelarlo se detienen los feeds.
	ctx  context.Context
	stop context.CancelFunc

	// mu protege lo de abajo. Solo se tiene un instante, nunca durante una consulta ni al escribir en la red.
	mu     sync.Mutex
	feeds  map[uuid.UUID]*feed // Por empresa.
	conns  map[*conn]struct{}  // Un mapa con valores vacíos es un conjunto: struct{} no ocupa memoria.
	turns  int64               // Cuántas conexiones han llegado: el turno de la última.
	closed bool

	// open cuenta las goroutines vivas (conexiones y feeds), para esperarlas al apagar.
	open sync.WaitGroup
}

// NewHub crea el Hub. Falta llamar Run para que escuche los avisos, y Close al apagar.
func NewHub(deps Deps, opts Options) *Hub {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	ctx, stop := context.WithCancel(context.Background())
	return &Hub{deps: deps, opts: opts, logger: deps.Logger, now: deps.Now, ctx: ctx, stop: stop,
		feeds: map[uuid.UUID]*feed{}, conns: map[*conn]struct{}{}}
}

// Run escucha los avisos hasta que ctx se cancele, y vuelve a conectarse si se cae. Se llama en su propia goroutine.
func (h *Hub) Run(ctx context.Context) {
	for {
		err := h.deps.Notices.Listen(ctx, h.wakeAll, h.handle)
		if ctx.Err() != nil {
			return // Se está apagando: el error es solo la cancelación.
		}
		h.logger.Error("tiempo real: se perdió la conexión que escucha los avisos", "error", err)
		select {
		case <-time.After(h.opts.Retry):
		case <-ctx.Done():
			return
		}
	}
}

// wakeAll despierta a todos los feeds: algo pudo pasar mientras nadie escuchaba.
func (h *Hub) wakeAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, f := range h.feeds {
		f.signal()
	}
}

// handle atiende un aviso. Si es de eventos, despierta al feed de esa empresa, si aquí hay alguien de ella. Si es de sesiones,
// pide a sus conexiones que se revisen: no las cierra aquí, porque cada una mira cómo quedó su sesión, y las que siguen
// abiertas (la que cambió la contraseña, por ejemplo) se quedan.
func (h *Hub) handle(n events.Notice) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if n.Kind == events.NoticeEvents {
		if f := h.feeds[n.ID]; f != nil {
			f.signal()
		}
		return
	}
	for c := range h.conns {
		if c.session != nil && matches(n, *c.session) {
			c.requestCheck()
		}
	}
}

// matches dice si un aviso de sesiones toca a esta.
func matches(n events.Notice, p auth.Principal) bool {
	switch n.Kind {
	case events.NoticeSession:
		return n.ID == p.SessionID
	case events.NoticeUser:
		return n.ID == p.UserID
	case events.NoticeDevice:
		return p.DeviceID != nil && n.ID == *p.DeviceID
	default:
		return false
	}
}

// Serve atiende una conexión ya abierta hasta que termine. Bloquea: se llama en la goroutine de la petición. owner es de
// quién era el boleto.
func (h *Hub) Serve(ws *websocket.Conn, owner auth.TicketOwner) {
	c := newConn(h, ws)
	c.order = owner.Order

	var v viewer
	var companyID uuid.UUID
	if owner.Order != nil {
		companyID = owner.Order.CompanyID
	} else {
		principal, found, err := h.lookUp(*owner.SessionID)
		var ended *sessionEnd
		switch {
		case errors.As(err, &ended):
			c.goodbye(ended.reason) // Se cerró entre pedir el boleto y usarlo.
			return
		case h.ctx.Err() != nil:
			h.turnAway(ws)
			return
		case err != nil:
			h.logger.Error("tiempo real: no se pudo abrir una conexión", "error", err)
			ws.Close(statusInternalError, "vuelve a conectarte") //nolint:errcheck // Nada más que hacer con ella.
			return
		}
		c.session, v, companyID = &principal, found, *principal.CompanyID
	}

	f, ok := h.join(c, companyID)
	if !ok {
		h.turnAway(ws)
		return
	}
	defer h.leave(c, f)
	if err := f.add(c, v); err != nil {
		if !errors.Is(err, errClosed) {
			h.logger.Error("tiempo real: no se pudo abrir una conexión", "error", err)
		}
		ws.Close(statusInternalError, "vuelve a conectarte") //nolint:errcheck // Nada más que hacer con ella.
		return
	}
	defer f.remove(c)

	// Dos goroutines: esta lee y la otra escribe. Se espera a que las dos terminen antes de soltar la conexión.
	written := make(chan struct{})
	go func() {
		defer close(written)
		c.write(f)
	}()
	c.read(f)
	<-written
}

// turnAway despide a quien llega cuando el servidor ya se está apagando: que se reconecte, con el siguiente.
func (h *Hub) turnAway(ws *websocket.Conn) {
	ws.Close(statusGoingAway, "el servidor se está apagando") //nolint:errcheck // Nada más que hacer con ella.
}

// lookUp dice de quién es una sesión y qué puede ver. Si terminó, o si ya no trabaja en la empresa, el error es *sessionEnd.
func (h *Hub) lookUp(sessionID uuid.UUID) (auth.Principal, viewer, error) {
	ctx, cancel := context.WithTimeout(h.ctx, queryTimeout)
	defer cancel()
	p, reason, err := h.deps.Sessions.CheckSession(ctx, sessionID)
	if errors.Is(err, auth.ErrSessionEnded) {
		return auth.Principal{}, viewer{}, &sessionEnd{endReason(reason)}
	}
	if err != nil {
		return auth.Principal{}, viewer{}, err
	}
	if p.CompanyID == nil { // Sin empresa no hay eventos. No debería pasar: el boleto la pide.
		return auth.Principal{}, viewer{}, &sessionEnd{endReason(auth.ReasonCompanyChanged)}
	}
	access, err := h.deps.Access.LoadAccess(ctx, *p.CompanyID, p.UserID)
	if err != nil {
		return auth.Principal{}, viewer{}, err
	}
	if (p.BranchID != nil && !access.WorksIn(*p.BranchID)) || len(access.Branches(*p.CompanyID)) == 0 {
		return auth.Principal{}, viewer{}, &sessionEnd{endReason(auth.ReasonAccessRemoved)}
	}
	return p, viewer{userID: p.UserID, access: access, onlyBranch: p.BranchID}, nil
}

// join registra una conexión y le da el feed de su empresa; lo crea si es la primera. False si el Hub se está apagando.
func (h *Hub) join(c *conn, companyID uuid.UUID) (*feed, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, false
	}
	f := h.feeds[companyID]
	if f == nil {
		f = newFeed(h, companyID)
		h.feeds[companyID] = f
		h.open.Go(f.run) // Lanza la goroutine y la cuenta.
	}
	f.users++
	h.makeRoom(c)
	h.turns++
	c.turn = h.turns
	h.conns[c] = struct{}{}
	h.open.Add(1) // Esta conexión: leave la descuenta.
	return f, true
}

// makeRoom cierra la conexión más antigua del dueño de c si ya tiene todas las que puede. Sin tope, un solo enlace podría
// llenar la memoria del servidor. Se llama con mu tomado.
//
// Por qué se cierra la vieja y no se rechaza la nueva: cuando el WiFi se corta sin avisar, el servidor tarda en saberlo y la
// conexión perdida sigue contando. La que sirve es la que acaba de llegar.
func (h *Hub) makeRoom(c *conn) {
	var oldest *conn
	open := 0
	for other := range h.conns {
		if other.closing() || !c.sameOwner(other) {
			continue
		}
		open++
		if oldest == nil || other.turn < oldest.turn {
			oldest = other
		}
	}
	if open >= h.opts.MaxPerOwner && oldest != nil {
		oldest.close(statusTooMany, "abriste otra conexión y ya tenías demasiadas")
	}
}

// leave quita una conexión. La última de una empresa detiene su feed: sin nadie que escuche, no se leen sus eventos.
func (h *Hub) leave(c *conn, f *feed) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, c)
	if f.users--; f.users == 0 {
		delete(h.feeds, f.companyID)
		f.stop()
	}
	h.open.Done()
}

// Close cierra todas las conexiones con «el servidor se apaga», para que las apps se reconecten, y espera a que terminen o a
// que ctx venza. Después ya no se aceptan más.
func (h *Hub) Close(ctx context.Context) error {
	h.mu.Lock()
	h.closed = true
	for c := range h.conns {
		c.close(statusGoingAway, "el servidor se está apagando")
	}
	h.mu.Unlock()

	done := make(chan struct{})
	go func() { h.open.Wait(); close(done) }()
	defer h.stop() // Si alguna no terminó a tiempo, al menos se detienen los feeds.
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
