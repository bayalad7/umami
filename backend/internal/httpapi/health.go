// Package httpapi traduce peticiones HTTP a llamadas del sistema y respuestas JSON.
//
// No tiene lógica de negocio (CLAUDE.md, «Reglas de Go»): recibe la petición, llama al dominio
// que corresponda y escribe la respuesta. Por ahora solo tiene la ruta de salud.
package httpapi

import (
	"encoding/json" // Convierte valores de Go a JSON.
	"log/slog"      // Registro estructurado de la librería estándar.
	"net/http"      // Servidor y tipos HTTP de la librería estándar.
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

// NewRouter arma todas las rutas de la API y devuelve un http.Handler listo para el servidor.
//
// http.Handler es una interfaz: cualquier tipo con el método ServeHTTP la cumple. Devolver la
// interfaz (y no el tipo concreto *http.ServeMux) permite agregar después middleware
// (autenticación, registro de peticiones) sin cambiar a quien llama.
func NewRouter(version string, logger *slog.Logger) http.Handler {
	// ServeMux es el enrutador de la librería estándar: relaciona patrones con handlers.
	mux := http.NewServeMux()

	// Desde Go 1.22 el patrón puede incluir el método: "GET /health" solo acepta GET (y HEAD).
	// Cualquier otro método recibe 405 Method Not Allowed sin que escribamos nada más.
	mux.HandleFunc("GET /health", healthHandler(version, logger))

	return mux
}

// healthHandler devuelve el handler de GET /health.
//
// Es una función que devuelve otra función (un closure): la función interna «recuerda»
// version y logger sin variables globales. Empieza con minúscula, así que no se exporta.
func healthHandler(version string, logger *slog.Logger) http.HandlerFunc {
	// http.HandlerFunc es un tipo función que cumple la interfaz http.Handler.
	return func(w http.ResponseWriter, r *http.Request) {
		// Los encabezados se escriben antes del cuerpo; después ya no se pueden cambiar.
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		// Sin caché: un proxy o el navegador no deben guardar la respuesta de salud.
		w.Header().Set("Cache-Control", "no-store")

		body := HealthResponse{Status: "ok", Version: version}

		// json.NewEncoder escribe el JSON directo en la respuesta, sin un texto intermedio.
		// El código 200 se envía solo al escribir el cuerpo.
		if err := json.NewEncoder(w).Encode(body); err != nil {
			// Si falla aquí, el cliente ya se fue o la conexión se cortó: no hay a quién
			// responder, así que solo lo registramos.
			logger.Error("no se pudo escribir la respuesta de salud", "error", err)
		}
	}
}
