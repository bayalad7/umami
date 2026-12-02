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

	// Desde Go 1.22 el patrón puede incluir el método: "GET /health" solo acepta GET (y HEAD).
	// Cualquier otro método recibe 405, que withProblemFallback convierte en problem+json.
	mux.HandleFunc("GET /health", healthHandler(d.Version, d.Logger))
	mux.HandleFunc("GET /ready", readyHandler(d.DB, d.Logger))

	if d.Auth != nil {
		h := &handlers{logger: d.Logger, auth: d.Auth, limiter: d.Limiter, now: d.Now}
		// Cada ruta lleva sus middleware. limitByIP va SOLO en las que comprueban una credencial (contraseña), que
		// es lo que un atacante intentaría adivinar; las demás ya exigen una sesión válida. Así, en un restaurante
		// donde todos los equipos salen a internet con la misma IP, abrir pantallas (GET /v1/auth/session) no
		// gasta la cuota del inicio de sesión (revisión de seguridad de la 1.2.2). Ninguna lleva Idempotency-Key.
		mux.HandleFunc("POST /v1/auth/login", h.limitByIP(h.login))
		mux.HandleFunc("POST /v1/auth/logout", h.requireSession(h.logout))
		mux.HandleFunc("POST /v1/auth/logout-all", h.requireSession(h.logoutAll))
		mux.HandleFunc("GET /v1/auth/session", h.requireSession(h.getSession))
		mux.HandleFunc("PUT /v1/auth/session/company", h.requireSession(h.selectCompany))
		mux.HandleFunc("PUT /v1/auth/password", h.limitByIP(h.requireSession(h.changePassword)))
	}

	// Las capas se leen de adentro hacia afuera: la última que se aplica es la primera que corre.
	var h http.Handler = withProblemFallback(mux, d.Logger)
	h = withCrossOriginProtection(d.Logger)(h)
	h = withRecover(d.Logger)(h)
	h = withRequestID(h)
	return h
}
