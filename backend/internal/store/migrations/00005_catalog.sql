-- Catálogo de la EMPRESA: el menú (productos, presentaciones, preguntas y respuestas, reglas de precio), sus perfiles
-- de impuesto y sus versiones guardadas. Modelo: docs/src/conceptos/modelo-de-datos.md §Catálogo; reglas: ADR-0022.
-- Los ajustes de cada sucursal van en 00006_branch_catalog; los catálogos de impuestos del SAT, en 00004_tax_catalogs.
--
-- Además de la empresa (ADR-0023 §1), las llaves compuestas impiden mezclar piezas de productos distintos:
--   - una variante, un grupo o una regla son de un producto, y todo lo que los usa repite ese producto en la llave;
--   - una opción es de un grupo, y la condición o la opción por omisión que la usa repite ese grupo.
-- Así, una regla del ceviche no puede mirar el grupo «sabor» del aguachile, ni el picor por omisión de un grupo puede
-- ser una opción de otro grupo, aunque alguien se equivoque al guardar.

-- +goose Up

CREATE TABLE tax_profiles (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL REFERENCES companies (id),
  name text NOT NULL CHECK (name <> ''),
  tax_object_code char(2) NOT NULL REFERENCES tax_objects (code),
  included_in_price boolean NOT NULL DEFAULT true,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  UNIQUE (company_id, id),
  UNIQUE (company_id, name)
);

COMMENT ON TABLE tax_profiles IS
  'Perfil de impuesto de los productos de una empresa («IVA 16 %», «Cerveza: IEPS 26.5 % e IVA 16 %»): si es objeto de impuesto y, en tax_profile_lines, qué impuestos se trasladan. RLS por empresa.';
COMMENT ON COLUMN tax_profiles.id IS 'Identificador del perfil (UUIDv7).';
COMMENT ON COLUMN tax_profiles.company_id IS 'Empresa dueña del perfil (companies.id).';
COMMENT ON COLUMN tax_profiles.name IS 'Nombre para el administrador («IVA 16 %», «Cerveza: IVA e IEPS»); único en la empresa.';
COMMENT ON COLUMN tax_profiles.tax_object_code IS 'Si el concepto es objeto de impuesto: clave del catálogo c_ObjetoImp del SAT (tax_objects.code; 02 = sí objeto de impuesto).';
COMMENT ON COLUMN tax_profiles.included_in_price IS 'Verdadero si los precios del menú ya incluyen el impuesto (lo normal en México; ADR-0012).';
COMMENT ON COLUMN tax_profiles.archived_at IS 'Cuándo se archivó el perfil; nulo si está activo. Nada se borra.';
COMMENT ON COLUMN tax_profiles.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN tax_profiles.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN tax_profiles.created_by IS 'Quién creó el perfil (users.id); nulo si lo creó la semilla o el sistema.';

CREATE TABLE tax_profile_lines (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  profile_id uuid NOT NULL,
  tax_code char(3) NOT NULL REFERENCES taxes (code),
  factor_type text NOT NULL REFERENCES tax_factor_types (code),
  tax_rate_id integer NULL,
  -- Siempre true: el perfil de un producto solo TRASLADA impuestos. Existe para que las llaves de abajo exijan que el
  -- impuesto y el renglón del catálogo permitan el traslado. Las retenciones dependen del receptor de la factura (sesión 3.1).
  is_transfer boolean NOT NULL DEFAULT true CHECK (is_transfer),
  rate_micros bigint NULL CHECK (rate_micros >= 0),
  sort integer NOT NULL DEFAULT 0,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  -- Exento no lleva valor ni renglón del catálogo; Tasa y Cuota llevan los dos.
  CHECK ((factor_type = 'Exento') = (tax_rate_id IS NULL AND rate_micros IS NULL)),
  CHECK ((tax_rate_id IS NULL) = (rate_micros IS NULL)),
  FOREIGN KEY (company_id, profile_id) REFERENCES tax_profiles (company_id, id),
  -- El impuesto permite trasladarse, aunque sea exento (el ISR solo se retiene).
  FOREIGN KEY (tax_code, is_transfer) REFERENCES taxes (code, allows_transfer),
  -- El renglón de c_TasaOCuota es del mismo impuesto y factor, y permite trasladar.
  FOREIGN KEY (tax_rate_id, tax_code, factor_type, is_transfer) REFERENCES tax_rates (id, tax_code, factor_type, allows_transfer),
  UNIQUE (profile_id, tax_code)
);

