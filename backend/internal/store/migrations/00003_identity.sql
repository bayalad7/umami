-- Identidad: usuarios, sus asignaciones a sucursales con roles, y los dispositivos de cada sucursal.
-- Modelo: docs/src/conceptos/modelo-de-datos.md §Identidad y configuración. Caso: CU-023.
--
-- users es global (una persona puede trabajar en varias empresas) pero SÍ lleva Row Level Security
-- (decisión de Benjamín en la sesión 1.1.2, ADR-0023 §9): guarda nombre, correo y teléfono, y la API
-- solo debe ver a las personas que tienen una asignación en la empresa declarada.
--
-- Contraseñas y PIN no van aquí: llegan en la sesión 1.2.1 (user_credentials).
-- device_stations (qué estaciones muestra una pantalla) llega en la 1.1.3, con la tabla stations.

-- +goose Up

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  name text NOT NULL CHECK (name <> ''),
  -- Revisión mínima: algo@algo, sin espacios. La validación completa la hace Go al capturarlo.
  email text NULL CHECK (email ~ '^[^@\s]+@[^@\s]+$'),
  phone text NULL CHECK (phone <> ''),
  is_platform_admin boolean NOT NULL DEFAULT false,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- Un correo pertenece a una sola persona, sin importar mayúsculas (Ana@x.mx = ana@x.mx). El índice
-- es sobre lower(email) y solo para las filas con correo: el personal que entra con PIN no tiene.
CREATE UNIQUE INDEX users_email_key ON users (lower(email)) WHERE email IS NOT NULL;

COMMENT ON TABLE users IS
  'Persona que entra a Umami. Identidad global: puede trabajar en varias empresas. RLS: solo se ven las personas con una asignación (memberships) en la empresa declarada.';
COMMENT ON COLUMN users.id IS 'Identificador de la persona (UUIDv7, ADR-0013). Lo genera Go al crearla, porque la fila no se puede leer hasta tener su asignación.';
COMMENT ON COLUMN users.name IS 'Nombre de la persona como lo ve el personal (en tickets, comandas y la auditoría).';
COMMENT ON COLUMN users.email IS 'Correo para entrar con contraseña (el administrador). Nulo para quien solo entra con PIN. Único sin importar mayúsculas.';
COMMENT ON COLUMN users.phone IS 'Teléfono de contacto de la persona; nulo si no se capturó.';
COMMENT ON COLUMN users.is_platform_admin IS 'Verdadero para el superadministrador de Umami (SUP, fase 4): administra empresas y no tiene asignaciones.';
COMMENT ON COLUMN users.archived_at IS 'Cuándo se archivó a la persona en todo Umami; nulo si está activa. Nada se borra.';
COMMENT ON COLUMN users.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN users.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';

CREATE TABLE memberships (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  user_id uuid NOT NULL REFERENCES users (id),
  can_take_orders boolean NOT NULL DEFAULT false,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  -- La sucursal tiene que ser de la misma empresa (ADR-0023 §1).
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  -- Llave para membership_roles: (empresa, sucursal, asignación).
  UNIQUE (company_id, branch_id, id),
  -- Una sola asignación por persona y sucursal. Si se da de baja y vuelve, se reactiva la misma fila.
  UNIQUE (user_id, branch_id)
);

COMMENT ON TABLE memberships IS
  'Asignación: una persona en una sucursal, con sus roles (membership_roles) y el permiso «Atender pedidos». Sin una asignación activa, la persona no ve nada de esa empresa. RLS por empresa.';
COMMENT ON COLUMN memberships.id IS 'Identificador de la asignación (UUIDv7).';
COMMENT ON COLUMN memberships.company_id IS 'Empresa de la sucursal (companies.id).';
COMMENT ON COLUMN memberships.branch_id IS 'Sucursal en la que trabaja la persona (branches.id, de la misma empresa).';
COMMENT ON COLUMN memberships.user_id IS 'La persona (users.id).';
COMMENT ON COLUMN memberships.can_take_orders IS 'Permiso «Atender pedidos»: capturar y confirmar pedidos de WhatsApp, teléfono y web, sea cual sea su rol (CU-004, CU-005, CU-023; P-036).';
COMMENT ON COLUMN memberships.archived_at IS 'Cuándo se dio de baja a la persona en esta sucursal; nulo si está activa. Dar de baja le quita la entrada pero no borra lo que hizo (CU-023).';
COMMENT ON COLUMN memberships.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN memberships.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';
COMMENT ON COLUMN memberships.created_by IS 'Quién dio de alta la asignación (users.id); nulo si la creó la semilla o el sistema.';

