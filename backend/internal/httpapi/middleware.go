package httpapi

import (
	"context"       // Llevar el id de la petición por el contexto.
	"crypto/rand"   // rand.Text: un texto al azar imposible de adivinar.
	"log/slog"      // Registro estructurado.
	"net/http"      // Handler, ResponseWriter y Request.
	"regexp"        // Revisar el id de petición que llega de fuera.
	"runtime/debug" // debug.Stack: la pila de llamadas, para saber dónde fue un panic.
)

// Un middleware es una función que recibe un http.Handler y devuelve otro que hace algo antes
// y/o después de llamarlo. Encadenados forman capas: withRequestID(withRecover(mux)) primero pone
// el id, luego atrapa los panic y al final llega a la ruta. El capítulo 05 de la guía de Go lo
// explica con este código.

// requestIDKey es la llave con la que el id de la petición viaja en el contexto.
//
// Es un tipo propio sin exportar (struct{} vacío): ningún otro paquete puede crear la misma llave,
// así que nadie pisa ni lee nuestro valor por accidente. Es lo que recomienda la documentación de
// context.WithValue en vez de usar un string como llave.
type requestIDKey struct{}

// validRequestID acepta el id que manda un proxy (Caddy) si es corto y sin caracteres raros: así
// un mismo id sigue la petición desde el proxy hasta la API. Si no cumple, se genera uno nuevo.
var validRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// withRequestID pone un id a cada petición: en el encabezado X-Request-Id de la respuesta y en el
// contexto, para que los errores (request_id) y los registros lo lleven.
//
// Por qué así: cuando el personal reporta «me salió un error», el id de la pantalla permite
// encontrar esa petición exacta en los registros (contracts/README.md).
func withRequestID(next http.Handler) http.Handler {
	// http.HandlerFunc convierte una función con la firma correcta en un http.Handler.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !validRequestID.MatchString(id) {
			// rand.Text da al menos 128 bits al azar en base32 (26 caracteres). Con el prefijo se
			// reconoce en un registro: req_K7QX3M9P….
			id = "req_" + rand.Text()
		}
		// El encabezado se pone ANTES de llamar a next: cuando la ruta escriba el cuerpo, los
		// encabezados ya salieron y no se podrían agregar.
		w.Header().Set("X-Request-Id", id)
		// WithContext devuelve una COPIA de la petición con el contexto nuevo; la original no cambia.
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// requestIDFrom lee el id de la petición del contexto; "" si no hay.
//
// ctx.Value devuelve any; el «type assertion» .(string) lo convierte a string. Con la forma de dos
// valores (id, _ :=) no hay panic si el valor no está: id queda vacío.
func requestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string) // Sin valor, id es "" y eso es lo que queremos.
	return id
}

// withRecover atrapa un panic en una ruta, lo registra con su pila y responde 500 INTERNAL_ERROR.
//
// Cómo funciona: defer ejecuta la función al salir de ServeHTTP, incluso si hubo panic; recover()
// detiene el panic y devuelve su valor. Sin esto, net/http también atrapa el panic, pero cierra la
// conexión sin respuesta y el cliente no recibe ni el id para reportarlo.
//
// Por qué así: la regla del proyecto es «nada de panic en la lógica», pero un error de programación
// (un índice fuera de rango) no debe tumbar la petición sin dejar rastro.
func withRecover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					// http.ErrAbortHandler es el panic con el que net/http aborta una respuesta a
					// propósito: se vuelve a lanzar para respetar ese comportamiento.
					if v == http.ErrAbortHandler {
						panic(v)
					}
					logger.Error("panic en una ruta",
						"panic", v,
						"request_id", requestIDFrom(r.Context()),
						"stack", string(debug.Stack()), // La pila dice en qué línea fue.
					)
					writeProblem(w, r, logger, Problem{
						Status: http.StatusInternalServerError,
						Code:   CodeInternalError,
						Title:  "Error interno del servidor",
						Detail: "Algo falló de nuestro lado. Si se repite, comparte el request_id con soporte.",
					})
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// withProblemFallback responde en problem+json cuando ninguna ruta coincide (404) o la ruta existe
// con otro método (405), en vez del texto plano de http.ServeMux.
//
// Cómo funciona: mux.Handler(r) dice qué ruta atendería la petición sin ejecutarla; si el patrón
// sale vacío, no hay ruta. Entonces se ejecuta el handler del mux sobre un statusRecorder, que solo
// guarda el código y el encabezado Allow (el 405 lo trae: «GET, HEAD») y tira el texto. Con eso se
// escribe el error con nuestro formato. Se comprobó el comportamiento de ServeMux con un programa
// en la sesión 1.2.2.
func withProblemFallback(mux *http.ServeMux, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r) // Hay ruta: sigue normal.
			return
		}
		rec := &statusRecorder{header: http.Header{}}
		handler.ServeHTTP(rec, r)
		if rec.status == http.StatusMethodNotAllowed {
			w.Header().Set("Allow", rec.header.Get("Allow"))
			writeProblem(w, r, logger, Problem{
				Status: http.StatusMethodNotAllowed,
				Code:   CodeMethodNotAllowed,
				Title:  "Método no permitido",
				Detail: "Esta ruta no acepta " + r.Method + ". Los métodos permitidos están en el encabezado Allow.",
			})
			return
		}
		writeProblem(w, r, logger, Problem{
			Status: http.StatusNotFound,
			Code:   CodeNotFound,
			Title:  "No encontrado",
			Detail: "No existe la ruta " + r.URL.Path + ".",
		})
	})
}

// statusRecorder es un http.ResponseWriter de mentira: guarda el código y los encabezados y tira
// el cuerpo. Solo lo usa withProblemFallback.
//
// Cumple la interfaz http.ResponseWriter porque tiene sus tres métodos (Header, Write y
// WriteHeader); en Go no hace falta declararlo (capítulo 03 de la guía de Go).
type statusRecorder struct {
	header http.Header
	status int
}

// Header devuelve los encabezados guardados.
func (s *statusRecorder) Header() http.Header { return s.header }

// Write tira el cuerpo (el texto plano del mux) y dice que lo escribió completo.
func (s *statusRecorder) Write(b []byte) (int, error) { return len(b), nil }

// WriteHeader guarda el código de estado.
func (s *statusRecorder) WriteHeader(status int) { s.status = status }

// withCrossOriginProtection rechaza con 403 FORBIDDEN toda petición que cambia algo (POST, PUT, PATCH, DELETE)
// si viene de otro sitio (ADR-0026 §8), con cookie o sin ella: también login, para que un sitio ajeno no pueda
// hacer que el navegador de alguien entre con la cuenta del atacante (login CSRF).
//
// Cómo funciona: http.CrossOriginProtection (librería estándar desde Go 1.25) revisa Sec-Fetch-Site y, si el
// navegador no lo manda, compara Origin con Host. GET, HEAD y OPTIONS siempre pasan, y también las apps nativas
// (no mandan esos encabezados). Se comprobó con un programa en la sesión 1.2.1. SetDenyHandler cambia la respuesta
// de rechazo (texto plano) por nuestro problem+json.
func withCrossOriginProtection(logger *slog.Logger) func(http.Handler) http.Handler {
	cop := http.NewCrossOriginProtection()
	cop.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, r, logger, Problem{
			Status: http.StatusForbidden,
			Code:   CodeForbidden,
			Title:  "Petición de otro sitio",
			Detail: "Por seguridad, esta acción solo se puede hacer desde Umami.",
		})
	}))
	return cop.Handler
}
