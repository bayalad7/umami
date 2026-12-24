package httpapi

import (
	"net/http"          // Métodos y códigos.
	"net/http/httptest" // La petición sin sesión de la página de El Machín.
	"path/filepath"     // La ruta del catálogo de El Machín.
	"strconv"           // Llaves de idempotencia distintas.
	"testing"           // Pruebas de Go.
	"time"              // El día del agotado y la hora de inicio del día.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

// TestStorefrontOverHTTP recorre la página de pedidos por HTTP contra PostgreSQL real (ADR-0029) y guarda cada
// respuesta para el contrato:
//   - sin dirección, la página no existe (404); la dueña le pone una al centro y otra al norte;
//   - una dirección mal escrita, reservada o que ya usa otra sucursal se rechaza con su código;
//   - el gerente (administrador solo en el centro) puede cambiar la dirección del centro, pero no la del norte ni la
//     marca, que es de toda la empresa;
//   - la marca: un PATCH que solo trae el color no borra el logo, y null lo quita;
//   - la página pública trae el restaurante, la sucursal, la otra sucursal y el menú con el «precio desde» de cada
//     producto (el taco desde $25.00 en el centro y desde $28.00 en el norte, con su precio propio), sin importar las
//     mayúsculas de la dirección, con ETag y 304.
func TestStorefrontOverHTTP(t *testing.T) {
	e := newEditorEnv(t)
	owner := withCookie(e.owner)
	centro, norte := e.report.Branches["centro"].String(), e.report.Branches["norte"].String()

	rec := e.call(http.MethodGet, "/v1/storefronts/tacos-centro", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("sin dirección: %d", rec.Code)
	}
	checkContractNormalized(t, "get-storefront-page-404", http.MethodGet, "/v1/storefronts/{slug}", rec)

	rec = e.write(http.MethodPut, "/v1/branches/"+centro+"/storefront", `{"slug":"Tacos-Centro"}`)
	if rec.Code != http.StatusOK || decode[branchStorefrontJSON](t, rec.Body.Bytes()).Slug == nil ||
		*decode[branchStorefrontJSON](t, rec.Body.Bytes()).Slug != "tacos-centro" {
		t.Fatalf("dirección del centro: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-branch-storefront-200", http.MethodPut, "/v1/branches/{branch_id}/storefront", rec)

	bad := []struct {
		name, body string
		code       ErrorCode
	}{
		{"con acento", `{"slug":"tacos-centro-ñ"}`, CodeSlugInvalid},
		{"reservada", `{"slug":"admin"}`, CodeSlugReserved},
		{"la del centro", `{"slug":"tacos-centro"}`, CodeSlugInUse},
		{"sin slug", `{}`, CodeValidationFailed},
	}
	for _, tc := range bad {
		rec = e.write(http.MethodPut, "/v1/branches/"+norte+"/storefront", tc.body)
		p := problemOf(t, rec)
		if rec.Code != http.StatusBadRequest || len(p.Errors) != 1 || p.Errors[0].Code != tc.code || p.Errors[0].Pointer != "/slug" {
			t.Errorf("%s: %d %+v", tc.name, rec.Code, p.Errors)
		}
		if tc.code == CodeSlugInUse {
			checkContractNormalized(t, "put-branch-storefront-400", http.MethodPut, "/v1/branches/{branch_id}/storefront", rec)
		}
	}
	if rec = e.write(http.MethodPut, "/v1/branches/"+norte+"/storefront", `{"slug":"tacos-norte"}`); rec.Code != http.StatusOK {
		t.Fatalf("dirección del norte: %d %s", rec.Code, rec.Body)
	}

	manager := withCookie(e.login(t, "gerente@taqueria.example"))
	managerWrite := func(method, path, body string) int {
		e.keyN++
		return e.call(method, path, body, append(manager, "Idempotency-Key", "0193a1b2-test-mgr-"+strconv.Itoa(e.keyN))...).Code
	}
	if code := managerWrite(http.MethodPut, "/v1/branches/"+centro+"/storefront", `{"slug":"tacos-del-centro"}`); code != http.StatusOK {
		t.Errorf("el gerente cambia la dirección del centro: %d", code)
	}
	if code := managerWrite(http.MethodPut, "/v1/branches/"+norte+"/storefront", `{"slug":"tacos-del-norte"}`); code != http.StatusForbidden {
		t.Errorf("el gerente cambia la dirección del norte (es cajero ahí): %d", code)
	}
	if code := managerWrite(http.MethodPatch, "/v1/storefront", `{"brand_color":"#000000"}`); code != http.StatusForbidden {
		t.Errorf("el gerente cambia la marca de toda la empresa: %d", code)
	}

	if rec = e.write(http.MethodPatch, "/v1/storefront", `{"logo_url":"https://imagenes.example/taqueria.png","brand_color":"#B45309"}`); rec.Code != http.StatusOK {
		t.Fatalf("marca: %d %s", rec.Code, rec.Body)
	}
	rec = e.write(http.MethodPatch, "/v1/storefront", `{"brand_color":"#0E7490"}`)
	settings := decode[storefrontSettingsJSON](t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || settings.Restaurant.LogoURL == nil || settings.Restaurant.BrandColor == nil ||
		*settings.Restaurant.BrandColor != "#0e7490" || len(settings.Branches) != 2 {
		t.Fatalf("solo el color, en minúsculas, sin borrar el logo: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "patch-storefront-200", http.MethodPatch, "/v1/storefront", rec)
	rec = e.write(http.MethodPatch, "/v1/storefront", `{"logo_url":null}`)
	if s := decode[storefrontSettingsJSON](t, rec.Body.Bytes()); rec.Code != http.StatusOK || s.Restaurant.LogoURL != nil || s.Restaurant.BrandColor == nil {
		t.Errorf("null quita el logo y deja el color: %d %s", rec.Code, rec.Body)
	}
	// «HTTPS://» en mayúsculas: Go lo rechaza igual que el CHECK de la base, así que es un 400 y no un 500.
	for _, body := range []string{`{}`, `{"brand_color":"azul"}`, `{"logo_url":"http://imagenes.example/x.png"}`, `{"logo_url":"HTTPS://imagenes.example/x.png"}`} {
		if rec = e.write(http.MethodPatch, "/v1/storefront", body); rec.Code != http.StatusBadRequest {
			t.Errorf("marca %s: %d", body, rec.Code)
		}
	}
	rec = e.call(http.MethodGet, "/v1/storefront", "", owner...)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET de la marca: %d", rec.Code)
	}
	checkContractNormalized(t, "get-storefront-200", http.MethodGet, "/v1/storefront", rec)

	// La página pública, sin sesión.
	rec = e.call(http.MethodGet, "/v1/storefronts/Tacos-Del-Centro", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("página del centro: %d %s", rec.Code, rec.Body)
	}
	page := decode[storefrontJSON](t, rec.Body.Bytes())
	if page.Slug != "tacos-del-centro" || page.Restaurant.Name != "Taquería (ficticia)" || page.Branch.Name != "Centro" ||
		len(page.OtherBranches) != 1 || page.OtherBranches[0].Slug != "tacos-norte" || page.Menu.BranchID.String() != centro {
		t.Errorf("página del centro: %+v", page)
	}
	checkContractNormalized(t, "get-storefront-page-200", http.MethodGet, "/v1/storefronts/{slug}", rec)
	etag := rec.Header().Get("ETag")
	if again := e.call(http.MethodGet, "/v1/storefronts/tacos-del-centro", "", "If-None-Match", etag); again.Code != http.StatusNotModified {
		t.Errorf("con el mismo ETag: %d", again.Code)
	}

	taco := e.report.Keys.ID(catalogfile.ProductKey("taco"))
	fromPrice := func(p storefrontJSON) int64 {
		for _, c := range p.Menu.Categories {
			for _, pr := range c.Products {
				if pr.ID == taco && pr.FromPrice != nil {
					return *pr.FromPrice
				}
			}
		}
		return -1
	}
	if got := fromPrice(page); got != 2500 {
		t.Errorf("taco en el centro desde %d, se esperaba 2500", got)
	}
	north := decode[storefrontJSON](t, e.call(http.MethodGet, "/v1/storefronts/tacos-norte", "").Body.Bytes())
	if got := fromPrice(north); got != 2800 {
		t.Errorf("taco en el norte desde %d, se esperaba 2800 (precio de la sucursal)", got)
	}
	for _, slug := range []string{"tacos-centro", "ab", "assets", "tacos%20norte"} {
		if rec = e.call(http.MethodGet, "/v1/storefronts/"+slug, ""); rec.Code != http.StatusNotFound {
			t.Errorf("dirección %q: %d", slug, rec.Code)
		}
	}
}

// TestStorefrontPageWithTheElMachinMenu guarda la página de pedidos con el menú de El Machín (16 productos en 9
// secciones) para el contrato y para las pruebas de apps/pedidos, que así usan respuestas reales del servidor con los dos
// catálogos de ejemplo (la taquería está en get-storefront-page-200). La marca es inventada a propósito: un amarillo
// con poco contraste (situación 8 de ux/referentes.md), y la tostiaguachile está agotada hasta que alguien la regrese.
func TestStorefrontPageWithTheElMachinMenu(t *testing.T) {
	m := elMachinStorefront(t)
	db, slug, color, tosti := m.db, m.slug, m.color, m.tosti
	router := NewRouter(Deps{Version: "test", Logger: discardLogger(), Menu: db.Store, Storefront: db.Store, Now: menuNow})
	req := httptest.NewRequest(http.MethodGet, "/v1/storefronts/"+slug, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("página de El Machín: %d %s", rec.Code, rec.Body)
	}
	page := decode[storefrontJSON](t, rec.Body.Bytes())
	var products, soldOut int
	for _, c := range page.Menu.Categories {
		for _, p := range c.Products {
			products++
			if p.SoldOut {
				soldOut++
				if p.ID != tosti || p.FromPrice != nil {
					t.Errorf("agotado sin precio desde: %+v", p)
				}
			}
		}
	}
	if len(page.Menu.Categories) != 9 || products != 16 || soldOut != 1 || *page.Restaurant.BrandColor != color {
		t.Errorf("página de El Machín: %d secciones, %d productos, %d agotados, color %v", len(page.Menu.Categories), products,
			soldOut, page.Restaurant.BrandColor)
	}
	checkContractNormalized(t, "get-storefront-page-el-machin-200", http.MethodGet, "/v1/storefronts/{slug}", rec)
}

// elMachinStorefront prepara en una base nueva la página de pedidos de El Machín: su menú (16 productos en 9
// secciones), la dirección mariscos-ficticios, un amarillo de marca con poco contraste (situación 8 de
// ux/referentes.md) y la tostiaguachile agotada hasta que alguien la regrese. La usan la prueba de la respuesta JSON y
// las de la página HTML (storefront_page_test.go).
func elMachinStorefront(t *testing.T) elMachinPage {
	t.Helper() // Si algo falla aquí, el error apunta a la línea de la prueba que la llamó.
	db := storetest.New(t)
	ctx := t.Context()
	f, err := catalogfile.Read(filepath.Join("..", "..", "..", "contracts", "examples", "pricing", "el-machin", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	report, err := db.Store.ImportCatalog(ctx, f, store.ImportOptions{CompanyName: "Mariscos (ficticia)",
		Timezone: "America/Mexico_City", BusinessDayStartsAt: 5 * time.Hour,
		Branches: []store.ImportBranch{{Name: "Matriz", FolioPrefix: "MACH"}}})
	if err != nil {
		t.Fatal(err)
	}
	matriz := report.Branches[""]
	slug, color := "mariscos-ficticios", "#facc15"
	if err := db.Store.SetBranchSlug(ctx, report.CompanyID, matriz, &slug); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Store.UpdateBrand(ctx, report.CompanyID, storefront.BrandUpdate{SetBrandColor: true, BrandColor: &color}); err != nil {
		t.Fatal(err)
	}
	// Quien agota tiene que existir (availability_blocks.created_by → users): una persona inventada de la empresa.
	actor := uuid.NewV7()
	err = db.Store.InCompany(ctx, report.CompanyID, func(q *sqlcgen.Queries) error {
		return q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: actor, Name: "Cocina (ficticia)"})
	})
	if err != nil {
		t.Fatal(err)
	}
	tosti := report.Keys.ID(catalogfile.ProductKey("tostiaguachile"))
	if _, err := db.Store.CreateAvailabilityBlocks(ctx, catalog.BlockRequest{CompanyID: report.CompanyID, BranchID: matriz,
		ActorID: actor, From: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), UntilReactivated: true,
		ProductIDs: []uuid.UUID{tosti}, Reason: "Se acabaron las tostadas"}); err != nil {
		t.Fatal(err)
	}

	return elMachinPage{db: db, slug: slug, color: color, tosti: tosti}
}

// elMachinPage es lo que deja elMachinStorefront.
type elMachinPage struct {
	db    *storetest.DB
	slug  string    // La dirección pública.
	color string    // El color de la marca.
	tosti uuid.UUID // El producto agotado.
}
