package main

import (
	"context"       // El resumen.
	"encoding/json" // Leer la página pública.
	"fmt"           // El reporte.
	"io"            // io.Writer e io.ReadAll.
	"net/http"      // La petición que lee el ETag.
	"regexp"        // El og:title de la página.
	"strings"       // strings.ToUpper.

	"github.com/jackc/pgx/v5/pgxpool" // El pool del dueño para el resumen.
	"uuid"
)

// sceneStorefront es la escena de la página de pedidos (sesión 1.4.1, ADR-0029), toda por la API:
//   - Ana (ADM en las dos sucursales de La Ola) ve que su empresa aún no tiene página, pone el logo y el color de la
//     marca y le da una dirección a Centro y otra a Playa. Intenta usar una palabra reservada («admin») y la dirección
//     de Centro para Playa: las dos se rechazan.
//   - Carla (CAJ) intenta cambiar el color: no tiene el permiso ManageStorefront.
//   - Gerardo (ADM en El Faro) elige El Faro y le pone su color y su dirección.
//   - Un cliente sin sesión abre la página de Centro (con el menú si corrió la escena catalogo), la vuelve a pedir con
//     su ETag (304: nada cambió), la escribe en mayúsculas (es la misma) y prueba una dirección que no existe (404).
//   - WhatsApp descarga el enlace de Centro (la página HTML, no la API) y lee su og:title para la vista previa; un
//     enlace viejo da la página «no encontrada» (404).
//
// Las direcciones llevan la marca de la corrida («la-ola-centro-1224-150405»): son únicas en todo Umami y la base de
// desarrollo guarda las de corridas anteriores.
func (f *flows) sceneStorefront() error {
	f.storefrontRan = true
	w := f.w
	f.slugs = map[string]string{
		"centro": "la-ola-centro-" + w.tag,
		"playa":  "la-ola-playa-" + w.tag,
		"faro":   "el-faro-" + w.tag,
	}

	// Ana entra en un navegador propio de esta escena, elige La Ola (si corrió la escena invitaciones, Ana ya está
	// también en El Faro) y toma sus dos sucursales de la sesión.
	if _, err := f.step("ana-ped", "Ana entra para armar la página de pedidos", "POST", "/v1/auth/login", login(w.admin.email, Password), 200); err != nil {
		return err
	}
	data, err := f.step("ana-ped", "Ana elige Mariscos La Ola", "PUT", "/v1/auth/session/company",
		fmt.Sprintf(`{"company_id":%q}`, w.ola.String()), 200)
	if err != nil {
		return err
	}
	centro, err := branchNamed(data, "Centro")
	if err != nil {
		return err
	}
	playa, err := branchNamed(data, "Playa")
	if err != nil {
		return err
	}
	slugPath := func(branch uuid.UUID) string { return "/v1/branches/" + branch.String() + "/storefront" }
	slugBody := func(slug string) string { return fmt.Sprintf(`{"slug":%q}`, slug) }

	// Los pasos de La Ola, en orden. Cada escritura lleva su Idempotency-Key (contrato 0.7.0).
	steps := []struct {
		who, label, method, path, body string
		want                           int
		write                          bool
	}{
		{"ana-ped", "Ana ve la página de La Ola (sin marca ni direcciones)", "GET", "/v1/storefront", "", 200, false},
		{"ana-ped", "Ana pone el logo y el color de La Ola", "PATCH", "/v1/storefront",
			`{"logo_url":"https://imagenes.example/la-ola.png","brand_color":"#0E7490"}`, 200, true},
		{"ana-ped", "Ana le da su dirección a Centro", "PUT", slugPath(centro), slugBody(f.slugs["centro"]), 200, true},
		{"ana-ped", "Ana intenta «admin» para Playa (palabra reservada)", "PUT", slugPath(playa), slugBody("admin"), 400, true},
		{"ana-ped", "Ana intenta para Playa la dirección de Centro", "PUT", slugPath(playa), slugBody(f.slugs["centro"]), 400, true},
		{"ana-ped", "Ana le da su propia dirección a Playa", "PUT", slugPath(playa), slugBody(f.slugs["playa"]), 200, true},
		{"carla-ped", "Carla (CAJ) intenta cambiar el color de La Ola", "PATCH", "/v1/storefront", `{"brand_color":"#be123c"}`, 403, true},
	}
	carlaPassword := Password
	if f.authRan {
		carlaPassword = newPassword // La escena auth le cambió la contraseña.
	}
	if _, err := f.step("carla-ped", "Carla entra", "POST", "/v1/auth/login", login(w.cajera.email, carlaPassword), 200); err != nil {
		return err
	}
	for _, s := range steps {
		var headers []string
		if s.write {
			headers = key()
		}
		if _, err := f.step(s.who, s.label, s.method, s.path, s.body, s.want, headers...); err != nil {
			return err
		}
	}

	// Gerardo trabaja en las dos empresas: entra, elige El Faro y arma su página (solo el color; sin logo).
	if _, err := f.step("gerardo-ped", "Gerardo entra (dos empresas)", "POST", "/v1/auth/login", login(w.gerente.email, Password), 200); err != nil {
		return err
	}
	data, err = f.step("gerardo-ped", "Gerardo elige Tacos El Faro", "PUT", "/v1/auth/session/company",
		fmt.Sprintf(`{"company_id":%q}`, w.faro.String()), 200)
	if err != nil {
		return err
	}
	faroCentro, err := branchNamed(data, "Centro")
	if err != nil {
		return err
	}
	if _, err := f.step("gerardo-ped", "Gerardo pone el color de El Faro", "PATCH", "/v1/storefront", `{"brand_color":"#b45309"}`, 200, key()...); err != nil {
		return err
	}
	if _, err := f.step("gerardo-ped", "Gerardo le da su dirección a El Faro Centro", "PUT", slugPath(faroCentro),
		slugBody(f.slugs["faro"]), 200, key()...); err != nil {
		return err
	}

	// Un cliente sin sesión abre la página de Centro y la vuelve a pedir con el ETag que recibió.
	page := "/v1/storefronts/" + f.slugs["centro"]
	etag, body, err := f.readStorefront(page)
	if err != nil {
		return err
	}
	var got struct {
		OtherBranches []struct {
			Slug string `json:"slug"`
		} `json:"other_branches"`
		Menu struct {
			Categories []struct {
				Products []struct {
					FromPrice *int64 `json:"from_price_cents"` // null: hoy no se puede pedir (agotado).
				} `json:"products"`
			} `json:"categories"`
		} `json:"menu"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		return fmt.Errorf("leer la página de Centro: %w", err)
	}
	var products, withPrice int
	for _, c := range got.Menu.Categories {
		for _, p := range c.Products {
			products++
			if p.FromPrice != nil {
				withPrice++
			}
		}
	}
	fmt.Fprintf(f.out, "    (la página trae %d productos, %d con «desde $X», y %d sucursal(es) más de La Ola)\n",
		products, withPrice, len(got.OtherBranches))
	if _, err := f.step("cliente-ped", "El cliente la vuelve a pedir con su ETag (nada cambió)", "GET", page, "", 304,
		"If-None-Match", etag); err != nil {
		return err
	}
	if _, err := f.step("cliente-ped", "El cliente la escribe en mayúsculas (es la misma)", "GET",
		"/v1/storefronts/"+strings.ToUpper(f.slugs["centro"]), "", 200); err != nil {
		return err
	}
	if _, err := f.step("cliente-ped", "El cliente prueba una dirección que no existe", "GET",
		"/v1/storefronts/no-existe-"+w.tag, "", 404); err != nil {
		return err
	}

	// El enlace que comparte el restaurante es la página, no la API (ADR-0029 §4): WhatsApp la descarga sin ejecutar
	// JavaScript y arma la vista previa con su título y sus etiquetas og:.
	html, err := f.step("whatsapp-ped", "WhatsApp arma la vista previa del enlace de Centro", "GET", "/"+f.slugs["centro"], "", 200)
	if err != nil {
		return err
	}
	if m := ogTitle.FindSubmatch(html); m != nil {
		fmt.Fprintf(f.out, "    (la vista previa dice «%s»)\n", m[1])
	} else {
		fmt.Fprintf(f.out, "    ⚠ la página no trae og:title\n")
	}
	if _, err := f.step("whatsapp-ped", "Alguien abre un enlace viejo (página «no encontrada»)", "GET",
		"/no-existe-"+w.tag, "", 404); err != nil {
		return err
	}
	return nil
}

// ogTitle saca el título de la vista previa (<meta property="og:title" content="…">) de la página.
var ogTitle = regexp.MustCompile(`<meta property="og:title" content="([^"]*)">`)