COMMENT ON TABLE tax_profile_lines IS 'Los impuestos que traslada un perfil, uno por renglón (la cerveza: IEPS e IVA). Solo traslados: las retenciones dependen del receptor de la factura y se resuelven al facturar (sesión 3.1). El valor tiene que estar en el catálogo c_TasaOCuota (catalog.ValidateTaxProfile). RLS por empresa.';
COMMENT ON COLUMN tax_profile_lines.id IS 'Identificador del renglón (UUIDv7).';
COMMENT ON COLUMN tax_profile_lines.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN tax_profile_lines.profile_id IS 'Perfil al que pertenece (tax_profiles.id, de la misma empresa).';
COMMENT ON COLUMN tax_profile_lines.tax_code IS 'Impuesto que se traslada: clave de c_Impuesto (taxes.code; 002 IVA, 003 IEPS). Uno por perfil.';
COMMENT ON COLUMN tax_profile_lines.factor_type IS 'Cómo se calcula: clave de c_TipoFactor (tax_factor_types.code): Tasa, Cuota o Exento.';
COMMENT ON COLUMN tax_profile_lines.tax_rate_id IS 'Renglón de c_TasaOCuota (tax_rates.id) que permite este valor, del mismo impuesto y factor y para traslado; nulo si es Exento.';
COMMENT ON COLUMN tax_profile_lines.is_transfer IS 'Siempre verdadero: el perfil solo traslada. Sirve para que la llave exija un renglón del catálogo que permita el traslado.';
COMMENT ON COLUMN tax_profile_lines.rate_micros IS 'Tasa o cuota en millonésimas (0.160000 = 160000), igual al valor fijo del renglón o dentro de su rango; nula si es Exento. Entero, sin decimales (ADR-0012).';
COMMENT ON COLUMN tax_profile_lines.sort IS 'Orden de cálculo: primero el IEPS y después el IVA (la base del IVA incluye el IEPS; se confirma en la sesión 3.1, P-041).';
COMMENT ON COLUMN tax_profile_lines.archived_at IS 'Cuándo se quitó el renglón; nulo si está vigente.';
COMMENT ON COLUMN tax_profile_lines.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN tax_profile_lines.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN tax_profile_lines.created_by IS 'Quién creó el renglón (users.id); nulo si lo creó la semilla o el sistema.';

CREATE TABLE categories (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL REFERENCES companies (id),
  name text NOT NULL CHECK (name <> ''),
  sort integer NOT NULL DEFAULT 0,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  UNIQUE (company_id, id),
  UNIQUE (company_id, name)
);

COMMENT ON TABLE categories IS 'Sección del menú de una empresa (Ceviches, Micheladas, Refrescos). RLS por empresa.';
COMMENT ON COLUMN categories.id IS 'Identificador de la sección (UUIDv7).';
COMMENT ON COLUMN categories.company_id IS 'Empresa dueña del menú (companies.id).';
COMMENT ON COLUMN categories.name IS 'Nombre de la sección como lo ve el cliente; único en la empresa.';
COMMENT ON COLUMN categories.sort IS 'Orden en el menú: de menor a mayor.';
COMMENT ON COLUMN categories.archived_at IS 'Cuándo se archivó la sección; nulo si está activa.';
COMMENT ON COLUMN categories.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN categories.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN categories.created_by IS 'Quién creó la sección (users.id); nulo si la creó la semilla o el sistema.';

CREATE TABLE products (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL REFERENCES companies (id),
  category_id uuid NOT NULL,
  name text NOT NULL CHECK (name <> ''),
  description text NULL CHECK (description <> ''),
  station_kind text NOT NULL CHECK (station_kind IN ('cold', 'hot', 'bar')),
  tax_profile_id uuid NOT NULL,
  sort integer NOT NULL DEFAULT 0,
  image_url text NULL CHECK (image_url <> ''),
  active boolean NOT NULL DEFAULT true,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  FOREIGN KEY (company_id, category_id) REFERENCES categories (company_id, id),
  FOREIGN KEY (company_id, tax_profile_id) REFERENCES tax_profiles (company_id, id),
  UNIQUE (company_id, id),
  UNIQUE (company_id, name)
);

