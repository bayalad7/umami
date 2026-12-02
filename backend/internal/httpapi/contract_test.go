package httpapi

import (
	"bytes"             // bytes.Equal: comparar el archivo guardado con la respuesta nueva.
	"encoding/json"     // Leer y escribir el JSON de la respuesta guardada.
	"flag"              // La bandera -update de go test.
	"net/http/httptest" // ResponseRecorder: la respuesta que se guarda.
	"os"                // Leer y escribir los archivos.
	"path/filepath"     // Armar rutas de archivo que funcionen en cualquier sistema.
	"testing"
)

// update es la bandera `go test ./internal/httpapi -update`: reescribe las respuestas guardadas en
// vez de compararlas. flag.Bool la registra cuando el paquete de prueba se carga.
var update = flag.Bool("update", false, "reescribe contracts/fixtures/responses con las respuestas actuales")

// responsesDir es donde se guardan las respuestas reales, relativo a este paquete
// (backend/internal/httpapi → contracts/fixtures/responses).
var responsesDir = filepath.Join("..", "..", "..", "contracts", "fixtures", "responses")

// contractFixture es una respuesta real guardada para comprobarla contra el contrato.
//
// Cómo funciona (decisión de P-046, ADR-0024): cada prueba de una ruta guarda aquí lo que respondió
// el servidor. Go comprueba que la respuesta no cambió sin querer (el archivo es igual), y
// `pnpm --filter @umami/contracts test` comprueba con Ajv que el cuerpo cumple el esquema de esa
// ruta, método y código en openapi.yaml (contracts/scripts/check-responses.mjs). Así el contrato se
// revisa contra el servidor de verdad, sin agregar una dependencia a Go.
type contractFixture struct {
	Method      string          `json:"method"`
	Path        string          `json:"path"`
	Status      int             `json:"status"`
	ContentType string          `json:"content_type"`
	Body        json.RawMessage `json:"body"`
}

// fixedRequestID es el X-Request-Id que mandan las pruebas que guardan respuestas: así el request_id
// de un error es siempre el mismo y el archivo no cambia en cada corrida.
const fixedRequestID = "req_test"

// checkContract guarda (con -update) o compara la respuesta rec con contracts/fixtures/responses/<name>.json.
//
// t.Helper() hace que un error se reporte en la línea de la prueba que llamó, no aquí.
func checkContract(t *testing.T, name, method, path string, rec *httptest.ResponseRecorder) {
	t.Helper()
	body := rec.Body.Bytes()
	if len(bytes.TrimSpace(body)) == 0 {
		body = []byte("null") // Respuestas sin cuerpo (204): el script no valida cuerpo.
	}
	// json.Indent reescribe el JSON con sangría para que el archivo se lea y se compare fácil.
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, body, "", "  "); err != nil {
		t.Fatalf("la respuesta de %s no es JSON: %v", name, err)
	}
	got, err := json.MarshalIndent(contractFixture{
		Method:      method,
		Path:        path,
		Status:      rec.Code,
		ContentType: rec.Header().Get("Content-Type"),
		Body:        pretty.Bytes(),
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')

	file := filepath.Join(responsesDir, name+".json")
	if *update {
		// 0o644: el dueño lee y escribe; los demás solo leen. 0o755 para la carpeta.
		if err := os.MkdirAll(responsesDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("no existe la respuesta guardada %s: corre `go test ./internal/httpapi -update` y revisa el archivo (%v)", file, err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("la respuesta %s cambió; si el cambio es a propósito, corre `go test ./internal/httpapi -update`.\nantes:\n%s\nahora:\n%s", name, want, got)
	}
}
