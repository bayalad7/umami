package httpapi

import (
	"bytes"    // El cuerpo leído y la respuesta copiada.
	"context"  // context.WithoutCancel para guardar la respuesta aunque el cliente se haya ido.
	"io"       // Leer el cuerpo completo.
	"net/http" // Handlers.
	"regexp"   // El formato de la llave.
	"strconv"  // Retry-After.

	"github.com/bayalad7/umami/backend/internal/idempotency"
)

// idempotencyKeyRE es el formato de una llave (el mismo del parámetro IdempotencyKey del contrato y del CHECK de
// idempotency_keys.key): de 16 a 64 letras, números, guion o guion bajo.
var idempotencyKeyRE = regexp.MustCompile(`^[A-Za-z0-9_-]{16,64}$`)

// replayedHeaders son los encabezados de la respuesta que se guardan para repetirla. X-Request-Id no: el de la
// repetición es el de la petición nueva.
var replayedHeaders = []string{"Content-Type", "Cache-Control", "ETag"}

// capture es un http.ResponseWriter que pasa todo al de verdad y además copia el código y el cuerpo, para guardarlos
// con la llave.
//
// Cómo funciona: «incrusta» el ResponseWriter original (un campo sin nombre). Así capture tiene todos sus métodos
// (Header, por ejemplo) sin escribirlos; solo se reescriben WriteHeader y Write, que son los que hay que copiar.
type capture struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

// WriteHeader copia el código y lo manda.
func (c *capture) WriteHeader(code int) {
	c.status = code
	c.ResponseWriter.WriteHeader(code)
}

// Write copia los bytes y los manda. Si el handler escribe sin llamar antes a WriteHeader, el código es 200 (así lo
// hace net/http), y capture empieza con status 200 por lo mismo.
func (c *capture) Write(b []byte) (int, error) {
	c.body.Write(b) // Escribir en un bytes.Buffer nunca falla.
	return c.ResponseWriter.Write(b)
}

// idempotencyKey lee el encabezado Idempotency-Key; si falta o está mal formado responde 400 y devuelve ok = false.
func (h *handlers) idempotencyKey(w http.ResponseWriter, r *http.Request) (string, bool) {
	value := r.Header.Get("Idempotency-Key")
	if value == "" {
		writeProblem(w, r, h.logger, Problem{Status: http.StatusBadRequest, Code: CodeIdempotencyKeyRequired,
			Title: "Falta Idempotency-Key", Detail: "Toda escritura lleva el encabezado Idempotency-Key (un UUIDv7 nuevo por intento)."})
		return "", false
	}
	if !idempotencyKeyRE.MatchString(value) {
		h.badRequest(w, r, FieldError{Pointer: "Idempotency-Key", Code: CodeValidationFailed,
			Message: "La llave tiene que tener de 16 a 64 letras, números, guiones o guiones bajos."})
		return "", false
	}
	return value, true
}

// idempotent es el middleware de las escrituras con Idempotency-Key (routeSpec.Idempotent; ADR-0013, P-046).
//
// Cómo funciona:
//  1. Sin llave: 400 IDEMPOTENCY_KEY_REQUIRED. Con una llave mal formada: 400 VALIDATION_FAILED.
//  2. Lee el cuerpo completo (para su huella) y lo vuelve a poner en la petición para el handler.
//  3. Toma la llave. Si no la puede tomar, idempotency.Decide dice qué responder: la respuesta guardada (con
//     Idempotency-Replayed: true), 409 IDEMPOTENCY_IN_PROGRESS con Retry-After o 422 IDEMPOTENCY_KEY_REUSED.
//  4. Si la tomó, corre el handler copiando su respuesta: un 5xx o un 403 dejan la llave libre; cualquier otra se guarda.
//
// Por qué un 403 no se guarda: aquí adentro solo quiere decir que falta la autorización del administrador, o que la que se mandó
// no sirve (CU-024). No se hizo nada, y la misma petición se repite con X-Approval-Token; si se guardara, el reintento ya
// autorizado recibiría otra vez «hace falta autorización». El permiso de la persona se revisa antes, afuera.
//
// Va DENTRO de la sesión, la empresa y el permiso (ver wrap): una petición sin permiso no deja llave guardada.
func (h *handlers) idempotent(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal, _ := principalFrom(r.Context()) // requireSession y requireCompany ya pasaron.
		value, ok := h.idempotencyKey(w, r)
		if !ok {
			return
		}
		// io.ReadAll lee hasta el final; MaxBytesReader corta si pasa del máximo (el mismo de decodeJSON).
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, bodyLimit(r)))
		if err != nil {
			h.badRequest(w, r, jsonFieldError(err))
			return
		}
		// El handler va a leer el cuerpo otra vez: se le da uno nuevo con los mismos bytes.
		r.Body = io.NopCloser(bytes.NewReader(body))

		key := idempotency.Key{CompanyID: *principal.CompanyID, UserID: principal.UserID, Value: value}
		hash := idempotency.Hash(r.Method, r.URL.Path, body)
		claimed, existing, err := h.idem.ClaimIdempotencyKey(r.Context(), idempotency.Claim{
			Key: key, Method: r.Method, Path: r.URL.Path, RequestHash: hash, Now: h.now()})
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		if !claimed {
			switch idempotency.Decide(existing, hash) {
			case idempotency.Replay:
				for name, v := range existing.Response.Headers {
					w.Header().Set(name, v)
				}
				w.Header().Set("Idempotency-Replayed", "true")
				w.WriteHeader(existing.Response.Status)
				if _, err := w.Write(existing.Response.Body); err != nil {
					h.logger.Warn("no se pudo repetir la respuesta guardada", "error", err)
				}
			case idempotency.InProgressConflict:
				w.Header().Set("Retry-After", strconv.Itoa(idempotency.RetryAfterSeconds))
				writeProblem(w, r, h.logger, Problem{Status: http.StatusConflict, Code: CodeIdempotencyInProgress,
					Title: "La misma petición sigue en curso", Detail: "Espera un momento y vuelve a intentar con la misma llave."})
			case idempotency.Reused:
				writeProblem(w, r, h.logger, Problem{Status: http.StatusUnprocessableEntity, Code: CodeIdempotencyKeyReused,
					Title: "Llave usada con otra petición", Detail: "Esta Idempotency-Key ya se usó con otros datos: genera una nueva para esta petición."})
			}
			return
		}

		c := &capture{ResponseWriter: w, status: http.StatusOK}
		next(c, r)
		// WithoutCancel: si el cliente cerró la conexión, su contexto ya está cancelado, pero la acción sí ocurrió y su
		// respuesta tiene que quedar guardada para el reintento.
		ctx := context.WithoutCancel(r.Context())
		if c.status >= http.StatusInternalServerError || c.status == http.StatusForbidden {
			if err := h.idem.FailIdempotencyKey(ctx, key); err != nil {
				h.logger.Error("no se pudo liberar la llave de idempotencia", "error", err, "request_id", requestIDFrom(r.Context()))
			}
			return
		}
		headers := map[string]string{}
		for _, name := range replayedHeaders {
			if v := c.Header().Get(name); v != "" {
				headers[name] = v
			}
		}
		if err := h.idem.CompleteIdempotencyKey(ctx, key, idempotency.Response{Status: c.status, Headers: headers, Body: c.body.Bytes()}, h.now()); err != nil {
			// La respuesta ya se mandó; solo se pierde poder repetirla. Se registra para revisarlo.
			h.logger.Error("no se pudo guardar la respuesta de la llave", "error", err, "request_id", requestIDFrom(r.Context()))
		}
	}
}
