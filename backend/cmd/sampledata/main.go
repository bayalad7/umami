// Command sampledata carga datos FICTICIOS en la base de desarrollo y recorre los flujos reales de la API por HTTP,
// para ver qué guarda Umami en cada tabla (pedido de Benjamín, sesión 1.2.2).
//
// Uso (normalmente con scripts/servicios/datos-ficticios.sh, que lee .env y prepara la base):
//
//	go run ./backend/cmd/sampledata
//
// Cómo funciona:
//  1. Crea, con la etiqueta de esta corrida (fecha y hora), dos empresas ficticias con sus sucursales y su personal:
//     una administradora y una cajera con contraseña, un gerente que trabaja en las dos empresas y un mesero que solo
//     entrará con PIN (1.2.3). Los correos usan el dominio reservado .example, que no existe en internet.
//  2. Levanta la API DENTRO de este proceso, por HTTPS en un puerto local (httptest.NewTLSServer): las cookies
//     Secure solo viajan por HTTPS, como en producción. Es el mismo router y el mismo store que cmd/api.
//  3. Recorre los flujos por HTTP de verdad, con un «navegador» por persona (http.Client con su cookiejar): entrar,
//     contraseña mala, correo desconocido, bloqueo por intentos, elegir empresa, cambiar la contraseña, cerrar sesión,
//     cerrar en todos lados y un intento desde otro sitio (CSRF).
//  4. Imprime lo que respondió la API y lo que quedó guardado en cada tabla, leído con el rol umami_owner
//     (MIGRATIONS_DATABASE_URL), el único que puede leer las tablas de autenticación.
//
// Por qué así: las pruebas automáticas usan bases desechables que se borran (CLAUDE.md, reglas de Docker); esto deja
// datos para mirar en pgAdmin. Todo es inventado (CLAUDE.md, «Datos reales»). Cada corrida crea empresas NUEVAS; no
// borra nada. Se niega a correr con UMAMI_ENV=production.
package main

import (
	"context"            // Contexto con cancelación por Ctrl+C.
	"errors"             // Errores con nombre.
	"flag"               // --only: qué escenas correr.
	"fmt"                // El reporte.
	"io"                 // io.Writer: a dónde se escribe el reporte.
	"log/slog"           // Logger de la API dentro del proceso.
	"net/http"           // El cliente HTTP.
	"net/http/cookiejar" // Un «navegador» que guarda cookies.
	"net/http/httptest"  // La API en un puerto local con HTTPS.
	"os"                 // Variables de entorno y salida.
	"os/signal"          // Ctrl+C.
	"strings"            // Cuerpos de petición.
	"syscall"            // SIGTERM.
	"testing/fstest"     // fstest.MapFS: la web de pedidos mínima, en memoria.
	"time"               // La etiqueta de la corrida.

	"github.com/jackc/pgx/v5/pgtype"  // Texto que puede ser nulo y la hora del día de operación.
	"github.com/jackc/pgx/v5/pgxpool" // El pool del dueño para el resumen.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/httpapi"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/platform/config"
	"github.com/bayalad7/umami/backend/internal/realtime"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Password es la contraseña ficticia de todo el personal con correo (se imprime en el reporte).
const Password = "mariscos de la costa 2026"

// newPassword es la que se pone la cajera en el flujo de «cambiar la contraseña».
const newPassword = "camarones al mojo de ajo 2026"

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sampledata:", err)
		os.Exit(1)
	}
}

// person es alguien del personal ficticio.
type person struct {
	id    uuid.UUID
	name  string
	email string // "" = solo PIN.
}

// world es lo que crea una corrida.
type world struct {
	tag                     string
	ola, faro               uuid.UUID // Empresas.
	admin, cajera, gerente  person
	mesero                  person
	unknownEmail, lockEmail string
	// invitee es el correo de Nora, que no tiene cuenta: la escena invitaciones la invita y ella crea su contraseña.
	invitee string
}

