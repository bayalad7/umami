-- El seguimiento del pedido por su enlace (CU-003, ADR-0033, sesión 1.4.6). Todas filtran por company_id además de RLS
-- (ADR-0011: doble candado), salvo OpenTracking, que es la puerta antes de saber la empresa.

-- name: OpenTracking :one
-- La empresa, la sucursal y la orden de la huella de un enlace (función SECURITY DEFINER de la migración 00018); sin fila
-- (pgx.ErrNoRows) si no existe. La usa la página de seguimiento, que no tiene sesión.
SELECT t.company_id::uuid AS company_id, t.branch_id::uuid AS branch_id, t.order_id::uuid AS order_id
FROM open_tracking(sqlc.arg(token_hash)::text) t;

-- name: GetTrackedOrder :one
-- La orden sin los datos de la persona: nombre, teléfono, domicilio y notas no se leen.
SELECT folio, status, version, service_mode, delivery_date, scheduled_for, payment_method, payment_timing, currency,
  items_total_cents, delivery_fee_cents, total_cents, created_at
FROM orders
WHERE company_id = $1 AND branch_id = $2 AND id = $3;

-- name: GetTrackedBranch :one
-- La sucursal que prepara la orden: su marca, cómo escribirle, su reloj y su cuenta vigente para transferir. Una sucursal
-- archivada también sale: el cliente todavía puede tener un pedido ahí.
SELECT c.name AS company_name, c.logo_url, c.brand_color, b.name, b.slug, b.address, b.phone, b.timezone,
  b.business_day_starts_at, b.archived_at, s.whatsapp_phone, a.bank_name, a.holder_name, a.clabe
FROM branches b
JOIN companies c ON c.id = b.company_id
LEFT JOIN branch_settings s ON s.company_id = b.company_id AND s.branch_id = b.id
LEFT JOIN branch_transfer_accounts a ON a.company_id = b.company_id AND a.branch_id = b.id AND a.archived_at IS NULL
WHERE b.company_id = $1 AND b.id = $2;
