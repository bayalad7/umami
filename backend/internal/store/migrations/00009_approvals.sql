-- Autorizaciones del administrador para acciones delicadas (CU-024, ADR-0026 §11; sesión 1.2.3). Modelo:
-- docs/src/conceptos/modelo-de-datos.md §Autenticación y docs/src/conceptos/estados.md §Autorización.
--
-- Cómo funciona: una fila es a la vez la solicitud y el registro de quién pidió y quién autorizó. En la 1.2.3 solo
-- existe el modo local (el administrador escribe su PIN en ese dispositivo): la fila nace aprobada (granted) con la
-- huella de un token de un solo uso que dura 2 minutos. La acción delicada lo usa con ConsumeApproval, un UPDATE que
-- solo cambia la fila si el token es de esa acción, ese objetivo, un importe que no pasa del autorizado, esa sucursal
-- y esa sesión, y no ha vencido ni se usó: así no se puede usar dos veces ni para otra cosa. El modo remoto (pending,
-- denied, expired y el canal de eventos) llega en la 2.2.3 (P-066).
--
-- Es una tabla de negocio normal: RLS por empresa (al pedir y al usar una autorización la empresa ya se conoce).

-- +goose Up

-- La autorización apunta a la sesión que la pidió con llave compuesta (ADR-0023 §1): hace falta esta llave única.
ALTER TABLE sessions ADD CONSTRAINT sessions_company_id_id_key UNIQUE (company_id, id);

CREATE TABLE approvals (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  action text NOT NULL CHECK (action IN (
    'cancel_prepared_item', 'apply_discount', 'reopen_paid_check', 'cash_out', 'close_shift_with_difference',
    'reopen_shift', 'prepare_before_transfer_confirmed', 'void_failed_delivery', 'move_sent_item', 'refund'
  )),
  subject_type text NULL CHECK (subject_type IN ('order', 'order_item', 'check', 'payment', 'delivery', 'shift')),
  subject_id uuid NULL,
  amount_cents bigint NULL CHECK (amount_cents >= 0),
  mode text NOT NULL CHECK (mode IN ('local', 'remote')),
  status text NOT NULL CHECK (status IN ('pending', 'granted', 'denied', 'expired', 'used')),
  requested_by uuid NOT NULL REFERENCES users (id),
  requested_session_id uuid NOT NULL,
  decided_by uuid NULL REFERENCES users (id),
  reason text NULL CHECK (reason <> '' AND length(reason) <= 200),
  token_hash text NULL UNIQUE CHECK (token_hash ~ '^[0-9a-f]{64}$'),
  token_expires_at timestamptz NULL,
  expires_at timestamptz NULL,
  decided_at timestamptz NULL,
  used_at timestamptz NULL,
  created_at timestamptz NOT NULL,
  FOREIGN KEY (company_id, branch_id) REFERENCES branches (company_id, id),
  FOREIGN KEY (company_id, requested_session_id) REFERENCES sessions (company_id, id),
  -- Lo que se toca va completo o no va (una salida de caja nueva no tiene objetivo).
  CHECK ((subject_type IS NULL) = (subject_id IS NULL)),
  -- Aprobada o usada: tiene quién decidió y su token. Usada: cuándo.
  CHECK (status NOT IN ('granted', 'used') OR (decided_by IS NOT NULL AND token_hash IS NOT NULL AND token_expires_at IS NOT NULL)),
  CHECK ((status = 'used') = (used_at IS NOT NULL))
);

CREATE INDEX approvals_branch_status_idx ON approvals (company_id, branch_id, status, created_at);

COMMENT ON TABLE approvals IS
  'Autorización del administrador para una acción delicada (CU-024): la solicitud y el registro de quién pidió y quién autorizó. Su token es de un solo uso, dura 2 minutos y solo sirve para esa acción, objetivo, importe, sucursal y sesión. RLS por empresa.';
