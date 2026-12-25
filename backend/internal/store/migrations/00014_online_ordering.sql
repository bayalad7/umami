-- Los pedidos en línea de una sucursal (CU-025, ADR-0030, sesión 1.4.3): su configuración y si están en pausa
-- (branch_settings), las formas de pago que acepta (branch_payment_options), los días y horas en que recibe pedidos
-- (service_hours) y los días cerrados (closed_days).
--
-- Cómo funciona: la base guarda la configuración; qué horas se le ofrecen al cliente lo calcula Go
-- (internal/ordering, ADR-0004) con la zona horaria y el inicio del día de operación de la sucursal. Una sucursal sin
-- filas aquí usa los valores de fábrica y, como no tiene horarios, no recibe pedidos en línea.
--
-- Por qué así: el modelo original (sesión 0.3.3) guardaba una fila por cada hora (13:00, 13:30…). Un rango con su paso
-- dice lo mismo en una fila, se edita como lo piensa el administrador («de 13:00 a 17:00, cada 30 minutos») y permite
-- rangos que cruzan la medianoche. Que dos rangos no se encimen lo revisa Go, porque depende de cuándo empieza el día.
-- Nada se borra: al guardar horarios nuevos, los anteriores se archivan.

-- +goose Up

CREATE TABLE branch_settings (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  online_orders_paused boolean NOT NULL DEFAULT false,
  online_cutoff_time time NULL,
  prep_minutes integer NOT NULL DEFAULT 30 CHECK (prep_minutes BETWEEN 0 AND 1440),
  max_days_ahead integer NOT NULL DEFAULT 14 CHECK (max_days_ahead BETWEEN 0 AND 60),
  online_version integer NOT NULL DEFAULT 0 CHECK (online_version >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  updated_by uuid NULL REFERENCES users (id),
  PRIMARY KEY (branch_id),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id)
);

COMMENT ON TABLE branch_settings IS 'Configuración de una sucursal, una fila por sucursal; sin fila, valen los valores de fábrica. Hoy, la de los pedidos en línea (CU-025, ADR-0030); los avisos de pedido sin atender llegan en la 1.5. RLS por empresa.';
COMMENT ON COLUMN branch_settings.company_id IS 'Empresa de la sucursal (companies.id).';
COMMENT ON COLUMN branch_settings.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN branch_settings.online_orders_paused IS 'Verdadero si el administrador pausó los pedidos en línea: la web no crea órdenes hasta que se reanuden. No afecta a sala, mostrador ni a las órdenes ya recibidas.';
COMMENT ON COLUMN branch_settings.online_cutoff_time IS 'Hora de corte, en el reloj de la sucursal: hasta esa hora del día de operación anterior se puede pedir para un día. No aplica a los pedidos del mismo día. Nula = sin corte.';
COMMENT ON COLUMN branch_settings.prep_minutes IS 'Minutos de preparación (de fábrica, 30): la anticipación mínima de una hora de hoy y cuánto antes pasa a cocina un pedido programado (CU-010).';
COMMENT ON COLUMN branch_settings.max_days_ahead IS 'Con cuántos días de operación de anticipación se puede programar un pedido (de fábrica, 14); 0 = solo para hoy.';
COMMENT ON COLUMN branch_settings.online_version IS 'Cuántas veces se guardó la configuración de pedidos en línea (corte, minutos, días, formas de pago y horarios). Es el ETag con que dos personas no se pisan; pausar o cerrar un día no la cambia.';
COMMENT ON COLUMN branch_settings.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN branch_settings.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN branch_settings.updated_by IS 'Quién hizo el último cambio (users.id); nulo si lo hizo la semilla o el sistema.';

CREATE TABLE branch_payment_options (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  service_mode text NOT NULL CHECK (service_mode IN ('pickup', 'delivery')),
  method text NOT NULL CHECK (method IN ('cash', 'transfer')),
  timing text NOT NULL CHECK (timing IN ('prepay', 'on_receipt')),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  PRIMARY KEY (branch_id, service_mode, method, timing),
  -- El efectivo siempre se paga al recibir.
  CHECK (method <> 'cash' OR timing = 'on_receipt'),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id)
);

