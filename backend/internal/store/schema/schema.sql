-- Espejo del esquema de la base de Umami después de aplicar todas las migraciones.
-- GENERADO por TestSchemaSnapshot (backend/internal/store/schema_snapshot_test.go). No se edita a mano:
--   go test ./backend/internal/store -run TestSchemaSnapshot -update
-- Es para leer y comparar; la base se crea con las migraciones (cmd/migrate), no con este archivo.
-- Última migración: 00020_order_progress.sql

-- ==================================================================================================
-- Esquemas

CREATE SCHEMA auth AUTHORIZATION umami_owner;
COMMENT ON SCHEMA auth IS 'Funciones SECURITY DEFINER de la autenticación: la única puerta para leer credenciales y sesiones antes de saber la empresa (ADR-0026, ADR-0011). Cada función hace una sola cosa; la lógica está en Go.';

CREATE SCHEMA public AUTHORIZATION pg_database_owner;
COMMENT ON SCHEMA public IS 'Las tablas de negocio de Umami (empresas, sucursales, personal, catálogo…) con Row Level Security por empresa, y los catálogos del SAT. Las funciones de la autenticación viven en el esquema auth.';

-- Extensiones: plpgsql 1.0 (pg_catalog);

-- ==================================================================================================
-- Tablas

-- public.approvals
CREATE TABLE public.approvals (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    action text NOT NULL,
    subject_type text,
    subject_id uuid,
    amount_cents bigint,
    mode text NOT NULL,
    status text NOT NULL,
    requested_by uuid NOT NULL,
    requested_session_id uuid NOT NULL,
    decided_by uuid,
    reason text,
    token_hash text,
    token_expires_at timestamp with time zone,
    expires_at timestamp with time zone,
    decided_at timestamp with time zone,
    used_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL
);
ALTER TABLE public.approvals OWNER TO umami_owner;
ALTER TABLE public.approvals ADD CONSTRAINT approvals_action_check CHECK ((action = ANY (ARRAY['cancel_prepared_item'::text, 'apply_discount'::text, 'reopen_paid_check'::text, 'cash_out'::text, 'close_shift_with_difference'::text, 'reopen_shift'::text, 'prepare_before_transfer_confirmed'::text, 'void_failed_delivery'::text, 'move_sent_item'::text, 'refund'::text, 'dispatch_without_payment'::text])));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_amount_cents_check CHECK ((amount_cents >= 0));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_check CHECK (((subject_type IS NULL) = (subject_id IS NULL)));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_check1 CHECK (((status <> ALL (ARRAY['granted'::text, 'used'::text])) OR ((decided_by IS NOT NULL) AND (token_hash IS NOT NULL) AND (token_expires_at IS NOT NULL))));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_check2 CHECK (((status = 'used'::text) = (used_at IS NOT NULL)));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.approvals ADD CONSTRAINT approvals_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.approvals ADD CONSTRAINT approvals_company_id_requested_session_id_fkey FOREIGN KEY (company_id, requested_session_id) REFERENCES sessions(company_id, id);
ALTER TABLE public.approvals ADD CONSTRAINT approvals_decided_by_fkey FOREIGN KEY (decided_by) REFERENCES users(id);
ALTER TABLE public.approvals ADD CONSTRAINT approvals_mode_check CHECK ((mode = ANY (ARRAY['local'::text, 'remote'::text])));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_pkey PRIMARY KEY (id);
ALTER TABLE public.approvals ADD CONSTRAINT approvals_reason_check CHECK (((reason <> ''::text) AND (length(reason) <= 200)));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_requested_by_fkey FOREIGN KEY (requested_by) REFERENCES users(id);
ALTER TABLE public.approvals ADD CONSTRAINT approvals_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'granted'::text, 'denied'::text, 'expired'::text, 'used'::text])));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_subject_type_check CHECK ((subject_type = ANY (ARRAY['order'::text, 'order_item'::text, 'check'::text, 'payment'::text, 'delivery'::text, 'shift'::text])));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_token_hash_check CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text));
ALTER TABLE public.approvals ADD CONSTRAINT approvals_token_hash_key UNIQUE (token_hash);
CREATE INDEX approvals_branch_status_idx ON public.approvals USING btree (company_id, branch_id, status, created_at);
ALTER TABLE public.approvals ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.approvals FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.approvals AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.approvals TO umami_app;
COMMENT ON TABLE public.approvals IS 'Autorización del administrador para una acción delicada (CU-024): la solicitud y el registro de quién pidió y quién autorizó. Su token es de un solo uso, dura 2 minutos y solo sirve para esa acción, objetivo, importe, sucursal y sesión. RLS por empresa.';
COMMENT ON COLUMN public.approvals.id IS 'Identificador de la autorización (UUIDv7).';
COMMENT ON COLUMN public.approvals.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.approvals.branch_id IS 'Sucursal donde se hace la acción (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.approvals.action IS 'La acción delicada (ApprovalAction del contrato): cancelar un platillo preparado, descuento, reabrir cuenta, salida de caja, corte con diferencia, reabrir turno, preparar antes de confirmar la transferencia, anular una entrega, mover un artículo enviado, devolver dinero o mandar un pedido sin haber recibido el dinero.';
COMMENT ON COLUMN public.approvals.subject_type IS 'Qué tipo de cosa toca la acción (order, order_item, check, payment, delivery, shift); nulo si crea algo nuevo (una salida de caja).';
COMMENT ON COLUMN public.approvals.subject_id IS 'El id de lo que toca la acción; nulo junto con subject_type.';
COMMENT ON COLUMN public.approvals.amount_cents IS 'Importe autorizado en centavos (descuento, salida, devolución): la acción no puede usar uno mayor. Nulo si la acción no tiene importe.';
COMMENT ON COLUMN public.approvals.mode IS 'local (el administrador escribe su PIN en ese dispositivo) o remote (desde el suyo, 2.2.3).';
COMMENT ON COLUMN public.approvals.status IS 'pending, granted, denied, expired o used (estados.md §Autorización).';
COMMENT ON COLUMN public.approvals.requested_by IS 'Quien intentó la acción y pidió la autorización (users.id).';
COMMENT ON COLUMN public.approvals.requested_session_id IS 'La sesión que la pidió (sessions.id): el token solo sirve desde ella.';
COMMENT ON COLUMN public.approvals.decided_by IS 'El administrador que aprobó o negó (users.id); nulo mientras está pendiente o si venció.';
COMMENT ON COLUMN public.approvals.reason IS 'Por qué se pidió (hasta 200 caracteres); nulo si no se dijo.';
COMMENT ON COLUMN public.approvals.token_hash IS 'Huella SHA-256 (hexadecimal) del token uma_…; nunca el token. Nula mientras no se aprueba.';
COMMENT ON COLUMN public.approvals.token_expires_at IS 'Hasta cuándo sirve el token (UTC): 2 minutos después de aprobarse.';
COMMENT ON COLUMN public.approvals.expires_at IS 'Hasta cuándo espera respuesta una solicitud remota (5 minutos); nulo en local, que nace aprobada.';
COMMENT ON COLUMN public.approvals.decided_at IS 'Cuándo se aprobó o negó (UTC).';
COMMENT ON COLUMN public.approvals.used_at IS 'Cuándo se hizo la acción con el token (UTC); nulo si todavía no.';
COMMENT ON COLUMN public.approvals.created_at IS 'Cuándo se pidió (UTC).';

-- public.audit_log
CREATE TABLE public.audit_log (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid,
    actor_id uuid,
    device_id uuid,
    action text NOT NULL,
    entity_type text NOT NULL,
    entity_id uuid NOT NULL,
    before jsonb NOT NULL,
    after jsonb NOT NULL,
    reason text,
    approval_id uuid,
    authorized_by uuid,
    request_id text,
    occurred_at timestamp with time zone NOT NULL
);
ALTER TABLE public.audit_log OWNER TO umami_owner;
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_action_check CHECK ((action ~ '^[a-z_]+\.[a-z_]+$'::text));
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES users(id);
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_after_check CHECK ((jsonb_typeof(after) = 'object'::text));
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_authorized_by_fkey FOREIGN KEY (authorized_by) REFERENCES users(id);
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_before_check CHECK ((jsonb_typeof(before) = 'object'::text));
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_check CHECK (((approval_id IS NULL) = (authorized_by IS NULL)));
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_company_id_approval_id_fkey FOREIGN KEY (company_id, approval_id) REFERENCES approvals(company_id, id);
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_company_id_device_id_fkey FOREIGN KEY (company_id, device_id) REFERENCES devices(company_id, id);
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_entity_type_check CHECK ((entity_type ~ '^[a-z_]+$'::text));
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_pkey PRIMARY KEY (id);
ALTER TABLE public.audit_log ADD CONSTRAINT audit_log_reason_check CHECK ((reason <> ''::text));
CREATE INDEX audit_log_entity_idx ON public.audit_log USING btree (company_id, entity_type, entity_id, occurred_at);
ALTER TABLE public.audit_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.audit_log FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.audit_log AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT ON public.audit_log TO umami_app;
COMMENT ON TABLE public.audit_log IS 'La bitácora de auditoría: quién hizo qué, cuándo, con qué motivo y quién lo autorizó. Se escribe en la misma transacción que el cambio y no se modifica ni se borra. RLS por empresa.';
COMMENT ON COLUMN public.audit_log.id IS 'Identificador (UUIDv7).';
COMMENT ON COLUMN public.audit_log.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.audit_log.branch_id IS 'Sucursal (branches.id, de la misma empresa); nula si la acción fue de toda la empresa.';
COMMENT ON COLUMN public.audit_log.actor_id IS 'Quién lo hizo (users.id); nulo si fue el sistema.';
COMMENT ON COLUMN public.audit_log.device_id IS 'Desde qué dispositivo emparejado (devices.id); nulo si fue con una sesión de correo y contraseña.';
COMMENT ON COLUMN public.audit_log.action IS 'Qué se hizo, con el mismo nombre que su evento: order.cancelled, payment.confirmed…';
COMMENT ON COLUMN public.audit_log.entity_type IS 'Qué tipo de cosa cambió: order, payment, delivery…';
COMMENT ON COLUMN public.audit_log.entity_id IS 'El id de lo que cambió, en la tabla de su tipo.';
COMMENT ON COLUMN public.audit_log.before IS 'Solo los datos que cambiaron, con su valor de antes. Sin datos personales del cliente: esto no se puede borrar.';
COMMENT ON COLUMN public.audit_log.after IS 'Los mismos datos con su valor de después.';
COMMENT ON COLUMN public.audit_log.reason IS 'El motivo que escribió quien lo hizo; nulo si la acción no lo pide. Es texto libre: puede traer datos del cliente aunque se pida no escribirlos (P-007).';
COMMENT ON COLUMN public.audit_log.approval_id IS 'La autorización que se usó (approvals.id, CU-024); nula si no hizo falta.';
COMMENT ON COLUMN public.audit_log.authorized_by IS 'El administrador que autorizó con su PIN (users.id); nulo si no hizo falta.';
COMMENT ON COLUMN public.audit_log.request_id IS 'El X-Request-Id de la petición, para encontrarla en los registros del servidor.';
COMMENT ON COLUMN public.audit_log.occurred_at IS 'Cuándo pasó (UTC).';

-- public.auth_events
CREATE TABLE public.auth_events (
    id uuid DEFAULT uuidv7() NOT NULL,
    kind text NOT NULL,
    user_id uuid,
    company_id uuid,
    email_hash text,
    ip inet,
    user_agent text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    device_id uuid
);
ALTER TABLE public.auth_events OWNER TO umami_owner;
ALTER TABLE public.auth_events ADD CONSTRAINT auth_events_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.auth_events ADD CONSTRAINT auth_events_device_fkey FOREIGN KEY (company_id, device_id) REFERENCES devices(company_id, id);
ALTER TABLE public.auth_events ADD CONSTRAINT auth_events_email_hash_check CHECK ((email_hash ~ '^[0-9a-f]{64}$'::text));
ALTER TABLE public.auth_events ADD CONSTRAINT auth_events_kind_check CHECK ((kind = ANY (ARRAY['login_succeeded'::text, 'login_failed'::text, 'login_locked'::text, 'logged_out'::text, 'logged_out_everywhere'::text, 'company_selected'::text, 'password_changed'::text, 'password_reset_by_admin'::text, 'pin_succeeded'::text, 'pin_failed'::text, 'pin_locked'::text, 'pin_disabled'::text, 'pin_changed'::text, 'pin_reset_by_admin'::text, 'device_paired'::text, 'device_revoked'::text, 'staff_created'::text, 'approval_granted'::text, 'invitation_created'::text, 'invitation_accepted'::text])));
ALTER TABLE public.auth_events ADD CONSTRAINT auth_events_pkey PRIMARY KEY (id);
ALTER TABLE public.auth_events ADD CONSTRAINT auth_events_user_agent_check CHECK ((length(user_agent) <= 512));
ALTER TABLE public.auth_events ADD CONSTRAINT auth_events_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id);
CREATE INDEX auth_events_created_at_idx ON public.auth_events USING btree (created_at);
ALTER TABLE public.auth_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.auth_events FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON public.auth_events AS PERMISSIVE FOR ALL TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON TABLE public.auth_events IS 'Registro de accesos (ADR-0026 §10): inicios, fallos, bloqueos, cierres y cambios de contraseña. Nunca contraseñas ni tokens. Se guarda 12 meses. RLS forzado solo para umami_owner; leerlo desde la API llega con la pantalla de accesos.';
COMMENT ON COLUMN public.auth_events.id IS 'Identificador del evento (UUIDv7: ordena por tiempo).';
COMMENT ON COLUMN public.auth_events.kind IS 'Qué pasó: inicio de sesión (login_*), cierres (logged_out*), company_selected, contraseña (password_*), PIN (pin_*), dispositivos (device_paired, device_revoked), staff_created, approval_granted o invitaciones (invitation_created, con quien invitó; invitation_accepted, con quien aceptó).';
COMMENT ON COLUMN public.auth_events.user_id IS 'La persona (users.id), si se sabe; nula en un inicio fallido con un correo desconocido.';
COMMENT ON COLUMN public.auth_events.company_id IS 'La empresa (companies.id), si ya se sabía; nula antes de elegirla.';
COMMENT ON COLUMN public.auth_events.email_hash IS 'Huella del correo normalizado en los intentos de inicio de sesión; nunca el correo en claro.';
COMMENT ON COLUMN public.auth_events.ip IS 'IP de la petición (dato personal, P-007).';
COMMENT ON COLUMN public.auth_events.user_agent IS 'Navegador o app de la petición (hasta 512 caracteres).';
COMMENT ON COLUMN public.auth_events.created_at IS 'Cuándo pasó (UTC).';
COMMENT ON COLUMN public.auth_events.device_id IS 'El dispositivo donde pasó (devices.id, de la misma empresa); nulo si no fue en un dispositivo emparejado.';

-- public.availability_blocks
CREATE TABLE public.availability_blocks (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    product_id uuid,
    option_id uuid,
    from_date date NOT NULL,
    to_date date,
    reason text,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.availability_blocks OWNER TO umami_owner;
ALTER TABLE public.availability_blocks ADD CONSTRAINT availability_blocks_check CHECK ((num_nonnulls(product_id, option_id) = 1));
ALTER TABLE public.availability_blocks ADD CONSTRAINT availability_blocks_check1 CHECK (((to_date IS NULL) OR (to_date >= from_date)));
ALTER TABLE public.availability_blocks ADD CONSTRAINT availability_blocks_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.availability_blocks ADD CONSTRAINT availability_blocks_company_id_option_id_fkey FOREIGN KEY (company_id, option_id) REFERENCES options(company_id, id);
ALTER TABLE public.availability_blocks ADD CONSTRAINT availability_blocks_company_id_product_id_fkey FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id);
ALTER TABLE public.availability_blocks ADD CONSTRAINT availability_blocks_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.availability_blocks ADD CONSTRAINT availability_blocks_pkey PRIMARY KEY (id);
ALTER TABLE public.availability_blocks ADD CONSTRAINT availability_blocks_reason_check CHECK ((reason <> ''::text));
ALTER TABLE public.availability_blocks ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.availability_blocks FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.availability_blocks AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.availability_blocks TO umami_app;
COMMENT ON TABLE public.availability_blocks IS 'Un producto o una opción agotados en una sucursal, por día de entrega: «agotado por hoy» no bloquea un pedido programado para otro día (H6). Lo que no tiene precio no se bloquea aquí: no se ofrece por la regla de precio. RLS por empresa.';
COMMENT ON COLUMN public.availability_blocks.id IS 'Identificador del bloqueo (UUIDv7).';
COMMENT ON COLUMN public.availability_blocks.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.availability_blocks.branch_id IS 'Sucursal donde está agotado (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.availability_blocks.product_id IS 'El producto agotado (products.id); nulo si lo agotado es una opción.';
COMMENT ON COLUMN public.availability_blocks.option_id IS 'La opción agotada (options.id), por ejemplo el pulpo; nula si lo agotado es un producto.';
COMMENT ON COLUMN public.availability_blocks.from_date IS 'Primer día de entrega (día de operación de la sucursal) en que está agotado.';
COMMENT ON COLUMN public.availability_blocks.to_date IS 'Último día de entrega en que está agotado; nulo = hasta que alguien lo reactive.';
COMMENT ON COLUMN public.availability_blocks.reason IS 'Por qué («se acabó el pulpo»); nulo si no se escribió.';
COMMENT ON COLUMN public.availability_blocks.archived_at IS 'Cuándo se quitó el bloqueo antes de tiempo; nulo si sigue.';
COMMENT ON COLUMN public.availability_blocks.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.availability_blocks.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.availability_blocks.created_by IS 'Quién marcó el agotado (users.id); nulo si lo hizo el sistema.';

