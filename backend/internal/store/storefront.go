package store

import (
	"context" // Cancelación.
	"errors"  // errors.Is.
	"fmt"     // Mensajes con contexto.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgtype" // Valores que pueden ser nulos.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

// La página de pedidos (ADR-0029, sesión 1.4.1): la marca de la empresa y la dirección pública de cada sucursal.

// textPtr convierte un texto que puede ser nulo de PostgreSQL en un puntero de Go: nil si es NULL.
func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

// nullableText es lo contrario de textPtr: nil se guarda como NULL.
func nullableText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// FindStorefront busca la página de una dirección pública (ya en minúsculas, storefront.LookupSlug) sin saber de qué
// empresa es: primero pregunta la empresa y la sucursal con la única función que lo permite (open_storefront) y después
// lee la marca, la sucursal y las otras sucursales con página dentro de esa empresa, con RLS. Devuelve
// storefront.ErrNotFound si ninguna sucursal abierta tiene esa dirección.
func (s *Store) FindStorefront(ctx context.Context, slug string) (storefront.Page, error) {
	var found sqlcgen.OpenStorefrontRow
	err := s.Global(func(q *sqlcgen.Queries) error {
		var err error
		found, err = q.OpenStorefront(ctx, slug)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return storefront.Page{}, storefront.ErrNotFound
	}
	if err != nil {
		return storefront.Page{}, fmt.Errorf("store: buscar la página %q: %w", slug, err)
	}

	page := storefront.Page{Slug: slug, CompanyID: found.CompanyID, BranchID: found.BranchID}
	err = s.InCompany(ctx, found.CompanyID, func(q *sqlcgen.Queries) error {
		brand, err := q.GetCompanyBrand(ctx, found.CompanyID)
		if err != nil {
			return err
		}
		page.Brand = storefront.Brand{Name: brand.Name, LogoURL: textPtr(brand.LogoUrl), BrandColor: textPtr(brand.BrandColor)}
		branch, err := q.GetBranch(ctx, sqlcgen.GetBranchParams{CompanyID: found.CompanyID, ID: found.BranchID})
		if err != nil {
			return err
		}
		// .String de un pgtype.Text nulo es "": Page usa "" para «no tiene».
		page.BranchName, page.Address, page.Phone = branch.Name, branch.Address.String, branch.Phone.String
		if page.Location, err = pointFrom(branch.Lat, branch.Lng); err != nil {
			return err
		}
		rows, err := q.ListBranchSlugs(ctx, found.CompanyID)
		if err != nil {
			return err
		}
		page.Others = []storefront.BranchSlug{} // Vacía y no nil: el contrato pide una lista, aunque no haya otras.
		for _, r := range rows {
			if r.ID != found.BranchID && r.Slug.Valid {
				page.Others = append(page.Others, storefront.BranchSlug{BranchID: r.ID, Name: r.Name, Slug: textPtr(r.Slug)})
			}
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return storefront.Page{}, storefront.ErrNotFound // La sucursal se archivó entre las dos consultas.
	}
	if err != nil {
		return storefront.Page{}, fmt.Errorf("store: leer la página %q: %w", slug, err)
	}
	return page, nil
}

// readStorefrontSettings lee la marca y las direcciones dentro de una transacción que ya declaró la empresa.
func readStorefrontSettings(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID) (storefront.Settings, error) {
	brand, err := q.GetCompanyBrand(ctx, companyID)
	if err != nil {
		return storefront.Settings{}, err
	}
	rows, err := q.ListBranchSlugs(ctx, companyID)
	if err != nil {
		return storefront.Settings{}, err
	}
	out := storefront.Settings{
		Brand:    storefront.Brand{Name: brand.Name, LogoURL: textPtr(brand.LogoUrl), BrandColor: textPtr(brand.BrandColor)},
		Branches: make([]storefront.BranchSlug, 0, len(rows)),
	}
	for _, r := range rows {
		out.Branches = append(out.Branches, storefront.BranchSlug{BranchID: r.ID, Name: r.Name, Slug: textPtr(r.Slug)})
	}
	return out, nil
}

// StorefrontSettings devuelve la marca de la empresa y la dirección de cada sucursal no archivada (GET
// /v1/storefront).
func (s *Store) StorefrontSettings(ctx context.Context, companyID uuid.UUID) (storefront.Settings, error) {
	var out storefront.Settings
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		out, err = readStorefrontSettings(ctx, q, companyID)
		return err
	})
	if err != nil {
		return storefront.Settings{}, fmt.Errorf("store: leer la página de pedidos: %w", err)
	}
	return out, nil
}

// UpdateBrand cambia el logo, el color o los dos (PATCH /v1/storefront) y devuelve cómo quedó todo, leído en la misma
// transacción. Los valores ya vienen revisados y normalizados (storefront.ValidLogoURL, storefront.NormalizeColor).
func (s *Store) UpdateBrand(ctx context.Context, companyID uuid.UUID, u storefront.BrandUpdate) (storefront.Settings, error) {
	var out storefront.Settings
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		n, err := q.UpdateCompanyBrand(ctx, sqlcgen.UpdateCompanyBrandParams{
			SetLogoUrl: u.SetLogoURL, LogoUrl: nullableText(u.LogoURL),
			SetBrandColor: u.SetBrandColor, BrandColor: nullableText(u.BrandColor),
			CompanyID: companyID,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("la empresa %s no existe", companyID) // La sesión es de una empresa que existe: es un error del servidor.
		}
		out, err = readStorefrontSettings(ctx, q, companyID)
		return err
	})
	if err != nil {
		return storefront.Settings{}, fmt.Errorf("store: cambiar la marca: %w", err)
	}
	return out, nil
}

// SetBranchSlug pone, cambia o quita (nil) la dirección pública de una sucursal (PUT
// /v1/branches/{branch_id}/storefront). La dirección ya viene normalizada (storefront.NormalizeSlug). Devuelve
// storefront.ErrBranchNotFound si la sucursal no existe, es de otra empresa o está archivada, y storefront.ErrSlugInUse
// si otra sucursal no archivada (de cualquier empresa) ya la usa.
func (s *Store) SetBranchSlug(ctx context.Context, companyID, branchID uuid.UUID, slug *string) error {
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		n, err := q.SetBranchSlug(ctx, sqlcgen.SetBranchSlugParams{Slug: nullableText(slug), CompanyID: companyID, ID: branchID})
		if err != nil {
			return err
		}
		if n == 0 {
			return storefront.ErrBranchNotFound
		}
		return nil
	})
	// El índice único revisa toda la tabla, también las sucursales de otras empresas que RLS esconde.
	if code, constraint := pgError(err); code == "23505" && constraint == "branches_slug_key" {
		return storefront.ErrSlugInUse
	}
	if errors.Is(err, storefront.ErrBranchNotFound) {
		return err
	}
	if err != nil {
		return fmt.Errorf("store: guardar la dirección de la sucursal: %w", err)
	}
	return nil
}
