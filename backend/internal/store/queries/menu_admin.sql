-- Consultas del editor del menú (sesión 1.3.2, contrato 0.6.0, CU-022). Todas corren dentro de InCompany, y las que
-- cambian algo, después de LockCompanyMenu: cada cambio del menú guarda una versión (P-059).

-- ---------------------------------------------------------------------------------------------------------------
-- Leer
-- ---------------------------------------------------------------------------------------------------------------

-- name: ListAdminCategories :many
-- Las secciones de la empresa en su orden; con include_archived, también las archivadas (al final).
SELECT id, name, sort, archived_at
FROM categories
WHERE company_id = sqlc.arg(company_id) AND (sqlc.arg(include_archived)::boolean OR archived_at IS NULL)
ORDER BY archived_at IS NOT NULL, sort, name;

-- name: ListAdminProducts :many
-- Los productos de la empresa para el editor, ordenados por sección y por su posición; con include_archived, también
-- los archivados.
SELECT p.id, p.category_id, p.name, p.description, p.station_kind, p.tax_profile_id, p.image_url, p.active, p.sort,
       p.archived_at, p.updated_at
FROM products p
JOIN categories c ON c.company_id = p.company_id AND c.id = p.category_id
WHERE p.company_id = sqlc.arg(company_id) AND (sqlc.arg(include_archived)::boolean OR p.archived_at IS NULL)
ORDER BY c.archived_at IS NOT NULL, c.sort, c.name, p.sort, p.name;

-- name: GetAdminProduct :one
-- Un producto de la empresa, archivado o no; pgx.ErrNoRows si no existe o es de otra empresa.
SELECT id, category_id, name, description, station_kind, tax_profile_id, image_url, active, sort, archived_at, updated_at
FROM products
WHERE company_id = $1 AND id = $2;

-- name: LockAdminProduct :one
-- El producto bloqueado hasta el fin de la transacción (FOR UPDATE): para comparar If-Match y guardarlo sin que otro
-- guardado se meta en medio.
SELECT updated_at, archived_at
FROM products
WHERE company_id = $1 AND id = $2
FOR UPDATE;

-- name: ListProductRules :many
-- Todas las reglas de un producto, activas e inactivas (la historia que necesita el plan de un guardado).
SELECT id, variant_id, price_cents, active
FROM price_rules
WHERE company_id = $1 AND product_id = $2
ORDER BY id;

-- name: ListProductConditions :many
-- Las condiciones de todas las reglas de un producto.
SELECT rule_id, group_id, kind, option_id, n
FROM price_rule_conditions
WHERE company_id = $1 AND product_id = $2
ORDER BY rule_id, id;

-- name: ListAllBranchProducts :many
-- Los ajustes de producto de todas las sucursales abiertas de la empresa (para guardar una versión).
SELECT bp.branch_id, bp.product_id, bp.enabled, bp.station_id, bp.sort
FROM branch_products bp
JOIN branches b ON b.company_id = bp.company_id AND b.id = bp.branch_id
WHERE bp.company_id = $1 AND b.archived_at IS NULL
ORDER BY bp.branch_id, bp.product_id;

-- name: ListAllBranchOverrides :many
-- Los precios propios vigentes de todas las sucursales abiertas de la empresa, de reglas activas.
SELECT o.branch_id, o.rule_id, o.price_cents
FROM branch_price_overrides o
JOIN branches b ON b.company_id = o.company_id AND b.id = o.branch_id
JOIN price_rules r ON r.company_id = o.company_id AND r.id = o.rule_id
WHERE o.company_id = $1 AND o.archived_at IS NULL AND b.archived_at IS NULL AND r.active
ORDER BY o.branch_id, o.rule_id;

-- name: ListOpenBranchIDs :many
-- Las sucursales abiertas de la empresa.
SELECT id FROM branches WHERE company_id = $1 AND archived_at IS NULL ORDER BY id;

-- ---------------------------------------------------------------------------------------------------------------
-- Guardar un producto completo
-- ---------------------------------------------------------------------------------------------------------------

-- name: InsertProduct :one
-- Crea un producto con el id que da el servidor.
INSERT INTO products (id, company_id, category_id, name, description, station_kind, tax_profile_id, image_url, active,
                      sort, created_by)
VALUES (sqlc.arg(id), sqlc.arg(company_id), sqlc.arg(category_id), sqlc.arg(name), sqlc.narg(description),
        sqlc.arg(station_kind), sqlc.arg(tax_profile_id), sqlc.narg(image_url), sqlc.arg(active), sqlc.arg(sort),
        sqlc.narg(created_by))
