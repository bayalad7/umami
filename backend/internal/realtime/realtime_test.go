package realtime_test

import (
	"context"       // Límites de espera.
	"encoding/json" // Los mensajes.
	"errors"        // errors.As.
	"fmt"           // Folios y textos.
	"log/slog"      // Un registro que no escribe.
	"net/http"      // El servidor de prueba.
	"net/http/httptest"
	"runtime" // Contar goroutines.
	"strings" // Buscar en un mensaje.
	"sync"    // Esperar a los clientes.
	"testing" // Pruebas de Go.
	"time"    // Tiempos.

	"github.com/coder/websocket"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/identity"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/realtime"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
	"github.com/jackc/pgx/v5/pgtype"
)

// patience es lo que se espera un mensaje antes de dar la prueba por fallida. Es largo para el CI: lo normal son milisegundos.
const patience = 15 * time.Second

// env es una base con empresas y uno o más servidores de tiempo real sobre ella.
type env struct {
	t       *testing.T
	db      *storetest.DB
	tickets *auth.TicketService
}

func newEnv(t *testing.T) *env {
	db := storetest.New(t)
	return &env{t: t, db: db, tickets: auth.NewTicketService(db.Store, time.Now)}
}

// server es un servidor de tiempo real, como lo sería cada proceso de la API.
type server struct {
	hub  *realtime.Hub
	http *httptest.Server
}

// serve levanta un servidor. change ajusta sus tiempos.
func (e *env) serve(change func(o *realtime.Options)) *server {
	e.t.Helper()
	opts := realtime.DefaultOptions
	opts.Retry = 20 * time.Millisecond
	if change != nil {
		change(&opts)
	}
	st := e.db.Store
	hub := realtime.NewHub(realtime.Deps{Events: st, Notices: st, Sessions: e.tickets, Access: st, Orders: st, Logger: slog.New(slog.DiscardHandler)}, opts)
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { defer close(stopped); hub.Run(ctx) }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		owner, err := e.tickets.Use(r.Context(), r.URL.Query().Get("ticket"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		hub.Serve(ws, owner)
	}))
	e.t.Cleanup(func() {
		cancel()
		<-stopped
		closeCtx, done := context.WithTimeout(context.Background(), patience)
		defer done()
		if err := hub.Close(closeCtx); err != nil {
			e.t.Errorf("al cerrar quedaron conexiones: %v", err)
		}
		srv.Close()
	})
	return &server{hub: hub, http: srv}
}

// company es una empresa con dos sucursales.
type company struct{ id, centro, norte uuid.UUID }

func (e *env) company(name, prefix string) company {
	e.t.Helper()
	c := company{id: uuid.NewV7()}
	err := e.db.Store.InCompany(e.t.Context(), c.id, func(q *sqlcgen.Queries) error {
		if _, err := q.CreateCompany(e.t.Context(), sqlcgen.CreateCompanyParams{ID: c.id, Name: name}); err != nil {
			return err
		}
		for i, id := range []*uuid.UUID{&c.centro, &c.norte} {
			b, err := q.CreateBranch(e.t.Context(), sqlcgen.CreateBranchParams{CompanyID: c.id, Name: fmt.Sprint(name, " ", i), FolioPrefix: fmt.Sprint(prefix, i),
				Timezone: "America/Mexico_City", BusinessDayStartsAt: pgtype.Time{Microseconds: 5 * 3600 * 1_000_000, Valid: true}, Currency: "MXN"})
			if err != nil {
				return err
			}
			*id = b.ID
		}
		return nil
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return c
}

// staff es alguien del personal con una sesión abierta.
type staff struct{ id, session uuid.UUID }

// person crea a alguien con un rol en Centro (y «Atender pedidos», si se pide) y le abre sesión, que vence sin uso en idle.
func (e *env) person(c company, role identity.Role, takesOrders bool, idle time.Duration) staff {
	e.t.Helper()
	ctx, s := e.t.Context(), staff{id: uuid.NewV7()}
	err := e.db.Store.InCompany(ctx, c.id, func(q *sqlcgen.Queries) error {
		if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: s.id, Name: "Persona (ficticia)"}); err != nil {
			return err
		}
		m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: c.id, BranchID: c.centro, UserID: s.id, CanTakeOrders: takesOrders})
		if err != nil {
			return err
		}
		return q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: c.id, BranchID: c.centro, MembershipID: m.ID, Role: string(role)})
	})
	if err != nil {
		e.t.Fatal(err)
	}
	s.session = e.session(c, s.id, idle)
	return s
}