COMMENT ON TABLE products IS 'Lo que vende una empresa (ceviche, michelada, Coca Cola). El menú es de la empresa; cada sucursal solo lo ajusta (branch_products). RLS por empresa.';
COMMENT ON COLUMN products.id IS 'Identificador del producto (UUIDv7).';
COMMENT ON COLUMN products.company_id IS 'Empresa dueña del producto (companies.id).';
COMMENT ON COLUMN products.category_id IS 'Sección del menú en la que aparece (categories.id, de la misma empresa).';
COMMENT ON COLUMN products.name IS 'Nombre del producto como lo ve el cliente; único en la empresa.';
COMMENT ON COLUMN products.description IS 'Descripción para el cliente; nula si no tiene.';
COMMENT ON COLUMN products.station_kind IS 'A qué tipo de estación va la comanda: cold (frío), hot (caliente) o bar (barra). La estación exacta de cada sucursal se elige en branch_products.';
COMMENT ON COLUMN products.tax_profile_id IS 'Perfil de impuesto con el que se cobra y se factura (tax_profiles.id, de la misma empresa).';
COMMENT ON COLUMN products.sort IS 'Orden dentro de su sección: de menor a mayor.';
COMMENT ON COLUMN products.image_url IS 'Dirección de la foto del producto; nula si no tiene.';
COMMENT ON COLUMN products.active IS 'Falso si el producto se quitó del menú por ahora (no se ofrece); para un agotado del día se usa availability_blocks.';
COMMENT ON COLUMN products.archived_at IS 'Cuándo se archivó el producto; nulo si existe. Los pedidos viejos lo conservan en su instantánea.';
COMMENT ON COLUMN products.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN products.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN products.created_by IS 'Quién creó el producto (users.id); nulo si lo creó la semilla o el sistema.';

CREATE TABLE variants (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  product_id uuid NOT NULL,
  name text NOT NULL CHECK (name <> ''),
  unit text NOT NULL CHECK (unit IN ('size', 'piece', 'unit')),
  sort integer NOT NULL DEFAULT 0,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  FOREIGN KEY (company_id, product_id) REFERENCES products (company_id, id),
  UNIQUE (company_id, product_id, id),
  UNIQUE (product_id, name)
);

COMMENT ON TABLE variants IS 'Presentación de un producto con nombre propio (½ litro, litro, kilo, pieza, tipo de michelada). Todo producto tiene al menos una. RLS por empresa.';
COMMENT ON COLUMN variants.id IS 'Identificador de la presentación (UUIDv7).';
COMMENT ON COLUMN variants.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN variants.product_id IS 'Producto al que pertenece (products.id, de la misma empresa).';
COMMENT ON COLUMN variants.name IS 'Nombre de la presentación como lo ve el cliente; único en el producto.';
COMMENT ON COLUMN variants.unit IS 'Qué clase de presentación es: size (tamaño), piece (pieza) o unit (unidad, la de un producto sin presentaciones).';
COMMENT ON COLUMN variants.sort IS 'Orden en el que se muestran: de menor a mayor.';
COMMENT ON COLUMN variants.archived_at IS 'Cuándo se archivó la presentación; nula si existe.';
COMMENT ON COLUMN variants.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN variants.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN variants.created_by IS 'Quién creó la presentación (users.id); nulo si la creó la semilla o el sistema.';

CREATE TABLE option_groups (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  product_id uuid NOT NULL,
  name text NOT NULL CHECK (name <> ''),
  min integer NOT NULL CHECK (min >= 0),
  max integer NOT NULL CHECK (max >= 1),
  default_option_id uuid NULL,
  allow_repeats boolean NOT NULL DEFAULT false,
  sort integer NOT NULL DEFAULT 0,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  CHECK (max >= min),
  FOREIGN KEY (company_id, product_id) REFERENCES products (company_id, id),
  UNIQUE (company_id, id),
  UNIQUE (company_id, product_id, id),
  UNIQUE (product_id, name)
);

