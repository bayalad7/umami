package store_test

import (
	"errors"
	"testing"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// TestBranchSettingsCreateVersions comprueba los ajustes de una sucursal contra PostgreSQL real: dejar de vender un
// producto y ponerle otro precio a una regla crean versión del menú y se ven en el menú de la sucursal; una estación de
// otro tipo no sirve para un producto; el precio de una regla que no existe es NOT_FOUND; y quitar un precio propio que
// no hay, también.
func TestBranchSettingsCreateVersions(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	c, br := a.company.ID, a.branch.ID

	bar, err := db.Store.CreateStation(ctx, c, uuid.Nil(), br, catalog.StationChange{Name: ptrTo("Barra"), Kind: "bar"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Store.SetBranchProduct(ctx, c, uuid.Nil(), br, catalog.BranchProductDoc{ProductID: m.ceviche, Enabled: true, StationID: &bar.ID})
	if fc := fieldConflict(err); fc == nil || fc.Pointer != "/station_id" {
		t.Errorf("el ceviche (frío) en la barra: err = %v", err)
	}
	v1, err := db.Store.SetBranchProduct(ctx, c, uuid.Nil(), br, catalog.BranchProductDoc{ProductID: m.michelada, Enabled: false})
	if err != nil || v1 != 1 {
		t.Fatalf("dejar de vender la michelada: versión %d, %v", v1, err)
	}
	v2, err := db.Store.SetBranchPriceOverride(ctx, c, uuid.Nil(), br, m.fishRule, 25000)
	if err != nil || v2 != 2 {
		t.Fatalf("precio propio: versión %d, %v", v2, err)
	}
	menu, err := db.Store.LoadMenu(ctx, c, br)
	if err != nil {
		t.Fatal(err)
	}
	if adj := menu.Branches[br]; !adj.DisabledProducts[m.michelada] || adj.PriceOverrides[m.fishRule] != 25000 {
		t.Errorf("ajustes en el menú de la sucursal: %+v", adj)
	}
	settings, version, err := db.Store.LoadBranchSettings(ctx, c, br)
	if err != nil || version != 2 || len(settings.Products) != 1 || len(settings.PriceOverrides) != 1 {
		t.Errorf("ajustes: %+v, versión %d, %v", settings, version, err)
	}
	if _, err := db.Store.SetBranchPriceOverride(ctx, c, uuid.Nil(), br, uuid.NewV7(), 100); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("precio de una regla que no existe: err = %v", err)
	}
	if _, err := db.Store.RemoveBranchPriceOverride(ctx, c, uuid.Nil(), br, m.fishRule); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Store.RemoveBranchPriceOverride(ctx, c, uuid.Nil(), br, m.fishRule); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("quitar dos veces: err = %v", err)
	}
}

// ptrTo devuelve un puntero a una copia del valor.
func ptrTo[T any](v T) *T { return &v }

// TestStationsDefaultsAndArchiveRules comprueba las estaciones: una nueva toma sus valores de fábrica (la barra marca
// retrasado a los 10 minutos, al final del orden); el nombre no se repite; cambiar solo lo que viene; y archivar: no si
// un producto la tiene elegida, no si es la única de su tipo con productos a la venta, sí si sobra, y dos veces no.
func TestStationsDefaultsAndArchiveRules(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	c, br := a.company.ID, a.branch.ID

	cold, err := db.Store.CreateStation(ctx, c, uuid.Nil(), br, catalog.StationChange{Name: ptrTo("Barra fría"), Kind: "cold"})
	if err != nil {
		t.Fatal(err)
	}
	bar, err := db.Store.CreateStation(ctx, c, uuid.Nil(), br, catalog.StationChange{Name: ptrTo("Barra de bebidas"), Kind: "bar"})
	if err != nil || bar.LateAfterMinutes != 10 || !bar.LateEnabled || bar.Sort != 1 || cold.LateAfterMinutes != 20 {
		t.Fatalf("valores de fábrica: %+v / %+v, %v", cold, bar, err)
	}
	if _, err := db.Store.CreateStation(ctx, c, uuid.Nil(), br, catalog.StationChange{Name: ptrTo("Barra fría"), Kind: "hot"}); fieldConflict(err) == nil {
		t.Errorf("nombre repetido: err = %v", err)
	}
	renamed, err := db.Store.UpdateStation(ctx, c, br, bar.ID, catalog.StationChange{LateAfterMinutes: ptrTo(15)})
	if err != nil || renamed.Name != "Barra de bebidas" || renamed.LateAfterMinutes != 15 {
		t.Errorf("cambiar solo los minutos: %+v, %v", renamed, err)
	}

	// La única estación fría, con el ceviche a la venta: no se archiva. Elegida por la michelada, la barra tampoco.
	if _, err := db.Store.ArchiveStation(ctx, c, br, cold.ID); !errors.Is(err, catalog.ErrStationInUse) {
		t.Errorf("la única fría: err = %v", err)
	}
	if _, err := db.Store.SetBranchProduct(ctx, c, uuid.Nil(), br, catalog.BranchProductDoc{ProductID: m.michelada, Enabled: true, StationID: &bar.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Store.ArchiveStation(ctx, c, br, bar.ID); !errors.Is(err, catalog.ErrStationInUse) {
		t.Errorf("elegida por un producto: err = %v", err)
	}
	spare, err := db.Store.CreateStation(ctx, c, uuid.Nil(), br, catalog.StationChange{Name: ptrTo("Fría 2"), Kind: "cold"})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := db.Store.ArchiveStation(ctx, c, br, spare.ID); err != nil || got.ArchivedAt == nil {
		t.Errorf("archivar la que sobra: %+v, %v", got, err)
	}
	if _, err := db.Store.ArchiveStation(ctx, c, br, spare.ID); !errors.Is(err, catalog.ErrInvalidState) {
		t.Errorf("archivar dos veces: err = %v", err)
	}
	list, err := db.Store.ListStations(ctx, c, br, false)
	if err != nil || len(list) != 2 {
		t.Errorf("estaciones vigentes = %d (%v), se esperaban 2", len(list), err)
	}

	// Otra empresa no ve ni toca las estaciones ni los ajustes de esta, aunque use sus ids.
	b := newTenant(t, db.Store, "Mariscos B", "BBB")
	if got, err := db.Store.ListStations(ctx, b.company.ID, br, true); err != nil || len(got) != 0 {
		t.Errorf("B ve %d estaciones de A (%v)", len(got), err)
	}
	if _, err := db.Store.UpdateStation(ctx, b.company.ID, br, bar.ID, catalog.StationChange{Name: ptrTo("Robada")}); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("B cambia una estación de A: err = %v", err)
	}
	if _, err := db.Store.ArchiveStation(ctx, b.company.ID, br, cold.ID); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("B archiva una estación de A: err = %v", err)
	}
	if _, err := db.Store.SetBranchProduct(ctx, b.company.ID, uuid.Nil(), br, catalog.BranchProductDoc{ProductID: m.ceviche, Enabled: false}); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("B ajusta un producto de A: err = %v", err)
	}
	if _, err := db.Store.SetBranchPriceOverride(ctx, b.company.ID, uuid.Nil(), br, m.fishRule, 1); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("B pone precio a una regla de A: err = %v", err)
	}
}

