-- La página de pedidos (ADR-0029, sesión 1.4.1): la marca de la empresa y la dirección pública de cada sucursal.
-- Todas filtran por company_id además de RLS (ADR-0011: doble candado), salvo OpenStorefront, que es la puerta antes de
-- saber la empresa.

-- name: OpenStorefront :one
-- La empresa y la sucursal de una dirección pública (función SECURITY DEFINER de la migración 00013); sin fila
-- (pgx.ErrNoRows) si ninguna sucursal abierta la tiene. La usa la página pública, que no tiene sesión.
SELECT s.company_id::uuid AS company_id, s.branch_id::uuid AS branch_id
FROM open_storefront(sqlc.arg(slug)::text) s;

-- name: GetCompanyBrand :one
-- La marca de la empresa: su nombre, su logo y su color.
SELECT name, logo_url, brand_color
FROM companies
WHERE id = $1;

-- name: UpdateCompanyBrand :execrows
-- Cambia el logo, el color o los dos: cada uno solo si su set_ viene en true (un PATCH que solo trae uno no borra el
-- otro). Devuelve cuántas filas cambió: 0 si la empresa no es la declarada.
UPDATE companies
SET logo_url = CASE WHEN sqlc.arg(set_logo_url)::boolean THEN sqlc.narg(logo_url)::text ELSE logo_url END,
    brand_color = CASE WHEN sqlc.arg(set_brand_color)::boolean THEN sqlc.narg(brand_color)::text ELSE brand_color END,
    updated_at = now()
WHERE id = sqlc.arg(company_id);

-- name: ListBranchSlugs :many
-- Las sucursales no archivadas de la empresa con su dirección pública (nula si no tienen página), por nombre.
SELECT id, name, slug
FROM branches
WHERE company_id = $1 AND archived_at IS NULL
ORDER BY name, id;

-- name: SetBranchSlug :execrows
-- Pone, cambia o quita (NULL) la dirección pública de una sucursal no archivada. 0 filas si no existe, es de otra
-- empresa o está archivada; una dirección repetida falla con 23505 en branches_slug_key.
UPDATE branches
SET slug = sqlc.narg(slug)::text, updated_at = now()
WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id) AND archived_at IS NULL;