RETURNING updated_at;

-- name: UpdateProduct :one
-- Cambia los datos de un producto y marca el guardado (updated_at, que es su ETag). Solo lo regresa si estaba
-- archivado cuando unarchive es true (restaurar una versión): un guardado normal no saca a un producto del archivo,
-- para eso está …/unarchive.
UPDATE products
SET category_id = sqlc.arg(category_id), name = sqlc.arg(name), description = sqlc.narg(description),
    station_kind = sqlc.arg(station_kind), tax_profile_id = sqlc.arg(tax_profile_id), image_url = sqlc.narg(image_url),
    active = sqlc.arg(active), sort = sqlc.arg(sort),
    archived_at = CASE WHEN sqlc.arg(unarchive)::boolean THEN NULL ELSE archived_at END, updated_at = clock_timestamp()
WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id)
RETURNING updated_at;

-- name: SetProductArchived :one
-- Archiva un producto (archived = true) o lo regresa. Solo cambia si estaba en el estado contrario: sin fila
-- (pgx.ErrNoRows) si no existe o ya estaba así.
UPDATE products
SET archived_at = CASE WHEN sqlc.arg(archived)::boolean THEN clock_timestamp() END, updated_at = clock_timestamp()
WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id)
  AND (archived_at IS NULL) = sqlc.arg(archived)::boolean
RETURNING updated_at;

-- name: UpsertVariant :one
-- Crea una presentación con el id que da el cliente, o la actualiza (y la regresa si estaba archivada). Solo si es de
-- este producto: si el id es de otro, no devuelve fila (ID_IN_USE).
INSERT INTO variants (id, company_id, product_id, name, unit, sort, created_by)
VALUES (sqlc.arg(id), sqlc.arg(company_id), sqlc.arg(product_id), sqlc.arg(name), sqlc.arg(unit), sqlc.arg(sort),
        sqlc.narg(created_by))
ON CONFLICT (id) DO UPDATE
  SET name = EXCLUDED.name, unit = EXCLUDED.unit, sort = EXCLUDED.sort, archived_at = NULL, updated_at = now()
  WHERE variants.company_id = EXCLUDED.company_id AND variants.product_id = EXCLUDED.product_id
RETURNING id;

-- name: UpsertOptionGroup :one
-- Crea o actualiza un grupo de este producto, sin opción por omisión (se pone después con SetGroupDefault, cuando sus
-- opciones ya existen). Sin fila si el id es de otro producto (ID_IN_USE).
INSERT INTO option_groups (id, company_id, product_id, name, min, max, allow_repeats, sort, created_by)
VALUES (sqlc.arg(id), sqlc.arg(company_id), sqlc.arg(product_id), sqlc.arg(name), sqlc.arg(min), sqlc.arg(max),
        sqlc.arg(allow_repeats), sqlc.arg(sort), sqlc.narg(created_by))
ON CONFLICT (id) DO UPDATE
  SET name = EXCLUDED.name, min = EXCLUDED.min, max = EXCLUDED.max, allow_repeats = EXCLUDED.allow_repeats,
      sort = EXCLUDED.sort, default_option_id = NULL, archived_at = NULL, updated_at = now()
  WHERE option_groups.company_id = EXCLUDED.company_id AND option_groups.product_id = EXCLUDED.product_id
RETURNING id;

-- name: UpsertOption :one
-- Crea o actualiza una opción de este grupo. Sin fila si el id es de otro grupo (una opción no cambia de grupo:
-- ID_IN_USE).
INSERT INTO options (id, company_id, group_id, name, price_delta_cents, sort, created_by)
VALUES (sqlc.arg(id), sqlc.arg(company_id), sqlc.arg(group_id), sqlc.arg(name), sqlc.arg(price_delta_cents),
        sqlc.arg(sort), sqlc.narg(created_by))
ON CONFLICT (id) DO UPDATE
  SET name = EXCLUDED.name, price_delta_cents = EXCLUDED.price_delta_cents, sort = EXCLUDED.sort, archived_at = NULL,
      updated_at = now()
  WHERE options.company_id = EXCLUDED.company_id AND options.group_id = EXCLUDED.group_id
RETURNING id;

-- name: ArchiveVariants :exec
-- Archiva presentaciones de la empresa por id.
UPDATE variants SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND id = ANY(sqlc.arg(ids)::uuid[]) AND archived_at IS NULL;

