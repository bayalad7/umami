-- name: CreateCompany :one
-- Crea la empresa declarada en la transacción: RLS exige que id sea esa misma empresa.
INSERT INTO companies (id, name, legal_name, rfc, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, legal_name, rfc, plan, archived_at, created_at, updated_at, created_by;

-- name: GetCompany :one
-- La empresa por su id; pgx.ErrNoRows si no existe o no es la declarada en la transacción.
SELECT id, name, legal_name, rfc, plan, archived_at, created_at, updated_at, created_by
FROM companies
WHERE id = $1;

-- name: RenameCompany :execrows
-- Cambia el nombre comercial. Devuelve cuántas filas cambió: 0 si la empresa no existe o no es la declarada.
UPDATE companies
SET name = $2, updated_at = now()
WHERE id = $1;
