-- name: CreateTaxProfile :one
-- Crea un perfil de impuesto de la empresa («IVA 16 %»), con su clave de c_ObjetoImp. Sus impuestos se agregan con
-- AddTaxProfileLine.
INSERT INTO tax_profiles (company_id, name, tax_object_code, included_in_price, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: AddTaxProfileLine :one
-- Agrega un impuesto trasladado a un perfil: impuesto (c_Impuesto), tipo de factor (c_TipoFactor) y, si no es Exento,
-- el renglón de c_TasaOCuota y su valor en millonésimas. Antes de guardar se revisa con catalog.ValidateTaxProfile.
INSERT INTO tax_profile_lines (company_id, profile_id, tax_code, factor_type, tax_rate_id, rate_micros, sort, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: ListTaxRates :many
-- El catálogo c_TasaOCuota vigente (global, sin empresa).
SELECT id, tax_code, label, factor_type, is_range, min_micros, max_micros, allows_transfer, allows_withholding
FROM tax_rates
WHERE valid_to IS NULL OR valid_to >= current_date
ORDER BY id;

-- name: ListTaxProfileLines :many
-- Los impuestos vigentes de los perfiles de la empresa, en su orden de cálculo.
SELECT l.profile_id, l.tax_code, l.factor_type, l.tax_rate_id, l.rate_micros, l.sort
FROM tax_profile_lines l
WHERE l.company_id = $1 AND l.archived_at IS NULL
ORDER BY l.profile_id, l.sort, l.tax_code;

-- name: CreateCategory :one
-- Crea una sección del menú de la empresa.
INSERT INTO categories (company_id, name, sort, created_by)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: CreateProduct :one
-- Crea un producto del menú de la empresa, en una sección y con un perfil de impuesto de la misma empresa.
INSERT INTO products (company_id, category_id, name, description, station_kind, tax_profile_id, sort, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: CreateVariant :one
-- Agrega una presentación a un producto.
INSERT INTO variants (company_id, product_id, name, unit, sort, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: CreateOptionGroup :one
-- Agrega una pregunta a un producto, todavía sin opción por omisión (se pone con SetGroupDefault, después de crear
-- sus opciones).
INSERT INTO option_groups (company_id, product_id, name, min, max, allow_repeats, sort, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: CreateOption :one
-- Agrega una respuesta a un grupo, con su recargo (0 si no cambia el precio).
INSERT INTO options (company_id, group_id, name, price_delta_cents, sort, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: SetGroupDefault :execrows
-- Pone (o quita, con NULL) la opción por omisión de un grupo. La llave compuesta exige que sea del mismo grupo.
UPDATE option_groups
SET default_option_id = $3, updated_at = now()
WHERE company_id = $1 AND id = $2;

-- name: ApplyGroupToVariant :exec
-- Hace que un grupo se pregunte en una presentación (si un grupo no tiene ninguna, aplica a todas). Si ya se había
-- quitado, lo reactiva.
INSERT INTO option_group_variants (company_id, product_id, group_id, variant_id, created_by)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (group_id, variant_id) DO UPDATE SET archived_at = NULL, updated_at = now();

-- name: CreatePriceRule :one
-- Crea una regla de precio de un producto; variant_id nulo = cualquier presentación. Sus condiciones se agregan con
-- AddRuleCondition en la misma transacción y ya no cambian (para cambiarlas, se desactiva y se crea otra).
INSERT INTO price_rules (company_id, product_id, variant_id, price_cents, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: AddRuleCondition :exec
-- Agrega una condición a una regla: includes con option_id, o count / count_at_least con n.
INSERT INTO price_rule_conditions (company_id, product_id, rule_id, group_id, kind, option_id, n, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: DeactivateRule :execrows
-- Desactiva una regla (deja de usarse al calcular). Los artículos ya pedidos con ella la conservan.
UPDATE price_rules
SET active = false, updated_at = now()
WHERE company_id = $1 AND id = $2 AND active;

-- name: CreateStation :one
-- Crea una estación de una sucursal (barra fría, cocina caliente, barra de bebidas).
INSERT INTO stations (company_id, branch_id, name, kind, late_enabled, late_after_minutes, sort, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: SetBranchProduct :exec
-- Ajusta un producto en una sucursal: si lo vende y en qué estación se prepara (NULL = la de su tipo).
INSERT INTO branch_products (company_id, branch_id, product_id, enabled, station_id, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (branch_id, product_id) DO UPDATE
SET enabled = excluded.enabled, station_id = excluded.station_id, updated_at = now();

-- name: SetBranchPriceOverride :exec
-- Pone otro precio para una regla en una sucursal (o lo cambia, o lo reactiva si se había quitado).
INSERT INTO branch_price_overrides (company_id, branch_id, rule_id, price_cents, created_by)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (branch_id, rule_id) DO UPDATE
SET price_cents = excluded.price_cents, archived_at = NULL, updated_at = now();

-- name: BlockAvailability :one
-- Marca un producto o una opción como agotados en una sucursal desde un día de entrega (to_date nulo = hasta que se
-- reactive). Exactamente uno de product_id y option_id.
INSERT INTO availability_blocks (company_id, branch_id, product_id, option_id, from_date, to_date, reason, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: AssignDeviceStation :exec
-- Hace que una pantalla muestre una estación de su misma sucursal (o lo reactiva).
INSERT INTO device_stations (company_id, branch_id, device_id, station_id, created_by)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (device_id, station_id) DO UPDATE SET archived_at = NULL, updated_at = now();

-- name: CreateMenuSnapshot :one
-- Guarda una versión del menú completo. version es la siguiente de la empresa: quien llama tiene que haber tomado antes
-- el candado del menú de la empresa (LockCompanyMenu), o dos guardados a la vez tomarían el mismo número (P-059).
INSERT INTO menu_snapshots (company_id, version, format, data, label, published_by)
VALUES ($1, (SELECT coalesce(max(version), 0) + 1 FROM menu_snapshots WHERE company_id = $1), $2, $3, $4, $5)
RETURNING id, version;

-- name: LockCompanyMenu :exec
-- Candado de los cambios del menú de una empresa, hasta que termine la transacción (P-059): dos guardados a la vez se
-- forman en fila en vez de tomar el mismo número de versión. pg_advisory_xact_lock recibe un número; hashtextextended
-- convierte el texto «menu:<empresa>» en uno de 64 bits.
SELECT pg_advisory_xact_lock(hashtextextended('menu:' || sqlc.arg(company_id)::uuid::text, 0));

-- name: CountProducts :one
-- Cuántos productos tiene la empresa, archivados incluidos. La importación se niega si hay alguno: importar sobre un
-- menú que ya existe lo duplicaría.
SELECT count(*) FROM products WHERE company_id = $1;

-- name: ListMenuProducts :many
-- Los productos vigentes del menú de la empresa, en el orden del menú. Un producto de una sección archivada tampoco
-- está vigente: archivar «Micheladas» quita todas las micheladas.
SELECT p.id, p.name, p.active, p.category_id, p.description, p.image_url, p.sort
FROM products p
JOIN categories c ON c.company_id = p.company_id AND c.id = p.category_id
WHERE p.company_id = $1 AND p.archived_at IS NULL AND c.archived_at IS NULL
ORDER BY c.sort, c.name, p.sort, p.name;

-- name: ListMenuVariants :many
-- Las presentaciones vigentes de todos los productos de la empresa.
SELECT id, product_id, name, unit
FROM variants
WHERE company_id = $1 AND archived_at IS NULL
ORDER BY product_id, sort, name;

-- name: ListMenuGroups :many
-- Las preguntas vigentes de todos los productos de la empresa.
SELECT id, product_id, name, min, max, default_option_id, allow_repeats
FROM option_groups
WHERE company_id = $1 AND archived_at IS NULL
ORDER BY product_id, sort, name;

-- name: ListMenuOptions :many
-- Las respuestas vigentes de todos los grupos de la empresa.
SELECT id, group_id, name, price_delta_cents
FROM options
WHERE company_id = $1 AND archived_at IS NULL
ORDER BY group_id, sort, name;

-- name: ListMenuGroupVariants :many
-- A qué presentaciones aplica cada grupo (solo las vigentes).
SELECT group_id, variant_id
FROM option_group_variants
WHERE company_id = $1 AND archived_at IS NULL;

-- name: ListMenuRules :many
-- Las reglas de precio activas de la empresa.
SELECT id, product_id, variant_id, price_cents
FROM price_rules
WHERE company_id = $1 AND active
ORDER BY product_id, id;

-- name: ListMenuConditions :many
-- Las condiciones de las reglas activas de la empresa.
SELECT c.rule_id, c.group_id, c.kind, c.option_id, c.n
FROM price_rule_conditions c
JOIN price_rules r ON r.company_id = c.company_id AND r.id = c.rule_id
WHERE c.company_id = $1 AND r.active
ORDER BY c.rule_id, c.id;

-- name: ListBranchDisabledProducts :many
-- Los productos que una sucursal no vende.
SELECT product_id
FROM branch_products
WHERE company_id = $1 AND branch_id = $2 AND NOT enabled;

-- name: ListBranchPriceOverrides :many
-- Los precios propios vigentes de una sucursal, por regla.
SELECT rule_id, price_cents
FROM branch_price_overrides
WHERE company_id = $1 AND branch_id = $2 AND archived_at IS NULL;

-- name: ListMenuCategories :many
-- Las secciones vigentes del menú de la empresa, en su orden.
SELECT id, name
FROM categories
WHERE company_id = $1 AND archived_at IS NULL
ORDER BY sort, name;

-- name: ListBranchProductSorts :many
-- El orden propio de los productos en una sucursal (los que lo tienen).
SELECT product_id, sort
FROM branch_products
WHERE company_id = $1 AND branch_id = $2 AND sort IS NOT NULL;

-- name: ListAvailabilityBlocksOn :many
-- Lo agotado en una sucursal un día de entrega: los bloqueos vigentes que cubren ese día (P-058, CU-011).
SELECT product_id, option_id
FROM availability_blocks
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND archived_at IS NULL
  AND from_date <= sqlc.arg(day)::date AND (to_date IS NULL OR to_date >= sqlc.arg(day)::date);

-- name: LatestMenuVersion :one
-- El número de la versión más reciente del menú de la empresa; 0 si todavía no guarda ninguna.
SELECT coalesce(max(version), 0)::integer AS version
FROM menu_snapshots
WHERE company_id = $1;

-- name: ListTaxProfiles :many
-- Los perfiles de impuestos vigentes de la empresa, por nombre.
SELECT id, name, tax_object_code, included_in_price
FROM tax_profiles
WHERE company_id = $1 AND archived_at IS NULL
ORDER BY name;