-- name: ArchiveOptionGroups :exec
-- Archiva grupos de la empresa por id.
UPDATE option_groups SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND id = ANY(sqlc.arg(ids)::uuid[]) AND archived_at IS NULL;

-- name: ArchiveOptions :exec
-- Archiva opciones de la empresa por id.
UPDATE options SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND id = ANY(sqlc.arg(ids)::uuid[]) AND archived_at IS NULL;

-- name: TempRenameVariants :exec
-- Pone un nombre provisional («~» y su id, que no choca con ninguno) a presentaciones que cambian de nombre en este
-- guardado, para que dos puedan intercambiar sus nombres sin chocar con el índice de nombres únicos (P-080). El mismo
-- guardado les pone después su nombre definitivo, dentro de la misma transacción.
UPDATE variants SET name = '~' || id::text
WHERE company_id = $1 AND id = ANY(sqlc.arg(ids)::uuid[]) AND archived_at IS NULL;

-- name: TempRenameOptionGroups :exec
-- Lo mismo que TempRenameVariants, para grupos.
UPDATE option_groups SET name = '~' || id::text
WHERE company_id = $1 AND id = ANY(sqlc.arg(ids)::uuid[]) AND archived_at IS NULL;

-- name: TempRenameOptions :exec
-- Lo mismo que TempRenameVariants, para opciones.
UPDATE options SET name = '~' || id::text
WHERE company_id = $1 AND id = ANY(sqlc.arg(ids)::uuid[]) AND archived_at IS NULL;

-- name: ClearOtherKindBranchStations :exec
-- Cuando un producto cambia de tipo de estación (station_kind), las sucursales que le habían elegido una estación del
-- tipo anterior vuelven a la de siempre (station_id nulo): un ajuste nunca apunta a una estación de otro tipo, la misma
-- regla que revisa SetBranchProduct. Las que eligieron una del tipo nuevo se quedan con ella.
UPDATE branch_products bp SET station_id = NULL, updated_at = now()
FROM stations s
WHERE bp.company_id = $1 AND bp.product_id = $2 AND s.company_id = bp.company_id AND s.id = bp.station_id
  AND s.kind <> sqlc.arg(station_kind);

-- name: ArchiveProductGroupVariants :exec
-- Quita todas las presentaciones a las que aplican los grupos de un producto (el guardado las vuelve a poner con
-- ApplyGroupToVariant, que reactiva las que siguen).
UPDATE option_group_variants SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND product_id = $2 AND archived_at IS NULL;

-- name: InsertPriceRule :exec
-- Crea una regla con el id que da el cliente (o el plan, si reemplaza a otra). Sus condiciones van con
-- AddRuleCondition en la misma transacción.
INSERT INTO price_rules (id, company_id, product_id, variant_id, price_cents, created_by)
VALUES (sqlc.arg(id), sqlc.arg(company_id), sqlc.arg(product_id), sqlc.narg(variant_id), sqlc.arg(price_cents),
        sqlc.narg(created_by));

-- name: KeepPriceRule :execrows
-- Una regla que sigue igual de forma: toma el precio del documento y queda activa (si estaba inactiva, regresa).
UPDATE price_rules SET price_cents = $3, active = true, updated_at = now()
WHERE company_id = $1 AND id = $2;

-- name: MoveRuleOverrides :exec
-- Pasa los precios propios vigentes de cada sucursal de una regla reemplazada a la nueva.
INSERT INTO branch_price_overrides (company_id, branch_id, rule_id, price_cents, created_by)
SELECT o.company_id, o.branch_id, sqlc.arg(new_rule_id), o.price_cents, sqlc.narg(created_by)
FROM branch_price_overrides o
WHERE o.company_id = sqlc.arg(company_id) AND o.rule_id = sqlc.arg(old_rule_id) AND o.archived_at IS NULL
ON CONFLICT (branch_id, rule_id) DO UPDATE SET price_cents = EXCLUDED.price_cents, archived_at = NULL, updated_at = now();

-- name: ArchiveRuleOverrides :exec
-- Quita los precios propios de una regla (desactivada o reemplazada).
UPDATE branch_price_overrides SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND rule_id = $2 AND archived_at IS NULL;

-- ---------------------------------------------------------------------------------------------------------------
-- Secciones
-- ---------------------------------------------------------------------------------------------------------------

-- name: InsertCategoryAtEnd :one
-- Crea una sección al final del orden.
INSERT INTO categories (company_id, name, sort, created_by)
VALUES (sqlc.arg(company_id), sqlc.arg(name),
        (SELECT coalesce(max(sort) + 1, 0) FROM categories WHERE company_id = sqlc.arg(company_id) AND archived_at IS NULL),
        sqlc.narg(created_by))