func (e *env) session(c company, user uuid.UUID, idle time.Duration) uuid.UUID {
	e.t.Helper()
	_, hash := auth.NewToken(auth.PrefixSession)
	now := time.Now()
	id, err := e.db.Store.CreateSession(e.t.Context(), auth.NewSession{TokenHash: hash, Kind: auth.KindPassword, UserID: user, CompanyID: &c.id,
		IdleTimeout: idle, ExpiresAt: now.Add(12 * time.Hour), Now: now})
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

// emit guarda n eventos en una sucursal, uno por transacción, como pedidos que van llegando.
func (e *env) emit(c company, branch uuid.UUID, n int) {
	e.t.Helper()
	for range n {
		err := e.db.Store.InCompanyEmitting(context.Background(), c.id, func(*sqlcgen.Queries) ([]events.Event, error) {
			return []events.Event{ordering.ReceivedEvent(uuid.NewV7(), branch, "MACH-1", ordering.Pickup, time.Now())}, nil
		})
		if err != nil {
			e.t.Error(err)
		}
	}
}

// message es cualquier mensaje del servidor; cada tipo llena lo suyo.
type message struct {
	Type     string
	Seq      int64
	HeadSeq  *int64 `json:"head_seq"`
	Replayed bool
	Reason   string
	Channels []string
	Rejected []struct{ Channel, Code string }
	Data     map[string]any
	raw      string
}

// client es una app de prueba.
type client struct {
	t  *testing.T
	ws *websocket.Conn
}

// connect abre una conexión con un boleto de owner. Falla la prueba si no se puede.
func (e *env) connect(s *server, owner auth.TicketOwner) *client {
	e.t.Helper()
	ticket, err := e.tickets.Issue(context.Background(), owner)
	if err != nil {
		e.t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), patience)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, s.http.URL+"?ticket="+ticket.Token, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	// Los clientes se van antes que el servidor: si no, él esperaría la despedida de cada uno.
	e.t.Cleanup(func() { ws.CloseNow() }) //nolint:errcheck // Casi siempre ya está cerrada.
	return &client{t: e.t, ws: ws}
}

// join conecta a alguien del personal, revisa el saludo y se suscribe.
func (e *env) join(s *server, who staff, subscribe string) *client {
	e.t.Helper()
	c := e.connect(s, auth.TicketOwner{SessionID: &who.session})
	if hello := c.next(); hello.Type != "hello" || hello.HeadSeq == nil {
		e.t.Fatalf("el saludo = %s", hello.raw)
	}
	c.send(subscribe)
	return c
}

func (c *client) send(text string) {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), patience)
	defer cancel()
	if err := c.ws.Write(ctx, websocket.MessageText, []byte(text)); err != nil {
		c.t.Fatal(err)
	}
}

// read espera el siguiente mensaje, o el error con el que se cerró.
func (c *client) read(limit time.Duration) (message, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	_, raw, err := c.ws.Read(ctx)
	if err != nil {
		return message{}, err
	}
	m := message{raw: string(raw)}
	return m, json.Unmarshal(raw, &m)
}

// next espera el siguiente mensaje que no sea un latido.
func (c *client) next() message {
	c.t.Helper()
	for {
		m, err := c.read(patience)
		if err != nil {
			c.t.Fatalf("esperando un mensaje: %v", err)
		}
		if m.Type != "heartbeat" {
			return m
		}
	}
}

// closed espera a que el servidor cierre y dice con qué código. Lo que llegue antes lo ignora.
func (c *client) closed() websocket.StatusCode {
	c.t.Helper()
	for {
		if _, err := c.read(patience); err != nil {
			var ce websocket.CloseError
			if !errors.As(err, &ce) {
				c.t.Fatalf("no se cerró bien: %v", err)
			}
			return ce.Code
		}
	}
}

// panel es la suscripción de quien atiende pedidos en una sucursal; since es "" o `,"since_seq":N`.
func panel(branch uuid.UUID, since string) string {
	return fmt.Sprintf(`{"type":"subscribe","channels":["branch.%s.orders"]%s}`, branch, since)
}

