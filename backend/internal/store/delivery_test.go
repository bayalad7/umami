package store_test

import (
	"errors"  // errors.Is.
	"reflect" // Comparar configuraciones completas.
	"sync"    // Dos guardados a la vez.
	"testing" // Pruebas de Go.
	"time"    // La hora a la que se apaga la lluvia.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/delivery"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// exampleRates es un tarifario con todo: distancia máxima y tabla de lluvia.
func exampleRates() delivery.Settings {
	return delivery.Settings{StreetFactorPermille: 1400, MaxKm: new(8), RainMinutes: 60,
		Normal: delivery.RateTable{Bands: []delivery.Band{{UpToKm: 3, PriceCents: 2500}, {UpToKm: 6, PriceCents: 4500}}, ExtraKmCents: 1200},
		Rain:   &delivery.RateTable{Bands: []delivery.Band{{UpToKm: 4, PriceCents: 4000}}, ExtraKmCents: 1800}}
}

// TestDeliveryRatesAreSavedAndReplaced comprueba el tarifario contra PostgreSQL real:
//   - una sucursal que nunca se configuró trae los valores de fábrica, los mismos que pone la base;
//   - lo guardado se lee igual, con el punto de partida al sexto decimal, que es la ubicación de la sucursal;
//   - guardar con una versión vieja es un conflicto y no cambia nada, tampoco la ubicación;
//   - guardar otra vez archiva las tablas anteriores con sus renglones.
func TestDeliveryRatesAreSavedAndReplaced(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	company, branch, system := a.company.ID, a.branch.ID, uuid.Nil()
	load := func() delivery.Config {
		t.Helper()
		c, err := db.Store.LoadDelivery(ctx, company, branch)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	factory := delivery.Config{Settings: delivery.DefaultSettings()}
	if got := load(); !reflect.DeepEqual(got, factory) {
		t.Errorf("sin configurar = %+v, se esperaba %+v", got, factory)
	}
	// Una fila con los valores por omisión de la base: tienen que ser los mismos de Go.
	if _, err := db.Admin.Exec(ctx, `INSERT INTO delivery_settings (company_id, branch_id) VALUES ($1, $2)`, company, branch); err != nil {
		t.Fatal(err)
	}
	if got := load(); !reflect.DeepEqual(got, factory) {
		t.Errorf("los valores por omisión de la base = %+v, los de Go %+v", got, factory)
	}

	want, origin := exampleRates(), delivery.Point{Lat: 32.512345, Lng: -117.000001}
	if err := db.Store.SaveDelivery(ctx, company, system, branch, 0, origin, want); err != nil {
		t.Fatal(err)
	}
	saved := load()
	if !reflect.DeepEqual(saved.Settings, want) || saved.Version != 1 || saved.Origin == nil || *saved.Origin != origin {
		t.Errorf("guardado = %+v (origen %+v), se esperaba %+v", saved, saved.Origin, want)
	}

	if err := db.Store.SaveDelivery(ctx, company, system, branch, 0, delivery.Point{Lat: 1, Lng: 1}, delivery.DefaultSettings()); !errors.Is(err, delivery.ErrEditConflict) {
		t.Errorf("guardar con una versión vieja: err = %v", err)
	}
	if again := load(); !reflect.DeepEqual(again, saved) {
		t.Errorf("el conflicto cambió algo: %+v", again)
	}

	// Otro tarifario, sin distancia máxima ni lluvia.
	plain := delivery.Settings{StreetFactorPermille: 1300, RainMinutes: 120, Normal: delivery.RateTable{Bands: []delivery.Band{{UpToKm: 5, PriceCents: 0}}}}
	if err := db.Store.SaveDelivery(ctx, company, system, branch, 1, origin, plain); err != nil {
		t.Fatal(err)
	}
	if got := load(); !reflect.DeepEqual(got.Settings, plain) || got.Version != 2 {
		t.Errorf("reemplazado = %+v", got)
	}
	var tables, archived, bands int
	if err := db.Admin.QueryRow(ctx, `SELECT count(*), count(archived_at), (SELECT count(*) FROM delivery_rate_bands) FROM delivery_rate_tables`).
		Scan(&tables, &archived, &bands); err != nil {
		t.Fatal(err)
	}
	if tables != 3 || archived != 2 || bands != 4 {
		t.Errorf("quedaron %d tablas (%d archivadas) y %d renglones; se esperaban 3, 2 y 4", tables, archived, bands)
	}
}

// TestRainTurnsOnAndOff comprueba la tarifa de lluvia: sin tabla de lluvia no se enciende; encendida dura los minutos de
// la sucursal; encenderla otra vez vuelve a contar; guardar el tarifario no la apaga, salvo que quite su tabla; y apagar
// lo apagado no cambia nada.
func TestRainTurnsOnAndOff(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	company, branch, system := a.company.ID, a.branch.ID, uuid.Nil()
	now := time.Date(2026, time.December, 24, 19, 0, 0, 0, time.UTC)
	origin := delivery.Point{Lat: 32.5, Lng: -117}
	expect := func(name string, want *time.Time) {
		t.Helper()
		c, err := db.Store.LoadDelivery(ctx, company, branch)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(c.RainUntil, want) {
			t.Errorf("%s: encendida hasta %v, se esperaba %v", name, c.RainUntil, want)
		}
	}
	save := func(version int, s delivery.Settings) {
		t.Helper()
		if err := db.Store.SaveDelivery(ctx, company, system, branch, version, origin, s); err != nil {
			t.Fatal(err)
		}
	}
	start := func(at time.Time) error { return db.Store.StartRain(ctx, company, system, branch, at) }

	if err := start(now); !errors.Is(err, delivery.ErrNoRainTable) {
		t.Errorf("encender sin tarifario: err = %v", err)
	}
	dry := exampleRates()
	dry.Rain = nil
	save(0, dry)
	if err := start(now); !errors.Is(err, delivery.ErrNoRainTable) {
		t.Errorf("encender sin tabla de lluvia: err = %v", err)
	}
	expect("sin tabla", nil)

	save(1, exampleRates())
	for _, at := range []time.Time{now, now.Add(20 * time.Minute)} {
		if err := start(at); err != nil {
			t.Fatal(err)
		}
		expect("encendida", new(at.Add(time.Hour)))
	}
	save(2, exampleRates())
	expect("al guardar el tarifario con lluvia", new(now.Add(80*time.Minute)))
	save(3, dry)
	expect("al quitar la tabla de lluvia", nil)

	save(4, exampleRates())
	if err := start(now); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := db.Store.StopRain(ctx, company, system, branch); err != nil {
			t.Fatal(err)
		}
		expect("apagada", nil)
	}
}

// TestTwoAdminsSavingRatesAtOnce comprueba que, si dos personas guardan a la vez lo que las dos leyeron en la misma
// versión, una gana y la otra recibe el conflicto, también la primera vez, cuando la fila no existe.
func TestTwoAdminsSavingRatesAtOnce(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	for version := range 3 {
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i := range errs {
			wg.Go(func() {
				errs[i] = db.Store.SaveDelivery(t.Context(), a.company.ID, uuid.Nil(), a.branch.ID, version, delivery.Point{Lat: 20, Lng: -104}, exampleRates())
			})
		}
		wg.Wait()
		if (errs[0] == nil) == (errs[1] == nil) || !errors.Is(errors.Join(errs...), delivery.ErrEditConflict) {
			t.Fatalf("versión %d: errores = %v; se esperaba un guardado y un conflicto", version, errs)
		}
	}
}

// TestDeliveryIsSeparatedByCompany comprueba la separación por empresa (ADR-0011) en cada consulta nueva: con el id de la
// sucursal de A, la empresa B no lee su tarifario ni su ubicación, no los cambia y no enciende ni apaga su lluvia.
func TestDeliveryIsSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	system, branchA := uuid.Nil(), a.branch.ID
	now := time.Date(2026, time.December, 24, 19, 0, 0, 0, time.UTC)
	origin := delivery.Point{Lat: 32.5, Lng: -117}
	if err := db.Store.SaveDelivery(ctx, a.company.ID, system, branchA, 0, origin, exampleRates()); err != nil {
		t.Fatal(err)
	}
	if err := db.Store.StartRain(ctx, a.company.ID, system, branchA, now); err != nil {
		t.Fatal(err)
	}
	before, err := db.Store.LoadDelivery(ctx, a.company.ID, branchA)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Store.LoadDelivery(ctx, b.company.ID, branchA); !errors.Is(err, delivery.ErrBranchNotFound) {
		t.Errorf("B lee el tarifario de A: err = %v", err)
	}
	if err := db.Store.SaveDelivery(ctx, b.company.ID, system, branchA, 1, delivery.Point{}, exampleRates()); !errors.Is(err, delivery.ErrBranchNotFound) {
		t.Errorf("B guarda el tarifario de A: err = %v", err)
	}
	if err := db.Store.StartRain(ctx, b.company.ID, system, branchA, now.Add(time.Hour)); !errors.Is(err, delivery.ErrNoRainTable) {
		t.Errorf("B enciende la lluvia de A: err = %v", err)
	}
	if err := db.Store.StopRain(ctx, b.company.ID, system, branchA); err != nil { // No encuentra la fila: no falla ni cambia nada.
		t.Errorf("B apaga la lluvia de A: err = %v", err)
	}
	if after, err := db.Store.LoadDelivery(ctx, a.company.ID, branchA); err != nil || !reflect.DeepEqual(after, before) {
		t.Errorf("el tarifario de A cambió: %+v, se esperaba %+v (%v)", after, before, err)
	}

	// Un renglón de B no puede colgar de una tabla de A, ni con el rol administrador: lo impide la llave compuesta.
	if _, err := db.Admin.Exec(ctx, `INSERT INTO delivery_rate_bands (company_id, branch_id, table_id, up_to_km, price_cents)
		SELECT $1, $2, id, 99, 100 FROM delivery_rate_tables WHERE kind = 'normal'`, b.company.ID, b.branch.ID); sqlState(err) != codeForeignKeyViolation {
		t.Errorf("un renglón de B en una tabla de A: err = %v", err)
	}
}