// TestAvailabilityBlocksExtendAndRelease comprueba lo agotado (CU-011): agotar el pulpo por hoy deja el bloqueo de ese
// día; volver a agotarlo «hasta que se reactive» no repite el bloqueo, lo extiende; una opción que no existe es un
// error de datos; volver a ofrecerlo lo quita, y otra vez es INVALID_STATE; desde otra empresa, NOT_FOUND.
func TestAvailabilityBlocksExtendAndRelease(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Mariscos B", "BBB")
	m := saveSmallMenu(t, db, a)
	ana := addStaff(t, db.Store, a, "Ana", "ana@a.example", false)
	today := day(2026, 12, 23)
	req := catalog.BlockRequest{CompanyID: a.company.ID, BranchID: a.branch.ID, ActorID: ana.userID, From: today,
		OptionIDs: []uuid.UUID{m.pulpo}, Reason: "Se acabó el pulpo"}

	first, err := db.Store.CreateAvailabilityBlocks(ctx, req)
	if err != nil || len(first) != 1 || first[0].ToDate == nil || *first[0].ToDate != "2026-12-23" || first[0].CreatedBy == nil || first[0].CreatedBy.Name != "Ana" {
		t.Fatalf("agotar por hoy: %+v, %v", first, err)
	}
	req.UntilReactivated = true
	again, err := db.Store.CreateAvailabilityBlocks(ctx, req)
	if err != nil || len(again) != 1 || again[0].ID != first[0].ID || again[0].ToDate != nil {
		t.Fatalf("agotar hasta que se reactive: %+v, %v (se esperaba el mismo bloqueo, extendido)", again, err)
	}
	req.OptionIDs = []uuid.UUID{uuid.NewV7()}
	if _, err := db.Store.CreateAvailabilityBlocks(ctx, req); fieldConflict(err) == nil || fieldConflict(err).Pointer != "/option_ids/0" {
		t.Errorf("opción que no existe: err = %v", err)
	}
	list, err := db.Store.ListAvailabilityBlocks(ctx, a.company.ID, a.branch.ID, day(2026, 12, 30))
	if err != nil || len(list) != 1 {
		t.Fatalf("agotado el 30: %d bloqueos (%v), se esperaba 1", len(list), err)
	}
	if _, err := db.Store.ReleaseAvailabilityBlock(ctx, b.company.ID, b.branch.ID, first[0].ID); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("desde otra empresa: err = %v", err)
	}
	released, err := db.Store.ReleaseAvailabilityBlock(ctx, a.company.ID, a.branch.ID, first[0].ID)
	if err != nil || released.ArchivedAt == nil {
		t.Fatalf("volver a ofrecer: %+v, %v", released, err)
	}
	if _, err := db.Store.ReleaseAvailabilityBlock(ctx, a.company.ID, a.branch.ID, first[0].ID); !errors.Is(err, catalog.ErrInvalidState) {
		t.Errorf("volver a ofrecer dos veces: err = %v", err)
	}
}

