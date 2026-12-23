-- Lo que necesitan los endpoints del catálogo (sesión 1.3.2, contrato 0.6.0): llaves de idempotencia (ADR-0013,
-- P-046), el formato de cada versión del menú (P-059), la empresa de una sucursal para el menú público, nombres únicos
-- solo entre lo no archivado. El comentario en español del esquema public (P-075) no va aquí sino en
-- bootstrap/roles.sql: el esquema public es del dueño de la base, no de umami_owner, y solo el bootstrap (que corre
-- como superusuario) lo puede comentar.

-- +goose Up

-- ---------------------------------------------------------------------------------------------------------------
-- Llaves de idempotencia (ADR-0013): repetir una escritura con la misma llave devuelve la misma respuesta.
--
-- Cómo funciona (la lógica está en Go, httpapi): al llegar una escritura se inserta la llave «en curso» con la huella
-- del cuerpo; al terminar se guarda la respuesta. Una repetición con la misma huella recibe la respuesta guardada; con
-- otra huella, 422 IDEMPOTENCY_KEY_REUSED; si la primera sigue en curso, 409 IDEMPOTENCY_IN_PROGRESS. Una respuesta 5xx
-- marca la llave como failed y el reintento la vuelve a tomar (INSERT … ON CONFLICT DO UPDATE): la API nunca borra.
-- Caducan a las 24 horas; borrar las viejas queda para el trabajo diario de River (P-068, 2.6.2).
-- ---------------------------------------------------------------------------------------------------------------
CREATE TABLE idempotency_keys (
  company_id uuid NOT NULL REFERENCES companies (id),
  user_id uuid NOT NULL REFERENCES users (id),
  key text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{16,64}$'),
  method text NOT NULL CHECK (method IN ('POST', 'PUT', 'PATCH', 'DELETE')),
  path text NOT NULL CHECK (path <> '' AND length(path) <= 512),
  request_hash text NOT NULL CHECK (request_hash ~ '^[0-9a-f]{64}$'),
  status text NOT NULL CHECK (status IN ('in_progress', 'completed', 'failed')),
  response_status integer NULL CHECK (response_status BETWEEN 200 AND 499),
  response_headers jsonb NULL,
  response_body bytea NULL,
  created_at timestamptz NOT NULL,
  completed_at timestamptz NULL,
  PRIMARY KEY (company_id, user_id, key),
  -- Terminada: tiene su respuesta y cuándo terminó; en curso o fallida, no tiene respuesta guardada.
  CHECK ((status = 'completed') = (response_status IS NOT NULL AND completed_at IS NOT NULL))
);

CREATE INDEX idempotency_keys_created_at_idx ON idempotency_keys (created_at);

COMMENT ON TABLE idempotency_keys IS
  'Llaves de idempotencia de las escrituras (ADR-0013): la huella del cuerpo y la respuesta que se dio, para repetirla sin repetir el efecto. Por empresa y persona; caducan a las 24 horas. RLS por empresa.';
COMMENT ON COLUMN idempotency_keys.company_id IS 'Empresa de la sesión que hizo la petición (companies.id).';
COMMENT ON COLUMN idempotency_keys.user_id IS 'Persona que hizo la petición (users.id): la llave de una persona no choca con la de otra.';
COMMENT ON COLUMN idempotency_keys.key IS 'El valor del encabezado Idempotency-Key (16 a 64 letras, números, guion o guion bajo; se recomienda un UUIDv7).';
COMMENT ON COLUMN idempotency_keys.method IS 'Método HTTP de la petición (POST, PUT, PATCH o DELETE).';
COMMENT ON COLUMN idempotency_keys.path IS 'Ruta de la petición, sin la consulta (hasta 512 caracteres).';
COMMENT ON COLUMN idempotency_keys.request_hash IS 'Huella SHA-256 (hexadecimal) del método, la ruta y el cuerpo: la misma llave con otra huella es IDEMPOTENCY_KEY_REUSED.';
COMMENT ON COLUMN idempotency_keys.status IS 'in_progress (la primera petición sigue corriendo), completed (ya tiene respuesta guardada) o failed (respondió 5xx: un reintento con la misma llave vuelve a correr).';
COMMENT ON COLUMN idempotency_keys.response_status IS 'Código HTTP de la respuesta guardada (200 a 499; un 5xx no se guarda). Nulo en curso.';
COMMENT ON COLUMN idempotency_keys.response_headers IS 'Encabezados que se repiten con la respuesta (Content-Type, ETag), como objeto JSON. Nulo en curso.';
COMMENT ON COLUMN idempotency_keys.response_body IS 'Cuerpo de la respuesta guardada, tal cual se mandó (bytes). Nulo en curso o si no tenía cuerpo.';
COMMENT ON COLUMN idempotency_keys.created_at IS 'Cuándo llegó la primera petición (UTC). La llave caduca 24 horas después.';
COMMENT ON COLUMN idempotency_keys.completed_at IS 'Cuándo se guardó la respuesta (UTC); nulo en curso o fallida.';

ALTER TABLE idempotency_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency_keys FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON idempotency_keys
  USING (company_id = current_company_id())
  WITH CHECK (company_id = current_company_id());
COMMENT ON POLICY company_isolation ON idempotency_keys IS
  'Solo las llaves de la empresa declarada. Sin empresa, ninguna fila.';
-- La API crea, lee y actualiza (completar, marcar fallida o reaprovechar una caducada); nunca borra.
GRANT SELECT, INSERT, UPDATE ON idempotency_keys TO umami_app;

