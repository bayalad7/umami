package httpapi

import (
	"bytes"             // Comparar la respuesta JSON con los datos dentro del HTML.
	"context"           // La firma de FindStorefront en el doble sin base.
	"encoding/json"     // Los datos dentro del HTML.
	"errors"            // El error de la base que no contesta.
	"log/slog"          // Un registro que descarta todo (slog.DiscardHandler) para el handler sin servidor.
	"net/http"          // Métodos y códigos.
	"net/http/httptest" // Peticiones sin servidor.
	"os"                // Leer el index.html real de apps/pedidos.
	"path/filepath"     // Su ruta.
	"regexp"            // Sacar el JSON de la página.
	"strings"           // Buscar en el HTML.
	"testing"           // Pruebas de Go.
	"testing/fstest"    // fstest.MapFS: una carpeta en memoria que cumple fs.FS.

	"github.com/bayalad7/umami/backend/internal/storefront"
)

// pedidosIndexHTML lee el index.html de apps/pedidos que Vite copia a dist/ al compilar (sin compilar: la forma es la
// misma). Así, si alguien cambia ese archivo de una manera que la API no sabe partir, esta prueba lo dice.
func pedidosIndexHTML(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "apps", "pedidos", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// pedidosFiles es la web de pedidos «compilada» en memoria: el index.html real y un archivo de assets/.
func pedidosFiles(t *testing.T) fstest.MapFS {
	return fstest.MapFS{
		"index.html":             {Data: pedidosIndexHTML(t)},
		"assets/index-AbC123.js": {Data: []byte("console.log('pedidos')")},
	}
}

// TestPedidosShellNeedsOneTitleHeadAndBody comprueba qué index.html acepta la API: uno con un <title>, un </head>, un
// <div id="root"></div> (donde va la primera vista) y un </body>, en ese orden. Lo demás es un error al arrancar, no una página rota cuando un cliente abre un enlace.
func TestPedidosShellNeedsOneTitleHeadAndBody(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		ok   bool
	}{
		{"completo", `<html><head><title>X</title></head><body><div id="root"></div></body></html>`, true},
		{"sin título", `<html><head></head><body><div id="root"></div></body></html>`, false},
		{"dos títulos", `<html><head><title>A</title><title>B</title></head><body><div id="root"></div></body></html>`, false},
		{"dos </head>", `<html><head><title>A</title></head></head><body><div id="root"></div></body></html>`, false},
		{"sin </body>", `<html><head><title>A</title></head><body><div id="root"></div></html>`, false},
		{"sin root", `<html><head><title>A</title></head><body><div id="app"></div></body></html>`, false},
		{"root en el <head>", `<html><head><title>A</title><div id="root"></div></head><body></body></html>`, false},
		{"</body> antes de </head>", `<html><title>A</title><div id="root"></div></body></head></html>`, false},
		// Un comentario que menciona </head> o <title> no cuenta: los comentarios se quitan antes de buscar.
		{"comentario con etiquetas", `<!-- <title>no</title> </head> --><html><head><title>A</title></head><body><div id="root"></div></body></html>`, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseShell(tc.doc)
			if (err == nil) != tc.ok {
				t.Errorf("parseShell: error %v, se esperaba ok=%v", err, tc.ok)
			}
		})
	}
}

// TestPedidosShellAcceptsTheRealIndexHTML parte el index.html de apps/pedidos: sin comentarios, sin su <title> ni su
// descripción (cada página pone los suyos) y con el resto intacto.
func TestPedidosShellAcceptsTheRealIndexHTML(t *testing.T) {
	shell, err := parseShell(string(pedidosIndexHTML(t)))
	if err != nil {
		t.Fatal(err)
	}
	all := shell.head + shell.open + shell.close + shell.tail
	for _, gone := range []string{"<!--", "<title>", `name="description"`} {
		if strings.Contains(all, gone) {
			t.Errorf("después de partir index.html queda %q", gone)
		}
	}
	for _, kept := range []string{`data-theme="light"`, `name="viewport"`, `<div id="root">`, `src="/src/main.tsx"`} {
		if !strings.Contains(all, kept) {
			t.Errorf("después de partir index.html falta %q", kept)
		}
	}
	if !strings.HasPrefix(shell.open, "</head>") || !strings.HasSuffix(shell.open, `<div id="root">`) ||
		!strings.HasPrefix(shell.close, "</div>") || !strings.HasPrefix(shell.tail, "</body>") {
		t.Errorf("index.html partido en otro lugar: open=%q close=%.20q tail=%.20q", shell.open, shell.close, shell.tail)
	}
}

