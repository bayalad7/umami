-- Las órdenes (O1 de estados.md, ADR-0030, sesión 1.4.3): el pedido que envía el cliente desde la web, con sus artículos,
-- las opciones y los impuestos de cada uno, su domicilio de entrega y el contador de folios.
--
-- Cómo funciona: todo lo que el cliente vio se copia aquí al recibir la orden (nombres, precios, opciones, impuestos y
-- domicilio): cambiar el menú después no cambia una orden. Los ids del menú se guardan como referencia. El precio lo
-- calculó Go (internal/catalog); los CHECK solo vigilan que las sumas cuadren.
--
-- La llave de idempotencia de una orden en línea vive en la orden y es única por sucursal: quien pide en la web no
-- tiene sesión, así que idempotency_keys (que es por persona) no sirve. El índice único es lo que impide que dos envíos
-- simultáneos del mismo pedido creen dos órdenes (CU-034).
--
-- Lo que usan otras etapas llega con su sesión: quién atendió, la confirmación y el cliente (1.5), la comanda y la
-- estación (2.3), la cuenta y los pagos (2.4).

-- +goose Up

CREATE TABLE folio_counters (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  business_date date NOT NULL,
  kind text NOT NULL CHECK (kind IN ('order')),
  last_value integer NOT NULL CHECK (last_value > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (branch_id, business_date, kind),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id)
);

COMMENT ON TABLE folio_counters IS 'Último número de folio usado en una sucursal en un día de operación. Se incrementa dentro de la transacción que crea la orden: si algo falla, el número no se gasta. RLS por empresa.';
COMMENT ON COLUMN folio_counters.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN folio_counters.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN folio_counters.business_date IS 'Día de operación que cuenta.';
COMMENT ON COLUMN folio_counters.kind IS 'Qué se numera: order (órdenes). Las comandas (ticket) llegan en la 2.3.';
COMMENT ON COLUMN folio_counters.last_value IS 'El último número usado ese día; el siguiente es uno más.';
COMMENT ON COLUMN folio_counters.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN folio_counters.updated_at IS 'Última modificación de la fila (UTC).';

