-- Los estados del pedido en línea (ADR-0035, sesión 1.5.2): lo que falta para confirmarlo, prepararlo, entregarlo y cobrarlo. Los
-- pagos (payments), la bitácora de auditoría (audit_log) y las columnas de cada paso en la orden, sus artículos y su entrega.
--
-- Qué se puede hacer desde cada estado lo decide Go (internal/ordering, la tabla transitions). Aquí se guarda y se impide lo que
-- nunca puede ser: un pago confirmado sin quién ni cuándo, una orden cancelada sin motivo, cambiar la bitácora.

-- +goose Up

ALTER TABLE orders
  ADD COLUMN promised_from timestamptz NULL,
  ADD COLUMN promised_to timestamptz NULL,
  ADD COLUMN taken_by uuid NULL REFERENCES users (id),
  ADD COLUMN confirmed_at timestamptz NULL,
  ADD COLUMN released_at timestamptz NULL,
  ADD COLUMN closed_at timestamptz NULL,
  ADD COLUMN ended_at timestamptz NULL,
  ADD COLUMN ended_by uuid NULL REFERENCES users (id),
  ADD COLUMN reason text NULL CHECK (reason <> '' AND char_length(reason) <= 200),
  -- La hora estimada es un rango completo, al derecho.
  ADD CONSTRAINT orders_promised_check CHECK ((promised_from IS NULL) = (promised_to IS NULL) AND promised_from <= promised_to),
  -- Rechazar o cancelar siempre deja cuándo, quién y por qué, y solo entonces.
  ADD CONSTRAINT orders_ended_check CHECK (num_nonnulls(ended_at, ended_by, reason) = CASE WHEN status IN ('rejected', 'cancelled') THEN 3 ELSE 0 END);
COMMENT ON COLUMN orders.promised_from IS 'Hora estimada, desde (UTC): «entre 14:00 y 14:10». Se pone al confirmar y se puede cambiar (CU-030); nula antes.';
COMMENT ON COLUMN orders.promised_to IS 'Hora estimada, hasta (UTC). Va siempre con promised_from.';
COMMENT ON COLUMN orders.taken_by IS 'Quién atendió: la persona que confirmó el pedido (users.id, CU-004); nulo hasta entonces.';
COMMENT ON COLUMN orders.confirmed_at IS 'Cuándo se confirmó (UTC): pasó de received a open.';
COMMENT ON COLUMN orders.released_at IS 'Cuándo dejó de esperar su transferencia por adelantado y pasó a la cocina (UTC); nulo si nunca esperó o sigue esperando.';
COMMENT ON COLUMN orders.closed_at IS 'Cuándo quedó entregado y pagado (UTC).';
COMMENT ON COLUMN orders.ended_at IS 'Cuándo se rechazó o se canceló (UTC); nulo en los demás estados.';
COMMENT ON COLUMN orders.ended_by IS 'Quién lo rechazó o lo canceló (users.id). Quién lo autorizó está en audit_log.';
COMMENT ON COLUMN orders.reason IS 'Por qué se rechazó o se canceló (hasta 200 caracteres). El cliente lo ve en su seguimiento.';
COMMENT ON COLUMN orders.payment_method IS 'Cómo paga: cash (efectivo) o transfer (transferencia). Es lo que eligió el cliente; cambia a cash si su transferencia no llegó y paga al recibir (CU-031). Lo que ya pagó está en payments.';

-- El panel pide los pedidos vivos y los de un día, del más nuevo al más viejo. Un UUIDv7 empieza con la hora en que se creó, así
-- que ordenar por id es ordenar por llegada.
CREATE INDEX orders_live_idx ON orders (branch_id, id) WHERE status IN ('received', 'open');
CREATE INDEX orders_delivery_date_idx ON orders (branch_id, delivery_date, id);

ALTER TABLE order_items
  ADD COLUMN sent_at timestamptz NULL,
  ADD COLUMN started_at timestamptz NULL,
  ADD COLUMN ready_at timestamptz NULL,
  ADD COLUMN delivered_at timestamptz NULL;