// scenes son las escenas, en el orden en que corren (CLAUDE.md, «Datos ficticios»): cada sesión que agrega un flujo
// agrega la suya aquí, sobre el mismo mundo. --only elige cuáles (por omisión, todas).
var scenes = []struct {
	name, description string
	run               func(f *flows) error
}{
	{"auth", "inicio de sesión con contraseña (1.2.2)", (*flows).sceneAuth},
	{"devices", "dispositivos, PIN, personal y autorizaciones (1.2.3)", (*flows).sceneDevices},
	{"catalogo", "el menú de El Machín cargado y editado por la API, agotados y menú público (1.3.2)", (*flows).sceneCatalog},
	{"invitaciones", "invitaciones por correo a una persona nueva y a una cuenta que ya existe (1.3.4)", (*flows).sceneInvitations},
	{"pedidos", "marca, direcciones públicas y la página de pedidos sin sesión (1.4.1)", (*flows).sceneStorefront},
	{"ordenes", "horarios de los pedidos en línea y órdenes de clientes sin sesión (1.4.3)", (*flows).sceneOrders},
	{"envios", "tarifario de envío, tarifa de lluvia y pedidos a domicilio con su costo (1.4.5)", (*flows).sceneDelivery},
	{"seguimiento", "cuenta para transferir, WhatsApp y seguimiento del pedido por su enlace (1.4.6)", (*flows).sceneTracking},
	{"eventos", "el panel que recibe los pedidos al instante y recupera los que se perdió (1.5.1)", (*flows).sceneRealtime},
	{"estados", "quien atiende confirma, prepara, cobra, entrega, rechaza y cancela pedidos (1.5.2)", (*flows).sceneOrderStates},
}