// TestDisconnectedClientRecoversEveryMissedEvent es el «Terminada cuando» de la 1.5.1: una pantalla pierde la conexión,
// llegan pedidos, vuelve y los recibe todos, en orden, sin repetir los que ya tenía, y antes que los nuevos. También los de
// otro servidor, y aunque sigan entrando pedidos mientras se reconecta.
func TestDisconnectedClientRecoversEveryMissedEvent(t *testing.T) {
	e := newEnv(t)
	one, two := e.serve(nil), e.serve(nil)
	c := e.company("Mariscos A", "AAA")
	ana := e.person(c, identity.RoleCashier, true, time.Hour)

	first := e.join(one, ana, panel(c.centro, ""))
	if m := first.next(); m.Type != "subscribed" || len(m.Channels) != 1 || len(m.Rejected) != 0 {
		t.Fatalf("suscripción = %s", m.raw)
	}
	e.emit(c, c.centro, 3)
	last := int64(0)
	for range 3 {
		m := first.next()
		if m.Type != "order.received" || m.Seq != last+1 || m.Replayed || m.Data["folio"] != "MACH-1" {
			t.Fatalf("en vivo, después del %d: %s", last, m.raw)
		}
		last = m.Seq
	}
	first.ws.CloseNow() // Se corta sin despedirse, como al perder la señal.

	e.emit(c, c.centro, 20)
	e.emit(c, c.norte, 5) // De otra sucursal: no son suyos, pero ocupan números.
	var arriving sync.WaitGroup
	arriving.Go(func() { e.emit(c, c.centro, 30) })
	again := e.join(two, ana, panel(c.centro, fmt.Sprintf(`,"since_seq":%d`, last)))
	if m := again.next(); m.Type != "subscribed" {
		t.Fatalf("suscripción = %s", m.raw)
	}
	live := false
	for i := range 50 {
		m := again.next()
		if m.Type != "order.received" || m.Seq <= last {
			t.Fatalf("mensaje %d, después del %d: %s", i, last, m.raw)
		}
		if live && m.Replayed {
			t.Errorf("uno reenviado (%d) llegó después de uno nuevo", m.Seq)
		}
		live, last = live || !m.Replayed, m.Seq
	}
	arriving.Wait()
	if last != 3+20+5+30 {
		t.Errorf("el último fue el %d, se esperaba el 58", last)
	}
}