// minimalPedidosHTML es la web de pedidos más chica que la API sabe servir (un <title>, un </head> y un </body>): la
// usan los datos ficticios cuando .env no tiene UMAMI_PEDIDOS_DIR. Sin el JavaScript ni el CSS de apps/pedidos, trae
// lo que lee WhatsApp y el menú escrito en HTML (sin estilos).
const minimalPedidosHTML = `<!doctype html>
<html lang="es-MX" data-theme="light">
<head><meta charset="utf-8"><title>Pedidos en línea</title></head>
<body><div id="root"></div></body>
</html>
`

// readStorefront abre la página pública sin sesión y devuelve su ETag y su cuerpo. No usa step porque necesita leer
// el encabezado ETag, que step no devuelve.
func (f *flows) readStorefront(path string) (string, []byte, error) {
	c, err := f.browser()
	if err != nil {
		return "", nil, err
	}
	f.browsers["cliente-ped"] = c // Los pasos siguientes del cliente usan este mismo navegador.
	req, err := http.NewRequest("GET", f.srv.URL+path, nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("User-Agent", "datos-ficticios/"+f.w.tag)
	res, err := c.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", nil, err
	}
	fmt.Fprintf(f.out, "  %-64s %s %-28s → %d\n", "Un cliente sin sesión abre la página de Centro", "GET", shortPath(path), res.StatusCode)
	if res.StatusCode != http.StatusOK {
		fmt.Fprintf(f.out, "    ⚠ se esperaba 200: %s\n", strings.TrimSpace(string(body)))
	}
	return res.Header.Get("ETag"), body, nil
}

