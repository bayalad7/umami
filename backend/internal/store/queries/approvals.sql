-- name: CreateGrantedApproval :one
-- Una autorización en modo local: nace aprobada, con la huella de su token.
INSERT INTO approvals (company_id, branch_id, action, subject_type, subject_id, amount_cents, mode, status, requested_by,
  requested_session_id, decided_by, reason, token_hash, token_expires_at, decided_at, created_at)
VALUES (sqlc.arg(company_id), sqlc.arg(branch_id), sqlc.arg(action), sqlc.narg(subject_type), sqlc.narg(subject_id),
  sqlc.narg(amount_cents), 'local', 'granted', sqlc.arg(requested_by), sqlc.arg(requested_session_id), sqlc.arg(decided_by),
  sqlc.narg(reason), sqlc.arg(token_hash), sqlc.arg(token_expires_at), sqlc.arg(now), sqlc.arg(now))
RETURNING id;

-- name: ConsumeApproval :one
-- Usa el token de una autorización: solo cambia la fila si es de esa acción, ese objetivo, esa sucursal y esa sesión,
-- el importe no pasa del autorizado, no venció y no se usó. Una sola sentencia: dos peticiones a la vez no lo usan dos
-- veces. Va en la misma transacción que la acción delicada. Devuelve quién autorizó; sin fila si el token no sirve.
UPDATE approvals SET status = 'used', used_at = sqlc.arg(now)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND token_hash = sqlc.arg(token_hash)
  AND status = 'granted' AND token_expires_at > sqlc.arg(now) AND requested_session_id = sqlc.arg(session_id)
  AND action = sqlc.arg(action)
  AND subject_type IS NOT DISTINCT FROM sqlc.narg(subject_type)::text
  AND subject_id IS NOT DISTINCT FROM sqlc.narg(subject_id)::uuid
  AND ((amount_cents IS NULL AND sqlc.narg(amount_cents)::bigint IS NULL) OR sqlc.narg(amount_cents)::bigint <= amount_cents)
RETURNING id, decided_by;

-- name: ListApprovals :many
-- Las autorizaciones de una sucursal con ese estado, de la más antigua a la más nueva, con los nombres de quién pidió y
-- quién decidió (GET …/approvals). El vencimiento se calcula al leer (AU5 y AU7 de estados.md): una aprobada cuyo token
-- pasó sus 2 minutos, o una pendiente que pasó su caducidad, se ve como expired aunque la columna no haya cambiado.
SELECT a.id, a.branch_id, a.action, a.subject_type, a.subject_id, a.amount_cents,
  (CASE
    WHEN a.status = 'granted' AND a.token_expires_at <= sqlc.arg(now)::timestamptz THEN 'expired'
    WHEN a.status = 'pending' AND a.expires_at <= sqlc.arg(now)::timestamptz THEN 'expired'
    ELSE a.status
  END)::text AS status,
  a.reason, a.created_at, a.expires_at, a.decided_at, a.used_at, a.requested_by, r.name AS requested_by_name, a.decided_by,
  d.name AS decided_by_name
FROM approvals a
JOIN users r ON r.id = a.requested_by
LEFT JOIN users d ON d.id = a.decided_by
WHERE a.company_id = sqlc.arg(company_id) AND a.branch_id = sqlc.arg(branch_id)
  AND (CASE
    WHEN a.status = 'granted' AND a.token_expires_at <= sqlc.arg(now)::timestamptz THEN 'expired'
    WHEN a.status = 'pending' AND a.expires_at <= sqlc.arg(now)::timestamptz THEN 'expired'
    ELSE a.status
  END) = sqlc.arg(status)::text
ORDER BY a.created_at, a.id;
