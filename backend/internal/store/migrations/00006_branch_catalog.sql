-- Ajustes del catálogo por SUCURSAL: dónde se prepara cada cosa (estaciones), qué productos vende y en qué estación,
-- otro precio para una regla, qué está agotado por día y qué estaciones muestra cada pantalla. El menú es de la empresa
-- (00004_catalog); una sucursal sin ajustes vende todo el menú al precio de la empresa (ADR-0022).
-- Modelo: docs/src/conceptos/modelo-de-datos.md §Catálogo.

-- +goose Up

CREATE TABLE stations (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  name text NOT NULL CHECK (name <> ''),
  kind text NOT NULL CHECK (kind IN ('cold', 'hot', 'bar')),
  late_enabled boolean NOT NULL DEFAULT true,
  late_after_minutes integer NOT NULL CHECK (late_after_minutes > 0),
  sort integer NOT NULL DEFAULT 0,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  UNIQUE (company_id, branch_id, id),
  UNIQUE (branch_id, name)
);

COMMENT ON TABLE stations IS 'Lugar de una sucursal donde se prepara algo (barra fría, cocina caliente, barra de bebidas): recibe las comandas de su tipo. RLS por empresa.';
COMMENT ON COLUMN stations.id IS 'Identificador de la estación (UUIDv7).';
COMMENT ON COLUMN stations.company_id IS 'Empresa de la sucursal (companies.id).';
COMMENT ON COLUMN stations.branch_id IS 'Sucursal en la que está (branches.id, de la misma empresa).';
COMMENT ON COLUMN stations.name IS 'Nombre como lo ve el personal («Barra fría»); único en la sucursal.';
COMMENT ON COLUMN stations.kind IS 'Tipo: cold (frío), hot (caliente) o bar (barra). Un producto va a la estación de su products.station_kind, salvo que branch_products diga otra.';
COMMENT ON COLUMN stations.late_enabled IS 'Verdadero si la estación marca como retrasadas las comandas que pasan de late_after_minutes (condición «retrasado», estados.md).';
COMMENT ON COLUMN stations.late_after_minutes IS 'Minutos después de los cuales una comanda se marca retrasada. De fábrica: frío 20, caliente 20, barra 10 (D4).';
COMMENT ON COLUMN stations.sort IS 'Orden en el que se muestran: de menor a mayor.';
COMMENT ON COLUMN stations.archived_at IS 'Cuándo se archivó la estación; nula si está activa.';
COMMENT ON COLUMN stations.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN stations.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN stations.created_by IS 'Quién creó la estación (users.id); nulo si la creó la semilla o el sistema.';

CREATE TABLE branch_products (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  product_id uuid NOT NULL,
  enabled boolean NOT NULL DEFAULT true,
  station_id uuid NULL,
  sort integer NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  PRIMARY KEY (branch_id, product_id),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  FOREIGN KEY (company_id, product_id) REFERENCES products (company_id, id),
  FOREIGN KEY (company_id, branch_id, station_id) REFERENCES stations (company_id, branch_id, id)
);

COMMENT ON TABLE branch_products IS 'Ajuste de un producto en una sucursal: si lo vende y en qué estación se prepara. Sin fila, la sucursal vende el producto en su estación del tipo products.station_kind. RLS por empresa.';
COMMENT ON COLUMN branch_products.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN branch_products.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN branch_products.product_id IS 'El producto del menú de la empresa (products.id).';
COMMENT ON COLUMN branch_products.enabled IS 'Falso si la sucursal no vende este producto (no se ofrece ahí).';
COMMENT ON COLUMN branch_products.station_id IS 'Estación de esta sucursal donde se prepara (stations.id, de la misma sucursal); nula = la de su tipo.';
COMMENT ON COLUMN branch_products.sort IS 'Orden propio del producto en esta sucursal; nulo = el de la empresa.';
COMMENT ON COLUMN branch_products.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN branch_products.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN branch_products.created_by IS 'Quién hizo el ajuste (users.id); nulo si lo hizo la semilla o el sistema.';

CREATE TABLE branch_price_overrides (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  rule_id uuid NOT NULL,
  price_cents bigint NOT NULL CHECK (price_cents > 0),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  PRIMARY KEY (branch_id, rule_id),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  FOREIGN KEY (company_id, rule_id) REFERENCES price_rules (company_id, id)
);

COMMENT ON TABLE branch_price_overrides IS 'Otro precio para una regla en una sucursal. Cambia solo el importe: las condiciones son las de la regla, así que sigue coincidiendo exactamente una regla. RLS por empresa.';
COMMENT ON COLUMN branch_price_overrides.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN branch_price_overrides.branch_id IS 'La sucursal con otro precio (branches.id, de la misma empresa).';
COMMENT ON COLUMN branch_price_overrides.rule_id IS 'La regla del menú de la empresa (price_rules.id).';
COMMENT ON COLUMN branch_price_overrides.price_cents IS 'Precio en centavos con IVA incluido en esta sucursal, en lugar de price_rules.price_cents. Mayor que cero.';
COMMENT ON COLUMN branch_price_overrides.archived_at IS 'Cuándo se quitó el ajuste (la sucursal vuelve al precio de la empresa); nulo si está vigente.';
COMMENT ON COLUMN branch_price_overrides.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN branch_price_overrides.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN branch_price_overrides.created_by IS 'Quién hizo el ajuste (users.id); nulo si lo hizo la semilla o el sistema.';