COMMENT ON COLUMN order_items.sent_at IS 'Cuándo pasó a la cocina (UTC); nulo mientras no se ha enviado (draft).';
COMMENT ON COLUMN order_items.started_at IS 'Cuándo se empezó a preparar (UTC).';
COMMENT ON COLUMN order_items.ready_at IS 'Cuándo se marcó listo (UTC). Vuelve a ser nulo si se regresa a preparación.';
COMMENT ON COLUMN order_items.delivered_at IS 'Cuándo se entregó (UTC).';

ALTER TABLE deliveries
  ADD COLUMN attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  ADD COLUMN requested_at timestamptz NULL,
  ADD COLUMN out_at timestamptz NULL,
  ADD COLUMN delivered_at timestamptz NULL,
  ADD COLUMN failure_reason text NULL CHECK (failure_reason <> '' AND char_length(failure_reason) <= 200);
COMMENT ON COLUMN deliveries.attempts IS 'Cuántas veces se ha pedido repartidor. El detalle de cada viaje (quién y cuánto cobró) llega en la 3.4.';
COMMENT ON COLUMN deliveries.requested_at IS 'Cuándo se pidió repartidor por última vez (UTC).';
COMMENT ON COLUMN deliveries.out_at IS 'Cuándo salió (UTC). Vuelve a ser nulo si no se pudo entregar.';
COMMENT ON COLUMN deliveries.delivered_at IS 'Cuándo se entregó (UTC).';
COMMENT ON COLUMN deliveries.failure_reason IS 'Por qué no se pudo entregar la última vez (hasta 200 caracteres). Es para el personal: el cliente no lo ve.';

CREATE TABLE payments (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  order_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('sale', 'refund')),
  method text NOT NULL CHECK (method IN ('cash', 'transfer')),
  status text NOT NULL CHECK (status IN ('pending', 'confirmed', 'cancelled')),
  currency char(3) NOT NULL REFERENCES currencies (code),
  amount_cents bigint NOT NULL CHECK (amount_cents >= 0),
  delivery_fee_cents bigint NOT NULL DEFAULT 0 CHECK (delivery_fee_cents >= 0),
  received_from text NOT NULL CHECK (received_from IN ('customer', 'courier')),
  confirmed_by uuid NULL REFERENCES users (id),
  confirmed_at timestamptz NULL,
  last_checked_by uuid NULL REFERENCES users (id),
  last_checked_at timestamptz NULL,
  created_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL,
  CHECK (amount_cents + delivery_fee_cents > 0),
  -- Confirmado es con quién y cuándo, y solo entonces.
  CHECK (num_nonnulls(confirmed_by, confirmed_at) = CASE WHEN status = 'confirmed' THEN 2 ELSE 0 END),
  CHECK ((last_checked_by IS NULL) = (last_checked_at IS NULL)),
  FOREIGN KEY (company_id, branch_id, order_id) REFERENCES orders (company_id, branch_id, id),
  UNIQUE (company_id, branch_id, id)
);
CREATE INDEX payments_order_id_idx ON payments (order_id);
COMMENT ON TABLE payments IS 'El dinero de un pedido: cobros y devoluciones (estados.md §Pago). Cómo dijo el cliente que paga está en orders.payment_method; aquí, lo que de verdad pasó. Su turno (2.1) y su cuenta (2.4) llegan después. RLS por empresa.';
COMMENT ON COLUMN payments.id IS 'Identificador (UUIDv7).';
COMMENT ON COLUMN payments.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN payments.branch_id IS 'Sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN payments.order_id IS 'El pedido (orders.id, de la misma sucursal).';
COMMENT ON COLUMN payments.kind IS 'sale (cobro) o refund (devolución). El importe siempre es positivo: esto dice si entra o sale.';
COMMENT ON COLUMN payments.method IS 'cash (efectivo, 01 del catálogo c_FormaPago del SAT) o transfer (transferencia, 03).';
COMMENT ON COLUMN payments.status IS 'pending (por confirmar; en una devolución, por devolver), confirmed o cancelled.';
COMMENT ON COLUMN payments.currency IS 'Moneda, copiada de la orden (currencies.code, catálogo c_Moneda del SAT).';
COMMENT ON COLUMN payments.amount_cents IS 'La parte del consumo, en centavos y con IVA.';
COMMENT ON COLUMN payments.delivery_fee_cents IS 'La parte del envío, en centavos: dinero que se le paga al repartidor (CU-018). En efectivo es 0, porque lo cobra él.';
COMMENT ON COLUMN payments.received_from IS 'Quién entregó el dinero: customer (el cliente) o courier (el repartidor, que paga el pedido al recogerlo). En una devolución, a quién se le regresa.';
COMMENT ON COLUMN payments.confirmed_by IS 'Quién recibió el efectivo, vio la transferencia en el banco o devolvió el dinero (users.id).';
COMMENT ON COLUMN payments.confirmed_at IS 'Cuándo se confirmó (UTC).';
COMMENT ON COLUMN payments.last_checked_by IS 'Quién revisó el banco por última vez sin encontrar la transferencia (users.id, CU-031).';
COMMENT ON COLUMN payments.last_checked_at IS 'Cuándo fue esa revisión (UTC).';
COMMENT ON COLUMN payments.created_at IS 'Cuándo se registró (UTC).';
COMMENT ON COLUMN payments.updated_at IS 'Cuándo cambió por última vez (UTC).';
ALTER TABLE payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE payments FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON payments
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
GRANT SELECT, INSERT, UPDATE ON payments TO umami_app;

