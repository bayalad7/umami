-- Dispositivos emparejados y PIN del personal (ADR-0026 §5, CU-023; sesión 1.2.3). Modelo:
-- docs/src/conceptos/modelo-de-datos.md §Autenticación.
--
-- Cómo funciona:
--   - staff_pins guarda el PIN de cada persona en cada empresa (hash argon2id), si es temporal y sus intentos
--     fallidos. Tiene RLS por empresa: umami_app puede LEER todas sus columnas menos pin_hash (permisos por columna),
--     para mostrar en el dispositivo quién está bloqueado; el hash y todas las escrituras van por funciones de auth.
--   - device_pairing_codes guarda los códigos de emparejamiento (solo su huella). Se canjean antes de saber la
--     empresa, así que es como las tablas de la 00007: RLS forzado con política solo para umami_owner.
--   - devices gana el contador de PIN fallidos por ventana (20 en 15 minutos pausan el dispositivo) y una llave
--     única (company_id, id) para que sessions apunte a su dispositivo con llave compuesta (ADR-0023 §1).
--   - sessions gana device_id (las sesiones pin) y auth_events también; se agregan motivos de cierre y tipos de
--     evento.
--   - Las funciones de auth nuevas siguen las reglas de la 00007: una sentencia, SECURITY DEFINER, search_path con
--     pg_temp al final, nombres de tabla con su esquema; la lógica (bloqueos, caducidades) está en Go.

-- +goose Up

-- ---------------------------------------------------------------------------------------------------------------
-- devices
-- ---------------------------------------------------------------------------------------------------------------
ALTER TABLE devices ADD CONSTRAINT devices_company_id_id_key UNIQUE (company_id, id);
ALTER TABLE devices
  ADD COLUMN pin_failures_window_start timestamptz NULL,
  ADD COLUMN pin_failures_count integer NOT NULL DEFAULT 0 CHECK (pin_failures_count >= 0),
  ADD COLUMN paused_until timestamptz NULL;
COMMENT ON COLUMN devices.pin_failures_window_start IS 'Cuándo empezó la ventana actual de PIN fallidos en este dispositivo (UTC); nula si no hay. La ventana dura 15 minutos (ADR-0026 §5).';
COMMENT ON COLUMN devices.pin_failures_count IS 'PIN fallidos en la ventana actual, sumando a todas las personas. A los 20 se pausa el dispositivo.';
COMMENT ON COLUMN devices.paused_until IS 'Hasta cuándo el dispositivo no acepta PIN (UTC) por demasiados fallidos; nula si no está pausado.';

-- Las funciones de auth leen el dispositivo por su token y lo actualizan (emparejar, contar fallidos) antes de saber
-- la empresa. El RLS forzado de devices también aplica a su dueño: esta política es solo para umami_owner.
CREATE POLICY auth_functions_write ON devices TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON POLICY auth_functions_write ON devices IS
  'Lectura y escritura para umami_owner: las funciones de auth reconocen el dispositivo por su token, lo emparejan y cuentan sus PIN fallidos (ADR-0026 §5).';

-- ---------------------------------------------------------------------------------------------------------------
-- staff_pins
-- ---------------------------------------------------------------------------------------------------------------
CREATE TABLE staff_pins (
  company_id uuid NOT NULL REFERENCES companies (id),
  user_id uuid NOT NULL REFERENCES users (id),
  pin_hash text NOT NULL CHECK (pin_hash LIKE '$argon2id$%'),
  is_temporary boolean NOT NULL,
  failed_count integer NOT NULL DEFAULT 0 CHECK (failed_count >= 0),
  locked_until timestamptz NULL,
  disabled_at timestamptz NULL,
  changed_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (company_id, user_id)
);

COMMENT ON TABLE staff_pins IS
  'PIN de una persona en una empresa (CU-023, ADR-0026 §5): sirve en todas las sucursales de la empresa donde tenga asignación activa. RLS por empresa; umami_app lee todo menos pin_hash; el hash y las escrituras van por las funciones de auth.';