CREATE TABLE membership_roles (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  membership_id uuid NOT NULL,
  role text NOT NULL CHECK (role IN ('ADM', 'CAJ', 'MES', 'COC', 'BAR', 'REP')),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  PRIMARY KEY (membership_id, role),
  FOREIGN KEY (company_id, branch_id, membership_id) REFERENCES memberships (company_id, branch_id, id)
);

COMMENT ON TABLE membership_roles IS
  'Los roles de una asignación. Una persona puede tener varios en la misma sucursal (CU-023) y roles distintos en sucursales distintas. RLS por empresa.';
COMMENT ON COLUMN membership_roles.company_id IS 'Empresa de la asignación (companies.id).';
COMMENT ON COLUMN membership_roles.branch_id IS 'Sucursal de la asignación (branches.id).';
COMMENT ON COLUMN membership_roles.membership_id IS 'La asignación a la que pertenece el rol (memberships.id).';
COMMENT ON COLUMN membership_roles.role IS 'Clave del rol: ADM administrador, CAJ cajero, MES mesero, COC cocinero, BAR bartender, REP repartidor (glosario). SUP no va aquí: es users.is_platform_admin.';
COMMENT ON COLUMN membership_roles.archived_at IS 'Cuándo se le quitó el rol; nulo si lo tiene. Volver a darlo lo reactiva (no se borra la fila).';
COMMENT ON COLUMN membership_roles.created_at IS 'Cuándo se dio el rol por primera vez (UTC).';
COMMENT ON COLUMN membership_roles.updated_at IS 'Última vez que se dio o se quitó el rol (UTC).';
COMMENT ON COLUMN membership_roles.created_by IS 'Quién dio el rol (users.id); nulo si lo dio la semilla o el sistema.';

CREATE TABLE devices (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  name text NOT NULL CHECK (name <> ''),
  kind text NOT NULL CHECK (kind IN ('tablet', 'kitchen_screen', 'register', 'phone')),
  token_hash text NULL CHECK (token_hash <> ''),
  last_seen_at timestamptz NULL,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  -- Llave para device_stations (sesión 1.1.3).
  UNIQUE (company_id, branch_id, id)
);

-- Dos dispositivos no pueden tener el mismo token (lo usa la 1.2 para reconocer al dispositivo).
CREATE UNIQUE INDEX devices_token_hash_key ON devices (token_hash) WHERE token_hash IS NOT NULL;

COMMENT ON TABLE devices IS
  'Dispositivo registrado en una sucursal (tablet, pantalla de cocina, caja, celular). El personal entra en él con su PIN (CU-023). RLS por empresa.';
COMMENT ON COLUMN devices.id IS 'Identificador del dispositivo (UUIDv7).';
COMMENT ON COLUMN devices.company_id IS 'Empresa del dispositivo (companies.id).';
COMMENT ON COLUMN devices.branch_id IS 'Sucursal en la que está el dispositivo (branches.id, de la misma empresa).';
COMMENT ON COLUMN devices.name IS 'Nombre para reconocerlo («Tablet de sala», «Pantalla caliente»).';
COMMENT ON COLUMN devices.kind IS 'Tipo: tablet (mesero), kitchen_screen (cocina o barra), register (caja), phone (celular).';
COMMENT ON COLUMN devices.token_hash IS 'Huella (hash) del token con el que el dispositivo se identifica; nunca el token en claro. Nula hasta que se registre (sesión 1.2).';
COMMENT ON COLUMN devices.last_seen_at IS 'Última vez que el dispositivo se conectó (UTC); nulo si nunca.';
COMMENT ON COLUMN devices.archived_at IS 'Cuándo se dio de baja el dispositivo; nulo si está activo.';
COMMENT ON COLUMN devices.created_at IS 'Cuándo se registró la fila (UTC).';
COMMENT ON COLUMN devices.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';
COMMENT ON COLUMN devices.created_by IS 'Quién registró el dispositivo (users.id); nulo si lo hizo la semilla o el sistema.';

-- created_by en las tablas de la 1.1.1, que se crearon antes que users (P-055).
ALTER TABLE companies ADD COLUMN created_by uuid NULL REFERENCES users (id);
COMMENT ON COLUMN companies.created_by IS 'Quién creó la empresa (users.id); nulo si la creó la semilla o el sistema.';
ALTER TABLE branches ADD COLUMN created_by uuid NULL REFERENCES users (id);
COMMENT ON COLUMN branches.created_by IS 'Quién creó la sucursal (users.id); nulo si la creó la semilla o el sistema.';

