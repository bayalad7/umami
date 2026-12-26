package store_test

import (
	"context"     // La firma de issue.
	"net/netip"   // La IP de la sesión.
	"sync"        // Esperar a las goroutines.
	"sync/atomic" // Contar sin candado.
	"testing"     // Pruebas de Go.
	"time"        // La vigencia.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// TestRealtimeTicketWorksOnceAndSaysWhoseItIs comprueba los boletos (ADR-0026 §12): el de una sesión devuelve esa sesión; el
// de un pedido, el pedido con su empresa y su sucursal; veinte usos a la vez dejan pasar a uno; uno vencido no sirve, y
// pedir otro borra los vencidos.
func TestRealtimeTicketWorksOnceAndSaysWhoseItIs(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")

	user := uuid.NewV7()
	if err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		return q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: user, Name: "Ana (ficticia)"})
	}); err != nil {
		t.Fatal(err)
	}
	session, err := db.Store.CreateSession(ctx, auth.NewSession{TokenHash: auth.HashToken("sesion"), Kind: auth.KindPassword, UserID: user, CompanyID: &a.company.ID,
		IdleTimeout: time.Hour, ExpiresAt: now.Add(12 * time.Hour), Now: now, IP: netip.MustParseAddr("192.0.2.1"), UserAgent: "prueba"})
	if err != nil {
		t.Fatal(err)
	}
	_, link := auth.NewToken(auth.PrefixTracking)
	day := now.Truncate(24 * time.Hour)
	if _, err := db.Store.CreateOnlineOrder(ctx, ordering.NewOrder{PlaceRequest: ordering.PlaceRequest{Key: "0193a1b2-llave", Hash: "huella", TrackingHash: link,
		Mode: ordering.Pickup, CustomerName: "Cliente de prueba", Phone: ordering.Phone{Text: "3120000000", Key: "3120000000"},
		Payment: ordering.Payment{Method: ordering.Cash, Timing: ordering.OnReceipt}}, CompanyID: a.company.ID, BranchID: a.branch.ID, Currency: "MXN",
		BusinessDate: day, DeliveryDate: day, DeliveryFeeCents: new(int64), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	order := auth.TicketOrder{CompanyID: a.company.ID, BranchID: a.branch.ID}
	if err := db.Admin.QueryRow(ctx, "SELECT id FROM orders").Scan(&order.OrderID); err != nil {
		t.Fatal(err)
	}

	issue := func(ctx context.Context, owner auth.TicketOwner, at time.Time) string {
		t.Helper()
		_, hash := auth.NewToken(auth.PrefixTicket)
		if err := db.Store.IssueTicket(ctx, hash, owner, at, at.Add(auth.TicketTTL)); err != nil {
			t.Fatal(err)
		}
		return hash
	}

	ofSession := issue(ctx, auth.TicketOwner{SessionID: &session}, now)
	var used atomic.Int64
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			owner, ok, err := db.Store.UseTicket(ctx, ofSession, now.Add(time.Second))
			if err != nil {
				t.Error(err)
			}
			if ok {
				used.Add(1)
				if owner.SessionID == nil || *owner.SessionID != session || owner.Order != nil {
					t.Errorf("el boleto de la sesión es de %+v", owner)
				}
			}
		})
	}
	wg.Wait()
	if used.Load() != 1 {
		t.Errorf("el boleto sirvió %d veces", used.Load())
	}

	if owner, ok, err := db.Store.UseTicket(ctx, issue(ctx, auth.TicketOwner{Order: &order}, now), now); err != nil || !ok || owner.Order == nil || *owner.Order != order || owner.SessionID != nil {
		t.Errorf("el boleto del pedido = %+v, %v, %v", owner, ok, err)
	}
	late := issue(ctx, auth.TicketOwner{Order: &order}, now)
	if _, ok, err := db.Store.UseTicket(ctx, late, now.Add(auth.TicketTTL)); err != nil || ok {
		t.Errorf("un boleto de hace 30 segundos sirvió (%v, %v)", ok, err)
	}
	if _, ok, err := db.Store.UseTicket(ctx, auth.HashToken("umt_inventado"), now); err != nil || ok {
		t.Errorf("un boleto inventado sirvió (%v, %v)", ok, err)
	}
	if err := db.Store.IssueTicket(ctx, auth.HashToken("de-nadie"), auth.TicketOwner{}, now, now.Add(time.Second)); err == nil {
		t.Error("se guardó un boleto que no es de nadie")
	}

	issue(ctx, auth.TicketOwner{SessionID: &session}, now.Add(time.Hour))
	var left int
	if err := db.Admin.QueryRow(ctx, "SELECT count(*) FROM realtime_tickets").Scan(&left); err != nil || left != 1 {
		t.Errorf("quedaron %d boletos (%v); al pedir otro se borran los vencidos", left, err)
	}

	// La sesión de una conexión abierta, por su id, es la misma que por su token.
	byID, ok, err := db.Store.SessionByID(ctx, session)
	byToken, _, _ := db.Store.SessionByToken(ctx, auth.HashToken("sesion")) // Si fallara, abajo no serían iguales.
	if err != nil || !ok || byID.ID != session || byID.UserID != byToken.UserID || !byID.ExpiresAt.Equal(byToken.ExpiresAt) || byID.IdleTimeout != time.Hour {
		t.Errorf("la sesión por id = %+v, %v, %v; por token = %+v", byID, ok, err, byToken)
	}
	if _, ok, err := db.Store.SessionByID(ctx, uuid.NewV7()); err != nil || ok {
		t.Errorf("una sesión que no existe: %v, %v", ok, err)
	}
}
