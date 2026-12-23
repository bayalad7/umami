package store_test

import (
	"bytes" // Comparar el cuerpo guardado.
	"testing"
	"time"

	"github.com/bayalad7/umami/backend/internal/idempotency"
	"github.com/bayalad7/umami/backend/internal/identity"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// TestIdempotencyKeyLifecycle recorre la vida de una llave contra PostgreSQL real: se toma; mientras está en curso no
// se puede volver a tomar; al completarla se lee su respuesta; una llave fallida, caducada o abandonada se vuelve a
// tomar; y la misma llave en otra empresa es otra llave (RLS).
func TestIdempotencyKeyLifecycle(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Mariscos B", "BBB")
	ana := addStaff(t, db.Store, a, "Ana", "ana@a.example", false, identity.RoleAdmin)
	bea := addStaff(t, db.Store, b, "Bea", "bea@b.example", false, identity.RoleAdmin)

	t0 := now()
	claim := func(key idempotency.Key, at time.Time) (bool, idempotency.Record) {
		t.Helper()
		ok, rec, err := db.Store.ClaimIdempotencyKey(ctx, idempotency.Claim{Key: key, Method: "POST",
			Path: "/v1/menu/categories", RequestHash: idempotency.Hash("POST", "/v1/menu/categories", []byte("{}")), Now: at})
		if err != nil {
			t.Fatal(err)
		}
		return ok, rec
	}
	keyA := idempotency.Key{CompanyID: a.company.ID, UserID: ana.userID, Value: "0193a1b2c3d4e5f6a7b8"}

	if ok, _ := claim(keyA, t0); !ok {
		t.Fatal("una llave nueva no se pudo tomar")
	}
	if ok, rec := claim(keyA, t0.Add(time.Second)); ok || rec.Status != idempotency.InProgress {
		t.Fatalf("en curso: tomada = %v, estado = %s; se esperaba no tomarla y verla en curso", ok, rec.Status)
	}

	// Completar y leer la respuesta guardada.
	resp := idempotency.Response{Status: 201, Headers: map[string]string{"Content-Type": "application/json"}, Body: []byte(`{"ok":true}`)}
	if err := db.Store.CompleteIdempotencyKey(ctx, keyA, resp, t0.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	ok, rec := claim(keyA, t0.Add(3*time.Second))
	if ok || rec.Status != idempotency.Completed || rec.Response.Status != 201 ||
		rec.Response.Headers["Content-Type"] != "application/json" || !bytes.Equal(rec.Response.Body, resp.Body) {
		t.Fatalf("completada: tomada = %v, registro = %+v", ok, rec)
	}
	// Caducada (más de 24 horas): se vuelve a tomar como nueva.
	if ok, _ := claim(keyA, t0.Add(idempotency.TTL+time.Minute)); !ok {
		t.Error("una llave caducada no se pudo volver a tomar")
	}

	// Fallida: se vuelve a tomar.
	keyF := idempotency.Key{CompanyID: a.company.ID, UserID: ana.userID, Value: "0193a1b2c3d4e5f6ffff"}
	claim(keyF, t0)
	if err := db.Store.FailIdempotencyKey(ctx, keyF); err != nil {
		t.Fatal(err)
	}
	if ok, _ := claim(keyF, t0.Add(time.Second)); !ok {
		t.Error("una llave fallida no se pudo volver a tomar")
	}
	// Abandonada en curso: pasado StaleAfter, se vuelve a tomar.
	if ok, _ := claim(keyF, t0.Add(idempotency.StaleAfter+2*time.Second)); !ok {
		t.Error("una llave abandonada en curso no se pudo volver a tomar")
	}

	// La misma llave en otra empresa (y de otra persona) es otra llave.
	keyB := idempotency.Key{CompanyID: b.company.ID, UserID: bea.userID, Value: keyA.Value}
	if ok, _ := claim(keyB, t0.Add(3*time.Second)); !ok {
		t.Error("la misma llave en otra empresa no se pudo tomar")
	}
	var rows int
	if err := db.Admin.QueryRow(ctx, "SELECT count(*) FROM idempotency_keys").Scan(&rows); err != nil || rows != 3 {
		t.Errorf("filas = %d (%v); se esperaban 3 (A, F y la de B)", rows, err)
	}
}