// run hace todo. Recibe los argumentos, las variables de entorno y la salida como parámetros para que la prueba los
// dé a mano.
func run(args []string, lookup config.LookupFunc, out io.Writer) error {
	fs := flag.NewFlagSet("sampledata", flag.ContinueOnError)
	only := fs.String("only", "", "escenas a correr, separadas por comas (auth,devices,catalogo,invitaciones,pedidos,ordenes,envios,seguimiento,eventos,estados); vacío = todas")
	if err := fs.Parse(args); err != nil {
		return err
	}
	selected := map[string]bool{}
	for _, name := range strings.Split(*only, ",") {
		if name = strings.TrimSpace(name); name != "" {
			selected[name] = true
		}
	}
	for name := range selected {
		known := false
		for _, sc := range scenes {
			known = known || sc.name == name
		}
		if !known {
			return fmt.Errorf("--only: no existe la escena %q (hay: auth, devices, catalogo, invitaciones, pedidos, ordenes, envios, seguimiento, eventos, estados)", name)
		}
	}
	// Se revisa aquí, antes de crear nada: la escena ordenes pide platillos del menú que carga la escena catalogo.
	if selected["ordenes"] && !selected["catalogo"] {
		return errors.New("--only: la escena ordenes necesita el menú de la escena catalogo; corre --only catalogo,ordenes")
	}
	// Y la escena envios manda sus pedidos con el platillo y el horario que dejó la escena ordenes.
	if selected["envios"] && !selected["ordenes"] {
		return errors.New("--only: la escena envios necesita los horarios de la escena ordenes; corre --only catalogo,ordenes,envios")
	}
	if selected["seguimiento"] && !selected["ordenes"] {
		return errors.New("--only: la escena seguimiento necesita los horarios de la escena ordenes; corre --only catalogo,ordenes,seguimiento")
	}
	if selected["eventos"] && !selected["ordenes"] {
		return errors.New("--only: la escena eventos necesita los horarios de la escena ordenes; corre --only catalogo,ordenes,eventos")
	}
	if selected["estados"] && !selected["envios"] {
		return errors.New("--only: la escena estados necesita el tarifario de la escena envios; corre --only catalogo,ordenes,envios,estados")
	}
	cfg, err := config.Load(lookup)
	if err != nil {
		return err
	}
	if cfg.Environment == config.Production {
		return errors.New("no se cargan datos ficticios con UMAMI_ENV=production")
	}
	if cfg.MigrationsDatabaseURL == "" {
		return errors.New("falta MIGRATIONS_DATABASE_URL (el resumen lee las tablas de autenticación con umami_owner)")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	st := store.New(pool)

	w, err := createWorld(ctx, st, time.Now())
	if err != nil {
		return err
	}
	svc, err := auth.NewService(ctx, st, st, auth.NewHasher(auth.DefaultPasswordParams, 4), auth.DefaultPolicy, time.Now,
		slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err != nil {
		return err
	}
	for _, p := range []person{w.admin, w.cajera, w.gerente} {
		if err := svc.ResetPassword(ctx, p.email, Password); err != nil {
			return fmt.Errorf("poner la contraseña de %s: %w", p.name, err)
		}
	}

	// La web de pedidos que sirve la API (ADR-0029 §4): la compilada de UMAMI_PEDIDOS_DIR si está en .env; si no, un
	// index.html mínimo en memoria (fstest.MapFS es una carpeta en memoria de la librería estándar), con lo mismo que
	// la API necesita para partirlo. Así la escena pedidos ve las etiquetas de WhatsApp aunque nadie haya compilado
	// apps/pedidos.
	var pedidos *httpapi.PedidosApp
	if cfg.PedidosDir != "" {
		pedidos, err = httpapi.NewPedidosApp(os.DirFS(cfg.PedidosDir))
	} else {
		pedidos, err = httpapi.NewPedidosApp(fstest.MapFS{"index.html": {Data: []byte(minimalPedidosHTML)}})
	}
	if err != nil {
		return err
	}

	// El tiempo real, como en cmd/api: quien escucha los avisos corre en su goroutine hasta que termine el comando.
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	tickets := auth.NewTicketService(st, time.Now)
	hub := realtime.NewHub(realtime.Deps{Events: st, Notices: st, Sessions: tickets, Access: st, Orders: st, Logger: logger}, realtime.DefaultOptions)
	hubCtx, stopHub := context.WithCancel(ctx)
	listening := make(chan struct{})
	go func() { defer close(listening); hub.Run(hubCtx) }()
	defer func() {
		stopHub()
		<-listening // Suelta su conexión antes de que se cierre el pool.
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if err := hub.Close(closeCtx); err != nil {
			logger.Warn("quedaron conexiones de tiempo real sin cerrar", "error", err)
		}
	}()

	// La API de verdad, por HTTPS en un puerto local. El logger de la API escribe en la salida de errores.
	devices := auth.NewDeviceService(svc, st)
	srv := httptest.NewTLSServer(httpapi.NewRouter(httpapi.Deps{
		Version: "datos-ficticios", Logger: logger,
		DB: pool, Auth: svc, Devices: devices, Approvals: auth.NewApprovalService(devices, st), Access: st,
		Menu: st, MenuEditor: st, BranchMenu: st, Storefront: st, Ordering: st, Delivery: st, Orders: ordering.NewService(st), StaffOrders: st, Tracking: st, Realtime: hub, Tickets: tickets, Pedidos: pedidos, Idempotency: st,
		Invitations: auth.NewInvitationService(svc, st), WebURL: cfg.WebURL,
		// 120 y no 30 como cmd/api: aquí todas las personas ficticias salen de la misma IP (127.0.0.1) y las escenas
		// juntas pasan de 30 peticiones con límite por IP. El 429 de la escena auth viene del bloqueo por correo.
		Limiter: auth.NewIPLimiter(120, time.Minute, time.Now),
	}))
	defer srv.Close()

	fmt.Fprintf(out, "Datos ficticios de la corrida %s (todo inventado; correos en el dominio reservado .example)\n\n", w.tag)
	fmt.Fprintf(out, "Empresas: «Mariscos La Ola (ficticia %[1]s)» y «Tacos El Faro (ficticia %[1]s)».\n", w.tag)
	fmt.Fprintf(out, "Personal con contraseña «%s»:\n", Password)
	for _, p := range []person{w.admin, w.cajera, w.gerente} {
		fmt.Fprintf(out, "  - %-28s %s\n", p.name, p.email)
	}
	fmt.Fprintf(out, "  - %-28s (sin correo: entra con PIN; la escena devices se lo pone)\n", w.mesero.name)
	fmt.Fprintf(out, "  - %-28s %s (sin cuenta: la escena invitaciones la invita y ella pone «%s»)\n\n", "Nora Ficticia (MES)",
		w.invitee, inviteePassword)

	f := &flows{srv: srv, out: out, w: w, browsers: map[string]*http.Client{}, store: st}
	for _, sc := range scenes {
		if len(selected) > 0 && !selected[sc.name] {
			continue
		}
		fmt.Fprintf(out, "Escena «%s»: %s, por HTTPS contra %s\n", sc.name, sc.description, srv.URL)
		if err := sc.run(f); err != nil {
			return err
		}
		fmt.Fprintln(out)
	}

	owner, err := pgxpool.New(ctx, cfg.MigrationsDatabaseURL)
	if err != nil {
		return fmt.Errorf("conectar como umami_owner para el resumen: %w", err)
	}
	defer owner.Close()
	return summary(ctx, owner, f, out)
}

// createWorld crea las empresas, sucursales y personal ficticios de esta corrida, por el store y con RLS (como la
// API), y devuelve sus ids.
func createWorld(ctx context.Context, st *store.Store, now time.Time) (world, error) {
	tag := now.Format("0102-150405") // Mes, día, hora, minuto y segundo: único por corrida.
	email := func(who, company string) string {
		return fmt.Sprintf("%s.%s@%s.example", who, strings.ReplaceAll(tag, "-", ""), company)
	}
	w := world{
		tag: tag, ola: uuid.NewV7(), faro: uuid.NewV7(),
		admin:        person{uuid.NewV7(), "Ana Ficticia (ADM)", email("ana", "la-ola")},
		cajera:       person{uuid.NewV7(), "Carla Ficticia (CAJ)", email("carla", "la-ola")},
		gerente:      person{uuid.NewV7(), "Gerardo Ficticio (ADM, 2 empresas)", email("gerardo", "la-ola")},
		mesero:       person{uuid.NewV7(), "Mario Ficticio (MES)", ""},
		unknownEmail: email("nadie", "la-ola"),
		lockEmail:    email("intruso", "la-ola"),
		invitee:      email("nora", "la-ola"),
	}
	type assign struct {
		who   person
		roles []string
		take  bool
	}
	companies := []struct {
		id       uuid.UUID
		name     string
		branches []struct {
			name, folio string
			staff       []assign
		}
	}{
		{w.ola, "Mariscos La Ola (ficticia " + tag + ")", []struct {
			name, folio string
			staff       []assign
		}{
			{"Centro", "OLA", []assign{{w.admin, []string{"ADM"}, true}, {w.cajera, []string{"CAJ"}, true}, {w.mesero, []string{"MES"}, true}}},
			{"Playa", "PLY", []assign{{w.admin, []string{"ADM"}, true}, {w.gerente, []string{"ADM"}, false}}},
		}},
		{w.faro, "Tacos El Faro (ficticia " + tag + ")", []struct {
			name, folio string
			staff       []assign
		}{
			{"Centro", "FAR", []assign{{w.gerente, []string{"ADM", "CAJ"}, true}}},
		}},
	}
	created := map[uuid.UUID]bool{} // Una persona se crea una sola vez, en la primera empresa donde aparece.
	for _, c := range companies {
		err := st.InCompany(ctx, c.id, func(q *sqlcgen.Queries) error {
			if _, err := q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: c.id, Name: c.name}); err != nil {
				return err
			}
			for _, b := range c.branches {
				branch, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{CompanyID: c.id, Name: b.name, FolioPrefix: b.folio,
					Timezone: "America/Mexico_City", Currency: "MXN",
					BusinessDayStartsAt: pgtype.Time{Microseconds: 5 * 3600 * 1_000_000, Valid: true}})
				if err != nil {
					return err
				}
				for _, a := range b.staff {
					if !created[a.who.id] {
						if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: a.who.id, Name: a.who.name,
							Email: pgtype.Text{String: a.who.email, Valid: a.who.email != ""}}); err != nil {
							return err
						}
						created[a.who.id] = true
					}
					m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: c.id, BranchID: branch.ID,
						UserID: a.who.id, CanTakeOrders: a.take})
					if err != nil {
						return err
					}
					for _, role := range a.roles {
						if err := q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: c.id, BranchID: branch.ID, MembershipID: m.ID, Role: role}); err != nil {
							return err
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			return world{}, fmt.Errorf("crear %s: %w", c.name, err)
		}
	}
	// El perfil de IVA de La Ola, como lo pondría la semilla: la API todavía no edita perfiles de impuestos (P-078) y
	// el menú (escena catalogo) lo necesita.
	if _, err := st.CreateVATProfile(ctx, w.ola, 1600); err != nil {
		return world{}, err
	}
	return w, nil
}

