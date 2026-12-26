-- La configuración de los pedidos en línea de una sucursal (CU-025, ADR-0030, sesión 1.4.3). Todas filtran por
-- company_id además de RLS (ADR-0011: doble candado).

-- name: GetBranchOrderingSettings :one
-- La configuración de una sucursal, con su cuenta vigente para transferir; pgx.ErrNoRows si nunca se guardó (valen los
-- valores de fábrica).
SELECT s.online_orders_paused, s.online_cutoff_time, s.prep_minutes, s.max_days_ahead, s.online_version, s.whatsapp_phone,
  a.bank_name, a.holder_name, a.clabe
FROM branch_settings s
LEFT JOIN branch_transfer_accounts a ON a.company_id = s.company_id AND a.branch_id = s.branch_id AND a.archived_at IS NULL
WHERE s.company_id = $1 AND s.branch_id = $2;

-- name: EnsureBranchSettings :exec
-- Crea la fila de la sucursal con los valores de fábrica si todavía no existe. Así los cambios de abajo son siempre un
-- UPDATE, y dos personas que guardan por primera vez a la vez no chocan.
INSERT INTO branch_settings (company_id, branch_id, updated_by)
VALUES ($1, $2, $3)
ON CONFLICT (branch_id) DO NOTHING;

-- name: SaveBranchOrderingSettings :execrows
-- Guarda corte, minutos, días y WhatsApp si nadie guardó después de la versión que leyó la pantalla; 0 filas si alguien lo hizo.
-- La fila queda con candado hasta el final de la transacción: otro guardado espera y después ve la versión nueva.
UPDATE branch_settings
SET online_cutoff_time = sqlc.narg(online_cutoff_time), prep_minutes = sqlc.arg(prep_minutes),
    max_days_ahead = sqlc.arg(max_days_ahead), whatsapp_phone = sqlc.narg(whatsapp_phone), online_version = online_version + 1,
    updated_at = now(), updated_by = sqlc.narg(updated_by)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND online_version = sqlc.arg(read_version);

-- name: ArchiveOtherTransferAccount :exec
-- Archiva la cuenta vigente de la sucursal si no es exactamente esta (con valores nulos, siempre: se quita).
UPDATE branch_transfer_accounts
SET archived_at = now(), updated_at = now(), archived_by = sqlc.narg(actor)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND archived_at IS NULL
  AND (bank_name, holder_name, clabe::text)
    IS DISTINCT FROM (sqlc.narg(bank_name)::text, sqlc.narg(holder_name)::text, sqlc.narg(clabe)::text);

-- name: AddTransferAccount :exec
-- Pone la cuenta de la sucursal. Si la vigente ya es esta (ArchiveOtherTransferAccount no la archivó), no hace nada.
INSERT INTO branch_transfer_accounts (company_id, branch_id, bank_name, holder_name, clabe, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (branch_id) WHERE archived_at IS NULL DO NOTHING;

-- name: SetOnlineOrdersPaused :exec
-- Pausa o reanuda los pedidos en línea. No cambia la versión de la configuración.
UPDATE branch_settings
SET online_orders_paused = sqlc.arg(paused), updated_at = now(), updated_by = sqlc.narg(updated_by)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id)
  AND online_orders_paused <> sqlc.arg(paused);

-- name: ListServiceHours :many
-- Los horarios vigentes de una sucursal, por día, modalidad (primero para recoger) y hora.
SELECT weekday, service_mode, starts_at, ends_at, slot_minutes
FROM service_hours
WHERE company_id = $1 AND branch_id = $2 AND archived_at IS NULL
ORDER BY weekday, service_mode DESC, starts_at;

-- name: ArchiveServiceHours :exec
-- Archiva los horarios vigentes de una sucursal, para guardar los nuevos.
UPDATE service_hours SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND branch_id = $2 AND archived_at IS NULL;

-- name: AddServiceHours :exec
INSERT INTO service_hours (company_id, branch_id, weekday, service_mode, starts_at, ends_at, slot_minutes, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListPaymentOptions :many
-- Las formas de pago que acepta una sucursal, por modalidad (primero para recoger).
SELECT service_mode, method, timing
FROM branch_payment_options
WHERE company_id = $1 AND branch_id = $2 AND archived_at IS NULL
ORDER BY service_mode DESC, method, timing;

-- name: ArchivePaymentOptions :exec
-- Archiva todas las formas de pago de una sucursal; después se reactivan las que se siguen aceptando.
UPDATE branch_payment_options SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND branch_id = $2 AND archived_at IS NULL;

-- name: AddPaymentOption :exec
-- Agrega una forma de pago, o reactiva la que ya estaba.
INSERT INTO branch_payment_options (company_id, branch_id, service_mode, method, timing, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (branch_id, service_mode, method, timing) DO UPDATE SET archived_at = NULL, updated_at = now();

-- name: ListClosedDays :many
-- Los días cerrados de una sucursal desde un día de operación, en orden.
SELECT day, reason
FROM closed_days
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND archived_at IS NULL
  AND day >= sqlc.arg(from_day)::date
ORDER BY day;

-- name: CloseDay :exec
-- Cierra un día; si ya estaba cerrado cambia el motivo, y si se había vuelto a abrir lo cierra otra vez.
INSERT INTO closed_days (company_id, branch_id, day, reason, created_by, updated_by)
VALUES (sqlc.arg(company_id), sqlc.arg(branch_id), sqlc.arg(day), sqlc.narg(reason), sqlc.narg(actor), sqlc.narg(actor))
ON CONFLICT (branch_id, day) DO UPDATE SET reason = EXCLUDED.reason, archived_at = NULL, updated_at = now(),
  updated_by = EXCLUDED.updated_by;

-- name: ReopenDay :execrows
-- Vuelve a abrir un día cerrado; 0 filas si no estaba cerrado.
UPDATE closed_days SET archived_at = now(), updated_at = now(), updated_by = sqlc.narg(actor)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND day = sqlc.arg(day) AND archived_at IS NULL;
