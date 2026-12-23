// Package idempotency tiene las reglas de las llaves de idempotencia (ADR-0013, contracts/README.md §Idempotencia):
// repetir una escritura con la misma Idempotency-Key devuelve la misma respuesta sin repetir el efecto.
//
// Cómo funciona: al llegar una escritura, quien atiende HTTP toma la llave (Store.ClaimIdempotencyKey) con la huella
// de la petición (Hash). Si la toma, corre la acción y guarda la respuesta (CompleteIdempotencyKey), o marca la llave
// fallida si respondió 5xx (FailIdempotencyKey). Si no la toma, Decide dice qué responder: la respuesta guardada, que
// la primera petición sigue en curso o que la llave se usó con otro cuerpo.
//
// Por qué un paquete aparte: httpapi no importa el store (CLAUDE.md, «Reglas de Go»), así que los tipos que comparten
// viven aquí, junto con la decisión, que es lógica pura y se prueba con una tabla, sin PostgreSQL.
//
// Limitación conocida (decisión de Benjamín, sesión 1.3.2): la llave se guarda en una transacción aparte de la acción.
// Si el servidor se cae entre las dos, la llave queda «en curso»; durante StaleAfter el reintento recibe 409 y después
// la acción vuelve a correr. Meter la llave en la transacción de cada acción complicaría todos los handlers.
package idempotency

import (
	"context"       // Cancelación de las consultas.
	"crypto/sha256" // La huella de la petición.
	"encoding/hex"  // La huella en hexadecimal, como se guarda.
	"time"          // Caducidad y abandono.

	"uuid" // Empresa y persona de la llave.
)

// TTL es cuánto vive una llave: 24 horas (contracts/README.md). Después, la misma llave es como una nueva.
const TTL = 24 * time.Hour

// StaleAfter es cuánto se espera a una primera petición que sigue «en curso» antes de darla por abandonada (el
// servidor se cayó a la mitad) y dejar que un reintento vuelva a correr.
const StaleAfter = 60 * time.Second

// RetryAfterSeconds es lo que se pide esperar (Retry-After) cuando la primera petición sigue en curso.
const RetryAfterSeconds = 1

// Status es el estado de una llave guardada (idempotency_keys.status).
type Status string

// Los estados de una llave.
const (
	// InProgress: la primera petición sigue corriendo.
	InProgress Status = "in_progress"
	// Completed: ya tiene su respuesta guardada.
	Completed Status = "completed"
	// Failed: respondió 5xx; un reintento vuelve a correr.
	Failed Status = "failed"
)

// Key identifica una llave: es de una persona en una empresa (la de una persona no choca con la de otra).
type Key struct {
	CompanyID uuid.UUID
	UserID    uuid.UUID
	Value     string // El encabezado Idempotency-Key tal cual.
}

// Claim es lo que se manda al tomar una llave.
type Claim struct {
	Key
	Method, Path string
	// RequestHash es la huella de la petición (Hash).
	RequestHash string
	// Now es el instante de la petición (lo da el reloj del servidor; las pruebas pasan uno fijo).
	Now time.Time
}

// Response es una respuesta guardada para repetirla.
type Response struct {
	Status int
	// Headers son los encabezados que se repiten (Content-Type, ETag).
	Headers map[string]string
	Body    []byte
}

// Record es una llave como está guardada, para decidir qué responder.
type Record struct {
	Method, Path, RequestHash string
	Status                    Status
	// Response es la respuesta guardada; solo vale con Status Completed.
	Response  Response
	CreatedAt time.Time
}

// Store guarda las llaves. *store.Store la cumple (dentro de InCompany); las pruebas usan una en memoria.
type Store interface {
	// ClaimIdempotencyKey toma la llave «en curso». Devuelve claimed = true si la tomó (nueva, o libre porque falló,
	// caducó o quedó abandonada); si no, devuelve cómo está guardada.
	ClaimIdempotencyKey(ctx context.Context, c Claim) (claimed bool, existing Record, err error)
	// CompleteIdempotencyKey guarda la respuesta final de una llave en curso.
	CompleteIdempotencyKey(ctx context.Context, k Key, r Response, now time.Time) error
	// FailIdempotencyKey deja la llave libre después de un 5xx.
	FailIdempotencyKey(ctx context.Context, k Key) error
}

// Hash es la huella de una petición: SHA-256 del método, la ruta y el cuerpo. La misma llave con otra huella es
// IDEMPOTENCY_KEY_REUSED. El método y la ruta entran para que la misma llave en otra ruta también cuente como otra
// petición.
func Hash(method, path string, body []byte) string {
	// sha256.New da un «hash» al que se le van escribiendo bytes; Sum(nil) devuelve la huella de 32 bytes.
	h := sha256.New()
	h.Write([]byte(method + "\n" + path + "\n")) // Write de un hash nunca devuelve error.
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// Outcome es lo que hay que hacer con una petición cuya llave no se pudo tomar.
type Outcome int

// Las respuestas posibles. iota numera las constantes 0, 1, 2… en orden.
const (
	// Replay: la misma petición ya terminó; se repite su respuesta guardada.
	Replay Outcome = iota
	// InProgressConflict: la misma petición sigue corriendo; 409 IDEMPOTENCY_IN_PROGRESS con Retry-After.
	InProgressConflict
	// Reused: la llave se usó con otra petición; 422 IDEMPOTENCY_KEY_REUSED.
	Reused
)

// Decide dice qué responder cuando la llave ya existe y no se pudo tomar. Una huella distinta gana sobre todo lo
// demás: aunque la primera siga en curso, mandar otro cuerpo con la misma llave es un error del cliente.
func Decide(existing Record, requestHash string) Outcome {
	switch {
	case existing.RequestHash != requestHash:
		return Reused
	case existing.Status == Completed:
		return Replay
	default:
		return InProgressConflict
	}
}
