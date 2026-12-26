// Package httpapi traduce peticiones HTTP a llamadas del sistema y respuestas JSON.
//
// No tiene lógica de negocio (CLAUDE.md, «Reglas de Go»): recibe la petición, llama al dominio
// que corresponda y escribe la respuesta. Los errores siempre salen en application/problem+json
// (RFC 9457) y toda respuesta lleva X-Request-Id (contracts/README.md).
package httpapi

import (
	"log/slog" // Registro estructurado de la librería estándar.
	"net/http" // Servidor y tipos HTTP de la librería estándar.
	"time"     // El reloj de las cookies.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/idempotency"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/realtime"
)

// Deps son las piezas que el router necesita del resto del sistema.
//
// Un struct de dependencias en vez de una lista larga de argumentos: agregar una no cambia la firma de
// NewRouter para quien ya la llama.
type Deps struct {
	// Version es la versión del binario que responde GET /health.
	Version string
	// Logger es el registro de la API.
	Logger *slog.Logger
	// DB es lo que GET /ready usa para saber si la base contesta (el pool de pgx la cumple).
	DB Pinger
	// Auth es el servicio de autenticación. Si es nil, las rutas /v1/auth no se registran (las pruebas de salud
	// no lo necesitan); en producción cmd/api siempre lo pasa.
	Auth *auth.Service
	// Limiter es el límite por IP de las rutas de autenticación (ADR-0026 §9). Obligatorio si hay Auth.
	Limiter *auth.IPLimiter
	// Access lee los permisos de una persona en una empresa (el store la cumple). Obligatorio si hay rutas con
	// permiso.
	Access AccessLoader
	// Devices es el servicio de dispositivos, PIN y personal (1.2.3). Si es nil, esas rutas no se registran.
	Devices *auth.DeviceService
	// Approvals es el servicio de autorizaciones del administrador (1.2.3). Si es nil, esas rutas no se registran.
	Approvals *auth.ApprovalService
	// Invitations es el servicio de invitaciones por correo (1.3.4). Si es nil, o si no hay WebURL, esas rutas no se
	// registran.
	Invitations *auth.InvitationService
	// WebURL es la dirección pública de apps/web (config.Config.WebURL, sin «/» al final): con ella se arma el enlace de
	// una invitación.
	WebURL string
	// Menu es lo que las rutas del menú leen y guardan (el store la cumple). Si es nil, esas rutas no se registran.
	Menu MenuStore
	// MenuEditor es lo que usa el editor del menú de la empresa (el store la cumple). Si es nil, esas rutas no se
	// registran.
	MenuEditor MenuEditor
	// Storefront es lo que usan las rutas de la página de pedidos (el store la cumple; ADR-0029). Si es nil, esas rutas
	// no se registran; la página pública necesita además Menu.
	Storefront StorefrontStore
	// Ordering es la configuración de los pedidos en línea de cada sucursal (el store la cumple; ADR-0030). Si es nil (o
	// no hay Menu), esas rutas no se registran.
	Ordering OnlineOrderingStore
	// Delivery es el tarifario de envío de cada sucursal y su tarifa de lluvia (el store la cumple; ADR-0032). Si es nil (o
	// no hay Menu), esas rutas no se registran.
	Delivery DeliveryStore
	// Orders es el servicio que crea las órdenes en línea (1.4.3). Si es nil (o no hay Menu), su ruta no se registra.
	Orders *ordering.Service
	// StaffOrders es lo que usa el personal para ver y atender los pedidos (el store la cumple; 1.5.2, ADR-0035). Si es nil,
	// esas rutas no se registran.
	StaffOrders StaffOrderStore
	// Tracking busca un pedido por su enlace de seguimiento (el store la cumple; ADR-0033). Si es nil, ni su ruta ni su
	// página se registran.
	Tracking TrackingStore
	// Realtime atiende las conexiones de WebSocket y Tickets emite sus boletos (ADR-0034). Si falta uno, sus rutas no se
	// registran.
	Realtime *realtime.Hub
	Tickets  *auth.TicketService
	// Pedidos es la web de pedidos compilada (NewPedidosApp con UMAMI_PEDIDOS_DIR). Si no es nil (y hay Storefront y
	// Menu), la API sirve también la página de cada sucursal en /{slug}, su portada en / y sus archivos en /assets/.
	Pedidos *PedidosApp
	// BranchMenu son los ajustes del menú, las estaciones y lo agotado de una sucursal (el store la cumple). Si es nil
	// (o no hay Menu), esas rutas no se registran.
	BranchMenu BranchMenuStore
	// Idempotency guarda las llaves de idempotencia de las escrituras (el store la cumple; ADR-0013). Si es nil, las
	// rutas marcadas Idempotent no se registran.
	Idempotency idempotency.Store
	// Now es el reloj (time.Now si es nil); las pruebas pasan uno fijo.
	Now func() time.Time
}