COMMENT ON TABLE option_groups IS 'Una pregunta al pedir un producto (marisco, sabor, picor), con cuántas respuestas se piden como mínimo y como máximo. Los grupos son del producto (ADR-0022). RLS por empresa.';
COMMENT ON COLUMN option_groups.id IS 'Identificador del grupo (UUIDv7).';
COMMENT ON COLUMN option_groups.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN option_groups.product_id IS 'Producto que hace la pregunta (products.id, de la misma empresa).';
COMMENT ON COLUMN option_groups.name IS 'La pregunta como la ve el cliente («Marisco», «Picor»); única en el producto.';
COMMENT ON COLUMN option_groups.min IS 'Cuántas respuestas hay que elegir como mínimo (0 = opcional).';
COMMENT ON COLUMN option_groups.max IS 'Cuántas respuestas se pueden elegir como máximo (al menos 1, y no menos que min).';
COMMENT ON COLUMN option_groups.default_option_id IS 'Respuesta que ya viene elegida si el cliente no elige ninguna («sin picante»); tiene que ser de este grupo. Nula si no hay.';
COMMENT ON COLUMN option_groups.allow_repeats IS 'Verdadero si la misma respuesta se puede elegir varias veces («3 tacos de pastor» en un combo).';
COMMENT ON COLUMN option_groups.sort IS 'Orden en el que se hacen las preguntas: de menor a mayor.';
COMMENT ON COLUMN option_groups.archived_at IS 'Cuándo se archivó el grupo; nulo si existe.';
COMMENT ON COLUMN option_groups.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN option_groups.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN option_groups.created_by IS 'Quién creó el grupo (users.id); nulo si lo creó la semilla o el sistema.';

CREATE TABLE options (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  group_id uuid NOT NULL,
  name text NOT NULL CHECK (name <> ''),
  price_delta_cents bigint NOT NULL DEFAULT 0 CHECK (price_delta_cents >= 0),
  sort integer NOT NULL DEFAULT 0,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  FOREIGN KEY (company_id, group_id) REFERENCES option_groups (company_id, id),
  UNIQUE (company_id, id),
  UNIQUE (company_id, group_id, id),
  UNIQUE (group_id, name)
);

COMMENT ON TABLE options IS 'Una respuesta posible de un grupo (pescado, sabor rojo, picor 2), con su recargo si lo tiene. RLS por empresa.';
COMMENT ON COLUMN options.id IS 'Identificador de la respuesta (UUIDv7).';
COMMENT ON COLUMN options.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN options.group_id IS 'Grupo al que pertenece (option_groups.id, de la misma empresa).';
COMMENT ON COLUMN options.name IS 'La respuesta como la ve el cliente; única en el grupo.';
COMMENT ON COLUMN options.price_delta_cents IS 'Recargo en centavos que suma al precio de la regla (guacamole +$15.00); 0 si no cambia el precio. Con IVA incluido.';
COMMENT ON COLUMN options.sort IS 'Orden en el que se muestran: de menor a mayor.';
COMMENT ON COLUMN options.archived_at IS 'Cuándo se archivó la respuesta; nula si existe.';
COMMENT ON COLUMN options.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN options.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN options.created_by IS 'Quién creó la respuesta (users.id); nulo si la creó la semilla o el sistema.';

-- La opción por omisión de un grupo tiene que ser de ESE grupo: (empresa, grupo, opción) → options. Se agrega aquí y
-- no al crear option_groups porque options todavía no existía. Al guardar un grupo con opción por omisión, primero se
-- crea el grupo sin ella, luego sus opciones, y después se pone la opción por omisión.
ALTER TABLE option_groups ADD CONSTRAINT option_groups_default_option_fkey
  FOREIGN KEY (company_id, id, default_option_id) REFERENCES options (company_id, group_id, id);

CREATE TABLE option_group_variants (
  company_id uuid NOT NULL,
  product_id uuid NOT NULL,
  group_id uuid NOT NULL,
  variant_id uuid NOT NULL,
  archived_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  PRIMARY KEY (group_id, variant_id),
  FOREIGN KEY (company_id, product_id, group_id) REFERENCES option_groups (company_id, product_id, id),
  FOREIGN KEY (company_id, product_id, variant_id) REFERENCES variants (company_id, product_id, id)
);