COMMENT ON COLUMN staff_pins.company_id IS 'Empresa del PIN (companies.id).';
COMMENT ON COLUMN staff_pins.user_id IS 'La persona (users.id).';
COMMENT ON COLUMN staff_pins.pin_hash IS 'Hash argon2id del PIN en formato PHC; nunca el PIN. La API no lo puede leer (permisos por columna).';
COMMENT ON COLUMN staff_pins.is_temporary IS 'Verdadero si lo puso el administrador: la persona tiene que cambiarlo al entrar (PIN_CHANGE_REQUIRED).';
COMMENT ON COLUMN staff_pins.failed_count IS 'PIN fallidos seguidos desde el último acierto. A los 5 se bloquea y a los 10 se deshabilita.';
COMMENT ON COLUMN staff_pins.locked_until IS 'Hasta cuándo no se acepta el PIN (UTC); nula si no está bloqueado. 5 minutos al quinto fallido, el doble en cada uno más.';
COMMENT ON COLUMN staff_pins.disabled_at IS 'Cuándo se deshabilitó por 10 fallidos seguidos (UTC); nula si sirve. Solo un PIN temporal nuevo del administrador lo habilita.';
COMMENT ON COLUMN staff_pins.changed_at IS 'Cuándo se puso el PIN actual (UTC).';
COMMENT ON COLUMN staff_pins.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN staff_pins.updated_at IS 'Última modificación de la fila (UTC).';

ALTER TABLE staff_pins ENABLE ROW LEVEL SECURITY;
ALTER TABLE staff_pins FORCE ROW LEVEL SECURITY;
CREATE POLICY company_isolation ON staff_pins FOR SELECT
  USING (company_id = current_company_id());
COMMENT ON POLICY company_isolation ON staff_pins IS
  'Lectura de los PIN de la empresa declarada (sin pin_hash, por los permisos por columna). Sin empresa, ninguno.';
CREATE POLICY auth_functions_only ON staff_pins TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON POLICY auth_functions_only ON staff_pins IS
  'Lectura y escritura para umami_owner, es decir, las funciones de auth. La API no escribe esta tabla.';
-- Permisos por columna: la API lee todo MENOS pin_hash.
GRANT SELECT (company_id, user_id, is_temporary, failed_count, locked_until, disabled_at, changed_at, created_at, updated_at)
  ON staff_pins TO umami_app;

-- ---------------------------------------------------------------------------------------------------------------
-- device_pairing_codes
-- ---------------------------------------------------------------------------------------------------------------
CREATE TABLE device_pairing_codes (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  company_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  device_id uuid NOT NULL,
  code_hash text NOT NULL UNIQUE CHECK (code_hash ~ '^[0-9a-f]{64}$'),
  expires_at timestamptz NOT NULL,
  used_at timestamptz NULL,
  created_at timestamptz NOT NULL,
  FOREIGN KEY (company_id, branch_id, device_id) REFERENCES devices (company_id, branch_id, id)
);

COMMENT ON TABLE device_pairing_codes IS
  'Códigos de emparejamiento de un solo uso (10 minutos, ADR-0026 §5). Solo su huella. RLS forzado con política solo para umami_owner: se canjean antes de saber la empresa, por las funciones de auth.';
COMMENT ON COLUMN device_pairing_codes.id IS 'Identificador del código (UUIDv7).';
COMMENT ON COLUMN device_pairing_codes.company_id IS 'Empresa del dispositivo (companies.id).';
COMMENT ON COLUMN device_pairing_codes.branch_id IS 'Sucursal del dispositivo (branches.id).';
COMMENT ON COLUMN device_pairing_codes.device_id IS 'El dispositivo que se empareja con este código (devices.id).';
COMMENT ON COLUMN device_pairing_codes.code_hash IS 'Huella SHA-256 (hexadecimal) del código normalizado (mayúsculas, sin guion); nunca el código.';
COMMENT ON COLUMN device_pairing_codes.expires_at IS 'Hasta cuándo sirve (UTC): 10 minutos después de emitirse, o antes si se emitió otro para el mismo dispositivo.';
COMMENT ON COLUMN device_pairing_codes.used_at IS 'Cuándo se canjeó (UTC); nula si no se ha usado. Un código sirve una sola vez.';
COMMENT ON COLUMN device_pairing_codes.created_at IS 'Cuándo se emitió (UTC).';

ALTER TABLE device_pairing_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE device_pairing_codes FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON device_pairing_codes TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON POLICY auth_functions_only ON device_pairing_codes IS
  'Solo umami_owner, es decir, las funciones de auth. La API no tiene permisos.';

