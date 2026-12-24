package httpapi

import (
	"bytes"         // Comparar el HTML con la página guardada.
	"encoding/json" // Leer las páginas de entrada.
	"os"            // Leer y escribir los archivos.
	"path/filepath" // Sus rutas.
	"strings"       // Buscar en el HTML.
	"testing"       // Pruebas de Go.
)

// pagesDir es donde se guarda la primera vista que escribe Go para tres páginas: la prueba de apps/pedidos
// (src/prerender.test.tsx) pinta las mismas tres con React y compara.
var pagesDir = filepath.Join("..", "..", "..", "contracts", "fixtures", "pages")

// firstViewPages son las páginas que se comparan con React, y de dónde sale cada una: las dos respuestas reales de la
// API que ya se guardan (la taquería, con color que se lee y dos sucursales; El Machín, con un amarillo de adorno y un
// agotado) y una inventada que trae todo lo que esas no (logo, domicilio, teléfono, fotos, descripciones, los cuatro
// tipos de precio, una sección vacía, tinta sobre el color y texto con comillas y etiquetas).
var firstViewPages = []struct {
	name   string // El nombre del HTML guardado: contracts/fixtures/pages/<name>.html.
	source string // La página de entrada, desde contracts/fixtures/.
}{
	{"taqueria", filepath.Join("responses", "get-storefront-page-200.json")},
	{"el-machin", filepath.Join("responses", "get-storefront-page-el-machin-200.json")},
	{"completa", filepath.Join("pages", "storefront-completa.json")},
}

// readStorefrontFixture lee una página de entrada. Las respuestas guardadas traen la página en «body»; la inventada es
// la página sola. DisallowUnknownFields: un campo que storefrontJSON no conoce es un error (la entrada tiene la forma
// de la API, ni más ni menos).
func readStorefrontFixture(t *testing.T, source string) storefrontJSON {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(pagesDir, "..", source))
	if err != nil {
		t.Fatal(err)
	}
	var wrapped struct {
		Body json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Body != nil {
		raw = wrapped.Body
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var page storefrontJSON
	if err := dec.Decode(&page); err != nil {
		t.Fatalf("%s: %v", source, err)
	}
	return page
}

// TestFirstViewMatchesTheSavedPages escribe la primera vista de las tres páginas y la compara con lo guardado en
// contracts/fixtures/pages/. Con -update la reescribe: después corre la prueba de apps/pedidos, que comprueba que
// React pinta lo mismo (si no, el cliente vería cambiar la página cuando llega el JavaScript).
func TestFirstViewMatchesTheSavedPages(t *testing.T) {
	for _, p := range firstViewPages {
		t.Run(p.name, func(t *testing.T) {
			got, err := renderStorefrontPage(readStorefrontFixture(t, p.source))
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n') // Un salto al final: así lo deja Prettier y el archivo no cambia al formatearlo.
			path := filepath.Join(pagesDir, p.name+".html")
			if *update {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (go test ./backend/internal/httpapi -update la crea)", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("la primera vista de %s cambió; si fue a propósito, corre -update y la prueba de apps/pedidos.\nahora: %s",
					p.name, got)
			}
		})
	}
}

// TestFirstViewEscapesAndDecides revisa en la página inventada lo que la plantilla decide sola: escapar el texto del
// restaurante, el color con tinta encima, el teléfono para marcar, la sección vacía fuera y cada tipo de precio.
func TestFirstViewEscapesAndDecides(t *testing.T) {
	view, err := renderStorefrontPage(readStorefrontFixture(t, filepath.Join("pages", "storefront-completa.json")))
	if err != nil {
		t.Fatal(err)
	}
	html := string(view)
	for _, want := range []string{
		`<h1 class="text-2xl font-bold">Cocina &#34;La Esquina&#34; &amp; Café (ficticia)</h1>`, // Comillas y & escapados.
		`La que diga la pizarra &lt;hoy&gt;: pregunta por ella.`,                                // Una etiqueta es texto.
		`style="--color-brand:#2f9e44;--color-on-brand:#16213A;--color-brand-stripe:#2f9e44"`,   // Tinta sobre el verde.
		`<header class="bg-brand text-on-brand">`,
		`href="tel:312%20555%200101"`,                                               // Los espacios del teléfono, escapados en la dirección.
		`<span class="tabular-nums font-semibold">$95.00</span>`,                    // Precio exacto.
		`<span>Desde <span class="tabular-nums font-semibold">$65.00</span></span>`, // Desde.
		"$1\u00a0250.00", // Miles con el espacio que no se parte.
		`<span class="text-ink-secondary">El precio depende de lo que elijas</span>`, // Sin precio desde.
		`Agotado por hoy`,
		`<a href="/cocina-ficticia-norte"`,
		`loading="lazy"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("la primera vista no trae %s\n%s", want, html)
		}
	}
	if strings.Contains(html, "Sección sin productos") {
		t.Error("una sección sin productos no se muestra (tampoco en React)")
	}
	if strings.Contains(html, `<p class="line-clamp-2 text-sm text-ink-secondary"></p>`) {
		t.Error("una descripción vacía no se pinta")
	}
	if strings.Contains(html, "\n") || strings.Contains(html, ">  <") {
		t.Error("quedaron espacios de la plantilla entre etiquetas")
	}
}