// flows recorre los flujos por HTTP y reporta cada paso. Guarda lo que las escenas comparten: un «navegador» por
// persona o equipo y lo que cada escena crea (para el resumen).
type flows struct {
	srv      *httptest.Server
	out      io.Writer
	w        world
	store    *store.Store
	browsers map[string]*http.Client
	// authRan dice si corrió la escena auth (ahí Carla cambia su contraseña por newPassword).
	authRan bool
	// Lo que creó la escena devices (para el resumen).
	devicesRan bool
	branchOla  uuid.UUID
	extraUsers []uuid.UUID
	// Lo que creó la escena catalogo (para el resumen).
	catalogRan bool
	olaCentro  uuid.UUID
	// invitationsRan dice si corrió la escena invitaciones (para el resumen).
	invitationsRan bool
	// Lo que creó la escena pedidos (para el resumen): si corrió y la dirección de cada sucursal.
	storefrontRan bool
	slugs         map[string]string
	// ordersRan dice si corrió la escena ordenes (para el resumen).
	ordersRan bool
	// Lo que la escena ordenes le deja a la escena envios: el artículo (JSON), su total, y el día y la hora de entrega.
	orderItem, orderDay, orderAt string
	orderTotal                   int64
	// deliveryRan dice si corrió la escena envios (para el resumen).
	deliveryRan bool
	// orderSettings es la configuración que Ana guardó en la escena ordenes, para completarla en la escena seguimiento.
	orderSettings string
	// trackingRan dice si corrió la escena seguimiento (para el resumen).
	trackingRan bool
	// realtimeRan dice si corrió la escena eventos (para el resumen).
	realtimeRan bool
	// orderStatesRan dice si corrió la escena estados (para el resumen).
	orderStatesRan bool
}