-- public.branch_payment_options
CREATE TABLE public.branch_payment_options (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    service_mode text NOT NULL,
    method text NOT NULL,
    timing text NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.branch_payment_options OWNER TO umami_owner;
ALTER TABLE public.branch_payment_options ADD CONSTRAINT branch_payment_options_check CHECK (((method <> 'cash'::text) OR (timing = 'on_receipt'::text)));
ALTER TABLE public.branch_payment_options ADD CONSTRAINT branch_payment_options_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.branch_payment_options ADD CONSTRAINT branch_payment_options_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.branch_payment_options ADD CONSTRAINT branch_payment_options_method_check CHECK ((method = ANY (ARRAY['cash'::text, 'transfer'::text])));
ALTER TABLE public.branch_payment_options ADD CONSTRAINT branch_payment_options_pkey PRIMARY KEY (branch_id, service_mode, method, timing);
ALTER TABLE public.branch_payment_options ADD CONSTRAINT branch_payment_options_service_mode_check CHECK ((service_mode = ANY (ARRAY['pickup'::text, 'delivery'::text])));
ALTER TABLE public.branch_payment_options ADD CONSTRAINT branch_payment_options_timing_check CHECK ((timing = ANY (ARRAY['prepay'::text, 'on_receipt'::text])));
ALTER TABLE public.branch_payment_options ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.branch_payment_options FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.branch_payment_options AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.branch_payment_options TO umami_app;
COMMENT ON TABLE public.branch_payment_options IS 'Formas de pago que una sucursal acepta en los pedidos en línea, por modalidad. Dejar de aceptar una la archiva; volver a aceptarla reactiva la misma fila. RLS por empresa.';
COMMENT ON COLUMN public.branch_payment_options.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.branch_payment_options.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.branch_payment_options.service_mode IS 'Modalidad: pickup (para recoger) o delivery (a domicilio).';
COMMENT ON COLUMN public.branch_payment_options.method IS 'Cómo paga el cliente: cash (efectivo) o transfer (transferencia). La tarjeta y el pago en línea llegan en la 3.2.';
COMMENT ON COLUMN public.branch_payment_options.timing IS 'Cuándo paga: prepay (por adelantado, antes de preparar) u on_receipt (al recibir o recoger).';
COMMENT ON COLUMN public.branch_payment_options.archived_at IS 'Cuándo se dejó de aceptar; nulo si se acepta.';
COMMENT ON COLUMN public.branch_payment_options.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.branch_payment_options.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.branch_payment_options.created_by IS 'Quién la agregó (users.id); nulo si lo hizo la semilla o el sistema.';

-- public.branch_price_overrides
CREATE TABLE public.branch_price_overrides (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    rule_id uuid NOT NULL,
    price_cents bigint NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.branch_price_overrides OWNER TO umami_owner;
ALTER TABLE public.branch_price_overrides ADD CONSTRAINT branch_price_overrides_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.branch_price_overrides ADD CONSTRAINT branch_price_overrides_company_id_rule_id_fkey FOREIGN KEY (company_id, rule_id) REFERENCES price_rules(company_id, id);
ALTER TABLE public.branch_price_overrides ADD CONSTRAINT branch_price_overrides_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.branch_price_overrides ADD CONSTRAINT branch_price_overrides_pkey PRIMARY KEY (branch_id, rule_id);
ALTER TABLE public.branch_price_overrides ADD CONSTRAINT branch_price_overrides_price_cents_check CHECK ((price_cents > 0));
ALTER TABLE public.branch_price_overrides ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.branch_price_overrides FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.branch_price_overrides AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.branch_price_overrides TO umami_app;
COMMENT ON TABLE public.branch_price_overrides IS 'Otro precio para una regla en una sucursal. Cambia solo el importe: las condiciones son las de la regla, así que sigue coincidiendo exactamente una regla. RLS por empresa.';
COMMENT ON COLUMN public.branch_price_overrides.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.branch_price_overrides.branch_id IS 'La sucursal con otro precio (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.branch_price_overrides.rule_id IS 'La regla del menú de la empresa (price_rules.id).';
COMMENT ON COLUMN public.branch_price_overrides.price_cents IS 'Precio en centavos con IVA incluido en esta sucursal, en lugar de price_rules.price_cents. Mayor que cero.';
COMMENT ON COLUMN public.branch_price_overrides.archived_at IS 'Cuándo se quitó el ajuste (la sucursal vuelve al precio de la empresa); nulo si está vigente.';
COMMENT ON COLUMN public.branch_price_overrides.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.branch_price_overrides.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.branch_price_overrides.created_by IS 'Quién hizo el ajuste (users.id); nulo si lo hizo la semilla o el sistema.';

-- public.branch_products
CREATE TABLE public.branch_products (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    product_id uuid NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    station_id uuid,
    sort integer,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.branch_products OWNER TO umami_owner;
ALTER TABLE public.branch_products ADD CONSTRAINT branch_products_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.branch_products ADD CONSTRAINT branch_products_company_id_branch_id_station_id_fkey FOREIGN KEY (company_id, branch_id, station_id) REFERENCES stations(company_id, branch_id, id);
ALTER TABLE public.branch_products ADD CONSTRAINT branch_products_company_id_product_id_fkey FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id);
ALTER TABLE public.branch_products ADD CONSTRAINT branch_products_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.branch_products ADD CONSTRAINT branch_products_pkey PRIMARY KEY (branch_id, product_id);
ALTER TABLE public.branch_products ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.branch_products FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.branch_products AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.branch_products TO umami_app;
COMMENT ON TABLE public.branch_products IS 'Ajuste de un producto en una sucursal: si lo vende y en qué estación se prepara. Sin fila, la sucursal vende el producto en su estación del tipo products.station_kind. RLS por empresa.';
COMMENT ON COLUMN public.branch_products.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.branch_products.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.branch_products.product_id IS 'El producto del menú de la empresa (products.id).';
COMMENT ON COLUMN public.branch_products.enabled IS 'Falso si la sucursal no vende este producto (no se ofrece ahí).';
COMMENT ON COLUMN public.branch_products.station_id IS 'Estación de esta sucursal donde se prepara (stations.id, de la misma sucursal); nula = la de su tipo.';
COMMENT ON COLUMN public.branch_products.sort IS 'Orden propio del producto en esta sucursal; nulo = el de la empresa.';
COMMENT ON COLUMN public.branch_products.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.branch_products.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.branch_products.created_by IS 'Quién hizo el ajuste (users.id); nulo si lo hizo la semilla o el sistema.';

-- public.branch_settings
CREATE TABLE public.branch_settings (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    online_orders_paused boolean DEFAULT false NOT NULL,
    online_cutoff_time time without time zone,
    prep_minutes integer DEFAULT 30 NOT NULL,
    max_days_ahead integer DEFAULT 14 NOT NULL,
    online_version integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by uuid,
    whatsapp_phone text
);
ALTER TABLE public.branch_settings OWNER TO umami_owner;
ALTER TABLE public.branch_settings ADD CONSTRAINT branch_settings_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.branch_settings ADD CONSTRAINT branch_settings_max_days_ahead_check CHECK (((max_days_ahead >= 0) AND (max_days_ahead <= 60)));
ALTER TABLE public.branch_settings ADD CONSTRAINT branch_settings_online_version_check CHECK ((online_version >= 0));
ALTER TABLE public.branch_settings ADD CONSTRAINT branch_settings_pkey PRIMARY KEY (branch_id);
ALTER TABLE public.branch_settings ADD CONSTRAINT branch_settings_prep_minutes_check CHECK (((prep_minutes >= 0) AND (prep_minutes <= 1440)));
ALTER TABLE public.branch_settings ADD CONSTRAINT branch_settings_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES users(id);
ALTER TABLE public.branch_settings ADD CONSTRAINT branch_settings_whatsapp_phone_check CHECK ((whatsapp_phone ~ '^\+[1-9][0-9]{9,14}$'::text));
ALTER TABLE public.branch_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.branch_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.branch_settings AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.branch_settings TO umami_app;
COMMENT ON TABLE public.branch_settings IS 'Configuración de una sucursal, una fila por sucursal; sin fila, valen los valores de fábrica. Hoy, la de los pedidos en línea (CU-025, ADR-0030); los avisos de pedido sin atender llegan en la 1.5. RLS por empresa.';
COMMENT ON COLUMN public.branch_settings.company_id IS 'Empresa de la sucursal (companies.id).';
COMMENT ON COLUMN public.branch_settings.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.branch_settings.online_orders_paused IS 'Verdadero si el administrador pausó los pedidos en línea: la web no crea órdenes hasta que se reanuden. No afecta a sala, mostrador ni a las órdenes ya recibidas.';
COMMENT ON COLUMN public.branch_settings.online_cutoff_time IS 'Hora de corte, en el reloj de la sucursal: hasta esa hora del día de operación anterior se puede pedir para un día. No aplica a los pedidos del mismo día. Nula = sin corte.';
COMMENT ON COLUMN public.branch_settings.prep_minutes IS 'Minutos de preparación (de fábrica, 30): la anticipación mínima de una hora de hoy y cuánto antes pasa a cocina un pedido programado (CU-010).';
COMMENT ON COLUMN public.branch_settings.max_days_ahead IS 'Con cuántos días de operación de anticipación se puede programar un pedido (de fábrica, 14); 0 = solo para hoy.';
COMMENT ON COLUMN public.branch_settings.online_version IS 'Cuántas veces se guardó la configuración de pedidos en línea (corte, minutos, días, formas de pago y horarios). Es el ETag con que dos personas no se pisan; pausar o cerrar un día no la cambia.';
COMMENT ON COLUMN public.branch_settings.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.branch_settings.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.branch_settings.updated_by IS 'Quién hizo el último cambio (users.id); nulo si lo hizo la semilla o el sistema.';
COMMENT ON COLUMN public.branch_settings.whatsapp_phone IS 'WhatsApp de la sucursal para sus clientes, con código de país (+523120000000); nulo si no tiene y no se ofrece escribirle. Es aparte de branches.phone, que puede ser fijo. Cambia con online_version.';

-- public.branch_transfer_accounts
CREATE TABLE public.branch_transfer_accounts (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    bank_name text NOT NULL,
    holder_name text NOT NULL,
    clabe character(18) NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid,
    archived_by uuid
);
ALTER TABLE public.branch_transfer_accounts OWNER TO umami_owner;
ALTER TABLE public.branch_transfer_accounts ADD CONSTRAINT branch_transfer_accounts_archived_by_fkey FOREIGN KEY (archived_by) REFERENCES users(id);
ALTER TABLE public.branch_transfer_accounts ADD CONSTRAINT branch_transfer_accounts_bank_name_check CHECK (((bank_name <> ''::text) AND (char_length(bank_name) <= 60)));
ALTER TABLE public.branch_transfer_accounts ADD CONSTRAINT branch_transfer_accounts_clabe_check CHECK ((clabe ~ '^[0-9]{18}$'::text));
ALTER TABLE public.branch_transfer_accounts ADD CONSTRAINT branch_transfer_accounts_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.branch_transfer_accounts ADD CONSTRAINT branch_transfer_accounts_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.branch_transfer_accounts ADD CONSTRAINT branch_transfer_accounts_holder_name_check CHECK (((holder_name <> ''::text) AND (char_length(holder_name) <= 120)));
ALTER TABLE public.branch_transfer_accounts ADD CONSTRAINT branch_transfer_accounts_pkey PRIMARY KEY (id);
CREATE UNIQUE INDEX branch_transfer_accounts_current_key ON public.branch_transfer_accounts USING btree (branch_id) WHERE (archived_at IS NULL);
ALTER TABLE public.branch_transfer_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.branch_transfer_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.branch_transfer_accounts AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT ON public.branch_transfer_accounts TO umami_app;
GRANT UPDATE (archived_at, updated_at, archived_by) ON public.branch_transfer_accounts TO umami_app;
COMMENT ON TABLE public.branch_transfer_accounts IS 'La cuenta que una sucursal enseña a los clientes que pagan por transferencia (ADR-0033). Una vigente por sucursal; al cambiarla, la anterior se archiva y queda quién lo hizo. RLS por empresa.';
COMMENT ON COLUMN public.branch_transfer_accounts.id IS 'Identificador (UUIDv7).';
COMMENT ON COLUMN public.branch_transfer_accounts.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.branch_transfer_accounts.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.branch_transfer_accounts.bank_name IS 'Banco, como lo busca el cliente en su app; hasta 60 caracteres.';
COMMENT ON COLUMN public.branch_transfer_accounts.holder_name IS 'Titular, como aparece al transferir; hasta 120 caracteres.';
COMMENT ON COLUMN public.branch_transfer_accounts.clabe IS 'CLABE interbancaria, 18 dígitos. El último es su dígito verificador y lo revisa Go antes de guardar.';
COMMENT ON COLUMN public.branch_transfer_accounts.archived_at IS 'Cuándo se cambió por otra o se quitó; nulo si está vigente.';
COMMENT ON COLUMN public.branch_transfer_accounts.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.branch_transfer_accounts.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.branch_transfer_accounts.created_by IS 'Quién la puso (users.id); nulo si lo hizo la semilla o el sistema.';
COMMENT ON COLUMN public.branch_transfer_accounts.archived_by IS 'Quién la cambió o la quitó (users.id); nulo si está vigente o si lo hizo la semilla o el sistema.';

-- public.branches
CREATE TABLE public.branches (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    name text NOT NULL,
    folio_prefix text NOT NULL,
    timezone text DEFAULT 'America/Mexico_City'::text NOT NULL,
    business_day_starts_at time without time zone NOT NULL,
    currency character(3) DEFAULT 'MXN'::bpchar NOT NULL,
    address text,
    lat numeric(9,6),
    lng numeric(9,6),
    phone text,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid,
    slug text
);
ALTER TABLE public.branches OWNER TO umami_owner;
ALTER TABLE public.branches ADD CONSTRAINT branches_address_check CHECK ((address <> ''::text));
ALTER TABLE public.branches ADD CONSTRAINT branches_check CHECK (((lat IS NULL) = (lng IS NULL)));
ALTER TABLE public.branches ADD CONSTRAINT branches_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.branches ADD CONSTRAINT branches_company_id_folio_prefix_key UNIQUE (company_id, folio_prefix);
ALTER TABLE public.branches ADD CONSTRAINT branches_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.branches ADD CONSTRAINT branches_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.branches ADD CONSTRAINT branches_currency_fkey FOREIGN KEY (currency) REFERENCES currencies(code);
ALTER TABLE public.branches ADD CONSTRAINT branches_folio_prefix_check CHECK ((folio_prefix ~ '^[A-Z0-9]{1,8}$'::text));
ALTER TABLE public.branches ADD CONSTRAINT branches_lat_check CHECK (((lat >= ('-90'::integer)::numeric) AND (lat <= (90)::numeric)));
ALTER TABLE public.branches ADD CONSTRAINT branches_lng_check CHECK (((lng >= ('-180'::integer)::numeric) AND (lng <= (180)::numeric)));
ALTER TABLE public.branches ADD CONSTRAINT branches_name_check CHECK ((name <> ''::text));
ALTER TABLE public.branches ADD CONSTRAINT branches_phone_check CHECK ((phone <> ''::text));
ALTER TABLE public.branches ADD CONSTRAINT branches_pkey PRIMARY KEY (id);
ALTER TABLE public.branches ADD CONSTRAINT branches_slug_check CHECK (((slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'::text) AND ((char_length(slug) >= 3) AND (char_length(slug) <= 40))));
ALTER TABLE public.branches ADD CONSTRAINT branches_timezone_check CHECK ((timezone <> ''::text));
CREATE UNIQUE INDEX branches_slug_key ON public.branches USING btree (slug) WHERE (archived_at IS NULL);
ALTER TABLE public.branches ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.branches FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.branches AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
CREATE POLICY definer_functions_read ON public.branches AS PERMISSIVE FOR SELECT TO umami_owner USING (true);
GRANT INSERT, SELECT, UPDATE ON public.branches TO umami_app;
COMMENT ON TABLE public.branches IS 'Sucursal de una empresa: donde se opera (pedidos, caja, cocina). RLS por empresa; la sucursal la filtran las consultas (ADR-0011).';
COMMENT ON COLUMN public.branches.id IS 'Identificador de la sucursal (UUIDv7, ADR-0013). Es el branch_id de las tablas de sucursal.';
COMMENT ON COLUMN public.branches.company_id IS 'Empresa a la que pertenece la sucursal (companies.id).';
COMMENT ON COLUMN public.branches.name IS 'Nombre de la sucursal que ve el personal y el cliente.';
COMMENT ON COLUMN public.branches.folio_prefix IS 'Prefijo de los folios legibles de la sucursal (por ejemplo MACH), único dentro de la empresa; mayúsculas y dígitos, hasta 8.';
COMMENT ON COLUMN public.branches.timezone IS 'Zona horaria de la sucursal en formato IANA (America/Mexico_City); con ella se calculan horarios y el día de operación.';
COMMENT ON COLUMN public.branches.business_day_starts_at IS 'Hora local en la que empieza el día de operación: lo vendido antes de esa hora cuenta para el día anterior (la operación pasa de la medianoche).';
COMMENT ON COLUMN public.branches.currency IS 'Moneda funcional de la sucursal; clave del catálogo c_Moneda del SAT (currencies.code). Las órdenes, los pagos y los movimientos de caja guardan una copia.';
COMMENT ON COLUMN public.branches.address IS 'Domicilio de la sucursal en texto libre; nulo si no se ha capturado.';
COMMENT ON COLUMN public.branches.lat IS 'Latitud de la sucursal en grados (WGS 84), origen del cálculo de envío; nula junto con lng si no se ha capturado.';
COMMENT ON COLUMN public.branches.lng IS 'Longitud de la sucursal en grados (WGS 84); nula junto con lat si no se ha capturado.';
COMMENT ON COLUMN public.branches.phone IS 'Teléfono de la sucursal para los clientes; nulo si no se ha capturado.';
COMMENT ON COLUMN public.branches.archived_at IS 'Cuándo se archivó la sucursal; nulo si está activa. Nada se borra.';
COMMENT ON COLUMN public.branches.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.branches.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';
COMMENT ON COLUMN public.branches.created_by IS 'Quién creó la sucursal (users.id); nulo si la creó la semilla o el sistema.';
COMMENT ON COLUMN public.branches.slug IS 'Dirección pública de la página de pedidos de la sucursal (/el-machin): de 3 a 40 letras minúsculas sin acentos, números y guiones sueltos; única en todo Umami entre las sucursales no archivadas. Nula si la sucursal no tiene página. ADR-0029.';

-- public.categories
CREATE TABLE public.categories (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    name text NOT NULL,
    sort integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.categories OWNER TO umami_owner;
ALTER TABLE public.categories ADD CONSTRAINT categories_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.categories ADD CONSTRAINT categories_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.categories ADD CONSTRAINT categories_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.categories ADD CONSTRAINT categories_name_check CHECK ((name <> ''::text));
ALTER TABLE public.categories ADD CONSTRAINT categories_pkey PRIMARY KEY (id);
CREATE UNIQUE INDEX categories_company_id_name_key ON public.categories USING btree (company_id, name) WHERE (archived_at IS NULL);
ALTER TABLE public.categories ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.categories FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.categories AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.categories TO umami_app;
COMMENT ON TABLE public.categories IS 'Sección del menú de una empresa (Ceviches, Micheladas, Refrescos). RLS por empresa.';
COMMENT ON COLUMN public.categories.id IS 'Identificador de la sección (UUIDv7).';
COMMENT ON COLUMN public.categories.company_id IS 'Empresa dueña del menú (companies.id).';
COMMENT ON COLUMN public.categories.name IS 'Nombre de la sección como lo ve el cliente; único en la empresa.';
COMMENT ON COLUMN public.categories.sort IS 'Orden en el menú: de menor a mayor.';
COMMENT ON COLUMN public.categories.archived_at IS 'Cuándo se archivó la sección; nulo si está activa.';
COMMENT ON COLUMN public.categories.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.categories.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.categories.created_by IS 'Quién creó la sección (users.id); nulo si la creó la semilla o el sistema.';

-- public.closed_days
CREATE TABLE public.closed_days (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    day date NOT NULL,
    reason text,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid,
    updated_by uuid
);
ALTER TABLE public.closed_days OWNER TO umami_owner;
ALTER TABLE public.closed_days ADD CONSTRAINT closed_days_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.closed_days ADD CONSTRAINT closed_days_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.closed_days ADD CONSTRAINT closed_days_pkey PRIMARY KEY (branch_id, day);
ALTER TABLE public.closed_days ADD CONSTRAINT closed_days_reason_check CHECK (((reason <> ''::text) AND (char_length(reason) <= 120)));
ALTER TABLE public.closed_days ADD CONSTRAINT closed_days_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES users(id);
ALTER TABLE public.closed_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.closed_days FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.closed_days AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.closed_days TO umami_app;
COMMENT ON TABLE public.closed_days IS 'Días en que una sucursal no recibe pedidos en línea (festivos y cierres). No cancela las órdenes ya recibidas para ese día. RLS por empresa.';
COMMENT ON COLUMN public.closed_days.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.closed_days.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.closed_days.day IS 'Día de operación cerrado.';
COMMENT ON COLUMN public.closed_days.reason IS 'Por qué se cierra («Navidad»), para el personal, hasta 120 caracteres; nulo si no se dijo.';
COMMENT ON COLUMN public.closed_days.archived_at IS 'Cuándo se volvió a abrir el día; nulo si sigue cerrado. Cerrarlo otra vez reactiva la misma fila.';
COMMENT ON COLUMN public.closed_days.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.closed_days.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.closed_days.created_by IS 'Quién cerró el día (users.id); nulo si lo hizo la semilla o el sistema.';
COMMENT ON COLUMN public.closed_days.updated_by IS 'Quién hizo el último cambio: cerrar el día, cambiar el motivo o volver a abrirlo (users.id); nulo si lo hizo la semilla o el sistema, o si fue antes de la migración 00016.';

-- public.companies
CREATE TABLE public.companies (
    id uuid DEFAULT uuidv7() NOT NULL,
    name text NOT NULL,
    legal_name text,
    rfc text,
    plan text,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid,
    logo_url text,
    brand_color text
);
ALTER TABLE public.companies OWNER TO umami_owner;
ALTER TABLE public.companies ADD CONSTRAINT companies_brand_color_check CHECK ((brand_color ~ '^#[0-9a-f]{6}$'::text));
ALTER TABLE public.companies ADD CONSTRAINT companies_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.companies ADD CONSTRAINT companies_legal_name_check CHECK ((legal_name <> ''::text));
ALTER TABLE public.companies ADD CONSTRAINT companies_logo_url_check CHECK (((logo_url ~ '^https://[^\s]+$'::text) AND (char_length(logo_url) <= 2048)));
ALTER TABLE public.companies ADD CONSTRAINT companies_name_check CHECK ((name <> ''::text));
ALTER TABLE public.companies ADD CONSTRAINT companies_pkey PRIMARY KEY (id);
ALTER TABLE public.companies ADD CONSTRAINT companies_plan_check CHECK ((plan <> ''::text));
ALTER TABLE public.companies ADD CONSTRAINT companies_rfc_check CHECK ((rfc ~ '^[A-ZÑ&]{3,4}[0-9]{6}[A-Z0-9]{3}$'::text));
ALTER TABLE public.companies ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.companies FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_read ON public.companies AS PERMISSIVE FOR SELECT TO umami_owner USING (true);
CREATE POLICY company_isolation ON public.companies AS PERMISSIVE FOR ALL TO public USING ((id = current_company_id())) WITH CHECK ((id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.companies TO umami_app;
COMMENT ON TABLE public.companies IS 'Empresa (cliente de Umami): la raíz de la separación de datos. Cada fila de negocio pertenece a una empresa. RLS: solo se ve la empresa declarada en la transacción.';
COMMENT ON COLUMN public.companies.id IS 'Identificador de la empresa (UUIDv7, ADR-0013). Es el company_id de todas las demás tablas.';
COMMENT ON COLUMN public.companies.name IS 'Nombre comercial con el que se conoce a la empresa.';
COMMENT ON COLUMN public.companies.legal_name IS 'Razón social o nombre fiscal; nulo hasta que se capturen los datos fiscales.';
COMMENT ON COLUMN public.companies.rfc IS 'RFC de la empresa (12 caracteres persona moral, 13 persona física), en mayúsculas; nulo hasta que se capture.';
COMMENT ON COLUMN public.companies.plan IS 'Plan contratado de Umami (venta como SaaS, fase 4); nulo mientras no hay planes.';
COMMENT ON COLUMN public.companies.archived_at IS 'Cuándo se archivó la empresa; nulo si está activa. Nada se borra (convenciones del modelo).';
COMMENT ON COLUMN public.companies.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.companies.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';
COMMENT ON COLUMN public.companies.created_by IS 'Quién creó la empresa (users.id); nulo si la creó la semilla o el sistema.';
COMMENT ON COLUMN public.companies.logo_url IS 'Dirección https del logo del restaurante (hasta 2048 caracteres), para la web de pedidos; nula si no tiene y la página muestra solo el nombre. Subir imágenes a Umami llega en la 1.6.1 (P-076). ADR-0029.';
COMMENT ON COLUMN public.companies.brand_color IS 'Color del restaurante en hexadecimal y minúsculas (#rrggbb), para la web de pedidos; nulo si no tiene y se usa el acento de Umami. Con poco contraste se usa solo de adorno. ADR-0029.';

-- public.currencies
CREATE TABLE public.currencies (
    code character(3) NOT NULL,
    name text NOT NULL,
    decimals smallint NOT NULL,
    variation_percent smallint,
    valid_from date NOT NULL,
    valid_to date
);
ALTER TABLE public.currencies OWNER TO umami_owner;
ALTER TABLE public.currencies ADD CONSTRAINT currencies_check CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)));
ALTER TABLE public.currencies ADD CONSTRAINT currencies_code_check CHECK ((code ~ '^[A-Z]{3}$'::text));
ALTER TABLE public.currencies ADD CONSTRAINT currencies_decimals_check CHECK (((decimals >= 0) AND (decimals <= 4)));
ALTER TABLE public.currencies ADD CONSTRAINT currencies_name_check CHECK ((name <> ''::text));
ALTER TABLE public.currencies ADD CONSTRAINT currencies_pkey PRIMARY KEY (code);
ALTER TABLE public.currencies ADD CONSTRAINT currencies_variation_percent_check CHECK (((variation_percent >= 0) AND (variation_percent <= 100)));
GRANT SELECT ON public.currencies TO umami_app;
COMMENT ON TABLE public.currencies IS 'Catálogo c_Moneda del SAT (CFDI 4.0): monedas en las que puede operar una sucursal. Global, sin RLS; se actualiza con una migración nueva cuando el SAT publica otra versión.';
COMMENT ON COLUMN public.currencies.code IS 'Clave de la moneda en el catálogo c_Moneda del SAT (código ISO 4217), por ejemplo MXN.';
COMMENT ON COLUMN public.currencies.name IS 'Descripción de la moneda tal como la publica el SAT.';
COMMENT ON COLUMN public.currencies.decimals IS 'Decimales que admite la moneda en el CFDI, según el SAT (MXN: 2). Los importes se guardan en la unidad mínima (centavos, ADR-0012).';
COMMENT ON COLUMN public.currencies.variation_percent IS 'Porcentaje de variación que el SAT permite en el tipo de cambio del CFDI; nulo si el SAT no lo define.';
COMMENT ON COLUMN public.currencies.valid_from IS 'Fecha de inicio de vigencia de la moneda en el catálogo del SAT.';
COMMENT ON COLUMN public.currencies.valid_to IS 'Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente.';

-- public.deliveries
CREATE TABLE public.deliveries (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    order_id uuid NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    address_text text NOT NULL,
    address_references text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    address_lat numeric(9,6),
    address_lng numeric(9,6),
    distance_m integer,
    charged_km integer,
    rate_kind text,
    attempts integer DEFAULT 0 NOT NULL,
    requested_at timestamp with time zone,
    out_at timestamp with time zone,
    delivered_at timestamp with time zone,
    failure_reason text
);
ALTER TABLE public.deliveries OWNER TO umami_owner;
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_address_lat_check CHECK (((address_lat >= ('-90'::integer)::numeric) AND (address_lat <= (90)::numeric)));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_address_lng_check CHECK (((address_lng >= ('-180'::integer)::numeric) AND (address_lng <= (180)::numeric)));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_address_references_check CHECK (((address_references <> ''::text) AND (char_length(address_references) <= 200)));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_address_text_check CHECK (((address_text <> ''::text) AND (char_length(address_text) <= 300)));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_attempts_check CHECK ((attempts >= 0));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_charged_km_check CHECK ((charged_km >= 1));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_company_id_branch_id_order_id_fkey FOREIGN KEY (company_id, branch_id, order_id) REFERENCES orders(company_id, branch_id, id);
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_distance_m_check CHECK ((distance_m >= 0));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_failure_reason_check CHECK (((failure_reason <> ''::text) AND (char_length(failure_reason) <= 200)));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_location_check CHECK (((address_lat IS NULL) = (address_lng IS NULL)));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_order_id_key UNIQUE (order_id);
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_pkey PRIMARY KEY (id);
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_quote_check CHECK ((((distance_m IS NULL) = (charged_km IS NULL)) AND ((distance_m IS NULL) = (rate_kind IS NULL)) AND ((distance_m IS NULL) OR (address_lat IS NOT NULL))));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_rate_kind_check CHECK ((rate_kind = ANY (ARRAY['normal'::text, 'rain'::text])));
ALTER TABLE public.deliveries ADD CONSTRAINT deliveries_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'requested'::text, 'out'::text, 'delivered'::text, 'failed'::text, 'cancelled'::text])));
ALTER TABLE public.deliveries ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.deliveries FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.deliveries AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.deliveries TO umami_app;
COMMENT ON TABLE public.deliveries IS 'La entrega de una orden a domicilio, una por orden: a dónde va y cómo se calculó su envío (el importe es orders.delivery_fee_cents). El repartidor llega en la 3.4. Trae datos personales (domicilio y ubicación). RLS por empresa.';
COMMENT ON COLUMN public.deliveries.id IS 'Identificador de la entrega (UUIDv7).';
COMMENT ON COLUMN public.deliveries.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.deliveries.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.deliveries.order_id IS 'La orden (orders.id, de la misma sucursal).';
COMMENT ON COLUMN public.deliveries.status IS 'Estado (estados.md §Entrega): pending, requested, out, delivered, failed o cancelled.';
COMMENT ON COLUMN public.deliveries.address_text IS 'Domicilio como lo escribió el cliente, hasta 300 caracteres. Dato personal.';
COMMENT ON COLUMN public.deliveries.address_references IS 'Señas para encontrarlo («portón azul»), hasta 200 caracteres; nulas si no hay. Dato personal.';
COMMENT ON COLUMN public.deliveries.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.deliveries.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.deliveries.address_lat IS 'Latitud que marcó el cliente en el mapa (WGS 84, grados); nula junto con address_lng si no la marcó. Dato personal.';
COMMENT ON COLUMN public.deliveries.address_lng IS 'Longitud que marcó el cliente en el mapa (WGS 84, grados). Dato personal.';
COMMENT ON COLUMN public.deliveries.distance_m IS 'Metros por calle con que se calculó el envío: la línea recta por el factor de calles. Nulo si no se pudo calcular.';
COMMENT ON COLUMN public.deliveries.charged_km IS 'Kilómetros cobrados. Nulo si no se pudo calcular.';
COMMENT ON COLUMN public.deliveries.rate_kind IS 'Tarifa que aplicó al pedir: normal o rain (lluvia). Nula si no se pudo calcular.';
COMMENT ON COLUMN public.deliveries.attempts IS 'Cuántas veces se ha pedido repartidor. El detalle de cada viaje (quién y cuánto cobró) llega en la 3.4.';
COMMENT ON COLUMN public.deliveries.requested_at IS 'Cuándo se pidió repartidor por última vez (UTC).';
COMMENT ON COLUMN public.deliveries.out_at IS 'Cuándo salió (UTC). Vuelve a ser nulo si no se pudo entregar.';
COMMENT ON COLUMN public.deliveries.delivered_at IS 'Cuándo se entregó (UTC).';
COMMENT ON COLUMN public.deliveries.failure_reason IS 'Por qué no se pudo entregar la última vez (hasta 200 caracteres). Es para el personal: el cliente no lo ve.';

-- public.delivery_rate_bands
CREATE TABLE public.delivery_rate_bands (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    table_id uuid NOT NULL,
    up_to_km integer NOT NULL,
    price_cents bigint NOT NULL
);
ALTER TABLE public.delivery_rate_bands OWNER TO umami_owner;
ALTER TABLE public.delivery_rate_bands ADD CONSTRAINT delivery_rate_bands_company_id_branch_id_table_id_fkey FOREIGN KEY (company_id, branch_id, table_id) REFERENCES delivery_rate_tables(company_id, branch_id, id);
ALTER TABLE public.delivery_rate_bands ADD CONSTRAINT delivery_rate_bands_pkey PRIMARY KEY (table_id, up_to_km);
ALTER TABLE public.delivery_rate_bands ADD CONSTRAINT delivery_rate_bands_price_cents_check CHECK (((price_cents >= 0) AND (price_cents <= 1000000)));
ALTER TABLE public.delivery_rate_bands ADD CONSTRAINT delivery_rate_bands_up_to_km_check CHECK (((up_to_km >= 1) AND (up_to_km <= 200)));
ALTER TABLE public.delivery_rate_bands ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.delivery_rate_bands FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.delivery_rate_bands AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT ON public.delivery_rate_bands TO umami_app;
COMMENT ON TABLE public.delivery_rate_bands IS 'Un renglón del tarifario: hasta tantos kilómetros, tanto. No cambia: cambiar un precio guarda otra tabla. RLS por empresa.';
COMMENT ON COLUMN public.delivery_rate_bands.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.delivery_rate_bands.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.delivery_rate_bands.table_id IS 'La tabla a la que pertenece (delivery_rate_tables.id).';
COMMENT ON COLUMN public.delivery_rate_bands.up_to_km IS 'Hasta cuántos kilómetros cobrados aplica; empieza donde termina el renglón anterior.';
COMMENT ON COLUMN public.delivery_rate_bands.price_cents IS 'Precio del envío en centavos.';

-- public.delivery_rate_tables
CREATE TABLE public.delivery_rate_tables (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    kind text NOT NULL,
    extra_km_cents bigint NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.delivery_rate_tables OWNER TO umami_owner;
ALTER TABLE public.delivery_rate_tables ADD CONSTRAINT delivery_rate_tables_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.delivery_rate_tables ADD CONSTRAINT delivery_rate_tables_company_id_branch_id_id_key UNIQUE (company_id, branch_id, id);
ALTER TABLE public.delivery_rate_tables ADD CONSTRAINT delivery_rate_tables_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.delivery_rate_tables ADD CONSTRAINT delivery_rate_tables_extra_km_cents_check CHECK (((extra_km_cents >= 0) AND (extra_km_cents <= 1000000)));
ALTER TABLE public.delivery_rate_tables ADD CONSTRAINT delivery_rate_tables_kind_check CHECK ((kind = ANY (ARRAY['normal'::text, 'rain'::text])));
ALTER TABLE public.delivery_rate_tables ADD CONSTRAINT delivery_rate_tables_pkey PRIMARY KEY (id);
CREATE UNIQUE INDEX delivery_rate_tables_current_key ON public.delivery_rate_tables USING btree (branch_id, kind) WHERE (archived_at IS NULL);
ALTER TABLE public.delivery_rate_tables ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.delivery_rate_tables FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.delivery_rate_tables AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.delivery_rate_tables TO umami_app;
COMMENT ON TABLE public.delivery_rate_tables IS 'Una tabla del tarifario de envío de una sucursal: la normal o la de lluvia. Al guardar otra, la anterior se archiva con sus renglones. RLS por empresa.';
COMMENT ON COLUMN public.delivery_rate_tables.id IS 'Identificador de la tabla (UUIDv7).';
COMMENT ON COLUMN public.delivery_rate_tables.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.delivery_rate_tables.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.delivery_rate_tables.kind IS 'Tarifa: normal o rain (la de lluvia, que se enciende cuando el proveedor la pide, CU-017).';
COMMENT ON COLUMN public.delivery_rate_tables.extra_km_cents IS 'Centavos que se suman por cada kilómetro después del último renglón.';
COMMENT ON COLUMN public.delivery_rate_tables.archived_at IS 'Cuándo se reemplazó por otra; nulo si está vigente.';
COMMENT ON COLUMN public.delivery_rate_tables.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.delivery_rate_tables.created_by IS 'Quién la guardó (users.id); nulo si lo hizo la semilla o el sistema.';

-- public.delivery_settings
CREATE TABLE public.delivery_settings (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    street_factor_permille integer DEFAULT 1300 NOT NULL,
    max_km integer,
    rain_minutes integer DEFAULT 120 NOT NULL,
    rain_until timestamp with time zone,
    rain_changed_at timestamp with time zone,
    rain_changed_by uuid,
    version integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by uuid
);
ALTER TABLE public.delivery_settings OWNER TO umami_owner;
ALTER TABLE public.delivery_settings ADD CONSTRAINT delivery_settings_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.delivery_settings ADD CONSTRAINT delivery_settings_max_km_check CHECK (((max_km >= 1) AND (max_km <= 200)));
ALTER TABLE public.delivery_settings ADD CONSTRAINT delivery_settings_pkey PRIMARY KEY (branch_id);
ALTER TABLE public.delivery_settings ADD CONSTRAINT delivery_settings_rain_changed_by_fkey FOREIGN KEY (rain_changed_by) REFERENCES users(id);
ALTER TABLE public.delivery_settings ADD CONSTRAINT delivery_settings_rain_minutes_check CHECK (((rain_minutes >= 15) AND (rain_minutes <= 720)));
ALTER TABLE public.delivery_settings ADD CONSTRAINT delivery_settings_street_factor_permille_check CHECK (((street_factor_permille >= 1000) AND (street_factor_permille <= 3000)));
ALTER TABLE public.delivery_settings ADD CONSTRAINT delivery_settings_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES users(id);
ALTER TABLE public.delivery_settings ADD CONSTRAINT delivery_settings_version_check CHECK ((version >= 0));
ALTER TABLE public.delivery_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.delivery_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.delivery_settings AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.delivery_settings TO umami_app;
COMMENT ON TABLE public.delivery_settings IS 'Cómo cobra el envío una sucursal, una fila por sucursal; sin fila, valen los valores de fábrica y todo envío queda por confirmar (ADR-0032). Los precios están en delivery_rate_tables y el punto de partida, en branches.lat y lng. RLS por empresa.';
COMMENT ON COLUMN public.delivery_settings.company_id IS 'Empresa de la sucursal (companies.id).';
COMMENT ON COLUMN public.delivery_settings.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.delivery_settings.street_factor_permille IS 'Por cuánto se multiplica la línea recta para estimar la distancia por calle, en milésimos (de fábrica, 1300 = 1.3).';
COMMENT ON COLUMN public.delivery_settings.max_km IS 'Hasta cuántos kilómetros cobrados tiene precio el envío; más lejos queda por confirmar. Nulo = sin distancia máxima propia (nunca más de 200 km).';
COMMENT ON COLUMN public.delivery_settings.rain_minutes IS 'Minutos que dura encendida la tarifa de lluvia si nadie la apaga (de fábrica, 120).';
COMMENT ON COLUMN public.delivery_settings.rain_until IS 'A qué hora deja de aplicar la tarifa de lluvia (UTC); nulo si está apagada. Una hora que ya pasó también es apagada.';
COMMENT ON COLUMN public.delivery_settings.rain_changed_at IS 'Cuándo se encendió o apagó la lluvia por última vez (UTC); nulo si nunca.';
COMMENT ON COLUMN public.delivery_settings.rain_changed_by IS 'Quién la encendió o apagó por última vez (users.id); nulo si nunca o si fue el sistema.';
COMMENT ON COLUMN public.delivery_settings.version IS 'Cuántas veces se guardó el tarifario. Es el ETag con que dos personas no se pisan; encender o apagar la lluvia no la cambia.';
COMMENT ON COLUMN public.delivery_settings.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.delivery_settings.updated_at IS 'Última vez que se guardó el tarifario (UTC).';
COMMENT ON COLUMN public.delivery_settings.updated_by IS 'Quién lo guardó (users.id); nulo si lo hizo la semilla o el sistema.';

-- public.device_pairing_codes
CREATE TABLE public.device_pairing_codes (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    device_id uuid NOT NULL,
    code_hash text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    used_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL
);
ALTER TABLE public.device_pairing_codes OWNER TO umami_owner;
ALTER TABLE public.device_pairing_codes ADD CONSTRAINT device_pairing_codes_code_hash_check CHECK ((code_hash ~ '^[0-9a-f]{64}$'::text));
ALTER TABLE public.device_pairing_codes ADD CONSTRAINT device_pairing_codes_code_hash_key UNIQUE (code_hash);
ALTER TABLE public.device_pairing_codes ADD CONSTRAINT device_pairing_codes_company_id_branch_id_device_id_fkey FOREIGN KEY (company_id, branch_id, device_id) REFERENCES devices(company_id, branch_id, id);
ALTER TABLE public.device_pairing_codes ADD CONSTRAINT device_pairing_codes_pkey PRIMARY KEY (id);
ALTER TABLE public.device_pairing_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.device_pairing_codes FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON public.device_pairing_codes AS PERMISSIVE FOR ALL TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON TABLE public.device_pairing_codes IS 'Códigos de emparejamiento de un solo uso (10 minutos, ADR-0026 §5). Solo su huella. RLS forzado con política solo para umami_owner: se canjean antes de saber la empresa, por las funciones de auth.';
COMMENT ON COLUMN public.device_pairing_codes.id IS 'Identificador del código (UUIDv7).';
COMMENT ON COLUMN public.device_pairing_codes.company_id IS 'Empresa del dispositivo (companies.id).';
COMMENT ON COLUMN public.device_pairing_codes.branch_id IS 'Sucursal del dispositivo (branches.id).';
COMMENT ON COLUMN public.device_pairing_codes.device_id IS 'El dispositivo que se empareja con este código (devices.id).';
COMMENT ON COLUMN public.device_pairing_codes.code_hash IS 'Huella SHA-256 (hexadecimal) del código normalizado (mayúsculas, sin guion); nunca el código.';
COMMENT ON COLUMN public.device_pairing_codes.expires_at IS 'Hasta cuándo sirve (UTC): 10 minutos después de emitirse, o antes si se emitió otro para el mismo dispositivo.';
COMMENT ON COLUMN public.device_pairing_codes.used_at IS 'Cuándo se canjeó (UTC); nula si no se ha usado. Un código sirve una sola vez.';
COMMENT ON COLUMN public.device_pairing_codes.created_at IS 'Cuándo se emitió (UTC).';

-- public.device_stations
CREATE TABLE public.device_stations (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    device_id uuid NOT NULL,
    station_id uuid NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.device_stations OWNER TO umami_owner;
ALTER TABLE public.device_stations ADD CONSTRAINT device_stations_company_id_branch_id_device_id_fkey FOREIGN KEY (company_id, branch_id, device_id) REFERENCES devices(company_id, branch_id, id);
ALTER TABLE public.device_stations ADD CONSTRAINT device_stations_company_id_branch_id_station_id_fkey FOREIGN KEY (company_id, branch_id, station_id) REFERENCES stations(company_id, branch_id, id);
ALTER TABLE public.device_stations ADD CONSTRAINT device_stations_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.device_stations ADD CONSTRAINT device_stations_pkey PRIMARY KEY (device_id, station_id);
ALTER TABLE public.device_stations ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.device_stations FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.device_stations AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.device_stations TO umami_app;
COMMENT ON TABLE public.device_stations IS 'Qué estaciones muestra una pantalla de cocina o de barra; una pantalla puede mostrar varias (CU-009). RLS por empresa.';
COMMENT ON COLUMN public.device_stations.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.device_stations.branch_id IS 'Sucursal de la pantalla y de la estación (las dos de la misma).';
COMMENT ON COLUMN public.device_stations.device_id IS 'La pantalla (devices.id).';
COMMENT ON COLUMN public.device_stations.station_id IS 'Una estación que muestra (stations.id).';
COMMENT ON COLUMN public.device_stations.archived_at IS 'Cuándo dejó de mostrarla; nulo si la muestra. Volver a mostrarla la reactiva.';
COMMENT ON COLUMN public.device_stations.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.device_stations.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.device_stations.created_by IS 'Quién la asignó (users.id); nulo si lo hizo la semilla o el sistema.';

-- public.devices
CREATE TABLE public.devices (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    name text NOT NULL,
    kind text NOT NULL,
    token_hash text,
    last_seen_at timestamp with time zone,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid,
    pin_failures_window_start timestamp with time zone,
    pin_failures_count integer DEFAULT 0 NOT NULL,
    paused_until timestamp with time zone
);
ALTER TABLE public.devices OWNER TO umami_owner;
ALTER TABLE public.devices ADD CONSTRAINT devices_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.devices ADD CONSTRAINT devices_company_id_branch_id_id_key UNIQUE (company_id, branch_id, id);
ALTER TABLE public.devices ADD CONSTRAINT devices_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.devices ADD CONSTRAINT devices_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.devices ADD CONSTRAINT devices_kind_check CHECK ((kind = ANY (ARRAY['tablet'::text, 'kitchen_screen'::text, 'register'::text, 'phone'::text])));
ALTER TABLE public.devices ADD CONSTRAINT devices_name_check CHECK ((name <> ''::text));
ALTER TABLE public.devices ADD CONSTRAINT devices_pin_failures_count_check CHECK ((pin_failures_count >= 0));
ALTER TABLE public.devices ADD CONSTRAINT devices_pkey PRIMARY KEY (id);
ALTER TABLE public.devices ADD CONSTRAINT devices_token_hash_check CHECK ((token_hash <> ''::text));
CREATE UNIQUE INDEX devices_token_hash_key ON public.devices USING btree (token_hash) WHERE (token_hash IS NOT NULL);
ALTER TABLE public.devices ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.devices FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_write ON public.devices AS PERMISSIVE FOR ALL TO umami_owner USING (true) WITH CHECK (true);
CREATE POLICY company_isolation ON public.devices AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.devices TO umami_app;
COMMENT ON TABLE public.devices IS 'Dispositivo registrado en una sucursal (tablet, pantalla de cocina, caja, celular). El personal entra en él con su PIN (CU-023). RLS por empresa.';
COMMENT ON COLUMN public.devices.id IS 'Identificador del dispositivo (UUIDv7).';
COMMENT ON COLUMN public.devices.company_id IS 'Empresa del dispositivo (companies.id).';
COMMENT ON COLUMN public.devices.branch_id IS 'Sucursal en la que está el dispositivo (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.devices.name IS 'Nombre para reconocerlo («Tablet de sala», «Pantalla caliente»).';
COMMENT ON COLUMN public.devices.kind IS 'Tipo: tablet (mesero), kitchen_screen (cocina o barra), register (caja), phone (celular).';
COMMENT ON COLUMN public.devices.token_hash IS 'Huella (hash) del token con el que el dispositivo se identifica; nunca el token en claro. Nula hasta que se registre (sesión 1.2).';
COMMENT ON COLUMN public.devices.last_seen_at IS 'Última vez que el dispositivo se conectó (UTC); nulo si nunca.';
COMMENT ON COLUMN public.devices.archived_at IS 'Cuándo se dio de baja el dispositivo; nulo si está activo.';
COMMENT ON COLUMN public.devices.created_at IS 'Cuándo se registró la fila (UTC).';
COMMENT ON COLUMN public.devices.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';
COMMENT ON COLUMN public.devices.created_by IS 'Quién registró el dispositivo (users.id); nulo si lo hizo la semilla o el sistema.';
COMMENT ON COLUMN public.devices.pin_failures_window_start IS 'Cuándo empezó la ventana actual de PIN fallidos en este dispositivo (UTC); nula si no hay. La ventana dura 15 minutos (ADR-0026 §5).';
COMMENT ON COLUMN public.devices.pin_failures_count IS 'PIN fallidos en la ventana actual, sumando a todas las personas. A los 20 se pausa el dispositivo.';
COMMENT ON COLUMN public.devices.paused_until IS 'Hasta cuándo el dispositivo no acepta PIN (UTC) por demasiados fallidos; nula si no está pausado.';

-- public.domain_events
CREATE TABLE public.domain_events (
    company_id uuid NOT NULL,
    seq bigint NOT NULL,
    id uuid DEFAULT uuidv7() NOT NULL,
    branch_id uuid,
    type text NOT NULL,
    aggregate_type text NOT NULL,
    aggregate_id uuid NOT NULL,
    version smallint DEFAULT 1 NOT NULL,
    actor_id uuid,
    data jsonb NOT NULL,
    occurred_at timestamp with time zone NOT NULL
);
ALTER TABLE public.domain_events OWNER TO umami_owner;
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES users(id);
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_aggregate_type_check CHECK ((aggregate_type = ANY (ARRAY['order'::text, 'item'::text, 'ticket'::text, 'check'::text, 'payment'::text, 'delivery'::text, 'shift'::text, 'approval'::text])));
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_check CHECK ((split_part(type, '.'::text, 1) = aggregate_type));
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_data_check CHECK ((jsonb_typeof(data) = 'object'::text));
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_id_key UNIQUE (id);
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_pkey PRIMARY KEY (company_id, seq);
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_seq_check CHECK ((seq > 0));
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_type_check CHECK ((type ~ '^[a-z]+\.[a-z_]+$'::text));
ALTER TABLE public.domain_events ADD CONSTRAINT domain_events_version_check CHECK ((version > 0));
ALTER TABLE public.domain_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.domain_events FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.domain_events AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT ON public.domain_events TO umami_app;
COMMENT ON TABLE public.domain_events IS 'Cada cambio que las pantallas tienen que saber (docs: estados.md; contrato: asyncapi.yaml), escrito en la misma transacción que el cambio. Con él se avisa por WebSocket y se le reenvía lo perdido a quien se reconecta (ADR-0034). No se modifica. RLS por empresa.';
COMMENT ON COLUMN public.domain_events.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.domain_events.seq IS 'Su número en la empresa, seguido y en el orden en que se confirmaron los cambios (event_counters).';
COMMENT ON COLUMN public.domain_events.id IS 'Identificador del evento (UUIDv7), para que quien lo reciba dos veces lo reconozca.';
COMMENT ON COLUMN public.domain_events.branch_id IS 'Sucursal del cambio (branches.id, de la misma empresa); nula si es de toda la empresa.';
COMMENT ON COLUMN public.domain_events.type IS 'Qué pasó: entidad y transición, como order.received. Los valores son los de estados.md y asyncapi.yaml.';
COMMENT ON COLUMN public.domain_events.aggregate_type IS 'La entidad que cambió: order, item, ticket, check, payment, delivery, shift o approval.';
COMMENT ON COLUMN public.domain_events.aggregate_id IS 'El id de lo que cambió, en la tabla de su entidad.';
COMMENT ON COLUMN public.domain_events.version IS 'Versión del formato de data. Sube si un cambio rompe a quien ya lo lee.';
COMMENT ON COLUMN public.domain_events.actor_id IS 'La persona que hizo el cambio (users.id); nula si fue el cliente o el sistema.';
COMMENT ON COLUMN public.domain_events.data IS 'Los ids y lo que cambió, no el objeto completo. Sin datos personales del cliente: esto lo ve cualquier pantalla suscrita.';
COMMENT ON COLUMN public.domain_events.occurred_at IS 'Cuándo pasó (UTC).';

-- public.event_counters
CREATE TABLE public.event_counters (
    company_id uuid NOT NULL,
    last_seq bigint NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE public.event_counters OWNER TO umami_owner;
ALTER TABLE public.event_counters ADD CONSTRAINT event_counters_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.event_counters ADD CONSTRAINT event_counters_last_seq_check CHECK ((last_seq > 0));
ALTER TABLE public.event_counters ADD CONSTRAINT event_counters_pkey PRIMARY KEY (company_id);
ALTER TABLE public.event_counters ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.event_counters FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.event_counters AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.event_counters TO umami_app;
COMMENT ON TABLE public.event_counters IS 'El número del último evento de cada empresa (ADR-0034). Su fila es también el candado que pone en fila las transacciones que escriben eventos. RLS por empresa.';
COMMENT ON COLUMN public.event_counters.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.event_counters.last_seq IS 'El seq del último evento; el siguiente es uno más. Sin fila, la empresa no tiene eventos.';
COMMENT ON COLUMN public.event_counters.updated_at IS 'Cuándo se tomó el último número (UTC).';

-- public.folio_counters
CREATE TABLE public.folio_counters (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    business_date date NOT NULL,
    kind text NOT NULL,
    last_value integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE public.folio_counters OWNER TO umami_owner;
ALTER TABLE public.folio_counters ADD CONSTRAINT folio_counters_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.folio_counters ADD CONSTRAINT folio_counters_kind_check CHECK ((kind = 'order'::text));
ALTER TABLE public.folio_counters ADD CONSTRAINT folio_counters_last_value_check CHECK ((last_value > 0));
ALTER TABLE public.folio_counters ADD CONSTRAINT folio_counters_pkey PRIMARY KEY (branch_id, business_date, kind);
ALTER TABLE public.folio_counters ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.folio_counters FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.folio_counters AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.folio_counters TO umami_app;
COMMENT ON TABLE public.folio_counters IS 'Último número de folio usado en una sucursal en un día de operación. Se incrementa dentro de la transacción que crea la orden: si algo falla, el número no se gasta. RLS por empresa.';
COMMENT ON COLUMN public.folio_counters.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.folio_counters.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.folio_counters.business_date IS 'Día de operación que cuenta.';
COMMENT ON COLUMN public.folio_counters.kind IS 'Qué se numera: order (órdenes). Las comandas (ticket) llegan en la 2.3.';
COMMENT ON COLUMN public.folio_counters.last_value IS 'El último número usado ese día; el siguiente es uno más.';
COMMENT ON COLUMN public.folio_counters.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.folio_counters.updated_at IS 'Última modificación de la fila (UTC).';

-- public.idempotency_keys
CREATE TABLE public.idempotency_keys (
    company_id uuid NOT NULL,
    user_id uuid NOT NULL,
    key text NOT NULL,
    method text NOT NULL,
    path text NOT NULL,
    request_hash text NOT NULL,
    status text NOT NULL,
    response_status integer,
    response_headers jsonb,
    response_body bytea,
    created_at timestamp with time zone NOT NULL,
    completed_at timestamp with time zone
);
ALTER TABLE public.idempotency_keys OWNER TO umami_owner;
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_check CHECK (((status = 'completed'::text) = ((response_status IS NOT NULL) AND (completed_at IS NOT NULL))));
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_key_check CHECK ((key ~ '^[A-Za-z0-9_-]{16,64}$'::text));
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_method_check CHECK ((method = ANY (ARRAY['POST'::text, 'PUT'::text, 'PATCH'::text, 'DELETE'::text])));
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_path_check CHECK (((path <> ''::text) AND (length(path) <= 512)));
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_pkey PRIMARY KEY (company_id, user_id, key);
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_request_hash_check CHECK ((request_hash ~ '^[0-9a-f]{64}$'::text));
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_response_status_check CHECK (((response_status >= 200) AND (response_status <= 499)));
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_status_check CHECK ((status = ANY (ARRAY['in_progress'::text, 'completed'::text, 'failed'::text])));
ALTER TABLE public.idempotency_keys ADD CONSTRAINT idempotency_keys_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id);
CREATE INDEX idempotency_keys_created_at_idx ON public.idempotency_keys USING btree (created_at);
ALTER TABLE public.idempotency_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.idempotency_keys FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.idempotency_keys AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.idempotency_keys TO umami_app;
COMMENT ON TABLE public.idempotency_keys IS 'Llaves de idempotencia de las escrituras (ADR-0013): la huella del cuerpo y la respuesta que se dio, para repetirla sin repetir el efecto. Por empresa y persona; caducan a las 24 horas. RLS por empresa.';
COMMENT ON COLUMN public.idempotency_keys.company_id IS 'Empresa de la sesión que hizo la petición (companies.id).';
COMMENT ON COLUMN public.idempotency_keys.user_id IS 'Persona que hizo la petición (users.id): la llave de una persona no choca con la de otra.';
COMMENT ON COLUMN public.idempotency_keys.key IS 'El valor del encabezado Idempotency-Key (16 a 64 letras, números, guion o guion bajo; se recomienda un UUIDv7).';
COMMENT ON COLUMN public.idempotency_keys.method IS 'Método HTTP de la petición (POST, PUT, PATCH o DELETE).';
COMMENT ON COLUMN public.idempotency_keys.path IS 'Ruta de la petición, sin la consulta (hasta 512 caracteres).';
COMMENT ON COLUMN public.idempotency_keys.request_hash IS 'Huella SHA-256 (hexadecimal) del método, la ruta y el cuerpo: la misma llave con otra huella es IDEMPOTENCY_KEY_REUSED.';
COMMENT ON COLUMN public.idempotency_keys.status IS 'in_progress (la primera petición sigue corriendo), completed (ya tiene respuesta guardada) o failed (respondió 5xx: un reintento con la misma llave vuelve a correr).';
COMMENT ON COLUMN public.idempotency_keys.response_status IS 'Código HTTP de la respuesta guardada (200 a 499; un 5xx no se guarda). Nulo en curso.';
COMMENT ON COLUMN public.idempotency_keys.response_headers IS 'Encabezados que se repiten con la respuesta (Content-Type, ETag), como objeto JSON. Nulo en curso.';
COMMENT ON COLUMN public.idempotency_keys.response_body IS 'Cuerpo de la respuesta guardada, tal cual se mandó (bytes). Nulo en curso o si no tenía cuerpo.';
COMMENT ON COLUMN public.idempotency_keys.created_at IS 'Cuándo llegó la primera petición (UTC). La llave caduca 24 horas después.';
COMMENT ON COLUMN public.idempotency_keys.completed_at IS 'Cuándo se guardó la respuesta (UTC); nulo en curso o fallida.';

-- public.invitations
CREATE TABLE public.invitations (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    email text NOT NULL,
    name text NOT NULL,
    roles text[] NOT NULL,
    can_take_orders boolean DEFAULT false NOT NULL,
    token_hash text NOT NULL,
    invited_by uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    accepted_at timestamp with time zone,
    accepted_by uuid,
    superseded_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL
);
ALTER TABLE public.invitations OWNER TO umami_owner;
ALTER TABLE public.invitations ADD CONSTRAINT invitations_accepted_by_fkey FOREIGN KEY (accepted_by) REFERENCES users(id);
ALTER TABLE public.invitations ADD CONSTRAINT invitations_check CHECK ((expires_at > created_at));
ALTER TABLE public.invitations ADD CONSTRAINT invitations_check1 CHECK (((accepted_at IS NULL) = (accepted_by IS NULL)));
ALTER TABLE public.invitations ADD CONSTRAINT invitations_check2 CHECK (((accepted_at IS NULL) OR (superseded_at IS NULL)));
ALTER TABLE public.invitations ADD CONSTRAINT invitations_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.invitations ADD CONSTRAINT invitations_email_check CHECK (((email ~ '^[^@\s]+@[^@\s]+$'::text) AND (char_length(email) <= 254)));
ALTER TABLE public.invitations ADD CONSTRAINT invitations_invited_by_fkey FOREIGN KEY (invited_by) REFERENCES users(id);
ALTER TABLE public.invitations ADD CONSTRAINT invitations_name_check CHECK (((name <> ''::text) AND (char_length(name) <= 120)));
ALTER TABLE public.invitations ADD CONSTRAINT invitations_pkey PRIMARY KEY (id);
ALTER TABLE public.invitations ADD CONSTRAINT invitations_roles_check CHECK (((cardinality(roles) >= 1) AND (roles <@ ARRAY['ADM'::text, 'CAJ'::text, 'MES'::text, 'COC'::text, 'BAR'::text, 'REP'::text])));
ALTER TABLE public.invitations ADD CONSTRAINT invitations_token_hash_check CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text));
ALTER TABLE public.invitations ADD CONSTRAINT invitations_token_hash_key UNIQUE (token_hash);
CREATE INDEX invitations_pending_email_idx ON public.invitations USING btree (company_id, branch_id, lower(email)) WHERE ((accepted_at IS NULL) AND (superseded_at IS NULL));
ALTER TABLE public.invitations ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.invitations FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_read ON public.invitations AS PERMISSIVE FOR SELECT TO umami_owner USING (true);
CREATE POLICY company_isolation ON public.invitations AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.invitations TO umami_app;
COMMENT ON TABLE public.invitations IS 'Invitación por correo a una sucursal (CU-040, ADR-0026 §4): enlace de un solo uso que dura 7 días. La asignación se crea solo al aceptarla. RLS por empresa; antes de saber la empresa solo se llega por auth.invitation_company.';
COMMENT ON COLUMN public.invitations.id IS 'Identificador de la invitación (UUIDv7).';
COMMENT ON COLUMN public.invitations.company_id IS 'Empresa que invita (companies.id).';
COMMENT ON COLUMN public.invitations.branch_id IS 'Sucursal a la que se invita (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.invitations.email IS 'Correo de la persona invitada, como lo escribió el administrador (hasta 254 caracteres). Se compara sin importar mayúsculas. No dice si ya tiene cuenta.';
COMMENT ON COLUMN public.invitations.name IS 'Cómo la nombró el administrador (hasta 120 caracteres), para reconocer la invitación. Si la persona crea su cuenta, usa el nombre que ella escriba; si ya tenía, se queda el suyo.';
COMMENT ON COLUMN public.invitations.roles IS 'Claves de los roles que tendrá en la sucursal al aceptar (ADM, CAJ, MES, COC, BAR, REP; al menos uno, sin repetir).';
COMMENT ON COLUMN public.invitations.can_take_orders IS 'Permiso «Atender pedidos» que tendrá al aceptar (CU-023, P-036).';
COMMENT ON COLUMN public.invitations.token_hash IS 'Huella SHA-256 (hexadecimal) del token umi_… del enlace; nunca el token.';
COMMENT ON COLUMN public.invitations.invited_by IS 'El administrador que invitó (users.id).';
COMMENT ON COLUMN public.invitations.expires_at IS 'Hasta cuándo sirve el enlace (UTC): 7 días después de crearlo.';
COMMENT ON COLUMN public.invitations.accepted_at IS 'Cuándo se aceptó (UTC); nula si no. Un enlace sirve una sola vez.';
COMMENT ON COLUMN public.invitations.accepted_by IS 'La persona que aceptó (users.id): la cuenta del correo de la invitación, nueva o existente. Nula si no se ha aceptado.';
COMMENT ON COLUMN public.invitations.superseded_at IS 'Cuándo otra invitación al mismo correo y sucursal la reemplazó (UTC); nula si no. Reemplazada ya no sirve.';
COMMENT ON COLUMN public.invitations.created_at IS 'Cuándo se creó (UTC).';

-- public.login_attempts
CREATE TABLE public.login_attempts (
    email_hash text NOT NULL,
    failed_count integer DEFAULT 0 NOT NULL,
    locked_until timestamp with time zone,
    last_failed_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE public.login_attempts OWNER TO umami_owner;
ALTER TABLE public.login_attempts ADD CONSTRAINT login_attempts_email_hash_check CHECK ((email_hash ~ '^[0-9a-f]{64}$'::text));
ALTER TABLE public.login_attempts ADD CONSTRAINT login_attempts_failed_count_check CHECK ((failed_count >= 0));
ALTER TABLE public.login_attempts ADD CONSTRAINT login_attempts_pkey PRIMARY KEY (email_hash);
ALTER TABLE public.login_attempts ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.login_attempts FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON public.login_attempts AS PERMISSIVE FOR ALL TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON TABLE public.login_attempts IS 'Intentos fallidos seguidos de inicio de sesión por correo (ADR-0026 §9). Un acierto los pone en cero. RLS forzado solo para umami_owner; la API la toca por las funciones de auth.';
COMMENT ON COLUMN public.login_attempts.email_hash IS 'Huella SHA-256 (hexadecimal) del correo normalizado; existe la cuenta o no.';
COMMENT ON COLUMN public.login_attempts.failed_count IS 'Intentos fallidos seguidos desde el último acierto.';
COMMENT ON COLUMN public.login_attempts.locked_until IS 'Hasta cuándo se rechazan los intentos de ese correo (UTC); nulo si no está bloqueado. Lo decide Go: 1 minuto a los 5 fallidos, el doble cada vez, hasta 15.';
COMMENT ON COLUMN public.login_attempts.last_failed_at IS 'Último intento fallido (UTC).';
COMMENT ON COLUMN public.login_attempts.updated_at IS 'Última modificación de la fila (UTC).';

-- public.membership_roles
CREATE TABLE public.membership_roles (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    membership_id uuid NOT NULL,
    role text NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.membership_roles OWNER TO umami_owner;
ALTER TABLE public.membership_roles ADD CONSTRAINT membership_roles_company_id_branch_id_membership_id_fkey FOREIGN KEY (company_id, branch_id, membership_id) REFERENCES memberships(company_id, branch_id, id);
ALTER TABLE public.membership_roles ADD CONSTRAINT membership_roles_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.membership_roles ADD CONSTRAINT membership_roles_pkey PRIMARY KEY (membership_id, role);
ALTER TABLE public.membership_roles ADD CONSTRAINT membership_roles_role_check CHECK ((role = ANY (ARRAY['ADM'::text, 'CAJ'::text, 'MES'::text, 'COC'::text, 'BAR'::text, 'REP'::text])));
ALTER TABLE public.membership_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.membership_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.membership_roles AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.membership_roles TO umami_app;
COMMENT ON TABLE public.membership_roles IS 'Los roles de una asignación. Una persona puede tener varios en la misma sucursal (CU-023) y roles distintos en sucursales distintas. RLS por empresa.';
COMMENT ON COLUMN public.membership_roles.company_id IS 'Empresa de la asignación (companies.id).';
COMMENT ON COLUMN public.membership_roles.branch_id IS 'Sucursal de la asignación (branches.id).';
COMMENT ON COLUMN public.membership_roles.membership_id IS 'La asignación a la que pertenece el rol (memberships.id).';
COMMENT ON COLUMN public.membership_roles.role IS 'Clave del rol: ADM administrador, CAJ cajero, MES mesero, COC cocinero, BAR bartender, REP repartidor (glosario). SUP no va aquí: es users.is_platform_admin.';
COMMENT ON COLUMN public.membership_roles.archived_at IS 'Cuándo se le quitó el rol; nulo si lo tiene. Volver a darlo lo reactiva (no se borra la fila).';
COMMENT ON COLUMN public.membership_roles.created_at IS 'Cuándo se dio el rol por primera vez (UTC).';
COMMENT ON COLUMN public.membership_roles.updated_at IS 'Última vez que se dio o se quitó el rol (UTC).';
COMMENT ON COLUMN public.membership_roles.created_by IS 'Quién dio el rol (users.id); nulo si lo dio la semilla o el sistema.';

-- public.memberships
CREATE TABLE public.memberships (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    user_id uuid NOT NULL,
    can_take_orders boolean DEFAULT false NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.memberships OWNER TO umami_owner;
ALTER TABLE public.memberships ADD CONSTRAINT memberships_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.memberships ADD CONSTRAINT memberships_company_id_branch_id_id_key UNIQUE (company_id, branch_id, id);
ALTER TABLE public.memberships ADD CONSTRAINT memberships_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.memberships ADD CONSTRAINT memberships_pkey PRIMARY KEY (id);
ALTER TABLE public.memberships ADD CONSTRAINT memberships_user_id_branch_id_key UNIQUE (user_id, branch_id);
ALTER TABLE public.memberships ADD CONSTRAINT memberships_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id);
ALTER TABLE public.memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.memberships FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_read ON public.memberships AS PERMISSIVE FOR SELECT TO umami_owner USING (true);
CREATE POLICY company_isolation ON public.memberships AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.memberships TO umami_app;
COMMENT ON TABLE public.memberships IS 'Asignación: una persona en una sucursal, con sus roles (membership_roles) y el permiso «Atender pedidos». Sin una asignación activa, la persona no ve nada de esa empresa. RLS por empresa.';
COMMENT ON COLUMN public.memberships.id IS 'Identificador de la asignación (UUIDv7).';
COMMENT ON COLUMN public.memberships.company_id IS 'Empresa de la sucursal (companies.id).';
COMMENT ON COLUMN public.memberships.branch_id IS 'Sucursal en la que trabaja la persona (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.memberships.user_id IS 'La persona (users.id).';
COMMENT ON COLUMN public.memberships.can_take_orders IS 'Permiso «Atender pedidos»: capturar y confirmar pedidos de WhatsApp, teléfono y web, sea cual sea su rol (CU-004, CU-005, CU-023; P-036).';
COMMENT ON COLUMN public.memberships.archived_at IS 'Cuándo se dio de baja a la persona en esta sucursal; nulo si está activa. Dar de baja le quita la entrada pero no borra lo que hizo (CU-023).';
COMMENT ON COLUMN public.memberships.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.memberships.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';
COMMENT ON COLUMN public.memberships.created_by IS 'Quién dio de alta la asignación (users.id); nulo si la creó la semilla o el sistema.';

-- public.menu_snapshots
CREATE TABLE public.menu_snapshots (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    version integer NOT NULL,
    data jsonb NOT NULL,
    label text,
    published_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    format text NOT NULL
);
ALTER TABLE public.menu_snapshots OWNER TO umami_owner;
ALTER TABLE public.menu_snapshots ADD CONSTRAINT menu_snapshots_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.menu_snapshots ADD CONSTRAINT menu_snapshots_company_id_version_key UNIQUE (company_id, version);
ALTER TABLE public.menu_snapshots ADD CONSTRAINT menu_snapshots_format_check CHECK ((format = ANY (ARRAY['seed'::text, 'umami.menu/1'::text])));
ALTER TABLE public.menu_snapshots ADD CONSTRAINT menu_snapshots_label_check CHECK ((label <> ''::text));
ALTER TABLE public.menu_snapshots ADD CONSTRAINT menu_snapshots_pkey PRIMARY KEY (id);
ALTER TABLE public.menu_snapshots ADD CONSTRAINT menu_snapshots_published_by_fkey FOREIGN KEY (published_by) REFERENCES users(id);
ALTER TABLE public.menu_snapshots ADD CONSTRAINT menu_snapshots_version_check CHECK ((version > 0));
ALTER TABLE public.menu_snapshots ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.menu_snapshots FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.menu_snapshots AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT ON public.menu_snapshots TO umami_app;
COMMENT ON TABLE public.menu_snapshots IS 'Versión guardada del menú completo de una empresa y de los ajustes de cada sucursal. Cada «Guardar» del administrador crea una, que se puede consultar y restaurar (CU-022). RLS por empresa.';
COMMENT ON COLUMN public.menu_snapshots.id IS 'Identificador de la versión (UUIDv7).';
COMMENT ON COLUMN public.menu_snapshots.company_id IS 'Empresa dueña del menú (companies.id).';
COMMENT ON COLUMN public.menu_snapshots.version IS 'Número de versión, consecutivo por empresa: 1, 2, 3…';
COMMENT ON COLUMN public.menu_snapshots.data IS 'El menú y los ajustes por sucursal tal como quedaron al guardar (JSON).';
COMMENT ON COLUMN public.menu_snapshots.label IS 'Nota del administrador sobre el cambio («Precios de diciembre»); nula si no puso.';
COMMENT ON COLUMN public.menu_snapshots.published_by IS 'Quién guardó la versión (users.id); nulo si la creó la semilla o el sistema.';
COMMENT ON COLUMN public.menu_snapshots.created_at IS 'Cuándo se guardó la versión (UTC).';
COMMENT ON COLUMN public.menu_snapshots.format IS 'Con qué formato se guardó data: umami.menu/1 (el documento MenuVersionData del contrato, se puede restaurar) o seed (el catalog.json de la semilla, con llaves de texto; no se restaura). P-059.';

-- public.option_group_variants
CREATE TABLE public.option_group_variants (
    company_id uuid NOT NULL,
    product_id uuid NOT NULL,
    group_id uuid NOT NULL,
    variant_id uuid NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.option_group_variants OWNER TO umami_owner;
ALTER TABLE public.option_group_variants ADD CONSTRAINT option_group_variants_company_id_product_id_group_id_fkey FOREIGN KEY (company_id, product_id, group_id) REFERENCES option_groups(company_id, product_id, id);
ALTER TABLE public.option_group_variants ADD CONSTRAINT option_group_variants_company_id_product_id_variant_id_fkey FOREIGN KEY (company_id, product_id, variant_id) REFERENCES variants(company_id, product_id, id);
ALTER TABLE public.option_group_variants ADD CONSTRAINT option_group_variants_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.option_group_variants ADD CONSTRAINT option_group_variants_pkey PRIMARY KEY (group_id, variant_id);
ALTER TABLE public.option_group_variants ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.option_group_variants FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.option_group_variants AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.option_group_variants TO umami_app;
COMMENT ON TABLE public.option_group_variants IS 'A qué presentaciones aplica un grupo (el camarón de la michelada solo en las que llevan camarón). Si un grupo no tiene filas activas aquí, aplica a todas. RLS por empresa.';
COMMENT ON COLUMN public.option_group_variants.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN public.option_group_variants.product_id IS 'Producto del grupo y de la presentación: los dos tienen que ser del mismo producto.';
COMMENT ON COLUMN public.option_group_variants.group_id IS 'El grupo (option_groups.id).';
COMMENT ON COLUMN public.option_group_variants.variant_id IS 'Una presentación en la que se hace la pregunta (variants.id).';
COMMENT ON COLUMN public.option_group_variants.archived_at IS 'Cuándo dejó de aplicar el grupo a esta presentación; nula si aplica. Volver a aplicarlo la reactiva.';
COMMENT ON COLUMN public.option_group_variants.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.option_group_variants.updated_at IS 'Última vez que se aplicó o se dejó de aplicar (UTC).';
COMMENT ON COLUMN public.option_group_variants.created_by IS 'Quién la creó (users.id); nulo si la creó la semilla o el sistema.';

-- public.option_groups
CREATE TABLE public.option_groups (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    product_id uuid NOT NULL,
    name text NOT NULL,
    min integer NOT NULL,
    max integer NOT NULL,
    default_option_id uuid,
    allow_repeats boolean DEFAULT false NOT NULL,
    sort integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.option_groups OWNER TO umami_owner;
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_check CHECK ((max >= min));
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_company_id_product_id_fkey FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id);
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_company_id_product_id_id_key UNIQUE (company_id, product_id, id);
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_default_option_fkey FOREIGN KEY (company_id, id, default_option_id) REFERENCES options(company_id, group_id, id);
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_max_check CHECK ((max >= 1));
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_min_check CHECK ((min >= 0));
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_name_check CHECK ((name <> ''::text));
ALTER TABLE public.option_groups ADD CONSTRAINT option_groups_pkey PRIMARY KEY (id);
CREATE UNIQUE INDEX option_groups_product_id_name_key ON public.option_groups USING btree (product_id, name) WHERE (archived_at IS NULL);
ALTER TABLE public.option_groups ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.option_groups FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.option_groups AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.option_groups TO umami_app;
COMMENT ON TABLE public.option_groups IS 'Una pregunta al pedir un producto (marisco, sabor, picor), con cuántas respuestas se piden como mínimo y como máximo. Los grupos son del producto (ADR-0022). RLS por empresa.';
COMMENT ON COLUMN public.option_groups.id IS 'Identificador del grupo (UUIDv7).';
COMMENT ON COLUMN public.option_groups.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN public.option_groups.product_id IS 'Producto que hace la pregunta (products.id, de la misma empresa).';
COMMENT ON COLUMN public.option_groups.name IS 'La pregunta como la ve el cliente («Marisco», «Picor»); única en el producto.';
COMMENT ON COLUMN public.option_groups.min IS 'Cuántas respuestas hay que elegir como mínimo (0 = opcional).';
COMMENT ON COLUMN public.option_groups.max IS 'Cuántas respuestas se pueden elegir como máximo (al menos 1, y no menos que min).';
COMMENT ON COLUMN public.option_groups.default_option_id IS 'Respuesta que ya viene elegida si el cliente no elige ninguna («sin picante»); tiene que ser de este grupo. Nula si no hay.';
COMMENT ON COLUMN public.option_groups.allow_repeats IS 'Verdadero si la misma respuesta se puede elegir varias veces («3 tacos de pastor» en un combo).';
COMMENT ON COLUMN public.option_groups.sort IS 'Orden en el que se hacen las preguntas: de menor a mayor.';
COMMENT ON COLUMN public.option_groups.archived_at IS 'Cuándo se archivó el grupo; nulo si existe.';
COMMENT ON COLUMN public.option_groups.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.option_groups.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.option_groups.created_by IS 'Quién creó el grupo (users.id); nulo si lo creó la semilla o el sistema.';

-- public.options
CREATE TABLE public.options (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    group_id uuid NOT NULL,
    name text NOT NULL,
    price_delta_cents bigint DEFAULT 0 NOT NULL,
    sort integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.options OWNER TO umami_owner;
ALTER TABLE public.options ADD CONSTRAINT options_company_id_group_id_fkey FOREIGN KEY (company_id, group_id) REFERENCES option_groups(company_id, id);
ALTER TABLE public.options ADD CONSTRAINT options_company_id_group_id_id_key UNIQUE (company_id, group_id, id);
ALTER TABLE public.options ADD CONSTRAINT options_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.options ADD CONSTRAINT options_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.options ADD CONSTRAINT options_name_check CHECK ((name <> ''::text));
ALTER TABLE public.options ADD CONSTRAINT options_pkey PRIMARY KEY (id);
ALTER TABLE public.options ADD CONSTRAINT options_price_delta_cents_check CHECK ((price_delta_cents >= 0));
CREATE UNIQUE INDEX options_group_id_name_key ON public.options USING btree (group_id, name) WHERE (archived_at IS NULL);
ALTER TABLE public.options ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.options FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.options AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.options TO umami_app;
COMMENT ON TABLE public.options IS 'Una respuesta posible de un grupo (pescado, sabor rojo, picor 2), con su recargo si lo tiene. RLS por empresa.';
COMMENT ON COLUMN public.options.id IS 'Identificador de la respuesta (UUIDv7).';
COMMENT ON COLUMN public.options.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN public.options.group_id IS 'Grupo al que pertenece (option_groups.id, de la misma empresa).';
COMMENT ON COLUMN public.options.name IS 'La respuesta como la ve el cliente; única en el grupo.';
COMMENT ON COLUMN public.options.price_delta_cents IS 'Recargo en centavos que suma al precio de la regla (guacamole +$15.00); 0 si no cambia el precio. Con IVA incluido.';
COMMENT ON COLUMN public.options.sort IS 'Orden en el que se muestran: de menor a mayor.';
COMMENT ON COLUMN public.options.archived_at IS 'Cuándo se archivó la respuesta; nula si existe.';
COMMENT ON COLUMN public.options.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.options.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.options.created_by IS 'Quién creó la respuesta (users.id); nulo si la creó la semilla o el sistema.';

-- public.order_item_options
CREATE TABLE public.order_item_options (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    order_item_id uuid NOT NULL,
    group_id uuid NOT NULL,
    option_id uuid NOT NULL,
    seq integer NOT NULL,
    group_name text NOT NULL,
    option_name text NOT NULL,
    quantity integer NOT NULL,
    price_delta_cents bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE public.order_item_options OWNER TO umami_owner;
ALTER TABLE public.order_item_options ADD CONSTRAINT order_item_options_company_id_branch_id_order_item_id_fkey FOREIGN KEY (company_id, branch_id, order_item_id) REFERENCES order_items(company_id, branch_id, id);
ALTER TABLE public.order_item_options ADD CONSTRAINT order_item_options_company_id_group_id_option_id_fkey FOREIGN KEY (company_id, group_id, option_id) REFERENCES options(company_id, group_id, id);
ALTER TABLE public.order_item_options ADD CONSTRAINT order_item_options_group_name_check CHECK ((group_name <> ''::text));
ALTER TABLE public.order_item_options ADD CONSTRAINT order_item_options_option_name_check CHECK ((option_name <> ''::text));
ALTER TABLE public.order_item_options ADD CONSTRAINT order_item_options_pkey PRIMARY KEY (order_item_id, group_id, option_id);
ALTER TABLE public.order_item_options ADD CONSTRAINT order_item_options_price_delta_cents_check CHECK ((price_delta_cents >= 0));
ALTER TABLE public.order_item_options ADD CONSTRAINT order_item_options_quantity_check CHECK ((quantity > 0));
ALTER TABLE public.order_item_options ADD CONSTRAINT order_item_options_seq_check CHECK ((seq > 0));
ALTER TABLE public.order_item_options ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.order_item_options FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.order_item_options AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.order_item_options TO umami_app;
COMMENT ON TABLE public.order_item_options IS 'Las opciones de un artículo: las que eligió el cliente y las que se ponen solas (la opción por omisión de un grupo). RLS por empresa.';
COMMENT ON COLUMN public.order_item_options.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.order_item_options.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.order_item_options.order_item_id IS 'El artículo (order_items.id, de la misma sucursal).';
COMMENT ON COLUMN public.order_item_options.group_id IS 'La pregunta (option_groups.id), como referencia.';
COMMENT ON COLUMN public.order_item_options.option_id IS 'La respuesta (options.id), como referencia.';
COMMENT ON COLUMN public.order_item_options.seq IS 'Orden en que se muestran: el de las preguntas y las respuestas del menú.';
COMMENT ON COLUMN public.order_item_options.group_name IS 'Nombre de la pregunta al pedir («Marisco»).';
COMMENT ON COLUMN public.order_item_options.option_name IS 'Nombre de la respuesta al pedir («Camarón»).';
COMMENT ON COLUMN public.order_item_options.quantity IS 'Cuántas veces se eligió: más de una solo si el grupo permite repetir («2 de pastor» en un combo).';
COMMENT ON COLUMN public.order_item_options.price_delta_cents IS 'Recargo de una vez, en centavos, al pedir; ya está sumado en order_items.unit_price_cents.';
COMMENT ON COLUMN public.order_item_options.created_at IS 'Cuándo se creó la fila (UTC).';

-- public.order_item_taxes
CREATE TABLE public.order_item_taxes (
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    order_item_id uuid NOT NULL,
    tax_code character(3) NOT NULL,
    factor_type text NOT NULL,
    rate_micros bigint,
    seq integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE public.order_item_taxes OWNER TO umami_owner;
ALTER TABLE public.order_item_taxes ADD CONSTRAINT order_item_taxes_check CHECK (((factor_type = 'Exento'::text) = (rate_micros IS NULL)));
ALTER TABLE public.order_item_taxes ADD CONSTRAINT order_item_taxes_company_id_branch_id_order_item_id_fkey FOREIGN KEY (company_id, branch_id, order_item_id) REFERENCES order_items(company_id, branch_id, id);
ALTER TABLE public.order_item_taxes ADD CONSTRAINT order_item_taxes_factor_type_fkey FOREIGN KEY (factor_type) REFERENCES tax_factor_types(code);
ALTER TABLE public.order_item_taxes ADD CONSTRAINT order_item_taxes_pkey PRIMARY KEY (order_item_id, tax_code);
ALTER TABLE public.order_item_taxes ADD CONSTRAINT order_item_taxes_rate_micros_check CHECK ((rate_micros >= 0));
ALTER TABLE public.order_item_taxes ADD CONSTRAINT order_item_taxes_seq_check CHECK ((seq > 0));
ALTER TABLE public.order_item_taxes ADD CONSTRAINT order_item_taxes_tax_code_fkey FOREIGN KEY (tax_code) REFERENCES taxes(code);
ALTER TABLE public.order_item_taxes ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.order_item_taxes FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.order_item_taxes AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT ON public.order_item_taxes TO umami_app;
COMMENT ON TABLE public.order_item_taxes IS 'Los impuestos que traslada un artículo, copiados del perfil del producto al pedir: si la tasa cambia después, esta venta se desglosa y se factura con la suya (3.1). RLS por empresa.';
COMMENT ON COLUMN public.order_item_taxes.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.order_item_taxes.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.order_item_taxes.order_item_id IS 'El artículo (order_items.id, de la misma sucursal).';
COMMENT ON COLUMN public.order_item_taxes.tax_code IS 'El impuesto; clave del catálogo c_Impuesto del SAT (taxes.code).';
COMMENT ON COLUMN public.order_item_taxes.factor_type IS 'Tasa, Cuota o Exento; clave del catálogo c_TipoFactor del SAT (tax_factor_types.code).';
COMMENT ON COLUMN public.order_item_taxes.rate_micros IS 'Tasa o cuota en millonésimas (160000 = 16 %); nula si es Exento.';
COMMENT ON COLUMN public.order_item_taxes.seq IS 'Orden de cálculo del impuesto: 1, 2…';
COMMENT ON COLUMN public.order_item_taxes.created_at IS 'Cuándo se creó la fila (UTC).';

-- public.order_items
CREATE TABLE public.order_items (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    order_id uuid NOT NULL,
    seq integer NOT NULL,
    product_id uuid NOT NULL,
    variant_id uuid NOT NULL,
    product_name text NOT NULL,
    variant_name text NOT NULL,
    quantity integer NOT NULL,
    unit_price_cents bigint NOT NULL,
    line_total_cents bigint NOT NULL,
    price_rule_id uuid NOT NULL,
    tax_object_code character(2) NOT NULL,
    tax_included boolean NOT NULL,
    notes text,
    status text NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    sent_at timestamp with time zone,
    started_at timestamp with time zone,
    ready_at timestamp with time zone,
    delivered_at timestamp with time zone
);
ALTER TABLE public.order_items OWNER TO umami_owner;
ALTER TABLE public.order_items ADD CONSTRAINT order_items_check CHECK ((line_total_cents = (unit_price_cents * quantity)));
ALTER TABLE public.order_items ADD CONSTRAINT order_items_company_id_branch_id_id_key UNIQUE (company_id, branch_id, id);
ALTER TABLE public.order_items ADD CONSTRAINT order_items_company_id_branch_id_order_id_fkey FOREIGN KEY (company_id, branch_id, order_id) REFERENCES orders(company_id, branch_id, id);
ALTER TABLE public.order_items ADD CONSTRAINT order_items_company_id_product_id_fkey FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id);
ALTER TABLE public.order_items ADD CONSTRAINT order_items_company_id_product_id_price_rule_id_fkey FOREIGN KEY (company_id, product_id, price_rule_id) REFERENCES price_rules(company_id, product_id, id);
ALTER TABLE public.order_items ADD CONSTRAINT order_items_company_id_product_id_variant_id_fkey FOREIGN KEY (company_id, product_id, variant_id) REFERENCES variants(company_id, product_id, id);
ALTER TABLE public.order_items ADD CONSTRAINT order_items_notes_check CHECK (((notes <> ''::text) AND (char_length(notes) <= 200)));
ALTER TABLE public.order_items ADD CONSTRAINT order_items_pkey PRIMARY KEY (id);
ALTER TABLE public.order_items ADD CONSTRAINT order_items_product_name_check CHECK ((product_name <> ''::text));
ALTER TABLE public.order_items ADD CONSTRAINT order_items_quantity_check CHECK (((quantity >= 1) AND (quantity <= 999)));
ALTER TABLE public.order_items ADD CONSTRAINT order_items_seq_check CHECK ((seq > 0));
ALTER TABLE public.order_items ADD CONSTRAINT order_items_seq_key UNIQUE (order_id, seq);
ALTER TABLE public.order_items ADD CONSTRAINT order_items_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'pending'::text, 'preparing'::text, 'ready'::text, 'delivered'::text, 'cancelled'::text])));
ALTER TABLE public.order_items ADD CONSTRAINT order_items_tax_object_code_fkey FOREIGN KEY (tax_object_code) REFERENCES tax_objects(code);
ALTER TABLE public.order_items ADD CONSTRAINT order_items_unit_price_cents_check CHECK ((unit_price_cents >= 0));
ALTER TABLE public.order_items ADD CONSTRAINT order_items_variant_name_check CHECK ((variant_name <> ''::text));
ALTER TABLE public.order_items ADD CONSTRAINT order_items_version_check CHECK ((version > 0));
ALTER TABLE public.order_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.order_items FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.order_items AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.order_items TO umami_app;
COMMENT ON TABLE public.order_items IS 'Un artículo de la orden, con id propio: dos aguachiles con distinto picor son dos filas. Los nombres y el precio son los del momento en que se pidió. RLS por empresa.';
COMMENT ON COLUMN public.order_items.id IS 'Identificador del artículo (UUIDv7).';
COMMENT ON COLUMN public.order_items.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.order_items.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.order_items.order_id IS 'La orden (orders.id, de la misma sucursal).';
COMMENT ON COLUMN public.order_items.seq IS 'Número de renglón en la orden: 1, 2, 3…';
COMMENT ON COLUMN public.order_items.product_id IS 'El producto del menú (products.id), como referencia.';
COMMENT ON COLUMN public.order_items.variant_id IS 'La presentación (variants.id), como referencia.';
COMMENT ON COLUMN public.order_items.product_name IS 'Nombre del producto al pedir.';
COMMENT ON COLUMN public.order_items.variant_name IS 'Nombre de la presentación al pedir.';
COMMENT ON COLUMN public.order_items.quantity IS 'Cuántos, de 1 a 999.';
COMMENT ON COLUMN public.order_items.unit_price_cents IS 'Precio de uno en centavos con IVA, ya con los recargos de sus opciones; congelado al pedir.';
COMMENT ON COLUMN public.order_items.line_total_cents IS 'Precio por cantidad, en centavos.';
COMMENT ON COLUMN public.order_items.price_rule_id IS 'La regla con la que se calculó (price_rules.id), para poder revisar el precio.';
COMMENT ON COLUMN public.order_items.tax_object_code IS 'Si el concepto es objeto de impuesto, al pedir; clave del catálogo c_ObjetoImp del SAT (tax_objects.code).';
COMMENT ON COLUMN public.order_items.tax_included IS 'Verdadero si el precio ya incluye los impuestos, según el perfil del producto al pedir.';
COMMENT ON COLUMN public.order_items.notes IS 'Nota del cliente para la cocina («sin cebolla»), hasta 200 caracteres; nula si no hay.';
COMMENT ON COLUMN public.order_items.status IS 'Estado (estados.md §Artículo): draft (sin enviar a cocina), pending, preparing, ready, delivered o cancelled.';
COMMENT ON COLUMN public.order_items.version IS 'Control de concurrencia: sube con cada cambio del artículo.';
COMMENT ON COLUMN public.order_items.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.order_items.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.order_items.sent_at IS 'Cuándo pasó a la cocina (UTC); nulo mientras no se ha enviado (draft).';
COMMENT ON COLUMN public.order_items.started_at IS 'Cuándo se empezó a preparar (UTC).';
COMMENT ON COLUMN public.order_items.ready_at IS 'Cuándo se marcó listo (UTC). Vuelve a ser nulo si se regresa a preparación.';
COMMENT ON COLUMN public.order_items.delivered_at IS 'Cuándo se entregó (UTC).';

-- public.orders
CREATE TABLE public.orders (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    folio text NOT NULL,
    business_date date NOT NULL,
    delivery_date date NOT NULL,
    channel text NOT NULL,
    service_mode text NOT NULL,
    status text NOT NULL,
    scheduled_for timestamp with time zone,
    payment_method text,
    payment_timing text,
    customer_name text,
    customer_phone text,
    customer_phone_key character(10),
    notes text,
    currency character(3) NOT NULL,
    items_total_cents bigint NOT NULL,
    delivery_fee_cents bigint,
    total_cents bigint NOT NULL,
    menu_version integer NOT NULL,
    idempotency_key text,
    request_hash text,
    version integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    tracking_token_hash character(64),
    promised_from timestamp with time zone,
    promised_to timestamp with time zone,
    taken_by uuid,
    confirmed_at timestamp with time zone,
    released_at timestamp with time zone,
    closed_at timestamp with time zone,
    ended_at timestamp with time zone,
    ended_by uuid,
    reason text
);
ALTER TABLE public.orders OWNER TO umami_owner;
ALTER TABLE public.orders ADD CONSTRAINT orders_channel_check CHECK ((channel = ANY (ARRAY['floor'::text, 'counter'::text, 'web'::text, 'whatsapp'::text, 'phone'::text, 'rappi'::text, 'uber_eats'::text, 'didi_food'::text])));
ALTER TABLE public.orders ADD CONSTRAINT orders_check CHECK ((total_cents = (items_total_cents + COALESCE(delivery_fee_cents, (0)::bigint))));
ALTER TABLE public.orders ADD CONSTRAINT orders_check1 CHECK (((service_mode = 'delivery'::text) OR (NOT (delivery_fee_cents IS DISTINCT FROM 0))));
ALTER TABLE public.orders ADD CONSTRAINT orders_check2 CHECK (((channel <> 'web'::text) OR (num_nulls(customer_name, customer_phone, customer_phone_key, payment_method, payment_timing, idempotency_key, request_hash) = 0)));
ALTER TABLE public.orders ADD CONSTRAINT orders_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.orders ADD CONSTRAINT orders_company_id_branch_id_id_key UNIQUE (company_id, branch_id, id);
ALTER TABLE public.orders ADD CONSTRAINT orders_currency_fkey FOREIGN KEY (currency) REFERENCES currencies(code);
ALTER TABLE public.orders ADD CONSTRAINT orders_customer_name_check CHECK ((customer_name <> ''::text));
ALTER TABLE public.orders ADD CONSTRAINT orders_customer_phone_check CHECK ((customer_phone <> ''::text));
ALTER TABLE public.orders ADD CONSTRAINT orders_customer_phone_key_check CHECK ((customer_phone_key ~ '^[0-9]{10}$'::text));
ALTER TABLE public.orders ADD CONSTRAINT orders_delivery_fee_cents_check CHECK ((delivery_fee_cents >= 0));
ALTER TABLE public.orders ADD CONSTRAINT orders_ended_by_fkey FOREIGN KEY (ended_by) REFERENCES users(id);
ALTER TABLE public.orders ADD CONSTRAINT orders_ended_check CHECK ((num_nonnulls(ended_at, ended_by, reason) =
CASE
    WHEN (status = ANY (ARRAY['rejected'::text, 'cancelled'::text])) THEN 3
    ELSE 0
END));
ALTER TABLE public.orders ADD CONSTRAINT orders_folio_check CHECK ((folio <> ''::text));
ALTER TABLE public.orders ADD CONSTRAINT orders_folio_key UNIQUE (branch_id, folio);
ALTER TABLE public.orders ADD CONSTRAINT orders_idempotency_key UNIQUE (branch_id, idempotency_key);
ALTER TABLE public.orders ADD CONSTRAINT orders_items_total_cents_check CHECK ((items_total_cents >= 0));
ALTER TABLE public.orders ADD CONSTRAINT orders_menu_version_check CHECK ((menu_version >= 0));
ALTER TABLE public.orders ADD CONSTRAINT orders_notes_check CHECK (((notes <> ''::text) AND (char_length(notes) <= 200)));
ALTER TABLE public.orders ADD CONSTRAINT orders_payment_method_check CHECK ((payment_method = ANY (ARRAY['cash'::text, 'transfer'::text])));
ALTER TABLE public.orders ADD CONSTRAINT orders_payment_timing_check CHECK ((payment_timing = ANY (ARRAY['prepay'::text, 'on_receipt'::text])));
ALTER TABLE public.orders ADD CONSTRAINT orders_pkey PRIMARY KEY (id);
ALTER TABLE public.orders ADD CONSTRAINT orders_promised_check CHECK ((((promised_from IS NULL) = (promised_to IS NULL)) AND (promised_from <= promised_to)));
ALTER TABLE public.orders ADD CONSTRAINT orders_reason_check CHECK (((reason <> ''::text) AND (char_length(reason) <= 200)));
ALTER TABLE public.orders ADD CONSTRAINT orders_service_mode_check CHECK ((service_mode = ANY (ARRAY['dine_in'::text, 'pickup'::text, 'delivery'::text])));
ALTER TABLE public.orders ADD CONSTRAINT orders_status_check CHECK ((status = ANY (ARRAY['received'::text, 'open'::text, 'closed'::text, 'rejected'::text, 'cancelled'::text])));
ALTER TABLE public.orders ADD CONSTRAINT orders_taken_by_fkey FOREIGN KEY (taken_by) REFERENCES users(id);
ALTER TABLE public.orders ADD CONSTRAINT orders_tracking_token_hash_check CHECK ((tracking_token_hash ~ '^[0-9a-f]{64}$'::text));
ALTER TABLE public.orders ADD CONSTRAINT orders_tracking_token_key UNIQUE (tracking_token_hash);
ALTER TABLE public.orders ADD CONSTRAINT orders_version_check CHECK ((version > 0));
CREATE INDEX orders_delivery_date_idx ON public.orders USING btree (branch_id, delivery_date, id);
CREATE INDEX orders_live_idx ON public.orders USING btree (branch_id, id) WHERE (status = ANY (ARRAY['received'::text, 'open'::text]));
ALTER TABLE public.orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.orders FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.orders AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
CREATE POLICY definer_functions_read ON public.orders AS PERMISSIVE FOR SELECT TO umami_owner USING (true);
GRANT INSERT, SELECT, UPDATE ON public.orders TO umami_app;
COMMENT ON TABLE public.orders IS 'La orden: un servicio completo (una mesa, una venta de mostrador o un pedido). Desde la 1.4.3, los pedidos de la web. Trae datos personales del cliente (nombre y teléfono). RLS por empresa.';
COMMENT ON COLUMN public.orders.id IS 'Identificador de la orden (UUIDv7).';
COMMENT ON COLUMN public.orders.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.orders.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.orders.folio IS 'Folio legible, único en la sucursal: prefijo, día en que se recibió y número del día (MACH-20261223-001).';
COMMENT ON COLUMN public.orders.business_date IS 'Día de operación en que se recibió.';
COMMENT ON COLUMN public.orders.delivery_date IS 'Día de operación en que se entrega: hoy si es lo antes posible, o el de la hora elegida. Con el menú y lo agotado de ese día se revisó la orden.';
COMMENT ON COLUMN public.orders.channel IS 'De dónde vino: floor (sala), counter (mostrador), web, whatsapp, phone (teléfono), rappi, uber_eats o didi_food.';
COMMENT ON COLUMN public.orders.service_mode IS 'Modalidad: dine_in (comer aquí), pickup (para recoger) o delivery (a domicilio).';
COMMENT ON COLUMN public.orders.status IS 'Estado (estados.md §Orden): received (recibida), open (abierta), closed (cerrada), rejected (rechazada) o cancelled (cancelada).';
COMMENT ON COLUMN public.orders.scheduled_for IS 'Hora elegida por el cliente (UTC); nula si es lo antes posible.';
COMMENT ON COLUMN public.orders.payment_method IS 'Cómo paga: cash (efectivo) o transfer (transferencia). Es lo que eligió el cliente; cambia a cash si su transferencia no llegó y paga al recibir (CU-031). Lo que ya pagó está en payments.';
COMMENT ON COLUMN public.orders.payment_timing IS 'Cuándo paga: prepay (por adelantado: la orden espera la transferencia) u on_receipt (al recibir).';
COMMENT ON COLUMN public.orders.customer_name IS 'Nombre de quien pide, como lo escribió. Dato personal.';
COMMENT ON COLUMN public.orders.customer_phone IS 'Teléfono de quien pide, como lo escribió. Dato personal.';
COMMENT ON COLUMN public.orders.customer_phone_key IS 'Los últimos 10 dígitos del teléfono: con ellos se reconoce al cliente (1.5.4). Dato personal.';
COMMENT ON COLUMN public.orders.notes IS 'Nota del cliente para todo el pedido, hasta 200 caracteres; nula si no hay.';
COMMENT ON COLUMN public.orders.currency IS 'Moneda de la sucursal al crear la orden; clave del catálogo c_Moneda del SAT (currencies.code).';
COMMENT ON COLUMN public.orders.items_total_cents IS 'Consumo en centavos con IVA: la suma de los artículos.';
COMMENT ON COLUMN public.orders.delivery_fee_cents IS 'Envío en centavos; 0 si no es a domicilio y nulo mientras esté por confirmar.';
COMMENT ON COLUMN public.orders.total_cents IS 'Total en centavos: consumo más envío, si ya se conoce.';
COMMENT ON COLUMN public.orders.menu_version IS 'Versión del menú con la que se calcularon los precios (menu_snapshots.version); 0 si la empresa no guarda versiones.';
COMMENT ON COLUMN public.orders.idempotency_key IS 'Llave que mandó el cliente (Idempotency-Key), única en la sucursal y sin caducidad: repetir el envío devuelve esta misma orden (CU-034).';
COMMENT ON COLUMN public.orders.request_hash IS 'Huella SHA-256 de la petición que la creó: la misma llave con otro contenido es un error.';
COMMENT ON COLUMN public.orders.version IS 'Control de concurrencia: sube con cada cambio de la orden.';
COMMENT ON COLUMN public.orders.created_at IS 'Cuándo se recibió (UTC).';
COMMENT ON COLUMN public.orders.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.orders.tracking_token_hash IS 'Huella SHA-256 (hexadecimal) del enlace de seguimiento del cliente (umr_…), única en todo Umami. El enlace no se guarda. Nula si la orden no vino de la web o si es anterior a la sesión 1.4.6. ADR-0033.';
COMMENT ON COLUMN public.orders.promised_from IS 'Hora estimada, desde (UTC): «entre 14:00 y 14:10». Se pone al confirmar y se puede cambiar (CU-030); nula antes.';
COMMENT ON COLUMN public.orders.promised_to IS 'Hora estimada, hasta (UTC). Va siempre con promised_from.';
COMMENT ON COLUMN public.orders.taken_by IS 'Quién atendió: la persona que confirmó el pedido (users.id, CU-004); nulo hasta entonces.';
COMMENT ON COLUMN public.orders.confirmed_at IS 'Cuándo se confirmó (UTC): pasó de received a open.';
COMMENT ON COLUMN public.orders.released_at IS 'Cuándo dejó de esperar su transferencia por adelantado y pasó a la cocina (UTC); nulo si nunca esperó o sigue esperando.';
COMMENT ON COLUMN public.orders.closed_at IS 'Cuándo quedó entregado y pagado (UTC).';
COMMENT ON COLUMN public.orders.ended_at IS 'Cuándo se rechazó o se canceló (UTC); nulo en los demás estados.';
COMMENT ON COLUMN public.orders.ended_by IS 'Quién lo rechazó o lo canceló (users.id). Quién lo autorizó está en audit_log.';
COMMENT ON COLUMN public.orders.reason IS 'Por qué se rechazó o se canceló (hasta 200 caracteres). El cliente lo ve en su seguimiento.';

-- public.payments
CREATE TABLE public.payments (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    order_id uuid NOT NULL,
    kind text NOT NULL,
    method text NOT NULL,
    status text NOT NULL,
    currency character(3) NOT NULL,
    amount_cents bigint NOT NULL,
    delivery_fee_cents bigint DEFAULT 0 NOT NULL,
    received_from text NOT NULL,
    confirmed_by uuid,
    confirmed_at timestamp with time zone,
    last_checked_by uuid,
    last_checked_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);
ALTER TABLE public.payments OWNER TO umami_owner;
ALTER TABLE public.payments ADD CONSTRAINT payments_amount_cents_check CHECK ((amount_cents >= 0));
ALTER TABLE public.payments ADD CONSTRAINT payments_check CHECK (((amount_cents + delivery_fee_cents) > 0));
ALTER TABLE public.payments ADD CONSTRAINT payments_check1 CHECK ((num_nonnulls(confirmed_by, confirmed_at) =
CASE
    WHEN (status = 'confirmed'::text) THEN 2
    ELSE 0
END));
ALTER TABLE public.payments ADD CONSTRAINT payments_check2 CHECK (((last_checked_by IS NULL) = (last_checked_at IS NULL)));
ALTER TABLE public.payments ADD CONSTRAINT payments_company_id_branch_id_id_key UNIQUE (company_id, branch_id, id);
ALTER TABLE public.payments ADD CONSTRAINT payments_company_id_branch_id_order_id_fkey FOREIGN KEY (company_id, branch_id, order_id) REFERENCES orders(company_id, branch_id, id);
ALTER TABLE public.payments ADD CONSTRAINT payments_confirmed_by_fkey FOREIGN KEY (confirmed_by) REFERENCES users(id);
ALTER TABLE public.payments ADD CONSTRAINT payments_currency_fkey FOREIGN KEY (currency) REFERENCES currencies(code);
ALTER TABLE public.payments ADD CONSTRAINT payments_delivery_fee_cents_check CHECK ((delivery_fee_cents >= 0));
ALTER TABLE public.payments ADD CONSTRAINT payments_kind_check CHECK ((kind = ANY (ARRAY['sale'::text, 'refund'::text])));
ALTER TABLE public.payments ADD CONSTRAINT payments_last_checked_by_fkey FOREIGN KEY (last_checked_by) REFERENCES users(id);
ALTER TABLE public.payments ADD CONSTRAINT payments_method_check CHECK ((method = ANY (ARRAY['cash'::text, 'transfer'::text])));
ALTER TABLE public.payments ADD CONSTRAINT payments_pkey PRIMARY KEY (id);
ALTER TABLE public.payments ADD CONSTRAINT payments_received_from_check CHECK ((received_from = ANY (ARRAY['customer'::text, 'courier'::text])));
ALTER TABLE public.payments ADD CONSTRAINT payments_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'confirmed'::text, 'cancelled'::text])));
CREATE INDEX payments_order_id_idx ON public.payments USING btree (order_id);
ALTER TABLE public.payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.payments FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.payments AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.payments TO umami_app;
COMMENT ON TABLE public.payments IS 'El dinero de un pedido: cobros y devoluciones (estados.md §Pago). Cómo dijo el cliente que paga está en orders.payment_method; aquí, lo que de verdad pasó. Su turno (2.1) y su cuenta (2.4) llegan después. RLS por empresa.';
COMMENT ON COLUMN public.payments.id IS 'Identificador (UUIDv7).';
COMMENT ON COLUMN public.payments.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.payments.branch_id IS 'Sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.payments.order_id IS 'El pedido (orders.id, de la misma sucursal).';
COMMENT ON COLUMN public.payments.kind IS 'sale (cobro) o refund (devolución). El importe siempre es positivo: esto dice si entra o sale.';
COMMENT ON COLUMN public.payments.method IS 'cash (efectivo, 01 del catálogo c_FormaPago del SAT) o transfer (transferencia, 03).';
COMMENT ON COLUMN public.payments.status IS 'pending (por confirmar; en una devolución, por devolver), confirmed o cancelled.';
COMMENT ON COLUMN public.payments.currency IS 'Moneda, copiada de la orden (currencies.code, catálogo c_Moneda del SAT).';
COMMENT ON COLUMN public.payments.amount_cents IS 'La parte del consumo, en centavos y con IVA.';
COMMENT ON COLUMN public.payments.delivery_fee_cents IS 'La parte del envío, en centavos: dinero que se le paga al repartidor (CU-018). En efectivo es 0, porque lo cobra él.';
COMMENT ON COLUMN public.payments.received_from IS 'Quién entregó el dinero: customer (el cliente) o courier (el repartidor, que paga el pedido al recogerlo). En una devolución, a quién se le regresa.';
COMMENT ON COLUMN public.payments.confirmed_by IS 'Quién recibió el efectivo, vio la transferencia en el banco o devolvió el dinero (users.id).';
COMMENT ON COLUMN public.payments.confirmed_at IS 'Cuándo se confirmó (UTC).';
COMMENT ON COLUMN public.payments.last_checked_by IS 'Quién revisó el banco por última vez sin encontrar la transferencia (users.id, CU-031).';
COMMENT ON COLUMN public.payments.last_checked_at IS 'Cuándo fue esa revisión (UTC).';
COMMENT ON COLUMN public.payments.created_at IS 'Cuándo se registró (UTC).';
COMMENT ON COLUMN public.payments.updated_at IS 'Cuándo cambió por última vez (UTC).';