-- ---------------------------------------------------------------------------------------------------------------
-- sessions y auth_events
-- ---------------------------------------------------------------------------------------------------------------
ALTER TABLE sessions ADD COLUMN device_id uuid NULL;
ALTER TABLE sessions ADD COLUMN must_change_pin boolean NOT NULL DEFAULT false;
COMMENT ON COLUMN sessions.must_change_pin IS 'Verdadero en una sesión pin abierta con un PIN temporal: toda ruta responde PIN_CHANGE_REQUIRED hasta cambiarlo. Al cambiarlo se emite otra sesión sin la marca.';
ALTER TABLE sessions ADD CONSTRAINT sessions_device_fkey FOREIGN KEY (company_id, device_id) REFERENCES devices (company_id, id);
ALTER TABLE sessions ADD CONSTRAINT sessions_pin_has_device CHECK ((kind = 'pin') = (device_id IS NOT NULL));
CREATE INDEX sessions_device_id_idx ON sessions (device_id) WHERE revoked_at IS NULL;
COMMENT ON COLUMN sessions.device_id IS 'En una sesión pin, el dispositivo al que está atada (devices.id, de la misma empresa); nula en las demás.';

ALTER TABLE sessions DROP CONSTRAINT sessions_revoked_reason_check;
ALTER TABLE sessions ADD CONSTRAINT sessions_revoked_reason_check CHECK (revoked_reason IN (
  'logged_out', 'logged_out_everywhere', 'password_changed', 'company_changed', 'access_removed',
  'device_revoked', 'replaced_on_device', 'pin_changed'
));
COMMENT ON COLUMN sessions.revoked_reason IS 'Por qué se cerró: logged_out, logged_out_everywhere, password_changed, company_changed (se emitió otra), access_removed, device_revoked (se dio de baja o se volvió a emparejar el dispositivo), replaced_on_device (otra persona entró en el mismo dispositivo) o pin_changed.';

ALTER TABLE auth_events ADD COLUMN device_id uuid NULL;
ALTER TABLE auth_events ADD CONSTRAINT auth_events_device_fkey FOREIGN KEY (company_id, device_id) REFERENCES devices (company_id, id);
COMMENT ON COLUMN auth_events.device_id IS 'El dispositivo donde pasó (devices.id, de la misma empresa); nulo si no fue en un dispositivo emparejado.';

ALTER TABLE auth_events DROP CONSTRAINT auth_events_kind_check;
ALTER TABLE auth_events ADD CONSTRAINT auth_events_kind_check CHECK (kind IN (
  'login_succeeded', 'login_failed', 'login_locked', 'logged_out', 'logged_out_everywhere',
  'company_selected', 'password_changed', 'password_reset_by_admin',
  'pin_succeeded', 'pin_failed', 'pin_locked', 'pin_disabled', 'pin_changed', 'pin_reset_by_admin',
  'device_paired', 'device_revoked', 'staff_created'
));
COMMENT ON COLUMN auth_events.kind IS 'Qué pasó: inicio de sesión (login_*), cierres (logged_out*), company_selected, contraseña (password_*), PIN (pin_*), dispositivos (device_paired, device_revoked) o staff_created.';

-- ---------------------------------------------------------------------------------------------------------------
-- Funciones de auth
-- ---------------------------------------------------------------------------------------------------------------

-- create_session y session_by_token se reemplazan para incluir el dispositivo; record_auth_event también.
DROP FUNCTION auth.create_session(text, text, uuid, uuid, interval, timestamptz, timestamptz, inet, text);
CREATE FUNCTION auth.create_session(
  p_token_hash text, p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_must_change_pin boolean,
  p_idle_timeout interval, p_expires_at timestamptz, p_now timestamptz, p_ip inet, p_user_agent text
)
  RETURNS uuid
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    INSERT INTO public.sessions
      (token_hash, kind, user_id, company_id, device_id, must_change_pin, created_at, last_used_at, idle_timeout,
       expires_at, ip, user_agent)
    VALUES
      (p_token_hash, p_kind, p_user_id, p_company_id, p_device_id, p_must_change_pin, p_now, p_now, p_idle_timeout,
       p_expires_at, p_ip, p_user_agent)
    RETURNING id
  $$;
COMMENT ON FUNCTION auth.create_session(text, text, uuid, uuid, uuid, boolean, interval, timestamptz, timestamptz, inet, text) IS
  'Guarda una sesión con la huella de su token (y su dispositivo, en las pin) y devuelve su id. Las caducidades y la empresa las decide Go. ADR-0026 §1 y §5.';

