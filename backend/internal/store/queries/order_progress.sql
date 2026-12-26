-- Atender los pedidos (ADR-0035, sesión 1.5.2): leer cómo van, cambiarlos y dejar su bitácora. Todas filtran por company_id y
-- branch_id además de RLS (ADR-0011: doble candado).

-- name: LockOrder :one
-- Toma el candado de una orden hasta el final de la transacción: si dos personas la atienden a la vez, la segunda espera aquí y
-- después lee cómo la dejó la primera. Sin fila (pgx.ErrNoRows) si no es de la sucursal.
SELECT id FROM orders WHERE company_id = $1 AND branch_id = $2 AND id = $3 FOR UPDATE;

-- name: ListOrderProgress :many
-- Cómo van unas órdenes: su estado, el de su cocina y el de su entrega. Hasta la 2.3 todos los artículos avanzan juntos, así que
-- el primero dice cómo van todos.
SELECT o.id, o.folio, o.channel, o.status, o.version, o.service_mode, o.payment_method, o.payment_timing, o.items_total_cents,
  o.delivery_fee_cents, o.promised_from, o.promised_to, o.taken_by, o.confirmed_at, o.released_at, o.closed_at, o.ended_at,
  o.ended_by, o.reason, i.status AS kitchen_status, i.sent_at, i.started_at, i.ready_at, i.delivered_at,
  d.id AS delivery_id, d.status AS delivery_status, d.attempts, d.requested_at, d.out_at, d.failure_reason
FROM orders o
LEFT JOIN order_items i ON i.company_id = o.company_id AND i.branch_id = o.branch_id AND i.order_id = o.id AND i.seq = 1
LEFT JOIN deliveries d ON d.company_id = o.company_id AND d.branch_id = o.branch_id AND d.order_id = o.id
WHERE o.company_id = sqlc.arg(company_id) AND o.branch_id = sqlc.arg(branch_id) AND o.id = ANY(sqlc.arg(order_ids)::uuid[]);

-- name: ListOrderPayments :many
-- Los pagos de unas órdenes, del más viejo al más nuevo.
SELECT id, order_id, kind, method, status, amount_cents, delivery_fee_cents, received_from, confirmed_by, confirmed_at,
  last_checked_by, last_checked_at, created_at
FROM payments
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND order_id = ANY(sqlc.arg(order_ids)::uuid[])
ORDER BY id;

-- name: SaveOrderProgress :execrows
-- Guarda cómo queda una orden. Solo si sigue en la versión que se leyó: con el candado de LockOrder siempre lo está, y esto lo
-- comprueba.
UPDATE orders
SET status = sqlc.arg(status), version = version + 1, payment_method = sqlc.arg(payment_method), payment_timing = sqlc.arg(payment_timing),
  promised_from = sqlc.narg(promised_from), promised_to = sqlc.narg(promised_to), taken_by = sqlc.narg(taken_by),
  confirmed_at = sqlc.narg(confirmed_at), released_at = sqlc.narg(released_at), closed_at = sqlc.narg(closed_at),
  ended_at = sqlc.narg(ended_at), ended_by = sqlc.narg(ended_by), reason = sqlc.narg(reason), updated_at = sqlc.arg(now)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND id = sqlc.arg(id) AND version = sqlc.arg(version);

-- name: SaveOrderItemsProgress :exec
-- Avanza todos los artículos de una orden a la vez.
UPDATE order_items
SET status = sqlc.arg(status), sent_at = sqlc.narg(sent_at), started_at = sqlc.narg(started_at), ready_at = sqlc.narg(ready_at),
  delivered_at = sqlc.narg(delivered_at), version = version + 1, updated_at = sqlc.arg(now)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND order_id = sqlc.arg(order_id);

-- name: SaveDeliveryProgress :exec
UPDATE deliveries
SET status = sqlc.arg(status), attempts = sqlc.arg(attempts), requested_at = sqlc.narg(requested_at), out_at = sqlc.narg(out_at),
  delivered_at = sqlc.narg(delivered_at), failure_reason = sqlc.narg(failure_reason), updated_at = sqlc.arg(now)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND id = sqlc.arg(id);

