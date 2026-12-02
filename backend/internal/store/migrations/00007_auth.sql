-- Autenticación con contraseña: credenciales, sesiones, intentos fallidos y registro de accesos, y el esquema
-- `auth` con las funciones que se usan ANTES de saber la empresa (ADR-0026 §1 a §3 y §9 a §10; ADR-0011, «La
-- puerta antes de saber la empresa»). Modelo: docs/src/conceptos/modelo-de-datos.md §Autenticación.
--
-- Cómo funciona: las cuatro tablas viven en public, con RLS forzado y UNA política, solo para umami_owner;
-- umami_app no tiene ningún permiso sobre ellas. La API las toca únicamente a través de las funciones del
-- esquema auth, que son SECURITY DEFINER: corren con los permisos de su dueño (umami_owner), hacen una sola
-- cosa y devuelven lo mínimo. La lógica (comparar el hash, decidir caducidades y bloqueos) está en Go
-- (internal/auth, ADR-0004); cada función es una sola sentencia.
--
-- Por qué así: al iniciar sesión todavía no hay empresa declarada y users tiene RLS por asignación, así que una
-- consulta normal no encontraría a nadie. Apagar RLS o dar BYPASSRLS a un rol expondría todo; una función por
-- necesidad expone solo lo que esa necesidad pide. Se comprobó el 2026-12-02 en una base desechable que una
-- función así lee la tabla y umami_app no, ni con un GRANT puesto por error.
--
-- Las tablas de los dispositivos, el PIN, las invitaciones y las autorizaciones llegan en la 1.2.3.

-- +goose Up

-- El esquema de las funciones. Es de umami_owner (lo crea la migración); umami_app solo puede USARLO (llamar a
-- las funciones a las que se le dé EXECUTE), no crear nada en él. Para crear un esquema, umami_owner necesita
-- CREATE sobre la base: lo da bootstrap/roles.sql desde la 1.2.2.
CREATE SCHEMA auth;
COMMENT ON SCHEMA auth IS
  'Funciones SECURITY DEFINER de la autenticación: la única puerta para leer credenciales y sesiones antes de saber la empresa (ADR-0026, ADR-0011). Cada función hace una sola cosa; la lógica está en Go.';
GRANT USAGE ON SCHEMA auth TO umami_app;

-- ---------------------------------------------------------------------------------------------------------------
-- Tablas
-- ---------------------------------------------------------------------------------------------------------------