// TestNewPedidosAppWithoutIndexHTMLFails: una carpeta sin index.html (no se compiló apps/pedidos) es un error al arrancar
// que dice qué hacer.
func TestNewPedidosAppWithoutIndexHTMLFails(t *testing.T) {
	_, err := NewPedidosApp(fstest.MapFS{"assets/index.js": {Data: []byte("x")}})
	if err == nil || !strings.Contains(err.Error(), "pnpm --filter @umami/pedidos build") {
		t.Errorf("sin index.html: %v", err)
	}
}

// TestPedidosPageEscapesRestaurantText comprueba que lo que escribe un restaurante no puede romper la página: un nombre
// con comillas y etiquetas sale como texto en el <head>, y un «</script>» dentro de los datos no cierra la etiqueta
// antes de tiempo.
func TestPedidosPageEscapesRestaurantText(t *testing.T) {
	shell, err := parseShell(string(pedidosIndexHTML(t)))
	if err != nil {
		t.Fatal(err)
	}
	name := `Tacos "El Güero" </script><b>`
	data, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		t.Fatal(err)
	}
	page := string(shell.render(pageMeta{Title: name, Description: name, SiteName: name, ThemeColor: `#000" onload="x`}, nil, data))
	if strings.Contains(page, "<b>") || strings.Contains(page, `"El Güero"`) || strings.Contains(page, `onload="x`) {
		t.Errorf("texto del restaurante sin escapar:\n%s", page)
	}
	if n := strings.Count(page, "</script>"); n != 2 { // El de main.tsx y el de los datos; ninguno más.
		t.Errorf("la página tiene %d </script>, se esperaban 2:\n%s", n, page)
	}
	if !strings.Contains(page, "<title>Tacos &#34;El Güero&#34; &lt;/script&gt;&lt;b&gt;</title>") {
		t.Errorf("título escapado distinto:\n%s", page)
	}
}

