-- El costo del envío a domicilio (CU-017, ADR-0032, sesión 1.4.5): el tarifario de cada sucursal, la tarifa de lluvia y,
-- en cada entrega, a dónde va y de dónde salió su precio.
--
-- Cómo funciona: la base guarda los renglones; la distancia y el precio los calcula Go (internal/delivery, ADR-0004). El
-- punto de partida es la ubicación de la sucursal (branches.lat y lng), que ya existía: no se guarda dos veces.
--
-- Por qué así: la lluvia se guarda como la hora a la que termina y no como un sí o no, para que se apague sola sin un
-- trabajo programado. Al guardar otro tarifario, el anterior se archiva con sus renglones: se puede saber con cuál se
-- cobró una entrega vieja.

-- +goose Up

CREATE TABLE delivery_settings (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  street_factor_permille integer NOT NULL DEFAULT 1300 CHECK (street_factor_permille BETWEEN 1000 AND 3000),
  max_km integer NULL CHECK (max_km BETWEEN 1 AND 200),
  rain_minutes integer NOT NULL DEFAULT 120 CHECK (rain_minutes BETWEEN 15 AND 720),
  rain_until timestamptz NULL,
  rain_changed_at timestamptz NULL,
  rain_changed_by uuid NULL REFERENCES users (id),
  version integer NOT NULL DEFAULT 0 CHECK (version >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  updated_by uuid NULL REFERENCES users (id),
  PRIMARY KEY (branch_id),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id)
);

COMMENT ON TABLE delivery_settings IS 'Cómo cobra el envío una sucursal, una fila por sucursal; sin fila, valen los valores de fábrica y todo envío queda por confirmar (ADR-0032). Los precios están en delivery_rate_tables y el punto de partida, en branches.lat y lng. RLS por empresa.';
COMMENT ON COLUMN delivery_settings.company_id IS 'Empresa de la sucursal (companies.id).';
COMMENT ON COLUMN delivery_settings.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN delivery_settings.street_factor_permille IS 'Por cuánto se multiplica la línea recta para estimar la distancia por calle, en milésimos (de fábrica, 1300 = 1.3).';
COMMENT ON COLUMN delivery_settings.max_km IS 'Hasta cuántos kilómetros cobrados tiene precio el envío; más lejos queda por confirmar. Nulo = sin distancia máxima propia (nunca más de 200 km).';
COMMENT ON COLUMN delivery_settings.rain_minutes IS 'Minutos que dura encendida la tarifa de lluvia si nadie la apaga (de fábrica, 120).';
COMMENT ON COLUMN delivery_settings.rain_until IS 'A qué hora deja de aplicar la tarifa de lluvia (UTC); nulo si está apagada. Una hora que ya pasó también es apagada.';
COMMENT ON COLUMN delivery_settings.rain_changed_at IS 'Cuándo se encendió o apagó la lluvia por última vez (UTC); nulo si nunca.';
COMMENT ON COLUMN delivery_settings.rain_changed_by IS 'Quién la encendió o apagó por última vez (users.id); nulo si nunca o si fue el sistema.';
COMMENT ON COLUMN delivery_settings.version IS 'Cuántas veces se guardó el tarifario. Es el ETag con que dos personas no se pisan; encender o apagar la lluvia no la cambia.';
COMMENT ON COLUMN delivery_settings.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN delivery_settings.updated_at IS 'Última vez que se guardó el tarifario (UTC).';
COMMENT ON COLUMN delivery_settings.updated_by IS 'Quién lo guardó (users.id); nulo si lo hizo la semilla o el sistema.';

CREATE TABLE delivery_rate_tables (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('normal', 'rain')),
  extra_km_cents bigint NOT NULL CHECK (extra_km_cents BETWEEN 0 AND 1000000),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  -- Para que un renglón solo pueda apuntar a una tabla de su misma empresa y sucursal.
  UNIQUE (company_id, branch_id, id)
);
CREATE UNIQUE INDEX delivery_rate_tables_current_key ON delivery_rate_tables (branch_id, kind) WHERE archived_at IS NULL;
COMMENT ON INDEX delivery_rate_tables_current_key IS 'Una sola tabla vigente de cada tarifa por sucursal.';

COMMENT ON TABLE delivery_rate_tables IS 'Una tabla del tarifario de envío de una sucursal: la normal o la de lluvia. Al guardar otra, la anterior se archiva con sus renglones. RLS por empresa.';
COMMENT ON COLUMN delivery_rate_tables.id IS 'Identificador de la tabla (UUIDv7).';
COMMENT ON COLUMN delivery_rate_tables.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN delivery_rate_tables.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN delivery_rate_tables.kind IS 'Tarifa: normal o rain (la de lluvia, que se enciende cuando el proveedor la pide, CU-017).';
COMMENT ON COLUMN delivery_rate_tables.extra_km_cents IS 'Centavos que se suman por cada kilómetro después del último renglón.';
COMMENT ON COLUMN delivery_rate_tables.archived_at IS 'Cuándo se reemplazó por otra; nulo si está vigente.';
COMMENT ON COLUMN delivery_rate_tables.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN delivery_rate_tables.created_by IS 'Quién la guardó (users.id); nulo si lo hizo la semilla o el sistema.';