DROP FUNCTION auth.session_by_token(text);
CREATE FUNCTION auth.session_by_token(p_token_hash text)
  RETURNS TABLE (
    id uuid, kind text, user_id uuid, company_id uuid, created_at timestamptz, last_used_at timestamptz,
    idle_timeout interval, expires_at timestamptz, revoked_at timestamptz, user_archived boolean,
    device_id uuid, device_branch_id uuid, device_archived boolean, must_change_pin boolean
  )
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    SELECT s.id, s.kind, s.user_id, s.company_id, s.created_at, s.last_used_at, s.idle_timeout, s.expires_at,
           s.revoked_at, (u.archived_at IS NOT NULL), s.device_id, d.branch_id, (d.archived_at IS NOT NULL),
           s.must_change_pin
    FROM public.sessions s
    JOIN public.users u ON u.id = s.user_id
    LEFT JOIN public.devices d ON d.id = s.device_id
    WHERE s.token_hash = p_token_hash
  $$;
COMMENT ON FUNCTION auth.session_by_token(text) IS
  'La sesión con esa huella de token (abierta o no), si su persona está archivada y, en las pin, su dispositivo, su sucursal y si se dio de baja; Go decide si sirve. ADR-0026 §1 y §5.';

DROP FUNCTION auth.record_auth_event(text, uuid, uuid, text, inet, text, timestamptz);
CREATE FUNCTION auth.record_auth_event(
  p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_email_hash text, p_ip inet, p_user_agent text,
  p_now timestamptz
)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    INSERT INTO public.auth_events (kind, user_id, company_id, device_id, email_hash, ip, user_agent, created_at)
    VALUES (p_kind, p_user_id, p_company_id, p_device_id, p_email_hash, p_ip, p_user_agent, p_now)
  $$;
COMMENT ON FUNCTION auth.record_auth_event(text, uuid, uuid, uuid, text, inet, text, timestamptz) IS
  'Agrega un evento al registro de accesos (sin contraseñas, PIN ni tokens), con el dispositivo si lo hubo. ADR-0026 §10.';

-- device_by_token: el dispositivo con esa huella de token, para el middleware de dispositivos (antes de saber la
-- empresa). Devuelve también los dados de baja: Go decide.
CREATE FUNCTION auth.device_by_token(p_token_hash text)
  RETURNS TABLE (
    id uuid, company_id uuid, branch_id uuid, name text, kind text, last_seen_at timestamptz,
    archived_at timestamptz, paused_until timestamptz
  )
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    SELECT d.id, d.company_id, d.branch_id, d.name, d.kind, d.last_seen_at, d.archived_at, d.paused_until
    FROM public.devices d WHERE d.token_hash = p_token_hash
  $$;
COMMENT ON FUNCTION auth.device_by_token(text) IS
  'El dispositivo con esa huella de token (activo o no), con su empresa, sucursal, tipo y pausa; Go decide si sirve. ADR-0026 §5.';

