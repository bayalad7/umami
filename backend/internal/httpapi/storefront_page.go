package httpapi

import (
	"bytes"         // Armar el HTML de cada página.
	"context"       // El contexto de la petición, para armar los datos de la página.
	"crypto/sha256" // La huella del HTML para el ETag.
	"encoding/hex"  // La huella en texto.
	"encoding/json" // Los datos de la página dentro del HTML.
	"errors"        // errors.Is.
	"fmt"           // Los errores al leer index.html.
	"html"          // html.EscapeString: el texto del restaurante, escapado, en el HTML.
	"io/fs"         // La carpeta de la web compilada, como fs.FS (en las pruebas, una en memoria).
	"net/http"      // Handlers.
	"path"          // La ruta de un archivo dentro de la carpeta.
	"regexp"        // Encontrar <title>, la descripción y los comentarios de index.html.
	"strings"       // Partir index.html y revisar que un archivo esté dentro de assets/.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

// PedidosApp es la web de pedidos ya compilada (apps/pedidos/dist) que sirve la API cuando hay UMAMI_PEDIDOS_DIR
// (ADR-0029 §4, tramo C de la 1.4.1).
//
// Cómo funciona: al arrancar, NewPedidosApp lee index.html una vez y lo parte donde se agrega lo de cada página. Por
// cada dirección (/la-ola-centro), la API arma ese HTML con:
//   - la primera vista dentro de <div id="root">: el encabezado, las secciones y los productos con su precio, en el
//     mismo HTML que pinta React (storefront_prerender.go), para que el menú se vea antes de que llegue el
//     JavaScript (el presupuesto de 2 s en 4G lenta, P-095);
//   - el título y las etiquetas og: (nombre, descripción y logo), que es lo que lee WhatsApp para la vista previa del
//     enlace (WhatsApp no ejecuta JavaScript);
//   - el color del restaurante en <meta name="theme-color"> (la barra del navegador del celular);
//   - la respuesta de GET /v1/storefronts/{slug} dentro de <script id="umami-storefront" type="application/json">,
//     para que la página no espere otra petición (apps/pedidos, src/storefront/embedded.ts).
//
// Por qué así: Go sirve la misma página que Vite compila, sin un servidor de Node ni otro lenguaje en el backend
// (ADR-0002). La regla del color del restaurante (storefront.ThemeFor) es la de restaurantTheme() de @umami/ui y las
// dos pasan los mismos casos (contracts/examples/brand-color/): la primera vista y lo que pinta React deciden igual.
type PedidosApp struct {
	// files es la carpeta compilada: index.html y assets/.
	files fs.FS
	// shell es index.html partido donde se agrega lo de cada página.
	shell pageShell
}

// pageShell es index.html partido en cuatro, donde se agrega lo de cada página:
//
//	head  lo de antes de </head> (sin <title>, sin la descripción y sin comentarios) → después, las etiquetas;
//	open  de </head> hasta <div id="root"> inclusive                               → después, la primera vista;
//	close de </div> del root hasta antes de </body>                                → después, los datos;
//	tail  de </body> en adelante.
type pageShell struct {
	head, open, close, tail string
}

// rootDiv es donde React pinta la página (src/main.tsx): ahí va la primera vista que escribe Go.
const rootDiv = `<div id="root"></div>`

var (
	// shellComment son los comentarios de HTML (<!-- … -->): en la página compilada solo pesan, y uno podría mencionar
	// una etiqueta y confundir la búsqueda. (?s) hace que «.» también cubra los saltos de línea.
	shellComment = regexp.MustCompile(`(?s)<!--.*?-->\s*`)
	// shellTitle es el <title> de index.html; cada página pone el suyo. (?i): sin importar mayúsculas.
	shellTitle = regexp.MustCompile(`(?is)<title>.*?</title>\s*`)
	// shellDescription es la descripción de index.html; cada página pone la suya.
	shellDescription = regexp.MustCompile(`(?is)<meta\s+name="description"[^>]*>\s*`)
)

// NewPedidosApp lee index.html de la carpeta compilada y la prepara. Devuelve un error si no está o si no tiene la
// forma que espera la API (un <title>, un </head>, un <div id="root"></div> y un </body>): cmd/api se niega a arrancar, para no descubrirlo
// cuando un cliente abra un enlace.
func NewPedidosApp(files fs.FS) (*PedidosApp, error) {
	index, err := fs.ReadFile(files, "index.html")
	if err != nil {
		return nil, fmt.Errorf("la web de pedidos no tiene index.html (¿corriste pnpm --filter @umami/pedidos build?): %w", err)
	}
	shell, err := parseShell(string(index))
	if err != nil {
		return nil, err
	}
	return &PedidosApp{files: files, shell: shell}, nil
}

// parseShell parte index.html (ver pageShell).
func parseShell(doc string) (pageShell, error) {
	doc = shellComment.ReplaceAllString(doc, "")
	if n := len(shellTitle.FindAllStringIndex(doc, -1)); n != 1 {
		return pageShell{}, fmt.Errorf("index.html de la web de pedidos tiene %d <title>; se esperaba uno", n)
	}
	doc = shellTitle.ReplaceAllString(doc, "")
	doc = shellDescription.ReplaceAllString(doc, "")
	if strings.Count(doc, "</head>") != 1 || strings.Count(doc, "</body>") != 1 || strings.Count(doc, rootDiv) != 1 {
		return pageShell{}, errors.New(`index.html de la web de pedidos tiene que tener un </head>, un <div id="root"></div> y un </body>`)
	}
	headEnd := strings.Index(doc, "</head>")
	rootStart := strings.Index(doc, rootDiv)
	rootInside := rootStart + len(`<div id="root">`) // Justo antes de su </div>.
	bodyEnd := strings.Index(doc, "</body>")
	if !(headEnd < rootStart && rootStart < bodyEnd) {
		return pageShell{}, errors.New(`index.html de la web de pedidos tiene que tener </head>, <div id="root"></div> y </body> en ese orden`)
	}
	return pageShell{head: doc[:headEnd], open: doc[headEnd:rootInside], close: doc[rootInside:bodyEnd], tail: doc[bodyEnd:]}, nil
}

// pageMeta es lo que cambia en el <head> de cada página.
type pageMeta struct {
	// Title es el <title> y el og:title.
	Title string
	// Description es la descripción y el og:description.
	Description string
	// SiteName es og:site_name (el restaurante); vacío en las páginas sin restaurante.
	SiteName string
	// Image es og:image (el logo, una dirección https); vacía si no tiene.
	Image string
	// ThemeColor es el color del restaurante (#rrggbb) para la barra del navegador; vacío si no tiene.
	ThemeColor string
	// NoIndex le pide a los buscadores no guardar la página (la de «no encontrada»).
	NoIndex bool
}

// Las páginas sin restaurante: la portada (/) y la de una dirección que no existe.
var (
	pedidosHomeMeta     = pageMeta{Title: "Pedidos en línea", Description: "Menú y pedidos en línea del restaurante."}
	pedidosNotFoundMeta = pageMeta{Title: "No encontramos esta página",
		Description: "Revisa el enlace que te compartió el restaurante: puede que haya cambiado.", NoIndex: true}
)

// render arma el HTML de una página: las etiquetas de m en el <head>, la primera vista (view, ya escapada por su
// plantilla) dentro de <div id="root"> y, si data no es nil, los datos antes de </body>.
//
// Todo lo que viene del restaurante pasa por html.EscapeString (convierte < > & ' " en entidades), así que un nombre
// como «Tacos "El Güero" <script>» se muestra como texto. data es JSON de json.Marshal, que escapa < > & como
// \u003c…: dentro de <script> no puede aparecer un «</script>» que cierre la etiqueta antes de tiempo.
func (s pageShell) render(m pageMeta, view, data []byte) []byte {
	var b bytes.Buffer // Un bytes.Buffer crece solo; escribir en él no falla.
	b.WriteString(s.head)
	b.WriteString("<title>" + html.EscapeString(m.Title) + "</title>\n")
	meta := func(attr, key, value string) {
		if value != "" {
			fmt.Fprintf(&b, "<meta %s=%q content=\"%s\">\n", attr, key, html.EscapeString(value))
		}
	}
	meta("name", "description", m.Description)
	if m.NoIndex {
		meta("name", "robots", "noindex")
	}
	if m.SiteName != "" {
		// Open Graph (ogp.me): lo que leen WhatsApp, Facebook y otros para la vista previa de un enlace.
		meta("property", "og:type", "website")
		meta("property", "og:locale", "es_MX")
		meta("property", "og:site_name", m.SiteName)
		meta("property", "og:title", m.Title)
		meta("property", "og:description", m.Description)
		meta("property", "og:image", m.Image)
		meta("name", "twitter:card", "summary")
	}
	meta("name", "theme-color", m.ThemeColor)
	b.WriteString(s.open)
	b.Write(view)
	b.WriteString(s.close)
	if data != nil {
		b.WriteString(`<script id="umami-storefront" type="application/json">`)
		b.Write(data)
		b.WriteString("</script>\n")
	}
	b.WriteString(s.tail)
	return b.Bytes()
}

// storefrontMeta arma las etiquetas de la página de una sucursal. El título es el mismo que pone la página
// (pageTitle en apps/pedidos): el restaurante y, si tiene más sucursales con página, la sucursal.
func storefrontMeta(p storefrontJSON) pageMeta {
	title := p.Restaurant.Name
	description := "Menú y pedidos en línea de " + p.Restaurant.Name
	if len(p.OtherBranches) > 0 {
		title += " · " + p.Branch.Name
		description += ", sucursal " + p.Branch.Name
	}
	description += "."
	if p.Branch.Address != nil {
		description += " " + *p.Branch.Address
	}
	m := pageMeta{Title: title, Description: description, SiteName: p.Restaurant.Name}
	if p.Restaurant.LogoURL != nil {
		m.Image = *p.Restaurant.LogoURL
	}
	if p.Restaurant.BrandColor != nil {
		m.ThemeColor = *p.Restaurant.BrandColor
	}
	return m
}

// ---------------------------------------------------------------------------------------------------------------
// Handlers (fuera de routeTable: no son operaciones de la API, ver NewRouter)
// ---------------------------------------------------------------------------------------------------------------

// pedidosHome atiende GET /: la portada sin restaurante («Abre el enlace que te compartió el restaurante»).
func (h *handlers) pedidosHome(w http.ResponseWriter, r *http.Request) {
	h.writePage(w, r, http.StatusOK, h.pedidos.shell.render(pedidosHomeMeta, nil, nil))
}

// pedidosPage atiende GET /{slug}: la página de pedidos de una sucursal, con sus etiquetas y sus datos.
//
//   - Un nombre que no puede ser una dirección (favicon.ico, robots.txt) responde 404 en problem+json, sin página.
//   - Una dirección que no existe responde 404 con la página «No encontramos esta página».
//   - Si la base falla, responde la página sin datos (200) y lo anota: la página los pide a la API y, si tampoco
//     puede, muestra «No pudimos cargar el menú» con «Reintentar». Un cliente nunca ve una página en blanco.
func (h *handlers) pedidosPage(w http.ResponseWriter, r *http.Request) {
	raw := r.PathValue("slug")
	if _, ok := storefront.LookupSlug(raw); !ok {
		h.notFound(w, r)
		return
	}
	page, branch, err := h.openStorefront(r.Context(), raw)
	if errors.Is(err, storefront.ErrNotFound) {
		h.writePage(w, r, http.StatusNotFound, h.pedidos.shell.render(pedidosNotFoundMeta, nil, nil))
		return
	}
	var out storefrontJSON
	var data []byte
	if err == nil {
		out, data, err = h.storefrontPageData(r.Context(), page, branch)
	}
	if err != nil {
		h.logger.Error("no se pudo armar la página de pedidos; se manda sin datos", "error", err, "slug", raw)
		h.writePage(w, r, http.StatusOK, h.pedidos.shell.render(pedidosHomeMeta, nil, nil))
		return
	}
	// La primera vista (el menú ya escrito en HTML) es para que se vea antes de que llegue el JavaScript. Si no se
	// puede escribir, la página sigue sirviendo: React la pinta con los datos.
	view, err := renderStorefrontPage(out)
	if err != nil {
		h.logger.Error("no se pudo escribir la primera vista de la página de pedidos", "error", err, "slug", raw)
	}
	h.writePage(w, r, http.StatusOK, h.pedidos.shell.render(storefrontMeta(out), view, data))
}

// storefrontPageData arma los datos de la página de una sucursal ya abierta: los mismos de GET /v1/storefronts/{slug}
// para el día de operación de hoy en esa sucursal, y su JSON para ponerlo dentro del HTML.
//
// Por qué aparte: cada paso puede fallar (la zona horaria, la base, el JSON) y todos terminan igual en pedidosPage
// (la página sin datos). Con un `return` por paso, la función se lee de arriba abajo, sin un `if` dentro de otro.
func (h *handlers) storefrontPageData(ctx context.Context, page storefront.Page, branch catalog.Branch) (storefrontJSON, []byte, error) {
	clock, err := businessday.NewClock(branch.Timezone, branch.DayStart)
	if err != nil {
		return storefrontJSON{}, nil, err
	}
	out, err := h.storefrontBody(ctx, page, branch, clock.Date(h.now()))
	if err != nil {
		return storefrontJSON{}, nil, err
	}
	data, err := json.Marshal(out)
	if err != nil {
		return storefrontJSON{}, nil, err
	}
	return out, data, nil
}

// writePage responde una página HTML con su ETag (la huella del HTML) y no-cache: el navegador la guarda, pero pregunta
// antes de usarla y recibe 304 si nada cambió (ni el menú, ni lo agotado, ni el día).
func (h *handlers) writePage(w http.ResponseWriter, r *http.Request, status int, body []byte) {
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "no-cache")
	// nosniff: el navegador no adivina otro tipo que el declarado. Los demás encabezados de seguridad (CSP) se ponen
	// con Caddy en producción (P-094).
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if status == http.StatusOK && r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		// r.Pattern y no la dirección: la de seguimiento lleva el enlace del cliente (ADR-0033).
		h.logger.Warn("no se pudo escribir la página", "error", err, "route", r.Pattern)
	}
}

