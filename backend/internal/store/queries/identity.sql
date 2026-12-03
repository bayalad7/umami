-- name: CreateUser :exec
-- Crea a una persona. Va dentro de InCompany y justo después se crea su asignación (CreateMembership):
-- sin asignación, RLS no deja leer la fila, por eso no hay RETURNING y el id lo genera Go.
INSERT INTO users (id, name, email, phone)
VALUES ($1, $2, $3, $4);

-- name: GetUser :one
-- Una persona por su id; pgx.ErrNoRows si no existe o no tiene asignación en la empresa declarada.
SELECT id, name, email, phone, is_platform_admin, archived_at, created_at, updated_at
FROM users
WHERE id = $1;

-- name: RenameUser :execrows
-- Cambia el nombre de una persona. Devuelve 0 si no existe o no tiene asignación en la empresa declarada.
UPDATE users
SET name = $2, updated_at = now()
WHERE id = $1;

-- name: CreateMembership :one
-- Asigna a una persona a una sucursal de la empresa, con o sin el permiso «Atender pedidos».
INSERT INTO memberships (company_id, branch_id, user_id, can_take_orders, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, company_id, branch_id, user_id, can_take_orders, archived_at, created_at, updated_at, created_by;

-- name: GrantRole :exec
-- Da un rol a una asignación. Si ya lo tuvo y se le quitó, lo reactiva (no crea otra fila).
INSERT INTO membership_roles (company_id, branch_id, membership_id, role, created_by)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (membership_id, role) DO UPDATE
SET archived_at = NULL, updated_at = now();

-- name: RevokeRole :execrows
-- Quita un rol (lo archiva). Devuelve 0 si la asignación no lo tenía o es de otra empresa.
UPDATE membership_roles
SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND membership_id = $2 AND role = $3 AND archived_at IS NULL;

-- name: ArchiveMembership :execrows
-- Da de baja a una persona en una sucursal: pierde la entrada, pero lo que hizo se conserva (CU-023).
-- Devuelve 0 si no existe, ya estaba archivada o es de otra empresa.
UPDATE memberships
SET archived_at = now(), updated_at = now()
WHERE company_id = $1 AND id = $2 AND archived_at IS NULL;

-- name: ReactivateMembership :execrows
-- Vuelve a dar de alta a quien se fue y regresa: reactiva su misma asignación (UNIQUE (user_id,
-- branch_id) no deja crear otra). Los roles quedan como estaban; se revisan con GrantRole y RevokeRole.
-- Devuelve 0 si no existe, ya estaba activa o es de otra empresa.
UPDATE memberships
SET archived_at = NULL, updated_at = now()
WHERE company_id = $1 AND id = $2 AND archived_at IS NOT NULL;

-- name: ListBranchStaff :many
-- El personal activo de una sucursal con sus roles activos, por nombre. roles es un arreglo de claves
-- (ADM, CAJ…); vacío si la persona no tiene ninguno. El FILTER descarta también la fila vacía que deja
-- el LEFT JOIN cuando no hay roles (si no, saldría {NULL} en lugar de {}).
SELECT u.id AS user_id, u.name, u.email, m.id AS membership_id, m.can_take_orders,
  coalesce(array_agg(mr.role ORDER BY mr.role) FILTER (WHERE mr.role IS NOT NULL AND mr.archived_at IS NULL), '{}')::text[] AS roles
FROM memberships m
JOIN users u ON u.id = m.user_id
LEFT JOIN membership_roles mr ON mr.membership_id = m.id AND mr.company_id = m.company_id
WHERE m.company_id = $1 AND m.branch_id = $2 AND m.archived_at IS NULL AND u.archived_at IS NULL
GROUP BY u.id, u.name, u.email, m.id, m.can_take_orders
ORDER BY u.name;

-- name: ListUserMemberships :many
-- Todas las asignaciones de una persona en la empresa declarada (activas y archivadas), con sus roles
-- activos. Es lo que necesita identity.NewAccess para decidir qué puede hacer y dónde. archived es
-- verdadero si se dio de baja la asignación O si se archivó a la persona en todo Umami: en los dos
-- casos no debe poder nada.
SELECT m.id, m.company_id, m.branch_id, m.can_take_orders,
  (m.archived_at IS NOT NULL OR u.archived_at IS NOT NULL)::boolean AS archived,
  coalesce(array_agg(mr.role ORDER BY mr.role) FILTER (WHERE mr.role IS NOT NULL AND mr.archived_at IS NULL), '{}')::text[] AS roles
FROM memberships m
JOIN users u ON u.id = m.user_id
LEFT JOIN membership_roles mr ON mr.membership_id = m.id AND mr.company_id = m.company_id
WHERE m.company_id = $1 AND m.user_id = $2
GROUP BY m.id, u.archived_at
ORDER BY m.branch_id;

-- name: CreateDevice :one
-- Registra un dispositivo en una sucursal, todavía sin token (se empareja en la sesión 1.2).
INSERT INTO devices (company_id, branch_id, name, kind, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, company_id, branch_id, name, kind, token_hash, last_seen_at, archived_at, created_at, updated_at, created_by;

-- name: ListDevices :many
-- Los dispositivos activos de una sucursal, por nombre.
SELECT id, company_id, branch_id, name, kind, token_hash, last_seen_at, archived_at, created_at, updated_at, created_by
FROM devices
WHERE company_id = $1 AND branch_id = $2 AND archived_at IS NULL
ORDER BY name;

-- name: ListSessionBranches :many
-- Las sucursales activas donde la persona tiene una asignación activa en la empresa declarada, con su nombre, sus
-- roles activos y el permiso «Atender pedidos». Es lo que responde la sesión (SessionBranch del contrato,
-- ADR-0026). Una persona archivada en todo Umami no tiene ninguna.
SELECT b.id, b.name, m.can_take_orders,
  coalesce(array_agg(mr.role ORDER BY mr.role) FILTER (WHERE mr.role IS NOT NULL AND mr.archived_at IS NULL), '{}')::text[] AS roles
FROM memberships m
JOIN branches b ON b.id = m.branch_id AND b.company_id = m.company_id
JOIN users u ON u.id = m.user_id
LEFT JOIN membership_roles mr ON mr.membership_id = m.id AND mr.company_id = m.company_id
WHERE m.company_id = $1 AND m.user_id = $2
  AND m.archived_at IS NULL AND u.archived_at IS NULL AND b.archived_at IS NULL
GROUP BY b.id, b.name, m.can_take_orders
ORDER BY b.name, b.id;

-- name: ListBranchDevices :many
-- Todos los dispositivos de una sucursal, activos y dados de baja, del más nuevo al más viejo (GET …/devices, 1.2.3).
-- paired dice si ya tiene token; el token nunca sale de aquí.
SELECT id, branch_id, name, kind, (token_hash IS NOT NULL)::boolean AS paired, last_seen_at, archived_at, created_at
FROM devices
WHERE company_id = $1 AND branch_id = $2
ORDER BY created_at DESC, id DESC;

-- name: GetBranchDevice :one
-- Un dispositivo de la sucursal, activo o no. Sin fila si no existe o es de otra sucursal o empresa.
SELECT id, branch_id, name, kind, (token_hash IS NOT NULL)::boolean AS paired, last_seen_at, archived_at, created_at
FROM devices
WHERE company_id = $1 AND branch_id = $2 AND id = $3;

-- name: ArchiveDevice :execrows
-- Da de baja un dispositivo (su token deja de servir porque auth.device_by_token lo devuelve archivado). 0 si no
-- existe, ya estaba dado de baja o es de otra sucursal.
UPDATE devices SET archived_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND id = sqlc.arg(id) AND archived_at IS NULL;

-- name: GetDeviceDetails :one
-- Un dispositivo con el nombre de su sucursal y de su empresa (GET /v1/device y emparejar).
SELECT d.id, d.branch_id, d.name, d.kind, (d.token_hash IS NOT NULL)::boolean AS paired, d.last_seen_at, d.archived_at,
  d.created_at, d.paused_until, b.name AS branch_name, c.id AS company_id, c.name AS company_name
FROM devices d
JOIN branches b ON b.id = d.branch_id AND b.company_id = d.company_id
JOIN companies c ON c.id = d.company_id
WHERE d.company_id = $1 AND d.id = $2;

-- name: ListDeviceStaff :many
-- El personal que puede entrar con PIN en un dispositivo de la sucursal: asignación activa, persona activa y con PIN
-- en la empresa. Lee de staff_pins solo columnas permitidas (nunca pin_hash). Por nombre.
SELECT u.id AS user_id, u.name, m.can_take_orders,
  coalesce(array_agg(mr.role ORDER BY mr.role) FILTER (WHERE mr.role IS NOT NULL AND mr.archived_at IS NULL), '{}')::text[] AS roles,
  sp.is_temporary, sp.locked_until, (sp.disabled_at IS NOT NULL)::boolean AS pin_disabled
FROM memberships m
JOIN users u ON u.id = m.user_id
JOIN staff_pins sp ON sp.company_id = m.company_id AND sp.user_id = m.user_id
LEFT JOIN membership_roles mr ON mr.membership_id = m.id AND mr.company_id = m.company_id
WHERE m.company_id = $1 AND m.branch_id = $2 AND m.archived_at IS NULL AND u.archived_at IS NULL
GROUP BY u.id, u.name, m.can_take_orders, sp.is_temporary, sp.locked_until, sp.disabled_at
ORDER BY u.name, u.id;

-- name: IsActiveMember :one
-- Si la persona tiene una asignación activa en la sucursal (y no está archivada en todo Umami).
SELECT EXISTS (
  SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id
  WHERE m.company_id = $1 AND m.branch_id = $2 AND m.user_id = $3 AND m.archived_at IS NULL AND u.archived_at IS NULL
)::boolean AS active;