COMMENT ON TABLE branch_payment_options IS 'Formas de pago que una sucursal acepta en los pedidos en línea, por modalidad. Dejar de aceptar una la archiva; volver a aceptarla reactiva la misma fila. RLS por empresa.';
COMMENT ON COLUMN branch_payment_options.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN branch_payment_options.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN branch_payment_options.service_mode IS 'Modalidad: pickup (para recoger) o delivery (a domicilio).';
COMMENT ON COLUMN branch_payment_options.method IS 'Cómo paga el cliente: cash (efectivo) o transfer (transferencia). La tarjeta y el pago en línea llegan en la 3.2.';
COMMENT ON COLUMN branch_payment_options.timing IS 'Cuándo paga: prepay (por adelantado, antes de preparar) u on_receipt (al recibir o recoger).';
COMMENT ON COLUMN branch_payment_options.archived_at IS 'Cuándo se dejó de aceptar; nulo si se acepta.';
COMMENT ON COLUMN branch_payment_options.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN branch_payment_options.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN branch_payment_options.created_by IS 'Quién la agregó (users.id); nulo si lo hizo la semilla o el sistema.';

CREATE TABLE service_hours (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  weekday smallint NOT NULL CHECK (weekday BETWEEN 0 AND 6),
  service_mode text NOT NULL CHECK (service_mode IN ('pickup', 'delivery')),
  starts_at time NOT NULL,
  ends_at time NOT NULL,
  slot_minutes integer NOT NULL CHECK (slot_minutes BETWEEN 5 AND 240),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id)
);
-- Las consultas piden los horarios vigentes de una sucursal.
CREATE INDEX service_hours_current_idx ON service_hours (branch_id) WHERE archived_at IS NULL;
COMMENT ON INDEX service_hours_current_idx IS 'Los horarios vigentes de una sucursal.';

COMMENT ON TABLE service_hours IS 'Días y horas en que una sucursal recibe pedidos en línea: un rango de un día de operación en una modalidad, con una hora cada slot_minutes. Al guardar horarios nuevos, los anteriores se archivan. RLS por empresa.';
COMMENT ON COLUMN service_hours.id IS 'Identificador del rango (UUIDv7).';
COMMENT ON COLUMN service_hours.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN service_hours.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN service_hours.weekday IS 'Día de operación de la semana, de 0 (domingo) a 6 (sábado). La 01:00 del viernes de operación es la madrugada del sábado.';
COMMENT ON COLUMN service_hours.service_mode IS 'Modalidad: pickup (para recoger) o delivery (a domicilio).';
COMMENT ON COLUMN service_hours.starts_at IS 'Primera hora que se ofrece, en el reloj de la sucursal.';
COMMENT ON COLUMN service_hours.ends_at IS 'Hasta qué hora, incluida, en el reloj de la sucursal; si es menor que starts_at, es del día siguiente del calendario.';
COMMENT ON COLUMN service_hours.slot_minutes IS 'Cada cuántos minutos se ofrece una hora (de 5 a 240).';
COMMENT ON COLUMN service_hours.archived_at IS 'Cuándo se reemplazó por otros horarios; nulo si está vigente.';
COMMENT ON COLUMN service_hours.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN service_hours.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN service_hours.created_by IS 'Quién lo guardó (users.id); nulo si lo hizo la semilla o el sistema.';

CREATE TABLE closed_days (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  day date NOT NULL,
  reason text NULL CHECK (reason <> '' AND char_length(reason) <= 120),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  PRIMARY KEY (branch_id, day),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id)
);

COMMENT ON TABLE closed_days IS 'Días en que una sucursal no recibe pedidos en línea (festivos y cierres). No cancela las órdenes ya recibidas para ese día. RLS por empresa.';
COMMENT ON COLUMN closed_days.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN closed_days.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN closed_days.day IS 'Día de operación cerrado.';
COMMENT ON COLUMN closed_days.reason IS 'Por qué se cierra («Navidad»), para el personal, hasta 120 caracteres; nulo si no se dijo.';
COMMENT ON COLUMN closed_days.archived_at IS 'Cuándo se volvió a abrir el día; nulo si sigue cerrado. Cerrarlo otra vez reactiva la misma fila.';
COMMENT ON COLUMN closed_days.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN closed_days.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN closed_days.created_by IS 'Quién cerró el día (users.id); nulo si lo hizo la semilla o el sistema.';

ALTER TABLE branch_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE branch_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON branch_settings
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE branch_payment_options ENABLE ROW LEVEL SECURITY;
ALTER TABLE branch_payment_options FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON branch_payment_options
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE service_hours ENABLE ROW LEVEL SECURITY;
ALTER TABLE service_hours FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON service_hours
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE closed_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE closed_days FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON closed_days
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());

GRANT SELECT, INSERT, UPDATE ON branch_settings, branch_payment_options, service_hours, closed_days TO umami_app;

-- +goose Down
DROP TABLE closed_days;
DROP TABLE service_hours;
DROP TABLE branch_payment_options;
DROP TABLE branch_settings;
