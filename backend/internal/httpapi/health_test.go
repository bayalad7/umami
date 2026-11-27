package httpapi

import (
	"encoding/json"     // Para leer el JSON de la respuesta.
	"io"                // io.Discard: destino que tira lo que se le escribe.
	"log/slog"          // Logger para el router (en pruebas no queremos ver su salida).
	"net/http"          // Métodos y códigos HTTP.
	"net/http/httptest" // Peticiones y respuestas falsas, sin abrir un puerto.
	"testing"
)

// discardLogger es un logger que no imprime nada, para que la salida de las pruebas quede limpia.
func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// TestHealthRespondsByMethodAndPath comprueba los códigos de respuesta de la ruta de salud:
// GET responde 200, otro método 405 y una ruta desconocida 404.
func TestHealthRespondsByMethodAndPath(t *testing.T) {
	router := NewRouter("test", discardLogger())

	cases := []struct {
		name   string
		method string
		path   string
		want   int // Código HTTP esperado.
	}{
		{name: "GET a /health responde 200", method: http.MethodGet, path: "/health", want: http.StatusOK},
		{name: "HEAD a /health también responde 200", method: http.MethodHead, path: "/health", want: http.StatusOK},
		{name: "POST a /health responde 405", method: http.MethodPost, path: "/health", want: http.StatusMethodNotAllowed},
		{name: "una ruta que no existe responde 404", method: http.MethodGet, path: "/no-existe", want: http.StatusNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// httptest.NewRequest arma una petición; httptest.NewRecorder guarda la respuesta.
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req) // Llamamos al router directo, sin red.

			if rec.Code != tc.want {
				t.Errorf("%s %s respondió %d, se esperaba %d", tc.method, tc.path, rec.Code, tc.want)
			}
		})
	}
}

// TestHealthReturnsStatusAndVersionAsJSON comprueba el cuerpo y los encabezados de GET /health.
func TestHealthReturnsStatusAndVersionAsJSON(t *testing.T) {
	router := NewRouter("v1.2.3", discardLogger())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, se esperaba no-store", got)
	}

	var body HealthResponse
	// Decode lee el JSON y llena body. Pasamos &body (un puntero) para que pueda modificarlo.
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("la respuesta no es JSON válido: %v", err)
	}
	want := HealthResponse{Status: "ok", Version: "v1.2.3"}
	if body != want {
		t.Errorf("cuerpo = %+v, se esperaba %+v", body, want)
	}
}