-- public.price_rule_conditions
CREATE TABLE public.price_rule_conditions (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    product_id uuid NOT NULL,
    rule_id uuid NOT NULL,
    group_id uuid NOT NULL,
    kind text NOT NULL,
    option_id uuid,
    n integer,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.price_rule_conditions OWNER TO umami_owner;
ALTER TABLE public.price_rule_conditions ADD CONSTRAINT price_rule_conditions_check CHECK ((((kind = 'includes'::text) AND (option_id IS NOT NULL) AND (n IS NULL)) OR ((kind = ANY (ARRAY['count'::text, 'count_at_least'::text])) AND (option_id IS NULL) AND (n IS NOT NULL))));
ALTER TABLE public.price_rule_conditions ADD CONSTRAINT price_rule_conditions_company_id_group_id_option_id_fkey FOREIGN KEY (company_id, group_id, option_id) REFERENCES options(company_id, group_id, id);
ALTER TABLE public.price_rule_conditions ADD CONSTRAINT price_rule_conditions_company_id_product_id_group_id_fkey FOREIGN KEY (company_id, product_id, group_id) REFERENCES option_groups(company_id, product_id, id);
ALTER TABLE public.price_rule_conditions ADD CONSTRAINT price_rule_conditions_company_id_product_id_rule_id_fkey FOREIGN KEY (company_id, product_id, rule_id) REFERENCES price_rules(company_id, product_id, id);
ALTER TABLE public.price_rule_conditions ADD CONSTRAINT price_rule_conditions_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.price_rule_conditions ADD CONSTRAINT price_rule_conditions_kind_check CHECK ((kind = ANY (ARRAY['includes'::text, 'count'::text, 'count_at_least'::text])));
ALTER TABLE public.price_rule_conditions ADD CONSTRAINT price_rule_conditions_n_check CHECK ((n >= 0));
ALTER TABLE public.price_rule_conditions ADD CONSTRAINT price_rule_conditions_pkey PRIMARY KEY (id);
ALTER TABLE public.price_rule_conditions ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.price_rule_conditions FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.price_rule_conditions AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT ON public.price_rule_conditions TO umami_app;
COMMENT ON TABLE public.price_rule_conditions IS 'Una condición de una regla de precio. La regla coincide si se cumplen todas las suyas; una regla sin condiciones coincide siempre (para su presentación). No se modifican ni se borran: son parte de la regla. RLS por empresa.';
COMMENT ON COLUMN public.price_rule_conditions.id IS 'Identificador de la condición (UUIDv7).';
COMMENT ON COLUMN public.price_rule_conditions.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN public.price_rule_conditions.product_id IS 'Producto de la regla y del grupo: los dos tienen que ser del mismo producto.';
COMMENT ON COLUMN public.price_rule_conditions.rule_id IS 'La regla a la que pertenece (price_rules.id).';
COMMENT ON COLUMN public.price_rule_conditions.group_id IS 'El grupo que mira la condición (option_groups.id, del mismo producto).';
COMMENT ON COLUMN public.price_rule_conditions.kind IS 'includes = se eligió option_id; count = se eligieron exactamente n del grupo; count_at_least = se eligieron n o más.';
COMMENT ON COLUMN public.price_rule_conditions.option_id IS 'La opción que debe estar elegida (options.id, del mismo grupo); solo con kind = includes.';
COMMENT ON COLUMN public.price_rule_conditions.n IS 'Cuántas opciones del grupo; solo con kind = count o count_at_least.';
COMMENT ON COLUMN public.price_rule_conditions.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.price_rule_conditions.created_by IS 'Quién la creó (users.id); nulo si la creó la semilla o el sistema.';

-- public.price_rules
CREATE TABLE public.price_rules (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    product_id uuid NOT NULL,
    variant_id uuid,
    price_cents bigint NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.price_rules OWNER TO umami_owner;
ALTER TABLE public.price_rules ADD CONSTRAINT price_rules_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.price_rules ADD CONSTRAINT price_rules_company_id_product_id_fkey FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id);
ALTER TABLE public.price_rules ADD CONSTRAINT price_rules_company_id_product_id_id_key UNIQUE (company_id, product_id, id);
ALTER TABLE public.price_rules ADD CONSTRAINT price_rules_company_id_product_id_variant_id_fkey FOREIGN KEY (company_id, product_id, variant_id) REFERENCES variants(company_id, product_id, id);
ALTER TABLE public.price_rules ADD CONSTRAINT price_rules_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.price_rules ADD CONSTRAINT price_rules_pkey PRIMARY KEY (id);
ALTER TABLE public.price_rules ADD CONSTRAINT price_rules_price_cents_check CHECK ((price_cents > 0));
ALTER TABLE public.price_rules ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.price_rules FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.price_rules AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.price_rules TO umami_app;
COMMENT ON TABLE public.price_rules IS 'Cuánto cuesta una combinación de un producto: si se cumplen todas sus condiciones (price_rule_conditions), cuesta price_cents. Con cada combinación completa coincide exactamente una regla activa (ADR-0022). Sus condiciones no se editan: para cambiarlas se desactiva la regla y se crea otra, así un artículo ya pedido conserva la regla con la que se calculó. RLS por empresa.';
COMMENT ON COLUMN public.price_rules.id IS 'Identificador de la regla (UUIDv7). Los artículos de un pedido guardan con qué regla se calcularon.';
COMMENT ON COLUMN public.price_rules.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN public.price_rules.product_id IS 'Producto al que pone precio (products.id).';
COMMENT ON COLUMN public.price_rules.variant_id IS 'Presentación a la que aplica (variants.id, del mismo producto); nula = cualquier presentación.';
COMMENT ON COLUMN public.price_rules.price_cents IS 'Precio en centavos con IVA incluido (ADR-0012), antes de recargos de opciones. Mayor que cero.';
COMMENT ON COLUMN public.price_rules.active IS 'Falso si la regla ya no se usa (se reemplazó o se quitó); una regla inactiva no se considera al calcular. El precio sí se puede cambiar en la misma regla.';
COMMENT ON COLUMN public.price_rules.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.price_rules.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.price_rules.created_by IS 'Quién creó la regla (users.id); nulo si la creó la semilla o el sistema.';

-- public.products
CREATE TABLE public.products (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    category_id uuid NOT NULL,
    name text NOT NULL,
    description text,
    station_kind text NOT NULL,
    tax_profile_id uuid NOT NULL,
    sort integer DEFAULT 0 NOT NULL,
    image_url text,
    active boolean DEFAULT true NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.products OWNER TO umami_owner;
ALTER TABLE public.products ADD CONSTRAINT products_company_id_category_id_fkey FOREIGN KEY (company_id, category_id) REFERENCES categories(company_id, id);
ALTER TABLE public.products ADD CONSTRAINT products_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.products ADD CONSTRAINT products_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.products ADD CONSTRAINT products_company_id_tax_profile_id_fkey FOREIGN KEY (company_id, tax_profile_id) REFERENCES tax_profiles(company_id, id);
ALTER TABLE public.products ADD CONSTRAINT products_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.products ADD CONSTRAINT products_description_check CHECK ((description <> ''::text));
ALTER TABLE public.products ADD CONSTRAINT products_image_url_check CHECK ((image_url <> ''::text));
ALTER TABLE public.products ADD CONSTRAINT products_name_check CHECK ((name <> ''::text));
ALTER TABLE public.products ADD CONSTRAINT products_pkey PRIMARY KEY (id);
ALTER TABLE public.products ADD CONSTRAINT products_station_kind_check CHECK ((station_kind = ANY (ARRAY['cold'::text, 'hot'::text, 'bar'::text])));
CREATE UNIQUE INDEX products_company_id_name_key ON public.products USING btree (company_id, name) WHERE (archived_at IS NULL);
ALTER TABLE public.products ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.products FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.products AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.products TO umami_app;
COMMENT ON TABLE public.products IS 'Lo que vende una empresa (ceviche, michelada, Coca Cola). El menú es de la empresa; cada sucursal solo lo ajusta (branch_products). RLS por empresa.';
COMMENT ON COLUMN public.products.id IS 'Identificador del producto (UUIDv7).';
COMMENT ON COLUMN public.products.company_id IS 'Empresa dueña del producto (companies.id).';
COMMENT ON COLUMN public.products.category_id IS 'Sección del menú en la que aparece (categories.id, de la misma empresa).';
COMMENT ON COLUMN public.products.name IS 'Nombre del producto como lo ve el cliente; único en la empresa.';
COMMENT ON COLUMN public.products.description IS 'Descripción para el cliente; nula si no tiene.';
COMMENT ON COLUMN public.products.station_kind IS 'A qué tipo de estación va la comanda: cold (frío), hot (caliente) o bar (barra). La estación exacta de cada sucursal se elige en branch_products.';
COMMENT ON COLUMN public.products.tax_profile_id IS 'Perfil de impuesto con el que se cobra y se factura (tax_profiles.id, de la misma empresa).';
COMMENT ON COLUMN public.products.sort IS 'Orden dentro de su sección: de menor a mayor.';
COMMENT ON COLUMN public.products.image_url IS 'Dirección de la foto del producto; nula si no tiene.';
COMMENT ON COLUMN public.products.active IS 'Falso si el producto se quitó del menú por ahora (no se ofrece); para un agotado del día se usa availability_blocks.';
COMMENT ON COLUMN public.products.archived_at IS 'Cuándo se archivó el producto; nulo si existe. Los pedidos viejos lo conservan en su instantánea.';
COMMENT ON COLUMN public.products.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.products.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.products.created_by IS 'Quién creó el producto (users.id); nulo si lo creó la semilla o el sistema.';

-- public.realtime_tickets
CREATE TABLE public.realtime_tickets (
    token_hash text NOT NULL,
    session_id uuid,
    order_id uuid,
    created_at timestamp with time zone NOT NULL,
    expires_at timestamp with time zone NOT NULL
);
ALTER TABLE public.realtime_tickets OWNER TO umami_owner;
ALTER TABLE public.realtime_tickets ADD CONSTRAINT realtime_tickets_check CHECK ((expires_at > created_at));
ALTER TABLE public.realtime_tickets ADD CONSTRAINT realtime_tickets_check1 CHECK ((num_nonnulls(session_id, order_id) = 1));
ALTER TABLE public.realtime_tickets ADD CONSTRAINT realtime_tickets_order_id_fkey FOREIGN KEY (order_id) REFERENCES orders(id);
ALTER TABLE public.realtime_tickets ADD CONSTRAINT realtime_tickets_pkey PRIMARY KEY (token_hash);
ALTER TABLE public.realtime_tickets ADD CONSTRAINT realtime_tickets_session_id_fkey FOREIGN KEY (session_id) REFERENCES sessions(id);
ALTER TABLE public.realtime_tickets ADD CONSTRAINT realtime_tickets_token_hash_check CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text));
CREATE INDEX realtime_tickets_expires_at_idx ON public.realtime_tickets USING btree (expires_at);
ALTER TABLE public.realtime_tickets ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.realtime_tickets FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON public.realtime_tickets AS PERMISSIVE FOR ALL TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON TABLE public.realtime_tickets IS 'Boletos sin usar para abrir el WebSocket (ADR-0026 §12): duran 30 segundos y sirven una vez. Usarlo lo borra, y pedir uno nuevo borra los vencidos: aquí nunca se acumulan. RLS forzado solo para umami_owner; la API los toca por las funciones de auth.';
COMMENT ON COLUMN public.realtime_tickets.token_hash IS 'Huella SHA-256 (hexadecimal) del boleto umt_…; nunca el boleto.';
COMMENT ON COLUMN public.realtime_tickets.session_id IS 'La sesión del personal que lo pidió (sessions.id); nula si es del seguimiento de un cliente.';
COMMENT ON COLUMN public.realtime_tickets.order_id IS 'El pedido que sigue el cliente (orders.id), del que salen su empresa y su sucursal; nulo si es de una sesión.';
COMMENT ON COLUMN public.realtime_tickets.created_at IS 'Cuándo se pidió (UTC).';
COMMENT ON COLUMN public.realtime_tickets.expires_at IS 'Hasta cuándo sirve (UTC): 30 segundos después de pedirlo.';

