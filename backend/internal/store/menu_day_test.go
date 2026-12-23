package store_test

import (
	"errors" // errors.Is con ErrBranchNotFound.
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype" // Fechas que pueden ser nulas.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// day arma una fecha (día de operación) a la medianoche en UTC.
func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// block guarda un bloqueo de algo agotado en la sucursal de tn (to nulo = hasta que se reactive).
func block(t *testing.T, db *storetest.DB, tn tenant, product, option *uuid.UUID, from time.Time, to *time.Time) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := db.Store.InCompany(t.Context(), tn.company.ID, func(q *sqlcgen.Queries) error {
		toDate := pgtype.Date{}
		if to != nil {
			toDate = pgtype.Date{Time: *to, Valid: true}
		}
		var err error
		id, err = q.BlockAvailability(t.Context(), sqlcgen.BlockAvailabilityParams{CompanyID: tn.company.ID, BranchID: tn.branch.ID,
			ProductID: product, OptionID: option, FromDate: pgtype.Date{Time: from, Valid: true}, ToDate: toDate})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// TestLoadMenuOnAppliesOnlyTheBlocksOfThatDay comprueba que LoadMenuOn trae lo agotado del día de entrega pedido: un
// bloqueo de un solo día solo cuenta ese día; uno «hasta que se reactive» cuenta desde su día en adelante; uno ya
// quitado (archivado) no cuenta; y lo agotado de otra empresa no se ve. Con el menú del día, Quote rechaza el pulpo
// agotado con PRODUCT_UNAVAILABLE y SoldOut lo refleja.
func TestLoadMenuOnAppliesOnlyTheBlocksOfThatDay(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Mariscos B", "BBB")
	ma := saveSmallMenu(t, db, a)
	mb := saveSmallMenu(t, db, b)

	tue, wed, thu := day(2026, 12, 22), day(2026, 12, 23), day(2026, 12, 24)
	block(t, db, a, nil, ptr(ma.pulpo), tue, &tue)          // Solo el martes.
	block(t, db, a, ptr(ma.michelada), nil, wed, nil)       // Desde el miércoles, hasta que se reactive.
	gone := block(t, db, a, nil, ptr(ma.pescado), tue, nil) // Se quita enseguida.
	block(t, db, b, nil, ptr(mb.picante), tue, nil)         // De la otra empresa.
	if _, err := db.Admin.Exec(ctx, "UPDATE availability_blocks SET archived_at = now() WHERE id = $1", gone); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name             string
		on               time.Time
		pulpo, michelada bool
	}{
		{"martes: el pulpo agotado", tue, true, false},
		{"miércoles: la michelada agotada, el pulpo ya no", wed, false, true},
		{"jueves: la michelada sigue agotada", thu, false, true},
	}
	for _, tc := range cases {
		menu, err := db.Store.LoadMenuOn(ctx, a.company.ID, a.branch.ID, tc.on)
		if err != nil {
			t.Fatal(err)
		}
		adj := menu.Branches[a.branch.ID]
		if adj.SoldOutOptions[ma.pulpo] != tc.pulpo || adj.SoldOutProducts[ma.michelada] != tc.michelada ||
			adj.SoldOutOptions[ma.pescado] || len(adj.SoldOutOptions)+len(adj.SoldOutProducts) > 2 {
			t.Errorf("%s: agotado = %+v / %+v", tc.name, adj.SoldOutProducts, adj.SoldOutOptions)
		}
		if menu.SoldOut(a.branch.ID, ma.michelada) != tc.michelada {
			t.Errorf("%s: SoldOut(michelada) = %v", tc.name, !tc.michelada)
		}
	}

	menu, err := db.Store.LoadMenuOn(ctx, a.company.ID, a.branch.ID, tue)
	if err != nil {
		t.Fatal(err)
	}
	_, err = menu.Quote(catalog.QuoteRequest{ProductID: ma.ceviche, BranchID: a.branch.ID, VariantID: ma.liter, Quantity: 1,
		Selections: map[uuid.UUID][]uuid.UUID{ma.seafood: {ma.pulpo}}})
	if codeOf(err) != catalog.ErrProductUnavailable {
		t.Errorf("pulpo agotado el martes: err = %v, se esperaba PRODUCT_UNAVAILABLE", err)
	}
	if menu.Version != 0 || len(menu.Categories) != 1 || menu.Categories[0].Name != "Ceviches" {
		t.Errorf("versión = %d, secciones = %+v; se esperaba versión 0 y la sección Ceviches", menu.Version, menu.Categories)
	}
}

// TestFindOpenBranchWithoutCompany comprueba que FindOpenBranch encuentra una sucursal abierta sin saber su empresa
// (la usan las rutas públicas), con su moneda y su reloj, y que una sucursal que no existe o está cerrada da
// ErrBranchNotFound.
func TestFindOpenBranchWithoutCompany(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")

	b, err := db.Store.FindOpenBranch(ctx, a.branch.ID)
	if err != nil || b.CompanyID != a.company.ID || b.Currency != "MXN" || b.Timezone == "" {
		t.Fatalf("sucursal abierta: %+v, %v", b, err)
	}
	if _, err := db.Store.FindOpenBranch(ctx, uuid.NewV7()); !errors.Is(err, catalog.ErrBranchNotFound) {
		t.Errorf("sucursal que no existe: err = %v", err)
	}
	if _, err := db.Admin.Exec(ctx, "UPDATE branches SET archived_at = now() WHERE id = $1", a.branch.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Store.FindOpenBranch(ctx, a.branch.ID); !errors.Is(err, catalog.ErrBranchNotFound) {
		t.Errorf("sucursal cerrada: err = %v", err)
	}
}

// TestTaxProfilesAreSeparatedByCompany comprueba que ListTaxProfiles solo trae los perfiles de la empresa pedida.
func TestTaxProfilesAreSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Mariscos B", "BBB")
	saveSmallMenu(t, db, a)
	got, err := db.Store.ListTaxProfiles(t.Context(), b.company.ID)
	if err != nil || len(got) != 0 {
		t.Fatalf("la empresa B ve %d perfiles (%v); se esperaba ninguno", len(got), err)
	}
	got, err = db.Store.ListTaxProfiles(t.Context(), a.company.ID)
	if err != nil || len(got) != 1 || got[0].Name != "IVA 16 %" || got[0].ObjectCode != "02" || !got[0].IncludedInPrice {
		t.Fatalf("perfiles de A: %+v, %v", got, err)
	}
}