-- Para que la bitácora pueda apuntar a una autorización de su misma empresa (ADR-0023 §1).
ALTER TABLE approvals ADD CONSTRAINT approvals_company_id_id_key UNIQUE (company_id, id);

CREATE TABLE audit_log (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL REFERENCES companies (id),
  branch_id uuid NULL,
  actor_id uuid NULL REFERENCES users (id),
  device_id uuid NULL,
  action text NOT NULL CHECK (action ~ '^[a-z_]+\.[a-z_]+$'),
  entity_type text NOT NULL CHECK (entity_type ~ '^[a-z_]+$'),
  entity_id uuid NOT NULL,
  before jsonb NOT NULL CHECK (jsonb_typeof(before) = 'object'),
  after jsonb NOT NULL CHECK (jsonb_typeof(after) = 'object'),
  reason text NULL CHECK (reason <> ''),
  approval_id uuid NULL,
  authorized_by uuid NULL REFERENCES users (id),
  request_id text NULL,
  occurred_at timestamptz NOT NULL,
  -- La autorización y quien la dio van juntas.
  CHECK ((approval_id IS NULL) = (authorized_by IS NULL)),
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  FOREIGN KEY (company_id, device_id) REFERENCES devices (company_id, id),
  FOREIGN KEY (company_id, approval_id) REFERENCES approvals (company_id, id)
);
CREATE INDEX audit_log_entity_idx ON audit_log (company_id, entity_type, entity_id, occurred_at);
COMMENT ON TABLE audit_log IS 'La bitácora de auditoría: quién hizo qué, cuándo, con qué motivo y quién lo autorizó. Se escribe en la misma transacción que el cambio y no se modifica ni se borra. RLS por empresa.';
COMMENT ON COLUMN audit_log.id IS 'Identificador (UUIDv7).';
COMMENT ON COLUMN audit_log.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN audit_log.branch_id IS 'Sucursal (branches.id, de la misma empresa); nula si la acción fue de toda la empresa.';
COMMENT ON COLUMN audit_log.actor_id IS 'Quién lo hizo (users.id); nulo si fue el sistema.';
COMMENT ON COLUMN audit_log.device_id IS 'Desde qué dispositivo emparejado (devices.id); nulo si fue con una sesión de correo y contraseña.';
COMMENT ON COLUMN audit_log.action IS 'Qué se hizo, con el mismo nombre que su evento: order.cancelled, payment.confirmed…';
COMMENT ON COLUMN audit_log.entity_type IS 'Qué tipo de cosa cambió: order, payment, delivery…';
COMMENT ON COLUMN audit_log.entity_id IS 'El id de lo que cambió, en la tabla de su tipo.';
COMMENT ON COLUMN audit_log.before IS 'Solo los datos que cambiaron, con su valor de antes. Sin datos personales del cliente: esto no se puede borrar.';
COMMENT ON COLUMN audit_log.after IS 'Los mismos datos con su valor de después.';
COMMENT ON COLUMN audit_log.reason IS 'El motivo que escribió quien lo hizo; nulo si la acción no lo pide. Es texto libre: puede traer datos del cliente aunque se pida no escribirlos (P-007).';
COMMENT ON COLUMN audit_log.approval_id IS 'La autorización que se usó (approvals.id, CU-024); nula si no hizo falta.';
COMMENT ON COLUMN audit_log.authorized_by IS 'El administrador que autorizó con su PIN (users.id); nulo si no hizo falta.';
COMMENT ON COLUMN audit_log.request_id IS 'El X-Request-Id de la petición, para encontrarla en los registros del servidor.';
COMMENT ON COLUMN audit_log.occurred_at IS 'Cuándo pasó (UTC).';
ALTER TABLE audit_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_log FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON audit_log
  USING (company_id = current_company_id()) WITH CHECK (company_id = current_company_id());