-- public.service_hours
CREATE TABLE public.service_hours (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    weekday smallint NOT NULL,
    service_mode text NOT NULL,
    starts_at time without time zone NOT NULL,
    ends_at time without time zone NOT NULL,
    slot_minutes integer NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.service_hours OWNER TO umami_owner;
ALTER TABLE public.service_hours ADD CONSTRAINT service_hours_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.service_hours ADD CONSTRAINT service_hours_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.service_hours ADD CONSTRAINT service_hours_pkey PRIMARY KEY (id);
ALTER TABLE public.service_hours ADD CONSTRAINT service_hours_service_mode_check CHECK ((service_mode = ANY (ARRAY['pickup'::text, 'delivery'::text])));
ALTER TABLE public.service_hours ADD CONSTRAINT service_hours_slot_minutes_check CHECK (((slot_minutes >= 5) AND (slot_minutes <= 240)));
ALTER TABLE public.service_hours ADD CONSTRAINT service_hours_weekday_check CHECK (((weekday >= 0) AND (weekday <= 6)));
CREATE INDEX service_hours_current_idx ON public.service_hours USING btree (branch_id) WHERE (archived_at IS NULL);
ALTER TABLE public.service_hours ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.service_hours FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.service_hours AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.service_hours TO umami_app;
COMMENT ON TABLE public.service_hours IS 'Días y horas en que una sucursal recibe pedidos en línea: un rango de un día de operación en una modalidad, con una hora cada slot_minutes. Al guardar horarios nuevos, los anteriores se archivan. RLS por empresa.';
COMMENT ON COLUMN public.service_hours.id IS 'Identificador del rango (UUIDv7).';
COMMENT ON COLUMN public.service_hours.company_id IS 'Empresa (companies.id).';
COMMENT ON COLUMN public.service_hours.branch_id IS 'La sucursal (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.service_hours.weekday IS 'Día de operación de la semana, de 0 (domingo) a 6 (sábado). La 01:00 del viernes de operación es la madrugada del sábado.';
COMMENT ON COLUMN public.service_hours.service_mode IS 'Modalidad: pickup (para recoger) o delivery (a domicilio).';
COMMENT ON COLUMN public.service_hours.starts_at IS 'Primera hora que se ofrece, en el reloj de la sucursal.';
COMMENT ON COLUMN public.service_hours.ends_at IS 'Hasta qué hora, incluida, en el reloj de la sucursal; si es menor que starts_at, es del día siguiente del calendario.';
COMMENT ON COLUMN public.service_hours.slot_minutes IS 'Cada cuántos minutos se ofrece una hora (de 5 a 240).';
COMMENT ON COLUMN public.service_hours.archived_at IS 'Cuándo se reemplazó por otros horarios; nulo si está vigente.';
COMMENT ON COLUMN public.service_hours.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.service_hours.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.service_hours.created_by IS 'Quién lo guardó (users.id); nulo si lo hizo la semilla o el sistema.';

-- public.sessions
CREATE TABLE public.sessions (
    id uuid DEFAULT uuidv7() NOT NULL,
    token_hash text NOT NULL,
    kind text NOT NULL,
    user_id uuid NOT NULL,
    company_id uuid,
    created_at timestamp with time zone NOT NULL,
    last_used_at timestamp with time zone NOT NULL,
    idle_timeout interval,
    expires_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone,
    revoked_reason text,
    ip inet,
    user_agent text,
    device_id uuid,
    must_change_pin boolean DEFAULT false NOT NULL
);
ALTER TABLE public.sessions OWNER TO umami_owner;
ALTER TABLE public.sessions ADD CONSTRAINT sessions_check CHECK ((expires_at > created_at));
ALTER TABLE public.sessions ADD CONSTRAINT sessions_check1 CHECK (((revoked_at IS NULL) = (revoked_reason IS NULL)));
ALTER TABLE public.sessions ADD CONSTRAINT sessions_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.sessions ADD CONSTRAINT sessions_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.sessions ADD CONSTRAINT sessions_device_fkey FOREIGN KEY (company_id, device_id) REFERENCES devices(company_id, id);
ALTER TABLE public.sessions ADD CONSTRAINT sessions_idle_timeout_check CHECK ((idle_timeout > '00:00:00'::interval));
ALTER TABLE public.sessions ADD CONSTRAINT sessions_kind_check CHECK ((kind = ANY (ARRAY['password'::text, 'pin'::text, 'customer'::text])));
ALTER TABLE public.sessions ADD CONSTRAINT sessions_pin_has_device CHECK (((kind = 'pin'::text) = (device_id IS NOT NULL)));
ALTER TABLE public.sessions ADD CONSTRAINT sessions_pkey PRIMARY KEY (id);
ALTER TABLE public.sessions ADD CONSTRAINT sessions_revoked_reason_check CHECK ((revoked_reason = ANY (ARRAY['logged_out'::text, 'logged_out_everywhere'::text, 'password_changed'::text, 'company_changed'::text, 'access_removed'::text, 'device_revoked'::text, 'replaced_on_device'::text, 'pin_changed'::text])));
ALTER TABLE public.sessions ADD CONSTRAINT sessions_token_hash_check CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text));
ALTER TABLE public.sessions ADD CONSTRAINT sessions_token_hash_key UNIQUE (token_hash);
ALTER TABLE public.sessions ADD CONSTRAINT sessions_user_agent_check CHECK ((length(user_agent) <= 512));
ALTER TABLE public.sessions ADD CONSTRAINT sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id);
CREATE INDEX sessions_device_id_idx ON public.sessions USING btree (device_id) WHERE (revoked_at IS NULL);
CREATE INDEX sessions_user_id_idx ON public.sessions USING btree (user_id) WHERE (revoked_at IS NULL);
ALTER TABLE public.sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.sessions FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON public.sessions AS PERMISSIVE FOR ALL TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON TABLE public.sessions IS 'Sesión iniciada (ADR-0026 §1): se busca por la huella del token en cada petición. Se cierra marcando revoked_at; nunca se borra. RLS forzado solo para umami_owner; la API la toca por las funciones de auth.';
COMMENT ON COLUMN public.sessions.id IS 'Identificador de la sesión (UUIDv7). No es el token.';
COMMENT ON COLUMN public.sessions.token_hash IS 'Huella SHA-256 del token, en hexadecimal (64 caracteres). Con una copia de la base no se puede entrar.';
COMMENT ON COLUMN public.sessions.kind IS 'Cómo se inició: password (correo y contraseña), pin (dispositivo emparejado, 1.2.3) o customer (código del cliente, P-062).';
COMMENT ON COLUMN public.sessions.user_id IS 'La persona de la sesión (users.id).';
COMMENT ON COLUMN public.sessions.company_id IS 'La empresa elegida (companies.id); nula mientras la persona, con asignaciones en varias, no elige.';
COMMENT ON COLUMN public.sessions.created_at IS 'Cuándo se inició la sesión (UTC).';
COMMENT ON COLUMN public.sessions.last_used_at IS 'Último uso registrado (UTC); se actualiza como mucho una vez por minuto. Con idle_timeout dice cuándo vence por inactividad.';
COMMENT ON COLUMN public.sessions.idle_timeout IS 'Tiempo sin uso tras el cual la sesión vence (1 hora con contraseña); nulo si no vence por inactividad.';
COMMENT ON COLUMN public.sessions.expires_at IS 'Caducidad absoluta (UTC; 12 horas con contraseña). No se recorre con el uso.';
COMMENT ON COLUMN public.sessions.revoked_at IS 'Cuándo se cerró la sesión (UTC); nula si sigue abierta.';
COMMENT ON COLUMN public.sessions.revoked_reason IS 'Por qué se cerró: logged_out, logged_out_everywhere, password_changed, company_changed (se emitió otra), access_removed, device_revoked (se dio de baja o se volvió a emparejar el dispositivo), replaced_on_device (otra persona entró en el mismo dispositivo) o pin_changed.';
COMMENT ON COLUMN public.sessions.ip IS 'IP desde la que se inició (dato personal: se informa en el aviso de privacidad, P-007).';
COMMENT ON COLUMN public.sessions.user_agent IS 'Navegador o app que la inició (hasta 512 caracteres), para que la persona reconozca sus sesiones.';
COMMENT ON COLUMN public.sessions.device_id IS 'En una sesión pin, el dispositivo al que está atada (devices.id, de la misma empresa); nula en las demás.';
COMMENT ON COLUMN public.sessions.must_change_pin IS 'Verdadero en una sesión pin abierta con un PIN temporal: toda ruta responde PIN_CHANGE_REQUIRED hasta cambiarlo. Al cambiarlo se emite otra sesión sin la marca.';

