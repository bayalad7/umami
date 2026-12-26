-- Los eventos en tiempo real (ADR-0006, ADR-0034; sesión 1.5.1): qué cambió, en qué orden, y los boletos con los que una
-- pantalla abre el WebSocket. El contrato de los eventos es contracts/asyncapi.yaml.
--
-- Cómo funciona: la transacción que cambia algo escribe su evento como ÚLTIMO paso (store.InCompanyEmitting). Para darle
-- número suma uno al contador de su empresa, y esa fila queda con candado hasta que la transacción termina. Otra de la misma
-- empresa espera ahí, así que el orden de los números es el orden en que se confirmaron los cambios, y si una se deshace su
-- número no se gasta. Un aviso de PostgreSQL (NOTIFY) sale al confirmar y despierta a los servidores.
--
-- Por qué así: con una identity, la transacción que tomó el 5 puede confirmar después de la del 6. Una tablet que ya recibió
-- el 6 y se reconecta pediría «del 6 en adelante» y nunca vería el 5: un pedido perdido (P-048).

-- +goose Up

CREATE TABLE event_counters (
  company_id uuid PRIMARY KEY REFERENCES companies (id),
  last_seq bigint NOT NULL CHECK (last_seq > 0),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE event_counters IS 'El número del último evento de cada empresa (ADR-0034). Su fila es también el candado que pone en fila las transacciones que escriben eventos. RLS por empresa.';
COMMENT ON COLUMN event_counters.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN event_counters.last_seq IS 'El seq del último evento; el siguiente es uno más. Sin fila, la empresa no tiene eventos.';
COMMENT ON COLUMN event_counters.updated_at IS 'Cuándo se tomó el último número (UTC).';
ALTER TABLE event_counters ENABLE ROW LEVEL SECURITY;
ALTER TABLE event_counters FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON event_counters
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
GRANT SELECT, INSERT, UPDATE ON event_counters TO umami_app;

CREATE TABLE domain_events (
  company_id uuid NOT NULL REFERENCES companies (id),
  seq bigint NOT NULL CHECK (seq > 0),
  id uuid NOT NULL DEFAULT uuidv7() UNIQUE,
  branch_id uuid NULL,
  type text NOT NULL CHECK (type ~ '^[a-z]+\.[a-z_]+$'),
  aggregate_type text NOT NULL CHECK (aggregate_type IN ('order', 'item', 'ticket', 'check', 'payment', 'delivery', 'shift', 'approval')),
  aggregate_id uuid NOT NULL,
  version smallint NOT NULL DEFAULT 1 CHECK (version > 0),
  actor_id uuid NULL REFERENCES users (id),
  data jsonb NOT NULL CHECK (jsonb_typeof(data) = 'object'),
  occurred_at timestamptz NOT NULL,
  PRIMARY KEY (company_id, seq),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  -- order.confirmed es de una orden: el tipo empieza con su entidad.
  CHECK (split_part(type, '.', 1) = aggregate_type)
);
COMMENT ON TABLE domain_events IS 'Cada cambio que las pantallas tienen que saber (docs: estados.md; contrato: asyncapi.yaml), escrito en la misma transacción que el cambio. Con él se avisa por WebSocket y se le reenvía lo perdido a quien se reconecta (ADR-0034). No se modifica. RLS por empresa.';
COMMENT ON COLUMN domain_events.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN domain_events.seq IS 'Su número en la empresa, seguido y en el orden en que se confirmaron los cambios (event_counters).';
COMMENT ON COLUMN domain_events.id IS 'Identificador del evento (UUIDv7), para que quien lo reciba dos veces lo reconozca.';
COMMENT ON COLUMN domain_events.branch_id IS 'Sucursal del cambio (branches.id, de la misma empresa); nula si es de toda la empresa.';
COMMENT ON COLUMN domain_events.type IS 'Qué pasó: entidad y transición, como order.received. Los valores son los de estados.md y asyncapi.yaml.';
COMMENT ON COLUMN domain_events.aggregate_type IS 'La entidad que cambió: order, item, ticket, check, payment, delivery, shift o approval.';
COMMENT ON COLUMN domain_events.aggregate_id IS 'El id de lo que cambió, en la tabla de su entidad.';
COMMENT ON COLUMN domain_events.version IS 'Versión del formato de data. Sube si un cambio rompe a quien ya lo lee.';
COMMENT ON COLUMN domain_events.actor_id IS 'La persona que hizo el cambio (users.id); nula si fue el cliente o el sistema.';
COMMENT ON COLUMN domain_events.data IS 'Los ids y lo que cambió, no el objeto completo. Sin datos personales del cliente: esto lo ve cualquier pantalla suscrita.';
COMMENT ON COLUMN domain_events.occurred_at IS 'Cuándo pasó (UTC).';
ALTER TABLE domain_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE domain_events FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON domain_events
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
-- La API agrega y lee. Un evento ya enviado no se puede reescribir ni borrar.
GRANT SELECT, INSERT ON domain_events TO umami_app;

CREATE TABLE realtime_tickets (
  token_hash text PRIMARY KEY CHECK (token_hash ~ '^[0-9a-f]{64}$'),
  session_id uuid NULL REFERENCES sessions (id),
  order_id uuid NULL REFERENCES orders (id),
  created_at timestamptz NOT NULL,
  expires_at timestamptz NOT NULL,
  CHECK (expires_at > created_at),
  -- O es de una sesión del personal, o es del enlace de un pedido. Nunca de los dos.
  CHECK (num_nonnulls(session_id, order_id) = 1)
);
CREATE INDEX realtime_tickets_expires_at_idx ON realtime_tickets (expires_at);
COMMENT ON TABLE realtime_tickets IS 'Boletos sin usar para abrir el WebSocket (ADR-0026 §12): duran 30 segundos y sirven una vez. Usarlo lo borra, y pedir uno nuevo borra los vencidos: aquí nunca se acumulan. RLS forzado solo para umami_owner; la API los toca por las funciones de auth.';
COMMENT ON COLUMN realtime_tickets.token_hash IS 'Huella SHA-256 (hexadecimal) del boleto umt_…; nunca el boleto.';
COMMENT ON COLUMN realtime_tickets.session_id IS 'La sesión del personal que lo pidió (sessions.id); nula si es del seguimiento de un cliente.';
COMMENT ON COLUMN realtime_tickets.order_id IS 'El pedido que sigue el cliente (orders.id), del que salen su empresa y su sucursal; nulo si es de una sesión.';
COMMENT ON COLUMN realtime_tickets.created_at IS 'Cuándo se pidió (UTC).';
COMMENT ON COLUMN realtime_tickets.expires_at IS 'Hasta cuándo sirve (UTC): 30 segundos después de pedirlo.';
ALTER TABLE realtime_tickets ENABLE ROW LEVEL SECURITY;
ALTER TABLE realtime_tickets FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON realtime_tickets TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON POLICY auth_functions_only ON realtime_tickets IS
  'Solo umami_owner, es decir, las funciones SECURITY DEFINER de auth. umami_app no tiene permisos sobre la tabla.';

-- issue_realtime_ticket: guarda un boleto. O trae sesión, o trae pedido.
-- StatementBegin y StatementEnd: goose separa las sentencias por «;», y esta función tiene dos adentro.
-- +goose StatementBegin
CREATE FUNCTION auth.issue_realtime_ticket(
  p_token_hash text, p_session_id uuid, p_order_id uuid, p_now timestamptz, p_expires_at timestamptz
)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    DELETE FROM public.realtime_tickets WHERE expires_at <= p_now;
    INSERT INTO public.realtime_tickets (token_hash, session_id, order_id, created_at, expires_at)
    VALUES (p_token_hash, p_session_id, p_order_id, p_now, p_expires_at);
  $$;
-- +goose StatementEnd
COMMENT ON FUNCTION auth.issue_realtime_ticket(text, uuid, uuid, timestamptz, timestamptz) IS
  'Guarda la huella de un boleto del WebSocket, de una sesión o de un pedido, y borra los vencidos. Quién puede pedirlo y cuánto dura lo decide Go. ADR-0026 §12.';

-- use_realtime_ticket: gasta un boleto. Un DELETE toma la fila con candado: de dos usos a la vez, el segundo ya no la
-- encuentra.
CREATE FUNCTION auth.use_realtime_ticket(p_token_hash text, p_now timestamptz)
  RETURNS TABLE (session_id uuid, company_id uuid, branch_id uuid, order_id uuid)
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    WITH used AS (
      DELETE FROM public.realtime_tickets t WHERE t.token_hash = p_token_hash AND t.expires_at > p_now
      RETURNING t.session_id, t.order_id
    )
    SELECT u.session_id, o.company_id, o.branch_id, u.order_id
    FROM used u LEFT JOIN public.orders o ON o.id = u.order_id
  $$;
COMMENT ON FUNCTION auth.use_realtime_ticket(text, timestamptz) IS
  'Gasta un boleto vigente y dice de qué sesión o de qué pedido es; ninguna fila si no existe, ya se usó o venció. ADR-0026 §12.';

-- session_by_id: la sesión de una conexión abierta, para revisar en cada latido que siga sirviendo. Las mismas columnas que
-- session_by_token y además por qué se cerró, para decírselo a la pantalla.
CREATE FUNCTION auth.session_by_id(p_session_id uuid)
  RETURNS TABLE (
    id uuid, kind text, user_id uuid, company_id uuid, created_at timestamptz, last_used_at timestamptz,
    idle_timeout interval, expires_at timestamptz, revoked_at timestamptz, user_archived boolean,
    device_id uuid, device_branch_id uuid, device_archived boolean, must_change_pin boolean, revoked_reason text
  )
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    SELECT s.id, s.kind, s.user_id, s.company_id, s.created_at, s.last_used_at, s.idle_timeout, s.expires_at,
           s.revoked_at, (u.archived_at IS NOT NULL), s.device_id, d.branch_id, (d.archived_at IS NOT NULL),
           s.must_change_pin, coalesce(s.revoked_reason, '')
    FROM public.sessions s
    JOIN public.users u ON u.id = s.user_id
    LEFT JOIN public.devices d ON d.id = s.device_id
    WHERE s.id = p_session_id
  $$;
COMMENT ON FUNCTION auth.session_by_id(uuid) IS
  'La sesión con ese id (abierta o no), con las mismas columnas que session_by_token y por qué se cerró (vacío si sigue abierta). La usa el WebSocket para revisar que la sesión de una conexión siga abierta; Go decide si sirve. ADR-0034.';

REVOKE ALL ON FUNCTION auth.issue_realtime_ticket(text, uuid, uuid, timestamptz, timestamptz),
  auth.use_realtime_ticket(text, timestamptz), auth.session_by_id(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION auth.issue_realtime_ticket(text, uuid, uuid, timestamptz, timestamptz),
  auth.use_realtime_ticket(text, timestamptz), auth.session_by_id(uuid) TO umami_app;

-- +goose Down
DROP FUNCTION auth.session_by_id(uuid);
DROP FUNCTION auth.use_realtime_ticket(text, timestamptz);
DROP FUNCTION auth.issue_realtime_ticket(text, uuid, uuid, timestamptz, timestamptz);
DROP TABLE realtime_tickets;
DROP TABLE domain_events;
DROP TABLE event_counters;
