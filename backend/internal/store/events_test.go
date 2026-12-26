package store_test

import (
	"context"       // Límite de espera de un aviso.
	"encoding/json" // Los datos del evento.
	"errors"        // Un error a propósito.
	"fmt"           // El texto del aviso.
	"path/filepath" // La ruta del catálogo.
	"sync"          // Esperar a las goroutines.
	"sync/atomic"   // Contar sin candado.
	"testing"       // Pruebas de Go.
	"time"          // Instantes y límites.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// anEvent es un pedido recibido, inventado, de la sucursal de tn. n lo distingue de los demás.
func anEvent(tn tenant, n int) events.Event {
	return ordering.ReceivedEvent(uuid.NewV7(), tn.branch.ID, fmt.Sprintf("AAA-%d", n), ordering.Pickup, time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC))
}

// emit guarda eventos como lo haría un cambio cualquiera.
func emit(ctx context.Context, st *store.Store, tn tenant, pending ...events.Event) error {
	return st.InCompanyEmitting(ctx, tn.company.ID, func(*sqlcgen.Queries) ([]events.Event, error) { return pending, nil })
}

// TestEventNumbersFollowTheCommitOrder es la garantía de la que depende que nadie pierda un pedido (P-048, ADR-0034): muchas
// transacciones a la vez escriben eventos, unas confirman y otras se deshacen, y mientras tanto alguien lee «lo que sigue»
// una y otra vez, como un servidor que reparte. Lo que lee empieza siempre donde se quedó: nunca aparece después un número
// menor a uno que ya vio, y no hay huecos.
func TestEventNumbersFollowTheCommitOrder(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	tenants := []tenant{newTenant(t, db.Store, "Mariscos A", "AAA"), newTenant(t, db.Store, "Mariscos B", "BBB")}
	const writers, each = 8, 15
	undone := errors.New("a propósito")

	var committed [2]atomic.Int64 // Cuántos eventos confirmó cada empresa.
	var wg sync.WaitGroup
	for i, tn := range tenants {
		for w := range writers {
			// wg.Go (Go 1.25) lanza la goroutine y la cuenta: Wait espera a que terminen todas.
			wg.Go(func() {
				for n := range each {
					amount := 1 + n%3 // Un cambio puede dejar varios eventos.
					err := db.Store.InCompanyEmitting(ctx, tn.company.ID, func(*sqlcgen.Queries) ([]events.Event, error) {
						if (w+n)%5 == 0 {
							return nil, undone
						}
						pending := make([]events.Event, amount)
						for k := range pending {
							pending[k] = anEvent(tn, n)
						}
						if (w+n)%7 == 0 {
							pending[amount-1].Type = "no es un tipo" // Falla al guardarlo, ya con número tomado.
						}
						return pending, nil
					})
					if err == nil {
						committed[i].Add(int64(amount))
					}
				}
			})
		}
	}
	finished := make(chan struct{})
	go func() { wg.Wait(); close(finished) }() // Cerrar el canal avisa a los dos lectores a la vez.

	var readers sync.WaitGroup
	for i, tn := range tenants {
		readers.Go(func() {
			var last int64
			read := func() {
				got, err := db.Store.EventsAfter(ctx, tn.company.ID, last, 1000)
				if err != nil {
					t.Error(err)
					return
				}
				for _, e := range got {
					if e.Seq != last+1 {
						t.Errorf("%s: después del %d llegó el %d", tn.company.Name, last, e.Seq)
					}
					last = e.Seq
				}
			}
			for {
				select {
				case <-finished:
					read() // Lo que se confirmó entre la última lectura y el aviso.
					if want := committed[i].Load(); last != want || want == 0 {
						t.Errorf("%s: se leyeron %d eventos y se confirmaron %d", tn.company.Name, last, want)
					}
					if head, err := db.Store.LastEventSeq(ctx, tn.company.ID); err != nil || head != last {
						t.Errorf("%s: el último número = %d, %v; se esperaba %d", tn.company.Name, head, err, last)
					}
					return
				default:
					read()
				}
			}
		})
	}
	readers.Wait()
}