-- availability_blocks: «agotado» de un producto o de una opción, por día de entrega. El modelo original tenía
-- target_type + target_id; se cambió (sesión 1.1.3) por dos columnas con su llave, porque target_id no podía tener
-- llave foránea y una fila podría haber apuntado a un producto de otra empresa.
CREATE TABLE availability_blocks (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  product_id uuid NULL,
  option_id uuid NULL,
  from_date date NOT NULL,
  to_date date NULL,
  reason text NULL CHECK (reason <> ''),
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  -- Exactamente una de las dos: un producto o una opción.
  CHECK (num_nonnulls(product_id, option_id) = 1),
  CHECK (to_date IS NULL OR to_date >= from_date),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  FOREIGN KEY (company_id, product_id) REFERENCES products (company_id, id),
  FOREIGN KEY (company_id, option_id) REFERENCES options (company_id, id)
);

COMMENT ON TABLE availability_blocks IS 'Un producto o una opción agotados en una sucursal, por día de entrega: «agotado por hoy» no bloquea un pedido programado para otro día (H6). Lo que no tiene precio no se bloquea aquí: no se ofrece por la regla de precio. RLS por empresa.';
COMMENT ON COLUMN availability_blocks.id IS 'Identificador del bloqueo (UUIDv7).';
COMMENT ON COLUMN availability_blocks.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN availability_blocks.branch_id IS 'Sucursal donde está agotado (branches.id, de la misma empresa).';
COMMENT ON COLUMN availability_blocks.product_id IS 'El producto agotado (products.id); nulo si lo agotado es una opción.';
COMMENT ON COLUMN availability_blocks.option_id IS 'La opción agotada (options.id), por ejemplo el pulpo; nula si lo agotado es un producto.';
COMMENT ON COLUMN availability_blocks.from_date IS 'Primer día de entrega (día de operación de la sucursal) en que está agotado.';
COMMENT ON COLUMN availability_blocks.to_date IS 'Último día de entrega en que está agotado; nulo = hasta que alguien lo reactive.';
COMMENT ON COLUMN availability_blocks.reason IS 'Por qué («se acabó el pulpo»); nulo si no se escribió.';
COMMENT ON COLUMN availability_blocks.archived_at IS 'Cuándo se quitó el bloqueo antes de tiempo; nulo si sigue.';
COMMENT ON COLUMN availability_blocks.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN availability_blocks.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN availability_blocks.created_by IS 'Quién marcó el agotado (users.id); nulo si lo hizo el sistema.';

CREATE TABLE device_stations (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  device_id uuid NOT NULL,
  station_id uuid NOT NULL,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  PRIMARY KEY (device_id, station_id),
  -- La pantalla y la estación son de la misma sucursal.
  FOREIGN KEY (company_id, branch_id, device_id) REFERENCES devices (company_id, branch_id, id),
  FOREIGN KEY (company_id, branch_id, station_id) REFERENCES stations (company_id, branch_id, id)
);

COMMENT ON TABLE device_stations IS 'Qué estaciones muestra una pantalla de cocina o de barra; una pantalla puede mostrar varias (CU-009). RLS por empresa.';
COMMENT ON COLUMN device_stations.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN device_stations.branch_id IS 'Sucursal de la pantalla y de la estación (las dos de la misma).';
COMMENT ON COLUMN device_stations.device_id IS 'La pantalla (devices.id).';
COMMENT ON COLUMN device_stations.station_id IS 'Una estación que muestra (stations.id).';
COMMENT ON COLUMN device_stations.archived_at IS 'Cuándo dejó de mostrarla; nulo si la muestra. Volver a mostrarla la reactiva.';
COMMENT ON COLUMN device_stations.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN device_stations.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN device_stations.created_by IS 'Quién la asignó (users.id); nulo si lo hizo la semilla o el sistema.';

ALTER TABLE stations ENABLE ROW LEVEL SECURITY;
ALTER TABLE stations FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON stations
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE branch_products ENABLE ROW LEVEL SECURITY;
ALTER TABLE branch_products FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON branch_products
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE branch_price_overrides ENABLE ROW LEVEL SECURITY;
ALTER TABLE branch_price_overrides FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON branch_price_overrides
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE availability_blocks ENABLE ROW LEVEL SECURITY;
ALTER TABLE availability_blocks FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON availability_blocks
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE device_stations ENABLE ROW LEVEL SECURITY;
ALTER TABLE device_stations FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON device_stations
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());

GRANT SELECT, INSERT, UPDATE ON stations, branch_products, branch_price_overrides, availability_blocks,
  device_stations TO umami_app;

-- +goose Down
DROP TABLE device_stations;
DROP TABLE availability_blocks;
DROP TABLE branch_price_overrides;
DROP TABLE branch_products;
DROP TABLE stations;