-- Row Level Security.
--
-- users: tres políticas, una por operación, porque cada una pide algo distinto.
--   - Leer: personas con una asignación (activa o archivada) en la empresa declarada; la archivada
--     sirve para mostrar el nombre en lo que hizo antes de irse. El EXISTS consulta memberships, que a
--     su vez tiene RLS por empresa: no hay forma de llegar a las asignaciones de otra empresa.
--   - Modificar: solo con una asignación ACTIVA (una empresa de la que la persona ya se fue no la
--     toca). Y solo name y phone (ver los GRANT de abajo).
--   - Crear: basta con haber declarado una empresa. La persona todavía no tiene asignación (se crea en
--     la misma transacción, justo después), así que su fila no se puede leer al insertarla: por eso
--     la consulta CreateUser no usa RETURNING.
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE users FORCE ROW LEVEL SECURITY;
CREATE POLICY member_of_company_read ON users FOR SELECT
  USING (EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = users.id AND m.company_id = current_company_id()));
CREATE POLICY member_of_company_update ON users FOR UPDATE
  USING (EXISTS (SELECT 1 FROM memberships m
                 WHERE m.user_id = users.id AND m.company_id = current_company_id() AND m.archived_at IS NULL))
  WITH CHECK (EXISTS (SELECT 1 FROM memberships m
                      WHERE m.user_id = users.id AND m.company_id = current_company_id() AND m.archived_at IS NULL));
CREATE POLICY company_declared_insert ON users FOR INSERT
  WITH CHECK (current_company_id() IS NOT NULL);
COMMENT ON POLICY member_of_company_read ON users IS
  'Solo se ven las personas con una asignación en la empresa declarada. Sin empresa, ninguna.';
COMMENT ON POLICY member_of_company_update ON users IS
  'Solo se modifican las personas con una asignación ACTIVA en la empresa declarada (y solo name y phone: permisos por columna).';
COMMENT ON POLICY company_declared_insert ON users IS
  'Crear una persona exige haber declarado una empresa; su asignación se crea en la misma transacción.';

ALTER TABLE memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE memberships FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON memberships
  USING (company_id = current_company_id())
  WITH CHECK (company_id = current_company_id());
COMMENT ON POLICY company_isolation ON memberships IS
  'Solo las asignaciones de la empresa declarada. Sin empresa, ninguna fila.';

ALTER TABLE membership_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE membership_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON membership_roles
  USING (company_id = current_company_id())
  WITH CHECK (company_id = current_company_id());
COMMENT ON POLICY company_isolation ON membership_roles IS
  'Solo los roles de asignaciones de la empresa declarada. Sin empresa, ninguna fila.';

ALTER TABLE devices ENABLE ROW LEVEL SECURITY;
ALTER TABLE devices FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON devices
  USING (company_id = current_company_id())
  WITH CHECK (company_id = current_company_id());
COMMENT ON POLICY company_isolation ON devices IS
  'Solo los dispositivos de la empresa declarada. Sin empresa, ninguna fila.';

-- La API lee, crea y modifica; nunca borra (se archiva).
GRANT SELECT, INSERT, UPDATE ON memberships, membership_roles, devices TO umami_app;

-- users: la API solo puede modificar name, phone y updated_at. Una persona puede trabajar en varias
-- empresas y su fila es una sola: si cualquier empresa pudiera cambiarle el correo, podría quedarse con
-- su cuenta en las otras (cambiar el correo y pedir otra contraseña). El correo y archived_at («archivar
-- en todo Umami») se cambian por un camino controlado en la sesión 1.2.1 (P-056).
GRANT SELECT, INSERT ON users TO umami_app;
GRANT UPDATE (name, phone, updated_at) ON users TO umami_app;

-- +goose Down
ALTER TABLE branches DROP COLUMN created_by;
ALTER TABLE companies DROP COLUMN created_by;
-- Las políticas de users consultan memberships: se quitan antes, o PostgreSQL no deja borrar memberships.
DROP POLICY member_of_company_read ON users;
DROP POLICY member_of_company_update ON users;
DROP TABLE devices;
DROP TABLE membership_roles;
DROP TABLE memberships;
DROP TABLE users;