// TestPedidosRoutesNeedThePedidosApp: sin UMAMI_PEDIDOS_DIR la API no sirve páginas; una dirección responde el 404 de
// siempre, en problem+json.
func TestPedidosRoutesNeedThePedidosApp(t *testing.T) {
	router := NewRouter(Deps{Version: "test", Logger: discardLogger()})
	for _, path := range []string{"/", "/la-ola-centro", "/assets/index-AbC123.js"} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound || rec.Header().Get("Content-Type") != "application/problem+json" {
			t.Errorf("GET %s sin la web de pedidos: %d %s", path, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
}

// embeddedData saca los datos de la página (<script id="umami-storefront">) del HTML.
var embeddedData = regexp.MustCompile(`(?s)<script id="umami-storefront" type="application/json">(.*?)</script>`)

// TestPedidosPagesWithTheElMachinMenu recorre lo que sirve la API con la web de pedidos y el menú de El Machín: la
// página de la sucursal (con lo que lee WhatsApp y los mismos datos que GET /v1/storefronts/{slug}), su 304, la
// página de una dirección que no existe, la portada, los archivos y que la API sigue respondiendo JSON.
func TestPedidosPagesWithTheElMachinMenu(t *testing.T) {
	m := elMachinStorefront(t)
	app, err := NewPedidosApp(pedidosFiles(t))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Deps{Version: "test", Logger: discardLogger(), Menu: m.db.Store,
		Storefront: m.db.Store, Pedidos: app, Now: menuNow})
	get := func(path string, header ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	page := get("/" + m.slug)
	t.Run("la página de la sucursal trae lo que lee WhatsApp", func(t *testing.T) {
		if page.Code != http.StatusOK || page.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			t.Fatalf("GET /%s: %d %s", m.slug, page.Code, page.Header().Get("Content-Type"))
		}
		body := page.Body.String()
		for _, want := range []string{
			"<title>Mariscos (ficticia)</title>",
			`<meta property="og:title" content="Mariscos (ficticia)">`,
			`<meta property="og:site_name" content="Mariscos (ficticia)">`,
			`<meta name="description" content="Menú y pedidos en línea de Mariscos (ficticia).">`,
			`<meta name="theme-color" content="` + m.color + `">`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("la página no trae %s", want)
			}
		}
		// La primera vista viene escrita dentro de <div id="root">, antes del JavaScript: el nombre, las 9 secciones, los
		// 16 productos y la tostiaguachile agotada. El amarillo no se lee, así que el encabezado conserva la superficie.
		root := body[strings.Index(body, `<div id="root">`):strings.Index(body, `<script id="umami-storefront"`)]
		for _, want := range []string{`<h1 class="text-2xl font-bold">Mariscos (ficticia)</h1>`, "Agotado por hoy",
			`style="--color-brand-stripe:` + m.color + `"`, `class="border-b border-border-subtle bg-surface-raised text-ink"`} {
			if !strings.Contains(root, want) {
				t.Errorf("la primera vista no trae %s", want)
			}
		}
		if n, p := strings.Count(root, "<h2 "), strings.Count(root, "<article "); n != 9 || p != 16 {
			t.Errorf("la primera vista trae %d secciones y %d productos; se esperaban 9 y 16", n, p)
		}
		// Sin logo no hay og:image (una etiqueta vacía haría que WhatsApp muestre un cuadro roto); y no es noindex.
		if strings.Contains(body, "og:image") || strings.Contains(body, "noindex") {
			t.Errorf("la página trae og:image o noindex sin deberlo")
		}
	})

	t.Run("los datos dentro del HTML son la respuesta de la API", func(t *testing.T) {
		found := embeddedData.FindStringSubmatch(page.Body.String())
		if found == nil {
			t.Fatal("la página no trae sus datos")
		}
		api := get("/v1/storefronts/" + m.slug)
		var a, b bytes.Buffer
		if err := json.Compact(&a, api.Body.Bytes()); err != nil {
			t.Fatal(err)
		}
		if err := json.Compact(&b, []byte(found[1])); err != nil {
			t.Fatal(err)
		}
		if a.String() != b.String() {
			t.Errorf("datos distintos:\nAPI:    %.200s\npágina: %.200s", a.String(), b.String())
		}
	})

	t.Run("con el mismo ETag responde 304", func(t *testing.T) {
		etag := page.Header().Get("ETag")
		again := get("/"+m.slug, "If-None-Match", etag)
		if etag == "" || again.Code != http.StatusNotModified || again.Body.Len() != 0 {
			t.Errorf("ETag %q: %d con %d bytes", etag, again.Code, again.Body.Len())
		}
		if page.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("Cache-Control %q", page.Header().Get("Cache-Control"))
		}
	})

	t.Run("la dirección en mayúsculas es la misma página", func(t *testing.T) {
		upper := get("/" + strings.ToUpper(m.slug))
		if upper.Code != http.StatusOK || !strings.Contains(upper.Body.String(), "og:title") {
			t.Errorf("GET /%s: %d", strings.ToUpper(m.slug), upper.Code)
		}
	})

	t.Run("una dirección que no existe es la página «no encontrada»", func(t *testing.T) {
		rec := get("/ya-no-existe")
		body := rec.Body.String()
		if rec.Code != http.StatusNotFound || !strings.Contains(body, "<title>No encontramos esta página</title>") ||
			!strings.Contains(body, `<meta name="robots" content="noindex">`) || strings.Contains(body, "umami-storefront\"") {
			t.Errorf("GET /ya-no-existe: %d\n%s", rec.Code, body)
		}
		// Un 404 no responde 304 aunque el ETag coincida: el navegador volvería a mostrar la página vieja.
		if again := get("/ya-no-existe", "If-None-Match", rec.Header().Get("ETag")); again.Code != http.StatusNotFound {
			t.Errorf("404 con ETag: %d", again.Code)
		}
	})

	t.Run("lo que no puede ser una dirección responde problem+json", func(t *testing.T) {
		for _, path := range []string{"/favicon.ico", "/v1", "/robots.txt"} {
			rec := get(path)
			if rec.Code != http.StatusNotFound || rec.Header().Get("Content-Type") != "application/problem+json" {
				t.Errorf("GET %s: %d %s", path, rec.Code, rec.Header().Get("Content-Type"))
			}
		}
	})

	t.Run("la portada", func(t *testing.T) {
		rec := get("/")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<title>Pedidos en línea</title>") ||
			strings.Contains(rec.Body.String(), "og:title") {
			t.Errorf("GET /: %d\n%s", rec.Code, rec.Body)
		}
	})

	t.Run("los archivos compilados se guardan un año; lo que falta, no", func(t *testing.T) {
		js := get("/assets/index-AbC123.js")
		if js.Code != http.StatusOK || js.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" ||
			!strings.HasPrefix(js.Header().Get("Content-Type"), "text/javascript") {
			t.Errorf("GET /assets/index-AbC123.js: %d %q %q", js.Code, js.Header().Get("Cache-Control"), js.Header().Get("Content-Type"))
		}
		for _, path := range []string{"/assets/no-existe.js", "/assets/", "/assets/../index.html"} {
			rec := get(path)
			if rec.Code == http.StatusOK || strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
				t.Errorf("GET %s: %d %q", path, rec.Code, rec.Header().Get("Cache-Control"))
			}
		}
	})

	t.Run("la API sigue respondiendo JSON", func(t *testing.T) {
		for _, path := range []string{"/health", "/v1/storefronts/" + m.slug} {
			rec := get(path)
			if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
				t.Errorf("GET %s: %d %s", path, rec.Code, rec.Header().Get("Content-Type"))
			}
		}
	})
}

