-- Ajustes de seguridad del PIN que salieron de la revisión de la sesión 1.2.3 (ADR-0026 §5).
--
-- 1. auth.set_pin ya no confía en lo que recibe: solo pone un PIN a alguien con una asignación activa en esa empresa
--    (y que no esté archivado en todo Umami). Antes lo revisaba solo Go; ahora también la base.
-- 2. auth.revoke_user_pin_sessions: cierra las sesiones de PIN de una persona en una empresa, en todos sus
--    dispositivos. La usan el reset del PIN por el administrador (un PIN que se filtró deja de servir en las tablets
--    donde ya se había entrado) y el cambio de PIN.

-- +goose Up

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth.set_pin(p_company_id uuid, p_user_id uuid, p_pin_hash text, p_temporary boolean, p_now timestamptz)
  RETURNS void
  LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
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
  $$;
-- +goose StatementEnd
COMMENT ON FUNCTION auth.set_pin(uuid, uuid, text, boolean, timestamptz) IS
  'Pone o cambia el hash del PIN de una persona en una empresa (temporal o no) y pone en cero intentos y bloqueos. Falla si la persona no tiene una asignación activa en esa empresa. ADR-0026 §5.';

CREATE FUNCTION auth.revoke_user_pin_sessions(p_company_id uuid, p_user_id uuid, p_reason text, p_now timestamptz)
  RETURNS integer
  LANGUAGE sql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$
    WITH closed AS (
      UPDATE public.sessions SET revoked_at = p_now, revoked_reason = p_reason
      WHERE company_id = p_company_id AND user_id = p_user_id AND kind = 'pin' AND revoked_at IS NULL
      RETURNING 1
    )
    SELECT count(*)::integer FROM closed
  $$;
COMMENT ON FUNCTION auth.revoke_user_pin_sessions(uuid, uuid, text, timestamptz) IS
  'Cierra las sesiones de PIN abiertas de una persona en una empresa, en todos sus dispositivos; devuelve cuántas. Al cambiar o resetear su PIN. ADR-0026 §5.';

REVOKE ALL ON ALL FUNCTIONS IN SCHEMA auth FROM PUBLIC;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA auth TO umami_app;

-- +goose Down
DROP FUNCTION auth.revoke_user_pin_sessions(uuid, uuid, text, timestamptz);

-- La versión de la 00008 (sin revisar la asignación).
CREATE OR REPLACE FUNCTION auth.set_pin(p_company_id uuid, p_user_id uuid, p_pin_hash text, p_temporary boolean, p_now timestamptz)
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
