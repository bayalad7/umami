-- name: LockInvitationsTo :exec
-- Forma en fila a quienes invitan al mismo correo en la misma sucursal, hasta que termine la transacción. Sin esto, dos
-- invitaciones a la vez (un doble toque en el botón) no se ven entre sí y las dos quedan pendientes: dos enlaces que
-- sirven. Es el mismo tipo de candado que LockCompanyMenu (catalog.sql); aquí la llave es la sucursal y el correo.
SELECT pg_advisory_xact_lock(hashtextextended('invite:' || sqlc.arg(branch_id)::uuid::text || ':' || lower(sqlc.arg(email)::text), 0));

-- name: SupersedeInvitations :execrows
-- Reemplaza las invitaciones pendientes al mismo correo (sin importar mayúsculas) en la misma sucursal: invitar otra
-- vez deja sin efecto los enlaces anteriores que no se usaron. Devuelve cuántas reemplazó.
UPDATE invitations
SET superseded_at = sqlc.arg(now)
WHERE company_id = sqlc.arg(company_id) AND branch_id = sqlc.arg(branch_id) AND lower(email) = lower(sqlc.arg(email))
  AND accepted_at IS NULL AND superseded_at IS NULL;

-- name: CreateInvitation :one
-- Guarda una invitación con la huella de su token y devuelve su id.
INSERT INTO invitations (company_id, branch_id, email, name, roles, can_take_orders, token_hash, invited_by, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id;

-- name: GetInvitationByToken :one
-- La invitación con esa huella, con lo que ve quien abre el enlace (empresa, sucursal, quién invitó) y lo que Go
-- necesita para decidir si todavía sirve: si se aceptó, se reemplazó o venció, y si la empresa o la sucursal se dieron
-- de baja. Sin fila si no existe en la empresa declarada.
SELECT i.id, i.company_id, i.branch_id, i.email, i.name, i.roles, i.can_take_orders, i.invited_by, i.expires_at,
  i.accepted_at, i.superseded_at, c.name AS company_name, (c.archived_at IS NOT NULL)::boolean AS company_archived,
  b.name AS branch_name, (b.archived_at IS NOT NULL)::boolean AS branch_archived, u.name AS invited_by_name
FROM invitations i
JOIN companies c ON c.id = i.company_id
JOIN branches b ON b.company_id = i.company_id AND b.id = i.branch_id
JOIN users u ON u.id = i.invited_by
WHERE i.company_id = $1 AND i.token_hash = $2;

-- name: AcceptInvitation :execrows
-- Marca la invitación como aceptada por esa persona, solo si sigue pendiente y sin vencer. Devuelve 0 si ya se usó,
-- se reemplazó o venció: de dos aceptaciones a la vez, la segunda espera el candado de la fila y ya no la encuentra
-- pendiente.
UPDATE invitations
SET accepted_at = sqlc.arg(now), accepted_by = sqlc.arg(user_id)
WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id)
  AND accepted_at IS NULL AND superseded_at IS NULL AND expires_at > sqlc.arg(now);

-- name: UpsertInvitedMembership :one
-- La asignación de quien acepta una invitación: la crea o, si ya existía en esa sucursal (UNIQUE (user_id,
-- branch_id)), la reactiva con el permiso «Atender pedidos» de la invitación. Devuelve su id.
INSERT INTO memberships (company_id, branch_id, user_id, can_take_orders, created_by)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, branch_id) DO UPDATE
SET archived_at = NULL, can_take_orders = excluded.can_take_orders, updated_at = now()
RETURNING id;

-- name: ArchiveRolesExcept :execrows
-- Quita (archiva) los roles activos de una asignación que no están en la lista: al aceptar una invitación, los roles
-- quedan exactamente los de la invitación. Devuelve cuántos quitó.
UPDATE membership_roles
SET archived_at = now(), updated_at = now()
WHERE company_id = sqlc.arg(company_id) AND membership_id = sqlc.arg(membership_id) AND archived_at IS NULL
  AND NOT (role = ANY (sqlc.arg(keep)::text[]));