// TestEventNoticeArrivesOnlyAfterCommit comprueba el aviso de PostgreSQL: uno por transacción, con la empresa y el último
// número, y ninguno si la transacción se deshizo o no dejó eventos.
func TestEventNoticeArrivesOnlyAfterCommit(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	conn, err := db.App.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "LISTEN umami_events"); err != nil {
		t.Fatal(err)
	}

	if err := db.Store.InCompanyEmitting(ctx, a.company.ID, func(q *sqlcgen.Queries) ([]events.Event, error) {
		return []events.Event{anEvent(a, 1), {Type: "mal"}}, nil
	}); err == nil {
		t.Fatal("un evento mal hecho tenía que deshacer la transacción")
	}
	if err := emit(ctx, db.Store, a); err != nil { // Sin eventos.
		t.Fatal(err)
	}
	if err := emit(ctx, db.Store, a, anEvent(a, 2), anEvent(a, 3)); err != nil {
		t.Fatal(err)
	}

	wait := func(limit time.Duration) (string, error) {
		waitCtx, cancel := context.WithTimeout(ctx, limit)
		defer cancel()
		n, err := conn.Conn().WaitForNotification(waitCtx)
		if err != nil {
			return "", err
		}
		return n.Payload, nil
	}
	if got, err := wait(5 * time.Second); err != nil || got != a.company.ID.String()+":2" {
		t.Errorf("el aviso = %q, %v; se esperaba uno solo, con el número 2", got, err)
	}
	if got, err := wait(200 * time.Millisecond); err == nil {
		t.Errorf("llegó un aviso de más: %q", got)
	}
}

// TestEventsAreSeparatedByCompany comprueba la separación (ADR-0011): B no lee los eventos ni el contador de A, no puede
// escribir uno en la empresa ni en la sucursal de A, y cada empresa cuenta aparte. Tampoco se puede reescribir la historia.
func TestEventsAreSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a, b := newTenant(t, db.Store, "Mariscos A", "AAA"), newTenant(t, db.Store, "Mariscos B", "BBB")
	if err := emit(ctx, db.Store, a, anEvent(a, 1), anEvent(a, 2)); err != nil {
		t.Fatal(err)
	}

	err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListEventsAfter(ctx, sqlcgen.ListEventsAfterParams{CompanyID: a.company.ID, Limit: 10})
		if err != nil || len(rows) != 0 {
			t.Errorf("B leyó %d eventos de A (%v)", len(rows), err)
		}
		if last, err := q.GetLastEventSeq(ctx, a.company.ID); err != nil || last != 0 {
			t.Errorf("B leyó el contador de A: %d (%v)", last, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		_, err := q.NextEventSeq(ctx, a.company.ID)
		return err
	}); err == nil {
		t.Error("B tomó un número de A")
	}
	if err := emit(ctx, db.Store, b, anEvent(a, 1)); err == nil {
		t.Error("B escribió un evento en la sucursal de A")
	}
	if err := emit(ctx, db.Store, b, anEvent(b, 1)); err != nil {
		t.Fatal(err)
	}
	if got, err := db.Store.EventsAfter(ctx, b.company.ID, 0, 10); err != nil || len(got) != 1 || got[0].Seq != 1 {
		t.Errorf("los eventos de B = %+v, %v; se esperaba uno, con el número 1", got, err)
	}

	for _, sql := range []string{"UPDATE domain_events SET type = 'order.confirmed'", "DELETE FROM domain_events", "SELECT * FROM realtime_tickets"} {
		if _, err := db.App.Exec(ctx, sql); sqlState(err) != codeInsufficientPrivilege {
			t.Errorf("la API pudo hacer «%s»: %v", sql, err)
		}
	}
}

