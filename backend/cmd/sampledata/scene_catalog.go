package main

import (
	"context"       // El resumen.
	"encoding/json" // Armar los documentos y leer las respuestas.
	"errors"        // errors.New.
	"fmt"           // El reporte.
	"io"            // io.Writer.
	"net/http"      // Leer el ETag del encabezado.
	"os"            // Buscar el catálogo de ejemplo.
	"path/filepath" // Rutas.
	"strings"       // strings.Join.
	"time"          // El día de hoy para el resumen.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
)

// catalogFile es el menú de El Machín de los casos de precio (es público: se puede usar como semilla, CLAUDE.md).
const catalogFile = "contracts/examples/pricing/el-machin/catalog.json"

// findRepoFile busca una ruta del repositorio subiendo desde la carpeta de trabajo: el comando corre desde la raíz
// (datos-ficticios.sh) y la prueba, desde backend/cmd/sampledata.
func findRepoFile(rel string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, rel)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no se encontró %s subiendo desde la carpeta de trabajo", rel)
		}
		dir = parent
	}
}

// key es una Idempotency-Key nueva para una escritura de la escena.
func key() []string { return []string{"Idempotency-Key", uuid.NewV7().String()} }

// sceneCatalog es la escena del menú (sesión 1.3.2, CU-022, CU-011, CU-001), toda por la API: Ana (administradora en
// las dos sucursales de La Ola) carga el menú de El Machín sección por sección y producto por producto, sube el precio
// del ceviche de litro, cruza por error los nombres del litro y el kilo (1.3.5), ve el historial y restaura la versión
// de antes de los dos cambios; pone en Playa un precio propio; la cocina de
// Centro agota el pulpo por hoy; y un cliente sin sesión ve el menú público de Centro y cotiza un carrito (con pulpo,
// no se puede).
func (f *flows) sceneCatalog() error {
	f.catalogRan = true
	path, err := findRepoFile(catalogFile)
	if err != nil {
		return err
	}
	file, err := catalogfile.Read(path)
	if err != nil {
		return err
	}
	data, err := f.step("ana-cat", "Ana entra para editar el menú", "POST", "/v1/auth/login", login(f.w.admin.email, Password), 200)
	if err != nil {
		return err
	}
	var session struct {
		Branches []struct {
			ID   uuid.UUID `json:"id"`
			Name string    `json:"name"`
		} `json:"branches"`
	}
	if err := json.Unmarshal(data, &session); err != nil {
		return fmt.Errorf("leer la sesión de Ana: %w", err)
	}
	var playa uuid.UUID
	for _, b := range session.Branches {
		switch b.Name {
		case "Centro":
			f.olaCentro = b.ID
		case "Playa":
			playa = b.ID
		}
	}
	data, err = f.step("ana-cat", "Ana ve los perfiles de impuestos", "GET", "/v1/menu/tax-profiles", "", 200)
	if err != nil {
		return err
	}
	var profiles struct {
		Data []struct {
			ID uuid.UUID `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &profiles); err != nil || len(profiles.Data) == 0 {
		return fmt.Errorf("La Ola no tiene perfil de impuestos: %v", err)
	}
	tax := profiles.Data[0].ID

	// Las secciones, en el orden en que aparecen en el catálogo.
	keys := catalogfile.NewKeys()
	menu := file.Menu(keys) // Ids nuevos (UUIDv7) para cada pieza: el editor los genera.
	categoryID := map[uuid.UUID]uuid.UUID{}
	for _, c := range menu.Categories {
		data, err := f.step("ana-cat", "Ana crea la sección «"+c.Name+"»", "POST", "/v1/menu/categories",
			fmt.Sprintf(`{"name":%q}`, c.Name), 201, key()...)
		if err != nil {
			return err
		}
		var saved struct {
			Category struct {
				ID uuid.UUID `json:"id"`
			} `json:"category"`
		}
		if err := json.Unmarshal(data, &saved); err != nil {
			return err
		}
		categoryID[c.ID] = saved.Category.ID
	}
	// Los productos completos.
	productID := map[string]uuid.UUID{}
	for i, p := range menu.Products {
		p.CategoryID, p.TaxProfileID, p.StationKind = categoryID[p.CategoryID], tax, file.Products[i].Station
		body, err := productBody(p)
		if err != nil {
			return err
		}
		data, err := f.step("ana-cat", "Ana da de alta «"+p.Name+"»", "POST", "/v1/menu/products", body, 201, key()...)
		if err != nil {
			return err
		}
		var saved struct {
			Product catalog.ProductDoc `json:"product"`
		}
		if err := json.Unmarshal(data, &saved); err != nil {
			return err
		}
		productID[file.Products[i].Key] = saved.Product.ID
	}

	// Sube el ceviche de litro con pescado $10.00, revisa el historial y se arrepiente: restaura la versión anterior.
	ceviche := "/v1/menu/products/" + productID["ceviche"].String()
	before, err := f.lastVersion()
	if err != nil {
		return err
	}
	etag, doc, err := f.readProduct(ceviche)
	if err != nil {
		return err
	}
	fishLiter := keys.ID(catalogfile.RuleKey("ceviche/liter/seafood=pescado/seafood#1"))
	for i := range doc.PriceRules {
		if doc.PriceRules[i].ID == fishLiter {
			doc.PriceRules[i].PriceCents += 1000
		}
	}
	body, err := productBody(doc.Product())
	if err != nil {
		return err
	}
	if _, err := f.step("ana-cat", "Ana sube el ceviche de litro con pescado a $240.00", "PUT", ceviche, body, 200,
		append(key(), "If-Match", etag)...); err != nil {
		return err
	}
	if _, err := f.step("ana-cat", "Otra pestaña de Ana guarda con el ETag viejo", "PUT", ceviche, body, 412,
		append(key(), "If-Match", etag)...); err != nil {
		return err
	}
	// Cruza por error los nombres del litro y el kilo en un solo guardado: los dos nombres ya existen y se intercambian
	// sin chocar (P-080). Lee otra vez el producto: el ETag cambió con el guardado anterior.
	etag, doc, err = f.readProduct(ceviche)
	if err != nil {
		return err
	}
	liter, kilo := keys.ID(catalogfile.VariantKey("ceviche", "liter")), keys.ID(catalogfile.VariantKey("ceviche", "kilo"))
	names := map[uuid.UUID]string{}
	for _, v := range doc.Variants {
		names[v.ID] = v.Name
	}
	for i, v := range doc.Variants {
		switch v.ID {
		case liter:
			doc.Variants[i].Name = names[kilo]
		case kilo:
			doc.Variants[i].Name = names[liter]
		}
	}
	if body, err = productBody(doc.Product()); err != nil {
		return err
	}
	if _, err := f.step("ana-cat", "Ana cruza por error los nombres del litro y el kilo", "PUT", ceviche, body, 200,
		append(key(), "If-Match", etag)...); err != nil {
		return err
	}
	if _, err := f.step("ana-cat", "Ana ve el historial del menú", "GET", "/v1/menu/versions?limit=5", "", 200); err != nil {
		return err
	}
	if _, err := f.step("ana-cat", fmt.Sprintf("Ana restaura la versión %d (el precio y los nombres regresan)", before), "POST",
		fmt.Sprintf("/v1/menu/versions/%d/restore", before), "", 200, key()...); err != nil {
		return err
	}

	// Ajustes de las sucursales y agotados.
	if _, err := f.step("ana-cat", "Ana pone en Playa el ceviche de litro con pescado a $250.00", "PUT",
		"/v1/branches/"+playa.String()+"/menu/price-overrides/"+fishLiter.String(), `{"price_cents":25000}`, 200, key()...); err != nil {
		return err
	}
	if _, err := f.step("ana-cat", "Ana crea la estación «Barra fría» en Centro", "POST", "/v1/branches/"+f.olaCentro.String()+"/stations",
		`{"name":"Barra fría","kind":"cold"}`, 201, key()...); err != nil {
		return err
	}
	var pulpo []string
	for _, jp := range file.Products {
		for _, g := range jp.OptionGroups {
			for _, o := range g.Options {
				if o.Key == "pulpo" {
					pulpo = append(pulpo, fmt.Sprintf("%q", keys.ID(catalogfile.OptionKey(jp.Key, g.Key, o.Key)).String()))
				}
			}
		}
	}
	pulpoJSON := "[" + strings.Join(pulpo, ",") + "]"
	if _, err := f.step("ana-cat", fmt.Sprintf("En Centro se acabó el pulpo (%d productos lo usan)", len(pulpo)), "POST",
		"/v1/branches/"+f.olaCentro.String()+"/availability-blocks",
		`{"until":"end_of_day","option_ids":`+pulpoJSON+`,"reason":"Se acabó el pulpo"}`, 201, key()...); err != nil {
		return err
	}

	// Un cliente sin sesión: el menú público de Centro y dos cotizaciones.
	centro := "/v1/branches/" + f.olaCentro.String()
	if _, err := f.step("cliente", "Un cliente ve el menú de Centro (pulpo agotado)", "GET", centro+"/menu", "", 200); err != nil {
		return err
	}
	item := func(option string) string {
		return fmt.Sprintf(`{"items":[{"product_id":%q,"variant_id":%q,"options":{%q:[%q]},"quantity":2}]}`,
			productID["ceviche"].String(), keys.ID(catalogfile.VariantKey("ceviche", "liter")).String(),
			keys.ID(catalogfile.GroupKey("ceviche", "seafood")).String(), keys.ID(catalogfile.OptionKey("ceviche", "seafood", option)).String())
	}
	if _, err := f.step("cliente", "El cliente cotiza 2 ceviches de litro con pescado ($460.00)", "POST", centro+"/quotes", item("pescado"), 200); err != nil {
		return err
	}
	_, err = f.step("cliente", "El cliente cotiza ceviche con pulpo: se acabó por hoy", "POST", centro+"/quotes", item("pulpo"), 422)
	return err
}

// productBody es el documento que manda el editor para un producto (ProductInput): el producto completo sin id,
// archivado ni último guardado.
func productBody(p catalog.Product) (string, error) {
	d := catalog.DocOfProduct(p)
	in := map[string]any{"category_id": d.CategoryID, "name": d.Name, "description": d.Description, "station_kind": d.StationKind,
		"tax_profile_id": d.TaxProfileID, "image_url": d.ImageURL, "active": true, "sort": d.Sort, "variants": d.Variants,
		"option_groups": d.OptionGroups, "price_rules": d.PriceRules}
	b, err := json.Marshal(in)
	return string(b), err
}

// readProduct lee un producto con su ETag, del encabezado de la respuesta (lo que hace el editor antes de guardar).
func (f *flows) readProduct(path string) (string, catalog.ProductDoc, error) {
	req, err := http.NewRequest(http.MethodGet, f.srv.URL+path, nil)
	if err != nil {
		return "", catalog.ProductDoc{}, err
	}
	res, err := f.browsers["ana-cat"].Do(req)
	if err != nil {
		return "", catalog.ProductDoc{}, err
	}
	defer res.Body.Close()
	fmt.Fprintf(f.out, "  %-64s %s %-28s → %d\n", "Ana abre el ceviche en el editor", "GET", shortPath(path), res.StatusCode)
	var doc catalog.ProductDoc
	if err := json.NewDecoder(res.Body).Decode(&doc); err != nil {
		return "", catalog.ProductDoc{}, err
	}
	etag := res.Header.Get("ETag")
	if etag == "" {
		return "", catalog.ProductDoc{}, errors.New("el producto llegó sin ETag")
	}
	return etag, doc, nil
}

// lastVersion es la versión actual del menú de La Ola, leída por la API.
func (f *flows) lastVersion() (int, error) {
	_, data, err := f.do(f.browsers["ana-cat"], "Ana mira qué versión del menú hay", "GET", "/v1/menu", "")
	if err != nil {
		return 0, err
	}
	var m struct {
		MenuVersion *int `json:"menu_version"`
	}
	if err := json.Unmarshal(data, &m); err != nil || m.MenuVersion == nil {
		return 0, errors.New("el menú de La Ola no tiene versión")
	}
	return *m.MenuVersion, nil
}

// catalogSummary imprime lo que dejó la escena catalogo, leído por el store con la empresa declarada (las tablas del
// menú tienen RLS forzado también para su dueño).
func catalogSummary(ctx context.Context, f *flows, out io.Writer) error {
	menu, err := f.store.LoadAdminMenu(ctx, f.w.ola, false)
	if err != nil {
		return err
	}
	rules := 0
	for _, p := range menu.Products {
		rules += len(p.Rules)
	}
	versions, err := f.store.ListMenuVersions(ctx, f.w.ola)
	if err != nil {
		return err
	}
	clock, err := businessday.NewClock("America/Mexico_City", 5*time.Hour)
	if err != nil {
		return err
	}
	blocks, err := f.store.ListAvailabilityBlocks(ctx, f.w.ola, f.olaCentro, clock.Date(time.Now()))
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "  categories:       %d secciones del menú de La Ola\n", len(menu.Categories))
	fmt.Fprintf(out, "  products:         %d productos con %d reglas de precio activas\n", len(menu.Products), rules)
	fmt.Fprintf(out, "  menu_snapshots:   %d versiones del menú (la última: %q)\n", len(versions), labelOf(versions))
	fmt.Fprintf(out, "  availability_blocks: %d agotados hoy en Centro\n", len(blocks))
	return nil
}

// labelOf es la etiqueta de la versión más reciente.
func labelOf(versions []catalog.VersionSummary) string {
	if len(versions) == 0 || versions[0].Label == nil {
		return ""
	}
	return *versions[0].Label
}
