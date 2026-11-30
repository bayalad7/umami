-- Empresas y sucursales, con Row Level Security forzado (ADR-0011) y llaves compuestas con la
-- empresa (ADR-0023). Modelo: docs/src/conceptos/modelo-de-datos.md §Identidad y configuración.
--
-- `created_by` (quién creó la fila) llega en la migración de usuarios (sesión 1.1.2), porque la
-- tabla users todavía no existe.

-- +goose Up

-- current_company_id(): la empresa que declaró la transacción con
--   SELECT set_config('app.company_id', '<uuid>', true)   -- true = solo dura esta transacción (SET LOCAL)
-- current_setting(..., true) devuelve NULL (o '' si ya se usó en la sesión) cuando no se declaró, en lugar de
-- fallar; nullif convierte '' en NULL. Con NULL, «company_id = current_company_id()» nunca es verdadero, así que
-- sin empresa declarada no se ve ni se escribe ninguna fila: falla cerrada.
-- STABLE: dentro de una consulta devuelve siempre lo mismo, y PostgreSQL puede calcularlo una sola vez.
CREATE FUNCTION current_company_id() RETURNS uuid
  LANGUAGE sql
  STABLE
  AS $$ SELECT nullif(current_setting('app.company_id', true), '')::uuid $$;

COMMENT ON FUNCTION current_company_id() IS
  'Empresa declarada en la transacción actual (app.company_id, con set_config local). Nula si no se declaró: las políticas de RLS no devuelven filas. ADR-0011.';

CREATE TABLE companies (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  name text NOT NULL CHECK (name <> ''),
  legal_name text NULL CHECK (legal_name <> ''),
  -- RFC de persona moral (12 caracteres) o física (13), en mayúsculas.
  rfc text NULL CHECK (rfc ~ '^[A-ZÑ&]{3,4}[0-9]{6}[A-Z0-9]{3}$'),
  plan text NULL CHECK (plan <> ''),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

COMMENT ON TABLE companies IS
  'Empresa (cliente de Umami): la raíz de la separación de datos. Cada fila de negocio pertenece a una empresa. RLS: solo se ve la empresa declarada en la transacción.';
COMMENT ON COLUMN companies.id IS 'Identificador de la empresa (UUIDv7, ADR-0013). Es el company_id de todas las demás tablas.';
COMMENT ON COLUMN companies.name IS 'Nombre comercial con el que se conoce a la empresa.';
COMMENT ON COLUMN companies.legal_name IS 'Razón social o nombre fiscal; nulo hasta que se capturen los datos fiscales.';
COMMENT ON COLUMN companies.rfc IS 'RFC de la empresa (12 caracteres persona moral, 13 persona física), en mayúsculas; nulo hasta que se capture.';
COMMENT ON COLUMN companies.plan IS 'Plan contratado de Umami (venta como SaaS, fase 4); nulo mientras no hay planes.';
COMMENT ON COLUMN companies.archived_at IS 'Cuándo se archivó la empresa; nulo si está activa. Nada se borra (convenciones del modelo).';
COMMENT ON COLUMN companies.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN companies.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';

CREATE TABLE branches (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL REFERENCES companies (id),
  name text NOT NULL CHECK (name <> ''),
  folio_prefix text NOT NULL CHECK (folio_prefix ~ '^[A-Z0-9]{1,8}$'),
  timezone text NOT NULL DEFAULT 'America/Mexico_City' CHECK (timezone <> ''),
  business_day_starts_at time NOT NULL,
  currency char(3) NOT NULL DEFAULT 'MXN' REFERENCES currencies (code),
  address text NULL CHECK (address <> ''),
  lat numeric(9, 6) NULL CHECK (lat BETWEEN -90 AND 90),
  lng numeric(9, 6) NULL CHECK (lng BETWEEN -180 AND 180),
  phone text NULL CHECK (phone <> ''),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  -- Las coordenadas van juntas o no van.
  CHECK ((lat IS NULL) = (lng IS NULL)),
  -- Llave para las hijas: (company_id, branch_id) → (company_id, id). ADR-0023 §1.
  UNIQUE (company_id, id),
  UNIQUE (company_id, folio_prefix)
);

COMMENT ON TABLE branches IS
  'Sucursal de una empresa: donde se opera (pedidos, caja, cocina). RLS por empresa; la sucursal la filtran las consultas (ADR-0011).';
COMMENT ON COLUMN branches.id IS 'Identificador de la sucursal (UUIDv7, ADR-0013). Es el branch_id de las tablas de sucursal.';
COMMENT ON COLUMN branches.company_id IS 'Empresa a la que pertenece la sucursal (companies.id).';
COMMENT ON COLUMN branches.name IS 'Nombre de la sucursal que ve el personal y el cliente.';
COMMENT ON COLUMN branches.folio_prefix IS 'Prefijo de los folios legibles de la sucursal (por ejemplo MACH), único dentro de la empresa; mayúsculas y dígitos, hasta 8.';
COMMENT ON COLUMN branches.timezone IS 'Zona horaria de la sucursal en formato IANA (America/Mexico_City); con ella se calculan horarios y el día de operación.';
COMMENT ON COLUMN branches.business_day_starts_at IS 'Hora local en la que empieza el día de operación: lo vendido antes de esa hora cuenta para el día anterior (la operación pasa de la medianoche).';
COMMENT ON COLUMN branches.currency IS 'Moneda funcional de la sucursal; clave del catálogo c_Moneda del SAT (currencies.code). Las órdenes, los pagos y los movimientos de caja guardan una copia.';
COMMENT ON COLUMN branches.address IS 'Domicilio de la sucursal en texto libre; nulo si no se ha capturado.';
COMMENT ON COLUMN branches.lat IS 'Latitud de la sucursal en grados (WGS 84), origen del cálculo de envío; nula junto con lng si no se ha capturado.';
COMMENT ON COLUMN branches.lng IS 'Longitud de la sucursal en grados (WGS 84); nula junto con lat si no se ha capturado.';
COMMENT ON COLUMN branches.phone IS 'Teléfono de la sucursal para los clientes; nulo si no se ha capturado.';
COMMENT ON COLUMN branches.archived_at IS 'Cuándo se archivó la sucursal; nulo si está activa. Nada se borra.';
COMMENT ON COLUMN branches.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN branches.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';

-- Row Level Security. ENABLE la enciende; FORCE hace que también aplique al dueño de la tabla
-- (sin FORCE, umami_owner se la saltaría). USING filtra lo que se lee, actualiza o borra;
-- WITH CHECK revisa lo que se inserta o cómo queda una fila actualizada.
ALTER TABLE companies ENABLE ROW LEVEL SECURITY;
ALTER TABLE companies FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON companies
  USING (id = current_company_id())
  WITH CHECK (id = current_company_id());
COMMENT ON POLICY company_isolation ON companies IS
  'Solo la empresa declarada en la transacción (current_company_id). Sin empresa, ninguna fila.';

ALTER TABLE branches ENABLE ROW LEVEL SECURITY;
ALTER TABLE branches FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON branches
  USING (company_id = current_company_id())
  WITH CHECK (company_id = current_company_id());
COMMENT ON POLICY company_isolation ON branches IS
  'Solo las sucursales de la empresa declarada en la transacción. Sin empresa, ninguna fila.';

-- La API lee, crea y modifica; nunca borra (lo que deja de usarse se archiva).
GRANT SELECT, INSERT, UPDATE ON companies, branches TO umami_app;

-- +goose Down
DROP TABLE branches;
DROP TABLE companies;
DROP FUNCTION current_company_id();
