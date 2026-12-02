package httpapi

import (
	"context"           // El contexto que recibe el Pinger falso.
	"encoding/json"     // Para leer el JSON de la respuesta.
	"errors"            // Un error de mentira para la base caída.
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

// fakePinger es una base de mentira para /ready: contesta el error que tenga (nil = contesta bien).
type fakePinger struct{ err error }

// Ping cumple la interfaz Pinger.
func (f fakePinger) Ping(context.Context) error { return f.err }

// newTestRouter arma el router con una base que contesta y versión "test".
func newTestRouter() http.Handler {
	return NewRouter(Deps{Version: "test", Logger: discardLogger(), DB: fakePinger{}})
}

// serve manda una petición al router y devuelve la respuesta. Lleva el X-Request-Id fijo de las
// pruebas para que las respuestas guardadas no cambien en cada corrida.
func serve(router http.Handler, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("X-Request-Id", fixedRequestID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req) // Llamamos al router directo, sin red.
	return rec
}

// TestHealthRespondsByMethodAndPath comprueba los códigos de respuesta de la ruta de salud:
// GET responde 200, otro método 405 y una ruta desconocida 404.
func TestHealthRespondsByMethodAndPath(t *testing.T) {
	router := newTestRouter()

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
			rec := serve(router, tc.method, tc.path)
			if rec.Code != tc.want {
				t.Errorf("%s %s respondió %d, se esperaba %d", tc.method, tc.path, rec.Code, tc.want)
			}
		})
	}
}

// TestHealthReturnsStatusAndVersionAsJSON comprueba el cuerpo y los encabezados de GET /health.
func TestHealthReturnsStatusAndVersionAsJSON(t *testing.T) {
	rec := serve(newTestRouter(), http.MethodGet, "/health")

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
	want := HealthResponse{Status: "ok", Version: "test"}
	if body != want {
		t.Errorf("cuerpo = %+v, se esperaba %+v", body, want)
	}
	checkContract(t, "get-health-200", http.MethodGet, "/health", serve(newTestRouter(), http.MethodGet, "/health"))
}

// TestReadyAnswersByDatabaseState comprueba GET /ready: 200 si la base contesta y 503
// SERVICE_UNAVAILABLE en problem+json si no (P-050, contrato 0.3.0).
func TestReadyAnswersByDatabaseState(t *testing.T) {
	cases := []struct {
		name     string
		db       Pinger
		want     int
		ctype    string
		contract string // Nombre de la respuesta guardada para el contrato.
	}{
		{"la base contesta: 200", fakePinger{}, http.StatusOK, "application/json; charset=utf-8", "get-ready-200"},
		{"la base no contesta: 503", fakePinger{errors.New("conexión rechazada")}, http.StatusServiceUnavailable, "application/problem+json", "get-ready-503"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(Deps{Version: "test", Logger: discardLogger(), DB: tc.db})
			rec := serve(router, http.MethodGet, "/ready")
			if rec.Code != tc.want {
				t.Fatalf("código = %d, se esperaba %d", rec.Code, tc.want)
			}
			if got := rec.Header().Get("Content-Type"); got != tc.ctype {
				t.Errorf("Content-Type = %q, se esperaba %q", got, tc.ctype)
			}
			checkContract(t, tc.contract, http.MethodGet, "/ready", rec)
		})
	}
}

// TestUnknownRouteAndWrongMethodAnswerProblemJSON comprueba que un 404 y un 405 salen en
// problem+json con su código, y que el 405 conserva el encabezado Allow (P-046).
func TestUnknownRouteAndWrongMethodAnswerProblemJSON(t *testing.T) {
	cases := []struct {
		name     string
		method   string
		path     string
		want     int
		code     ErrorCode
		allow    string
		contract string
		specPath string // La ruta del contrato contra la que se valida la respuesta guardada.
	}{
		{"ruta desconocida", http.MethodGet, "/no-existe", http.StatusNotFound, CodeNotFound, "", "", ""},
		{"POST a /health", http.MethodPost, "/health", http.StatusMethodNotAllowed, CodeMethodNotAllowed, "GET, HEAD", "post-health-405", "/health"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(newTestRouter(), tc.method, tc.path)
			if rec.Code != tc.want {
				t.Fatalf("código = %d, se esperaba %d", rec.Code, tc.want)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Errorf("Content-Type = %q, se esperaba application/problem+json", got)
			}
			if got := rec.Header().Get("Allow"); got != tc.allow {
				t.Errorf("Allow = %q, se esperaba %q", got, tc.allow)
			}
			var p Problem
			if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
				t.Fatal(err)
			}
			if p.Code != tc.code || p.Status != tc.want || p.RequestID != fixedRequestID || p.Instance != tc.path {
				t.Errorf("problema = %+v", p)
			}
			// El 404 de una ruta que no existe no tiene operación en el contrato contra la cual validar.
			if tc.contract != "" {
				checkContract(t, tc.contract, tc.method, tc.specPath, serve(newTestRouter(), tc.method, tc.path))
			}
		})
	}
}