// TestReceivedOrderWritesItsEventOnce comprueba P-103: la orden de la web deja order.received con lo que dice el contrato y
// sin datos del cliente; repetir el envío no deja otro, y una orden que no se guardó no deja ninguno ni gasta un número.
func TestReceivedOrderWritesItsEventOnce(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	f, err := catalogfile.Read(filepath.Join("..", "..", "..", "contracts", "examples", "pricing", "taqueria", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := db.Store.ImportCatalog(ctx, f, store.ImportOptions{CompanyName: "Taquería A", Timezone: "America/Mexico_City", BusinessDayStartsAt: 5 * time.Hour,
		Branches: []store.ImportBranch{{Key: "centro", Name: "Centro", FolioPrefix: "CEN"}, {Key: "norte", Name: "Norte", FolioPrefix: "NOR"}}})
	if err != nil {
		t.Fatal(err)
	}
	branch, day := r.Branches["centro"], time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)
	menu, err := db.Store.LoadMenuOn(ctx, r.CompanyID, branch, day)
	if err != nil {
		t.Fatal(err)
	}
	line, err := menu.QuoteLine(catalog.QuoteRequest{ProductID: r.Keys.ID(catalogfile.ProductKey("refresco")), BranchID: branch, Quantity: 1})
	if err != nil {
		t.Fatal(err)
	}
	received := day.Add(20 * time.Hour)
	order := func(key string) ordering.NewOrder {
		return ordering.NewOrder{PlaceRequest: ordering.PlaceRequest{Key: key, Hash: "huella", TrackingHash: auth.HashToken(key), Mode: ordering.Pickup,
			CustomerName: "Cliente de prueba", Phone: ordering.Phone{Text: "3120000000", Key: "3120000000"}, Notes: new("Sin hielo"),
			Payment: ordering.Payment{Method: ordering.Cash, Timing: ordering.OnReceipt}, Items: []ordering.PlaceItem{{}}},
			CompanyID: r.CompanyID, BranchID: branch, Currency: "MXN", BusinessDate: day, DeliveryDate: day, Lines: []catalog.Line{line},
			ItemsTotalCents: line.LineTotalCents, DeliveryFeeCents: new(int64), CreatedAt: received}
	}
	if _, err := db.Store.CreateOnlineOrder(ctx, order("0193a1b2-llave-uno")); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Store.CreateOnlineOrder(ctx, order("0193a1b2-llave-uno")); !errors.Is(err, ordering.ErrKeyTaken) {
		t.Fatalf("la misma llave: %v", err)
	}
	broken := order("0193a1b2-llave-dos")
	broken.Lines = []catalog.Line{{ProductID: uuid.NewV7()}} // Un producto que no existe: falla ya con la orden escrita.
	if _, err := db.Store.CreateOnlineOrder(ctx, broken); err == nil {
		t.Fatal("se guardó una orden con un producto que no existe")
	}
	if _, err := db.Store.CreateOnlineOrder(ctx, order("0193a1b2-llave-tres")); err != nil {
		t.Fatal(err)
	}

	got, err := db.Store.EventsAfter(ctx, r.CompanyID, 0, 10)
	if err != nil || len(got) != 2 || got[0].Seq != 1 || got[1].Seq != 2 {
		t.Fatalf("eventos = %+v, %v; se esperaban dos, seguidos", got, err)
	}
	var orderID uuid.UUID
	if err := db.Admin.QueryRow(ctx, "SELECT id FROM orders WHERE folio = 'CEN-20261224-001'").Scan(&orderID); err != nil {
		t.Fatal(err)
	}
	e := got[0]
	if e.Type != events.OrderReceived || e.Aggregate != events.AggregateOrder || e.AggregateID != orderID || e.BranchID == nil || *e.BranchID != branch ||
		e.ActorID != nil || !e.OccurredAt.Equal(received) || e.Version != 1 || e.ID == uuid.Nil() {
		t.Errorf("el evento = %+v", e)
	}
	// Se compara todo lo que trae: un dato personal agregado sin querer haría fallar la prueba.
	var data map[string]any
	if err := json.Unmarshal(e.Data, &data); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"order_id": orderID.String(), "status": "received", "folio": "CEN-20261224-001", "channel": "web", "service_mode": "pickup"}
	if fmt.Sprint(data) != fmt.Sprint(want) { // Sprint escribe los mapas con sus llaves en orden.
		t.Errorf("los datos = %v, se esperaba %v", data, want)
	}
}