COMMENT ON COLUMN approvals.id IS 'Identificador de la autorización (UUIDv7).';
COMMENT ON COLUMN approvals.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN approvals.branch_id IS 'Sucursal donde se hace la acción (branches.id, de la misma empresa).';
COMMENT ON COLUMN approvals.action IS 'La acción delicada (ApprovalAction del contrato): cancelar un platillo preparado, descuento, reabrir cuenta, salida de caja, corte con diferencia, reabrir turno, preparar antes de confirmar la transferencia, anular una entrega, mover un artículo enviado o devolver dinero.';
COMMENT ON COLUMN approvals.subject_type IS 'Qué tipo de cosa toca la acción (order, order_item, check, payment, delivery, shift); nulo si crea algo nuevo (una salida de caja).';
COMMENT ON COLUMN approvals.subject_id IS 'El id de lo que toca la acción; nulo junto con subject_type.';
COMMENT ON COLUMN approvals.amount_cents IS 'Importe autorizado en centavos (descuento, salida, devolución): la acción no puede usar uno mayor. Nulo si la acción no tiene importe.';
COMMENT ON COLUMN approvals.mode IS 'local (el administrador escribe su PIN en ese dispositivo) o remote (desde el suyo, 2.2.3).';
COMMENT ON COLUMN approvals.status IS 'pending, granted, denied, expired o used (estados.md §Autorización).';
COMMENT ON COLUMN approvals.requested_by IS 'Quien intentó la acción y pidió la autorización (users.id).';
COMMENT ON COLUMN approvals.requested_session_id IS 'La sesión que la pidió (sessions.id): el token solo sirve desde ella.';
COMMENT ON COLUMN approvals.decided_by IS 'El administrador que aprobó o negó (users.id); nulo mientras está pendiente o si venció.';
COMMENT ON COLUMN approvals.reason IS 'Por qué se pidió (hasta 200 caracteres); nulo si no se dijo.';
COMMENT ON COLUMN approvals.token_hash IS 'Huella SHA-256 (hexadecimal) del token uma_…; nunca el token. Nula mientras no se aprueba.';
COMMENT ON COLUMN approvals.token_expires_at IS 'Hasta cuándo sirve el token (UTC): 2 minutos después de aprobarse.';
COMMENT ON COLUMN approvals.expires_at IS 'Hasta cuándo espera respuesta una solicitud remota (5 minutos); nulo en local, que nace aprobada.';
COMMENT ON COLUMN approvals.decided_at IS 'Cuándo se aprobó o negó (UTC).';
COMMENT ON COLUMN approvals.used_at IS 'Cuándo se hizo la acción con el token (UTC); nulo si todavía no.';
COMMENT ON COLUMN approvals.created_at IS 'Cuándo se pidió (UTC).';

ALTER TABLE approvals ENABLE ROW LEVEL SECURITY;
ALTER TABLE approvals FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON approvals
  USING (company_id = current_company_id())
  WITH CHECK (company_id = current_company_id());
COMMENT ON POLICY company_isolation ON approvals IS
  'Solo las autorizaciones de la empresa declarada. Sin empresa, ninguna fila.';
-- La API crea, lee y marca como usadas; nunca borra (es el registro de CU-024).
GRANT SELECT, INSERT, UPDATE ON approvals TO umami_app;

-- El registro de accesos también guarda cada autorización concedida.
ALTER TABLE auth_events DROP CONSTRAINT auth_events_kind_check;
ALTER TABLE auth_events ADD CONSTRAINT auth_events_kind_check CHECK (kind IN (
  'login_succeeded', 'login_failed', 'login_locked', 'logged_out', 'logged_out_everywhere',
  'company_selected', 'password_changed', 'password_reset_by_admin',
  'pin_succeeded', 'pin_failed', 'pin_locked', 'pin_disabled', 'pin_changed', 'pin_reset_by_admin',
  'device_paired', 'device_revoked', 'staff_created', 'approval_granted'
));

-- +goose Down
ALTER TABLE auth_events DROP CONSTRAINT auth_events_kind_check;
ALTER TABLE auth_events ADD CONSTRAINT auth_events_kind_check CHECK (kind IN (
  'login_succeeded', 'login_failed', 'login_locked', 'logged_out', 'logged_out_everywhere',
  'company_selected', 'password_changed', 'password_reset_by_admin',
  'pin_succeeded', 'pin_failed', 'pin_locked', 'pin_disabled', 'pin_changed', 'pin_reset_by_admin',
  'device_paired', 'device_revoked', 'staff_created'
));
DROP TABLE approvals;
ALTER TABLE sessions DROP CONSTRAINT sessions_company_id_id_key;
