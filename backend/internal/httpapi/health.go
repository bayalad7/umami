package httpapi

import (
	"context"  // context.WithTimeout: un tiempo máximo para el ping a la base.
	"log/slog" // Registro estructurado de la librería estándar.
	"net/http" // Servidor y tipos HTTP de la librería estándar.
	"time"     // Duración del tiempo máximo.
)

// HealthResponse es el cuerpo de GET /health.
//
// Las etiquetas `json:"..."` dicen cómo se llama cada campo en el JSON: en el código el campo
// es Status (exportado, con mayúscula) y en la respuesta sale como "status".
type HealthResponse struct {
	// Status siempre es "ok" si el servidor responde.
	Status string `json:"status"`
	// Version es la versión del binario, inyectada al compilar (o "dev" en desarrollo).
	Version string `json:"version"`
}

// ReadyResponse es el cuerpo de GET /ready cuando todo responde (Readiness del contrato).
type ReadyResponse struct {
	// Status siempre es "ready" en una respuesta 200.
	Status string `json:"status"`
	// Database es "ok": PostgreSQL contestó el ping.
	Database string `json:"database"`
}

// Pinger es lo que /ready necesita de la base: poder preguntarle si contesta.
//
// Es una interfaz de un solo método. *pgxpool.Pool ya tiene Ping(ctx) error, así que la cumple sin
// declararlo; en las pruebas se usa uno falso que contesta lo que la prueba quiera. Así httpapi no
// depende de pgx ni del store (CLAUDE.md: solo internal/store habla con PostgreSQL).
type Pinger interface {
	Ping(ctx context.Context) error
}

// readyTimeout es cuánto espera /ready a que la base conteste. Si tarda más, para un balanceador
// la API no está lista.
const readyTimeout = 2 * time.Second

// healthHandler devuelve el handler de GET /health: el proceso está vivo. Nunca toca la base.
//
// Es una función que devuelve otra función (un closure): la función interna «recuerda»
// version y logger sin variables globales. Empieza con minúscula, así que no se exporta.
func healthHandler(version string, logger *slog.Logger) http.HandlerFunc {
	// http.HandlerFunc es un tipo función que cumple la interfaz http.Handler.
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, logger, http.StatusOK, HealthResponse{Status: "ok", Version: version})
	}
}

// readyHandler devuelve el handler de GET /ready: si la API puede atender, hoy, si PostgreSQL
// contesta.
//
// Por qué separado de /health: Docker usa /health para decidir si reinicia el contenedor, y
// reiniciar la API no arregla una base caída; /ready es para el balanceador y los monitores
// (contrato 0.3.0, P-050).
func readyHandler(db Pinger, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// WithTimeout crea un contexto que se cancela solo a los 2 segundos; cancel lo libera antes
		// si el ping termina primero. Partimos del contexto de la petición: si el cliente se va,
		// también se cancela.
		ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			logger.Warn("la base de datos no responde", "error", err, "request_id", requestIDFrom(r.Context()))
			writeProblem(w, r, logger, Problem{
				Status: http.StatusServiceUnavailable,
				Code:   CodeServiceUnavailable,
				Title:  "Servicio no disponible",
				Detail: "La base de datos no responde.",
			})
			return
		}
		writeJSON(w, logger, http.StatusOK, ReadyResponse{Status: "ready", Database: "ok"})
	}
}
