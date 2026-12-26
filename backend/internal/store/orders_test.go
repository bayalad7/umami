package store_test

import (
	"errors"        // errors.Is.
	"path/filepath" // La ruta del catálogo.
	"testing"       // Pruebas de Go.
	"time"          // Días y horas.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// TestOrdersAreSeparatedByCompany comprueba la separación por empresa (ADR-0011) en las consultas de la orden: la empresa
// B no encuentra la orden de A con su llave, no puede crear una en la sucursal de A y no puede usar un producto de A en su
// propia sucursal. Ninguno de los intentos deja algo guardado, ni gasta un folio.
func TestOrdersAreSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	f, err := catalogfile.Read(filepath.Join("..", "..", "..", "contracts", "examples", "pricing", "taqueria", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	load := func(name string) store.ImportReport {
		t.Helper()
		r, err := db.Store.ImportCatalog(ctx, f, store.ImportOptions{CompanyName: name, Timezone: "America/Mexico_City", BusinessDayStartsAt: 5 * time.Hour,
			Branches: []store.ImportBranch{{Key: "centro", Name: "Centro", FolioPrefix: "CEN"}, {Key: "norte", Name: "Norte", FolioPrefix: "NOR"}}})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	a, b := load("Taquería A"), load("Taquería B")

	// order es un refresco para recoger en el centro de r, cotizado con su menú.
	order := func(r store.ImportReport, key string) ordering.NewOrder {
		t.Helper()
		day := time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)
		menu, err := db.Store.LoadMenuOn(ctx, r.CompanyID, r.Branches["centro"], day)
		if err != nil {
			t.Fatal(err)
		}
		line, err := menu.QuoteLine(catalog.QuoteRequest{ProductID: r.Keys.ID(catalogfile.ProductKey("refresco")), BranchID: r.Branches["centro"], Quantity: 1})
		if err != nil {
			t.Fatal(err)
		}
		return ordering.NewOrder{PlaceRequest: ordering.PlaceRequest{Key: key, Hash: "huella-" + key, TrackingHash: auth.HashToken(key), Mode: ordering.Pickup, CustomerName: "Cliente de prueba",
			Phone: ordering.Phone{Text: "3120000000", Key: "3120000000"}, Payment: ordering.Payment{Method: ordering.Cash, Timing: ordering.OnReceipt},
			Items: []ordering.PlaceItem{{}}}, CompanyID: r.CompanyID, BranchID: r.Branches["centro"], Currency: "MXN", BusinessDate: day, DeliveryDate: day,
			Lines: []catalog.Line{line}, ItemsTotalCents: line.LineTotalCents, DeliveryFeeCents: new(int64), CreatedAt: day.Add(20 * time.Hour)}
	}
	const key = "0193a1b2-llave-de-a"
	saved, err := db.Store.CreateOnlineOrder(ctx, order(a, key))
	if err != nil || saved.Folio != "CEN-20261224-001" || saved.TotalCents != 3500 || len(saved.Items) != 1 {
		t.Fatalf("la orden de A = %+v, %v", saved, err)
	}
	if _, err := db.Store.CreateOnlineOrder(ctx, order(a, key)); !errors.Is(err, ordering.ErrKeyTaken) {
		t.Errorf("la misma llave otra vez: err = %v", err)
	}

	for _, branch := range []uuid.UUID{a.Branches["centro"], b.Branches["centro"]} {
		if _, _, err := db.Store.OrderByKey(ctx, b.CompanyID, branch, key); !errors.Is(err, ordering.ErrNoOrder) {
			t.Errorf("B busca la llave de A: err = %v", err)
		}
	}
	inBranchOfA := order(b, "0193a1b2-llave-de-b1")
	inBranchOfA.BranchID = a.Branches["centro"]
	if _, err := db.Store.CreateOnlineOrder(ctx, inBranchOfA); err == nil {
		t.Error("B creó una orden en la sucursal de A")
	}
	withProductOfA := order(b, "0193a1b2-llave-de-b2")
	withProductOfA.Lines = order(a, key).Lines
	if _, err := db.Store.CreateOnlineOrder(ctx, withProductOfA); err == nil {
		t.Error("B vendió un producto de A")
	}
	var orders, items, last int
	if err := db.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM orders), (SELECT count(*) FROM order_items),
		(SELECT sum(last_value) FROM folio_counters)`).Scan(&orders, &items, &last); err != nil {
		t.Fatal(err)
	}
	if orders != 1 || items != 1 || last != 1 {
		t.Errorf("quedaron %d órdenes, %d artículos y %d folios usados; se esperaba uno de cada", orders, items, last)
	}
}
