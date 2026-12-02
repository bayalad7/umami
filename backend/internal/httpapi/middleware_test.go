package httpapi

import (
	"encoding/json"     // Leer el problema de la respuesta.
	"net/http"          // Métodos y códigos HTTP.
	"net/http/httptest" // Peticiones y respuestas falsas.
	"strings"           // strings.HasPrefix para el id generado.
	"testing"
)

// TestRequestIDIsKeptOrGenerated comprueba X-Request-Id: se conserva el que manda un proxy si es
// válido, y se genera uno nuevo (req_…) si falta o trae caracteres raros.
func TestRequestIDIsKeptOrGenerated(t *testing.T) {
	cases := []struct {
		name     string
		incoming string
		keep     bool // true si la respuesta debe traer el mismo id que llegó.
	}{
		{"sin id: se genera", "", false},
		{"id válido de un proxy: se conserva", "abc-123_XYZ", true},
		{"id con espacios: se reemplaza", "hola mundo", false},
		{"id demasiado largo: se reemplaza", strings.Repeat("a", 65), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			if tc.incoming != "" {
				req.Header.Set("X-Request-Id", tc.incoming)
			}
			rec := httptest.NewRecorder()
			newTestRouter().ServeHTTP(rec, req)
			got := rec.Header().Get("X-Request-Id")
			if tc.keep && got != tc.incoming {
				t.Errorf("X-Request-Id = %q, se esperaba conservar %q", got, tc.incoming)
			}
			if !tc.keep && (!strings.HasPrefix(got, "req_") || len(got) < 4+26) {
				t.Errorf("X-Request-Id = %q, se esperaba uno generado req_ + 26 caracteres", got)
			}
		})
	}
}

// TestPanicInARouteAnswers500WithRequestID comprueba que un panic en una ruta no deja al cliente sin
// respuesta: sale 500 INTERNAL_ERROR en problem+json con el mismo request_id del encabezado.
func TestPanicInARouteAnswers500WithRequestID(t *testing.T) {
	boom := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("índice fuera de rango") // Un error de programación de mentira.
	})
	handler := withRequestID(withRecover(discardLogger())(boom))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lo-que-sea", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("código = %d, se esperaba 500", rec.Code)
	}
	var p Problem
	if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
		t.Fatal(err)
	}
	if p.Code != CodeInternalError || p.RequestID == "" || p.RequestID != rec.Header().Get("X-Request-Id") {
		t.Errorf("problema = %+v, encabezado X-Request-Id = %q", p, rec.Header().Get("X-Request-Id"))
	}
}

// TestProblemTypeIsDerivedFromCode comprueba que el «type» del problema sale del código.
func TestProblemTypeIsDerivedFromCode(t *testing.T) {
	if got := problemType(CodeInvalidCredentials); got != "/problems/invalid-credentials" {
		t.Errorf("problemType = %q", got)
	}
}