-- public.staff_pins
CREATE TABLE public.staff_pins (
    company_id uuid NOT NULL,
    user_id uuid NOT NULL,
    pin_hash text NOT NULL,
    is_temporary boolean NOT NULL,
    failed_count integer DEFAULT 0 NOT NULL,
    locked_until timestamp with time zone,
    disabled_at timestamp with time zone,
    changed_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE public.staff_pins OWNER TO umami_owner;
ALTER TABLE public.staff_pins ADD CONSTRAINT staff_pins_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.staff_pins ADD CONSTRAINT staff_pins_failed_count_check CHECK ((failed_count >= 0));
ALTER TABLE public.staff_pins ADD CONSTRAINT staff_pins_pin_hash_check CHECK ((pin_hash ~~ '$argon2id$%'::text));
ALTER TABLE public.staff_pins ADD CONSTRAINT staff_pins_pkey PRIMARY KEY (company_id, user_id);
ALTER TABLE public.staff_pins ADD CONSTRAINT staff_pins_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id);
ALTER TABLE public.staff_pins ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.staff_pins FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON public.staff_pins AS PERMISSIVE FOR ALL TO umami_owner USING (true) WITH CHECK (true);
CREATE POLICY company_isolation ON public.staff_pins AS PERMISSIVE FOR SELECT TO public USING ((company_id = current_company_id()));
GRANT SELECT (company_id, user_id, is_temporary, failed_count, locked_until, disabled_at, changed_at, created_at, updated_at) ON public.staff_pins TO umami_app;
COMMENT ON TABLE public.staff_pins IS 'PIN de una persona en una empresa (CU-023, ADR-0026 §5): sirve en todas las sucursales de la empresa donde tenga asignación activa. RLS por empresa; umami_app lee todo menos pin_hash; el hash y las escrituras van por las funciones de auth.';
COMMENT ON COLUMN public.staff_pins.company_id IS 'Empresa del PIN (companies.id).';
COMMENT ON COLUMN public.staff_pins.user_id IS 'La persona (users.id).';
COMMENT ON COLUMN public.staff_pins.pin_hash IS 'Hash argon2id del PIN en formato PHC; nunca el PIN. La API no lo puede leer (permisos por columna).';
COMMENT ON COLUMN public.staff_pins.is_temporary IS 'Verdadero si lo puso el administrador: la persona tiene que cambiarlo al entrar (PIN_CHANGE_REQUIRED).';
COMMENT ON COLUMN public.staff_pins.failed_count IS 'PIN fallidos seguidos desde el último acierto. A los 5 se bloquea y a los 10 se deshabilita.';
COMMENT ON COLUMN public.staff_pins.locked_until IS 'Hasta cuándo no se acepta el PIN (UTC); nula si no está bloqueado. 5 minutos al quinto fallido, el doble en cada uno más.';
COMMENT ON COLUMN public.staff_pins.disabled_at IS 'Cuándo se deshabilitó por 10 fallidos seguidos (UTC); nula si sirve. Solo un PIN temporal nuevo del administrador lo habilita.';
COMMENT ON COLUMN public.staff_pins.changed_at IS 'Cuándo se puso el PIN actual (UTC).';
COMMENT ON COLUMN public.staff_pins.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.staff_pins.updated_at IS 'Última modificación de la fila (UTC).';

