package httpapi

import (
	"encoding/json" // Leer las respuestas.
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype" // El día del bloqueo.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// menuNow es el reloj de las pruebas del menú: miércoles 23 de diciembre de 2026 al mediodía en la Ciudad de México
// (18:00 UTC), así que el día de operación es 2026-12-23.
func menuNow() time.Time { return time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC) }

// menuEnv es una base con la taquería de ejemplo cargada (dos sucursales) y un router con las rutas del menú.
type menuEnv struct {
	db     *storetest.DB
	router http.Handler
	report store.ImportReport
	norte  uuid.UUID
	centro uuid.UUID
}

// newMenuEnv carga la taquería de ejemplo por el mismo camino que la semilla (store.ImportCatalog) y agota el suadero
// del taco en el norte el día de hoy, como lo haría la cocina (CU-011).
func newMenuEnv(t *testing.T) *menuEnv {
	t.Helper()
	db := storetest.New(t)
	f, err := catalogfile.Read(filepath.Join("..", "..", "..", "contracts", "examples", "pricing", "taqueria", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	report, err := db.Store.ImportCatalog(t.Context(), f, store.ImportOptions{CompanyName: "Taquería (ficticia)",
		Timezone: "America/Mexico_City", BusinessDayStartsAt: 5 * time.Hour, Branches: []store.ImportBranch{
			{Key: "centro", Name: "Centro", FolioPrefix: "CEN"}, {Key: "norte", Name: "Norte", FolioPrefix: "NOR"}}})
	if err != nil {
		t.Fatal(err)
	}
	e := &menuEnv{db: db, report: report, norte: report.Branches["norte"], centro: report.Branches["centro"]}
	suadero := report.Keys.ID(catalogfile.OptionKey("taco", "protein", "suadero"))
	today := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	err = db.Store.InCompany(t.Context(), report.CompanyID, func(q *sqlcgen.Queries) error {
		_, err := q.BlockAvailability(t.Context(), sqlcgen.BlockAvailabilityParams{CompanyID: report.CompanyID, BranchID: e.norte,
			OptionID: &suadero, FromDate: pgtype.Date{Time: today, Valid: true}, ToDate: pgtype.Date{Time: today, Valid: true}})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	e.router = NewRouter(Deps{Version: "test", Logger: discardLogger(), Menu: db.Store, Now: menuNow})
	return e
}

// call hace una petición al router con el X-Request-Id fijo de las respuestas guardadas.
func (e *menuEnv) call(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("X-Request-Id", fixedRequestID)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

// TestPublicMenuShowsTheBranchMenuOfTheDay comprueba GET /v1/branches/{branch_id}/menu contra PostgreSQL real: el norte
// no muestra el combo, trae el pastor a su precio ($28.00), el refresco disponible y el suadero agotado hoy; con el mismo
// ETag responde 304; mañana el suadero ya no está agotado; una fecha pasada es 400 y una sucursal que no existe, 404.
func TestPublicMenuShowsTheBranchMenuOfTheDay(t *testing.T) {
	e := newMenuEnv(t)
	path := "/v1/branches/" + e.norte.String() + "/menu"

	rec := e.call(http.MethodGet, path, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("menú: %d %s", rec.Code, rec.Body)
	}
	var menu publicMenuJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &menu); err != nil {
		t.Fatal(err)
	}
	if menu.BusinessDate != "2026-12-23" || menu.Currency != "MXN" || menu.MenuVersion == nil || *menu.MenuVersion != 2 {
		t.Errorf("menú: día %s, moneda %s, versión %v", menu.BusinessDate, menu.Currency, menu.MenuVersion)
	}
	products := map[string]publicProductJSON{}
	for _, c := range menu.Categories {
		for _, p := range c.Products {
			products[p.ID.String()] = p
		}
	}
	id := func(key string) string { return e.report.Keys.ID(catalogfile.ProductKey(key)).String() }
	if _, ok := products[id("combo_taquero")]; ok {
		t.Error("el norte muestra el combo, que no vende")
	}
	taco := products[id("taco")]
	suadero := e.report.Keys.ID(catalogfile.OptionKey("taco", "protein", "suadero"))
	pastorRule := e.report.Keys.ID(catalogfile.RuleKey("taco/unit/protein=pastor"))
	for _, g := range taco.OptionGroups {
		for _, o := range g.Options {
			if o.SoldOut != (o.ID == suadero) {
				t.Errorf("opción %s: agotada = %v", o.Name, o.SoldOut)
			}
		}
	}
	for _, r := range taco.PriceRules {
		if r.ID == pastorRule && r.PriceCents != 2800 {
			t.Errorf("pastor en el norte = %d, se esperaba 2800", r.PriceCents)
		}
	}
	if products[id("refresco")].SoldOut {
		t.Error("el refresco sale agotado y no hay bloqueo para él")
	}
	checkContractNormalized(t, "get-branch-menu-200", http.MethodGet, "/v1/branches/{branch_id}/menu", rec)

	etag := rec.Header().Get("ETag")
	if again := e.call(http.MethodGet, path, "", "If-None-Match", etag); again.Code != http.StatusNotModified || again.Body.Len() != 0 {
		t.Errorf("con el mismo ETag: %d, %d bytes", again.Code, again.Body.Len())
	}
	tomorrow := e.call(http.MethodGet, path+"?date=2026-12-24", "")
	if tomorrow.Code != http.StatusOK || tomorrow.Header().Get("ETag") == etag || strings.Contains(tomorrow.Body.String(), `"sold_out":true`) {
		t.Errorf("mañana: %d, mismo ETag = %v, con agotados = %v", tomorrow.Code, tomorrow.Header().Get("ETag") == etag,
			strings.Contains(tomorrow.Body.String(), `"sold_out":true`))
	}
	past := e.call(http.MethodGet, path+"?date=2026-12-22", "")
	if past.Code != http.StatusBadRequest || problemOf(t, past).Errors[0].Pointer != "date" {
		t.Errorf("fecha pasada: %d %s", past.Code, past.Body)
	}
	checkContractNormalized(t, "get-branch-menu-400", http.MethodGet, "/v1/branches/{branch_id}/menu", past)
	if rec := e.call(http.MethodGet, "/v1/branches/"+uuid.NewV7().String()+"/menu", ""); rec.Code != http.StatusNotFound {
		t.Errorf("sucursal que no existe: %d", rec.Code)
	}
}

// TestPublicMenuShowsAsSoldOutWhatCannotBeBuilt comprueba que, si en el norte se acaban los tres sabores del agua
// fresca (una pregunta obligatoria), el producto no está bloqueado, pero no se puede armar ninguno. El menú público lo
// manda como agotado (`sold_out: true`, Menu.SoldOut) y sin «precio desde», igual que el caso compartido
// north-every-flavor-sold-out, y no como «el precio depende de lo que elijas» (P-096). En el centro sigue a la venta.
func TestPublicMenuShowsAsSoldOutWhatCannotBeBuilt(t *testing.T) {
	e := newMenuEnv(t)
	today := pgtype.Date{Time: time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC), Valid: true}
	err := e.db.Store.InCompany(t.Context(), e.report.CompanyID, func(q *sqlcgen.Queries) error {
		for _, flavor := range []string{"horchata", "jamaica", "tamarindo"} {
			option := e.report.Keys.ID(catalogfile.OptionKey("agua_fresca", "flavor", flavor))
			if _, err := q.BlockAvailability(t.Context(), sqlcgen.BlockAvailabilityParams{CompanyID: e.report.CompanyID,
				BranchID: e.norte, OptionID: &option, FromDate: today, ToDate: today}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	agua := e.report.Keys.ID(catalogfile.ProductKey("agua_fresca"))
	// aguaIn busca el agua fresca en el menú público de una sucursal.
	aguaIn := func(branch uuid.UUID) publicProductJSON {
		t.Helper()
		rec := e.call(http.MethodGet, "/v1/branches/"+branch.String()+"/menu", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("menú: %d %s", rec.Code, rec.Body)
		}
		var menu publicMenuJSON
		if err := json.Unmarshal(rec.Body.Bytes(), &menu); err != nil {
			t.Fatal(err)
		}
		for _, c := range menu.Categories {
			for _, p := range c.Products {
				if p.ID == agua {
					return p
				}
			}
		}
		t.Fatal("el menú no trae el agua fresca")
		return publicProductJSON{}
	}
	if p := aguaIn(e.norte); !p.SoldOut || p.FromPrice != nil {
		t.Errorf("norte sin sabores: agotada = %v, precio desde = %v; se esperaba agotada y sin precio", p.SoldOut, p.FromPrice)
	}
	if p := aguaIn(e.centro); p.SoldOut || p.FromPrice == nil || *p.FromPrice != 3000 {
		t.Errorf("centro: agotada = %v, precio desde = %v; se esperaba a la venta desde 3000", p.SoldOut, p.FromPrice)
	}
}

// TestQuotePricesTheCartWithTheBranchRules comprueba POST /v1/branches/{branch_id}/quotes contra PostgreSQL real: dos
// tacos de pastor con queso en el norte cuestan (28 + 10) × 2 = $76.00 más un agua grande de $45.00; y un carrito con
// el suadero agotado y una opción que no existe responde 422 con los dos problemas, cada uno con su pointer.
func TestQuotePricesTheCartWithTheBranchRules(t *testing.T) {
	e := newMenuEnv(t)
	k := e.report.Keys
	path := "/v1/branches/" + e.norte.String() + "/quotes"
	taco, protein, extras := k.ID(catalogfile.ProductKey("taco")), k.ID(catalogfile.GroupKey("taco", "protein")), k.ID(catalogfile.GroupKey("taco", "extras"))
	pastor, queso := k.ID(catalogfile.OptionKey("taco", "protein", "pastor")), k.ID(catalogfile.OptionKey("taco", "extras", "queso"))
	agua, large := k.ID(catalogfile.ProductKey("agua_fresca")), k.ID(catalogfile.VariantKey("agua_fresca", "large"))
	flavor, jamaica := k.ID(catalogfile.GroupKey("agua_fresca", "flavor")), k.ID(catalogfile.OptionKey("agua_fresca", "flavor", "jamaica"))

	body := `{"items":[` +
		`{"product_id":"` + taco.String() + `","options":{"` + protein.String() + `":["` + pastor.String() + `"],"` + extras.String() + `":["` + queso.String() + `"]},"quantity":2},` +
		`{"product_id":"` + agua.String() + `","variant_id":"` + large.String() + `","options":{"` + flavor.String() + `":["` + jamaica.String() + `"]}}]}`
	rec := e.call(http.MethodPost, path, body)
	var quote quoteJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &quote); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("cotización: %d %s", rec.Code, rec.Body)
	}
	if quote.SubtotalCents != 7600+4500 || len(quote.Items) != 2 || quote.Items[0].UnitPriceCents != 3800 || quote.Items[0].LineTotalCents != 7600 {
		t.Errorf("cotización = %+v", quote)
	}
	checkContractNormalized(t, "post-quotes-200", http.MethodPost, "/v1/branches/{branch_id}/quotes", rec)

	suadero := k.ID(catalogfile.OptionKey("taco", "protein", "suadero"))
	bad := `{"items":[` +
		`{"product_id":"` + taco.String() + `","options":{"` + protein.String() + `":["` + suadero.String() + `"]}},` +
		`{"product_id":"` + taco.String() + `","options":{"` + protein.String() + `":["` + uuid.NewV7().String() + `"]}}]}`
	rec = e.call(http.MethodPost, path, bad)
	p := problemOf(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || p.Code != "PRODUCT_UNAVAILABLE" || len(p.Errors) != 2 ||
		p.Errors[0].Pointer != "/items/0/options/"+protein.String() || p.Errors[1].Code != "UNKNOWN_OPTION" {
		t.Fatalf("carrito con problemas: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-quotes-422", http.MethodPost, "/v1/branches/{branch_id}/quotes", rec)

	// En el centro el suadero no está agotado: el mismo artículo se cotiza ($30.00).
	center := `{"items":[{"product_id":"` + taco.String() + `","options":{"` + protein.String() + `":["` + suadero.String() + `"]}}]}`
	if rec := e.call(http.MethodPost, "/v1/branches/"+e.centro.String()+"/quotes", center); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"subtotal_cents":3000`) {
		t.Errorf("suadero en el centro: %d %s", rec.Code, rec.Body)
	}
}

// TestTaxProfilesListsTheCompanyProfiles comprueba el handler de GET /v1/menu/tax-profiles contra PostgreSQL real: la
// taquería tiene el perfil que creó la semilla, con IVA al 16 % en millonésimas. Los permisos de la ruta (ManageMenu en
// todas las sucursales) los prueba TestRequireCompanyPermissionNeedsItInEveryBranch.
func TestTaxProfilesListsTheCompanyProfiles(t *testing.T) {
	e := newMenuEnv(t)
	h := &handlers{logger: discardLogger(), menu: e.db.Store, now: menuNow}
	req := httptest.NewRequest(http.MethodGet, "/v1/menu/tax-profiles", nil)
	req.Header.Set("X-Request-Id", fixedRequestID)
	company := e.report.CompanyID
	req = req.WithContext(contextWithPrincipal(req, auth.Principal{UserID: uuid.NewV7(), CompanyID: &company}))
	rec := httptest.NewRecorder()
	withRequestID(http.HandlerFunc(h.listTaxProfiles)).ServeHTTP(rec, req)
	var got listOnlyJSON[taxProfileJSON]
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || len(got.Data) != 1 ||
		len(got.Data[0].Lines) != 1 || got.Data[0].Lines[0].RateMicros == nil || *got.Data[0].Lines[0].RateMicros != 160000 {
		t.Fatalf("perfiles: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-menu-tax-profiles-200", http.MethodGet, "/v1/menu/tax-profiles", rec)
}
