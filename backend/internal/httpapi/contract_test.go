package httpapi

import (
	"bytes"             // bytes.Equal: comparar el archivo guardado con la respuesta nueva.
	"encoding/json"     // Leer y escribir el JSON de la respuesta guardada.
	"flag"              // La bandera -update de go test.
	"fmt"               // Ids fijos para normalizar.
	"maps"              // maps.Keys: las llaves de un mapa.
	"net/http/httptest" // ResponseRecorder: la respuesta que se guarda.
	"os"                // Leer y escribir los archivos.
	"path/filepath"     // Armar rutas de archivo que funcionen en cualquier sistema.
	"regexp"            // Reconocer ids, fechas, códigos y tokens al normalizar.
	"slices"            // slices.Sorted: ordenarlas.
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

// Lo que cambia en cada corrida cuando la respuesta sale de PostgreSQL real: ids, fechas, códigos de emparejamiento y
// tokens.
var (
	uuidInRE  = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}`)
	timeRE    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$`)
	dateRE    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`) // Una fecha sin hora: el día de operación de un agotado.
	pairingRE = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$`)
	tokenRE   = regexp.MustCompile(`^(um[sdatir]_)[A-Za-z0-9_-]{43}$`)
	// tokenInRE es un token dentro de un texto: el enlace de una invitación (https://…/invitacion#umi_…) o la ruta de
	// un error («instance»: /v1/invitations/umi_…/accept). El grupo 2 es lo que sigue al token (o nada, al final).
	tokenInRE   = regexp.MustCompile(`(um[sdatir]_)[A-Za-z0-9_-]{43}([^A-Za-z0-9_-]|$)`)
	fixedTime   = "2026-12-02T19:40:00Z"
	fixedDate   = "2026-12-02"
	fixedCode   = "K7QX-3M9P"
	fixedSecret = "q3J9x0bVQe1m4kZpW8rT2yN6aH5cL7dF0gS1uE3iO9w"
)

// newNormalizer devuelve una función que cambia lo que varía entre corridas (ids, horas, tokens) por valores fijos, dentro de
// cualquier JSON ya leído. El mismo id se vuelve siempre el mismo valor, también entre varias llamadas.
func newNormalizer() func(v any) any {
	ids := map[string]string{}
	var walk func(v any) any
	walk = func(v any) any {
		switch x := v.(type) {
		case map[string]any:
			// Las llaves en orden: Go recorre un mapa en un orden distinto cada vez, y el «orden de aparición» de los
			// ids tiene que ser el mismo en cada corrida.
			for _, k := range slices.Sorted(maps.Keys(x)) {
				x[k] = walk(x[k])
			}
		case []any:
			for i, e := range x {
				x[i] = walk(e)
			}
		case string:
			switch {
			case uuidInRE.MatchString(x):
				// Un id solo, o dentro de un texto (la ruta de «instance»): cada uno se cambia por su id fijo.
				return uuidInRE.ReplaceAllStringFunc(x, func(id string) string {
					if _, ok := ids[id]; !ok {
						ids[id] = fmt.Sprintf("019350a4-0000-7000-8000-%012d", len(ids)+1)
					}
					return ids[id]
				})
			case timeRE.MatchString(x):
				return fixedTime
			case dateRE.MatchString(x):
				return fixedDate // Sin esto, la prueba solo pasaba el día en que se guardó el archivo.
			case pairingRE.MatchString(x):
				return fixedCode
			case tokenRE.MatchString(x):
				return tokenRE.FindStringSubmatch(x)[1] + fixedSecret
			case tokenInRE.MatchString(x):
				return tokenInRE.ReplaceAllString(x, "${1}"+fixedSecret+"${2}")
			}
		}
		return v
	}
	return walk
}

// checkContractNormalized es checkContract para respuestas que salen de PostgreSQL real: antes de guardar o comparar,
// cambia cada UUID distinto por uno fijo (en orden de aparición: el mismo id se vuelve siempre el mismo), cada fecha
// (con hora o sin ella) por una fija, cada código de emparejamiento y cada token por uno fijo con el mismo formato. Así el archivo no cambia
// entre corridas y sigue cumpliendo el esquema del contrato.
func checkContractNormalized(t *testing.T, name, method, path string, rec *httptest.ResponseRecorder) {
	t.Helper()
	var body any
	if b := bytes.TrimSpace(rec.Body.Bytes()); len(b) > 0 {
		if err := json.Unmarshal(b, &body); err != nil {
			t.Fatalf("la respuesta de %s no es JSON: %v", name, err)
		}
	}
	normalize := newNormalizer()
	body = normalize(body)
	normalized := httptest.NewRecorder()
	normalized.Code = rec.Code
	for k, v := range rec.Header() {
		normalized.Header()[k] = v
	}
	if body != nil {
		if err := json.NewEncoder(normalized.Body).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	checkContract(t, name, method, path, normalized)
}
