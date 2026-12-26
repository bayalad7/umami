-- Las órdenes (ADR-0030, sesión 1.4.3). Todas filtran por company_id además de RLS (ADR-0011: doble candado).

-- name: NextFolio :one
-- Toma el siguiente número de folio de la sucursal ese día. La fila queda con candado hasta el final de la transacción:
-- dos órdenes a la vez reciben números distintos, y si la transacción se deshace el número no se gasta.
INSERT INTO folio_counters (company_id, branch_id, business_date, kind, last_value)
VALUES ($1, $2, $3, 'order', 1)
ON CONFLICT (branch_id, business_date, kind) DO UPDATE SET last_value = folio_counters.last_value + 1, updated_at = now()
RETURNING last_value;

-- name: CreateOnlineOrder :one
-- Una orden de la web, recién recibida. Si la llave ya se usó en la sucursal, falla con 23505 en orders_idempotency_key; si el
-- enlace de seguimiento ya es de otra orden, en orders_tracking_token_key.
INSERT INTO orders (company_id, branch_id, folio, business_date, delivery_date, channel, service_mode, status, scheduled_for,
  payment_method, payment_timing, customer_name, customer_phone, customer_phone_key, notes, currency, items_total_cents,
  delivery_fee_cents, total_cents, menu_version, idempotency_key, request_hash, tracking_token_hash, created_at, updated_at)
VALUES (sqlc.arg(company_id), sqlc.arg(branch_id), sqlc.arg(folio), sqlc.arg(business_date), sqlc.arg(delivery_date), 'web',
  sqlc.arg(service_mode), 'received', sqlc.narg(scheduled_for), sqlc.arg(payment_method), sqlc.arg(payment_timing),
  sqlc.arg(customer_name), sqlc.arg(customer_phone), sqlc.arg(customer_phone_key), sqlc.narg(notes), sqlc.arg(currency),
  sqlc.arg(items_total_cents), sqlc.narg(delivery_fee_cents), sqlc.arg(total_cents), sqlc.arg(menu_version),
  sqlc.arg(idempotency_key), sqlc.arg(request_hash), sqlc.arg(tracking_token_hash), sqlc.arg(created_at), sqlc.arg(created_at))
RETURNING id;

-- name: CreateDelivery :exec
-- A dónde va, y de dónde salió su envío si se pudo calcular.
INSERT INTO deliveries (company_id, branch_id, order_id, address_text, address_references, address_lat, address_lng,
  distance_m, charged_km, rate_kind)
VALUES (sqlc.arg(company_id), sqlc.arg(branch_id), sqlc.arg(order_id), sqlc.arg(address_text), sqlc.narg(address_references),
  sqlc.narg(address_lat)::float8, sqlc.narg(address_lng)::float8, sqlc.narg(distance_m), sqlc.narg(charged_km),
  sqlc.narg(rate_kind));

-- name: AddOrderItem :one
-- Un artículo sin enviar a cocina (draft), con los datos fiscales que tiene hoy el perfil de su producto.
INSERT INTO order_items (company_id, branch_id, order_id, seq, product_id, variant_id, product_name, variant_name, quantity,
  unit_price_cents, line_total_cents, price_rule_id, tax_object_code, tax_included, notes, status)
SELECT p.company_id, sqlc.arg(branch_id), sqlc.arg(order_id), sqlc.arg(seq), p.id, sqlc.arg(variant_id),
  sqlc.arg(product_name), sqlc.arg(variant_name), sqlc.arg(quantity), sqlc.arg(unit_price_cents),
  sqlc.arg(line_total_cents), sqlc.arg(price_rule_id), t.tax_object_code, t.included_in_price, sqlc.narg(notes), 'draft'
FROM products p
JOIN tax_profiles t ON t.company_id = p.company_id AND t.id = p.tax_profile_id
WHERE p.company_id = sqlc.arg(company_id) AND p.id = sqlc.arg(product_id)
RETURNING id;

-- name: AddOrderItemOption :exec
INSERT INTO order_item_options (company_id, branch_id, order_item_id, group_id, option_id, seq, group_name, option_name,
  quantity, price_delta_cents)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: CopyOrderItemTaxes :exec
-- Copia al artículo los impuestos vigentes del perfil de su producto, en su orden de cálculo.
INSERT INTO order_item_taxes (company_id, branch_id, order_item_id, tax_code, factor_type, rate_micros, seq)
SELECT i.company_id, i.branch_id, i.id, l.tax_code, l.factor_type, l.rate_micros,
  row_number() OVER (ORDER BY l.sort, l.tax_code)
FROM order_items i
JOIN products p ON p.company_id = i.company_id AND p.id = i.product_id
JOIN tax_profile_lines l ON l.company_id = p.company_id AND l.profile_id = p.tax_profile_id AND l.archived_at IS NULL
WHERE i.company_id = sqlc.arg(company_id) AND i.branch_id = sqlc.arg(branch_id) AND i.id = sqlc.arg(order_item_id);

-- name: GetOrderByKey :one
-- La orden que creó una llave de idempotencia en la sucursal; pgx.ErrNoRows si ninguna.
SELECT id, folio, status, service_mode, scheduled_for, payment_method, payment_timing, notes, currency, items_total_cents,
  delivery_fee_cents, total_cents, request_hash, created_at
FROM orders
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND idempotency_key = sqlc.arg(idempotency_key)::text;

-- name: ListOrderItems :many
-- Los artículos de unas órdenes, por orden y en su orden.
SELECT id, order_id, product_name, variant_name, quantity, unit_price_cents, line_total_cents, notes
FROM order_items
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND order_id = ANY(sqlc.arg(order_ids)::uuid[])
ORDER BY order_id, seq;

-- name: ListOrderItemOptions :many
-- Las opciones de todos los artículos de unas órdenes, por artículo y en su orden.
SELECT o.order_item_id, o.group_name, o.option_name, o.quantity
FROM order_item_options o
JOIN order_items i ON i.company_id = o.company_id AND i.id = o.order_item_id
WHERE i.company_id = sqlc.arg(company_id) AND i.branch_id = sqlc.arg(branch_id) AND i.order_id = ANY(sqlc.arg(order_ids)::uuid[])
ORDER BY i.order_id, i.seq, o.seq;