-- ---------------------------------------------------------------------------------------------------------------
-- Formato de cada versión del menú (P-059). Las que ya existen son de la semilla (el catalog.json tal cual).
-- ---------------------------------------------------------------------------------------------------------------
ALTER TABLE menu_snapshots ADD COLUMN format text NOT NULL DEFAULT 'seed' CHECK (format IN ('seed', 'umami.menu/1'));
ALTER TABLE menu_snapshots ALTER COLUMN format DROP DEFAULT;
COMMENT ON COLUMN menu_snapshots.format IS
  'Con qué formato se guardó data: umami.menu/1 (el documento MenuVersionData del contrato, se puede restaurar) o seed (el catalog.json de la semilla, con llaves de texto; no se restaura). P-059.';

-- ---------------------------------------------------------------------------------------------------------------
-- La empresa de una sucursal abierta, para el menú público y la cotización (no tienen sesión, y sin empresa RLS no
-- deja leer nada). Es la única puerta: solo dice de qué empresa es una sucursal que existe y no está archivada.
-- ---------------------------------------------------------------------------------------------------------------
-- branches tiene RLS forzado (también para su dueño): la función, que corre como umami_owner, necesita una política de
-- solo lectura para él, igual que las de auth sobre users, memberships y companies (00007). umami_app no la recibe.
CREATE POLICY definer_functions_read ON branches FOR SELECT TO umami_owner USING (true);
COMMENT ON POLICY definer_functions_read ON branches IS
  'Solo lectura para umami_owner, es decir, para las funciones SECURITY DEFINER (open_branch_company). La API sigue viendo solo su empresa.';

CREATE FUNCTION public.open_branch_company(p_branch_id uuid)
  RETURNS uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$ SELECT b.company_id FROM public.branches b WHERE b.id = p_branch_id AND b.archived_at IS NULL $$;
COMMENT ON FUNCTION public.open_branch_company(uuid) IS
  'Empresa de una sucursal que existe y no está archivada; nulo si no. Para las rutas públicas del menú (sesión 1.3.2), que no tienen sesión de la que salga la empresa.';
REVOKE ALL ON FUNCTION public.open_branch_company(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.open_branch_company(uuid) TO umami_app;

-- ---------------------------------------------------------------------------------------------------------------
-- Nombres únicos solo entre lo no archivado: archivar «Litro» y crear otro «Litro» tiene que poder hacerse.
-- ---------------------------------------------------------------------------------------------------------------
ALTER TABLE categories DROP CONSTRAINT categories_company_id_name_key;
CREATE UNIQUE INDEX categories_company_id_name_key ON categories (company_id, name) WHERE archived_at IS NULL;
ALTER TABLE products DROP CONSTRAINT products_company_id_name_key;
CREATE UNIQUE INDEX products_company_id_name_key ON products (company_id, name) WHERE archived_at IS NULL;
ALTER TABLE variants DROP CONSTRAINT variants_product_id_name_key;
CREATE UNIQUE INDEX variants_product_id_name_key ON variants (product_id, name) WHERE archived_at IS NULL;
ALTER TABLE option_groups DROP CONSTRAINT option_groups_product_id_name_key;
CREATE UNIQUE INDEX option_groups_product_id_name_key ON option_groups (product_id, name) WHERE archived_at IS NULL;
ALTER TABLE options DROP CONSTRAINT options_group_id_name_key;
CREATE UNIQUE INDEX options_group_id_name_key ON options (group_id, name) WHERE archived_at IS NULL;
ALTER TABLE stations DROP CONSTRAINT stations_branch_id_name_key;
CREATE UNIQUE INDEX stations_branch_id_name_key ON stations (branch_id, name) WHERE archived_at IS NULL;
COMMENT ON INDEX categories_company_id_name_key IS 'Nombre único entre las categorías no archivadas de la empresa.';
COMMENT ON INDEX products_company_id_name_key IS 'Nombre único entre los productos no archivados de la empresa.';
COMMENT ON INDEX variants_product_id_name_key IS 'Nombre único entre las presentaciones no archivadas del producto.';
COMMENT ON INDEX option_groups_product_id_name_key IS 'Nombre único entre los grupos no archivados del producto.';
COMMENT ON INDEX options_group_id_name_key IS 'Nombre único entre las opciones no archivadas del grupo.';
COMMENT ON INDEX stations_branch_id_name_key IS 'Nombre único entre las estaciones no archivadas de la sucursal.';

-- +goose Down
DROP INDEX stations_branch_id_name_key;
ALTER TABLE stations ADD CONSTRAINT stations_branch_id_name_key UNIQUE (branch_id, name);
DROP INDEX options_group_id_name_key;
ALTER TABLE options ADD CONSTRAINT options_group_id_name_key UNIQUE (group_id, name);
DROP INDEX option_groups_product_id_name_key;
ALTER TABLE option_groups ADD CONSTRAINT option_groups_product_id_name_key UNIQUE (product_id, name);
DROP INDEX variants_product_id_name_key;
ALTER TABLE variants ADD CONSTRAINT variants_product_id_name_key UNIQUE (product_id, name);
DROP INDEX products_company_id_name_key;
ALTER TABLE products ADD CONSTRAINT products_company_id_name_key UNIQUE (company_id, name);
DROP INDEX categories_company_id_name_key;
ALTER TABLE categories ADD CONSTRAINT categories_company_id_name_key UNIQUE (company_id, name);

DROP FUNCTION public.open_branch_company(uuid);
DROP POLICY definer_functions_read ON branches;
ALTER TABLE menu_snapshots DROP COLUMN format;
DROP TABLE idempotency_keys;
