package store_test

import (
	"errors"  // errors.Is.
	"reflect" // Comparar configuraciones completas.
	"sync"    // Dos guardados a la vez.
	"testing" // Pruebas de Go.
	"time"    // Días y horas.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// exampleSettings es una configuración con todo: corte, dos formas de pago, y comida y cena que cruza la medianoche.
func exampleSettings() ordering.Settings {
	hour := func(h int) ordering.LocalTime { return ordering.LocalTime(time.Duration(h) * time.Hour) }
	return ordering.Settings{Cutoff: ptrTo(hour(21)), PrepMinutes: 45, MaxDaysAhead: 7,
		// En el orden en que las devuelve la base: por modalidad, forma y momento; por día, modalidad y hora.
		PaymentOptions: []ordering.PaymentOption{{Mode: ordering.Pickup, Method: ordering.Cash, Timing: ordering.OnReceipt},
			{Mode: ordering.Delivery, Method: ordering.Transfer, Timing: ordering.Prepay}},
		Hours: []ordering.Hours{
			{Weekday: time.Friday, Mode: ordering.Pickup, StartsAt: hour(13), EndsAt: hour(16), SlotMinutes: 30},
			{Weekday: time.Friday, Mode: ordering.Pickup, StartsAt: hour(19), EndsAt: hour(2), SlotMinutes: 60},
			{Weekday: time.Friday, Mode: ordering.Delivery, StartsAt: hour(13), EndsAt: hour(16), SlotMinutes: 30}}}
}

// TestOnlineOrderingIsSavedAndReplaced comprueba la configuración de los pedidos en línea contra PostgreSQL real:
//   - una sucursal que nunca se configuró trae los valores de fábrica, y la fila que crea la base trae los mismos;
//   - lo guardado se lee igual, con las horas que cruzan la medianoche;
//   - guardar con una versión vieja es un conflicto y no cambia nada;
//   - guardar otra vez archiva lo anterior (no lo borra) y una forma de pago que vuelve reactiva su fila;
//   - pausar y cerrar un día no cambian la versión.
func TestOnlineOrderingIsSavedAndReplaced(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	company, branch, system := a.company.ID, a.branch.ID, uuid.Nil()
	today := time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)
	load := func() ordering.Config {
		t.Helper()
		c, err := db.Store.LoadOnlineOrdering(ctx, company, branch, today)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	factory := ordering.Config{Settings: ordering.DefaultSettings()}
	if got := load(); !reflect.DeepEqual(got, factory) {
		t.Errorf("sin configurar = %+v, se esperaba %+v", got, factory)
	}
	// Pausar crea la fila con los valores por omisión de la base: tienen que ser los mismos de Go.
	if err := db.Store.SetOnlineOrdersPaused(ctx, company, system, branch, true); err != nil {
		t.Fatal(err)
	}
	factory.Paused = true
	if got := load(); !reflect.DeepEqual(got, factory) {
		t.Errorf("los valores por omisión de la base = %+v, los de Go %+v", got, factory)
	}

	want := exampleSettings()
	if err := db.Store.SaveOnlineOrdering(ctx, company, system, branch, 0, want); err != nil {
		t.Fatal(err)
	}
	got := load()
	if !reflect.DeepEqual(got.Settings, want) || got.Version != 1 || !got.Paused {
		t.Errorf("guardada = %+v, se esperaba %+v en la versión 1 y todavía en pausa", got, want)
	}

	if err := db.Store.SaveOnlineOrdering(ctx, company, system, branch, 0, ordering.DefaultSettings()); !errors.Is(err, ordering.ErrEditConflict) {
		t.Errorf("guardar con una versión vieja: err = %v", err)
	}
	if again := load(); !reflect.DeepEqual(again, got) {
		t.Errorf("el conflicto cambió algo: %+v", again)
	}

	if err := db.Store.SaveOnlineOrdering(ctx, company, system, branch, 1, ordering.DefaultSettings()); err != nil {
		t.Fatal(err)
	}
	if empty := load(); len(empty.Hours) != 0 || len(empty.PaymentOptions) != 0 || empty.Cutoff != nil || empty.Version != 2 {
		t.Errorf("sin horarios = %+v", empty)
	}
	if err := db.Store.SaveOnlineOrdering(ctx, company, system, branch, 2, want); err != nil {
		t.Fatal(err)
	}
	if back := load(); !reflect.DeepEqual(back.Settings, want) || back.Version != 3 {
		t.Errorf("de vuelta = %+v", back)
	}
	var hours, options int
	if err := db.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM service_hours WHERE branch_id = $1),
		(SELECT count(*) FROM branch_payment_options WHERE branch_id = $1)`, branch).Scan(&hours, &options); err != nil {
		t.Fatal(err)
	}
	if hours != 6 || options != 2 {
		t.Errorf("quedaron %d horarios y %d formas de pago; se esperaban 6 (3 archivados) y 2 (reactivadas)", hours, options)
	}

	// Días cerrados: solo de hoy en adelante, en orden; cerrar otra vez cambia el motivo; abrir uno que no está cerrado, no.
	christmas := today.AddDate(0, 0, 1)
	for _, d := range []ordering.ClosedDay{{Day: christmas, Reason: ptrTo("Navidad")}, {Day: today}, {Day: today.AddDate(0, 0, -1)}, {Day: christmas, Reason: ptrTo("Cerrado por Navidad")}} {
		if err := db.Store.CloseDay(ctx, company, system, branch, d); err != nil {
			t.Fatal(err)
		}
	}
	closed := load().ClosedDays
	if len(closed) != 2 || !closed[0].Day.Equal(today) || closed[0].Reason != nil || !closed[1].Day.Equal(christmas) || *closed[1].Reason != "Cerrado por Navidad" {
		t.Errorf("días cerrados = %+v", closed)
	}
	if err := db.Store.ReopenDay(ctx, company, system, branch, christmas); err != nil {
		t.Fatal(err)
	}
	if err := db.Store.ReopenDay(ctx, company, system, branch, christmas); !errors.Is(err, ordering.ErrDayNotClosed) {
		t.Errorf("abrir un día abierto: err = %v", err)
	}
	if err := db.Store.CloseDay(ctx, company, system, branch, ordering.ClosedDay{Day: christmas}); err != nil {
		t.Fatal(err)
	}
	if err := db.Store.SetOnlineOrdersPaused(ctx, company, system, branch, false); err != nil {
		t.Fatal(err)
	}
	if last := load(); len(last.ClosedDays) != 2 || last.Paused || last.Version != 3 {
		t.Errorf("cerrar otra vez y reanudar = %+v; la versión tenía que seguir en 3", last)
	}
}

// TestTwoAdminsSavingAtOnceDoNotOverwriteEachOther comprueba que, si dos personas guardan a la vez lo que las dos leyeron
// en la misma versión, una gana y la otra recibe el conflicto, también la primera vez, cuando la fila no existe.
//
// Concepto de Go — goroutine: «go f()» corre f al mismo tiempo que lo demás. sync.WaitGroup espera a que terminen; Go
// (un método suyo) lanza la función y la cuenta. Cada goroutine escribe en su propio lugar de errs, así que no se pisan.
func TestTwoAdminsSavingAtOnceDoNotOverwriteEachOther(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	for version := range 3 { // La versión 0 es la primera vez.
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i := range errs {
			wg.Go(func() {
				errs[i] = db.Store.SaveOnlineOrdering(t.Context(), a.company.ID, uuid.Nil(), a.branch.ID, version, exampleSettings())
			})
		}
		wg.Wait()
		// Una de las dos sin error y la otra con el conflicto, sin importar cuál.
		if (errs[0] == nil) == (errs[1] == nil) || !errors.Is(errors.Join(errs...), ordering.ErrEditConflict) {
			t.Fatalf("versión %d: errores = %v; se esperaba un guardado y un conflicto", version, errs)
		}
	}
}

// TestOnlineOrderingIsSeparatedByCompany comprueba la separación por empresa (ADR-0011) en cada consulta nueva: con el id
// de la sucursal de A, la empresa B no lee sus horarios, su pausa ni sus días cerrados, y no puede cambiarlos.
func TestOnlineOrderingIsSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	day := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)
	system, branchA := uuid.Nil(), a.branch.ID
	if err := db.Store.SaveOnlineOrdering(ctx, a.company.ID, system, branchA, 0, exampleSettings()); err != nil {
		t.Fatal(err)
	}
	if err := db.Store.SetOnlineOrdersPaused(ctx, a.company.ID, system, branchA, true); err != nil {
		t.Fatal(err)
	}
	if err := db.Store.CloseDay(ctx, a.company.ID, system, branchA, ordering.ClosedDay{Day: day}); err != nil {
		t.Fatal(err)
	}
	before, err := db.Store.LoadOnlineOrdering(ctx, a.company.ID, branchA, day)
	if err != nil {
		t.Fatal(err)
	}

	if seen, err := db.Store.LoadOnlineOrdering(ctx, b.company.ID, branchA, day); err != nil || !reflect.DeepEqual(seen, ordering.Config{Settings: ordering.DefaultSettings()}) {
		t.Errorf("B ve la configuración de A: %+v, %v", seen, err)
	}
	// Las escrituras de B fallan (la llave compuesta o RLS) o no encuentran nada; ninguna puede salir bien.
	if err := db.Store.SaveOnlineOrdering(ctx, b.company.ID, system, branchA, 1, ordering.DefaultSettings()); err == nil {
		t.Error("B guardó los horarios de A")
	}
	if err := db.Store.CloseDay(ctx, b.company.ID, system, branchA, ordering.ClosedDay{Day: day.AddDate(0, 0, 1)}); err == nil {
		t.Error("B cerró un día de A")
	}
	if err := db.Store.CloseDay(ctx, b.company.ID, system, branchA, ordering.ClosedDay{Day: day, Reason: ptrTo("robado")}); err == nil {
		t.Error("B cambió el motivo de un día de A")
	}
	if err := db.Store.ReopenDay(ctx, b.company.ID, system, branchA, day); !errors.Is(err, ordering.ErrDayNotClosed) {
		t.Errorf("B abrió un día de A: err = %v", err)
	}
	_ = db.Store.SetOnlineOrdersPaused(ctx, b.company.ID, system, branchA, false) // Con o sin error, no debe cambiar nada en A.
	after, err := db.Store.LoadOnlineOrdering(ctx, a.company.ID, branchA, day)
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Errorf("la configuración de A cambió: %+v, se esperaba %+v (%v)", after, before, err)
	}
}