// pedidosAsset atiende GET /assets/{file...}: el JavaScript, el CSS y la fuente compilados.
//
// Vite pone la huella del contenido en el nombre (index-CmfbcNqn.js): un archivo con ese nombre nunca cambia, así que
// se guarda un año sin preguntar (immutable). Lo que no existe responde 404 en problem+json, sin ese encabezado: un
// 404 guardado un año sería un archivo perdido para siempre en ese celular.
func (h *handlers) pedidosAsset(w http.ResponseWriter, r *http.Request) {
	// path.Join limpia la ruta: «assets/../index.html» queda «index.html». El mux de Go ya redirige las rutas con «..»
	// antes de llegar aquí, pero no se depende de eso: si lo que queda no está dentro de assets/, es 404 (si no,
	// index.html saldría guardado un año como si fuera un archivo con huella).
	name := path.Join("assets", r.PathValue("file"))
	if !strings.HasPrefix(name, "assets/") {
		h.notFound(w, r)
		return
	}
	// fs.Stat rechaza rutas inválidas: no se sale de la carpeta. Una carpeta tampoco se lista.
	info, err := fs.Stat(h.pedidos.files, name)
	if err != nil || info.IsDir() {
		h.notFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// http.ServeFileFS pone el tipo según la extensión y atiende Range e If-Modified-Since.
	http.ServeFileFS(w, r, h.pedidos.files, name)
}