RETURNING id, name, sort, archived_at;

-- name: RenameCategory :one
-- Cambia el nombre de una sección; sin fila si no existe o es de otra empresa.
UPDATE categories SET name = $3, updated_at = now()
WHERE company_id = $1 AND id = $2
RETURNING id, name, sort, archived_at;

-- name: SetCategorySort :execrows
-- Pone la posición de una sección vigente.
UPDATE categories SET sort = $3, updated_at = now()
WHERE company_id = $1 AND id = $2 AND archived_at IS NULL;

-- name: SetCategoryArchived :one
-- Archiva una sección (archived = true) o la regresa al final del orden. Solo si estaba en el estado contrario: sin
-- fila si no existe o ya estaba así.
UPDATE categories AS c
SET archived_at = CASE WHEN sqlc.arg(archived)::boolean THEN now() END,
    sort = CASE WHEN sqlc.arg(archived)::boolean THEN c.sort
                ELSE (SELECT coalesce(max(c2.sort) + 1, 0) FROM categories c2
                      WHERE c2.company_id = sqlc.arg(company_id) AND c2.archived_at IS NULL) END,
    updated_at = now()
WHERE c.company_id = sqlc.arg(company_id) AND c.id = sqlc.arg(id) AND (c.archived_at IS NULL) = sqlc.arg(archived)::boolean
RETURNING c.id, c.name, c.sort, c.archived_at;

-- name: RestoreCategory :execrows
-- Deja una sección como estaba en una versión que se restaura: su nombre, su posición y vigente.
UPDATE categories SET name = $3, sort = $4, archived_at = NULL, updated_at = now()
WHERE company_id = $1 AND id = $2;

-- name: CategoryExists :one
-- Si la sección existe en la empresa (archivada o no).
SELECT EXISTS (SELECT 1 FROM categories WHERE company_id = $1 AND id = $2);

-- name: CountActiveProductsInCategory :one
-- Cuántos productos sin archivar tiene una sección.
SELECT count(*) FROM products WHERE company_id = $1 AND category_id = $2 AND archived_at IS NULL;

-- ---------------------------------------------------------------------------------------------------------------
-- Versiones
-- ---------------------------------------------------------------------------------------------------------------

-- name: ListMenuVersions :many
-- El historial del menú, de la versión más nueva a la más vieja, sin su contenido; con el nombre de quien guardó.
SELECT s.version, s.label, s.format, s.published_by, u.name AS published_by_name, s.created_at
FROM menu_snapshots s
LEFT JOIN users u ON u.id = s.published_by
WHERE s.company_id = $1
ORDER BY s.version DESC;

-- name: GetMenuVersion :one
-- Una versión del menú con su contenido; pgx.ErrNoRows si no existe.
SELECT s.version, s.label, s.format, s.published_by, u.name AS published_by_name, s.created_at, s.data
FROM menu_snapshots s
LEFT JOIN users u ON u.id = s.published_by
WHERE s.company_id = $1 AND s.version = $2;

-- ---------------------------------------------------------------------------------------------------------------
-- Ajustes de las sucursales al restaurar una versión
-- ---------------------------------------------------------------------------------------------------------------

-- name: ResetBranchProducts :exec
-- Deja los productos de una sucursal sin ajustes (se venden, en la estación de su tipo, en el orden de la empresa),
-- antes de poner los de la versión que se restaura.
UPDATE branch_products SET enabled = true, station_id = NULL, sort = NULL, updated_at = now()
WHERE company_id = $1 AND branch_id = $2;

-- name: SetBranchProductFull :exec
-- Pone el ajuste completo de un producto en una sucursal (si lo vende, su estación y su posición).
INSERT INTO branch_products (company_id, branch_id, product_id, enabled, station_id, sort, created_by)
VALUES (sqlc.arg(company_id), sqlc.arg(branch_id), sqlc.arg(product_id), sqlc.arg(enabled), sqlc.narg(station_id),
        sqlc.narg(sort), sqlc.narg(created_by))
ON CONFLICT (branch_id, product_id) DO UPDATE
SET enabled = EXCLUDED.enabled, station_id = EXCLUDED.station_id, sort = EXCLUDED.sort, updated_at = now();

-- name: ArchiveBranchOverrides :exec
-- Quita todos los precios propios de una sucursal, antes de poner los de la versión que se restaura.
UPDATE branch_price_overrides SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND branch_id = $2 AND archived_at IS NULL;