CREATE TABLE user_credentials (
  user_id uuid PRIMARY KEY REFERENCES users (id),
  -- Formato PHC de argon2id: $argon2id$v=19$m=19456,t=2,p=1$<sal>$<hash>. Go lo arma y lo revisa; aquí solo se
  -- exige que sea argon2id, para que nunca se guarde una contraseña en claro por error.
  password_hash text NOT NULL CHECK (password_hash LIKE '$argon2id$%'),
  password_changed_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

COMMENT ON TABLE user_credentials IS
  'Contraseña de una persona (argon2id). Es de la persona, no de una empresa: no lleva company_id. RLS forzado solo para umami_owner; la API no tiene permisos y la toca por las funciones de auth (ADR-0026 §2 y §3).';
COMMENT ON COLUMN user_credentials.user_id IS 'La persona (users.id). Una fila por persona con contraseña; el personal que solo entra con PIN no tiene.';
COMMENT ON COLUMN user_credentials.password_hash IS 'Hash argon2id en formato PHC ($argon2id$v=19$m=…,t=…,p=…$sal$hash). Nunca la contraseña en claro.';
COMMENT ON COLUMN user_credentials.password_changed_at IS 'Cuándo se puso la contraseña actual (UTC).';
COMMENT ON COLUMN user_credentials.created_at IS 'Cuándo se creó la fila (UTC).';
COMMENT ON COLUMN user_credentials.updated_at IS 'Última modificación de la fila (UTC).';

CREATE TABLE sessions (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  -- Huella SHA-256 del token en hexadecimal (64 caracteres). El token (ums_…) solo lo tiene quien inició sesión.
  token_hash text NOT NULL UNIQUE CHECK (token_hash ~ '^[0-9a-f]{64}$'),
  kind text NOT NULL CHECK (kind IN ('password', 'pin', 'customer')),
  user_id uuid NOT NULL REFERENCES users (id),
  company_id uuid NULL REFERENCES companies (id),
  created_at timestamptz NOT NULL,
  last_used_at timestamptz NOT NULL,
  idle_timeout interval NULL CHECK (idle_timeout > interval '0'),
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz NULL,
  revoked_reason text NULL CHECK (revoked_reason IN (
    'logged_out', 'logged_out_everywhere', 'password_changed', 'company_changed', 'access_removed'
  )),
  ip inet NULL,
  user_agent text NULL CHECK (length(user_agent) <= 512),
  CHECK (expires_at > created_at),
  -- Una sesión cerrada siempre dice por qué.
  CHECK ((revoked_at IS NULL) = (revoked_reason IS NULL))
);

-- Las sesiones de una persona, para «cerrar sesión en todos lados».
CREATE INDEX sessions_user_id_idx ON sessions (user_id) WHERE revoked_at IS NULL;

COMMENT ON TABLE sessions IS
  'Sesión iniciada (ADR-0026 §1): se busca por la huella del token en cada petición. Se cierra marcando revoked_at; nunca se borra. RLS forzado solo para umami_owner; la API la toca por las funciones de auth.';
COMMENT ON COLUMN sessions.id IS 'Identificador de la sesión (UUIDv7). No es el token.';
COMMENT ON COLUMN sessions.token_hash IS 'Huella SHA-256 del token, en hexadecimal (64 caracteres). Con una copia de la base no se puede entrar.';
COMMENT ON COLUMN sessions.kind IS 'Cómo se inició: password (correo y contraseña), pin (dispositivo emparejado, 1.2.3) o customer (código del cliente, P-062).';
COMMENT ON COLUMN sessions.user_id IS 'La persona de la sesión (users.id).';
COMMENT ON COLUMN sessions.company_id IS 'La empresa elegida (companies.id); nula mientras la persona, con asignaciones en varias, no elige.';
COMMENT ON COLUMN sessions.created_at IS 'Cuándo se inició la sesión (UTC).';
COMMENT ON COLUMN sessions.last_used_at IS 'Último uso registrado (UTC); se actualiza como mucho una vez por minuto. Con idle_timeout dice cuándo vence por inactividad.';
COMMENT ON COLUMN sessions.idle_timeout IS 'Tiempo sin uso tras el cual la sesión vence (1 hora con contraseña); nulo si no vence por inactividad.';
COMMENT ON COLUMN sessions.expires_at IS 'Caducidad absoluta (UTC; 12 horas con contraseña). No se recorre con el uso.';
COMMENT ON COLUMN sessions.revoked_at IS 'Cuándo se cerró la sesión (UTC); nula si sigue abierta.';
COMMENT ON COLUMN sessions.revoked_reason IS 'Por qué se cerró: logged_out, logged_out_everywhere, password_changed, company_changed (se emitió otra) o access_removed.';
COMMENT ON COLUMN sessions.ip IS 'IP desde la que se inició (dato personal: se informa en el aviso de privacidad, P-007).';
COMMENT ON COLUMN sessions.user_agent IS 'Navegador o app que la inició (hasta 512 caracteres), para que la persona reconozca sus sesiones.';

CREATE TABLE login_attempts (
  -- Huella SHA-256 del correo normalizado (minúsculas, sin espacios), exista o no la cuenta: así el bloqueo no
  -- revela si un correo está registrado (ADR-0026 §3).
  email_hash text PRIMARY KEY CHECK (email_hash ~ '^[0-9a-f]{64}$'),
  failed_count integer NOT NULL DEFAULT 0 CHECK (failed_count >= 0),
  locked_until timestamptz NULL,
  last_failed_at timestamptz NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);

COMMENT ON TABLE login_attempts IS
  'Intentos fallidos seguidos de inicio de sesión por correo (ADR-0026 §9). Un acierto los pone en cero. RLS forzado solo para umami_owner; la API la toca por las funciones de auth.';
COMMENT ON COLUMN login_attempts.email_hash IS 'Huella SHA-256 (hexadecimal) del correo normalizado; existe la cuenta o no.';
COMMENT ON COLUMN login_attempts.failed_count IS 'Intentos fallidos seguidos desde el último acierto.';
COMMENT ON COLUMN login_attempts.locked_until IS 'Hasta cuándo se rechazan los intentos de ese correo (UTC); nulo si no está bloqueado. Lo decide Go: 1 minuto a los 5 fallidos, el doble cada vez, hasta 15.';
COMMENT ON COLUMN login_attempts.last_failed_at IS 'Último intento fallido (UTC).';
COMMENT ON COLUMN login_attempts.updated_at IS 'Última modificación de la fila (UTC).';

CREATE TABLE auth_events (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  kind text NOT NULL CHECK (kind IN (
    'login_succeeded', 'login_failed', 'login_locked', 'logged_out', 'logged_out_everywhere',
    'company_selected', 'password_changed', 'password_reset_by_admin'
  )),
  user_id uuid NULL REFERENCES users (id),
  company_id uuid NULL REFERENCES companies (id),
  email_hash text NULL CHECK (email_hash ~ '^[0-9a-f]{64}$'),
  ip inet NULL,
  user_agent text NULL CHECK (length(user_agent) <= 512),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX auth_events_created_at_idx ON auth_events (created_at);

COMMENT ON TABLE auth_events IS
  'Registro de accesos (ADR-0026 §10): inicios, fallos, bloqueos, cierres y cambios de contraseña. Nunca contraseñas ni tokens. Se guarda 12 meses. RLS forzado solo para umami_owner; leerlo desde la API llega con la pantalla de accesos.';
COMMENT ON COLUMN auth_events.id IS 'Identificador del evento (UUIDv7: ordena por tiempo).';
COMMENT ON COLUMN auth_events.kind IS 'Qué pasó: login_succeeded, login_failed, login_locked, logged_out, logged_out_everywhere, company_selected, password_changed o password_reset_by_admin.';
COMMENT ON COLUMN auth_events.user_id IS 'La persona (users.id), si se sabe; nula en un inicio fallido con un correo desconocido.';
COMMENT ON COLUMN auth_events.company_id IS 'La empresa (companies.id), si ya se sabía; nula antes de elegirla.';
COMMENT ON COLUMN auth_events.email_hash IS 'Huella del correo normalizado en los intentos de inicio de sesión; nunca el correo en claro.';
COMMENT ON COLUMN auth_events.ip IS 'IP de la petición (dato personal, P-007).';
COMMENT ON COLUMN auth_events.user_agent IS 'Navegador o app de la petición (hasta 512 caracteres).';
COMMENT ON COLUMN auth_events.created_at IS 'Cuándo pasó (UTC).';

-- RLS forzado con una sola política, para umami_owner (el dueño de las funciones). umami_app no tiene permisos;
-- aun si alguien se los diera por error, sin política para él no vería ni escribiría nada (falla cerrada).
ALTER TABLE user_credentials ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_credentials FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON user_credentials TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON POLICY auth_functions_only ON user_credentials IS
  'Solo umami_owner, es decir, las funciones SECURITY DEFINER de auth. La API no tiene permisos.';

ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE sessions FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON sessions TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON POLICY auth_functions_only ON sessions IS
  'Solo umami_owner, es decir, las funciones SECURITY DEFINER de auth. La API no tiene permisos.';

ALTER TABLE login_attempts ENABLE ROW LEVEL SECURITY;
ALTER TABLE login_attempts FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON login_attempts TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON POLICY auth_functions_only ON login_attempts IS
  'Solo umami_owner, es decir, las funciones SECURITY DEFINER de auth. La API no tiene permisos.';

ALTER TABLE auth_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_events FORCE ROW LEVEL SECURITY;
CREATE POLICY auth_functions_only ON auth_events TO umami_owner USING (true) WITH CHECK (true);
COMMENT ON POLICY auth_functions_only ON auth_events IS
  'Solo umami_owner, es decir, las funciones SECURITY DEFINER de auth. La API no tiene permisos.';

-- Las funciones leen personas, asignaciones y empresas sin empresa declarada. Como el RLS de esas tablas es
-- FORZADO, también aplica a su dueño: sin estas políticas, la función no vería a nadie. Son de solo lectura y
-- solo para umami_owner; umami_app sigue viendo únicamente su empresa.
CREATE POLICY auth_functions_read ON users FOR SELECT TO umami_owner USING (true);
COMMENT ON POLICY auth_functions_read ON users IS
  'Lectura para umami_owner: las funciones de auth buscan a la persona por su correo antes de saber la empresa (ADR-0026 §3).';
CREATE POLICY auth_functions_read ON memberships FOR SELECT TO umami_owner USING (true);
COMMENT ON POLICY auth_functions_read ON memberships IS
  'Lectura para umami_owner: auth.user_companies lista las empresas de una persona antes de elegir una.';
CREATE POLICY auth_functions_read ON companies FOR SELECT TO umami_owner USING (true);
COMMENT ON POLICY auth_functions_read ON companies IS
  'Lectura para umami_owner: auth.user_companies devuelve el nombre de cada empresa para elegir.';

-- ---------------------------------------------------------------------------------------------------------------
-- Funciones del esquema auth
-- ---------------------------------------------------------------------------------------------------------------
-- Todas: LANGUAGE sql (una sentencia), SECURITY DEFINER (corren como umami_owner), SET search_path fijo (para que
-- nadie pueda colar una tabla o función con el mismo nombre en otro esquema) y nombres de tabla con su esquema.
-- pg_temp va AL FINAL a propósito: si no se nombra, PostgreSQL busca primero en el esquema temporal de la sesión,
-- donde cualquiera puede crear tablas; así lo recomienda la guía «Writing SECURITY DEFINER Functions Safely» de
-- PostgreSQL (revisión de seguridad de la 1.2.2).
-- Los instantes (p_now) los pasa Go: así las pruebas usan un reloj falso y la hora es la misma en toda la lógica.
-- Por omisión PostgreSQL deja ejecutar cualquier función a PUBLIC (todos los roles): se quita y se da solo a
-- umami_app.

-- find_login: la persona activa con ese correo (sin importar mayúsculas) y su hash. Nada si no existe, está
-- archivada en todo Umami o no tiene contraseña: para Go las tres son «credenciales inválidas».
CREATE FUNCTION auth.find_login(p_email text)
  RETURNS TABLE (user_id uuid, password_hash text)
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    SELECT u.id, c.password_hash
    FROM public.users u
    JOIN public.user_credentials c ON c.user_id = u.id
    WHERE lower(u.email) = lower(p_email) AND u.archived_at IS NULL
  $$;
COMMENT ON FUNCTION auth.find_login(text) IS
  'Persona activa con ese correo y el hash de su contraseña (solo eso). Vacío si no existe, está archivada o no tiene contraseña. ADR-0026 §3.';

-- session_user_info: nombre y correo de la persona, para la respuesta de la sesión (antes de elegir empresa, la
-- API no puede leer users).
CREATE FUNCTION auth.session_user_info(p_user_id uuid)
  RETURNS TABLE (id uuid, name text, email text)
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$ SELECT u.id, u.name, u.email FROM public.users u WHERE u.id = p_user_id AND u.archived_at IS NULL $$;
COMMENT ON FUNCTION auth.session_user_info(uuid) IS
  'Nombre y correo de una persona activa, para la respuesta de la sesión. Vacío si está archivada.';

-- user_companies: las empresas activas donde la persona tiene al menos una asignación activa, por nombre.
CREATE FUNCTION auth.user_companies(p_user_id uuid)
  RETURNS TABLE (company_id uuid, name text)
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    SELECT DISTINCT c.id, c.name
    FROM public.memberships m
    JOIN public.companies c ON c.id = m.company_id
    WHERE m.user_id = p_user_id AND m.archived_at IS NULL AND c.archived_at IS NULL
    ORDER BY c.name, c.id
  $$;
COMMENT ON FUNCTION auth.user_companies(uuid) IS
  'Empresas activas donde la persona tiene una asignación activa (id y nombre), para elegir la de la sesión. ADR-0026 §3.';

-- create_session: guarda una sesión nueva y devuelve su id. Go ya decidió todo (empresa, caducidades).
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

-- session_by_token: la sesión de esa huella, con lo que Go necesita para decidir si sirve (abierta, sin vencer,
-- persona activa). Devuelve también las cerradas y vencidas: la decisión es de Go.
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

-- touch_session: registra el uso de una sesión abierta. Go decide cuándo llamarla (como mucho una vez por minuto).
CREATE FUNCTION auth.touch_session(p_session_id uuid, p_now timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    UPDATE public.sessions SET last_used_at = p_now
    WHERE id = p_session_id AND revoked_at IS NULL AND last_used_at < p_now
  $$;
COMMENT ON FUNCTION auth.touch_session(uuid, timestamptz) IS
  'Registra el último uso de una sesión abierta (recorre la caducidad por inactividad). ADR-0026 §1.';

-- revoke_session: cierra una sesión; devuelve si estaba abierta.
CREATE FUNCTION auth.revoke_session(p_session_id uuid, p_reason text, p_now timestamptz)
  RETURNS boolean
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    WITH closed AS (
      UPDATE public.sessions SET revoked_at = p_now, revoked_reason = p_reason
      WHERE id = p_session_id AND revoked_at IS NULL
      RETURNING 1
    )
    SELECT EXISTS (SELECT 1 FROM closed)
  $$;
COMMENT ON FUNCTION auth.revoke_session(uuid, text, timestamptz) IS
  'Cierra una sesión con su motivo; verdadero si estaba abierta. Nada se borra. ADR-0026 §1.';

-- revoke_user_sessions: cierra todas las sesiones abiertas de una persona, salvo p_except (la actual, al cambiar
-- la contraseña); devuelve cuántas cerró.
CREATE FUNCTION auth.revoke_user_sessions(p_user_id uuid, p_reason text, p_except uuid, p_now timestamptz)
  RETURNS integer
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    WITH closed AS (
      UPDATE public.sessions SET revoked_at = p_now, revoked_reason = p_reason
      WHERE user_id = p_user_id AND revoked_at IS NULL AND id IS DISTINCT FROM p_except
      RETURNING 1
    )
    SELECT count(*)::integer FROM closed
  $$;
COMMENT ON FUNCTION auth.revoke_user_sessions(uuid, text, uuid, timestamptz) IS
  'Cierra todas las sesiones abiertas de una persona, salvo la indicada (nula = todas); devuelve cuántas. ADR-0026 §1.';

-- login_state: cuántos fallidos seguidos lleva un correo y hasta cuándo está bloqueado. Sin fila: 0 y nulo.
CREATE FUNCTION auth.login_state(p_email_hash text)
  RETURNS TABLE (failed_count integer, locked_until timestamptz)
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    SELECT coalesce(max(a.failed_count), 0)::integer, max(a.locked_until)
    FROM public.login_attempts a WHERE a.email_hash = p_email_hash
  $$;
COMMENT ON FUNCTION auth.login_state(text) IS
  'Fallidos seguidos y bloqueo de un correo (por su huella). Siempre devuelve una fila: 0 y nulo si no hay intentos. ADR-0026 §9.';

-- record_login_failure: suma un fallido (crea la fila si no existe) y devuelve el total nuevo. Es atómica: dos
-- intentos al mismo tiempo suman dos.
CREATE FUNCTION auth.record_login_failure(p_email_hash text, p_now timestamptz)
  RETURNS integer
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    INSERT INTO public.login_attempts AS a (email_hash, failed_count, last_failed_at, updated_at)
    VALUES (p_email_hash, 1, p_now, p_now)
    ON CONFLICT (email_hash) DO UPDATE
      SET failed_count = a.failed_count + 1, last_failed_at = p_now, updated_at = p_now
    RETURNING a.failed_count
  $$;
COMMENT ON FUNCTION auth.record_login_failure(text, timestamptz) IS
  'Suma un intento fallido al correo (por su huella) y devuelve el total seguido. ADR-0026 §9.';

-- lock_login: bloquea los intentos de un correo hasta p_until (Go calcula cuánto).
CREATE FUNCTION auth.lock_login(p_email_hash text, p_until timestamptz, p_now timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    UPDATE public.login_attempts SET locked_until = p_until, updated_at = p_now WHERE email_hash = p_email_hash
  $$;
COMMENT ON FUNCTION auth.lock_login(text, timestamptz, timestamptz) IS
  'Bloquea los intentos de un correo (por su huella) hasta la hora indicada. ADR-0026 §9.';

-- reset_login_failures: un acierto pone el contador en cero y quita el bloqueo.
CREATE FUNCTION auth.reset_login_failures(p_email_hash text, p_now timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    UPDATE public.login_attempts SET failed_count = 0, locked_until = NULL, updated_at = p_now
    WHERE email_hash = p_email_hash
  $$;
COMMENT ON FUNCTION auth.reset_login_failures(text, timestamptz) IS
  'Pone en cero los intentos fallidos de un correo y quita su bloqueo (tras un acierto). ADR-0026 §9.';

-- set_password: pone o cambia la contraseña de una persona (el hash ya viene calculado por Go).
CREATE FUNCTION auth.set_password(p_user_id uuid, p_password_hash text, p_now timestamptz)
  RETURNS void
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    INSERT INTO public.user_credentials AS c (user_id, password_hash, password_changed_at, created_at, updated_at)
    VALUES (p_user_id, p_password_hash, p_now, p_now, p_now)
    ON CONFLICT (user_id) DO UPDATE
      SET password_hash = excluded.password_hash, password_changed_at = p_now, updated_at = p_now
  $$;
COMMENT ON FUNCTION auth.set_password(uuid, text, timestamptz) IS
  'Pone o cambia el hash argon2id de la contraseña de una persona. ADR-0026 §2.';

-- password_hash: el hash actual de una persona activa, para comprobar la contraseña actual al cambiarla.
CREATE FUNCTION auth.password_hash(p_user_id uuid)
  RETURNS text
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    SELECT c.password_hash FROM public.user_credentials c
    JOIN public.users u ON u.id = c.user_id
    WHERE c.user_id = p_user_id AND u.archived_at IS NULL
  $$;
COMMENT ON FUNCTION auth.password_hash(uuid) IS
  'Hash de la contraseña de una persona activa (nulo si no tiene), para comprobar la actual antes de cambiarla. ADR-0026 §2.';

-- user_id_by_email: el id de una persona activa por su correo, tenga o no contraseña. Solo lo usa cmd/admin
-- (restablecer una contraseña), que corre en el servidor; la API no lo expone.
CREATE FUNCTION auth.user_id_by_email(p_email text)
  RETURNS uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$ SELECT u.id FROM public.users u WHERE lower(u.email) = lower(p_email) AND u.archived_at IS NULL $$;
COMMENT ON FUNCTION auth.user_id_by_email(text) IS
  'Id de la persona activa con ese correo (nulo si no hay). Solo para cmd/admin; ninguna ruta de la API la usa. ADR-0026 §2.';

-- record_auth_event: agrega una línea al registro de accesos.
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

-- Nadie más que umami_app puede llamarlas.
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA auth FROM PUBLIC;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA auth TO umami_app;

-- +goose Down
DROP FUNCTION auth.record_auth_event(text, uuid, uuid, text, inet, text, timestamptz);
DROP FUNCTION auth.user_id_by_email(text);
DROP FUNCTION auth.password_hash(uuid);
DROP FUNCTION auth.set_password(uuid, text, timestamptz);
DROP FUNCTION auth.reset_login_failures(text, timestamptz);
DROP FUNCTION auth.lock_login(text, timestamptz, timestamptz);
DROP FUNCTION auth.record_login_failure(text, timestamptz);
DROP FUNCTION auth.login_state(text);
DROP FUNCTION auth.revoke_user_sessions(uuid, text, uuid, timestamptz);
DROP FUNCTION auth.revoke_session(uuid, text, timestamptz);
DROP FUNCTION auth.touch_session(uuid, timestamptz);
DROP FUNCTION auth.session_by_token(text);
DROP FUNCTION auth.create_session(text, text, uuid, uuid, interval, timestamptz, timestamptz, inet, text);
DROP FUNCTION auth.user_companies(uuid);
DROP FUNCTION auth.session_user_info(uuid);
DROP FUNCTION auth.find_login(text);
DROP POLICY auth_functions_read ON companies;
DROP POLICY auth_functions_read ON memberships;
DROP POLICY auth_functions_read ON users;
DROP TABLE auth_events;
DROP TABLE login_attempts;
DROP TABLE sessions;
DROP TABLE user_credentials;
DROP SCHEMA auth;