// brokenStorefronts es un StorefrontStore cuya base no contesta. Lleva la interfaz incrustada (sin valor): solo
// FindStorefront tiene cuerpo, y llamar otro método fallaría con un nil, lo que esta prueba no hace.
type brokenStorefronts struct{ StorefrontStore }

func (brokenStorefronts) FindStorefront(context.Context, string) (storefront.Page, error) {
	return storefront.Page{}, errors.New("la base no contesta")
}

// TestPedidosPageWithoutTheDatabaseStillServesThePage: si la base falla, el cliente recibe la página sin datos (200),
// que los pide a la API y, si tampoco puede, muestra «No pudimos cargar el menú» con «Reintentar». Nunca una página en
// blanco ni un error de Go.
func TestPedidosPageWithoutTheDatabaseStillServesThePage(t *testing.T) {
	app, err := NewPedidosApp(pedidosFiles(t))
	if err != nil {
		t.Fatal(err)
	}
	// Menu solo tiene que no ser nil para que se registren las rutas; esta prueba no llega a usarlo.
	router := NewRouter(Deps{Version: "test", Logger: discardLogger(), Menu: struct{ MenuStore }{},
		Storefront: brokenStorefronts{}, Pedidos: app, Now: menuNow})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/la-ola-centro", nil))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "<title>Pedidos en línea</title>") || embeddedData.MatchString(body) {
		t.Errorf("sin base: %d\n%s", rec.Code, body)
	}
}

// TestPedidosAssetStaysInsideAssets comprueba que GET /assets/{file...} nunca sirve algo fuera de assets/, aunque el
// nombre traiga «..». En la API completa el mux de Go ya redirige esas rutas antes del handler; aquí se llama al handler
// directo, con el valor de {file...} puesto a mano (SetPathValue), para probar su propia revisión: index.html no debe
// salir guardado un año como si fuera un archivo con huella.
func TestPedidosAssetStaysInsideAssets(t *testing.T) {
	app, err := NewPedidosApp(pedidosFiles(t))
	if err != nil {
		t.Fatal(err)
	}
	h := &handlers{logger: slog.New(slog.DiscardHandler), pedidos: app}
	for _, file := range []string{"../index.html", "../../index.html", "a/../../index.html"} {
		r := httptest.NewRequest(http.MethodGet, "/assets/x", nil)
		r.SetPathValue("file", file)
		rec := httptest.NewRecorder()
		h.pedidosAsset(rec, r)
		if rec.Code != http.StatusNotFound || strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
			t.Errorf("{file...}=%q: %d %q", file, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}
}