-- public.stations
CREATE TABLE public.stations (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid NOT NULL,
    name text NOT NULL,
    kind text NOT NULL,
    late_enabled boolean DEFAULT true NOT NULL,
    late_after_minutes integer NOT NULL,
    sort integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.stations OWNER TO umami_owner;
ALTER TABLE public.stations ADD CONSTRAINT stations_company_id_branch_id_fkey FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id);
ALTER TABLE public.stations ADD CONSTRAINT stations_company_id_branch_id_id_key UNIQUE (company_id, branch_id, id);
ALTER TABLE public.stations ADD CONSTRAINT stations_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.stations ADD CONSTRAINT stations_kind_check CHECK ((kind = ANY (ARRAY['cold'::text, 'hot'::text, 'bar'::text])));
ALTER TABLE public.stations ADD CONSTRAINT stations_late_after_minutes_check CHECK ((late_after_minutes > 0));
ALTER TABLE public.stations ADD CONSTRAINT stations_name_check CHECK ((name <> ''::text));
ALTER TABLE public.stations ADD CONSTRAINT stations_pkey PRIMARY KEY (id);
CREATE UNIQUE INDEX stations_branch_id_name_key ON public.stations USING btree (branch_id, name) WHERE (archived_at IS NULL);
ALTER TABLE public.stations ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.stations FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.stations AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.stations TO umami_app;
COMMENT ON TABLE public.stations IS 'Lugar de una sucursal donde se prepara algo (barra fría, cocina caliente, barra de bebidas): recibe las comandas de su tipo. RLS por empresa.';
COMMENT ON COLUMN public.stations.id IS 'Identificador de la estación (UUIDv7).';
COMMENT ON COLUMN public.stations.company_id IS 'Empresa de la sucursal (companies.id).';
COMMENT ON COLUMN public.stations.branch_id IS 'Sucursal en la que está (branches.id, de la misma empresa).';
COMMENT ON COLUMN public.stations.name IS 'Nombre como lo ve el personal («Barra fría»); único en la sucursal.';
COMMENT ON COLUMN public.stations.kind IS 'Tipo: cold (frío), hot (caliente) o bar (barra). Un producto va a la estación de su products.station_kind, salvo que branch_products diga otra.';
COMMENT ON COLUMN public.stations.late_enabled IS 'Verdadero si la estación marca como retrasadas las comandas que pasan de late_after_minutes (condición «retrasado», estados.md).';
COMMENT ON COLUMN public.stations.late_after_minutes IS 'Minutos después de los cuales una comanda se marca retrasada. De fábrica: frío 20, caliente 20, barra 10 (D4).';
COMMENT ON COLUMN public.stations.sort IS 'Orden en el que se muestran: de menor a mayor.';
COMMENT ON COLUMN public.stations.archived_at IS 'Cuándo se archivó la estación; nula si está activa.';
COMMENT ON COLUMN public.stations.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.stations.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.stations.created_by IS 'Quién creó la estación (users.id); nulo si la creó la semilla o el sistema.';

