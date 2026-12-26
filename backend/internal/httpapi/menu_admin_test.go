package httpapi

import (
	"encoding/json" // Armar los documentos del editor.
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// editorEnv es la taquería de ejemplo cargada en PostgreSQL real con dos personas: la dueña (administradora en sus
// dos sucursales) y un gerente (administrador en el centro, cajero en el norte), y el router con todo lo del editor.
type editorEnv struct {
	*authEnv
	db     *storetest.DB // Para mirar lo que quedó en las tablas.
	report store.ImportReport
	owner  *http.Cookie
	keyN   int
}

func newEditorEnv(t *testing.T) *editorEnv {
	t.Helper()
	db := storetest.New(t)
	ctx := t.Context()
	f, err := catalogfile.Read(filepath.Join("..", "..", "..", "contracts", "examples", "pricing", "taqueria", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	report, err := db.Store.ImportCatalog(ctx, f, store.ImportOptions{CompanyName: "Taquería (ficticia)", Timezone: "America/Mexico_City",
		BusinessDayStartsAt: 5 * time.Hour, Branches: []store.ImportBranch{{Key: "centro", Name: "Centro", FolioPrefix: "CEN"}, {Key: "norte", Name: "Norte", FolioPrefix: "NOR"}}})
	if err != nil {
		t.Fatal(err)
	}
	people := []struct {
		email string
		roles map[string]string
	}{
		{"duena@taqueria.example", map[string]string{"centro": "ADM", "norte": "ADM"}},
		{"gerente@taqueria.example", map[string]string{"centro": "ADM", "norte": "CAJ"}},
	}
	err = db.Store.InCompany(ctx, report.CompanyID, func(q *sqlcgen.Queries) error {
		for _, p := range people {
			id := uuid.NewV7()
			if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: id, Name: p.email, Email: pgtype.Text{String: p.email, Valid: true}}); err != nil {
				return err
			}
			for key, role := range p.roles {
				m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: report.CompanyID, BranchID: report.Branches[key], UserID: id})
				if err != nil {
					return err
				}
				if err := q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: report.CompanyID, BranchID: report.Branches[key], MembershipID: m.ID, Role: role}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	clock := authtest.NewClock(time.Now().UTC().Truncate(time.Second))
	svc, err := auth.NewService(ctx, db.Store, db.Store, auth.NewHasher(authtest.CheapParams, 4), auth.DefaultPolicy, clock.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range people {
		if err := svc.ResetPassword(ctx, p.email, testPassword); err != nil {
			t.Fatal(err)
		}
	}
	devices := auth.NewDeviceService(svc, db.Store)
	e := &editorEnv{db: db, report: report, authEnv: &authEnv{clock: clock, router: NewRouter(Deps{Version: "test", Logger: discardLogger(),
		DB: db.App, Auth: svc, Access: db.Store, Menu: db.Store, MenuEditor: db.Store, BranchMenu: db.Store, Storefront: db.Store, Ordering: db.Store, Delivery: db.Store, Orders: ordering.NewService(db.Store), StaffOrders: db.Store, Devices: devices, Approvals: auth.NewApprovalService(devices, db.Store), Tracking: db.Store, Idempotency: db.Store,
		Limiter: auth.NewIPLimiter(1000, time.Minute, clock.Now), Now: clock.Now})}}
	e.owner = e.login(t, "duena@taqueria.example")
	return e
}

// toWednesdayNoon adelanta el reloj al siguiente miércoles a las 12:00 de la sucursal (18:00 UTC en la Ciudad de México)
// y vuelve a entrar como la dueña, porque su sesión ya venció. Así las pruebas de horarios no dependen del día en que
// corren.
func (e *editorEnv) toWednesdayNoon(t *testing.T) {
	t.Helper()
	e.clock.Advance(e.clock.Now().Truncate(time.Hour).Add(time.Hour).Sub(e.clock.Now()))
	for e.clock.Now().Weekday() != time.Wednesday || e.clock.Now().Hour() != 18 {
		e.clock.Advance(time.Hour)
	}
	e.owner = e.login(t, "duena@taqueria.example")
}

// write manda una escritura de la dueña con una Idempotency-Key nueva (o la que se pase) y devuelve la respuesta.
func (e *editorEnv) write(method, path, body string, extra ...string) *httptest.ResponseRecorder {
	e.keyN++
	headers := append(withCookie(e.owner), "Idempotency-Key", "0193a1b2-test-key-"+strconv.Itoa(e.keyN))
	return e.call(method, path, body, append(headers, extra...)...)
}

// productInputOf convierte la respuesta de GET de un producto en el documento que manda el editor (sin id, archivado
// ni último guardado), cambiado por edit.
func productInputOf(t *testing.T, body []byte, edit func(p *catalog.ProductDoc)) string {
	t.Helper()
	var doc catalog.ProductDoc
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(&doc)
	}
	in := productInput{CategoryID: doc.CategoryID, Name: doc.Name, Description: doc.Description, StationKind: doc.StationKind,
		TaxProfileID: doc.TaxProfileID, ImageURL: doc.ImageURL, Active: doc.Active, Sort: doc.Sort, Variants: doc.Variants,
		OptionGroups: doc.OptionGroups, PriceRules: doc.PriceRules}
	out, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// TestMenuEditorOverHTTP recorre el editor del menú por HTTP contra PostgreSQL real (CU-022) y guarda cada respuesta
// para el contrato: leer el menú; el gerente (administrador en una sola sucursal) recibe 403; las secciones (crear,
// repetir con la misma llave, renombrar, ordenar, archivar y regresar; una con productos no se archiva); un producto
// (leer con ETag, revisar sin guardar, guardar sin If-Match, con uno viejo, con errores y bien), crear otro, archivarlo
// y regresarlo; y el historial con restaurar.
func TestMenuEditorOverHTTP(t *testing.T) {
	e := newEditorEnv(t)
	owner := withCookie(e.owner)
	k := e.report.Keys

	rec := e.call(http.MethodGet, "/v1/menu", "", owner...)
	menu := decode[adminMenuJSON](t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || len(menu.Products) != 5 || menu.MenuVersion == nil || *menu.MenuVersion != 2 {
		t.Fatalf("menú: %d, %d productos, versión %v", rec.Code, len(menu.Products), menu.MenuVersion)
	}
	checkContractNormalized(t, "get-menu-200", http.MethodGet, "/v1/menu", rec)
	manager := e.login(t, "gerente@taqueria.example")
	rec = e.call(http.MethodGet, "/v1/menu", "", withCookie(manager)...)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("gerente: %d", rec.Code)
	}
	checkContractNormalized(t, "get-menu-403", http.MethodGet, "/v1/menu", rec)

	// Secciones.
	rec = e.call(http.MethodPost, "/v1/menu/categories", `{"name":"Postres"}`, owner...)
	if rec.Code != http.StatusBadRequest || problemOf(t, rec).Code != CodeIdempotencyKeyRequired {
		t.Fatalf("sin llave: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-categories-400", http.MethodPost, "/v1/menu/categories", rec)
	key := append(append([]string{}, owner...), "Idempotency-Key", "0193a1b2-postres-0001")
	created := e.call(http.MethodPost, "/v1/menu/categories", `{"name":"Postres"}`, key...)
	again := e.call(http.MethodPost, "/v1/menu/categories", `{"name":"Postres"}`, key...)
	if created.Code != http.StatusCreated || again.Body.String() != created.Body.String() || again.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("crear la sección y repetir: %d %s / %s", created.Code, created.Body, again.Body)
	}
	checkContractNormalized(t, "post-menu-categories-201", http.MethodPost, "/v1/menu/categories", created)
	postres := decode[categorySavedJSON](t, created.Body.Bytes()).Category.ID
	// Un nombre de solo espacios no sirve; los espacios de las orillas se quitan al guardar (P-083).
	rec = e.write(http.MethodPatch, "/v1/menu/categories/"+postres.String(), `{"name":"  \t "}`)
	if rec.Code != http.StatusBadRequest || problemOf(t, rec).Errors[0].Pointer != "/name" {
		t.Fatalf("renombrar con solo espacios: %d %s", rec.Code, rec.Body)
	}
	rec = e.write(http.MethodPatch, "/v1/menu/categories/"+postres.String(), `{"name":"  Postres de la casa "}`)
	if rec.Code != http.StatusOK || decode[categorySavedJSON](t, rec.Body.Bytes()).Category.Name != "Postres de la casa" {
		t.Fatalf("renombrar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "patch-menu-category-200", http.MethodPatch, "/v1/menu/categories/{category_id}", rec)
	ids := []string{}
	for _, c := range menu.Categories {
		ids = append(ids, `"`+c.ID.String()+`"`)
	}
	ids = append([]string{`"` + postres.String() + `"`}, ids...)
	rec = e.write(http.MethodPut, "/v1/menu/categories/order", `{"category_ids":[`+strings.Join(ids, ",")+`]}`)
	if rec.Code != http.StatusOK || decode[categoryListJSON](t, rec.Body.Bytes()).Data[0].ID != postres {
		t.Fatalf("ordenar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-menu-categories-order-200", http.MethodPut, "/v1/menu/categories/order", rec)
	rec = e.write(http.MethodPost, "/v1/menu/categories/"+menu.Categories[0].ID.String()+"/archive", "")
	if rec.Code != http.StatusConflict || problemOf(t, rec).Code != CodeCategoryNotEmpty {
		t.Fatalf("archivar una sección con productos: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-category-archive-409", http.MethodPost, "/v1/menu/categories/{category_id}/archive", rec)
	rec = e.write(http.MethodPost, "/v1/menu/categories/"+postres.String()+"/archive", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("archivar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-category-archive-200", http.MethodPost, "/v1/menu/categories/{category_id}/archive", rec)
	rec = e.write(http.MethodPost, "/v1/menu/categories/"+postres.String()+"/unarchive", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("regresar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-category-unarchive-200", http.MethodPost, "/v1/menu/categories/{category_id}/unarchive", rec)

	// Un producto: el taco.
	taco := k.ID(catalogfile.ProductKey("taco"))
	tacoPath := "/v1/menu/products/" + taco.String()
	got := e.call(http.MethodGet, tacoPath, "", owner...)
	etag := got.Header().Get("ETag")
	if got.Code != http.StatusOK || etag == "" {
		t.Fatalf("leer el taco: %d %s", got.Code, got.Body)
	}
	checkContractNormalized(t, "get-menu-product-200", http.MethodGet, "/v1/menu/products/{product_id}", got)
	pastor := k.ID(catalogfile.RuleKey("taco/unit/protein=pastor"))
	ambiguous := productInputOf(t, got.Body.Bytes(), func(p *catalog.ProductDoc) {
		dup := p.PriceRules[0]
		dup.ID = uuid.NewV7()
		p.PriceRules = append(p.PriceRules, dup)
	})
	rec = e.call(http.MethodPost, "/v1/menu/products/validate", ambiguous, owner...)
	if v := decode[menuValidationJSON](t, rec.Body.Bytes()); rec.Code != http.StatusOK || v.Valid || v.Problems[0].Code != "AMBIGUOUS_RULES" {
		t.Fatalf("revisar: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-products-validate-200", http.MethodPost, "/v1/menu/products/validate", rec)
	// Un producto con 500 reglas pasa de los 64 KiB del resto de la API: las rutas del producto completo aceptan hasta
	// 1 MiB (LargeBody). Las reglas se traslapan (misma forma), así que revisarlo dice que no es válido, pero sí lo lee.
	big := productInputOf(t, got.Body.Bytes(), func(p *catalog.ProductDoc) {
		for len(p.PriceRules) < 500 {
			r := p.PriceRules[0]
			r.ID = uuid.NewV7()
			p.PriceRules = append(p.PriceRules, r)
		}
	})
	if len(big) <= maxBodyBytes {
		t.Fatalf("el documento grande mide %d bytes; tiene que pasar de %d", len(big), maxBodyBytes)
	}
	if rec := e.call(http.MethodPost, "/v1/menu/products/validate", big, owner...); rec.Code != http.StatusOK {
		t.Errorf("producto de %d bytes: %d %s", len(big), rec.Code, rec.Body.String()[:min(200, rec.Body.Len())])
	}

	cheaper := productInputOf(t, got.Body.Bytes(), func(p *catalog.ProductDoc) {
		for i := range p.PriceRules {
			if p.PriceRules[i].ID == pastor {
				p.PriceRules[i].PriceCents = 2400
			}
		}
	})
	rec = e.write(http.MethodPut, tacoPath, cheaper)
	if rec.Code != http.StatusPreconditionRequired {
		t.Fatalf("sin If-Match: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-menu-product-428", http.MethodPut, "/v1/menu/products/{product_id}", rec)
	rec = e.write(http.MethodPut, tacoPath, ambiguous, "If-Match", etag)
	if rec.Code != http.StatusUnprocessableEntity || problemOf(t, rec).Code != CodeMenuInvalid {
		t.Fatalf("con errores: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-menu-product-422", http.MethodPut, "/v1/menu/products/{product_id}", rec)
	rec = e.write(http.MethodPut, tacoPath, cheaper, "If-Match", etag)
	saved := decode[productSavedJSON](t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || rec.Header().Get("ETag") == etag {
		t.Fatalf("guardar: %d %s", rec.Code, rec.Body)
	}
	for _, r := range saved.Product.PriceRules {
		if r.ID == pastor && r.PriceCents != 2400 {
			t.Errorf("el pastor no conservó su regla con el precio nuevo: %+v", r)
		}
	}
	checkContractNormalized(t, "put-menu-product-200", http.MethodPut, "/v1/menu/products/{product_id}", rec)
	rec = e.write(http.MethodPut, tacoPath, cheaper, "If-Match", etag)
	if rec.Code != http.StatusPreconditionFailed || problemOf(t, rec).Code != CodeEditConflict {
		t.Fatalf("If-Match viejo: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-menu-product-412", http.MethodPut, "/v1/menu/products/{product_id}", rec)

	// Un producto nuevo: un café de olla, que se archiva y regresa.
	lata, rule := uuid.NewV7(), uuid.NewV7()
	coffee := `{"category_id":"` + menu.Categories[0].ID.String() + `","name":"Café de olla","description":null,"station_kind":"bar",` +
		`"tax_profile_id":"` + menu.Products[0].TaxProfileID.String() + `","image_url":null,"active":true,"sort":9,` +
		`"variants":[{"id":"` + lata.String() + `","name":"Taza","unit":"unit"}],"option_groups":[],` +
		`"price_rules":[{"id":"` + rule.String() + `","variant_id":"` + lata.String() + `","price_cents":3500,"conditions":[]}]}`
	rec = e.write(http.MethodPost, "/v1/menu/products", coffee)
	if rec.Code != http.StatusCreated {
		t.Fatalf("crear el café: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-products-201", http.MethodPost, "/v1/menu/products", rec)
	coffeeID := decode[productSavedJSON](t, rec.Body.Bytes()).Product.ID
	rec = e.write(http.MethodPost, "/v1/menu/products/"+coffeeID.String()+"/archive", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("archivar el café: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-product-archive-200", http.MethodPost, "/v1/menu/products/{product_id}/archive", rec)
	rec = e.write(http.MethodPost, "/v1/menu/products/"+coffeeID.String()+"/unarchive", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("regresar el café: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-product-unarchive-200", http.MethodPost, "/v1/menu/products/{product_id}/unarchive", rec)

	// Historial y restaurar.
	rec = e.call(http.MethodGet, "/v1/menu/versions?limit=3", "", owner...)
	list := decode[listJSON[catalog.VersionSummary]](t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || len(list.Data) != 3 || !list.Page.HasMore || list.Data[0].Restorable {
		t.Fatalf("historial: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-menu-versions-200", http.MethodGet, "/v1/menu/versions", rec)
	rec = e.call(http.MethodGet, "/v1/menu/versions/2", "", owner...)
	if v := decode[menuVersionJSON](t, rec.Body.Bytes()); rec.Code != http.StatusOK || v.Data == nil || len(v.Data.Products) != 5 {
		t.Fatalf("versión 2: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-menu-version-200", http.MethodGet, "/v1/menu/versions/{version}", rec)
	rec = e.write(http.MethodPost, "/v1/menu/versions/1/restore", "")
	if rec.Code != http.StatusUnprocessableEntity || problemOf(t, rec).Code != CodeMenuVersionNotRestorable {
		t.Fatalf("restaurar la semilla: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-version-restore-422", http.MethodPost, "/v1/menu/versions/{version}/restore", rec)
	rec = e.write(http.MethodPost, "/v1/menu/versions/2/restore", "")
	if restored := decode[menuRestoredJSON](t, rec.Body.Bytes()); rec.Code != http.StatusOK || restored.RestoredFrom != 2 {
		t.Fatalf("restaurar la 2: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-menu-version-restore-200", http.MethodPost, "/v1/menu/versions/{version}/restore", rec)
	after := decode[adminMenuJSON](t, e.call(http.MethodGet, "/v1/menu", "", owner...).Body.Bytes())
	for _, p := range after.Products {
		if p.ID == coffeeID {
			t.Error("después de restaurar la versión 2 sigue el café, que se creó después")
		}
		for _, r := range p.PriceRules {
			if r.ID == pastor && r.PriceCents != 2500 {
				t.Errorf("después de restaurar, el pastor cuesta %d; se esperaba 2500", r.PriceCents)
			}
		}
	}
}

// TestBranchMenuOverHTTP recorre por HTTP, contra PostgreSQL real, lo de una sucursal y guarda cada respuesta para el
// contrato: sus ajustes (dejar de vender un producto, ponerle y quitarle un precio propio a una regla), sus estaciones
// (listar, crear, cambiar, no archivar la que se usa y archivar la que sobra) y lo agotado (CU-011: agotar, listar,
// volver a ofrecer). El gerente, cajero en el norte, puede agotar ahí (MarkUnavailable) pero no ver los ajustes
// (ManageMenu).
func TestBranchMenuOverHTTP(t *testing.T) {
	e := newEditorEnv(t)
	owner := withCookie(e.owner)
	k := e.report.Keys
	norte := e.report.Branches["norte"]
	base := "/v1/branches/" + norte.String()

	rec := e.call(http.MethodGet, base+"/menu/settings", "", owner...)
	settings := decode[branchMenuSettingsJSON](t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || len(settings.Products) != 1 || len(settings.PriceOverrides) != 1 {
		t.Fatalf("ajustes del norte: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-branch-menu-settings-200", http.MethodGet, "/v1/branches/{branch_id}/menu/settings", rec)
	manager := e.login(t, "gerente@taqueria.example")
	rec = e.call(http.MethodGet, base+"/menu/settings", "", withCookie(manager)...)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("el gerente (cajero en el norte) ve los ajustes: %d", rec.Code)
	}
	checkContractNormalized(t, "get-branch-menu-settings-403", http.MethodGet, "/v1/branches/{branch_id}/menu/settings", rec)

	agua := k.ID(catalogfile.ProductKey("agua_fresca"))
	rec = e.write(http.MethodPut, base+"/menu/products/"+agua.String(), `{"enabled":false,"station_id":null,"sort":null}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("dejar de vender el agua: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-branch-menu-product-200", http.MethodPut, "/v1/branches/{branch_id}/menu/products/{product_id}", rec)
	bistec := k.ID(catalogfile.RuleKey("taco/unit/protein=bistec"))
	rec = e.write(http.MethodPut, base+"/menu/price-overrides/"+bistec.String(), `{"price_cents":3700}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("precio propio: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "put-branch-price-override-200", http.MethodPut, "/v1/branches/{branch_id}/menu/price-overrides/{rule_id}", rec)
	rec = e.write(http.MethodDelete, base+"/menu/price-overrides/"+bistec.String(), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("quitar el precio propio: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "delete-branch-price-override-200", http.MethodDelete, "/v1/branches/{branch_id}/menu/price-overrides/{rule_id}", rec)
	rec = e.write(http.MethodDelete, base+"/menu/price-overrides/"+bistec.String(), "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("quitar otra vez: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "delete-branch-price-override-404", http.MethodDelete, "/v1/branches/{branch_id}/menu/price-overrides/{rule_id}", rec)

	// Estaciones: la importación creó tres (fría, caliente y barra).
	rec = e.call(http.MethodGet, base+"/stations", "", owner...)
	stations := decode[listJSON[catalog.Station]](t, rec.Body.Bytes())
	if rec.Code != http.StatusOK || len(stations.Data) != 3 {
		t.Fatalf("estaciones: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-branch-stations-200", http.MethodGet, "/v1/branches/{branch_id}/stations", rec)
	rec = e.write(http.MethodPost, base+"/stations", `{"name":" Comal ","kind":"hot"}`)
	comal := decode[catalog.Station](t, rec.Body.Bytes())
	if rec.Code != http.StatusCreated || comal.LateAfterMinutes != 20 || comal.Name != "Comal" {
		t.Fatalf("crear el comal: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-branch-stations-201", http.MethodPost, "/v1/branches/{branch_id}/stations", rec)
	rec = e.write(http.MethodPatch, base+"/stations/"+comal.ID.String(), `{"late_after_minutes":25}`)
	if rec.Code != http.StatusOK || decode[catalog.Station](t, rec.Body.Bytes()).LateAfterMinutes != 25 {
		t.Fatalf("cambiar el comal: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "patch-branch-station-200", http.MethodPatch, "/v1/branches/{branch_id}/stations/{station_id}", rec)
	// La barra es la única de su tipo y el refresco (de barra) sigue a la venta en el norte: no se archiva.
	var bar catalog.Station
	for _, s := range stations.Data {
		if s.Kind == "bar" {
			bar = s
		}
	}
	rec = e.write(http.MethodPost, base+"/stations/"+bar.ID.String()+"/archive", "")
	if rec.Code != http.StatusConflict || problemOf(t, rec).Code != CodeStationInUse {
		t.Fatalf("archivar la única barra: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-branch-station-archive-409", http.MethodPost, "/v1/branches/{branch_id}/stations/{station_id}/archive", rec)
	rec = e.write(http.MethodPost, base+"/stations/"+comal.ID.String()+"/archive", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("archivar el comal: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-branch-station-archive-200", http.MethodPost, "/v1/branches/{branch_id}/stations/{station_id}/archive", rec)

	// Agotados: el gerente (cajero en el norte) agota el suadero por hoy.
	suadero := k.ID(catalogfile.OptionKey("taco", "protein", "suadero"))
	headers := append(withCookie(manager), "Idempotency-Key", "0193a1b2-suadero-0001")
	rec = e.call(http.MethodPost, base+"/availability-blocks", `{"until":"end_of_day","option_ids":["`+suadero.String()+`"],"reason":"Se acabó el suadero"}`, headers...)
	created := decode[listOnlyJSON[catalog.AvailabilityBlock]](t, rec.Body.Bytes())
	if rec.Code != http.StatusCreated || len(created.Data) != 1 || created.Data[0].ToDate == nil {
		t.Fatalf("agotar el suadero: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-branch-availability-blocks-201", http.MethodPost, "/v1/branches/{branch_id}/availability-blocks", rec)
	rec = e.call(http.MethodGet, base+"/availability-blocks", "", withCookie(manager)...)
	if rec.Code != http.StatusOK || len(decode[listJSON[catalog.AvailabilityBlock]](t, rec.Body.Bytes()).Data) != 1 {
		t.Fatalf("lo agotado hoy: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-branch-availability-blocks-200", http.MethodGet, "/v1/branches/{branch_id}/availability-blocks", rec)
	release := base + "/availability-blocks/" + created.Data[0].ID.String() + "/release"
	rec = e.write(http.MethodPost, release, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("volver a ofrecer: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-branch-availability-block-release-200", http.MethodPost, "/v1/branches/{branch_id}/availability-blocks/{block_id}/release", rec)
	rec = e.write(http.MethodPost, release, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("volver a ofrecer dos veces: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-branch-availability-block-release-409", http.MethodPost, "/v1/branches/{branch_id}/availability-blocks/{block_id}/release", rec)
}
