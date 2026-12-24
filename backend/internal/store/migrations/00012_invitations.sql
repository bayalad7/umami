-- Invitaciones por correo (CU-040, ADR-0026 §4; sesión 1.3.4). Modelo: docs/src/conceptos/modelo-de-datos.md
-- §Autenticación; flujo y ciclo de vida: docs/src/conceptos/autenticacion.md §Invitar a una persona con correo.
--
-- Cómo funciona: el administrador crea la invitación con la empresa ya declarada (RLS por empresa, como cualquier
-- tabla de negocio). Quien abre el enlace todavía no tiene empresa: la única puerta antes de saberla es
-- auth.invitation_company, que con la huella del token devuelve SOLO la empresa. Con ella, Go declara la empresa y lee
-- o acepta la invitación con RLS normal (InCompany), en una transacción: crear a la persona (si no tiene cuenta), su
-- contraseña, la asignación, los roles y marcar la invitación aceptada van juntos o no va nada.
--
-- Por qué así: la función devuelve lo mínimo (ADR-0011, «La puerta antes de saber la empresa»); lo demás se lee con
-- las mismas reglas que el resto de la API. Que una invitación se use una sola vez lo impone la base: aceptarla es un
-- UPDATE que solo toma la fila si sigue pendiente, y de dos transacciones a la vez la segunda espera a la primera y ya
-- no la encuentra pendiente.

-- +goose Up

CREATE TABLE invitations (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  -- La misma revisión mínima que users.email; la completa la hace Go. Se guarda como se escribió y se compara sin
  -- importar mayúsculas (igual que users_email_key).
  email text NOT NULL CHECK (email ~ '^[^@\s]+@[^@\s]+$' AND char_length(email) <= 254),
  name text NOT NULL CHECK (name <> '' AND char_length(name) <= 120),
  -- Al menos un rol y solo claves conocidas (las del CHECK de membership_roles.role). Que no se repitan lo revisa Go:
  -- un CHECK no puede usar una subconsulta para contar los distintos.
  roles text[] NOT NULL CHECK (cardinality(roles) >= 1 AND roles <@ ARRAY['ADM', 'CAJ', 'MES', 'COC', 'BAR', 'REP']::text[]),
  can_take_orders boolean NOT NULL DEFAULT false,
  -- Huella SHA-256 del token en hexadecimal. El token (umi_…) solo aparece en la respuesta al crearla.
  token_hash text NOT NULL UNIQUE CHECK (token_hash ~ '^[0-9a-f]{64}$'),
  invited_by uuid NOT NULL REFERENCES users (id),
  expires_at timestamptz NOT NULL,
  accepted_at timestamptz NULL,
  accepted_by uuid NULL REFERENCES users (id),
  superseded_at timestamptz NULL,
  created_at timestamptz NOT NULL,
  -- La sucursal tiene que ser de la misma empresa (ADR-0023 §1).
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  CHECK (expires_at > created_at),
  -- Aceptada: cuándo y quién, siempre juntos.
  CHECK ((accepted_at IS NULL) = (accepted_by IS NULL)),
  -- Una invitación aceptada ya no se reemplaza, y una reemplazada ya no se acepta.
  CHECK (accepted_at IS NULL OR superseded_at IS NULL)
);

-- Las pendientes de un correo en una sucursal: invitar otra vez las reemplaza (SupersedeInvitations).
CREATE INDEX invitations_pending_email_idx ON invitations (company_id, branch_id, lower(email))
  WHERE accepted_at IS NULL AND superseded_at IS NULL;

COMMENT ON TABLE invitations IS
  'Invitación por correo a una sucursal (CU-040, ADR-0026 §4): enlace de un solo uso que dura 7 días. La asignación se crea solo al aceptarla. RLS por empresa; antes de saber la empresa solo se llega por auth.invitation_company.';