CREATE TABLE delivery_rate_bands (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  table_id uuid NOT NULL,
  up_to_km integer NOT NULL CHECK (up_to_km BETWEEN 1 AND 200),
  price_cents bigint NOT NULL CHECK (price_cents BETWEEN 0 AND 1000000),
  PRIMARY KEY (table_id, up_to_km),
  FOREIGN KEY (company_id, branch_id, table_id) REFERENCES delivery_rate_tables (company_id, branch_id, id)
);

COMMENT ON TABLE delivery_rate_bands IS 'Un renglón del tarifario: hasta tantos kilómetros, tanto. No cambia: cambiar un precio guarda otra tabla. RLS por empresa.';
COMMENT ON COLUMN delivery_rate_bands.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN delivery_rate_bands.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN delivery_rate_bands.table_id IS 'La tabla a la que pertenece (delivery_rate_tables.id).';
COMMENT ON COLUMN delivery_rate_bands.up_to_km IS 'Hasta cuántos kilómetros cobrados aplica; empieza donde termina el renglón anterior.';
COMMENT ON COLUMN delivery_rate_bands.price_cents IS 'Precio del envío en centavos.';

ALTER TABLE deliveries
  ADD COLUMN address_lat numeric(9,6) NULL CHECK (address_lat BETWEEN -90 AND 90),
  ADD COLUMN address_lng numeric(9,6) NULL CHECK (address_lng BETWEEN -180 AND 180),
  ADD COLUMN distance_m integer NULL CHECK (distance_m >= 0),
  ADD COLUMN charged_km integer NULL CHECK (charged_km >= 1),
  ADD COLUMN rate_kind text NULL CHECK (rate_kind IN ('normal', 'rain')),
  ADD CONSTRAINT deliveries_location_check CHECK ((address_lat IS NULL) = (address_lng IS NULL)),
  -- Los tres datos del cálculo van juntos, y solo si hay ubicación.
  ADD CONSTRAINT deliveries_quote_check CHECK ((distance_m IS NULL) = (charged_km IS NULL) AND (distance_m IS NULL) = (rate_kind IS NULL)
    AND (distance_m IS NULL OR address_lat IS NOT NULL));

COMMENT ON TABLE deliveries IS 'La entrega de una orden a domicilio, una por orden: a dónde va y cómo se calculó su envío (el importe es orders.delivery_fee_cents). El repartidor llega en la 3.4. Trae datos personales (domicilio y ubicación). RLS por empresa.';
COMMENT ON COLUMN deliveries.address_lat IS 'Latitud que marcó el cliente en el mapa (WGS 84, grados); nula junto con address_lng si no la marcó. Dato personal.';
COMMENT ON COLUMN deliveries.address_lng IS 'Longitud que marcó el cliente en el mapa (WGS 84, grados). Dato personal.';
COMMENT ON COLUMN deliveries.distance_m IS 'Metros por calle con que se calculó el envío: la línea recta por el factor de calles. Nulo si no se pudo calcular.';
COMMENT ON COLUMN deliveries.charged_km IS 'Kilómetros cobrados. Nulo si no se pudo calcular.';
COMMENT ON COLUMN deliveries.rate_kind IS 'Tarifa que aplicó al pedir: normal o rain (lluvia). Nula si no se pudo calcular.';

ALTER TABLE delivery_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE delivery_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON delivery_settings
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE delivery_rate_tables ENABLE ROW LEVEL SECURITY;
ALTER TABLE delivery_rate_tables FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON delivery_rate_tables
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE delivery_rate_bands ENABLE ROW LEVEL SECURITY;
ALTER TABLE delivery_rate_bands FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON delivery_rate_bands
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());

GRANT SELECT, INSERT, UPDATE ON delivery_settings, delivery_rate_tables TO umami_app;
-- Los renglones no se modifican.
GRANT SELECT, INSERT ON delivery_rate_bands TO umami_app;

-- +goose Down
ALTER TABLE deliveries
  DROP CONSTRAINT deliveries_quote_check,
  DROP CONSTRAINT deliveries_location_check,
  DROP COLUMN rate_kind,
  DROP COLUMN charged_km,
  DROP COLUMN distance_m,
  DROP COLUMN address_lng,
  DROP COLUMN address_lat;
COMMENT ON TABLE deliveries IS 'La entrega de una orden a domicilio, una por orden. Hoy guarda a dónde va; la ubicación, la distancia y la tarifa llegan en la 1.4.5 y el repartidor en la 3.4. Trae datos personales (domicilio). RLS por empresa.';
DROP TABLE delivery_rate_bands;
DROP TABLE delivery_rate_tables;
DROP TABLE delivery_settings;