CREATE TABLE orders (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  folio text NOT NULL CHECK (folio <> ''),
  business_date date NOT NULL,
  delivery_date date NOT NULL,
  channel text NOT NULL CHECK (channel IN ('floor', 'counter', 'web', 'whatsapp', 'phone', 'rappi', 'uber_eats', 'didi_food')),
  service_mode text NOT NULL CHECK (service_mode IN ('dine_in', 'pickup', 'delivery')),
  status text NOT NULL CHECK (status IN ('received', 'open', 'closed', 'rejected', 'cancelled')),
  scheduled_for timestamptz NULL,
  payment_method text NULL CHECK (payment_method IN ('cash', 'transfer')),
  payment_timing text NULL CHECK (payment_timing IN ('prepay', 'on_receipt')),
  customer_name text NULL CHECK (customer_name <> ''),
  customer_phone text NULL CHECK (customer_phone <> ''),
  customer_phone_key char(10) NULL CHECK (customer_phone_key ~ '^[0-9]{10}$'),
  notes text NULL CHECK (notes <> '' AND char_length(notes) <= 200),
  currency char(3) NOT NULL REFERENCES currencies (code),
  items_total_cents bigint NOT NULL CHECK (items_total_cents >= 0),
  delivery_fee_cents bigint NULL CHECK (delivery_fee_cents >= 0),
  total_cents bigint NOT NULL,
  menu_version integer NOT NULL CHECK (menu_version >= 0),
  idempotency_key text NULL,
  request_hash text NULL,
  version integer NOT NULL DEFAULT 1 CHECK (version > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  -- El total es el consumo más el envío, si ya se conoce (invariante 1 de modelo-de-datos.md).
  CHECK (total_cents = items_total_cents + coalesce(delivery_fee_cents, 0)),
  -- Solo a domicilio hay envío, y solo ahí puede estar por confirmar.
  CHECK (service_mode = 'delivery' OR delivery_fee_cents IS NOT DISTINCT FROM 0),
  -- Un pedido de la web trae siempre quién pide, cómo paga y su llave.
  CHECK (channel <> 'web' OR num_nulls(customer_name, customer_phone, customer_phone_key, payment_method, payment_timing, idempotency_key, request_hash) = 0),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  UNIQUE (company_id, branch_id, id),
  CONSTRAINT orders_folio_key UNIQUE (branch_id, folio),
  CONSTRAINT orders_idempotency_key UNIQUE (branch_id, idempotency_key)
);

COMMENT ON TABLE orders IS 'La orden: un servicio completo (una mesa, una venta de mostrador o un pedido). Desde la 1.4.3, los pedidos de la web. Trae datos personales del cliente (nombre y teléfono). RLS por empresa.';
COMMENT ON COLUMN orders.id IS 'Identificador de la orden (UUIDv7).';
COMMENT ON COLUMN orders.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN orders.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN orders.folio IS 'Folio legible, único en la sucursal: prefijo, día en que se recibió y número del día (MACH-20261223-001).';
COMMENT ON COLUMN orders.business_date IS 'Día de operación en que se recibió.';
COMMENT ON COLUMN orders.delivery_date IS 'Día de operación en que se entrega: hoy si es lo antes posible, o el de la hora elegida. Con el menú y lo agotado de ese día se revisó la orden.';
COMMENT ON COLUMN orders.channel IS 'De dónde vino: floor (sala), counter (mostrador), web, whatsapp, phone (teléfono), rappi, uber_eats o didi_food.';
COMMENT ON COLUMN orders.service_mode IS 'Modalidad: dine_in (comer aquí), pickup (para recoger) o delivery (a domicilio).';
COMMENT ON COLUMN orders.status IS 'Estado (estados.md §Orden): received (recibida), open (abierta), closed (cerrada), rejected (rechazada) o cancelled (cancelada).';
COMMENT ON COLUMN orders.scheduled_for IS 'Hora elegida por el cliente (UTC); nula si es lo antes posible.';
COMMENT ON COLUMN orders.payment_method IS 'Cómo dijo que va a pagar: cash (efectivo) o transfer (transferencia). No es un pago: eso llega en la 2.4.';
COMMENT ON COLUMN orders.payment_timing IS 'Cuándo paga: prepay (por adelantado: la orden espera la transferencia) u on_receipt (al recibir).';
COMMENT ON COLUMN orders.customer_name IS 'Nombre de quien pide, como lo escribió. Dato personal.';
COMMENT ON COLUMN orders.customer_phone IS 'Teléfono de quien pide, como lo escribió. Dato personal.';
COMMENT ON COLUMN orders.customer_phone_key IS 'Los últimos 10 dígitos del teléfono: con ellos se reconoce al cliente (1.5.4). Dato personal.';
COMMENT ON COLUMN orders.notes IS 'Nota del cliente para todo el pedido, hasta 200 caracteres; nula si no hay.';
COMMENT ON COLUMN orders.currency IS 'Moneda de la sucursal al crear la orden; clave del catálogo c_Moneda del SAT (currencies.code).';
COMMENT ON COLUMN orders.items_total_cents IS 'Consumo en centavos con IVA: la suma de los artículos.';
COMMENT ON COLUMN orders.delivery_fee_cents IS 'Envío en centavos; 0 si no es a domicilio y nulo mientras esté por confirmar.';
COMMENT ON COLUMN orders.total_cents IS 'Total en centavos: consumo más envío, si ya se conoce.';
COMMENT ON COLUMN orders.menu_version IS 'Versión del menú con la que se calcularon los precios (menu_snapshots.version); 0 si la empresa no guarda versiones.';
COMMENT ON COLUMN orders.idempotency_key IS 'Llave que mandó el cliente (Idempotency-Key), única en la sucursal y sin caducidad: repetir el envío devuelve esta misma orden (CU-034).';
COMMENT ON COLUMN orders.request_hash IS 'Huella SHA-256 de la petición que la creó: la misma llave con otro contenido es un error.';
COMMENT ON COLUMN orders.version IS 'Control de concurrencia: sube con cada cambio de la orden.';
COMMENT ON COLUMN orders.created_at IS 'Cuándo se recibió (UTC).';
COMMENT ON COLUMN orders.updated_at IS 'Última modificación de la fila (UTC).';

CREATE TABLE deliveries (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  order_id uuid NOT NULL,
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'requested', 'out', 'delivered', 'failed', 'cancelled')),
  address_text text NOT NULL CHECK (address_text <> '' AND char_length(address_text) <= 300),
  address_references text NULL CHECK (address_references <> '' AND char_length(address_references) <= 200),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, branch_id, order_id) REFERENCES orders (company_id, branch_id, id),
  CONSTRAINT deliveries_order_id_key UNIQUE (order_id)
);

