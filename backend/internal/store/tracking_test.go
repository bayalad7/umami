package store_test

import (
	"errors"  // errors.Is.
	"testing" // Pruebas de Go.
	"time"    // Días.

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// TestTrackingOpensOnlyItsOwnOrder comprueba la separación (ADR-0011) en el seguimiento: cada enlace abre su orden, con la
// marca, el WhatsApp y la cuenta de su empresa, y no la de otra; una huella que no existe no abre nada; y las consultas de
// después de la puerta no leen una orden ni una sucursal de otra empresa.
func TestTrackingOpensOnlyItsOwnOrder(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	day := time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)
	type placed struct {
		tenant
		hash, clabe string
		order       uuid.UUID
	}
	place := func(name, prefix, whatsapp, clabe string) placed {
		t.Helper()
		p := placed{tenant: newTenant(t, db.Store, name, prefix), clabe: clabe}
		settings := ordering.DefaultSettings()
		settings.WhatsappPhone, settings.TransferAccount = &whatsapp, &ordering.TransferAccount{BankName: "Banco de prueba", HolderName: name, CLABE: clabe}
		if err := db.Store.SaveOnlineOrdering(ctx, p.company.ID, uuid.Nil(), p.branch.ID, 0, settings); err != nil {
			t.Fatal(err)
		}
		_, p.hash = auth.NewToken(auth.PrefixTracking)
		_, err := db.Store.CreateOnlineOrder(ctx, ordering.NewOrder{PlaceRequest: ordering.PlaceRequest{Key: "0193a1b2-la-misma-llave", Hash: "huella", TrackingHash: p.hash,
			Mode: ordering.Pickup, CustomerName: "Cliente de prueba", Phone: ordering.Phone{Text: "3120000000", Key: "3120000000"}, Notes: new("Nota privada"),
			Payment: ordering.Payment{Method: ordering.Transfer, Timing: ordering.OnReceipt}}, CompanyID: p.company.ID, BranchID: p.branch.ID, Currency: "MXN",
			BusinessDate: day, DeliveryDate: day.AddDate(0, 0, 1), DeliveryFeeCents: new(int64), CreatedAt: day.Add(20 * time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Admin.QueryRow(ctx, "SELECT id FROM orders WHERE tracking_token_hash = $1", p.hash).Scan(&p.order); err != nil {
			t.Fatal(err)
		}
		return p
	}
	a := place("Mariscos A", "AAA", "+523120000001", "000000123456789014")
	b := place("Mariscos B", "BBB", "+523120000002", "000000000000000000")

	for _, p := range []placed{a, b} {
		got, err := db.Store.FindTracking(ctx, p.hash)
		if err != nil {
			t.Fatal(err)
		}
		if got.Brand.Name != p.company.Name || got.Folio != p.branch.FolioPrefix+"-20261224-001" || got.Revision != 1 ||
			got.Account == nil || got.Account.CLABE != p.clabe || got.Account.HolderName != p.company.Name || !got.DeliveryDate.Equal(day.AddDate(0, 0, 1)) || got.Notes != nil {
			t.Errorf("el enlace de %s = %+v", p.company.Name, got)
		}
	}
	for _, hash := range []string{auth.HashToken("umr_otro"), "", "x"} {
		if _, err := db.Store.FindTracking(ctx, hash); !errors.Is(err, ordering.ErrTrackingNotFound) {
			t.Errorf("la huella %q: err = %v", hash, err)
		}
	}

	// Con la empresa B declarada, los ids de A no dan nada, ni pidiéndolos como si fueran de B ni como de A.
	err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		for _, company := range []uuid.UUID{a.company.ID, b.company.ID} {
			if row, err := q.GetTrackedOrder(ctx, sqlcgen.GetTrackedOrderParams{CompanyID: company, BranchID: a.branch.ID, ID: a.order}); err == nil {
				t.Errorf("B leyó la orden de A: %+v", row)
			}
			if row, err := q.GetTrackedBranch(ctx, sqlcgen.GetTrackedBranchParams{CompanyID: company, ID: a.branch.ID}); err == nil {
				t.Errorf("B leyó la sucursal de A: %+v", row)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// Una sucursal archivada sigue enseñando sus pedidos, pero ya no tiene página a la que volver.
	if _, err := db.Admin.Exec(ctx, "UPDATE branches SET slug = 'mariscos-a', archived_at = now() WHERE id = $1", a.branch.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := db.Store.FindTracking(ctx, a.hash); err != nil || got.Branch.Slug != nil {
		t.Errorf("sucursal archivada: %+v, %v", got.Branch, err)
	}
}

// TestChangingTheTransferAccountKeepsThePreviousOne comprueba que la cuenta anterior se archiva con quién la cambió, que
// guardar la misma no deja otra fila, y que una empresa no puede poner su cuenta en la sucursal de otra. También que la API
// no puede reescribir una cuenta ya guardada: borraría el rastro.
func TestChangingTheTransferAccountKeepsThePreviousOne(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a, b := newTenant(t, db.Store, "Mariscos A", "AAA"), newTenant(t, db.Store, "Mariscos B", "BBB")
	first := &ordering.TransferAccount{BankName: "Banco Uno", HolderName: "Titular", CLABE: "000000123456789014"}
	second := &ordering.TransferAccount{BankName: "Banco Dos", HolderName: "Titular", CLABE: "000000000000000000"}
	// Mientras A no tiene cuenta: con una vigente, el INSERT de B no haría nada y la prueba no diría nada.
	err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		return q.AddTransferAccount(ctx, sqlcgen.AddTransferAccountParams{CompanyID: b.company.ID, BranchID: a.branch.ID, BankName: "Banco", HolderName: "Otro", Clabe: second.CLABE})
	})
	if err == nil {
		t.Error("B puso su cuenta en la sucursal de A")
	}

	version := 0
	save := func(account *ordering.TransferAccount) {
		t.Helper()
		s := ordering.DefaultSettings()
		s.TransferAccount = account
		if err := db.Store.SaveOnlineOrdering(ctx, a.company.ID, uuid.Nil(), a.branch.ID, version, s); err != nil {
			t.Fatal(err)
		}
		version++
		got, err := db.Store.LoadOnlineOrdering(ctx, a.company.ID, a.branch.ID, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if (got.TransferAccount == nil) != (account == nil) || (account != nil && *got.TransferAccount != *account) {
			t.Errorf("la cuenta quedó en %+v, se esperaba %+v", got.TransferAccount, account)
		}
	}
	for _, account := range []*ordering.TransferAccount{first, first, second, nil, first} {
		save(account)
	}
	var current, archived int
	if err := db.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE archived_at IS NULL), count(*) FILTER (WHERE archived_at IS NOT NULL)
		FROM branch_transfer_accounts WHERE branch_id = $1`, a.branch.ID).Scan(&current, &archived); err != nil {
		t.Fatal(err)
	}
	if current != 1 || archived != 2 {
		t.Errorf("quedaron %d vigentes y %d archivadas; se esperaban 1 y 2", current, archived)
	}

	if _, err := db.App.Exec(ctx, "UPDATE branch_transfer_accounts SET clabe = $1", second.CLABE); sqlState(err) != codeInsufficientPrivilege {
		t.Errorf("la API pudo cambiar una cuenta guardada: %v", err)
	}
}