COMMENT ON COLUMN invitations.id IS 'Identificador de la invitación (UUIDv7).';
COMMENT ON COLUMN invitations.company_id IS 'Empresa que invita (companies.id).';
COMMENT ON COLUMN invitations.branch_id IS 'Sucursal a la que se invita (branches.id, de la misma empresa).';
COMMENT ON COLUMN invitations.email IS 'Correo de la persona invitada, como lo escribió el administrador (hasta 254 caracteres). Se compara sin importar mayúsculas. No dice si ya tiene cuenta.';
COMMENT ON COLUMN invitations.name IS 'Cómo la nombró el administrador (hasta 120 caracteres), para reconocer la invitación. Si la persona crea su cuenta, usa el nombre que ella escriba; si ya tenía, se queda el suyo.';
COMMENT ON COLUMN invitations.roles IS 'Claves de los roles que tendrá en la sucursal al aceptar (ADM, CAJ, MES, COC, BAR, REP; al menos uno, sin repetir).';
COMMENT ON COLUMN invitations.can_take_orders IS 'Permiso «Atender pedidos» que tendrá al aceptar (CU-023, P-036).';
COMMENT ON COLUMN invitations.token_hash IS 'Huella SHA-256 (hexadecimal) del token umi_… del enlace; nunca el token.';
COMMENT ON COLUMN invitations.invited_by IS 'El administrador que invitó (users.id).';
COMMENT ON COLUMN invitations.expires_at IS 'Hasta cuándo sirve el enlace (UTC): 7 días después de crearlo.';
COMMENT ON COLUMN invitations.accepted_at IS 'Cuándo se aceptó (UTC); nula si no. Un enlace sirve una sola vez.';
COMMENT ON COLUMN invitations.accepted_by IS 'La persona que aceptó (users.id): la cuenta del correo de la invitación, nueva o existente. Nula si no se ha aceptado.';
COMMENT ON COLUMN invitations.superseded_at IS 'Cuándo otra invitación al mismo correo y sucursal la reemplazó (UTC); nula si no. Reemplazada ya no sirve.';
COMMENT ON COLUMN invitations.created_at IS 'Cuándo se creó (UTC).';

ALTER TABLE invitations ENABLE ROW LEVEL SECURITY;
ALTER TABLE invitations FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON invitations
  USING (company_id = current_company_id())
  WITH CHECK (company_id = current_company_id());
COMMENT ON POLICY company_isolation ON invitations IS
  'Solo las invitaciones de la empresa declarada. Sin empresa, ninguna fila.';
-- La función de abajo busca por la huella antes de saber la empresa: necesita leer como umami_owner (el RLS forzado
-- también aplica al dueño). Solo lectura.
CREATE POLICY auth_functions_read ON invitations FOR SELECT TO umami_owner USING (true);
COMMENT ON POLICY auth_functions_read ON invitations IS
  'Lectura para umami_owner: auth.invitation_company encuentra la empresa de una invitación por la huella de su token.';
-- La API crea, lee y marca como aceptadas o reemplazadas; nunca borra (es el registro de a quién se invitó).
GRANT SELECT, INSERT, UPDATE ON invitations TO umami_app;

-- invitation_company: la empresa de la invitación con esa huella; nula si no hay. Devuelve también la de una
-- invitación usada, vencida o reemplazada: si sirve lo decide Go, ya con la empresa declarada.
CREATE FUNCTION auth.invitation_company(p_token_hash text)
  RETURNS uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$ SELECT i.company_id FROM public.invitations i WHERE i.token_hash = p_token_hash $$;
COMMENT ON FUNCTION auth.invitation_company(text) IS
  'Empresa de la invitación con esa huella de token (nula si no hay); lo demás se lee con la empresa declarada. ADR-0026 §4.';
REVOKE ALL ON FUNCTION auth.invitation_company(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION auth.invitation_company(text) TO umami_app;

-- El registro de accesos guarda cada invitación creada y aceptada.
ALTER TABLE auth_events DROP CONSTRAINT auth_events_kind_check;
ALTER TABLE auth_events ADD CONSTRAINT auth_events_kind_check CHECK (kind IN (
  'login_succeeded', 'login_failed', 'login_locked', 'logged_out', 'logged_out_everywhere',
  'company_selected', 'password_changed', 'password_reset_by_admin',
  'pin_succeeded', 'pin_failed', 'pin_locked', 'pin_disabled', 'pin_changed', 'pin_reset_by_admin',
  'device_paired', 'device_revoked', 'staff_created', 'approval_granted',
  'invitation_created', 'invitation_accepted'
));
COMMENT ON COLUMN auth_events.kind IS 'Qué pasó: inicio de sesión (login_*), cierres (logged_out*), company_selected, contraseña (password_*), PIN (pin_*), dispositivos (device_paired, device_revoked), staff_created, approval_granted o invitaciones (invitation_created, con quien invitó; invitation_accepted, con quien aceptó).';

-- +goose Down
ALTER TABLE auth_events DROP CONSTRAINT auth_events_kind_check;
ALTER TABLE auth_events ADD CONSTRAINT auth_events_kind_check CHECK (kind IN (
  'login_succeeded', 'login_failed', 'login_locked', 'logged_out', 'logged_out_everywhere',
  'company_selected', 'password_changed', 'password_reset_by_admin',
  'pin_succeeded', 'pin_failed', 'pin_locked', 'pin_disabled', 'pin_changed', 'pin_reset_by_admin',
  'device_paired', 'device_revoked', 'staff_created', 'approval_granted'
));
COMMENT ON COLUMN auth_events.kind IS 'Qué pasó: inicio de sesión (login_*), cierres (logged_out*), company_selected, contraseña (password_*), PIN (pin_*), dispositivos (device_paired, device_revoked) o staff_created.';
DROP FUNCTION auth.invitation_company(text);
DROP TABLE invitations;