-- public.tax_factor_types
CREATE TABLE public.tax_factor_types (
    code text NOT NULL,
    valid_from date NOT NULL,
    valid_to date
);
ALTER TABLE public.tax_factor_types OWNER TO umami_owner;
ALTER TABLE public.tax_factor_types ADD CONSTRAINT tax_factor_types_check CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)));
ALTER TABLE public.tax_factor_types ADD CONSTRAINT tax_factor_types_code_check CHECK ((code <> ''::text));
ALTER TABLE public.tax_factor_types ADD CONSTRAINT tax_factor_types_pkey PRIMARY KEY (code);
GRANT SELECT ON public.tax_factor_types TO umami_app;
COMMENT ON TABLE public.tax_factor_types IS 'Catálogo c_TipoFactor del SAT (CFDI 4.0): cómo se calcula un impuesto: Tasa (un porcentaje del importe), Cuota (una cantidad por unidad) o Exento (no se cobra).';
COMMENT ON COLUMN public.tax_factor_types.code IS 'Clave del catálogo c_TipoFactor: Tasa, Cuota o Exento (así, con mayúscula inicial, va en el CFDI).';
COMMENT ON COLUMN public.tax_factor_types.valid_from IS 'Fecha de inicio de vigencia en el catálogo del SAT.';
COMMENT ON COLUMN public.tax_factor_types.valid_to IS 'Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente.';

-- public.tax_objects
CREATE TABLE public.tax_objects (
    code character(2) NOT NULL,
    name text NOT NULL,
    valid_from date NOT NULL,
    valid_to date
);
ALTER TABLE public.tax_objects OWNER TO umami_owner;
ALTER TABLE public.tax_objects ADD CONSTRAINT tax_objects_check CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)));
ALTER TABLE public.tax_objects ADD CONSTRAINT tax_objects_code_check CHECK ((code ~ '^[0-9]{2}$'::text));
ALTER TABLE public.tax_objects ADD CONSTRAINT tax_objects_name_check CHECK ((name <> ''::text));
ALTER TABLE public.tax_objects ADD CONSTRAINT tax_objects_pkey PRIMARY KEY (code);
GRANT SELECT ON public.tax_objects TO umami_app;
COMMENT ON TABLE public.tax_objects IS 'Catálogo c_ObjetoImp del SAT (CFDI 4.0): si un concepto de la factura es objeto de impuesto y cómo se desglosa.';
COMMENT ON COLUMN public.tax_objects.code IS 'Clave del catálogo c_ObjetoImp, dos dígitos: 01 no objeto, 02 sí objeto de impuesto…';
COMMENT ON COLUMN public.tax_objects.name IS 'Descripción tal como la publica el SAT.';
COMMENT ON COLUMN public.tax_objects.valid_from IS 'Fecha de inicio de vigencia en el catálogo del SAT.';
COMMENT ON COLUMN public.tax_objects.valid_to IS 'Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente.';

-- public.tax_profile_lines
CREATE TABLE public.tax_profile_lines (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    profile_id uuid NOT NULL,
    tax_code character(3) NOT NULL,
    factor_type text NOT NULL,
    tax_rate_id integer,
    is_transfer boolean DEFAULT true NOT NULL,
    rate_micros bigint,
    sort integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.tax_profile_lines OWNER TO umami_owner;
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_check CHECK (((factor_type = 'Exento'::text) = ((tax_rate_id IS NULL) AND (rate_micros IS NULL))));
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_check1 CHECK (((tax_rate_id IS NULL) = (rate_micros IS NULL)));
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_company_id_profile_id_fkey FOREIGN KEY (company_id, profile_id) REFERENCES tax_profiles(company_id, id);
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_factor_type_fkey FOREIGN KEY (factor_type) REFERENCES tax_factor_types(code);
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_is_transfer_check CHECK (is_transfer);
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_pkey PRIMARY KEY (id);
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_profile_id_tax_code_key UNIQUE (profile_id, tax_code);
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_rate_micros_check CHECK ((rate_micros >= 0));
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_tax_code_fkey FOREIGN KEY (tax_code) REFERENCES taxes(code);
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_tax_code_is_transfer_fkey FOREIGN KEY (tax_code, is_transfer) REFERENCES taxes(code, allows_transfer);
ALTER TABLE public.tax_profile_lines ADD CONSTRAINT tax_profile_lines_tax_rate_id_tax_code_factor_type_is_tran_fkey FOREIGN KEY (tax_rate_id, tax_code, factor_type, is_transfer) REFERENCES tax_rates(id, tax_code, factor_type, allows_transfer);
ALTER TABLE public.tax_profile_lines ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.tax_profile_lines FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.tax_profile_lines AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.tax_profile_lines TO umami_app;
COMMENT ON TABLE public.tax_profile_lines IS 'Los impuestos que traslada un perfil, uno por renglón (la cerveza: IEPS e IVA). Solo traslados: las retenciones dependen del receptor de la factura y se resuelven al facturar (sesión 3.1). El valor tiene que estar en el catálogo c_TasaOCuota (catalog.ValidateTaxProfile). RLS por empresa.';
COMMENT ON COLUMN public.tax_profile_lines.id IS 'Identificador del renglón (UUIDv7).';
COMMENT ON COLUMN public.tax_profile_lines.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN public.tax_profile_lines.profile_id IS 'Perfil al que pertenece (tax_profiles.id, de la misma empresa).';
COMMENT ON COLUMN public.tax_profile_lines.tax_code IS 'Impuesto que se traslada: clave de c_Impuesto (taxes.code; 002 IVA, 003 IEPS). Uno por perfil.';
COMMENT ON COLUMN public.tax_profile_lines.factor_type IS 'Cómo se calcula: clave de c_TipoFactor (tax_factor_types.code): Tasa, Cuota o Exento.';
COMMENT ON COLUMN public.tax_profile_lines.tax_rate_id IS 'Renglón de c_TasaOCuota (tax_rates.id) que permite este valor, del mismo impuesto y factor y para traslado; nulo si es Exento.';
COMMENT ON COLUMN public.tax_profile_lines.is_transfer IS 'Siempre verdadero: el perfil solo traslada. Sirve para que la llave exija un renglón del catálogo que permita el traslado.';
COMMENT ON COLUMN public.tax_profile_lines.rate_micros IS 'Tasa o cuota en millonésimas (0.160000 = 160000), igual al valor fijo del renglón o dentro de su rango; nula si es Exento. Entero, sin decimales (ADR-0012).';
COMMENT ON COLUMN public.tax_profile_lines.sort IS 'Orden de cálculo: primero el IEPS y después el IVA (la base del IVA incluye el IEPS; se confirma en la sesión 3.1, P-041).';
COMMENT ON COLUMN public.tax_profile_lines.archived_at IS 'Cuándo se quitó el renglón; nulo si está vigente.';
COMMENT ON COLUMN public.tax_profile_lines.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.tax_profile_lines.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.tax_profile_lines.created_by IS 'Quién creó el renglón (users.id); nulo si lo creó la semilla o el sistema.';

-- public.tax_profiles
CREATE TABLE public.tax_profiles (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    name text NOT NULL,
    tax_object_code character(2) NOT NULL,
    included_in_price boolean DEFAULT true NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.tax_profiles OWNER TO umami_owner;
ALTER TABLE public.tax_profiles ADD CONSTRAINT tax_profiles_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies(id);
ALTER TABLE public.tax_profiles ADD CONSTRAINT tax_profiles_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE public.tax_profiles ADD CONSTRAINT tax_profiles_company_id_name_key UNIQUE (company_id, name);
ALTER TABLE public.tax_profiles ADD CONSTRAINT tax_profiles_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.tax_profiles ADD CONSTRAINT tax_profiles_name_check CHECK ((name <> ''::text));
ALTER TABLE public.tax_profiles ADD CONSTRAINT tax_profiles_pkey PRIMARY KEY (id);
ALTER TABLE public.tax_profiles ADD CONSTRAINT tax_profiles_tax_object_code_fkey FOREIGN KEY (tax_object_code) REFERENCES tax_objects(code);
ALTER TABLE public.tax_profiles ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.tax_profiles FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.tax_profiles AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.tax_profiles TO umami_app;
COMMENT ON TABLE public.tax_profiles IS 'Perfil de impuesto de los productos de una empresa («IVA 16 %», «Cerveza: IEPS 26.5 % e IVA 16 %»): si es objeto de impuesto y, en tax_profile_lines, qué impuestos se trasladan. RLS por empresa.';
COMMENT ON COLUMN public.tax_profiles.id IS 'Identificador del perfil (UUIDv7).';
COMMENT ON COLUMN public.tax_profiles.company_id IS 'Empresa dueña del perfil (companies.id).';
COMMENT ON COLUMN public.tax_profiles.name IS 'Nombre para el administrador («IVA 16 %», «Cerveza: IVA e IEPS»); único en la empresa.';
COMMENT ON COLUMN public.tax_profiles.tax_object_code IS 'Si el concepto es objeto de impuesto: clave del catálogo c_ObjetoImp del SAT (tax_objects.code; 02 = sí objeto de impuesto).';
COMMENT ON COLUMN public.tax_profiles.included_in_price IS 'Verdadero si los precios del menú ya incluyen el impuesto (lo normal en México; ADR-0012).';
COMMENT ON COLUMN public.tax_profiles.archived_at IS 'Cuándo se archivó el perfil; nulo si está activo. Nada se borra.';
COMMENT ON COLUMN public.tax_profiles.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.tax_profiles.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.tax_profiles.created_by IS 'Quién creó el perfil (users.id); nulo si lo creó la semilla o el sistema.';

-- public.tax_rates
CREATE TABLE public.tax_rates (
    id integer NOT NULL,
    tax_code character(3) NOT NULL,
    label text NOT NULL,
    factor_type text NOT NULL,
    is_range boolean NOT NULL,
    min_micros bigint,
    max_micros bigint NOT NULL,
    allows_transfer boolean NOT NULL,
    allows_withholding boolean NOT NULL,
    valid_from date NOT NULL,
    valid_to date
);
ALTER TABLE public.tax_rates OWNER TO umami_owner;
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_check CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)));
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_check1 CHECK (((is_range AND (min_micros IS NOT NULL) AND (min_micros <= max_micros)) OR ((NOT is_range) AND (min_micros IS NULL))));
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_factor_type_fkey FOREIGN KEY (factor_type) REFERENCES tax_factor_types(code);
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_id_tax_code_factor_type_allows_transfer_key UNIQUE (id, tax_code, factor_type, allows_transfer);
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_label_check CHECK ((label <> ''::text));
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_max_micros_check CHECK ((max_micros >= 0));
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_min_micros_check CHECK ((min_micros >= 0));
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_pkey PRIMARY KEY (id);
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_tax_code_fkey FOREIGN KEY (tax_code) REFERENCES taxes(code);
ALTER TABLE public.tax_rates ADD CONSTRAINT tax_rates_tax_code_label_factor_type_is_range_min_micros_ma_key UNIQUE NULLS NOT DISTINCT (tax_code, label, factor_type, is_range, min_micros, max_micros);
GRANT SELECT ON public.tax_rates TO umami_app;
COMMENT ON TABLE public.tax_rates IS 'Catálogo c_TasaOCuota del SAT (CFDI 4.0): los valores de tasa o cuota permitidos para cada impuesto y factor, fijos o en un rango, y si sirven para traslado o retención.';
COMMENT ON COLUMN public.tax_rates.id IS 'Número del renglón, puesto por PostgreSQL (el catálogo del SAT no tiene una clave propia).';
COMMENT ON COLUMN public.tax_rates.tax_code IS 'Impuesto del renglón (taxes.code). «IVA Crédito aplicado del 50%» es IVA (002).';
COMMENT ON COLUMN public.tax_rates.label IS 'El impuesto como lo escribe el SAT en este catálogo («IVA», «IEPS», «IVA Crédito aplicado del 50%»).';
COMMENT ON COLUMN public.tax_rates.factor_type IS 'Tipo de factor del renglón (tax_factor_types.code): Tasa o Cuota.';
COMMENT ON COLUMN public.tax_rates.is_range IS 'Verdadero si el renglón es un rango (cualquier valor de min_micros a max_micros); falso si es un valor fijo (max_micros).';
COMMENT ON COLUMN public.tax_rates.min_micros IS 'Valor mínimo del rango en millonésimas (0.000000 = 0); nulo en un valor fijo.';
COMMENT ON COLUMN public.tax_rates.max_micros IS 'Valor fijo, o máximo del rango, en millonésimas: 0.160000 (16 %) = 160000; una cuota de 72.1605 = 72160500. Entero, sin decimales (ADR-0012).';
COMMENT ON COLUMN public.tax_rates.allows_transfer IS 'Verdadero si este valor se puede usar para trasladar el impuesto.';
COMMENT ON COLUMN public.tax_rates.allows_withholding IS 'Verdadero si este valor se puede usar para retener el impuesto (las retenciones se resuelven en la factura, sesión 3.1).';
COMMENT ON COLUMN public.tax_rates.valid_from IS 'Fecha de inicio de vigencia en el catálogo del SAT.';
COMMENT ON COLUMN public.tax_rates.valid_to IS 'Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente.';

-- public.taxes
CREATE TABLE public.taxes (
    code character(3) NOT NULL,
    name text NOT NULL,
    allows_withholding boolean NOT NULL,
    allows_transfer boolean NOT NULL,
    scope text NOT NULL,
    valid_from date NOT NULL,
    valid_to date
);
ALTER TABLE public.taxes OWNER TO umami_owner;
ALTER TABLE public.taxes ADD CONSTRAINT taxes_check CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)));
ALTER TABLE public.taxes ADD CONSTRAINT taxes_code_allows_transfer_key UNIQUE (code, allows_transfer);
ALTER TABLE public.taxes ADD CONSTRAINT taxes_code_check CHECK ((code ~ '^[0-9]{3}$'::text));
ALTER TABLE public.taxes ADD CONSTRAINT taxes_name_check CHECK ((name <> ''::text));
ALTER TABLE public.taxes ADD CONSTRAINT taxes_pkey PRIMARY KEY (code);
ALTER TABLE public.taxes ADD CONSTRAINT taxes_scope_check CHECK ((scope = ANY (ARRAY['federal'::text, 'local'::text])));
GRANT SELECT ON public.taxes TO umami_app;
COMMENT ON TABLE public.taxes IS 'Catálogo c_Impuesto del SAT (CFDI 4.0): los impuestos que se pueden trasladar o retener en una factura.';
COMMENT ON COLUMN public.taxes.code IS 'Clave del impuesto en el catálogo c_Impuesto, tres dígitos: 001 ISR, 002 IVA, 003 IEPS.';
COMMENT ON COLUMN public.taxes.name IS 'Nombre del impuesto tal como lo publica el SAT.';
COMMENT ON COLUMN public.taxes.allows_withholding IS 'Verdadero si el SAT permite retener este impuesto (columna «Retención»).';
COMMENT ON COLUMN public.taxes.allows_transfer IS 'Verdadero si el SAT permite trasladar este impuesto (columna «Traslado»). El ISR solo se retiene.';
COMMENT ON COLUMN public.taxes.scope IS 'federal o local, según el SAT.';
COMMENT ON COLUMN public.taxes.valid_from IS 'Fecha de inicio de vigencia en el catálogo del SAT.';
COMMENT ON COLUMN public.taxes.valid_to IS 'Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente.';

-- public.user_credentials
CREATE TABLE public.user_credentials (
    user_id uuid NOT NULL,
    password_hash text NOT NULL,
    password_changed_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE public.user_credentials OWNER TO umami_owner;
ALTER TABLE public.user_credentials ADD CONSTRAINT user_credentials_password_hash_check CHECK ((password_hash ~~ '$argon2id$%'::text));
ALTER TABLE public.user_credentials ADD CONSTRAINT user_credentials_pkey PRIMARY KEY (user_id);
ALTER TABLE public.user_credentials ADD CONSTRAINT user_credentials_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id);
ALTER TABLE public.user_credentials ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.user_credentials FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON public.user_credentials AS PERMISSIVE FOR ALL TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON TABLE public.user_credentials IS 'Contraseña de una persona (argon2id). Es de la persona, no de una empresa: no lleva company_id. RLS forzado solo para umami_owner; la API no tiene permisos y la toca por las funciones de auth (ADR-0026 §2 y §3).';
COMMENT ON COLUMN public.user_credentials.user_id IS 'La persona (users.id). Una fila por persona con contraseña; el personal que solo entra con PIN no tiene.';
COMMENT ON COLUMN public.user_credentials.password_hash IS 'Hash argon2id en formato PHC ($argon2id$v=19$m=…,t=…,p=…$sal$hash). Nunca la contraseña en claro.';
COMMENT ON COLUMN public.user_credentials.password_changed_at IS 'Cuándo se puso la contraseña actual (UTC).';
COMMENT ON COLUMN public.user_credentials.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.user_credentials.updated_at IS 'Última modificación de la fila (UTC).';

-- public.users
CREATE TABLE public.users (
    id uuid DEFAULT uuidv7() NOT NULL,
    name text NOT NULL,
    email text,
    phone text,
    is_platform_admin boolean DEFAULT false NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE public.users OWNER TO umami_owner;
ALTER TABLE public.users ADD CONSTRAINT users_email_check CHECK ((email ~ '^[^@\s]+@[^@\s]+$'::text));
ALTER TABLE public.users ADD CONSTRAINT users_name_check CHECK ((name <> ''::text));
ALTER TABLE public.users ADD CONSTRAINT users_phone_check CHECK ((phone <> ''::text));
ALTER TABLE public.users ADD CONSTRAINT users_pkey PRIMARY KEY (id);
CREATE UNIQUE INDEX users_email_key ON public.users USING btree (lower(email)) WHERE (email IS NOT NULL);
ALTER TABLE public.users ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.users FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_read ON public.users AS PERMISSIVE FOR SELECT TO umami_owner USING (true);
CREATE POLICY company_declared_insert ON public.users AS PERMISSIVE FOR INSERT TO public WITH CHECK ((current_company_id() IS NOT NULL));
CREATE POLICY member_of_company_read ON public.users AS PERMISSIVE FOR SELECT TO public USING ((EXISTS ( SELECT 1
   FROM memberships m
  WHERE ((m.user_id = users.id) AND (m.company_id = current_company_id())))));
CREATE POLICY member_of_company_update ON public.users AS PERMISSIVE FOR UPDATE TO public USING ((EXISTS ( SELECT 1
   FROM memberships m
  WHERE ((m.user_id = users.id) AND (m.company_id = current_company_id()) AND (m.archived_at IS NULL))))) WITH CHECK ((EXISTS ( SELECT 1
   FROM memberships m
  WHERE ((m.user_id = users.id) AND (m.company_id = current_company_id()) AND (m.archived_at IS NULL)))));
GRANT INSERT, SELECT ON public.users TO umami_app;
GRANT UPDATE (name, phone, updated_at) ON public.users TO umami_app;
COMMENT ON TABLE public.users IS 'Persona que entra a Umami. Identidad global: puede trabajar en varias empresas. RLS: solo se ven las personas con una asignación (memberships) en la empresa declarada.';
COMMENT ON COLUMN public.users.id IS 'Identificador de la persona (UUIDv7, ADR-0013). Lo genera Go al crearla, porque la fila no se puede leer hasta tener su asignación.';
COMMENT ON COLUMN public.users.name IS 'Nombre de la persona como lo ve el personal (en tickets, comandas y la auditoría).';
COMMENT ON COLUMN public.users.email IS 'Correo para entrar con contraseña (el administrador). Nulo para quien solo entra con PIN. Único sin importar mayúsculas.';
COMMENT ON COLUMN public.users.phone IS 'Teléfono de contacto de la persona; nulo si no se capturó.';
COMMENT ON COLUMN public.users.is_platform_admin IS 'Verdadero para el superadministrador de Umami (SUP, fase 4): administra empresas y no tiene asignaciones.';
COMMENT ON COLUMN public.users.archived_at IS 'Cuándo se archivó a la persona en todo Umami; nulo si está activa. Nada se borra.';
COMMENT ON COLUMN public.users.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.users.updated_at IS 'Última modificación de la fila (UTC); la actualiza cada consulta que la cambia.';

-- public.variants
CREATE TABLE public.variants (
    id uuid DEFAULT uuidv7() NOT NULL,
    company_id uuid NOT NULL,
    product_id uuid NOT NULL,
    name text NOT NULL,
    unit text NOT NULL,
    sort integer DEFAULT 0 NOT NULL,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid
);
ALTER TABLE public.variants OWNER TO umami_owner;
ALTER TABLE public.variants ADD CONSTRAINT variants_company_id_product_id_fkey FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id);
ALTER TABLE public.variants ADD CONSTRAINT variants_company_id_product_id_id_key UNIQUE (company_id, product_id, id);
ALTER TABLE public.variants ADD CONSTRAINT variants_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE public.variants ADD CONSTRAINT variants_name_check CHECK ((name <> ''::text));
ALTER TABLE public.variants ADD CONSTRAINT variants_pkey PRIMARY KEY (id);
ALTER TABLE public.variants ADD CONSTRAINT variants_unit_check CHECK ((unit = ANY (ARRAY['size'::text, 'piece'::text, 'unit'::text])));
CREATE UNIQUE INDEX variants_product_id_name_key ON public.variants USING btree (product_id, name) WHERE (archived_at IS NULL);
ALTER TABLE public.variants ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.variants FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON public.variants AS PERMISSIVE FOR ALL TO public USING ((company_id = current_company_id())) WITH CHECK ((company_id = current_company_id()));
GRANT INSERT, SELECT, UPDATE ON public.variants TO umami_app;
COMMENT ON TABLE public.variants IS 'Presentación de un producto con nombre propio (½ litro, litro, kilo, pieza, tipo de michelada). Todo producto tiene al menos una. RLS por empresa.';
COMMENT ON COLUMN public.variants.id IS 'Identificador de la presentación (UUIDv7).';
COMMENT ON COLUMN public.variants.company_id IS 'Empresa dueña (companies.id).';
COMMENT ON COLUMN public.variants.product_id IS 'Producto al que pertenece (products.id, de la misma empresa).';
COMMENT ON COLUMN public.variants.name IS 'Nombre de la presentación como lo ve el cliente; único en el producto.';
COMMENT ON COLUMN public.variants.unit IS 'Qué clase de presentación es: size (tamaño), piece (pieza) o unit (unidad, la de un producto sin presentaciones).';
COMMENT ON COLUMN public.variants.sort IS 'Orden en el que se muestran: de menor a mayor.';
COMMENT ON COLUMN public.variants.archived_at IS 'Cuándo se archivó la presentación; nula si existe.';
COMMENT ON COLUMN public.variants.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN public.variants.updated_at IS 'Última modificación de la fila (UTC).';
COMMENT ON COLUMN public.variants.created_by IS 'Quién creó la presentación (users.id); nulo si la creó la semilla o el sistema.';

-- ==================================================================================================
-- Funciones y procedimientos

