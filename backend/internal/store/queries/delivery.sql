-- El costo del envío de una sucursal (CU-017, ADR-0032, sesión 1.4.5). Todas filtran por company_id además de RLS
-- (ADR-0011: doble candado).

-- name: GetDeliverySettings :one
-- La configuración del envío; pgx.ErrNoRows si nunca se guardó (valen los valores de fábrica).
SELECT street_factor_permille, max_km, rain_minutes, rain_until, version
FROM delivery_settings
WHERE company_id = $1 AND branch_id = $2;

-- name: EnsureDeliverySettings :exec
-- Crea la fila de la sucursal con los valores de fábrica si todavía no existe, para que guardar sea siempre un UPDATE.
INSERT INTO delivery_settings (company_id, branch_id, updated_by)
VALUES ($1, $2, $3)
ON CONFLICT (branch_id) DO NOTHING;

-- name: SaveDeliverySettings :execrows
-- Guarda la configuración si nadie guardó después de la versión que leyó la pantalla; 0 filas si alguien lo hizo. Sin
-- tabla de lluvia (has_rain falso), la lluvia se apaga.
UPDATE delivery_settings
SET street_factor_permille = sqlc.arg(street_factor_permille), max_km = sqlc.narg(max_km), rain_minutes = sqlc.arg(rain_minutes),
    rain_until = CASE WHEN sqlc.arg(has_rain)::boolean THEN rain_until END,
    version = version + 1, updated_at = now(), updated_by = sqlc.narg(updated_by)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND version = sqlc.arg(read_version);

-- name: SetBranchLocation :execrows
-- Pone la ubicación de la sucursal, que es el punto de partida del envío. 0 filas si está archivada.
UPDATE branches SET lat = sqlc.arg(lat)::float8, lng = sqlc.arg(lng)::float8, updated_at = now()
WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(branch_id) AND archived_at IS NULL;

-- name: ListDeliveryRateBands :many
-- Las tablas vigentes con sus renglones, de menor a mayor.
SELECT t.kind, t.extra_km_cents, b.up_to_km, b.price_cents
FROM delivery_rate_tables t
JOIN delivery_rate_bands b ON b.company_id = t.company_id AND b.table_id = t.id
WHERE t.company_id = $1 AND t.branch_id = $2 AND t.archived_at IS NULL
ORDER BY t.kind, b.up_to_km;

-- name: ArchiveDeliveryRateTables :exec
-- Archiva las tablas vigentes de una sucursal, para guardar las nuevas.
UPDATE delivery_rate_tables SET archived_at = now()
WHERE company_id = $1 AND branch_id = $2 AND archived_at IS NULL;

-- name: AddDeliveryRateTable :one
INSERT INTO delivery_rate_tables (company_id, branch_id, kind, extra_km_cents, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: AddDeliveryRateBand :exec
INSERT INTO delivery_rate_bands (company_id, branch_id, table_id, up_to_km, price_cents)
VALUES ($1, $2, $3, $4, $5);

-- name: LockRainMinutes :one
-- Cuánto dura la lluvia en la sucursal, con candado en su fila hasta el final de la transacción: quien esté guardando el
-- tarifario termina antes. pgx.ErrNoRows si nunca se guardó.
SELECT rain_minutes FROM delivery_settings
WHERE company_id = $1 AND branch_id = $2
FOR UPDATE;

-- name: HasRainTable :one
SELECT EXISTS (SELECT 1 FROM delivery_rate_tables
  WHERE company_id = $1 AND branch_id = $2 AND kind = 'rain' AND archived_at IS NULL);

-- name: SetRainUntil :exec
-- Enciende la lluvia hasta una hora, o la apaga (nula). No cambia la versión del tarifario. Apagar lo apagado no deja rastro.
UPDATE delivery_settings
SET rain_until = sqlc.narg(rain_until), rain_changed_at = now(), rain_changed_by = sqlc.narg(changed_by)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id)
  AND rain_until IS DISTINCT FROM sqlc.narg(rain_until);