// TestProductKindChangeClearsOtherKindStation comprueba que si un producto cambia de tipo de estación (de frío a
// caliente), la sucursal que le había elegido una estación del tipo anterior vuelve a la de siempre: si no, el ajuste
// apuntaría a una estación de otro tipo y la sucursal ya no podría ni dejar de venderlo sin elegir otra estación.
// Una estación del tipo nuevo sí se conserva.
func TestProductKindChangeClearsOtherKindStation(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	c, br := a.company.ID, a.branch.ID

	cold, err := db.Store.CreateStation(ctx, c, uuid.Nil(), br, catalog.StationChange{Name: ptrTo("Fría 2"), Kind: "cold"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Store.SetBranchProduct(ctx, c, uuid.Nil(), br, catalog.BranchProductDoc{ProductID: m.ceviche, Enabled: true, StationID: &cold.ID}); err != nil {
		t.Fatal(err)
	}
	// stationOf lee la estación elegida para el ceviche en la sucursal.
	stationOf := func() *uuid.UUID {
		settings, _, err := db.Store.LoadBranchSettings(ctx, c, br)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range settings.Products {
			if p.ProductID == m.ceviche {
				return p.StationID
			}
		}
		t.Fatal("el ceviche no tiene ajuste en la sucursal")
		return nil
	}
	// save guarda el ceviche con otro tipo de estación.
	save := func(kind string) {
		p, err := db.Store.LoadAdminProduct(ctx, c, m.ceviche)
		if err != nil {
			t.Fatal(err)
		}
		updated := p.UpdatedAt
		p.StationKind = kind
		if _, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: c, ActorID: uuid.Nil(), ProductID: m.ceviche,
			Product: p, IfMatch: &updated}); err != nil {
			t.Fatalf("guardar con estación %s: %v", kind, err)
		}
	}

	save("cold") // El mismo tipo: la estación elegida sigue.
	if got := stationOf(); got == nil || *got != cold.ID {
		t.Errorf("con el mismo tipo, la estación = %v; se esperaba la fría 2", got)
	}
	save("hot")
	if got := stationOf(); got != nil {
		t.Errorf("con otro tipo, la estación = %v; se esperaba la de siempre (nil)", got)
	}
}
