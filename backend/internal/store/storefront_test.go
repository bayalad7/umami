package store_test

import (
	"errors"  // errors.Is.
	"testing" // Pruebas de Go.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

// TestStorefrontSlugIsUniqueAcrossCompanies comprueba la dirección pública contra PostgreSQL real (ADR-0029):
//   - una sucursal con dirección se encuentra sin saber su empresa, con su marca y sin mayúsculas que importen;
//   - otra empresa no puede tomar la misma dirección (SLUG_IN_USE), aunque RLS le esconda la sucursal que la tiene;
//   - una empresa no puede ponerle dirección a una sucursal de otra (404, como si no existiera);
//   - quitar la dirección o archivar la sucursal deja la página en 404, y archivar libera la dirección para otra.
func TestStorefrontSlugIsUniqueAcrossCompanies(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")

	if _, err := db.Store.FindStorefront(ctx, "mariscos-a"); !errors.Is(err, storefront.ErrNotFound) {
		t.Fatalf("sin dirección todavía: err = %v", err)
	}
	if err := db.Store.SetBranchSlug(ctx, a.company.ID, a.branch.ID, ptrTo("mariscos-a")); err != nil {
		t.Fatal(err)
	}
	color := "#0e7490"
	if _, err := db.Store.UpdateBrand(ctx, a.company.ID, storefront.BrandUpdate{SetBrandColor: true, BrandColor: &color}); err != nil {
		t.Fatal(err)
	}

	page, err := db.Store.FindStorefront(ctx, "mariscos-a")
	if err != nil {
		t.Fatal(err)
	}
	if page.CompanyID != a.company.ID || page.BranchID != a.branch.ID || page.Brand.Name != "Mariscos A" ||
		page.Brand.BrandColor == nil || *page.Brand.BrandColor != color || page.Brand.LogoURL != nil ||
		page.BranchName != "Mariscos A Centro" || len(page.Others) != 0 {
		t.Errorf("la página de A: %+v", page)
	}
	// La función de la base no distingue mayúsculas (la API también pasa todo a minúsculas antes de buscar).
	if page, err := db.Store.FindStorefront(ctx, "Mariscos-A"); err != nil || page.BranchID != a.branch.ID {
		t.Errorf("con mayúsculas: %+v, %v", page, err)
	}

	if err := db.Store.SetBranchSlug(ctx, b.company.ID, b.branch.ID, ptrTo("mariscos-a")); !errors.Is(err, storefront.ErrSlugInUse) {
		t.Errorf("B toma la dirección de A: err = %v", err)
	}
	if err := db.Store.SetBranchSlug(ctx, b.company.ID, a.branch.ID, ptrTo("tacos-b")); !errors.Is(err, storefront.ErrBranchNotFound) {
		t.Errorf("B le pone dirección a la sucursal de A: err = %v", err)
	}

	if err := db.Store.SetBranchSlug(ctx, a.company.ID, a.branch.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Store.FindStorefront(ctx, "mariscos-a"); !errors.Is(err, storefront.ErrNotFound) {
		t.Errorf("sin dirección: err = %v", err)
	}

	if err := db.Store.SetBranchSlug(ctx, a.company.ID, a.branch.ID, ptrTo("mariscos-a")); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Admin.Exec(ctx, "UPDATE branches SET archived_at = now() WHERE id = $1", a.branch.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Store.FindStorefront(ctx, "mariscos-a"); !errors.Is(err, storefront.ErrNotFound) {
		t.Errorf("sucursal archivada: err = %v", err)
	}
	if err := db.Store.SetBranchSlug(ctx, b.company.ID, b.branch.ID, ptrTo("mariscos-a")); err != nil {
		t.Errorf("la dirección de una sucursal archivada queda libre: err = %v", err)
	}
}

// TestStorefrontSettingsAndOtherBranches comprueba la marca y las direcciones de una empresa con dos sucursales:
//   - el GET de la empresa trae las dos, con su dirección o nula;
//   - un PATCH que solo trae el logo no borra el color, y uno con nil lo quita;
//   - la página de una sucursal lista a la otra solo cuando la otra tiene dirección;
//   - otra empresa no ve nada de esto (separación por empresa, ADR-0011).
func TestStorefrontSettingsAndOtherBranches(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	var playa uuid.UUID
	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		br, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{CompanyID: a.company.ID, Name: "Mariscos A Playa", FolioPrefix: "AAP",
			Timezone: "America/Mexico_City", BusinessDayStartsAt: a.branch.BusinessDayStartsAt, Currency: "MXN"})
		playa = br.ID
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	logo, color := "https://imagenes.example/a.png", "#123abc"
	if _, err := db.Store.UpdateBrand(ctx, a.company.ID, storefront.BrandUpdate{SetBrandColor: true, BrandColor: &color}); err != nil {
		t.Fatal(err)
	}
	settings, err := db.Store.UpdateBrand(ctx, a.company.ID, storefront.BrandUpdate{SetLogoURL: true, LogoURL: &logo})
	if err != nil {
		t.Fatal(err)
	}
	if settings.Brand.LogoURL == nil || *settings.Brand.LogoURL != logo || settings.Brand.BrandColor == nil || *settings.Brand.BrandColor != color {
		t.Errorf("solo el logo no borra el color: %+v", settings.Brand)
	}
	if len(settings.Branches) != 2 || settings.Branches[0].Name != "Mariscos A Centro" || settings.Branches[0].Slug != nil {
		t.Errorf("dos sucursales sin dirección, por nombre: %+v", settings.Branches)
	}
	settings, err = db.Store.UpdateBrand(ctx, a.company.ID, storefront.BrandUpdate{SetBrandColor: true})
	if err != nil || settings.Brand.BrandColor != nil || settings.Brand.LogoURL == nil {
		t.Errorf("quitar el color: %+v, %v", settings.Brand, err)
	}

	if err := db.Store.SetBranchSlug(ctx, a.company.ID, a.branch.ID, ptrTo("mariscos-a-centro")); err != nil {
		t.Fatal(err)
	}
	page, err := db.Store.FindStorefront(ctx, "mariscos-a-centro")
	if err != nil || len(page.Others) != 0 {
		t.Errorf("la playa todavía no tiene página: %+v, %v", page.Others, err)
	}
	if err := db.Store.SetBranchSlug(ctx, a.company.ID, playa, ptrTo("mariscos-a-playa")); err != nil {
		t.Fatal(err)
	}
	page, err = db.Store.FindStorefront(ctx, "mariscos-a-centro")
	if err != nil || len(page.Others) != 1 || page.Others[0].BranchID != playa || *page.Others[0].Slug != "mariscos-a-playa" {
		t.Errorf("la otra sucursal con página: %+v, %v", page.Others, err)
	}

	other, err := db.Store.StorefrontSettings(ctx, b.company.ID)
	if err != nil || other.Brand.Name != "Tacos B" || len(other.Branches) != 1 || other.Brand.LogoURL != nil {
		t.Errorf("B solo ve lo suyo: %+v, %v", other, err)
	}
}