COMMENT ON TABLE option_group_variants IS 'A qué presentaciones aplica un grupo (el camarón de la michelada solo en las que llevan camarón). Si un grupo no tiene filas activas aquí, aplica a todas. RLS por empresa.';
COMMENT ON COLUMN option_group_variants.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN option_group_variants.product_id IS 'Producto del grupo y de la presentación: los dos tienen que ser del mismo producto.';
COMMENT ON COLUMN option_group_variants.group_id IS 'El grupo (option_groups.id).';
COMMENT ON COLUMN option_group_variants.variant_id IS 'Una presentación en la que se hace la pregunta (variants.id).';
COMMENT ON COLUMN option_group_variants.archived_at IS 'Cuándo dejó de aplicar el grupo a esta presentación; nula si aplica. Volver a aplicarlo la reactiva.';
COMMENT ON COLUMN option_group_variants.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN option_group_variants.updated_at IS 'Última vez que se aplicó o se dejó de aplicar (UTC).';
COMMENT ON COLUMN option_group_variants.created_by IS 'Quién la creó (users.id); nulo si la creó la semilla o el sistema.';

CREATE TABLE price_rules (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  product_id uuid NOT NULL,
  variant_id uuid NULL,
  price_cents bigint NOT NULL CHECK (price_cents > 0),
  active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  FOREIGN KEY (company_id, product_id) REFERENCES products (company_id, id),
  FOREIGN KEY (company_id, product_id, variant_id) REFERENCES variants (company_id, product_id, id),
  UNIQUE (company_id, id),
  UNIQUE (company_id, product_id, id)
);

COMMENT ON TABLE price_rules IS 'Cuánto cuesta una combinación de un producto: si se cumplen todas sus condiciones (price_rule_conditions), cuesta price_cents. Con cada combinación completa coincide exactamente una regla activa (ADR-0022). Sus condiciones no se editan: para cambiarlas se desactiva la regla y se crea otra, así un artículo ya pedido conserva la regla con la que se calculó. RLS por empresa.';
COMMENT ON COLUMN price_rules.id IS 'Identificador de la regla (UUIDv7). Los artículos de un pedido guardan con qué regla se calcularon.';
COMMENT ON COLUMN price_rules.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN price_rules.product_id IS 'Producto al que pone precio (products.id).';
COMMENT ON COLUMN price_rules.variant_id IS 'Presentación a la que aplica (variants.id, del mismo producto); nula = cualquier presentación.';
COMMENT ON COLUMN price_rules.price_cents IS 'Precio en centavos con IVA incluido (ADR-0012), antes de recargos de opciones. Mayor que cero.';
COMMENT ON COLUMN price_rules.active IS 'Falso si la regla ya no se usa (se reemplazó o se quitó); una regla inactiva no se considera al calcular. El precio sí se puede cambiar en la misma regla.';
COMMENT ON COLUMN price_rules.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN price_rules.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN price_rules.created_by IS 'Quién creó la regla (users.id); nulo si la creó la semilla o el sistema.';

CREATE TABLE price_rule_conditions (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  product_id uuid NOT NULL,
  rule_id uuid NOT NULL,
  group_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('includes', 'count', 'count_at_least')),
  option_id uuid NULL,
  n integer NULL CHECK (n >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NULL REFERENCES users (id),
  -- includes mira UNA opción; count y count_at_least miran CUÁNTAS. Cada tipo lleva solo lo suyo.
  CHECK (
    (kind = 'includes' AND option_id IS NOT NULL AND n IS NULL)
    OR (kind IN ('count', 'count_at_least') AND option_id IS NULL AND n IS NOT NULL)
  ),
  -- La regla y el grupo son del mismo producto; la opción, del mismo grupo.
  FOREIGN KEY (company_id, product_id, rule_id) REFERENCES price_rules (company_id, product_id, id),
  FOREIGN KEY (company_id, product_id, group_id) REFERENCES option_groups (company_id, product_id, id),
  FOREIGN KEY (company_id, group_id, option_id) REFERENCES options (company_id, group_id, id)
);

COMMENT ON TABLE price_rule_conditions IS 'Una condición de una regla de precio. La regla coincide si se cumplen todas las suyas; una regla sin condiciones coincide siempre (para su presentación). No se modifican ni se borran: son parte de la regla. RLS por empresa.';
COMMENT ON COLUMN price_rule_conditions.id IS 'Identificador de la condición (UUIDv7).';
COMMENT ON COLUMN price_rule_conditions.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN price_rule_conditions.product_id IS 'Producto de la regla y del grupo: los dos tienen que ser del mismo producto.';
COMMENT ON COLUMN price_rule_conditions.rule_id IS 'La regla a la que pertenece (price_rules.id).';
COMMENT ON COLUMN price_rule_conditions.group_id IS 'El grupo que mira la condición (option_groups.id, del mismo producto).';
COMMENT ON COLUMN price_rule_conditions.kind IS 'includes = se eligió option_id; count = se eligieron exactamente n del grupo; count_at_least = se eligieron n o más.';
COMMENT ON COLUMN price_rule_conditions.option_id IS 'La opción que debe estar elegida (options.id, del mismo grupo); solo con kind = includes.';
COMMENT ON COLUMN price_rule_conditions.n IS 'Cuántas opciones del grupo; solo con kind = count o count_at_least.';
COMMENT ON COLUMN price_rule_conditions.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN price_rule_conditions.created_by IS 'Quién la creó (users.id); nulo si la creó la semilla o el sistema.';

