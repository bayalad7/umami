-- La confirmación y el seguimiento del pedido (CU-003, ADR-0033, sesión 1.4.6): el enlace con el que el cliente ve cómo va
-- su orden, la cuenta de la sucursal para quien paga por transferencia y su WhatsApp.
--
-- Cómo funciona: el celular genera el enlace (umr_ y 256 bits al azar) y lo manda con el pedido; aquí solo se guarda su
-- huella. Quien abre el enlace no tiene sesión, así que la única puerta antes de saber la empresa es open_tracking, que
-- con la huella devuelve SOLO la empresa, la sucursal y la orden (igual que open_storefront de la 00013). Con ellas, Go
-- declara la empresa y lee lo demás con RLS normal.
--
-- Por qué la cuenta va en su propia tabla: decide a dónde llega el dinero de los clientes. Cambiarla archiva la anterior,
-- y así se sabe quién la cambió, cuándo y cuál era.

-- +goose Up

ALTER TABLE orders ADD COLUMN tracking_token_hash char(64) NULL CHECK (tracking_token_hash ~ '^[0-9a-f]{64}$');
ALTER TABLE orders ADD CONSTRAINT orders_tracking_token_key UNIQUE (tracking_token_hash);
COMMENT ON COLUMN orders.tracking_token_hash IS 'Huella SHA-256 (hexadecimal) del enlace de seguimiento del cliente (umr_…), única en todo Umami. El enlace no se guarda. Nula si la orden no vino de la web o si es anterior a la sesión 1.4.6. ADR-0033.';

ALTER TABLE branch_settings ADD COLUMN whatsapp_phone text NULL CHECK (whatsapp_phone ~ '^\+[1-9][0-9]{9,14}$');
COMMENT ON COLUMN branch_settings.whatsapp_phone IS 'WhatsApp de la sucursal para sus clientes, con código de país (+523120000000); nulo si no tiene y no se ofrece escribirle. Es aparte de branches.phone, que puede ser fijo. Cambia con online_version.';

CREATE TABLE branch_transfer_accounts (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  bank_name text NOT NULL CHECK (bank_name <> '' AND char_length(bank_name) <= 60),
  holder_name text NOT NULL CHECK (holder_name <> '' AND char_length(holder_name) <= 120),
  clabe char(18) NOT NULL CHECK (clabe ~ '^[0-9]{18}$'),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  archived_by uuid NULL REFERENCES users (id),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id)
);
CREATE UNIQUE INDEX branch_transfer_accounts_current_key ON branch_transfer_accounts (branch_id) WHERE archived_at IS NULL;
COMMENT ON INDEX branch_transfer_accounts_current_key IS 'Una sola cuenta vigente por sucursal.';

COMMENT ON TABLE branch_transfer_accounts IS 'La cuenta que una sucursal enseña a los clientes que pagan por transferencia (ADR-0033). Una vigente por sucursal; al cambiarla, la anterior se archiva y queda quién lo hizo. RLS por empresa.';
COMMENT ON COLUMN branch_transfer_accounts.id IS 'Identificador (UUIDv7).';
COMMENT ON COLUMN branch_transfer_accounts.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN branch_transfer_accounts.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN branch_transfer_accounts.bank_name IS 'Banco, como lo busca el cliente en su app; hasta 60 caracteres.';
COMMENT ON COLUMN branch_transfer_accounts.holder_name IS 'Titular, como aparece al transferir; hasta 120 caracteres.';
COMMENT ON COLUMN branch_transfer_accounts.clabe IS 'CLABE interbancaria, 18 dígitos. El último es su dígito verificador y lo revisa Go antes de guardar.';
COMMENT ON COLUMN branch_transfer_accounts.archived_at IS 'Cuándo se cambió por otra o se quitó; nulo si está vigente.';
COMMENT ON COLUMN branch_transfer_accounts.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN branch_transfer_accounts.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN branch_transfer_accounts.created_by IS 'Quién la puso (users.id); nulo si lo hizo la semilla o el sistema.';
COMMENT ON COLUMN branch_transfer_accounts.archived_by IS 'Quién la cambió o la quitó (users.id); nulo si está vigente o si lo hizo la semilla o el sistema.';

ALTER TABLE branch_transfer_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE branch_transfer_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON branch_transfer_accounts
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
-- La API agrega y archiva; no puede cambiar una cuenta ya guardada ni borrarla.
GRANT SELECT, INSERT ON branch_transfer_accounts TO umami_app;
GRANT UPDATE (archived_at, archived_by, updated_at) ON branch_transfer_accounts TO umami_app;

-- orders tiene RLS forzado también para su dueño: la función, que corre como umami_owner, necesita poder leerla, igual que
-- branches en la 00011. umami_app no recibe esta política.
CREATE POLICY definer_functions_read ON orders FOR SELECT TO umami_owner USING (true);
COMMENT ON POLICY definer_functions_read ON orders IS
  'Solo lectura para umami_owner, es decir, para las funciones SECURITY DEFINER (open_tracking). La API sigue viendo solo su empresa.';

CREATE FUNCTION public.open_tracking(p_token_hash text)
  RETURNS TABLE (company_id uuid, branch_id uuid, order_id uuid)
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$ SELECT o.company_id, o.branch_id, o.id FROM public.orders o WHERE o.tracking_token_hash = p_token_hash::char(64) $$;
COMMENT ON FUNCTION public.open_tracking(text) IS
  'Empresa, sucursal y orden de la huella de un enlace de seguimiento; ninguna fila si no existe. Que el enlace siga vigente lo decide Go. Para la página de seguimiento (ADR-0033), que no tiene sesión de la que salga la empresa.';
REVOKE ALL ON FUNCTION public.open_tracking(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.open_tracking(text) TO umami_app;

-- +goose Down
DROP FUNCTION public.open_tracking(text);
DROP POLICY definer_functions_read ON orders;
DROP TABLE branch_transfer_accounts;
ALTER TABLE branch_settings DROP COLUMN whatsapp_phone;
ALTER TABLE orders DROP CONSTRAINT orders_tracking_token_key;
ALTER TABLE orders DROP COLUMN tracking_token_hash;