// NewRouter arma todas las rutas de la API y devuelve un http.Handler listo para el servidor.
//
// http.Handler es una interfaz: cualquier tipo con el método ServeHTTP la cumple. Devolver la
// interfaz (y no el tipo concreto *http.ServeMux) permite envolver el mux con middleware.
//
// Cómo funciona, de afuera hacia adentro: withRequestID pone el id; withRecover atrapa los panic;
// withCrossOriginProtection rechaza las escrituras que vienen de otro sitio (CSRF, ADR-0026 §8);
// withProblemFallback convierte los 404 y 405 del mux en problem+json; y el mux elige la ruta.
func NewRouter(d Deps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	// ServeMux es el enrutador de la librería estándar: relaciona patrones con handlers.
	mux := http.NewServeMux()

	// Todas las rutas salen de routeTable (routes.go), envueltas con el middleware que pide cada una: así ninguna
	// ruta puede quedar sin permiso declarado. Una sin handler (todavía no implementada) o sin sus dependencias no
	// se registra y responde 404. Desde Go 1.22 el patrón lleva el método: "GET /health" solo acepta GET (y HEAD);
	// otro método recibe 405, que withProblemFallback convierte en problem+json.
	h := &handlers{logger: d.Logger, version: d.Version, db: d.DB, auth: d.Auth, devices: d.Devices, approvals: d.Approvals, invitations: d.Invitations, webURL: d.WebURL, access: d.Access, limiter: d.Limiter, idem: d.Idempotency, menu: d.Menu, editor: d.MenuEditor, branchMenu: d.BranchMenu, storefront: d.Storefront, ordering: d.Ordering, delivery: d.Delivery, orders: d.Orders, staffOrders: d.StaffOrders, tracking: d.Tracking, realtime: d.Realtime, tickets: d.Tickets, pedidos: d.Pedidos, now: d.Now}
	for _, spec := range routeTable() {
		if spec.handler == nil || (spec.Idempotent && d.Idempotency == nil) {
			continue
		}
		f := spec.handler(h)
		if f == nil {
			continue
		}
		mux.HandleFunc(spec.Method+" "+spec.Path, h.wrap(spec, f))
	}

	// La web de pedidos (ADR-0029 §4): páginas HTML y archivos, no operaciones de la API, así que van fuera de
	// routeTable y del contrato (contracts/README.md). Son públicas, de solo lectura, y no chocan con la API: el mux
	// elige el patrón más específico, así que «GET /health» y «GET /v1/…» ganan a «GET /{slug}». «{$}» es solo «/»
	// exacto. Las palabras reservadas de internal/storefront (v1, health, assets…) nunca son direcciones.
	if d.Pedidos != nil && d.Storefront != nil && d.Menu != nil {
		mux.HandleFunc("GET /{$}", h.pedidosHome)
		mux.HandleFunc("GET /{slug}", h.pedidosPage)
		mux.HandleFunc("GET /assets/{file...}", h.pedidosAsset)
		if d.Tracking != nil {
			// La página de seguimiento (ADR-0033). «seguimiento» es una palabra reservada: ninguna sucursal la puede tomar.
			mux.HandleFunc("GET /seguimiento/{tracking_token}", h.pedidosTracking)
		}
	}

	// Las capas se leen de adentro hacia afuera: la última que se aplica es la primera que corre.
	var root http.Handler = withProblemFallback(mux, d.Logger)
	root = withCrossOriginProtection(d.Logger)(root)
	root = withRecover(d.Logger)(root)
	root = withRequestID(root)
	return root
}