COMMENT ON TABLE deliveries IS 'La entrega de una orden a domicilio, una por orden. Hoy guarda a dónde va; la ubicación, la distancia y la tarifa llegan en la 1.4.5 y el repartidor en la 3.4. Trae datos personales (domicilio). RLS por empresa.';
COMMENT ON COLUMN deliveries.id IS 'Identificador de la entrega (UUIDv7).';
COMMENT ON COLUMN deliveries.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN deliveries.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN deliveries.order_id IS 'La orden (orders.id, de la misma sucursal).';
COMMENT ON COLUMN deliveries.status IS 'Estado (estados.md §Entrega): pending, requested, out, delivered, failed o cancelled.';
COMMENT ON COLUMN deliveries.address_text IS 'Domicilio como lo escribió el cliente, hasta 300 caracteres. Dato personal.';
COMMENT ON COLUMN deliveries.address_references IS 'Señas para encontrarlo («portón azul»), hasta 200 caracteres; nulas si no hay. Dato personal.';
COMMENT ON COLUMN deliveries.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN deliveries.updated_at IS 'Última modificación de la fila (UTC).';

CREATE TABLE order_items (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  order_id uuid NOT NULL,
  seq integer NOT NULL CHECK (seq > 0),
  product_id uuid NOT NULL,
  variant_id uuid NOT NULL,
  product_name text NOT NULL CHECK (product_name <> ''),
  variant_name text NOT NULL CHECK (variant_name <> ''),
  quantity integer NOT NULL CHECK (quantity BETWEEN 1 AND 999),
  unit_price_cents bigint NOT NULL CHECK (unit_price_cents >= 0),
  line_total_cents bigint NOT NULL,
  price_rule_id uuid NOT NULL,
  tax_object_code char(2) NOT NULL REFERENCES tax_objects (code),
  tax_included boolean NOT NULL,
  notes text NULL CHECK (notes <> '' AND char_length(notes) <= 200),
  status text NOT NULL CHECK (status IN ('draft', 'pending', 'preparing', 'ready', 'delivered', 'cancelled')),
  version integer NOT NULL DEFAULT 1 CHECK (version > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CHECK (line_total_cents = unit_price_cents * quantity),
  FOREIGN KEY (company_id, branch_id, order_id) REFERENCES orders (company_id, branch_id, id),
  FOREIGN KEY (company_id, product_id) REFERENCES products (company_id, id),
  FOREIGN KEY (company_id, product_id, variant_id) REFERENCES variants (company_id, product_id, id),
  FOREIGN KEY (company_id, product_id, price_rule_id) REFERENCES price_rules (company_id, product_id, id),
  UNIQUE (company_id, branch_id, id),
  CONSTRAINT order_items_seq_key UNIQUE (order_id, seq)
);

COMMENT ON TABLE order_items IS 'Un artículo de la orden, con id propio: dos aguachiles con distinto picor son dos filas. Los nombres y el precio son los del momento en que se pidió. RLS por empresa.';
COMMENT ON COLUMN order_items.id IS 'Identificador del artículo (UUIDv7).';
COMMENT ON COLUMN order_items.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN order_items.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN order_items.order_id IS 'La orden (orders.id, de la misma sucursal).';
COMMENT ON COLUMN order_items.seq IS 'Número de renglón en la orden: 1, 2, 3…';
COMMENT ON COLUMN order_items.product_id IS 'El producto del menú (products.id), como referencia.';
COMMENT ON COLUMN order_items.variant_id IS 'La presentación (variants.id), como referencia.';
COMMENT ON COLUMN order_items.product_name IS 'Nombre del producto al pedir.';
COMMENT ON COLUMN order_items.variant_name IS 'Nombre de la presentación al pedir.';
COMMENT ON COLUMN order_items.quantity IS 'Cuántos, de 1 a 999.';
COMMENT ON COLUMN order_items.unit_price_cents IS 'Precio de uno en centavos con IVA, ya con los recargos de sus opciones; congelado al pedir.';
COMMENT ON COLUMN order_items.line_total_cents IS 'Precio por cantidad, en centavos.';
COMMENT ON COLUMN order_items.price_rule_id IS 'La regla con la que se calculó (price_rules.id), para poder revisar el precio.';
COMMENT ON COLUMN order_items.tax_object_code IS 'Si el concepto es objeto de impuesto, al pedir; clave del catálogo c_ObjetoImp del SAT (tax_objects.code).';
COMMENT ON COLUMN order_items.tax_included IS 'Verdadero si el precio ya incluye los impuestos, según el perfil del producto al pedir.';
COMMENT ON COLUMN order_items.notes IS 'Nota del cliente para la cocina («sin cebolla»), hasta 200 caracteres; nula si no hay.';
COMMENT ON COLUMN order_items.status IS 'Estado (estados.md §Artículo): draft (sin enviar a cocina), pending, preparing, ready, delivered o cancelled.';
COMMENT ON COLUMN order_items.version IS 'Control de concurrencia: sube con cada cambio del artículo.';
COMMENT ON COLUMN order_items.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN order_items.updated_at IS 'Última modificación de la fila (UTC).';

CREATE TABLE order_item_options (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  order_item_id uuid NOT NULL,
  group_id uuid NOT NULL,
  option_id uuid NOT NULL,
  seq integer NOT NULL CHECK (seq > 0),
  group_name text NOT NULL CHECK (group_name <> ''),
  option_name text NOT NULL CHECK (option_name <> ''),
  quantity integer NOT NULL CHECK (quantity > 0),
  price_delta_cents bigint NOT NULL CHECK (price_delta_cents >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (order_item_id, group_id, option_id),
  FOREIGN KEY (company_id, branch_id, order_item_id) REFERENCES order_items (company_id, branch_id, id),
  FOREIGN KEY (company_id, group_id, option_id) REFERENCES options (company_id, group_id, id)
);

COMMENT ON TABLE order_item_options IS 'Las opciones de un artículo: las que eligió el cliente y las que se ponen solas (la opción por omisión de un grupo). RLS por empresa.';
COMMENT ON COLUMN order_item_options.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN order_item_options.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN order_item_options.order_item_id IS 'El artículo (order_items.id, de la misma sucursal).';
COMMENT ON COLUMN order_item_options.group_id IS 'La pregunta (option_groups.id), como referencia.';
COMMENT ON COLUMN order_item_options.option_id IS 'La respuesta (options.id), como referencia.';
COMMENT ON COLUMN order_item_options.seq IS 'Orden en que se muestran: el de las preguntas y las respuestas del menú.';
COMMENT ON COLUMN order_item_options.group_name IS 'Nombre de la pregunta al pedir («Marisco»).';
COMMENT ON COLUMN order_item_options.option_name IS 'Nombre de la respuesta al pedir («Camarón»).';
COMMENT ON COLUMN order_item_options.quantity IS 'Cuántas veces se eligió: más de una solo si el grupo permite repetir («2 de pastor» en un combo).';
COMMENT ON COLUMN order_item_options.price_delta_cents IS 'Recargo de una vez, en centavos, al pedir; ya está sumado en order_items.unit_price_cents.';
COMMENT ON COLUMN order_item_options.created_at IS 'Cuándo se creó la fila (UTC).';

CREATE TABLE order_item_taxes (
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  order_item_id uuid NOT NULL,
  tax_code char(3) NOT NULL REFERENCES taxes (code),
  factor_type text NOT NULL REFERENCES tax_factor_types (code),
  rate_micros bigint NULL CHECK (rate_micros >= 0),
  seq integer NOT NULL CHECK (seq > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (order_item_id, tax_code),
  CHECK ((factor_type = 'Exento') = (rate_micros IS NULL)),
  FOREIGN KEY (company_id, branch_id, order_item_id) REFERENCES order_items (company_id, branch_id, id)
);

COMMENT ON TABLE order_item_taxes IS 'Los impuestos que traslada un artículo, copiados del perfil del producto al pedir: si la tasa cambia después, esta venta se desglosa y se factura con la suya (3.1). RLS por empresa.';
COMMENT ON COLUMN order_item_taxes.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN order_item_taxes.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN order_item_taxes.order_item_id IS 'El artículo (order_items.id, de la misma sucursal).';
COMMENT ON COLUMN order_item_taxes.tax_code IS 'El impuesto; clave del catálogo c_Impuesto del SAT (taxes.code).';
COMMENT ON COLUMN order_item_taxes.factor_type IS 'Tasa, Cuota o Exento; clave del catálogo c_TipoFactor del SAT (tax_factor_types.code).';
COMMENT ON COLUMN order_item_taxes.rate_micros IS 'Tasa o cuota en millonésimas (160000 = 16 %); nula si es Exento.';
COMMENT ON COLUMN order_item_taxes.seq IS 'Orden de cálculo del impuesto: 1, 2…';
COMMENT ON COLUMN order_item_taxes.created_at IS 'Cuándo se creó la fila (UTC).';

ALTER TABLE folio_counters ENABLE ROW LEVEL SECURITY;
ALTER TABLE folio_counters FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON folio_counters
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE orders FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON orders
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE deliveries ENABLE ROW LEVEL SECURITY;
ALTER TABLE deliveries FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON deliveries
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE order_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_items FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON order_items
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE order_item_options ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_item_options FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON order_item_options
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
ALTER TABLE order_item_taxes ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_item_taxes FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON order_item_taxes
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());

GRANT SELECT, INSERT, UPDATE ON folio_counters, orders, deliveries, order_items, order_item_options, order_item_taxes TO umami_app;

-- +goose Down
DROP TABLE order_item_taxes;
DROP TABLE order_item_options;
DROP TABLE order_items;
DROP TABLE deliveries;
DROP TABLE orders;
DROP TABLE folio_counters;
