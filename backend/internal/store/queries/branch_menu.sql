-- Consultas de lo que es de una sucursal en el menú (sesión 1.3.2, contrato 0.6.0): sus ajustes (dentro del candado
-- del menú: crean versión), sus estaciones y lo agotado por día (CU-011; no crean versión).

-- ---------------------------------------------------------------------------------------------------------------
-- Ajustes
-- ---------------------------------------------------------------------------------------------------------------

-- name: GetMenuProductKind :one
-- El tipo de estación de un producto no archivado de la empresa; pgx.ErrNoRows si no existe o está archivado.
SELECT station_kind FROM products WHERE company_id = $1 AND id = $2 AND archived_at IS NULL;

-- name: RuleIsActive :one
-- Si la regla existe en la empresa y está activa.
SELECT EXISTS (SELECT 1 FROM price_rules WHERE company_id = $1 AND id = $2 AND active);

-- name: ArchiveBranchOverride :execrows
-- Quita el precio propio de una regla en una sucursal; 0 filas si no tenía.
UPDATE branch_price_overrides SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND branch_id = $2 AND rule_id = $3 AND archived_at IS NULL;

-- ---------------------------------------------------------------------------------------------------------------
-- Estaciones
-- ---------------------------------------------------------------------------------------------------------------

-- name: ListStations :many
-- Las estaciones de una sucursal en su orden; con include_archived, también las archivadas (al final).
SELECT id, branch_id, name, kind, late_enabled, late_after_minutes, sort, archived_at
FROM stations
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id)
  AND (sqlc.arg(include_archived)::boolean OR archived_at IS NULL)
ORDER BY archived_at IS NOT NULL, sort, name;

-- name: GetStation :one
-- Una estación de la sucursal; pgx.ErrNoRows si no existe o es de otra sucursal o empresa.
SELECT id, branch_id, name, kind, late_enabled, late_after_minutes, sort, archived_at
FROM stations
WHERE company_id = $1 AND branch_id = $2 AND id = $3;

-- name: NextStationSort :one
-- La posición que sigue a la última estación vigente de la sucursal.
SELECT coalesce(max(sort) + 1, 0)::integer AS sort FROM stations WHERE company_id = $1 AND branch_id = $2 AND archived_at IS NULL;

-- name: UpdateStation :one
-- Cambia los datos de una estación (los que no cambian llegan con su valor actual).
UPDATE stations SET name = $4, late_enabled = $5, late_after_minutes = $6, sort = $7, updated_at = now()
WHERE company_id = $1 AND branch_id = $2 AND id = $3
RETURNING id, branch_id, name, kind, late_enabled, late_after_minutes, sort, archived_at;

-- name: ArchiveStation :one
-- Archiva una estación vigente; sin fila si no existe o ya estaba archivada.
UPDATE stations SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND branch_id = $2 AND id = $3 AND archived_at IS NULL
RETURNING id, branch_id, name, kind, late_enabled, late_after_minutes, sort, archived_at;

-- name: StationUsage :one
-- Cuánto se usa una estación: productos que la tienen elegida en la sucursal y pantallas que la muestran; cuántas
-- estaciones vigentes de su tipo hay y cuántos productos de ese tipo están a la venta en la sucursal.
SELECT
  (SELECT count(*) FROM branch_products bp
    WHERE bp.company_id = s.company_id AND bp.branch_id = s.branch_id AND bp.station_id = s.id)::integer AS chosen_by,
  (SELECT count(*) FROM device_stations ds
    WHERE ds.company_id = s.company_id AND ds.station_id = s.id AND ds.archived_at IS NULL)::integer AS shown_on,
  (SELECT count(*) FROM stations o
    WHERE o.company_id = s.company_id AND o.branch_id = s.branch_id AND o.kind = s.kind AND o.archived_at IS NULL)::integer AS same_kind,
  (SELECT count(*) FROM products p
    WHERE p.company_id = s.company_id AND p.station_kind = s.kind AND p.active AND p.archived_at IS NULL
      AND NOT EXISTS (SELECT 1 FROM branch_products bp2 WHERE bp2.company_id = p.company_id AND bp2.branch_id = s.branch_id
                        AND bp2.product_id = p.id AND NOT bp2.enabled))::integer AS products_of_kind
FROM stations s
WHERE s.company_id = $1 AND s.branch_id = $2 AND s.id = $3;

-- ---------------------------------------------------------------------------------------------------------------
-- Agotados
-- ---------------------------------------------------------------------------------------------------------------

-- name: ListBlocksOn :many
-- Los bloqueos vigentes de una sucursal que cubren un día de entrega, del más nuevo al más viejo, con quién los puso.
SELECT b.id, b.branch_id, b.product_id, b.option_id, b.from_date, b.to_date, b.reason, b.created_by,
       u.name AS created_by_name, b.created_at, b.archived_at
FROM availability_blocks b
LEFT JOIN users u ON u.id = b.created_by
WHERE b.company_id = sqlc.arg(company_id) AND b.branch_id = sqlc.arg(branch_id) AND b.archived_at IS NULL
  AND b.from_date <= sqlc.arg(day)::date AND (b.to_date IS NULL OR b.to_date >= sqlc.arg(day)::date)
ORDER BY b.created_at DESC, b.id DESC;

-- name: GetBlock :one
-- Un bloqueo de la sucursal, con quién lo puso; pgx.ErrNoRows si no existe o es de otra sucursal.
SELECT b.id, b.branch_id, b.product_id, b.option_id, b.from_date, b.to_date, b.reason, b.created_by,
       u.name AS created_by_name, b.created_at, b.archived_at
FROM availability_blocks b
LEFT JOIN users u ON u.id = b.created_by
WHERE b.company_id = $1 AND b.branch_id = $2 AND b.id = $3;

-- name: FindCoveringBlock :one
-- El bloqueo vigente que ya agota ese producto u opción el día de entrega pedido (para no repetirlo); pgx.ErrNoRows si
-- no hay.
SELECT id, to_date
FROM availability_blocks
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND archived_at IS NULL
  AND product_id IS NOT DISTINCT FROM sqlc.narg(product_id)::uuid AND option_id IS NOT DISTINCT FROM sqlc.narg(option_id)::uuid
  AND from_date <= sqlc.arg(day)::date AND (to_date IS NULL OR to_date >= sqlc.arg(day)::date)
ORDER BY to_date IS NULL DESC, to_date DESC
LIMIT 1;

-- name: ExtendBlock :exec
-- Hace que un bloqueo dure hasta que alguien lo regrese.
UPDATE availability_blocks SET to_date = NULL, updated_at = now() WHERE company_id = $1 AND id = $2;

-- name: ReleaseBlock :execrows
-- Quita un bloqueo desde ya; 0 filas si ya se había quitado.
UPDATE availability_blocks SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND branch_id = $2 AND id = $3 AND archived_at IS NULL;

-- name: OptionExists :one
-- Si la opción existe en la empresa y no está archivada.
SELECT EXISTS (SELECT 1 FROM options WHERE company_id = $1 AND id = $2 AND archived_at IS NULL);