-- Se agrega y se lee. Ni la API ni un error suyo pueden reescribir lo que pasó.
GRANT SELECT, INSERT ON audit_log TO umami_app;

ALTER TABLE approvals
  DROP CONSTRAINT approvals_action_check,
  ADD CONSTRAINT approvals_action_check CHECK (action IN (
    'cancel_prepared_item', 'apply_discount', 'reopen_paid_check', 'cash_out', 'close_shift_with_difference',
    'reopen_shift', 'prepare_before_transfer_confirmed', 'void_failed_delivery', 'move_sent_item', 'refund',
    'dispatch_without_payment'
  ));
COMMENT ON COLUMN approvals.action IS 'La acción delicada (ApprovalAction del contrato): cancelar un platillo preparado, descuento, reabrir cuenta, salida de caja, corte con diferencia, reabrir turno, preparar antes de confirmar la transferencia, anular una entrega, mover un artículo enviado, devolver dinero o mandar un pedido sin haber recibido el dinero.';

-- +goose Down
-- Si ya hay una autorización de dispatch_without_payment, esto falla a propósito: la columna no puede guardarla.
ALTER TABLE approvals
  DROP CONSTRAINT approvals_action_check,
  ADD CONSTRAINT approvals_action_check CHECK (action IN (
    'cancel_prepared_item', 'apply_discount', 'reopen_paid_check', 'cash_out', 'close_shift_with_difference',
    'reopen_shift', 'prepare_before_transfer_confirmed', 'void_failed_delivery', 'move_sent_item', 'refund'
  ));
COMMENT ON COLUMN approvals.action IS 'La acción delicada (ApprovalAction del contrato): cancelar un platillo preparado, descuento, reabrir cuenta, salida de caja, corte con diferencia, reabrir turno, preparar antes de confirmar la transferencia, anular una entrega, mover un artículo enviado o devolver dinero.';
DROP TABLE audit_log;
ALTER TABLE approvals DROP CONSTRAINT approvals_company_id_id_key;
DROP TABLE payments;
ALTER TABLE deliveries DROP COLUMN failure_reason, DROP COLUMN delivered_at, DROP COLUMN out_at, DROP COLUMN requested_at, DROP COLUMN attempts;
ALTER TABLE order_items DROP COLUMN delivered_at, DROP COLUMN ready_at, DROP COLUMN started_at, DROP COLUMN sent_at;
COMMENT ON COLUMN orders.payment_method IS 'Cómo dijo que va a pagar: cash (efectivo) o transfer (transferencia). No es un pago: eso llega en la 2.4.';
DROP INDEX orders_delivery_date_idx;
DROP INDEX orders_live_idx;
ALTER TABLE orders
  DROP CONSTRAINT orders_ended_check, DROP CONSTRAINT orders_promised_check,
  DROP COLUMN reason, DROP COLUMN ended_by, DROP COLUMN ended_at, DROP COLUMN closed_at, DROP COLUMN released_at,
  DROP COLUMN confirmed_at, DROP COLUMN taken_by, DROP COLUMN promised_to, DROP COLUMN promised_from;
