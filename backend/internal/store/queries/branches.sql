-- name: CreateBranch :one
-- Todas las consultas de sucursales filtran por company_id además de RLS (ADR-0011: doble candado).
INSERT INTO branches (company_id, name, folio_prefix, timezone, business_day_starts_at, currency, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, company_id, name, folio_prefix, timezone, business_day_starts_at, currency,
  address, lat, lng, phone, archived_at, created_at, updated_at, created_by;

-- name: GetBranch :one
-- Una sucursal de la empresa; pgx.ErrNoRows si no existe o es de otra empresa.
SELECT id, company_id, name, folio_prefix, timezone, business_day_starts_at, currency,
  address, lat, lng, phone, archived_at, created_at, updated_at, created_by
FROM branches
WHERE company_id = $1 AND id = $2;

-- name: ListBranches :many
-- Sucursales activas de la empresa, por nombre.
SELECT id, company_id, name, folio_prefix, timezone, business_day_starts_at, currency,
  address, lat, lng, phone, archived_at, created_at, updated_at, created_by
FROM branches
WHERE company_id = $1 AND archived_at IS NULL
ORDER BY name;

-- name: RenameBranch :execrows
-- Cambia el nombre de la sucursal. Devuelve cuántas filas cambió: 0 si no existe o es de otra empresa.
UPDATE branches
SET name = $3, updated_at = now()
WHERE company_id = $1 AND id = $2;