-- touch_device: registra que el dispositivo se conectó. Go decide cuándo (como mucho una vez por minuto).
CREATE FUNCTION auth.touch_device(p_device_id uuid, p_now timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    UPDATE public.devices SET last_seen_at = p_now
    WHERE id = p_device_id AND (last_seen_at IS NULL OR last_seen_at < p_now)
  $$;
COMMENT ON FUNCTION auth.touch_device(uuid, timestamptz) IS
  'Registra la última conexión de un dispositivo (vence a los 30 días sin conectarse). ADR-0026 §1.';

-- create_pairing_code: guarda un código nuevo para el dispositivo y vence los anteriores que no se usaron.
CREATE FUNCTION auth.create_pairing_code(
  p_company_id uuid, p_branch_id uuid, p_device_id uuid, p_code_hash text, p_expires_at timestamptz, p_now timestamptz
)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    WITH superseded AS (
      UPDATE public.device_pairing_codes SET expires_at = p_now
      WHERE device_id = p_device_id AND used_at IS NULL AND expires_at > p_now
    )
    INSERT INTO public.device_pairing_codes (company_id, branch_id, device_id, code_hash, expires_at, created_at)
    VALUES (p_company_id, p_branch_id, p_device_id, p_code_hash, p_expires_at, p_now)
  $$;
COMMENT ON FUNCTION auth.create_pairing_code(uuid, uuid, uuid, text, timestamptz, timestamptz) IS
  'Guarda la huella de un código de emparejamiento nuevo y vence los anteriores del mismo dispositivo que no se usaron. ADR-0026 §5.';

-- redeem_pairing_code: canjea un código vigente y sin usar, en una sola sentencia: lo marca usado, le pone al
-- dispositivo el token nuevo (el anterior deja de servir) y cierra las sesiones del dispositivo. Devuelve el
-- dispositivo, o nada si el código no sirve (o el dispositivo se dio de baja).
CREATE FUNCTION auth.redeem_pairing_code(p_code_hash text, p_token_hash text, p_now timestamptz)
  RETURNS TABLE (device_id uuid, company_id uuid, branch_id uuid)
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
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
  $$;
COMMENT ON FUNCTION auth.redeem_pairing_code(text, text, timestamptz) IS
  'Canjea un código de emparejamiento vigente: lo marca usado, pone el token nuevo al dispositivo y cierra sus sesiones. Vacío si el código no sirve. ADR-0026 §5.';

-- revoke_device_sessions: cierra las sesiones abiertas de un dispositivo, salvo p_except; devuelve cuántas.
CREATE FUNCTION auth.revoke_device_sessions(p_device_id uuid, p_reason text, p_except uuid, p_now timestamptz)
  RETURNS integer
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    WITH closed AS (
      UPDATE public.sessions SET revoked_at = p_now, revoked_reason = p_reason
      WHERE device_id = p_device_id AND revoked_at IS NULL AND id IS DISTINCT FROM p_except
      RETURNING 1
    )
    SELECT count(*)::integer FROM closed
  $$;
COMMENT ON FUNCTION auth.revoke_device_sessions(uuid, text, uuid, timestamptz) IS
  'Cierra las sesiones abiertas de un dispositivo salvo la indicada (nula = todas); devuelve cuántas. ADR-0026 §5.';

-- record_device_pin_failure: suma un PIN fallido al dispositivo en su ventana; si la ventana ya pasó, empieza otra.
-- Devuelve cuántos lleva la ventana actual.
CREATE FUNCTION auth.record_device_pin_failure(p_device_id uuid, p_window interval, p_now timestamptz)
  RETURNS integer
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    UPDATE public.devices SET
      pin_failures_count = CASE WHEN pin_failures_window_start IS NULL OR pin_failures_window_start <= p_now - p_window
                                THEN 1 ELSE pin_failures_count + 1 END,
      pin_failures_window_start = CASE WHEN pin_failures_window_start IS NULL OR pin_failures_window_start <= p_now - p_window
                                       THEN p_now ELSE pin_failures_window_start END
    WHERE id = p_device_id
    RETURNING pin_failures_count
  $$;
COMMENT ON FUNCTION auth.record_device_pin_failure(uuid, interval, timestamptz) IS
  'Suma un PIN fallido al dispositivo en su ventana (la reinicia si ya pasó) y devuelve el total de la ventana. ADR-0026 §5.';

-- pause_device: el dispositivo no acepta PIN hasta p_until.
CREATE FUNCTION auth.pause_device(p_device_id uuid, p_until timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$ UPDATE public.devices SET paused_until = p_until WHERE id = p_device_id $$;
COMMENT ON FUNCTION auth.pause_device(uuid, timestamptz) IS
  'Pausa los PIN de un dispositivo hasta la hora indicada (20 fallidos en 15 minutos). ADR-0026 §5.';

-- pin_state: el PIN de una persona en una empresa (con su hash) y su estado. Vacío si no tiene.
CREATE FUNCTION auth.pin_state(p_company_id uuid, p_user_id uuid)
  RETURNS TABLE (pin_hash text, is_temporary boolean, failed_count integer, locked_until timestamptz, disabled_at timestamptz)
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    SELECT p.pin_hash, p.is_temporary, p.failed_count, p.locked_until, p.disabled_at
    FROM public.staff_pins p WHERE p.company_id = p_company_id AND p.user_id = p_user_id
  $$;
COMMENT ON FUNCTION auth.pin_state(uuid, uuid) IS
  'Hash y estado del PIN de una persona en una empresa (temporal, fallidos, bloqueo, deshabilitado); vacío si no tiene. ADR-0026 §5.';

-- set_pin: pone o cambia el PIN (el hash ya lo calculó Go) y pone en cero intentos, bloqueo y deshabilitado.
CREATE FUNCTION auth.set_pin(p_company_id uuid, p_user_id uuid, p_pin_hash text, p_temporary boolean, p_now timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    INSERT INTO public.staff_pins AS p
      (company_id, user_id, pin_hash, is_temporary, failed_count, locked_until, disabled_at, changed_at, created_at, updated_at)
    VALUES (p_company_id, p_user_id, p_pin_hash, p_temporary, 0, NULL, NULL, p_now, p_now, p_now)
    ON CONFLICT (company_id, user_id) DO UPDATE
      SET pin_hash = excluded.pin_hash, is_temporary = excluded.is_temporary, failed_count = 0, locked_until = NULL,
          disabled_at = NULL, changed_at = p_now, updated_at = p_now
  $$;
COMMENT ON FUNCTION auth.set_pin(uuid, uuid, text, boolean, timestamptz) IS
  'Pone o cambia el hash del PIN de una persona en una empresa (temporal o no) y pone en cero intentos y bloqueos. ADR-0026 §5.';

-- record_pin_failure: suma un PIN fallido seguido y devuelve el total. Es atómica.
CREATE FUNCTION auth.record_pin_failure(p_company_id uuid, p_user_id uuid, p_now timestamptz)
  RETURNS integer
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    UPDATE public.staff_pins SET failed_count = failed_count + 1, updated_at = p_now
    WHERE company_id = p_company_id AND user_id = p_user_id
    RETURNING failed_count
  $$;
COMMENT ON FUNCTION auth.record_pin_failure(uuid, uuid, timestamptz) IS
  'Suma un PIN fallido seguido a la persona y devuelve el total. ADR-0026 §5.';

-- lock_pin: bloquea el PIN hasta p_until; disable_pin: lo deshabilita (10 fallidos).
CREATE FUNCTION auth.lock_pin(p_company_id uuid, p_user_id uuid, p_until timestamptz, p_now timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    UPDATE public.staff_pins SET locked_until = p_until, updated_at = p_now
    WHERE company_id = p_company_id AND user_id = p_user_id
  $$;
COMMENT ON FUNCTION auth.lock_pin(uuid, uuid, timestamptz, timestamptz) IS
  'Bloquea el PIN de una persona hasta la hora indicada. ADR-0026 §5.';

CREATE FUNCTION auth.disable_pin(p_company_id uuid, p_user_id uuid, p_now timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    UPDATE public.staff_pins SET disabled_at = p_now, updated_at = p_now
    WHERE company_id = p_company_id AND user_id = p_user_id AND disabled_at IS NULL
  $$;
COMMENT ON FUNCTION auth.disable_pin(uuid, uuid, timestamptz) IS
  'Deshabilita el PIN de una persona (10 fallidos seguidos); solo un PIN temporal nuevo lo habilita. ADR-0026 §5.';

-- reset_pin_failures: un acierto pone en cero los fallidos y quita el bloqueo.
CREATE FUNCTION auth.reset_pin_failures(p_company_id uuid, p_user_id uuid, p_now timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    UPDATE public.staff_pins SET failed_count = 0, locked_until = NULL, updated_at = p_now
    WHERE company_id = p_company_id AND user_id = p_user_id
  $$;
COMMENT ON FUNCTION auth.reset_pin_failures(uuid, uuid, timestamptz) IS
  'Pone en cero los PIN fallidos de una persona y quita su bloqueo (tras un acierto). ADR-0026 §5.';

REVOKE ALL ON ALL FUNCTIONS IN SCHEMA auth FROM PUBLIC;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA auth TO umami_app;

-- +goose Down
DROP FUNCTION auth.reset_pin_failures(uuid, uuid, timestamptz);
DROP FUNCTION auth.disable_pin(uuid, uuid, timestamptz);
DROP FUNCTION auth.lock_pin(uuid, uuid, timestamptz, timestamptz);
DROP FUNCTION auth.record_pin_failure(uuid, uuid, timestamptz);
DROP FUNCTION auth.set_pin(uuid, uuid, text, boolean, timestamptz);
DROP FUNCTION auth.pin_state(uuid, uuid);
DROP FUNCTION auth.pause_device(uuid, timestamptz);
DROP FUNCTION auth.record_device_pin_failure(uuid, interval, timestamptz);
DROP FUNCTION auth.revoke_device_sessions(uuid, text, uuid, timestamptz);
DROP FUNCTION auth.redeem_pairing_code(text, text, timestamptz);
DROP FUNCTION auth.create_pairing_code(uuid, uuid, uuid, text, timestamptz, timestamptz);
DROP FUNCTION auth.touch_device(uuid, timestamptz);
DROP FUNCTION auth.device_by_token(text);

-- Las versiones de la 00007 (sin dispositivo).
DROP FUNCTION auth.record_auth_event(text, uuid, uuid, uuid, text, inet, text, timestamptz);
CREATE FUNCTION auth.record_auth_event(
  p_kind text, p_user_id uuid, p_company_id uuid, p_email_hash text, p_ip inet, p_user_agent text, p_now timestamptz
)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    INSERT INTO public.auth_events (kind, user_id, company_id, email_hash, ip, user_agent, created_at)
    VALUES (p_kind, p_user_id, p_company_id, p_email_hash, p_ip, p_user_agent, p_now)
  $$;
COMMENT ON FUNCTION auth.record_auth_event(text, uuid, uuid, text, inet, text, timestamptz) IS
  'Agrega un evento al registro de accesos (sin contraseñas ni tokens). ADR-0026 §10.';

DROP FUNCTION auth.session_by_token(text);
CREATE FUNCTION auth.session_by_token(p_token_hash text)
  RETURNS TABLE (
    id uuid, kind text, user_id uuid, company_id uuid, created_at timestamptz, last_used_at timestamptz,
    idle_timeout interval, expires_at timestamptz, revoked_at timestamptz, user_archived boolean
  )
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    SELECT s.id, s.kind, s.user_id, s.company_id, s.created_at, s.last_used_at, s.idle_timeout, s.expires_at,
           s.revoked_at, (u.archived_at IS NOT NULL)
    FROM public.sessions s
    JOIN public.users u ON u.id = s.user_id
    WHERE s.token_hash = p_token_hash
  $$;
COMMENT ON FUNCTION auth.session_by_token(text) IS
  'La sesión con esa huella de token (abierta o no) y si su persona está archivada; Go decide si sirve. ADR-0026 §1.';

DROP FUNCTION auth.create_session(text, text, uuid, uuid, uuid, boolean, interval, timestamptz, timestamptz, inet, text);
CREATE FUNCTION auth.create_session(
  p_token_hash text, p_kind text, p_user_id uuid, p_company_id uuid,
  p_idle_timeout interval, p_expires_at timestamptz, p_now timestamptz, p_ip inet, p_user_agent text
)
  RETURNS uuid
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    INSERT INTO public.sessions
      (token_hash, kind, user_id, company_id, created_at, last_used_at, idle_timeout, expires_at, ip, user_agent)
    VALUES
      (p_token_hash, p_kind, p_user_id, p_company_id, p_now, p_now, p_idle_timeout, p_expires_at, p_ip, p_user_agent)
    RETURNING id
  $$;
COMMENT ON FUNCTION auth.create_session(text, text, uuid, uuid, interval, timestamptz, timestamptz, inet, text) IS
  'Guarda una sesión con la huella de su token y devuelve su id. Las caducidades y la empresa las decide Go. ADR-0026 §1.';
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA auth FROM PUBLIC;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA auth TO umami_app;

ALTER TABLE auth_events DROP CONSTRAINT auth_events_kind_check;
ALTER TABLE auth_events ADD CONSTRAINT auth_events_kind_check CHECK (kind IN (
  'login_succeeded', 'login_failed', 'login_locked', 'logged_out', 'logged_out_everywhere',
  'company_selected', 'password_changed', 'password_reset_by_admin'
));
ALTER TABLE auth_events DROP COLUMN device_id;
ALTER TABLE sessions DROP CONSTRAINT sessions_revoked_reason_check;
ALTER TABLE sessions ADD CONSTRAINT sessions_revoked_reason_check CHECK (revoked_reason IN (
  'logged_out', 'logged_out_everywhere', 'password_changed', 'company_changed', 'access_removed'
));
ALTER TABLE sessions DROP CONSTRAINT sessions_pin_has_device;
ALTER TABLE sessions DROP COLUMN must_change_pin;
ALTER TABLE sessions DROP COLUMN device_id;
DROP TABLE device_pairing_codes;
DROP TABLE staff_pins;
DROP POLICY auth_functions_write ON devices;
ALTER TABLE devices DROP COLUMN paused_until, DROP COLUMN pin_failures_count, DROP COLUMN pin_failures_window_start;
ALTER TABLE devices DROP CONSTRAINT devices_company_id_id_key;