CREATE TABLE menu_snapshots (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL REFERENCES companies (id),
  version integer NOT NULL CHECK (version > 0),
  data jsonb NOT NULL,
  label text NULL CHECK (label <> ''),
  published_by uuid NULL REFERENCES users (id),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, version)
);

COMMENT ON TABLE menu_snapshots IS 'Versión guardada del menú completo de una empresa y de los ajustes de cada sucursal. Cada «Guardar» del administrador crea una, que se puede consultar y restaurar (CU-022). RLS por empresa.';
COMMENT ON COLUMN menu_snapshots.id IS 'Identificador de la versión (UUIDv7).';
COMMENT ON COLUMN menu_snapshots.company_id IS 'Empresa dueña del menú (companies.id).';
COMMENT ON COLUMN menu_snapshots.version IS 'Número de versión, consecutivo por empresa: 1, 2, 3…';
COMMENT ON COLUMN menu_snapshots.data IS 'El menú y los ajustes por sucursal tal como quedaron al guardar (JSON).';
COMMENT ON COLUMN menu_snapshots.label IS 'Nota del administrador sobre el cambio («Precios de diciembre»); nula si no puso.';
COMMENT ON COLUMN menu_snapshots.published_by IS 'Quién guardó la versión (users.id); nulo si la creó la semilla o el sistema.';
COMMENT ON COLUMN menu_snapshots.created_at IS 'Cuándo se guardó la versión (UTC).';

-- Row Level Security: cada tabla, solo la empresa declarada (ADR-0011).
ALTER TABLE tax_profiles ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax_profiles FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON tax_profiles
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE tax_profile_lines ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax_profile_lines FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON tax_profile_lines
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE categories ENABLE ROW LEVEL SECURITY;
ALTER TABLE categories FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON categories
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE products ENABLE ROW LEVEL SECURITY;
ALTER TABLE products FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON products
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE variants ENABLE ROW LEVEL SECURITY;
ALTER TABLE variants FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON variants
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE option_groups ENABLE ROW LEVEL SECURITY;
ALTER TABLE option_groups FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON option_groups
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE options ENABLE ROW LEVEL SECURITY;
ALTER TABLE options FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON options
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE option_group_variants ENABLE ROW LEVEL SECURITY;
ALTER TABLE option_group_variants FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON option_group_variants
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE price_rules ENABLE ROW LEVEL SECURITY;
ALTER TABLE price_rules FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON price_rules
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE price_rule_conditions ENABLE ROW LEVEL SECURITY;
ALTER TABLE price_rule_conditions FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON price_rule_conditions
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE menu_snapshots ENABLE ROW LEVEL SECURITY;
ALTER TABLE menu_snapshots FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON menu_snapshots
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());

-- La API lee, crea y modifica; nunca borra (se archiva o se desactiva).
GRANT SELECT, INSERT, UPDATE ON tax_profiles, tax_profile_lines, categories, products, variants, option_groups, options,
  option_group_variants, price_rules TO umami_app;
-- Las condiciones son parte de su regla: se crean con ella y no cambian (para cambiarlas, regla nueva). Una versión
-- guardada del menú tampoco cambia.
GRANT SELECT, INSERT ON price_rule_conditions, menu_snapshots TO umami_app;

-- +goose Down
DROP TABLE menu_snapshots;
DROP TABLE price_rule_conditions;
DROP TABLE price_rules;
DROP TABLE option_group_variants;
ALTER TABLE option_groups DROP CONSTRAINT option_groups_default_option_fkey;
DROP TABLE options;
DROP TABLE option_groups;
DROP TABLE variants;
DROP TABLE products;
DROP TABLE categories;
DROP TABLE tax_profile_lines;
DROP TABLE tax_profiles;