// storefrontSummary imprime la marca de las dos empresas y las direcciones públicas de sus sucursales.
func storefrontSummary(ctx context.Context, owner *pgxpool.Pool, f *flows, out io.Writer) error {
	w := f.w
	var withLogo, withColor int
	if err := owner.QueryRow(ctx, `SELECT count(logo_url), count(brand_color) FROM companies WHERE id = ANY($1)`,
		[]uuid.UUID{w.ola, w.faro}).Scan(&withLogo, &withColor); err != nil {
		return err
	}
	fmt.Fprintf(out, "  companies:        %d con logo y %d con color de marca\n", withLogo, withColor)
	rows, err := owner.Query(ctx, `SELECT name, slug FROM branches WHERE company_id = ANY($1) AND slug IS NOT NULL
		ORDER BY slug`, []uuid.UUID{w.ola, w.faro})
	if err != nil {
		return err
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var name, slug string
		if err := rows.Scan(&name, &slug); err != nil {
			return err
		}
		lines = append(lines, fmt.Sprintf("    %-8s /%s", name, slug))
	}
	if err := rows.Err(); err != nil {
		return err
	}
	fmt.Fprintf(out, "  branches.slug:    %d sucursales con página de pedidos\n", len(lines))
	for _, l := range lines {
		fmt.Fprintln(out, l)
	}
	return nil
}