// TestTwoHundredClientsOnTwoServersReceiveEverythingInOrder conecta 200 pantallas repartidas en dos servidores mientras
// llegan pedidos de cuatro lados a la vez. Todas reciben todos, en el mismo orden. Al cerrar no queda ninguna goroutine viva.
func TestTwoHundredClientsOnTwoServersReceiveEverythingInOrder(t *testing.T) {
	before := runtime.NumGoroutine()
	e := newEnv(t)
	const clients, writers, each = 200, 4, 25
	many := func(o *realtime.Options) { o.MaxPerOwner = clients } // Todas usan la misma sesión: abrir 200 no es lo que se prueba.
	servers := []*server{e.serve(many), e.serve(many)}
	c := e.company("Mariscos A", "AAA")
	ana := e.person(c, identity.RoleAdmin, false, time.Hour)

	var ready, finished sync.WaitGroup
	ready.Add(clients)
	for i := range clients {
		app := e.join(servers[i%2], ana, panel(c.centro, ""))
		finished.Go(func() {
			if m := app.next(); m.Type != "subscribed" {
				t.Errorf("cliente %d: %s", i, m.raw)
			}
			ready.Done()
			for want := int64(1); want <= writers*each; want++ {
				m, err := app.read(patience)
				if err == nil && m.Type == "heartbeat" {
					want--
					continue
				}
				if err != nil || m.Seq != want {
					t.Errorf("cliente %d: se esperaba el %d y llegó %s (%v)", i, want, m.raw, err)
					return
				}
			}
			app.ws.Close(websocket.StatusNormalClosure, "") //nolint:errcheck // Ya recibió todo.
		})
	}
	ready.Wait()
	for range writers {
		finished.Go(func() { e.emit(c, c.centro, each) })
	}
	finished.Wait()

	for _, s := range servers {
		ctx, cancel := context.WithTimeout(t.Context(), patience)
		if err := s.hub.Close(ctx); err != nil {
			t.Errorf("cerrar el servidor: %v", err)
		}
		cancel()
		s.http.Close()
	}
	// Quedan las de la base y la que escucha avisos de cada servidor. Si una conexión dejara la suya, serían cientos.
	left := 0
	for range 100 {
		if left = runtime.NumGoroutine() - before; left < 30 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if left >= 30 {
		t.Errorf("quedaron %d goroutines de más", left)
	}
}

// TestStaffOnlyJoinTheChannelsOfTheirRole comprueba la separación por rol, sucursal y empresa (ADR-0011): lo que no le toca a
// alguien se rechaza igual exista o no, y los eventos de otra empresa o sucursal no llegan.
func TestStaffOnlyJoinTheChannelsOfTheirRole(t *testing.T) {
	e := newEnv(t)
	s := e.serve(nil)
	a, b := e.company("Mariscos A", "AAA"), e.company("Mariscos B", "BBB")
	waiter := e.person(a, identity.RoleWaiter, true, time.Hour)
	channel := func(branch uuid.UUID, kind string) string { return "branch." + branch.String() + "." + kind }
	station := uuid.NewV7().String()
	link := "tracking.umr_" + strings.Repeat("a", 43)

	allowed := []string{channel(a.centro, "orders"), channel(a.centro, "floor"), "user." + waiter.id.String()}
	forbidden := []string{channel(a.centro, "cashier"), channel(a.centro, "approvals"), channel(a.centro, "kitchen."+station), channel(a.norte, "orders"),
		channel(b.centro, "orders"), channel(uuid.NewV7(), "orders"), "user." + uuid.NewV7().String(), link}
	malformed := []string{"todo", "branch.x.orders", channel(a.centro, "almacen"), channel(a.centro, "kitchen"), channel(a.centro, "orders.x"),
		strings.ToUpper(channel(a.centro, "orders")), "branch." + strings.ToUpper(a.centro.String()) + ".orders", ""}
	all := append(append(append([]string{}, allowed...), forbidden...), malformed...)
	list, _ := json.Marshal(all) // Una lista de textos siempre se puede convertir.
	app := e.join(s, waiter, `{"type":"subscribe","channels":`+string(list)+`}`)

	m := app.next()
	if fmt.Sprint(m.Channels) != fmt.Sprint(allowed) {
		t.Errorf("aceptados = %v, se esperaba %v", m.Channels, allowed)
	}
	want := map[string]string{}
	for _, ch := range forbidden {
		want[ch] = "FORBIDDEN"
	}
	for _, ch := range malformed {
		want[ch] = "VALIDATION_FAILED"
	}
	for _, r := range m.Rejected {
		if want[r.Channel] != r.Code {
			t.Errorf("%q se rechazó con %s, se esperaba %q", r.Channel, r.Code, want[r.Channel])
		}
		delete(want, r.Channel)
	}
	if len(want) != 0 {
		t.Errorf("faltó rechazar %v", want)
	}

	e.emit(b, b.centro, 2)
	e.emit(a, a.norte, 2)
	e.emit(a, a.centro, 1)
	if m := app.next(); m.Type != "order.received" || m.Seq != 3 {
		t.Errorf("llegó %s; se esperaba solo el de su sucursal, el tercero de su empresa", m.raw)
	}
}

// TestClosingTheSessionEndsTheConnection comprueba que cerrar sesión, sacarla de todos lados o dar de baja a alguien termina
// su conexión con su motivo y sin que la app se reconecte (1000), de inmediato y no hasta el latido; y que la sesión que se
// queda, se queda.
func TestClosingTheSessionEndsTheConnection(t *testing.T) {
	e := newEnv(t)
	s := e.serve(func(o *realtime.Options) { o.Heartbeat = time.Hour }) // Sin latidos: lo que llegue es por el aviso.
	c := e.company("Mariscos A", "AAA")
	ctx := t.Context()

	ended := func(app *client, reason string) {
		t.Helper()
		if m := app.next(); m.Type != "session_ended" || m.Reason != reason {
			t.Errorf("se esperaba session_ended por %s: %s", reason, m.raw)
		}
		if code := app.closed(); code != websocket.StatusNormalClosure {
			t.Errorf("se cerró con %d", code)
		}
	}
	joined := func(who staff) *client {
		t.Helper()
		app := e.join(s, who, panel(c.centro, ""))
		app.next()
		return app
	}

	ana := e.person(c, identity.RoleCashier, true, time.Hour)
	tablet, office := joined(ana), staff{id: ana.id, session: e.session(c, ana.id, time.Hour)}
	desk := joined(office)
	if _, err := e.db.Store.RevokeSession(ctx, ana.session, auth.ReasonReplacedOnDevice, time.Now()); err != nil {
		t.Fatal(err)
	}
	ended(tablet, "logged_out")
	third := staff{id: ana.id, session: e.session(c, ana.id, time.Hour)}
	phone := joined(third)
	if _, err := e.db.Store.RevokeUserSessions(ctx, ana.id, auth.ReasonPasswordChanged, &office.session, time.Now()); err != nil {
		t.Fatal(err)
	}
	ended(phone, "logged_out_everywhere")
	e.emit(c, c.centro, 1)
	if m := desk.next(); m.Type != "order.received" {
		t.Errorf("la sesión que siguió abierta recibió %s", m.raw)
	}

	// Un boleto de una sesión que se cerró antes de usarlo.
	ticket, err := e.tickets.Issue(ctx, auth.TicketOwner{SessionID: &office.session})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Store.RevokeSession(ctx, office.session, auth.ReasonLoggedOut, time.Now()); err != nil {
		t.Fatal(err)
	}
	ended(desk, "logged_out")
	late, _, err := websocket.Dial(ctx, s.http.URL+"?ticket="+ticket.Token, nil)
	if err != nil {
		t.Fatal(err)
	}
	ended(&client{t: t, ws: late}, "logged_out")
}

// TestPairingADeviceAgainEndsItsOldConnection comprueba que volver a emparejar un dispositivo, que cierra sus sesiones, corta
// también la conexión que tenía abierta, de inmediato. Un código que no sirve no toca nada.
func TestPairingADeviceAgainEndsItsOldConnection(t *testing.T) {
	e := newEnv(t)
	s := e.serve(func(o *realtime.Options) { o.Heartbeat = time.Hour }) // Sin latidos: lo que llegue es por el aviso.
	c := e.company("Mariscos A", "AAA")
	ctx, now := t.Context(), time.Now()
	ana := e.person(c, identity.RoleCashier, true, time.Hour)
	var device uuid.UUID
	if err := e.db.Store.InCompany(ctx, c.id, func(q *sqlcgen.Queries) error {
		d, err := q.CreateDevice(ctx, sqlcgen.CreateDeviceParams{CompanyID: c.id, BranchID: c.centro, Name: "Tablet", Kind: "tablet"})
		device = d.ID
		return err
	}); err != nil {
		t.Fatal(err)
	}
	_, hash := auth.NewToken(auth.PrefixSession)
	session, err := e.db.Store.CreateSession(ctx, auth.NewSession{TokenHash: hash, Kind: auth.KindPIN, UserID: ana.id, CompanyID: &c.id, DeviceID: &device,
		IdleTimeout: time.Hour, ExpiresAt: now.Add(12 * time.Hour), Now: now})
	if err != nil {
		t.Fatal(err)
	}
	tablet := e.join(s, staff{id: ana.id, session: session}, panel(c.centro, ""))
	tablet.next()

	_, code := auth.NewToken(auth.PrefixDevice) // Solo importa la huella: aquí el código no lo escribe nadie.
	_, token := auth.NewToken(auth.PrefixDevice)
	if err := e.db.Store.CreatePairingCode(ctx, c.id, c.centro, device, code, now.Add(time.Minute), now); err != nil {
		t.Fatal(err)
	}
	if _, _, found, err := e.db.Store.RedeemPairingCode(ctx, token, token, now); err != nil || found {
		t.Fatalf("un código inventado: %v, %v", found, err)
	}
	if id, _, found, err := e.db.Store.RedeemPairingCode(ctx, code, token, now); err != nil || !found || id != device {
		t.Fatalf("emparejar otra vez: %v, %v, %v", id, found, err)
	}
	if m := tablet.next(); m.Type != "session_ended" || m.Reason != "device_revoked" {
		t.Errorf("al emparejar otra vez llegó %s", m.raw)
	}
}

// TestOpeningTooManyConnectionsClosesTheOldest comprueba el tope por dueño: al pasarse se cierra la más antigua, con un código
// con el que la app no vuelve, y las demás siguen. Cada sesión y cada pedido tienen el suyo.
func TestOpeningTooManyConnectionsClosesTheOldest(t *testing.T) {
	e := newEnv(t)
	s := e.serve(func(o *realtime.Options) { o.MaxPerOwner = 2 })
	c := e.company("Mariscos A", "AAA")
	ana, luis := e.person(c, identity.RoleAdmin, false, time.Hour), e.person(c, identity.RoleAdmin, false, time.Hour)
	joined := func(who staff) *client {
		t.Helper()
		app := e.join(s, who, panel(c.centro, ""))
		app.next()
		return app
	}
	other, first, second, third := joined(luis), joined(ana), joined(ana), joined(ana)
	if code := first.closed(); code != websocket.StatusPolicyViolation {
		t.Errorf("la más antigua se cerró con %d", code)
	}
	fourth := joined(ana) // La primera ya no cuenta: ahora la más antigua es la segunda.
	if code := second.closed(); code != websocket.StatusPolicyViolation {
		t.Errorf("la segunda se cerró con %d", code)
	}
	e.emit(c, c.centro, 1)
	for name, app := range map[string]*client{"de otra persona": other, "tercera": third, "cuarta": fourth} {
		if m := app.next(); m.Type != "order.received" {
			t.Errorf("la %s recibió %s", name, m.raw)
		}
	}
}

// TestHeartbeatExpiresIdleSessionsAndUpdatesPermissions comprueba lo que se revisa en cada latido: una sesión sin uso vence
// aunque la conexión siga abierta (ADR-0034), quien pierde un permiso pierde el canal pero no la conexión, y a quien le
// quitan la sucursal lo saca.
func TestHeartbeatExpiresIdleSessionsAndUpdatesPermissions(t *testing.T) {
	e := newEnv(t)
	s := e.serve(func(o *realtime.Options) { o.Heartbeat = 100 * time.Millisecond })
	c := e.company("Mariscos A", "AAA")
	ctx := t.Context()

	idle := e.join(s, e.person(c, identity.RoleCashier, true, 400*time.Millisecond), panel(c.centro, ""))
	idle.next()
	if m := idle.next(); m.Type != "session_ended" || m.Reason != "expired" {
		t.Errorf("una sesión sin uso: %s", m.raw)
	}

	ana := e.person(c, identity.RoleWaiter, true, time.Hour)
	app := e.join(s, ana, fmt.Sprintf(`{"type":"subscribe","channels":["branch.%s.orders","branch.%[1]s.floor"]}`, c.centro))
	app.next()
	if _, err := e.db.Admin.Exec(ctx, "UPDATE memberships SET can_take_orders = false WHERE user_id = $1", ana.id); err != nil {
		t.Fatal(err)
	}
	if m := app.next(); m.Type != "subscribed" || len(m.Channels) != 1 || !strings.HasSuffix(m.Channels[0], ".floor") || len(m.Rejected) != 1 || m.Rejected[0].Code != "FORBIDDEN" {
		t.Errorf("al perder «Atender pedidos»: %s", m.raw)
	}
	if _, err := e.db.Admin.Exec(ctx, "UPDATE memberships SET archived_at = now() WHERE user_id = $1", ana.id); err != nil {
		t.Fatal(err)
	}
	if m := app.next(); m.Type != "session_ended" || m.Reason != "access_removed" {
		t.Errorf("al darla de baja: %s", m.raw)
	}
}

// TestHeartbeatNumberIsSafeToResumeFrom comprueba la promesa del latido: cuando dice «vamos en el N», todos los eventos hasta
// el N ya le llegaron. Si no, la app reanudaría desde N y perdería los que faltaban.
func TestHeartbeatNumberIsSafeToResumeFrom(t *testing.T) {
	e := newEnv(t)
	s := e.serve(func(o *realtime.Options) { o.Heartbeat = 15 * time.Millisecond })
	c := e.company("Mariscos A", "AAA")
	app := e.join(s, e.person(c, identity.RoleAdmin, false, time.Hour), panel(c.centro, ""))
	var writing sync.WaitGroup
	writing.Go(func() { e.emit(c, c.centro, 150) })
	defer writing.Wait()
	last, beats := int64(0), 0
	for last < 150 {
		m, err := app.read(patience)
		if err != nil {
			t.Fatal(err)
		}
		switch m.Type {
		case "order.received":
			last = m.Seq
		case "heartbeat":
			beats++
			if *m.HeadSeq > last {
				t.Fatalf("un latido dijo %d y solo había llegado hasta el %d", *m.HeadSeq, last)
			}
		}
	}
	if beats == 0 {
		t.Error("no llegó ningún latido: la prueba no revisó nada")
	}
}

// TestTooManyMissedEventsAskForAResync comprueba que, si faltan más de los que se reenvían, o la app dice un número que
// todavía no existe, se le pide empezar de nuevo; y que la suscripción ya quedó.
func TestTooManyMissedEventsAskForAResync(t *testing.T) {
	e := newEnv(t)
	s := e.serve(func(o *realtime.Options) { o.MaxReplay = 5 })
	c := e.company("Mariscos A", "AAA")
	ana := e.person(c, identity.RoleAdmin, false, time.Hour)
	e.emit(c, c.centro, 6)
	// Una lista y no un map: Go recorre un map en un orden distinto cada vez, y aquí el orden importa. El caso del 6 agrega
	// un evento, así que va al último; antes del 1, a ese ya le faltarían 6 y no 5.
	for _, tc := range []struct {
		since int
		want  string
	}{{0, "resync_required"}, {99, "resync_required"}, {1, "order.received"}, {6, ""}} {
		since, want := tc.since, tc.want
		app := e.join(s, ana, panel(c.centro, fmt.Sprintf(`,"since_seq":%d`, since)))
		app.next()
		if want == "" { // Está al día: lo siguiente es lo nuevo.
			e.emit(c, c.centro, 1)
			if m := app.next(); m.Seq != 7 || m.Replayed {
				t.Errorf("desde el 6: %s", m.raw)
			}
			continue
		}
		if m := app.next(); m.Type != want || (want == "resync_required" && *m.HeadSeq < 6) {
			t.Errorf("desde el %d: %s; se esperaba %s", since, m.raw, want)
		}
	}
}

// TestMessagesOutsideTheContractCloseTheConnection comprueba que lo que no es del contrato cierra con 1008, que la app no
// reintenta: es un error suyo.
func TestMessagesOutsideTheContractCloseTheConnection(t *testing.T) {
	e := newEnv(t)
	s := e.serve(nil)
	c := e.company("Mariscos A", "AAA")
	ana := e.person(c, identity.RoleAdmin, false, time.Hour)
	many := strings.TrimSuffix(strings.Repeat(`"x",`, 51), ",")
	for name, text := range map[string]string{"no es JSON": "hola", "otro tipo": `{"type":"resume","channels":["x"]}`, "sin canales": `{"type":"subscribe","channels":[]}`,
		"51 canales": `{"type":"subscribe","channels":[` + many + `]}`, "un campo de más": `{"type":"subscribe","channels":["x"],"sinceSeq":1}`,
		"número negativo": `{"type":"subscribe","channels":["x"],"since_seq":-1}`, "dos mensajes juntos": `{"type":"subscribe","channels":["x"]}{}`} {
		if code := e.join(s, ana, text).closed(); code != websocket.StatusPolicyViolation {
			t.Errorf("%s: se cerró con %d", name, code)
		}
	}
	flood := e.join(s, ana, panel(c.centro, ""))
	for range 40 {
		// Puede fallar al escribir: el servidor ya cerró. Es lo que se espera.
		if err := flood.ws.Write(t.Context(), websocket.MessageText, []byte(panel(c.centro, ""))); err != nil {
			break
		}
	}
	if code := flood.closed(); code != websocket.StatusPolicyViolation {
		t.Errorf("una app que no para de escribir: se cerró con %d", code)
	}
}

// TestEventsArriveAfterTheListenerIsCut comprueba que, si se corta la conexión que escucha a PostgreSQL, el servidor vuelve a
// escuchar y entrega lo que pasó mientras tanto. Sin latidos que ayuden.
func TestEventsArriveAfterTheListenerIsCut(t *testing.T) {
	e := newEnv(t)
	s := e.serve(func(o *realtime.Options) { o.Heartbeat = time.Hour })
	c := e.company("Mariscos A", "AAA")
	app := e.join(s, e.person(c, identity.RoleAdmin, false, time.Hour), panel(c.centro, ""))
	app.next()
	e.emit(c, c.centro, 1)
	app.next() // Ya estaba escuchando.
	var cut int
	if err := e.db.Admin.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE pg_terminate_backend(pid)) FROM pg_stat_activity
		WHERE datname = current_database() AND query LIKE 'LISTEN%'`).Scan(&cut); err != nil || cut != 1 {
		t.Fatalf("se cortaron %d conexiones (%v)", cut, err)
	}
	e.emit(c, c.centro, 2)
	for want := int64(2); want <= 3; want++ {
		if m := app.next(); m.Seq != want {
			t.Errorf("se esperaba el %d: %s", want, m.raw)
		}
	}
}

// TestShutdownTellsAppsToReconnect comprueba el apagado: 1001, y después no se acepta a nadie.
func TestShutdownTellsAppsToReconnect(t *testing.T) {
	e := newEnv(t)
	s := e.serve(nil)
	c := e.company("Mariscos A", "AAA")
	ana := e.person(c, identity.RoleAdmin, false, time.Hour)
	app := e.join(s, ana, panel(c.centro, ""))
	app.next()
	code := make(chan websocket.StatusCode, 1)
	go func() { code <- app.closed() }()
	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	if err := s.hub.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if got := <-code; got != websocket.StatusGoingAway {
		t.Errorf("se cerró con %d", got)
	}
	if got := e.connect(s, auth.TicketOwner{SessionID: &ana.session}).closed(); got != websocket.StatusGoingAway {
		t.Errorf("una conexión nueva se cerró con %d", got)
	}
}

// TestCustomerOnlyHearsAboutTheirOwnOrder comprueba el canal del cliente (CU-003): solo el de su enlace; le avisa cuando
// cambia su pedido y no cuando cambia otro; y nunca ve el número de la empresa.
func TestCustomerOnlyHearsAboutTheirOwnOrder(t *testing.T) {
	e := newEnv(t)
	s := e.serve(func(o *realtime.Options) { o.Heartbeat = 50 * time.Millisecond })
	c := e.company("Mariscos A", "AAA")
	place := func(key string) (link string, owner auth.TicketOwner) {
		t.Helper()
		link, hash := auth.NewToken(auth.PrefixTracking)
		day := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
		if _, err := e.db.Store.CreateOnlineOrder(t.Context(), ordering.NewOrder{PlaceRequest: ordering.PlaceRequest{Key: "0193a1b2-" + key, Hash: "h", TrackingHash: hash,
			Mode: ordering.Pickup, CustomerName: "Cliente de prueba", Phone: ordering.Phone{Text: "3120000000", Key: "3120000000"},
			Payment: ordering.Payment{Method: ordering.Cash, Timing: ordering.OnReceipt}}, CompanyID: c.id, BranchID: c.centro, Currency: "MXN",
			BusinessDate: day, DeliveryDate: day, DeliveryFeeCents: new(int64), CreatedAt: day}); err != nil {
			t.Fatal(err)
		}
		order, found, err := e.db.Store.OrderOfLink(t.Context(), hash)
		if err != nil || !found {
			t.Fatal(found, err)
		}
		return link, auth.TicketOwner{Order: &order}
	}
	mine, me := place("mio")
	other, them := place("otro")

	app := e.connect(s, me)
	if hello := app.next(); hello.Type != "hello" || hello.HeadSeq != nil {
		t.Errorf("el saludo de un cliente = %s", hello.raw)
	}
	app.send(fmt.Sprintf(`{"type":"subscribe","channels":["tracking.%s","tracking.%s","branch.%s.orders","tracking.x"]}`, mine, other, c.centro))
	if m := app.next(); len(m.Channels) != 1 || m.Channels[0] != "tracking."+mine || len(m.Rejected) != 3 {
		t.Errorf("suscripción de un cliente = %s", m.raw)
	}

	// Las transiciones llegan en la 1.5.2: aquí se cambia la orden y se guarda un evento, como lo harán.
	change := func(owner auth.TicketOwner) {
		t.Helper()
		err := e.db.Store.InCompanyEmitting(t.Context(), c.id, func(*sqlcgen.Queries) ([]events.Event, error) {
			if _, err := e.db.Admin.Exec(t.Context(), "UPDATE orders SET status = 'open', version = version + 1 WHERE id = $1", owner.Order.OrderID); err != nil {
				return nil, err
			}
			return []events.Event{ordering.ReceivedEvent(owner.Order.OrderID, c.centro, "MACH-1", ordering.Pickup, time.Now())}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	change(them)
	change(me)
	m := app.next()
	if m.Type != "tracking.updated" || fmt.Sprint(m.Data) != "map[revision:2 status:confirmed]" || strings.Contains(m.raw, "seq") || strings.Contains(m.raw, me.Order.OrderID.String()) {
		t.Errorf("el aviso al cliente = %s", m.raw)
	}
	for {
		beat, err := app.read(patience)
		if err != nil {
			t.Fatal(err)
		}
		if beat.Type != "heartbeat" {
			t.Errorf("llegó algo más: %s", beat.raw)
		}
		if beat.HeadSeq != nil {
			t.Errorf("el latido de un cliente trae el número: %s", beat.raw)
		}
		break
	}
	app.send(`{"type":"subscribe","channels":["tracking.` + mine + `"],"since_seq":0}`)
	if code := app.closed(); code != websocket.StatusPolicyViolation {
		t.Errorf("un cliente que pide lo perdido: se cerró con %d", code)
	}
}
