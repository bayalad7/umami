-- Roles de Umami (ADR-0011). Lo corre UNA persona administradora de PostgreSQL (o `migrate bootstrap`
-- con ADMIN_DATABASE_URL), no la API ni las migraciones: los roles son del servidor completo, no de
-- una base de datos, y solo un rol con permiso para crear roles puede hacerlo.
--
-- Se puede correr varias veces, y varias a la vez, sin error (idempotente): solo crea lo que falta.
--
-- Contraseñas: este archivo NO las pone. En desarrollo PostgreSQL no las pide (trust, ADR-0015). En
-- producción se ponen a mano, una vez, con ALTER ROLE ... PASSWORD, desde el gestor de secretos del
-- servidor; nunca en el repositorio ni en un log.

-- Candado para dos corridas sobre la MISMA base (por ejemplo, dos `levantar.sh` a la vez): la segunda
-- espera a la primera. El archivo se manda completo en una sola petición, así que corre en UNA
-- transacción y el candado (_xact_) se suelta solo al terminar. El número es arbitrario: solo tiene
-- que ser siempre el mismo.
--
-- Ojo: los candados «advisory» son de cada base de datos (comprobado en la sesión 1.1.1: uno tomado en
-- la base postgres no bloquea a otro en la base umami). Las pruebas corren este archivo en bases
-- distintas (umami_test_…), así que ahí el candado no las ordena; por eso cada CREATE ROLE de abajo
-- además tolera que otro proceso haya creado el rol al mismo tiempo.
SELECT pg_advisory_xact_lock(7340001);

-- DO $$ ... $$ ejecuta un bloque de PL/pgSQL sin crear una función. Hace falta porque CREATE ROLE no
-- tiene «IF NOT EXISTS».
DO $$
BEGIN
  -- umami_owner: dueño de las tablas. Solo lo usan las migraciones (backend/cmd/migrate).
  -- El BEGIN ... EXCEPTION ... END interno: si otro proceso creó el rol entre la revisión y el
  -- CREATE (dos pruebas en paralelo), PostgreSQL da duplicate_object o unique_violation; lo tomamos
  -- como «ya existe», que es justo lo que queríamos.
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'umami_owner') THEN
    BEGIN
      CREATE ROLE umami_owner LOGIN;
    EXCEPTION WHEN duplicate_object OR unique_violation THEN
      NULL; -- Ya lo creó otro proceso.
    END;
  END IF;

  -- umami_app: el rol con el que se conecta la API. NOBYPASSRLS: Row Level Security siempre le
  -- aplica. No es superusuario ni dueño de las tablas, así que tampoco puede apagar RLS.
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'umami_app') THEN
    BEGIN
      CREATE ROLE umami_app LOGIN NOBYPASSRLS;
    EXCEPTION WHEN duplicate_object OR unique_violation THEN
      NULL; -- Ya lo creó otro proceso.
    END;
  END IF;

  -- Conectarse a ESTA base de datos (la que esté en la URL). format(%I) pone el nombre entre comillas
  -- si hace falta, para que un nombre raro no se interprete como SQL.
  EXECUTE format('GRANT CONNECT ON DATABASE %I TO umami_owner, umami_app', current_database());
  -- CREATE sobre la base deja a umami_owner crear ESQUEMAS (no bases ni roles): la migración 00007 crea el
  -- esquema auth con las funciones de la autenticación (ADR-0026). umami_app no lo recibe.
  EXECUTE format('GRANT CREATE ON DATABASE %I TO umami_owner', current_database());
END
$$;

-- El esquema public: el dueño crea ahí sus tablas; la API solo puede usar lo que hay (sin CREATE).
-- Desde PostgreSQL 15 nadie más que el dueño de la base puede crear en public, así que hay que darlo.
GRANT USAGE, CREATE ON SCHEMA public TO umami_owner;
GRANT USAGE ON SCHEMA public TO umami_app;

-- P-075 (sesión 1.3.2): el esquema public traía el comentario de fábrica en inglés. Va aquí y no en una migración
-- porque public es del dueño de la base (pg_database_owner), no de umami_owner, y comentarlo pide ser su dueño. Repetirlo
-- no hace daño: COMMENT reemplaza el anterior.
COMMENT ON SCHEMA public IS
  'Las tablas de negocio de Umami (empresas, sucursales, personal, catálogo…) con Row Level Security por empresa, y los catálogos del SAT. Las funciones de la autenticación viven en el esquema auth.';