// browser es un «navegador»: un cliente que confía en el certificado del servidor local y guarda cookies.
func (f *flows) browser() (*http.Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	// Un cliente NUEVO por navegador, con el Transport del servidor (confía en su certificado de prueba) y su propio
	// cookiejar. srv.Client() devuelve siempre el MISMO *http.Client: si se le cambiara el Jar, todas las personas
	// compartirían un solo navegador (era un error de la 1.2.2 que la escena devices encontró).
	return &http.Client{Transport: f.srv.Client().Transport, Jar: jar}, nil
}

// do manda una petición, reporta el resultado y devuelve el código y el cuerpo.
func (f *flows) do(c *http.Client, label, method, path, body string, headers ...string) (int, []byte, error) {
	req, err := http.NewRequest(method, f.srv.URL+path, strings.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "datos-ficticios/"+f.w.tag)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := c.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return 0, nil, err
	}
	fmt.Fprintf(f.out, "  %-64s %s %-28s → %d\n", label, method, shortPath(path), res.StatusCode)
	return res.StatusCode, data, nil
}

// shortPath acorta los ids y los tokens de una ruta para el reporte («/v1/branches/…/devices», «/v1/invitations/umi_…»).
func shortPath(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		switch {
		case len(p) == 36 && strings.Count(p, "-") == 4:
			parts[i] = "…"
		case auth.WellFormed(auth.PrefixInvitation, p):
			parts[i] = auth.PrefixInvitation + "…" // El token del enlace no se imprime completo.
		}
	}
	return strings.Join(parts, "/")
}