-- auth.create_pairing_code(p_company_id uuid, p_branch_id uuid, p_device_id uuid, p_code_hash text, p_expires_at timestamp with time zone, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.create_pairing_code(p_company_id uuid, p_branch_id uuid, p_device_id uuid, p_code_hash text, p_expires_at timestamp with time zone, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    WITH superseded AS (
      UPDATE public.device_pairing_codes SET expires_at = p_now
      WHERE device_id = p_device_id AND used_at IS NULL AND expires_at > p_now
    )
    INSERT INTO public.device_pairing_codes (company_id, branch_id, device_id, code_hash, expires_at, created_at)
    VALUES (p_company_id, p_branch_id, p_device_id, p_code_hash, p_expires_at, p_now)
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.create_pairing_code(p_company_id uuid, p_branch_id uuid, p_device_id uuid, p_code_hash text, p_expires_at timestamp with time zone, p_now timestamp with time zone) IS 'Guarda la huella de un código de emparejamiento nuevo y vence los anteriores del mismo dispositivo que no se usaron. ADR-0026 §5.';

-- auth.create_session(p_token_hash text, p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_must_change_pin boolean, p_idle_timeout interval, p_expires_at timestamp with time zone, p_now timestamp with time zone, p_ip inet, p_user_agent text)
CREATE OR REPLACE FUNCTION auth.create_session(p_token_hash text, p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_must_change_pin boolean, p_idle_timeout interval, p_expires_at timestamp with time zone, p_now timestamp with time zone, p_ip inet, p_user_agent text)
 RETURNS uuid
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    INSERT INTO public.sessions
      (token_hash, kind, user_id, company_id, device_id, must_change_pin, created_at, last_used_at, idle_timeout,
       expires_at, ip, user_agent)
    VALUES
      (p_token_hash, p_kind, p_user_id, p_company_id, p_device_id, p_must_change_pin, p_now, p_now, p_idle_timeout,
       p_expires_at, p_ip, p_user_agent)
    RETURNING id
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.create_session(p_token_hash text, p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_must_change_pin boolean, p_idle_timeout interval, p_expires_at timestamp with time zone, p_now timestamp with time zone, p_ip inet, p_user_agent text) IS 'Guarda una sesión con la huella de su token (y su dispositivo, en las pin) y devuelve su id. Las caducidades y la empresa las decide Go. ADR-0026 §1 y §5.';

-- auth.device_by_token(p_token_hash text)
CREATE OR REPLACE FUNCTION auth.device_by_token(p_token_hash text)
 RETURNS TABLE(id uuid, company_id uuid, branch_id uuid, name text, kind text, last_seen_at timestamp with time zone, archived_at timestamp with time zone, paused_until timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    SELECT d.id, d.company_id, d.branch_id, d.name, d.kind, d.last_seen_at, d.archived_at, d.paused_until
    FROM public.devices d WHERE d.token_hash = p_token_hash
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.device_by_token(p_token_hash text) IS 'El dispositivo con esa huella de token (activo o no), con su empresa, sucursal, tipo y pausa; Go decide si sirve. ADR-0026 §5.';

-- auth.disable_pin(p_company_id uuid, p_user_id uuid, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.disable_pin(p_company_id uuid, p_user_id uuid, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    UPDATE public.staff_pins SET disabled_at = p_now, updated_at = p_now
    WHERE company_id = p_company_id AND user_id = p_user_id AND disabled_at IS NULL
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.disable_pin(p_company_id uuid, p_user_id uuid, p_now timestamp with time zone) IS 'Deshabilita el PIN de una persona (10 fallidos seguidos); solo un PIN temporal nuevo lo habilita. ADR-0026 §5.';

-- auth.find_login(p_email text)
CREATE OR REPLACE FUNCTION auth.find_login(p_email text)
 RETURNS TABLE(user_id uuid, password_hash text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    SELECT u.id, c.password_hash
    FROM public.users u
    JOIN public.user_credentials c ON c.user_id = u.id
    WHERE lower(u.email) = lower(p_email) AND u.archived_at IS NULL
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.find_login(p_email text) IS 'Persona activa con ese correo y el hash de su contraseña (solo eso). Vacío si no existe, está archivada o no tiene contraseña. ADR-0026 §3.';

-- auth.invitation_company(p_token_hash text)
CREATE OR REPLACE FUNCTION auth.invitation_company(p_token_hash text)
 RETURNS uuid
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$ SELECT i.company_id FROM public.invitations i WHERE i.token_hash = p_token_hash $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.invitation_company(p_token_hash text) IS 'Empresa de la invitación con esa huella de token (nula si no hay); lo demás se lee con la empresa declarada. ADR-0026 §4.';

-- auth.issue_realtime_ticket(p_token_hash text, p_session_id uuid, p_order_id uuid, p_now timestamp with time zone, p_expires_at timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.issue_realtime_ticket(p_token_hash text, p_session_id uuid, p_order_id uuid, p_now timestamp with time zone, p_expires_at timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    DELETE FROM public.realtime_tickets WHERE expires_at <= p_now;
    INSERT INTO public.realtime_tickets (token_hash, session_id, order_id, created_at, expires_at)
    VALUES (p_token_hash, p_session_id, p_order_id, p_now, p_expires_at);
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.issue_realtime_ticket(p_token_hash text, p_session_id uuid, p_order_id uuid, p_now timestamp with time zone, p_expires_at timestamp with time zone) IS 'Guarda la huella de un boleto del WebSocket, de una sesión o de un pedido, y borra los vencidos. Quién puede pedirlo y cuánto dura lo decide Go. ADR-0026 §12.';

-- auth.lock_login(p_email_hash text, p_until timestamp with time zone, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.lock_login(p_email_hash text, p_until timestamp with time zone, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    UPDATE public.login_attempts SET locked_until = p_until, updated_at = p_now WHERE email_hash = p_email_hash
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.lock_login(p_email_hash text, p_until timestamp with time zone, p_now timestamp with time zone) IS 'Bloquea los intentos de un correo (por su huella) hasta la hora indicada. ADR-0026 §9.';

-- auth.lock_pin(p_company_id uuid, p_user_id uuid, p_until timestamp with time zone, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.lock_pin(p_company_id uuid, p_user_id uuid, p_until timestamp with time zone, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    UPDATE public.staff_pins SET locked_until = p_until, updated_at = p_now
    WHERE company_id = p_company_id AND user_id = p_user_id
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.lock_pin(p_company_id uuid, p_user_id uuid, p_until timestamp with time zone, p_now timestamp with time zone) IS 'Bloquea el PIN de una persona hasta la hora indicada. ADR-0026 §5.';

-- auth.login_state(p_email_hash text)
CREATE OR REPLACE FUNCTION auth.login_state(p_email_hash text)
 RETURNS TABLE(failed_count integer, locked_until timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    SELECT coalesce(max(a.failed_count), 0)::integer, max(a.locked_until)
    FROM public.login_attempts a WHERE a.email_hash = p_email_hash
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.login_state(p_email_hash text) IS 'Fallidos seguidos y bloqueo de un correo (por su huella). Siempre devuelve una fila: 0 y nulo si no hay intentos. ADR-0026 §9.';

-- auth.password_hash(p_user_id uuid)
CREATE OR REPLACE FUNCTION auth.password_hash(p_user_id uuid)
 RETURNS text
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    SELECT c.password_hash FROM public.user_credentials c
    JOIN public.users u ON u.id = c.user_id
    WHERE c.user_id = p_user_id AND u.archived_at IS NULL
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.password_hash(p_user_id uuid) IS 'Hash de la contraseña de una persona activa (nulo si no tiene), para comprobar la actual antes de cambiarla. ADR-0026 §2.';

-- auth.pause_device(p_device_id uuid, p_until timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.pause_device(p_device_id uuid, p_until timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$ UPDATE public.devices SET paused_until = p_until WHERE id = p_device_id $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.pause_device(p_device_id uuid, p_until timestamp with time zone) IS 'Pausa los PIN de un dispositivo hasta la hora indicada (20 fallidos en 15 minutos). ADR-0026 §5.';

-- auth.pin_state(p_company_id uuid, p_user_id uuid)
CREATE OR REPLACE FUNCTION auth.pin_state(p_company_id uuid, p_user_id uuid)
 RETURNS TABLE(pin_hash text, is_temporary boolean, failed_count integer, locked_until timestamp with time zone, disabled_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    SELECT p.pin_hash, p.is_temporary, p.failed_count, p.locked_until, p.disabled_at
    FROM public.staff_pins p WHERE p.company_id = p_company_id AND p.user_id = p_user_id
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.pin_state(p_company_id uuid, p_user_id uuid) IS 'Hash y estado del PIN de una persona en una empresa (temporal, fallidos, bloqueo, deshabilitado); vacío si no tiene. ADR-0026 §5.';

-- auth.record_auth_event(p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_email_hash text, p_ip inet, p_user_agent text, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.record_auth_event(p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_email_hash text, p_ip inet, p_user_agent text, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    INSERT INTO public.auth_events (kind, user_id, company_id, device_id, email_hash, ip, user_agent, created_at)
    VALUES (p_kind, p_user_id, p_company_id, p_device_id, p_email_hash, p_ip, p_user_agent, p_now)
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.record_auth_event(p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_email_hash text, p_ip inet, p_user_agent text, p_now timestamp with time zone) IS 'Agrega un evento al registro de accesos (sin contraseñas, PIN ni tokens), con el dispositivo si lo hubo. ADR-0026 §10.';

-- auth.record_device_pin_failure(p_device_id uuid, p_window interval, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.record_device_pin_failure(p_device_id uuid, p_window interval, p_now timestamp with time zone)
 RETURNS integer
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    UPDATE public.devices SET
      pin_failures_count = CASE WHEN pin_failures_window_start IS NULL OR pin_failures_window_start <= p_now - p_window
                                THEN 1 ELSE pin_failures_count + 1 END,
      pin_failures_window_start = CASE WHEN pin_failures_window_start IS NULL OR pin_failures_window_start <= p_now - p_window
                                       THEN p_now ELSE pin_failures_window_start END
    WHERE id = p_device_id
    RETURNING pin_failures_count
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.record_device_pin_failure(p_device_id uuid, p_window interval, p_now timestamp with time zone) IS 'Suma un PIN fallido al dispositivo en su ventana (la reinicia si ya pasó) y devuelve el total de la ventana. ADR-0026 §5.';

-- auth.record_login_failure(p_email_hash text, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.record_login_failure(p_email_hash text, p_now timestamp with time zone)
 RETURNS integer
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    INSERT INTO public.login_attempts AS a (email_hash, failed_count, last_failed_at, updated_at)
    VALUES (p_email_hash, 1, p_now, p_now)
    ON CONFLICT (email_hash) DO UPDATE
      SET failed_count = a.failed_count + 1, last_failed_at = p_now, updated_at = p_now
    RETURNING a.failed_count
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.record_login_failure(p_email_hash text, p_now timestamp with time zone) IS 'Suma un intento fallido al correo (por su huella) y devuelve el total seguido. ADR-0026 §9.';

-- auth.record_pin_failure(p_company_id uuid, p_user_id uuid, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.record_pin_failure(p_company_id uuid, p_user_id uuid, p_now timestamp with time zone)
 RETURNS integer
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    UPDATE public.staff_pins SET failed_count = failed_count + 1, updated_at = p_now
    WHERE company_id = p_company_id AND user_id = p_user_id
    RETURNING failed_count
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.record_pin_failure(p_company_id uuid, p_user_id uuid, p_now timestamp with time zone) IS 'Suma un PIN fallido seguido a la persona y devuelve el total. ADR-0026 §5.';

-- auth.redeem_pairing_code(p_code_hash text, p_token_hash text, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.redeem_pairing_code(p_code_hash text, p_token_hash text, p_now timestamp with time zone)
 RETURNS TABLE(device_id uuid, company_id uuid, branch_id uuid)
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    WITH code AS (
      UPDATE public.device_pairing_codes SET used_at = p_now
      WHERE code_hash = p_code_hash AND used_at IS NULL AND expires_at > p_now
      RETURNING device_pairing_codes.device_id
    ), dev AS (
      UPDATE public.devices d SET token_hash = p_token_hash, last_seen_at = p_now, paused_until = NULL,
             pin_failures_count = 0, pin_failures_window_start = NULL, updated_at = p_now
      FROM code WHERE d.id = code.device_id AND d.archived_at IS NULL
      RETURNING d.id, d.company_id, d.branch_id
    ), closed AS (
      UPDATE public.sessions s SET revoked_at = p_now, revoked_reason = 'device_revoked'
      FROM dev WHERE s.device_id = dev.id AND s.revoked_at IS NULL
    )
    SELECT dev.id, dev.company_id, dev.branch_id FROM dev
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.redeem_pairing_code(p_code_hash text, p_token_hash text, p_now timestamp with time zone) IS 'Canjea un código de emparejamiento vigente: lo marca usado, pone el token nuevo al dispositivo y cierra sus sesiones. Vacío si el código no sirve. ADR-0026 §5.';

-- auth.reset_login_failures(p_email_hash text, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.reset_login_failures(p_email_hash text, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    UPDATE public.login_attempts SET failed_count = 0, locked_until = NULL, updated_at = p_now
    WHERE email_hash = p_email_hash
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.reset_login_failures(p_email_hash text, p_now timestamp with time zone) IS 'Pone en cero los intentos fallidos de un correo y quita su bloqueo (tras un acierto). ADR-0026 §9.';

-- auth.reset_pin_failures(p_company_id uuid, p_user_id uuid, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.reset_pin_failures(p_company_id uuid, p_user_id uuid, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    UPDATE public.staff_pins SET failed_count = 0, locked_until = NULL, updated_at = p_now
    WHERE company_id = p_company_id AND user_id = p_user_id
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.reset_pin_failures(p_company_id uuid, p_user_id uuid, p_now timestamp with time zone) IS 'Pone en cero los PIN fallidos de una persona y quita su bloqueo (tras un acierto). ADR-0026 §5.';

-- auth.revoke_device_sessions(p_device_id uuid, p_reason text, p_except uuid, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.revoke_device_sessions(p_device_id uuid, p_reason text, p_except uuid, p_now timestamp with time zone)
 RETURNS integer
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    WITH closed AS (
      UPDATE public.sessions SET revoked_at = p_now, revoked_reason = p_reason
      WHERE device_id = p_device_id AND revoked_at IS NULL AND id IS DISTINCT FROM p_except
      RETURNING 1
    )
    SELECT count(*)::integer FROM closed
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.revoke_device_sessions(p_device_id uuid, p_reason text, p_except uuid, p_now timestamp with time zone) IS 'Cierra las sesiones abiertas de un dispositivo salvo la indicada (nula = todas); devuelve cuántas. ADR-0026 §5.';

-- auth.revoke_session(p_session_id uuid, p_reason text, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.revoke_session(p_session_id uuid, p_reason text, p_now timestamp with time zone)
 RETURNS boolean
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    WITH closed AS (
      UPDATE public.sessions SET revoked_at = p_now, revoked_reason = p_reason
      WHERE id = p_session_id AND revoked_at IS NULL
      RETURNING 1
    )
    SELECT EXISTS (SELECT 1 FROM closed)
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.revoke_session(p_session_id uuid, p_reason text, p_now timestamp with time zone) IS 'Cierra una sesión con su motivo; verdadero si estaba abierta. Nada se borra. ADR-0026 §1.';

-- auth.revoke_user_pin_sessions(p_company_id uuid, p_user_id uuid, p_reason text, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.revoke_user_pin_sessions(p_company_id uuid, p_user_id uuid, p_reason text, p_now timestamp with time zone)
 RETURNS integer
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    WITH closed AS (
      UPDATE public.sessions SET revoked_at = p_now, revoked_reason = p_reason
      WHERE company_id = p_company_id AND user_id = p_user_id AND kind = 'pin' AND revoked_at IS NULL
      RETURNING 1
    )
    SELECT count(*)::integer FROM closed
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.revoke_user_pin_sessions(p_company_id uuid, p_user_id uuid, p_reason text, p_now timestamp with time zone) IS 'Cierra las sesiones de PIN abiertas de una persona en una empresa, en todos sus dispositivos; devuelve cuántas. Al cambiar o resetear su PIN. ADR-0026 §5.';

-- auth.revoke_user_sessions(p_user_id uuid, p_reason text, p_except uuid, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.revoke_user_sessions(p_user_id uuid, p_reason text, p_except uuid, p_now timestamp with time zone)
 RETURNS integer
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    WITH closed AS (
      UPDATE public.sessions SET revoked_at = p_now, revoked_reason = p_reason
      WHERE user_id = p_user_id AND revoked_at IS NULL AND id IS DISTINCT FROM p_except
      RETURNING 1
    )
    SELECT count(*)::integer FROM closed
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.revoke_user_sessions(p_user_id uuid, p_reason text, p_except uuid, p_now timestamp with time zone) IS 'Cierra todas las sesiones abiertas de una persona, salvo la indicada (nula = todas); devuelve cuántas. ADR-0026 §1.';

-- auth.session_by_id(p_session_id uuid)
CREATE OR REPLACE FUNCTION auth.session_by_id(p_session_id uuid)
 RETURNS TABLE(id uuid, kind text, user_id uuid, company_id uuid, created_at timestamp with time zone, last_used_at timestamp with time zone, idle_timeout interval, expires_at timestamp with time zone, revoked_at timestamp with time zone, user_archived boolean, device_id uuid, device_branch_id uuid, device_archived boolean, must_change_pin boolean, revoked_reason text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    SELECT s.id, s.kind, s.user_id, s.company_id, s.created_at, s.last_used_at, s.idle_timeout, s.expires_at,
           s.revoked_at, (u.archived_at IS NOT NULL), s.device_id, d.branch_id, (d.archived_at IS NOT NULL),
           s.must_change_pin, coalesce(s.revoked_reason, '')
    FROM public.sessions s
    JOIN public.users u ON u.id = s.user_id
    LEFT JOIN public.devices d ON d.id = s.device_id
    WHERE s.id = p_session_id
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.session_by_id(p_session_id uuid) IS 'La sesión con ese id (abierta o no), con las mismas columnas que session_by_token y por qué se cerró (vacío si sigue abierta). La usa el WebSocket para revisar que la sesión de una conexión siga abierta; Go decide si sirve. ADR-0034.';

-- auth.session_by_token(p_token_hash text)
CREATE OR REPLACE FUNCTION auth.session_by_token(p_token_hash text)
 RETURNS TABLE(id uuid, kind text, user_id uuid, company_id uuid, created_at timestamp with time zone, last_used_at timestamp with time zone, idle_timeout interval, expires_at timestamp with time zone, revoked_at timestamp with time zone, user_archived boolean, device_id uuid, device_branch_id uuid, device_archived boolean, must_change_pin boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    SELECT s.id, s.kind, s.user_id, s.company_id, s.created_at, s.last_used_at, s.idle_timeout, s.expires_at,
           s.revoked_at, (u.archived_at IS NOT NULL), s.device_id, d.branch_id, (d.archived_at IS NOT NULL),
           s.must_change_pin
    FROM public.sessions s
    JOIN public.users u ON u.id = s.user_id
    LEFT JOIN public.devices d ON d.id = s.device_id
    WHERE s.token_hash = p_token_hash
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.session_by_token(p_token_hash text) IS 'La sesión con esa huella de token (abierta o no), si su persona está archivada y, en las pin, su dispositivo, su sucursal y si se dio de baja; Go decide si sirve. ADR-0026 §1 y §5.';

-- auth.session_user_info(p_user_id uuid)
CREATE OR REPLACE FUNCTION auth.session_user_info(p_user_id uuid)
 RETURNS TABLE(id uuid, name text, email text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$ SELECT u.id, u.name, u.email FROM public.users u WHERE u.id = p_user_id AND u.archived_at IS NULL $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.session_user_info(p_user_id uuid) IS 'Nombre y correo de una persona activa, para la respuesta de la sesión. Vacío si está archivada.';

-- auth.set_password(p_user_id uuid, p_password_hash text, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.set_password(p_user_id uuid, p_password_hash text, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    INSERT INTO public.user_credentials AS c (user_id, password_hash, password_changed_at, created_at, updated_at)
    VALUES (p_user_id, p_password_hash, p_now, p_now, p_now)
    ON CONFLICT (user_id) DO UPDATE
      SET password_hash = excluded.password_hash, password_changed_at = p_now, updated_at = p_now
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.set_password(p_user_id uuid, p_password_hash text, p_now timestamp with time zone) IS 'Pone o cambia el hash argon2id de la contraseña de una persona. ADR-0026 §2.';

-- auth.set_pin(p_company_id uuid, p_user_id uuid, p_pin_hash text, p_temporary boolean, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.set_pin(p_company_id uuid, p_user_id uuid, p_pin_hash text, p_temporary boolean, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
  BEGIN
    -- Las funciones SECURITY DEFINER saltan el RLS: por eso la propia función revisa que la persona trabaje en esa
    -- empresa (las políticas de solo lectura de la 00007 dejan al dueño leer memberships y users).
    IF NOT EXISTS (
      SELECT 1 FROM public.memberships m JOIN public.users u ON u.id = m.user_id
      WHERE m.company_id = p_company_id AND m.user_id = p_user_id AND m.archived_at IS NULL AND u.archived_at IS NULL
    ) THEN
      RAISE EXCEPTION 'auth.set_pin: la persona no tiene una asignación activa en esa empresa'
        USING ERRCODE = 'check_violation';
    END IF;
    INSERT INTO public.staff_pins AS p
      (company_id, user_id, pin_hash, is_temporary, failed_count, locked_until, disabled_at, changed_at, created_at, updated_at)
    VALUES (p_company_id, p_user_id, p_pin_hash, p_temporary, 0, NULL, NULL, p_now, p_now, p_now)
    ON CONFLICT (company_id, user_id) DO UPDATE
      SET pin_hash = excluded.pin_hash, is_temporary = excluded.is_temporary, failed_count = 0, locked_until = NULL,
          disabled_at = NULL, changed_at = p_now, updated_at = p_now;
  END
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.set_pin(p_company_id uuid, p_user_id uuid, p_pin_hash text, p_temporary boolean, p_now timestamp with time zone) IS 'Pone o cambia el hash del PIN de una persona en una empresa (temporal o no) y pone en cero intentos y bloqueos. Falla si la persona no tiene una asignación activa en esa empresa. ADR-0026 §5.';

-- auth.touch_device(p_device_id uuid, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.touch_device(p_device_id uuid, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    UPDATE public.devices SET last_seen_at = p_now
    WHERE id = p_device_id AND (last_seen_at IS NULL OR last_seen_at < p_now)
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.touch_device(p_device_id uuid, p_now timestamp with time zone) IS 'Registra la última conexión de un dispositivo (vence a los 30 días sin conectarse). ADR-0026 §1.';

-- auth.touch_session(p_session_id uuid, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.touch_session(p_session_id uuid, p_now timestamp with time zone)
 RETURNS void
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    UPDATE public.sessions SET last_used_at = p_now
    WHERE id = p_session_id AND revoked_at IS NULL AND last_used_at < p_now
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.touch_session(p_session_id uuid, p_now timestamp with time zone) IS 'Registra el último uso de una sesión abierta (recorre la caducidad por inactividad). ADR-0026 §1.';

-- auth.use_realtime_ticket(p_token_hash text, p_now timestamp with time zone)
CREATE OR REPLACE FUNCTION auth.use_realtime_ticket(p_token_hash text, p_now timestamp with time zone)
 RETURNS TABLE(session_id uuid, company_id uuid, branch_id uuid, order_id uuid)
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    WITH used AS (
      DELETE FROM public.realtime_tickets t WHERE t.token_hash = p_token_hash AND t.expires_at > p_now
      RETURNING t.session_id, t.order_id
    )
    SELECT u.session_id, o.company_id, o.branch_id, u.order_id
    FROM used u LEFT JOIN public.orders o ON o.id = u.order_id
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.use_realtime_ticket(p_token_hash text, p_now timestamp with time zone) IS 'Gasta un boleto vigente y dice de qué sesión o de qué pedido es; ninguna fila si no existe, ya se usó o venció. ADR-0026 §12.';

-- auth.user_companies(p_user_id uuid)
CREATE OR REPLACE FUNCTION auth.user_companies(p_user_id uuid)
 RETURNS TABLE(company_id uuid, name text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$
    SELECT DISTINCT c.id, c.name
    FROM public.memberships m
    JOIN public.companies c ON c.id = m.company_id
    WHERE m.user_id = p_user_id AND m.archived_at IS NULL AND c.archived_at IS NULL
    ORDER BY c.name, c.id
  $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.user_companies(p_user_id uuid) IS 'Empresas activas donde la persona tiene una asignación activa (id y nombre), para elegir la de la sesión. ADR-0026 §3.';

-- auth.user_id_by_email(p_email text)
CREATE OR REPLACE FUNCTION auth.user_id_by_email(p_email text)
 RETURNS uuid
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$ SELECT u.id FROM public.users u WHERE lower(u.email) = lower(p_email) AND u.archived_at IS NULL $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION auth.user_id_by_email(p_email text) IS 'Id de la persona activa con ese correo (nulo si no hay). Solo para cmd/admin; ninguna ruta de la API la usa. ADR-0026 §2.';

-- public.current_company_id()
CREATE OR REPLACE FUNCTION public.current_company_id()
 RETURNS uuid
 LANGUAGE sql
 STABLE
AS $function$ SELECT nullif(current_setting('app.company_id', true), '')::uuid $function$;
-- La pueden ejecutar (además de su dueño): PUBLIC.
COMMENT ON FUNCTION public.current_company_id() IS 'Empresa declarada en la transacción actual (app.company_id, con set_config local). Nula si no se declaró: las políticas de RLS no devuelven filas. ADR-0011.';

-- public.open_branch_company(p_branch_id uuid)
CREATE OR REPLACE FUNCTION public.open_branch_company(p_branch_id uuid)
 RETURNS uuid
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$ SELECT b.company_id FROM public.branches b WHERE b.id = p_branch_id AND b.archived_at IS NULL $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION public.open_branch_company(p_branch_id uuid) IS 'Empresa de una sucursal que existe y no está archivada; nulo si no. Para las rutas públicas del menú (sesión 1.3.2), que no tienen sesión de la que salga la empresa.';

-- public.open_storefront(p_slug text)
CREATE OR REPLACE FUNCTION public.open_storefront(p_slug text)
 RETURNS TABLE(company_id uuid, branch_id uuid)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$ SELECT b.company_id, b.id FROM public.branches b WHERE b.slug = lower(p_slug) AND b.archived_at IS NULL $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION public.open_storefront(p_slug text) IS 'Empresa y sucursal de una dirección pública (sin importar mayúsculas), si la sucursal no está archivada; ninguna fila si no. Para la página de pedidos (ADR-0029), que no tiene sesión de la que salga la empresa.';

-- public.open_tracking(p_token_hash text)
CREATE OR REPLACE FUNCTION public.open_tracking(p_token_hash text)
 RETURNS TABLE(company_id uuid, branch_id uuid, order_id uuid)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public', 'pg_temp'
AS $function$ SELECT o.company_id, o.branch_id, o.id FROM public.orders o WHERE o.tracking_token_hash = p_token_hash::char(64) $function$;
-- La pueden ejecutar (además de su dueño): umami_app.
COMMENT ON FUNCTION public.open_tracking(p_token_hash text) IS 'Empresa, sucursal y orden de la huella de un enlace de seguimiento; ninguna fila si no existe. Que el enlace siga vigente lo decide Go. Para la página de seguimiento (ADR-0033), que no tiene sesión de la que salga la empresa.';

-- ==================================================================================================
-- Vistas
-- Ninguna.

-- ==================================================================================================
-- Triggers
-- Ninguno.

-- ==================================================================================================
-- Tipos propios y secuencias
-- secuencia public.tax_rates_id_seq