-- name: AddPayment :exec
-- Un pago nuevo, en la moneda de su orden.
INSERT INTO payments (id, company_id, branch_id, order_id, kind, method, status, currency, amount_cents, delivery_fee_cents,
  received_from, confirmed_by, confirmed_at, created_at, updated_at)
SELECT sqlc.arg(id), o.company_id, o.branch_id, o.id, sqlc.arg(kind), sqlc.arg(method), sqlc.arg(status), o.currency,
  sqlc.arg(amount_cents), sqlc.arg(delivery_fee_cents), sqlc.arg(received_from), sqlc.narg(confirmed_by), sqlc.narg(confirmed_at),
  sqlc.arg(created_at), sqlc.arg(created_at)
FROM orders o
WHERE o.company_id = sqlc.arg(company_id) AND o.branch_id = sqlc.arg(branch_id) AND o.id = sqlc.arg(order_id);

-- name: SavePayment :exec
-- Cambia el estado de un pago. Su importe, su forma y de quién vino no cambian nunca.
UPDATE payments
SET status = sqlc.arg(status), confirmed_by = sqlc.narg(confirmed_by), confirmed_at = sqlc.narg(confirmed_at),
  last_checked_by = sqlc.narg(last_checked_by), last_checked_at = sqlc.narg(last_checked_at), updated_at = sqlc.arg(now)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND id = sqlc.arg(id);

-- name: AddAuditEntry :exec
INSERT INTO audit_log (company_id, branch_id, actor_id, device_id, action, entity_type, entity_id, before, after, reason, approval_id,
  authorized_by, request_id, occurred_at)
VALUES (sqlc.arg(company_id), sqlc.narg(branch_id), sqlc.narg(actor_id), sqlc.narg(device_id), sqlc.arg(action), sqlc.arg(entity_type),
  sqlc.arg(entity_id), sqlc.arg(before), sqlc.arg(after), sqlc.narg(reason), sqlc.narg(approval_id), sqlc.narg(authorized_by),
  sqlc.narg(request_id), sqlc.arg(occurred_at));

-- name: ListLiveOrderIDs :many
-- Los pedidos que siguen vivos, sean para el día que sean, del más nuevo al más viejo. before_id es el último de la página anterior.
SELECT id FROM orders
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND status IN ('received', 'open')
  AND (sqlc.narg(before_id)::uuid IS NULL OR id < sqlc.narg(before_id))
ORDER BY id DESC
LIMIT sqlc.arg(max_rows);

-- name: ListOrderIDsOnDay :many
-- Todos los que se entregan un día de operación, en cualquier estado, del más nuevo al más viejo.
SELECT id FROM orders
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND delivery_date = sqlc.arg(delivery_date)
  AND (sqlc.narg(before_id)::uuid IS NULL OR id < sqlc.narg(before_id))
ORDER BY id DESC
LIMIT sqlc.arg(max_rows);

-- name: ListStaffOrders :many
-- Lo que el personal ve de unas órdenes además de cómo van: quién pide, a dónde va y la hora que se propone. Trae datos personales.
SELECT o.id, o.created_at, o.delivery_date, o.scheduled_for, o.customer_name, o.customer_phone, o.notes, o.currency, o.total_cents,
  b.timezone, s.prep_minutes, d.address_text, d.address_references, d.address_lat, d.address_lng,
  d.distance_m, d.charged_km, d.rate_kind
FROM orders o
JOIN branches b ON b.company_id = o.company_id AND b.id = o.branch_id
LEFT JOIN branch_settings s ON s.company_id = o.company_id AND s.branch_id = o.branch_id
LEFT JOIN deliveries d ON d.company_id = o.company_id AND d.branch_id = o.branch_id AND d.order_id = o.id
WHERE o.company_id = sqlc.arg(company_id) AND o.branch_id = sqlc.arg(branch_id) AND o.id = ANY(sqlc.arg(order_ids)::uuid[]);

-- name: ListUserNames :many
-- Los nombres de unas personas, para «quién atendió» y «quién confirmó».
SELECT id, name FROM users WHERE id = ANY(sqlc.arg(user_ids)::uuid[]);