// step manda una petición con el navegador de who, marca con ⚠ si el código no es el esperado y devuelve el cuerpo.
func (f *flows) step(who, label, method, path, body string, want int, headers ...string) ([]byte, error) {
	c, ok := f.browsers[who]
	if !ok {
		var err error
		if c, err = f.browser(); err != nil {
			return nil, err
		}
		f.browsers[who] = c
	}
	got, data, err := f.do(c, label, method, path, body, headers...)
	if err != nil {
		return nil, err
	}
	if got != want {
		fmt.Fprintf(f.out, "    ⚠ se esperaba %d: %s\n", want, strings.TrimSpace(string(data)))
	}
	return data, nil
}

// login es el cuerpo de un inicio de sesión.
func login(email, password string) string {
	return fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)
}

// sceneAuth es la escena de inicio de sesión con contraseña (1.2.2). Un error solo se devuelve si falla la conexión;
// los códigos inesperados se marcan con ⚠.
func (f *flows) sceneAuth() error {
	f.authRan = true // Carla cambia aquí su contraseña: la escena pedidos lo necesita saber.
	type step struct {
		who                       string
		label, method, path, body string
		headers                   []string
		want                      int
	}
	w := f.w
	steps := []step{
		{"ana", "Ana entra (una empresa: sale con ella)", "POST", "/v1/auth/login", login(w.admin.email, Password), nil, 200},
		{"ana", "Ana ve su sesión (empresa, sucursales y roles)", "GET", "/v1/auth/session", "", nil, 200},
		{"carla", "Carla escribe mal su contraseña", "POST", "/v1/auth/login", login(w.cajera.email, "otra frase cualquiera"), nil, 401},
		{"carla", "Carla entra", "POST", "/v1/auth/login", login(w.cajera.email, Password), nil, 200},
		{"carla", "Carla cambia su contraseña (cierra sus otras sesiones)", "PUT", "/v1/auth/password",
			fmt.Sprintf(`{"current_password":%q,"new_password":%q}`, Password, newPassword), nil, 200},
		{"carla", "Carla cierra sesión", "POST", "/v1/auth/logout", "", nil, 204},
		{"gerardo", "Gerardo entra (dos empresas: sale sin empresa)", "POST", "/v1/auth/login", login(w.gerente.email, Password), nil, 200},
		{"gerardo", "Gerardo elige Tacos El Faro (token nuevo)", "PUT", "/v1/auth/session/company",
			fmt.Sprintf(`{"company_id":%q}`, w.faro.String()), nil, 200},
		{"gerardo", "Gerardo ve su sesión en El Faro", "GET", "/v1/auth/session", "", nil, 200},
		{"ana2", "Ana entra desde otro equipo", "POST", "/v1/auth/login", login(w.admin.email, Password), nil, 200},
		{"ana2", "Ana cierra sesión en todos lados", "POST", "/v1/auth/logout-all", "", nil, 204},
		{"ana", "El primer equipo de Ana ya no tiene sesión", "GET", "/v1/auth/session", "", nil, 401},
		{"x", "Alguien prueba un correo que no existe", "POST", "/v1/auth/login", login(w.unknownEmail, Password), nil, 401},
		{"x", "Una página de otro sitio intenta iniciar sesión (CSRF)", "POST", "/v1/auth/login", login(w.admin.email, Password),
			[]string{"Sec-Fetch-Site", "cross-site"}, 403},
	}
	for i := 1; i <= 6; i++ {
		want := 401
		if i == 6 {
			want = 429 // El sexto ya encuentra el correo bloqueado.
		}
		steps = append(steps, step{"x", fmt.Sprintf("Intento %d de adivinar la contraseña de «intruso»", i), "POST", "/v1/auth/login",
			login(w.lockEmail, fmt.Sprintf("adivinanza número %d", i)), nil, want})
	}

	for _, s := range steps {
		if _, err := f.step(s.who, s.label, s.method, s.path, s.body, s.want, s.headers...); err != nil {
			return err
		}
	}
	return nil
}

// summary imprime lo que quedó guardado de esta corrida en las tablas de autenticación, leído con umami_owner, y la
// consulta para verlo en pgAdmin.
func summary(ctx context.Context, owner *pgxpool.Pool, f *flows, out io.Writer) error {
	w := f.w
	users := append([]uuid.UUID{w.admin.id, w.cajera.id, w.gerente.id, w.mesero.id}, f.extraUsers...)
	hashes := []string{auth.EmailHash(w.admin.email), auth.EmailHash(w.cajera.email), auth.EmailHash(w.gerente.email),
		auth.EmailHash(w.unknownEmail), auth.EmailHash(w.lockEmail)}

	fmt.Fprintf(out, "\nLo que quedó guardado en la base (rol umami_owner):\n")
	var withPassword, open, closed int
	if err := owner.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM user_credentials WHERE user_id = ANY($1)),
		(SELECT count(*) FROM sessions WHERE user_id = ANY($1) AND revoked_at IS NULL),
		(SELECT count(*) FROM sessions WHERE user_id = ANY($1) AND revoked_at IS NOT NULL)`, users).Scan(&withPassword, &open, &closed); err != nil {
		return err
	}
	fmt.Fprintf(out, "  user_credentials: %d personas con contraseña (hash argon2id, nunca la contraseña)\n", withPassword)
	fmt.Fprintf(out, "  sessions:         %d abiertas y %d cerradas (solo la huella SHA-256 de cada token)\n", open, closed)

	rows, err := owner.Query(ctx, `SELECT kind, count(*) FROM auth_events
		WHERE user_id = ANY($1) OR email_hash = ANY($2) OR company_id = ANY($3) GROUP BY kind ORDER BY kind`,
		users, hashes, []uuid.UUID{w.ola, w.faro})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "  auth_events (registro de accesos):\n")
	for rows.Next() {
		var kind string
		var n int
		if err := rows.Scan(&kind, &n); err != nil {
			rows.Close()
			return err
		}
		fmt.Fprintf(out, "    %-26s %d\n", kind, n)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	var failed int
	var locked *time.Time
	if err := owner.QueryRow(ctx, `SELECT failed_count, locked_until FROM login_attempts WHERE email_hash = $1`,
		auth.EmailHash(w.lockEmail)).Scan(&failed, &locked); err != nil {
		return err
	}
	if locked != nil {
		fmt.Fprintf(out, "  login_attempts:   «intruso» lleva %d fallidos, bloqueado hasta las %s\n", failed, locked.Local().Format("15:04:05"))
	} else {
		fmt.Fprintf(out, "  login_attempts:   «intruso» lleva %d fallidos, sin bloqueo\n", failed)
	}

	if f.devicesRan {
		if err := devicesSummary(ctx, owner, f, out); err != nil {
			return err
		}
	}
	if f.catalogRan {
		if err := catalogSummary(ctx, f, out); err != nil {
			return err
		}
	}
	if f.invitationsRan {
		if err := invitationsSummary(ctx, owner, f, out); err != nil {
			return err
		}
	}
	if f.storefrontRan {
		if err := storefrontSummary(ctx, owner, f, out); err != nil {
			return err
		}
	}
	if f.ordersRan {
		if err := ordersSummary(ctx, owner, f, out); err != nil {
			return err
		}
	}
	if f.deliveryRan {
		if err := deliverySummary(ctx, owner, f, out); err != nil {
			return err
		}
	}
	if f.trackingRan {
		if err := trackingSummary(ctx, owner, f, out); err != nil {
			return err
		}
	}
	if f.realtimeRan {
		if err := realtimeSummary(ctx, owner, f, out); err != nil {
			return err
		}
	}
	if f.orderStatesRan {
		if err := orderStatesSummary(ctx, owner, f, out); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "\nPara verlo en pgAdmin (usuario umami, base umami):\n")
	fmt.Fprintf(out, "  SELECT kind, created_at, host(ip), user_agent FROM auth_events WHERE user_agent = 'datos-ficticios/%s' ORDER BY created_at;\n", w.tag)
	fmt.Fprintf(out, "  SELECT s.kind, u.name, s.created_at, s.expires_at, s.revoked_at, s.revoked_reason FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.user_agent = 'datos-ficticios/%s' ORDER BY s.created_at;\n", w.tag)
	fmt.Fprintf(out, "\nPuedes entrar con estos usuarios desde apps/web cuando exista (1.3.4). Carla ya usa «%s».\n", newPassword)
	return nil
}
