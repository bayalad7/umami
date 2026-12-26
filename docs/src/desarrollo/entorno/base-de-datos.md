# Base de datos: conectarse a PostgreSQL de Docker

PostgreSQL 19 corre en el contenedor `umami-db-1` ([Levantar y detener servicios](servicios.md)). Desde tu computadora
te conectas como si estuviera instalado localmente, en el puerto **5434**. Esta página explica cómo verlo con
**pgAdmin** (interfaz gráfica) o con **psql** (terminal), y qué cambia según el **rol** con el que entres.

> **Qué hay hoy:** el espejo exacto de la base (esquemas `public` y `auth`, cada tabla con sus columnas finales,
> restricciones, políticas de RLS, permisos y comentarios, y cada función) está al final de esta página, en
> [«El esquema actual (generado)»](#el-esquema-actual-generado), y en SQL en `backend/internal/store/schema/schema.sql`.
> Los dos se generan de la base real y el CI vigila que estén al día. Las tablas se crean con las migraciones de
> `backend/internal/store/migrations/` (ADR-0025); cómo se instala todo, en la sección siguiente.

## Instalación: qué lleva la base y en qué orden

Todo lo que existe en la base de datos sale de **dos lugares del repositorio** y se instala con **un solo comando**
por paso. Nada se crea a mano: lo que no esté en estos archivos no existe en otra computadora ni en producción.

| Qué | Dónde está | Cómo se instala | Con qué rol |
|---|---|---|---|
| **Roles** `umami_owner` y `umami_app`, y su permiso para conectarse y usar el esquema `public` | `backend/internal/store/bootstrap/roles.sql` | `go run ./backend/cmd/migrate bootstrap` | Administrador (`ADMIN_DATABASE_URL`) |
| **Tablas**, columnas, restricciones (`CHECK`, llaves, únicos) y sus comentarios en español | `backend/internal/store/migrations/NNNNN_*.sql` | `go run ./backend/cmd/migrate up` | Dueño (`MIGRATIONS_DATABASE_URL`) |
| **Funciones** (hoy solo `current_company_id()`, que usan las políticas de RLS) | Las mismas migraciones | `migrate up` | Dueño |
| **Políticas de Row Level Security** (`company_isolation` en cada tabla de empresa; en `users`, tres políticas que revisan si la persona tiene una asignación en la empresa declarada) | Las mismas migraciones | `migrate up` | Dueño |
| **Permisos** de la API (`GRANT SELECT, INSERT, UPDATE …`; nunca `DELETE`) | Las mismas migraciones | `migrate up` | Dueño |
| **Catálogos del SAT** con sus datos (hoy `currencies`, 183 monedas) | Las mismas migraciones (generadas con `scripts/sat/`) | `migrate up` | Dueño |
| **Registro de migraciones aplicadas** (`goose_db_version`) | Lo crea goose solo | La primera vez que corre `migrate up` | Dueño |

**Procedimientos almacenados y triggers: ninguno, a propósito.** La lógica de negocio vive en Go y se prueba ahí
(ADR-0004); la base guarda los datos e impone su integridad (llaves, `CHECK`, RLS). Si algún día hace falta una
función o un trigger, entra con una migración y su ADR, como todo lo demás.

El **orden importa**: primero los roles (las migraciones dan permisos a `umami_app`, que tiene que existir) y después
las migraciones, que goose aplica de la más vieja a la más nueva (`00001`, `00002`…) y una sola vez cada una.

### En tu computadora (lo normal)

`scripts/servicios/levantar.sh` hace los dos pasos cada vez que arranca: crea lo que falte y aplica lo pendiente. Si
todo ya está, no cambia nada. A mano, con las variables de `.env` cargadas:

```bash
docker compose up -d --wait db           # 1. PostgreSQL (la base «umami» la crea Docker al crear el volumen)
go run ./backend/cmd/migrate bootstrap   # 2. roles
go run ./backend/cmd/migrate up          # 3. tablas, funciones, políticas, permisos y catálogos
go run ./backend/cmd/migrate status      # 4. comprobar: todas «aplicada»
```

### Desde cero (borrar todo y volver a instalar)

Sirve si la base quedó en un estado raro (por ejemplo, alguien creó una tabla a mano y `migrate up` dice
`relation "…" already exists`). **Borra todos los datos de desarrollo** del volumen `umami_db-data`; según las reglas
de Docker de `CLAUDE.md`, Claude no lo hace sin preguntarte.

```bash
docker compose down -v                   # apaga PostgreSQL y BORRA el volumen umami_db-data
scripts/servicios/levantar.sh            # lo crea de nuevo e instala todo (pasos 1 a 3)
```

### En producción

Se detalla en la sesión 1.6.1 (`docs/src/desarrollo/despliegue.md`). Los pasos son los mismos, más las contraseñas:

1. PostgreSQL crea la base y su administrador al iniciar por primera vez (`POSTGRES_DB`, `POSTGRES_USER` y
   `POSTGRES_PASSWORD`, desde el gestor de secretos del servidor).
2. `migrate bootstrap` con `ADMIN_DATABASE_URL` crea los roles **sin contraseña**.
3. Se les pone contraseña una sola vez, desde `psql` como administrador, con `\password umami_owner` y
   `\password umami_app`: `psql` la pide sin mostrarla y no queda en el historial de la terminal ni en un log.
4. `migrate up` con `MIGRATIONS_DATABASE_URL`. Si dos copias de la API arrancan a la vez, goose usa un candado y una
   espera a la otra. `migrate down` se niega en producción: un error se corrige con una migración nueva.

### Comprobar que quedó todo

En `psql` como `umami` (`docker compose exec db psql -U umami umami`). Los comandos que empiezan con `\` son de
`psql`, no de SQL: toman como argumento todo lo que sigue en la línea, así que su comentario va en la línea de arriba.

```sql
-- Roles: umami, umami_owner y umami_app.
\du
-- Migraciones aplicadas: 0 (la marca inicial de goose), 1, 2…
SELECT version_id FROM goose_db_version ORDER BY 1;
-- Tablas, con su dueño (umami_owner).
\dt
-- La función de RLS.
\df current_company_id
-- Una política company_isolation por tabla de empresa, y tres en users (leer, modificar y crear).
SELECT tablename, policyname FROM pg_policies ORDER BY 1, 2;
-- RLS activado y forzado (t, t) en todas las tablas menos currencies y goose_db_version.
SELECT relname, relrowsecurity, relforcerowsecurity FROM pg_class
WHERE relkind = 'r' AND relnamespace = 'public'::regnamespace ORDER BY 1;
-- El catálogo de monedas: 183.
SELECT count(*) FROM currencies;
```

Las pruebas comprueban lo mismo de forma automática en cada corrida (`scripts/servicios/probar-go.sh`): que toda tabla
de negocio tenga RLS forzado, que toda tabla y columna tenga comentario, que las llaves incluyan la empresa y que
`umami_app` no pueda borrar.

### Cargar un menú (la semilla)

Lo más sencillo es el script, que lee tu `.env`, levanta PostgreSQL, prepara roles y migraciones y corre la semilla:

```bash
scripts/servicios/semilla.sh          # el menú de El Machín (en Windows: semilla.ps1)
scripts/servicios/semilla.sh --catalog contracts/examples/pricing/taqueria/catalog.json --company "Taquería de prueba"
```

Se detiene si tu `.env` es de antes de la sesión 1.1.1 o si `DATABASE_URL` no usa `umami_app`.

A mano, `go run` **no lee `.env`**: hay que exportar las variables primero (`set -a; source .env; set +a` en macOS y
Linux). Si no, sale «la URL de PostgreSQL está vacía (revisa DATABASE_URL)». `backend/cmd/seed` crea una empresa con
sus sucursales, cada una con tres estaciones, y carga un catálogo de `contracts/examples/pricing/`:

```bash
# El menú de El Machín (pilotos/el-machin.md §Semilla):
go run ./backend/cmd/seed --catalog contracts/examples/pricing/el-machin/catalog.json \
  --company "Mariscos El Machín" --branch Matriz --folio MACH
# La taquería ficticia, en una empresa de prueba (crea sus sucursales centro y norte):
go run ./backend/cmd/seed --catalog contracts/examples/pricing/taqueria/catalog.json --company "Taquería de prueba"
```

Se conecta como `umami_app`, así que pasa por Row Level Security igual que la API. Todo se carga en una transacción: si
algo no se puede cargar, se reporta y no queda nada a medias. **Cada corrida crea una empresa nueva**: si la corres dos
veces, quedan dos empresas con el mismo menú. Para empezar de cero, ver «Desde cero» arriba.

Desde la 1.4.1, la semilla también puede dejar lista la **página de pedidos** (ADR-0029):

| Opción | Qué hace |
|---|---|
| `--slug mariscos-el-machin` | La dirección pública de la sucursal (`/mariscos-el-machin`). Con varias sucursales, cada una lleva su llave al final: `--slug taqueria` deja `/taqueria-centro` y `/taqueria-norte`. |
| `--logo-url https://…` | El logo de la empresa (solo `https`). |
| `--brand-color "#0e7490"` | El color de la marca (`#rrggbb`; se guarda en minúsculas). |

Las tres se revisan antes de tocar la base, con las mismas reglas que la API (palabras reservadas incluidas). La página
se pone **después** de cargar el menú, con las mismas funciones del store que usa la API: si la dirección ya la usa otra
sucursal (es única en todo Umami), el menú queda cargado y el error dice en qué empresa, para ponerle otra dirección
desde la API. Por eso `semilla.sh` no pone dirección: cada corrida crea una empresa nueva y la segunda chocaría.

Desde la 1.4.3, `--ordering contracts/examples/ordering/el-machin.json` deja los **horarios de pedidos en línea** en cada
sucursal (ADR-0030): lee el campo `settings` del archivo y lo revisa con las mismas reglas que la API. `semilla.sh` sin
argumentos ya lo pone para El Machín. Una empresa cargada antes no tiene horarios: se ponen por la API
(`PUT /v1/branches/{id}/online-ordering`) o se carga otra vez el menú en una empresa nueva.

Desde la 1.4.5, el **tarifario de envío** (ADR-0032):

| Opción | Qué hace |
|---|---|
| `--delivery contracts/examples/delivery/el-machin.json` | Pone el tarifario del archivo (`settings`) y la ubicación de cada sucursal, de donde sale el reparto. |
| `--origin docs/datos/<archivo>.json` | La ubicación real (`{"lat": …, "lng": …}`); va junto con `--delivery`. Sin ella se usa el punto inventado del ejemplo y la semilla lo avisa. |

`semilla.sh` sin argumentos ya pone los dos para El Machín, y usa `docs/datos/el-machin-ubicacion.json` si existe. La
ubicación real nunca se escribe en el repositorio y la semilla no la imprime. Una empresa cargada antes no tiene tarifario: se
pone por la API (`PUT /v1/branches/{id}/delivery-settings`).

### Cargar datos ficticios (para ver qué guarda Umami)

`scripts/servicios/datos-ficticios.sh` crea empresas y personal inventados y recorre los flujos reales de la API, así
que tu base queda con sesiones, intentos fallidos y el registro de accesos para mirar. Guía completa:
[Datos ficticios](datos-ficticios.md).

**Dónde está la autenticación:** las tablas (`user_credentials`, `sessions`, `login_attempts`, `auth_events`) están en
el esquema `public`; el esquema `auth` solo tiene **funciones** (16, migración `00007`), ninguna tabla. En pgAdmin:
base `umami` → Schemas → `auth` → Functions.

### Agregar algo nuevo (una tabla, una columna, una función)

Siempre con una **migración nueva**, nunca editando una ya aplicada:

1. Crea `backend/internal/store/migrations/NNNNN_tema.sql` con el número siguiente, con su parte `-- +goose Up` y su
   `-- +goose Down`.
2. Cada tabla y columna nueva lleva su `COMMENT ON` en español; cada tabla de negocio, `company_id`, `ENABLE` y
   `FORCE ROW LEVEL SECURITY`, su política y sus `GRANT` (sin `DELETE`). Las pruebas de esquema fallan si falta algo.
3. Si agregaste o cambiaste consultas: `cd backend/internal/store && sqlc generate`.
4. Regenera el espejo del esquema en el mismo commit: `go test ./backend/internal/store -run TestSchemaSnapshot
   -update` (reescribe `schema/schema.sql` y la sección «El esquema actual» de esta página; el diff muestra qué cambió
   en la base). Sin esto, el CI falla.
5. `go run ./backend/cmd/migrate up` y `scripts/servicios/probar-go.sh`.

## 1. Encender PostgreSQL y aplicar las migraciones

pgAdmin solo se conecta si el contenedor está corriendo. Cualquiera de estas opciones lo deja encendido:

```bash
scripts/servicios/levantar.sh        # PostgreSQL + roles + migraciones + API; al salir con Ctrl+C, PostgreSQL sigue encendido
docker compose up -d --wait db       # solo PostgreSQL (sin roles ni migraciones)
```

Si levantaste solo PostgreSQL y la base está recién creada, todavía no hay roles ni tablas: corre
`go run ./backend/cmd/migrate bootstrap` y `go run ./backend/cmd/migrate up` con las variables de `.env` cargadas, o
simplemente `levantar.sh`.

Para confirmar: `docker compose ps` debe mostrar `umami-db-1` como `healthy`.

## 2. Instalar pgAdmin

Instálalo como aplicación de escritorio, **no** como contenedor de Docker: así no se suma otra imagen al disco y no hay
que resolver la red entre contenedores.

| Sistema | Comando |
|---|---|
| macOS | `brew install --cask pgadmin4` (o el instalador de [pgadmin.org](https://www.pgadmin.org/download/)) |
| Windows | El instalador de [pgadmin.org](https://www.pgadmin.org/download/) (el identificador de `winget` no está verificado; ver P-016) |
| Linux | El repositorio oficial de pgadmin.org (`pgadmin4-desktop`) |

Usa **la versión más reciente**: cada versión de pgAdmin reconoce hasta cierta versión de PostgreSQL. Si una versión
vieja no reconoce PostgreSQL 19, muestra un aviso o falla al leer el catálogo; la solución es actualizar pgAdmin, no
PostgreSQL.

## 3. Con qué rol entrar

Umami tiene tres roles (ADR-0011). Lo que ves depende del rol con el que te conectes:

| Rol | Para qué entrar con él | Qué ves |
|---|---|---|
| `umami` (administrador de Docker) | **El día a día en pgAdmin:** mirar datos y esquema | Todo. Es superusuario y **se salta Row Level Security**: ves las filas de todas las empresas |
| `umami_app` (el de la API) | Comprobar qué vería la API | **Nada** de las tablas de negocio hasta declarar una empresa (abajo). Sí el catálogo de monedas |
| `umami_owner` (dueño de las tablas) | Casi nunca: es el de las migraciones | Lo mismo que `umami_app`, porque RLS forzado también le aplica |

Recomendación: registra en pgAdmin un servidor con `umami` para mirar y, si quieres ver la separación por empresa con
tus propios ojos, un segundo con `umami_app`.

## 4. Registrar el servidor en pgAdmin

En pgAdmin: clic derecho en **Servers → Register → Server…**

| Pestaña | Campo | Valor |
|---|---|---|
| General | Name | `Umami (desarrollo)` (cualquier nombre; solo lo ves tú) |
| Connection | Host name/address | `127.0.0.1` |
| Connection | Port | `5434` (o el `POSTGRES_PORT` de tu `.env`) |
| Connection | Maintenance database | `umami` (`POSTGRES_DB`) |
| Connection | Username | `umami` (`POSTGRES_USER`); o `umami_app` para el segundo servidor |
| Connection | Password | Vacía (en desarrollo no hay contraseña; ver ADR-0015) |
| Connection | Save password? | No hace falta |
| Parameters | SSL mode | `disable` (la conexión no sale de tu computadora) |

Los valores salen de `.env` y `docker-compose.yml`. Si cambiaste alguno en `.env`, usa el tuyo. En desarrollo
PostgreSQL usa `trust`: acepta conexiones sin contraseña de cualquier programa de tu computadora y de los contenedores
del proyecto, y de nadie más, porque el puerto escucha solo en `127.0.0.1` ([ADR-0015](../../adr/0015-docker-y-despliegue.md)).
En producción sí hay contraseña, y **nunca** se escribe en la documentación ni en el código.

Una vez conectado, las tablas están en **Umami (desarrollo) → Databases → umami → Schemas → public → Tables**.

**Cada tabla y cada columna tiene su descripción en español** (`COMMENT ON`, ADR-0023 §12). En pgAdmin aparece en la
pestaña *Properties → Comment* de la tabla o la columna; en `psql`, con `\d+ nombre_tabla`.

### La misma conexión en una línea

Útil para `psql`, DBeaver, TablePlus o la extensión de PostgreSQL de VS Code. Son las mismas que usan `.env` y los
scripts:

```text
postgres://umami@127.0.0.1:5434/umami?sslmode=disable          # administrador (ADMIN_DATABASE_URL)
postgres://umami_owner@127.0.0.1:5434/umami?sslmode=disable    # migraciones (MIGRATIONS_DATABASE_URL)
postgres://umami_app@127.0.0.1:5434/umami?sslmode=disable      # la API (DATABASE_URL)
```

Dentro de Docker el host es `db` y el puerto `5432` (ver `docker-compose.yml`), porque ahí la conexión va de
contenedor a contenedor.

## 5. Sin pgAdmin: psql dentro del contenedor

No hace falta instalar nada; `psql` viene en la imagen de PostgreSQL:

```bash
docker compose exec db psql -U umami umami        # como administrador
docker compose exec db psql -U umami_app umami    # como la API
```

Comandos útiles dentro de `psql`: `\dt` (tablas), `\d+ nombre_tabla` (columnas con su comentario), `\l` (bases de
datos), `\du` (roles), `\q` (salir).

## 6. Ver la separación por empresa (como la API)

Conectado como `umami_app`, las tablas de negocio salen vacías aunque tengan filas: Row Level Security no deja ver nada
si la transacción no declaró la empresa (falla cerrada). Para mirar como una empresa, declárala dentro de una
transacción, igual que lo hace `store.InCompany`:

```sql
BEGIN;
SELECT set_config('app.company_id', '<id de la empresa>', true);  -- true: solo dura esta transacción
SELECT name, folio_prefix, currency FROM branches;               -- solo las sucursales de esa empresa
COMMIT;                                                           -- al terminar, la empresa ya no está declarada
```

El id de la empresa lo sacas conectado como `umami` (`SELECT id, name FROM companies;`). Si `umami_app` intenta
borrar, apagar RLS o cambiar el esquema, PostgreSQL responde `permission denied` (`42501`): así debe ser.

Lo mismo con el personal: dentro de la transacción, `SELECT name FROM users;` solo muestra a las personas que tienen una
asignación en esa empresa, y `UPDATE users SET email = …` da `permission denied`: la API solo puede cambiar `name` y
`phone`, y solo de quien tiene una asignación activa ahí. Una persona que trabaja en dos empresas aparece en las dos; una que solo está en otra, no
aparece (ADR-0023 §9).

## Reglas al usar pgAdmin

- **Mira, no cambies el esquema a mano.** Las tablas se crean y modifican solo con migraciones
  (`backend/internal/store/migrations/`). Un cambio hecho en pgAdmin no queda en git, no existe en otra computadora ni
  en producción, y rompe la siguiente migración (`relation "…" already exists`). Si algo debe cambiar, va en una
  migración nueva.
- **No edites los catálogos del SAT.** `currencies` sale del archivo oficial del SAT (`scripts/sat/c_moneda.py`);
  cuando el SAT publique otra versión, el cambio va en una migración nueva.
- **Datos de prueba sí**, pero viven en el volumen `umami_db-data`: se borran si alguien corre `docker compose down -v`.
  Con el rol `umami` puedes insertar filas de cualquier empresa sin declararla; con `umami_app`, solo dentro de una
  transacción con `set_config`.
- **Datos reales de clientes no.** Los datos reales viven en `docs/datos/` (fuera de git) y no se cargan a la base de
  desarrollo. La semilla del menú de El Machín llega en la sesión 1.1.4.

## Las bases de prueba (`umami_test_…`)

`scripts/servicios/probar-go.sh` corre las pruebas de Go en **este mismo PostgreSQL**: cada prueba crea su propia base
`umami_test_<letras al azar>`, la migra, la usa y la borra al terminar ([Pruebas con base de datos](servicios.md#pruebas-con-base-de-datos)).
Si en pgAdmin ves alguna mientras corren las pruebas, es normal; desaparecen al terminar.

Si una prueba se interrumpió a la mitad (por ejemplo, con Ctrl+C) y quedó alguna, se puede borrar como `umami`. **Antes
de borrar, revisa el nombre:** solo las que empiezan con `umami_test_`; nunca `umami` ni `postgres`.

```sql
SELECT datname FROM pg_database WHERE datname LIKE 'umami\_test\_%';   -- \_ es un guion bajo literal
DROP DATABASE "umami_test_xxxxxxxx" WITH (FORCE);                      -- una por una, con el nombre exacto
```

## Problemas comunes

| Síntoma | Causa | Solución |
|---|---|---|
| `Connection refused` | El contenedor está apagado | `docker compose up -d --wait db` |
| `role "umami_app" does not exist` | Todavía no se crearon los roles | `go run ./backend/cmd/migrate bootstrap` (o `levantar.sh`) |
| `password authentication failed` | El volumen se creó sin `POSTGRES_HOST_AUTH_METHOD=trust` | Revisa `.env`. Esa variable y la contraseña se fijan al **crear** el volumen; cambiarlas después no las cambia en PostgreSQL. Recrea el volumen (**pierdes los datos locales**): `docker compose down -v` |
| Como `umami_app`, las tablas salen vacías | Es Row Level Security: no declaraste la empresa | Ver §6, o entra como `umami` para mirar todo |
| Conecta a otra base o pide otro usuario | Usaste el puerto 5432 (PostgreSQL del sistema) o el 5433 (cargo-3d) | Usa el 5434 |
| `port is already allocated` al levantar | Otro programa ocupa el 5434 | Cambia `POSTGRES_PORT` en `.env` y en pgAdmin |
| Aviso de versión no soportada | pgAdmin viejo | Actualiza pgAdmin |
| `Tables` vacío en la base `umami` | No se han aplicado las migraciones | `go run ./backend/cmd/migrate up` (o `levantar.sh`) |

<!-- esquema-actual:inicio · lo escribe TestSchemaSnapshot; no se edita a mano -->

## El esquema actual (generado)

Esta sección es el **espejo de la base** después de aplicar todas las migraciones: cómo está cada tabla hoy, aunque
la hayan creado y alterado migraciones distintas. **No se edita a mano**: la escribe la prueba `TestSchemaSnapshot`
con lo que lee del catálogo de PostgreSQL, y el CI falla si una migración no la regeneró. Para regenerarla:

```bash
go test ./backend/internal/store -run TestSchemaSnapshot -update
```

El SQL completo, con el código de cada función, está en `backend/internal/store/schema/schema.sql`. El **diseño**
(lo que se quiere, también lo que falta) vive en [Modelo de datos](../../conceptos/modelo-de-datos.md).

**Última migración aplicada:** `00020_order_progress.sql`. **Extensiones:** `plpgsql` 1.0.

### Resumen por esquema

| Esquema | Dueño | Tablas | Funciones | Procedimientos | Para qué |
|---|---|---|---|---|---|
| `auth` | `umami_owner` | 0 | 34 | 0 | Funciones SECURITY DEFINER de la autenticación: la única puerta para leer credenciales y sesiones antes de saber la empresa (ADR-0026, ADR-0011). Cada función hace una sola cosa; la lógica está en Go. |
| `public` | `pg_database_owner` | 55 | 4 | 0 | Las tablas de negocio de Umami (empresas, sucursales, personal, catálogo…) con Row Level Security por empresa, y los catálogos del SAT. Las funciones de la autenticación viven en el esquema auth. |

Vistas: ninguna. Triggers: ninguno. Tipos propios (enumerados o dominios): 0. Secuencias: 1 (los ids son UUIDv7).

### Esquema `auth`

Sin tablas.

**Funciones y procedimientos de `auth`:**

| Nombre | Recibe | Devuelve | Seguridad | La pueden llamar | Qué hace |
|---|---|---|---|---|---|
| `create_pairing_code` | `p_company_id uuid, p_branch_id uuid, p_device_id uuid, p_code_hash text, p_expires_at timestamp with time zone, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Guarda la huella de un código de emparejamiento nuevo y vence los anteriores del mismo dispositivo que no se usaron. ADR-0026 §5. |
| `create_session` | `p_token_hash text, p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_must_change_pin boolean, p_idle_timeout interval, p_expires_at timestamp with time zone, p_now timestamp with time zone, p_ip inet, p_user_agent text` | `uuid` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Guarda una sesión con la huella de su token (y su dispositivo, en las pin) y devuelve su id. Las caducidades y la empresa las decide Go. ADR-0026 §1 y §5. |
| `device_by_token` | `p_token_hash text` | `TABLE(id uuid, company_id uuid, branch_id uuid, name text, kind text, last_seen_at timestamp with time zone, archived_at timestamp with time zone, paused_until timestamp with time zone)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | El dispositivo con esa huella de token (activo o no), con su empresa, sucursal, tipo y pausa; Go decide si sirve. ADR-0026 §5. |
| `disable_pin` | `p_company_id uuid, p_user_id uuid, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Deshabilita el PIN de una persona (10 fallidos seguidos); solo un PIN temporal nuevo lo habilita. ADR-0026 §5. |
| `find_login` | `p_email text` | `TABLE(user_id uuid, password_hash text)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Persona activa con ese correo y el hash de su contraseña (solo eso). Vacío si no existe, está archivada o no tiene contraseña. ADR-0026 §3. |
| `invitation_company` | `p_token_hash text` | `uuid` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Empresa de la invitación con esa huella de token (nula si no hay); lo demás se lee con la empresa declarada. ADR-0026 §4. |
| `issue_realtime_ticket` | `p_token_hash text, p_session_id uuid, p_order_id uuid, p_now timestamp with time zone, p_expires_at timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Guarda la huella de un boleto del WebSocket, de una sesión o de un pedido, y borra los vencidos. Quién puede pedirlo y cuánto dura lo decide Go. ADR-0026 §12. |
| `lock_login` | `p_email_hash text, p_until timestamp with time zone, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Bloquea los intentos de un correo (por su huella) hasta la hora indicada. ADR-0026 §9. |
| `lock_pin` | `p_company_id uuid, p_user_id uuid, p_until timestamp with time zone, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Bloquea el PIN de una persona hasta la hora indicada. ADR-0026 §5. |
| `login_state` | `p_email_hash text` | `TABLE(failed_count integer, locked_until timestamp with time zone)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Fallidos seguidos y bloqueo de un correo (por su huella). Siempre devuelve una fila: 0 y nulo si no hay intentos. ADR-0026 §9. |
| `password_hash` | `p_user_id uuid` | `text` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Hash de la contraseña de una persona activa (nulo si no tiene), para comprobar la actual antes de cambiarla. ADR-0026 §2. |
| `pause_device` | `p_device_id uuid, p_until timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Pausa los PIN de un dispositivo hasta la hora indicada (20 fallidos en 15 minutos). ADR-0026 §5. |
| `pin_state` | `p_company_id uuid, p_user_id uuid` | `TABLE(pin_hash text, is_temporary boolean, failed_count integer, locked_until timestamp with time zone, disabled_at timestamp with time zone)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Hash y estado del PIN de una persona en una empresa (temporal, fallidos, bloqueo, deshabilitado); vacío si no tiene. ADR-0026 §5. |
| `record_auth_event` | `p_kind text, p_user_id uuid, p_company_id uuid, p_device_id uuid, p_email_hash text, p_ip inet, p_user_agent text, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Agrega un evento al registro de accesos (sin contraseñas, PIN ni tokens), con el dispositivo si lo hubo. ADR-0026 §10. |
| `record_device_pin_failure` | `p_device_id uuid, p_window interval, p_now timestamp with time zone` | `integer` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Suma un PIN fallido al dispositivo en su ventana (la reinicia si ya pasó) y devuelve el total de la ventana. ADR-0026 §5. |
| `record_login_failure` | `p_email_hash text, p_now timestamp with time zone` | `integer` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Suma un intento fallido al correo (por su huella) y devuelve el total seguido. ADR-0026 §9. |
| `record_pin_failure` | `p_company_id uuid, p_user_id uuid, p_now timestamp with time zone` | `integer` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Suma un PIN fallido seguido a la persona y devuelve el total. ADR-0026 §5. |
| `redeem_pairing_code` | `p_code_hash text, p_token_hash text, p_now timestamp with time zone` | `TABLE(device_id uuid, company_id uuid, branch_id uuid)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Canjea un código de emparejamiento vigente: lo marca usado, pone el token nuevo al dispositivo y cierra sus sesiones. Vacío si el código no sirve. ADR-0026 §5. |
| `reset_login_failures` | `p_email_hash text, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Pone en cero los intentos fallidos de un correo y quita su bloqueo (tras un acierto). ADR-0026 §9. |
| `reset_pin_failures` | `p_company_id uuid, p_user_id uuid, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Pone en cero los PIN fallidos de una persona y quita su bloqueo (tras un acierto). ADR-0026 §5. |
| `revoke_device_sessions` | `p_device_id uuid, p_reason text, p_except uuid, p_now timestamp with time zone` | `integer` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Cierra las sesiones abiertas de un dispositivo salvo la indicada (nula = todas); devuelve cuántas. ADR-0026 §5. |
| `revoke_session` | `p_session_id uuid, p_reason text, p_now timestamp with time zone` | `boolean` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Cierra una sesión con su motivo; verdadero si estaba abierta. Nada se borra. ADR-0026 §1. |
| `revoke_user_pin_sessions` | `p_company_id uuid, p_user_id uuid, p_reason text, p_now timestamp with time zone` | `integer` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Cierra las sesiones de PIN abiertas de una persona en una empresa, en todos sus dispositivos; devuelve cuántas. Al cambiar o resetear su PIN. ADR-0026 §5. |
| `revoke_user_sessions` | `p_user_id uuid, p_reason text, p_except uuid, p_now timestamp with time zone` | `integer` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Cierra todas las sesiones abiertas de una persona, salvo la indicada (nula = todas); devuelve cuántas. ADR-0026 §1. |
| `session_by_id` | `p_session_id uuid` | `TABLE(id uuid, kind text, user_id uuid, company_id uuid, created_at timestamp with time zone, last_used_at timestamp with time zone, idle_timeout interval, expires_at timestamp with time zone, revoked_at timestamp with time zone, user_archived boolean, device_id uuid, device_branch_id uuid, device_archived boolean, must_change_pin boolean, revoked_reason text)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | La sesión con ese id (abierta o no), con las mismas columnas que session_by_token y por qué se cerró (vacío si sigue abierta). La usa el WebSocket para revisar que la sesión de una conexión siga abierta; Go decide si sirve. ADR-0034. |
| `session_by_token` | `p_token_hash text` | `TABLE(id uuid, kind text, user_id uuid, company_id uuid, created_at timestamp with time zone, last_used_at timestamp with time zone, idle_timeout interval, expires_at timestamp with time zone, revoked_at timestamp with time zone, user_archived boolean, device_id uuid, device_branch_id uuid, device_archived boolean, must_change_pin boolean)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | La sesión con esa huella de token (abierta o no), si su persona está archivada y, en las pin, su dispositivo, su sucursal y si se dio de baja; Go decide si sirve. ADR-0026 §1 y §5. |
| `session_user_info` | `p_user_id uuid` | `TABLE(id uuid, name text, email text)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Nombre y correo de una persona activa, para la respuesta de la sesión. Vacío si está archivada. |
| `set_password` | `p_user_id uuid, p_password_hash text, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Pone o cambia el hash argon2id de la contraseña de una persona. ADR-0026 §2. |
| `set_pin` | `p_company_id uuid, p_user_id uuid, p_pin_hash text, p_temporary boolean, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Pone o cambia el hash del PIN de una persona en una empresa (temporal o no) y pone en cero intentos y bloqueos. Falla si la persona no tiene una asignación activa en esa empresa. ADR-0026 §5. |
| `touch_device` | `p_device_id uuid, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Registra la última conexión de un dispositivo (vence a los 30 días sin conectarse). ADR-0026 §1. |
| `touch_session` | `p_session_id uuid, p_now timestamp with time zone` | `void` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Registra el último uso de una sesión abierta (recorre la caducidad por inactividad). ADR-0026 §1. |
| `use_realtime_ticket` | `p_token_hash text, p_now timestamp with time zone` | `TABLE(session_id uuid, company_id uuid, branch_id uuid, order_id uuid)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Gasta un boleto vigente y dice de qué sesión o de qué pedido es; ninguna fila si no existe, ya se usó o venció. ADR-0026 §12. |
| `user_companies` | `p_user_id uuid` | `TABLE(company_id uuid, name text)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Empresas activas donde la persona tiene una asignación activa (id y nombre), para elegir la de la sesión. ADR-0026 §3. |
| `user_id_by_email` | `p_email text` | `uuid` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Id de la persona activa con ese correo (nulo si no hay). Solo para cmd/admin; ninguna ruta de la API la usa. ADR-0026 §2. |

### Esquema `public`

| Tabla | RLS | Qué guarda |
|---|---|---|
| `approvals` | forzado | Autorización del administrador para una acción delicada (CU-024): la solicitud y el registro de quién pidió y quién autorizó. Su token es de un solo uso, dura 2 minutos y solo sirve para esa acción, objetivo, importe, sucursal y sesión. RLS por empresa. |
| `audit_log` | forzado | La bitácora de auditoría: quién hizo qué, cuándo, con qué motivo y quién lo autorizó. Se escribe en la misma transacción que el cambio y no se modifica ni se borra. RLS por empresa. |
| `auth_events` | forzado | Registro de accesos (ADR-0026 §10): inicios, fallos, bloqueos, cierres y cambios de contraseña. Nunca contraseñas ni tokens. Se guarda 12 meses. RLS forzado solo para umami_owner; leerlo desde la API llega con la pantalla de accesos. |
| `availability_blocks` | forzado | Un producto o una opción agotados en una sucursal, por día de entrega: «agotado por hoy» no bloquea un pedido programado para otro día (H6). Lo que no tiene precio no se bloquea aquí: no se ofrece por la regla de precio. RLS por empresa. |
| `branch_payment_options` | forzado | Formas de pago que una sucursal acepta en los pedidos en línea, por modalidad. Dejar de aceptar una la archiva; volver a aceptarla reactiva la misma fila. RLS por empresa. |
| `branch_price_overrides` | forzado | Otro precio para una regla en una sucursal. Cambia solo el importe: las condiciones son las de la regla, así que sigue coincidiendo exactamente una regla. RLS por empresa. |
| `branch_products` | forzado | Ajuste de un producto en una sucursal: si lo vende y en qué estación se prepara. Sin fila, la sucursal vende el producto en su estación del tipo products.station_kind. RLS por empresa. |
| `branch_settings` | forzado | Configuración de una sucursal, una fila por sucursal; sin fila, valen los valores de fábrica. Hoy, la de los pedidos en línea (CU-025, ADR-0030); los avisos de pedido sin atender llegan en la 1.5. RLS por empresa. |
| `branch_transfer_accounts` | forzado | La cuenta que una sucursal enseña a los clientes que pagan por transferencia (ADR-0033). Una vigente por sucursal; al cambiarla, la anterior se archiva y queda quién lo hizo. RLS por empresa. |
| `branches` | forzado | Sucursal de una empresa: donde se opera (pedidos, caja, cocina). RLS por empresa; la sucursal la filtran las consultas (ADR-0011). |
| `categories` | forzado | Sección del menú de una empresa (Ceviches, Micheladas, Refrescos). RLS por empresa. |
| `closed_days` | forzado | Días en que una sucursal no recibe pedidos en línea (festivos y cierres). No cancela las órdenes ya recibidas para ese día. RLS por empresa. |
| `companies` | forzado | Empresa (cliente de Umami): la raíz de la separación de datos. Cada fila de negocio pertenece a una empresa. RLS: solo se ve la empresa declarada en la transacción. |
| `currencies` | no | Catálogo c_Moneda del SAT (CFDI 4.0): monedas en las que puede operar una sucursal. Global, sin RLS; se actualiza con una migración nueva cuando el SAT publica otra versión. |
| `deliveries` | forzado | La entrega de una orden a domicilio, una por orden: a dónde va y cómo se calculó su envío (el importe es orders.delivery_fee_cents). El repartidor llega en la 3.4. Trae datos personales (domicilio y ubicación). RLS por empresa. |
| `delivery_rate_bands` | forzado | Un renglón del tarifario: hasta tantos kilómetros, tanto. No cambia: cambiar un precio guarda otra tabla. RLS por empresa. |
| `delivery_rate_tables` | forzado | Una tabla del tarifario de envío de una sucursal: la normal o la de lluvia. Al guardar otra, la anterior se archiva con sus renglones. RLS por empresa. |
| `delivery_settings` | forzado | Cómo cobra el envío una sucursal, una fila por sucursal; sin fila, valen los valores de fábrica y todo envío queda por confirmar (ADR-0032). Los precios están en delivery_rate_tables y el punto de partida, en branches.lat y lng. RLS por empresa. |
| `device_pairing_codes` | forzado | Códigos de emparejamiento de un solo uso (10 minutos, ADR-0026 §5). Solo su huella. RLS forzado con política solo para umami_owner: se canjean antes de saber la empresa, por las funciones de auth. |
| `device_stations` | forzado | Qué estaciones muestra una pantalla de cocina o de barra; una pantalla puede mostrar varias (CU-009). RLS por empresa. |
| `devices` | forzado | Dispositivo registrado en una sucursal (tablet, pantalla de cocina, caja, celular). El personal entra en él con su PIN (CU-023). RLS por empresa. |
| `domain_events` | forzado | Cada cambio que las pantallas tienen que saber (docs: estados.md; contrato: asyncapi.yaml), escrito en la misma transacción que el cambio. Con él se avisa por WebSocket y se le reenvía lo perdido a quien se reconecta (ADR-0034). No se modifica. RLS por empresa. |
| `event_counters` | forzado | El número del último evento de cada empresa (ADR-0034). Su fila es también el candado que pone en fila las transacciones que escriben eventos. RLS por empresa. |
| `folio_counters` | forzado | Último número de folio usado en una sucursal en un día de operación. Se incrementa dentro de la transacción que crea la orden: si algo falla, el número no se gasta. RLS por empresa. |
| `idempotency_keys` | forzado | Llaves de idempotencia de las escrituras (ADR-0013): la huella del cuerpo y la respuesta que se dio, para repetirla sin repetir el efecto. Por empresa y persona; caducan a las 24 horas. RLS por empresa. |
| `invitations` | forzado | Invitación por correo a una sucursal (CU-040, ADR-0026 §4): enlace de un solo uso que dura 7 días. La asignación se crea solo al aceptarla. RLS por empresa; antes de saber la empresa solo se llega por auth.invitation_company. |
| `login_attempts` | forzado | Intentos fallidos seguidos de inicio de sesión por correo (ADR-0026 §9). Un acierto los pone en cero. RLS forzado solo para umami_owner; la API la toca por las funciones de auth. |
| `membership_roles` | forzado | Los roles de una asignación. Una persona puede tener varios en la misma sucursal (CU-023) y roles distintos en sucursales distintas. RLS por empresa. |
| `memberships` | forzado | Asignación: una persona en una sucursal, con sus roles (membership_roles) y el permiso «Atender pedidos». Sin una asignación activa, la persona no ve nada de esa empresa. RLS por empresa. |
| `menu_snapshots` | forzado | Versión guardada del menú completo de una empresa y de los ajustes de cada sucursal. Cada «Guardar» del administrador crea una, que se puede consultar y restaurar (CU-022). RLS por empresa. |
| `option_group_variants` | forzado | A qué presentaciones aplica un grupo (el camarón de la michelada solo en las que llevan camarón). Si un grupo no tiene filas activas aquí, aplica a todas. RLS por empresa. |
| `option_groups` | forzado | Una pregunta al pedir un producto (marisco, sabor, picor), con cuántas respuestas se piden como mínimo y como máximo. Los grupos son del producto (ADR-0022). RLS por empresa. |
| `options` | forzado | Una respuesta posible de un grupo (pescado, sabor rojo, picor 2), con su recargo si lo tiene. RLS por empresa. |
| `order_item_options` | forzado | Las opciones de un artículo: las que eligió el cliente y las que se ponen solas (la opción por omisión de un grupo). RLS por empresa. |
| `order_item_taxes` | forzado | Los impuestos que traslada un artículo, copiados del perfil del producto al pedir: si la tasa cambia después, esta venta se desglosa y se factura con la suya (3.1). RLS por empresa. |
| `order_items` | forzado | Un artículo de la orden, con id propio: dos aguachiles con distinto picor son dos filas. Los nombres y el precio son los del momento en que se pidió. RLS por empresa. |
| `orders` | forzado | La orden: un servicio completo (una mesa, una venta de mostrador o un pedido). Desde la 1.4.3, los pedidos de la web. Trae datos personales del cliente (nombre y teléfono). RLS por empresa. |
| `payments` | forzado | El dinero de un pedido: cobros y devoluciones (estados.md §Pago). Cómo dijo el cliente que paga está en orders.payment_method; aquí, lo que de verdad pasó. Su turno (2.1) y su cuenta (2.4) llegan después. RLS por empresa. |
| `price_rule_conditions` | forzado | Una condición de una regla de precio. La regla coincide si se cumplen todas las suyas; una regla sin condiciones coincide siempre (para su presentación). No se modifican ni se borran: son parte de la regla. RLS por empresa. |
| `price_rules` | forzado | Cuánto cuesta una combinación de un producto: si se cumplen todas sus condiciones (price_rule_conditions), cuesta price_cents. Con cada combinación completa coincide exactamente una regla activa (ADR-0022). Sus condiciones no se editan: para cambiarlas se desactiva la regla y se crea otra, así un artículo ya pedido conserva la regla con la que se calculó. RLS por empresa. |
| `products` | forzado | Lo que vende una empresa (ceviche, michelada, Coca Cola). El menú es de la empresa; cada sucursal solo lo ajusta (branch_products). RLS por empresa. |
| `realtime_tickets` | forzado | Boletos sin usar para abrir el WebSocket (ADR-0026 §12): duran 30 segundos y sirven una vez. Usarlo lo borra, y pedir uno nuevo borra los vencidos: aquí nunca se acumulan. RLS forzado solo para umami_owner; la API los toca por las funciones de auth. |
| `service_hours` | forzado | Días y horas en que una sucursal recibe pedidos en línea: un rango de un día de operación en una modalidad, con una hora cada slot_minutes. Al guardar horarios nuevos, los anteriores se archivan. RLS por empresa. |
| `sessions` | forzado | Sesión iniciada (ADR-0026 §1): se busca por la huella del token en cada petición. Se cierra marcando revoked_at; nunca se borra. RLS forzado solo para umami_owner; la API la toca por las funciones de auth. |
| `staff_pins` | forzado | PIN de una persona en una empresa (CU-023, ADR-0026 §5): sirve en todas las sucursales de la empresa donde tenga asignación activa. RLS por empresa; umami_app lee todo menos pin_hash; el hash y las escrituras van por las funciones de auth. |
| `stations` | forzado | Lugar de una sucursal donde se prepara algo (barra fría, cocina caliente, barra de bebidas): recibe las comandas de su tipo. RLS por empresa. |
| `tax_factor_types` | no | Catálogo c_TipoFactor del SAT (CFDI 4.0): cómo se calcula un impuesto: Tasa (un porcentaje del importe), Cuota (una cantidad por unidad) o Exento (no se cobra). |
| `tax_objects` | no | Catálogo c_ObjetoImp del SAT (CFDI 4.0): si un concepto de la factura es objeto de impuesto y cómo se desglosa. |
| `tax_profile_lines` | forzado | Los impuestos que traslada un perfil, uno por renglón (la cerveza: IEPS e IVA). Solo traslados: las retenciones dependen del receptor de la factura y se resuelven al facturar (sesión 3.1). El valor tiene que estar en el catálogo c_TasaOCuota (catalog.ValidateTaxProfile). RLS por empresa. |
| `tax_profiles` | forzado | Perfil de impuesto de los productos de una empresa («IVA 16 %», «Cerveza: IEPS 26.5 % e IVA 16 %»): si es objeto de impuesto y, en tax_profile_lines, qué impuestos se trasladan. RLS por empresa. |
| `tax_rates` | no | Catálogo c_TasaOCuota del SAT (CFDI 4.0): los valores de tasa o cuota permitidos para cada impuesto y factor, fijos o en un rango, y si sirven para traslado o retención. |
| `taxes` | no | Catálogo c_Impuesto del SAT (CFDI 4.0): los impuestos que se pueden trasladar o retener en una factura. |
| `user_credentials` | forzado | Contraseña de una persona (argon2id). Es de la persona, no de una empresa: no lleva company_id. RLS forzado solo para umami_owner; la API no tiene permisos y la toca por las funciones de auth (ADR-0026 §2 y §3). |
| `users` | forzado | Persona que entra a Umami. Identidad global: puede trabajar en varias empresas. RLS: solo se ven las personas con una asignación (memberships) en la empresa declarada. |
| `variants` | forzado | Presentación de un producto con nombre propio (½ litro, litro, kilo, pieza, tipo de michelada). Todo producto tiene al menos una. RLS por empresa. |

#### `public.approvals`

Autorización del administrador para una acción delicada (CU-024): la solicitud y el registro de quién pidió y quién autorizó. Su token es de un solo uso, dura 2 minutos y solo sirve para esa acción, objetivo, importe, sucursal y sesión. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la autorización (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal donde se hace la acción (branches.id, de la misma empresa). |
| `action` | `text` | no | — | La acción delicada (ApprovalAction del contrato): cancelar un platillo preparado, descuento, reabrir cuenta, salida de caja, corte con diferencia, reabrir turno, preparar antes de confirmar la transferencia, anular una entrega, mover un artículo enviado, devolver dinero o mandar un pedido sin haber recibido el dinero. |
| `subject_type` | `text` | sí | — | Qué tipo de cosa toca la acción (order, order_item, check, payment, delivery, shift); nulo si crea algo nuevo (una salida de caja). |
| `subject_id` | `uuid` | sí | — | El id de lo que toca la acción; nulo junto con subject_type. |
| `amount_cents` | `bigint` | sí | — | Importe autorizado en centavos (descuento, salida, devolución): la acción no puede usar uno mayor. Nulo si la acción no tiene importe. |
| `mode` | `text` | no | — | local (el administrador escribe su PIN en ese dispositivo) o remote (desde el suyo, 2.2.3). |
| `status` | `text` | no | — | pending, granted, denied, expired o used (estados.md §Autorización). |
| `requested_by` | `uuid` | no | — | Quien intentó la acción y pidió la autorización (users.id). |
| `requested_session_id` | `uuid` | no | — | La sesión que la pidió (sessions.id): el token solo sirve desde ella. |
| `decided_by` | `uuid` | sí | — | El administrador que aprobó o negó (users.id); nulo mientras está pendiente o si venció. |
| `reason` | `text` | sí | — | Por qué se pidió (hasta 200 caracteres); nulo si no se dijo. |
| `token_hash` | `text` | sí | — | Huella SHA-256 (hexadecimal) del token uma_…; nunca el token. Nula mientras no se aprueba. |
| `token_expires_at` | `timestamp with time zone` | sí | — | Hasta cuándo sirve el token (UTC): 2 minutos después de aprobarse. |
| `expires_at` | `timestamp with time zone` | sí | — | Hasta cuándo espera respuesta una solicitud remota (5 minutos); nulo en local, que nace aprobada. |
| `decided_at` | `timestamp with time zone` | sí | — | Cuándo se aprobó o negó (UTC). |
| `used_at` | `timestamp with time zone` | sí | — | Cuándo se hizo la acción con el token (UTC); nulo si todavía no. |
| `created_at` | `timestamp with time zone` | no | — | Cuándo se pidió (UTC). |

**Restricciones:**

- `approvals_action_check`: `CHECK ((action = ANY (ARRAY['cancel_prepared_item'::text, 'apply_discount'::text, 'reopen_paid_check'::text, 'cash_out'::text, 'close_shift_with_difference'::text, 'reopen_shift'::text, 'prepare_before_transfer_confirmed'::text, 'void_failed_delivery'::text, 'move_sent_item'::text, 'refund'::text, 'dispatch_without_payment'::text])))`
- `approvals_amount_cents_check`: `CHECK ((amount_cents >= 0))`
- `approvals_check`: `CHECK (((subject_type IS NULL) = (subject_id IS NULL)))`
- `approvals_check1`: `CHECK (((status <> ALL (ARRAY['granted'::text, 'used'::text])) OR ((decided_by IS NOT NULL) AND (token_hash IS NOT NULL) AND (token_expires_at IS NOT NULL))))`
- `approvals_check2`: `CHECK (((status = 'used'::text) = (used_at IS NOT NULL)))`
- `approvals_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `approvals_company_id_id_key`: `UNIQUE (company_id, id)`
- `approvals_company_id_requested_session_id_fkey`: `FOREIGN KEY (company_id, requested_session_id) REFERENCES sessions(company_id, id)`
- `approvals_decided_by_fkey`: `FOREIGN KEY (decided_by) REFERENCES users(id)`
- `approvals_mode_check`: `CHECK ((mode = ANY (ARRAY['local'::text, 'remote'::text])))`
- `approvals_pkey`: `PRIMARY KEY (id)`
- `approvals_reason_check`: `CHECK (((reason <> ''::text) AND (length(reason) <= 200)))`
- `approvals_requested_by_fkey`: `FOREIGN KEY (requested_by) REFERENCES users(id)`
- `approvals_status_check`: `CHECK ((status = ANY (ARRAY['pending'::text, 'granted'::text, 'denied'::text, 'expired'::text, 'used'::text])))`
- `approvals_subject_type_check`: `CHECK ((subject_type = ANY (ARRAY['order'::text, 'order_item'::text, 'check'::text, 'payment'::text, 'delivery'::text, 'shift'::text])))`
- `approvals_token_hash_check`: `CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text))`
- `approvals_token_hash_key`: `UNIQUE (token_hash)`

**Índices:**

- `CREATE INDEX approvals_branch_status_idx ON public.approvals USING btree (company_id, branch_id, status, created_at)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.audit_log`

La bitácora de auditoría: quién hizo qué, cuándo, con qué motivo y quién lo autorizó. Se escribe en la misma transacción que el cambio y no se modifica ni se borra. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | sí | — | Sucursal (branches.id, de la misma empresa); nula si la acción fue de toda la empresa. |
| `actor_id` | `uuid` | sí | — | Quién lo hizo (users.id); nulo si fue el sistema. |
| `device_id` | `uuid` | sí | — | Desde qué dispositivo emparejado (devices.id); nulo si fue con una sesión de correo y contraseña. |
| `action` | `text` | no | — | Qué se hizo, con el mismo nombre que su evento: order.cancelled, payment.confirmed… |
| `entity_type` | `text` | no | — | Qué tipo de cosa cambió: order, payment, delivery… |
| `entity_id` | `uuid` | no | — | El id de lo que cambió, en la tabla de su tipo. |
| `before` | `jsonb` | no | — | Solo los datos que cambiaron, con su valor de antes. Sin datos personales del cliente: esto no se puede borrar. |
| `after` | `jsonb` | no | — | Los mismos datos con su valor de después. |
| `reason` | `text` | sí | — | El motivo que escribió quien lo hizo; nulo si la acción no lo pide. Es texto libre: puede traer datos del cliente aunque se pida no escribirlos (P-007). |
| `approval_id` | `uuid` | sí | — | La autorización que se usó (approvals.id, CU-024); nula si no hizo falta. |
| `authorized_by` | `uuid` | sí | — | El administrador que autorizó con su PIN (users.id); nulo si no hizo falta. |
| `request_id` | `text` | sí | — | El X-Request-Id de la petición, para encontrarla en los registros del servidor. |
| `occurred_at` | `timestamp with time zone` | no | — | Cuándo pasó (UTC). |

**Restricciones:**

- `audit_log_action_check`: `CHECK ((action ~ '^[a-z_]+\.[a-z_]+$'::text))`
- `audit_log_actor_id_fkey`: `FOREIGN KEY (actor_id) REFERENCES users(id)`
- `audit_log_after_check`: `CHECK ((jsonb_typeof(after) = 'object'::text))`
- `audit_log_authorized_by_fkey`: `FOREIGN KEY (authorized_by) REFERENCES users(id)`
- `audit_log_before_check`: `CHECK ((jsonb_typeof(before) = 'object'::text))`
- `audit_log_check`: `CHECK (((approval_id IS NULL) = (authorized_by IS NULL)))`
- `audit_log_company_id_approval_id_fkey`: `FOREIGN KEY (company_id, approval_id) REFERENCES approvals(company_id, id)`
- `audit_log_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `audit_log_company_id_device_id_fkey`: `FOREIGN KEY (company_id, device_id) REFERENCES devices(company_id, id)`
- `audit_log_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `audit_log_entity_type_check`: `CHECK ((entity_type ~ '^[a-z_]+$'::text))`
- `audit_log_pkey`: `PRIMARY KEY (id)`
- `audit_log_reason_check`: `CHECK ((reason <> ''::text))`

**Índices:**

- `CREATE INDEX audit_log_entity_idx ON public.audit_log USING btree (company_id, entity_type, entity_id, occurred_at)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT.

#### `public.auth_events`

Registro de accesos (ADR-0026 §10): inicios, fallos, bloqueos, cierres y cambios de contraseña. Nunca contraseñas ni tokens. Se guarda 12 meses. RLS forzado solo para umami_owner; leerlo desde la API llega con la pantalla de accesos.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del evento (UUIDv7: ordena por tiempo). |
| `kind` | `text` | no | — | Qué pasó: inicio de sesión (login_*), cierres (logged_out*), company_selected, contraseña (password_*), PIN (pin_*), dispositivos (device_paired, device_revoked), staff_created, approval_granted o invitaciones (invitation_created, con quien invitó; invitation_accepted, con quien aceptó). |
| `user_id` | `uuid` | sí | — | La persona (users.id), si se sabe; nula en un inicio fallido con un correo desconocido. |
| `company_id` | `uuid` | sí | — | La empresa (companies.id), si ya se sabía; nula antes de elegirla. |
| `email_hash` | `text` | sí | — | Huella del correo normalizado en los intentos de inicio de sesión; nunca el correo en claro. |
| `ip` | `inet` | sí | — | IP de la petición (dato personal, P-007). |
| `user_agent` | `text` | sí | — | Navegador o app de la petición (hasta 512 caracteres). |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo pasó (UTC). |
| `device_id` | `uuid` | sí | — | El dispositivo donde pasó (devices.id, de la misma empresa); nulo si no fue en un dispositivo emparejado. |

**Restricciones:**

- `auth_events_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `auth_events_device_fkey`: `FOREIGN KEY (company_id, device_id) REFERENCES devices(company_id, id)`
- `auth_events_email_hash_check`: `CHECK ((email_hash ~ '^[0-9a-f]{64}$'::text))`
- `auth_events_kind_check`: `CHECK ((kind = ANY (ARRAY['login_succeeded'::text, 'login_failed'::text, 'login_locked'::text, 'logged_out'::text, 'logged_out_everywhere'::text, 'company_selected'::text, 'password_changed'::text, 'password_reset_by_admin'::text, 'pin_succeeded'::text, 'pin_failed'::text, 'pin_locked'::text, 'pin_disabled'::text, 'pin_changed'::text, 'pin_reset_by_admin'::text, 'device_paired'::text, 'device_revoked'::text, 'staff_created'::text, 'approval_granted'::text, 'invitation_created'::text, 'invitation_accepted'::text])))`
- `auth_events_pkey`: `PRIMARY KEY (id)`
- `auth_events_user_agent_check`: `CHECK ((length(user_agent) <= 512))`
- `auth_events_user_id_fkey`: `FOREIGN KEY (user_id) REFERENCES users(id)`

**Índices:**

- `CREATE INDEX auth_events_created_at_idx ON public.auth_events USING btree (created_at)`

**Políticas de RLS:**

- `auth_functions_only` (permissive, ALL, para umami_owner): usa `true`; al escribir, `true`

**Dueño:** `umami_owner`. **Permisos:** ninguno además del dueño.

#### `public.availability_blocks`

Un producto o una opción agotados en una sucursal, por día de entrega: «agotado por hoy» no bloquea un pedido programado para otro día (H6). Lo que no tiene precio no se bloquea aquí: no se ofrece por la regla de precio. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del bloqueo (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal donde está agotado (branches.id, de la misma empresa). |
| `product_id` | `uuid` | sí | — | El producto agotado (products.id); nulo si lo agotado es una opción. |
| `option_id` | `uuid` | sí | — | La opción agotada (options.id), por ejemplo el pulpo; nula si lo agotado es un producto. |
| `from_date` | `date` | no | — | Primer día de entrega (día de operación de la sucursal) en que está agotado. |
| `to_date` | `date` | sí | — | Último día de entrega en que está agotado; nulo = hasta que alguien lo reactive. |
| `reason` | `text` | sí | — | Por qué («se acabó el pulpo»); nulo si no se escribió. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se quitó el bloqueo antes de tiempo; nulo si sigue. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién marcó el agotado (users.id); nulo si lo hizo el sistema. |

**Restricciones:**

- `availability_blocks_check`: `CHECK ((num_nonnulls(product_id, option_id) = 1))`
- `availability_blocks_check1`: `CHECK (((to_date IS NULL) OR (to_date >= from_date)))`
- `availability_blocks_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `availability_blocks_company_id_option_id_fkey`: `FOREIGN KEY (company_id, option_id) REFERENCES options(company_id, id)`
- `availability_blocks_company_id_product_id_fkey`: `FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id)`
- `availability_blocks_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `availability_blocks_pkey`: `PRIMARY KEY (id)`
- `availability_blocks_reason_check`: `CHECK ((reason <> ''::text))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.branch_payment_options`

Formas de pago que una sucursal acepta en los pedidos en línea, por modalidad. Dejar de aceptar una la archiva; volver a aceptarla reactiva la misma fila. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `service_mode` | `text` | no | — | Modalidad: pickup (para recoger) o delivery (a domicilio). |
| `method` | `text` | no | — | Cómo paga el cliente: cash (efectivo) o transfer (transferencia). La tarjeta y el pago en línea llegan en la 3.2. |
| `timing` | `text` | no | — | Cuándo paga: prepay (por adelantado, antes de preparar) u on_receipt (al recibir o recoger). |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se dejó de aceptar; nulo si se acepta. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién la agregó (users.id); nulo si lo hizo la semilla o el sistema. |

**Restricciones:**

- `branch_payment_options_check`: `CHECK (((method <> 'cash'::text) OR (timing = 'on_receipt'::text)))`
- `branch_payment_options_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `branch_payment_options_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `branch_payment_options_method_check`: `CHECK ((method = ANY (ARRAY['cash'::text, 'transfer'::text])))`
- `branch_payment_options_pkey`: `PRIMARY KEY (branch_id, service_mode, method, timing)`
- `branch_payment_options_service_mode_check`: `CHECK ((service_mode = ANY (ARRAY['pickup'::text, 'delivery'::text])))`
- `branch_payment_options_timing_check`: `CHECK ((timing = ANY (ARRAY['prepay'::text, 'on_receipt'::text])))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.branch_price_overrides`

Otro precio para una regla en una sucursal. Cambia solo el importe: las condiciones son las de la regla, así que sigue coincidiendo exactamente una regla. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal con otro precio (branches.id, de la misma empresa). |
| `rule_id` | `uuid` | no | — | La regla del menú de la empresa (price_rules.id). |
| `price_cents` | `bigint` | no | — | Precio en centavos con IVA incluido en esta sucursal, en lugar de price_rules.price_cents. Mayor que cero. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se quitó el ajuste (la sucursal vuelve al precio de la empresa); nulo si está vigente. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién hizo el ajuste (users.id); nulo si lo hizo la semilla o el sistema. |

**Restricciones:**

- `branch_price_overrides_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `branch_price_overrides_company_id_rule_id_fkey`: `FOREIGN KEY (company_id, rule_id) REFERENCES price_rules(company_id, id)`
- `branch_price_overrides_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `branch_price_overrides_pkey`: `PRIMARY KEY (branch_id, rule_id)`
- `branch_price_overrides_price_cents_check`: `CHECK ((price_cents > 0))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.branch_products`

Ajuste de un producto en una sucursal: si lo vende y en qué estación se prepara. Sin fila, la sucursal vende el producto en su estación del tipo products.station_kind. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `product_id` | `uuid` | no | — | El producto del menú de la empresa (products.id). |
| `enabled` | `boolean` | no | `true` | Falso si la sucursal no vende este producto (no se ofrece ahí). |
| `station_id` | `uuid` | sí | — | Estación de esta sucursal donde se prepara (stations.id, de la misma sucursal); nula = la de su tipo. |
| `sort` | `integer` | sí | — | Orden propio del producto en esta sucursal; nulo = el de la empresa. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién hizo el ajuste (users.id); nulo si lo hizo la semilla o el sistema. |

**Restricciones:**

- `branch_products_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `branch_products_company_id_branch_id_station_id_fkey`: `FOREIGN KEY (company_id, branch_id, station_id) REFERENCES stations(company_id, branch_id, id)`
- `branch_products_company_id_product_id_fkey`: `FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id)`
- `branch_products_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `branch_products_pkey`: `PRIMARY KEY (branch_id, product_id)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.branch_settings`

Configuración de una sucursal, una fila por sucursal; sin fila, valen los valores de fábrica. Hoy, la de los pedidos en línea (CU-025, ADR-0030); los avisos de pedido sin atender llegan en la 1.5. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa de la sucursal (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `online_orders_paused` | `boolean` | no | `false` | Verdadero si el administrador pausó los pedidos en línea: la web no crea órdenes hasta que se reanuden. No afecta a sala, mostrador ni a las órdenes ya recibidas. |
| `online_cutoff_time` | `time without time zone` | sí | — | Hora de corte, en el reloj de la sucursal: hasta esa hora del día de operación anterior se puede pedir para un día. No aplica a los pedidos del mismo día. Nula = sin corte. |
| `prep_minutes` | `integer` | no | `30` | Minutos de preparación (de fábrica, 30): la anticipación mínima de una hora de hoy y cuánto antes pasa a cocina un pedido programado (CU-010). |
| `max_days_ahead` | `integer` | no | `14` | Con cuántos días de operación de anticipación se puede programar un pedido (de fábrica, 14); 0 = solo para hoy. |
| `online_version` | `integer` | no | `0` | Cuántas veces se guardó la configuración de pedidos en línea (corte, minutos, días, formas de pago y horarios). Es el ETag con que dos personas no se pisan; pausar o cerrar un día no la cambia. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `updated_by` | `uuid` | sí | — | Quién hizo el último cambio (users.id); nulo si lo hizo la semilla o el sistema. |
| `whatsapp_phone` | `text` | sí | — | WhatsApp de la sucursal para sus clientes, con código de país (+523120000000); nulo si no tiene y no se ofrece escribirle. Es aparte de branches.phone, que puede ser fijo. Cambia con online_version. |

**Restricciones:**

- `branch_settings_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `branch_settings_max_days_ahead_check`: `CHECK (((max_days_ahead >= 0) AND (max_days_ahead <= 60)))`
- `branch_settings_online_version_check`: `CHECK ((online_version >= 0))`
- `branch_settings_pkey`: `PRIMARY KEY (branch_id)`
- `branch_settings_prep_minutes_check`: `CHECK (((prep_minutes >= 0) AND (prep_minutes <= 1440)))`
- `branch_settings_updated_by_fkey`: `FOREIGN KEY (updated_by) REFERENCES users(id)`
- `branch_settings_whatsapp_phone_check`: `CHECK ((whatsapp_phone ~ '^\+[1-9][0-9]{9,14}$'::text))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.branch_transfer_accounts`

La cuenta que una sucursal enseña a los clientes que pagan por transferencia (ADR-0033). Una vigente por sucursal; al cambiarla, la anterior se archiva y queda quién lo hizo. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `bank_name` | `text` | no | — | Banco, como lo busca el cliente en su app; hasta 60 caracteres. |
| `holder_name` | `text` | no | — | Titular, como aparece al transferir; hasta 120 caracteres. |
| `clabe` | `character(18)` | no | — | CLABE interbancaria, 18 dígitos. El último es su dígito verificador y lo revisa Go antes de guardar. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se cambió por otra o se quitó; nulo si está vigente. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién la puso (users.id); nulo si lo hizo la semilla o el sistema. |
| `archived_by` | `uuid` | sí | — | Quién la cambió o la quitó (users.id); nulo si está vigente o si lo hizo la semilla o el sistema. |

**Restricciones:**

- `branch_transfer_accounts_archived_by_fkey`: `FOREIGN KEY (archived_by) REFERENCES users(id)`
- `branch_transfer_accounts_bank_name_check`: `CHECK (((bank_name <> ''::text) AND (char_length(bank_name) <= 60)))`
- `branch_transfer_accounts_clabe_check`: `CHECK ((clabe ~ '^[0-9]{18}$'::text))`
- `branch_transfer_accounts_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `branch_transfer_accounts_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `branch_transfer_accounts_holder_name_check`: `CHECK (((holder_name <> ''::text) AND (char_length(holder_name) <= 120)))`
- `branch_transfer_accounts_pkey`: `PRIMARY KEY (id)`

**Índices:**

- `CREATE UNIQUE INDEX branch_transfer_accounts_current_key ON public.branch_transfer_accounts USING btree (branch_id) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT. `umami_app`: UPDATE solo en (archived_at, updated_at, archived_by).

#### `public.branches`

Sucursal de una empresa: donde se opera (pedidos, caja, cocina). RLS por empresa; la sucursal la filtran las consultas (ADR-0011).

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la sucursal (UUIDv7, ADR-0013). Es el branch_id de las tablas de sucursal. |
| `company_id` | `uuid` | no | — | Empresa a la que pertenece la sucursal (companies.id). |
| `name` | `text` | no | — | Nombre de la sucursal que ve el personal y el cliente. |
| `folio_prefix` | `text` | no | — | Prefijo de los folios legibles de la sucursal (por ejemplo MACH), único dentro de la empresa; mayúsculas y dígitos, hasta 8. |
| `timezone` | `text` | no | `'America/Mexico_City'::text` | Zona horaria de la sucursal en formato IANA (America/Mexico_City); con ella se calculan horarios y el día de operación. |
| `business_day_starts_at` | `time without time zone` | no | — | Hora local en la que empieza el día de operación: lo vendido antes de esa hora cuenta para el día anterior (la operación pasa de la medianoche). |
| `currency` | `character(3)` | no | `'MXN'::bpchar` | Moneda funcional de la sucursal; clave del catálogo c_Moneda del SAT (currencies.code). Las órdenes, los pagos y los movimientos de caja guardan una copia. |
| `address` | `text` | sí | — | Domicilio de la sucursal en texto libre; nulo si no se ha capturado. |
| `lat` | `numeric(9,6)` | sí | — | Latitud de la sucursal en grados (WGS 84), origen del cálculo de envío; nula junto con lng si no se ha capturado. |
| `lng` | `numeric(9,6)` | sí | — | Longitud de la sucursal en grados (WGS 84); nula junto con lat si no se ha capturado. |
| `phone` | `text` | sí | — | Teléfono de la sucursal para los clientes; nulo si no se ha capturado. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó la sucursal; nulo si está activa. Nada se borra. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC); la actualiza cada consulta que la cambia. |
| `created_by` | `uuid` | sí | — | Quién creó la sucursal (users.id); nulo si la creó la semilla o el sistema. |
| `slug` | `text` | sí | — | Dirección pública de la página de pedidos de la sucursal (/el-machin): de 3 a 40 letras minúsculas sin acentos, números y guiones sueltos; única en todo Umami entre las sucursales no archivadas. Nula si la sucursal no tiene página. ADR-0029. |

**Restricciones:**

- `branches_address_check`: `CHECK ((address <> ''::text))`
- `branches_check`: `CHECK (((lat IS NULL) = (lng IS NULL)))`
- `branches_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `branches_company_id_folio_prefix_key`: `UNIQUE (company_id, folio_prefix)`
- `branches_company_id_id_key`: `UNIQUE (company_id, id)`
- `branches_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `branches_currency_fkey`: `FOREIGN KEY (currency) REFERENCES currencies(code)`
- `branches_folio_prefix_check`: `CHECK ((folio_prefix ~ '^[A-Z0-9]{1,8}$'::text))`
- `branches_lat_check`: `CHECK (((lat >= ('-90'::integer)::numeric) AND (lat <= (90)::numeric)))`
- `branches_lng_check`: `CHECK (((lng >= ('-180'::integer)::numeric) AND (lng <= (180)::numeric)))`
- `branches_name_check`: `CHECK ((name <> ''::text))`
- `branches_phone_check`: `CHECK ((phone <> ''::text))`
- `branches_pkey`: `PRIMARY KEY (id)`
- `branches_slug_check`: `CHECK (((slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'::text) AND ((char_length(slug) >= 3) AND (char_length(slug) <= 40))))`
- `branches_timezone_check`: `CHECK ((timezone <> ''::text))`

**Índices:**

- `CREATE UNIQUE INDEX branches_slug_key ON public.branches USING btree (slug) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`
- `definer_functions_read` (permissive, SELECT, para umami_owner): usa `true`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.categories`

Sección del menú de una empresa (Ceviches, Micheladas, Refrescos). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la sección (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa dueña del menú (companies.id). |
| `name` | `text` | no | — | Nombre de la sección como lo ve el cliente; único en la empresa. |
| `sort` | `integer` | no | `0` | Orden en el menú: de menor a mayor. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó la sección; nulo si está activa. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién creó la sección (users.id); nulo si la creó la semilla o el sistema. |

**Restricciones:**

- `categories_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `categories_company_id_id_key`: `UNIQUE (company_id, id)`
- `categories_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `categories_name_check`: `CHECK ((name <> ''::text))`
- `categories_pkey`: `PRIMARY KEY (id)`

**Índices:**

- `CREATE UNIQUE INDEX categories_company_id_name_key ON public.categories USING btree (company_id, name) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.closed_days`

Días en que una sucursal no recibe pedidos en línea (festivos y cierres). No cancela las órdenes ya recibidas para ese día. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `day` | `date` | no | — | Día de operación cerrado. |
| `reason` | `text` | sí | — | Por qué se cierra («Navidad»), para el personal, hasta 120 caracteres; nulo si no se dijo. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se volvió a abrir el día; nulo si sigue cerrado. Cerrarlo otra vez reactiva la misma fila. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién cerró el día (users.id); nulo si lo hizo la semilla o el sistema. |
| `updated_by` | `uuid` | sí | — | Quién hizo el último cambio: cerrar el día, cambiar el motivo o volver a abrirlo (users.id); nulo si lo hizo la semilla o el sistema, o si fue antes de la migración 00016. |

**Restricciones:**

- `closed_days_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `closed_days_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `closed_days_pkey`: `PRIMARY KEY (branch_id, day)`
- `closed_days_reason_check`: `CHECK (((reason <> ''::text) AND (char_length(reason) <= 120)))`
- `closed_days_updated_by_fkey`: `FOREIGN KEY (updated_by) REFERENCES users(id)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.companies`

Empresa (cliente de Umami): la raíz de la separación de datos. Cada fila de negocio pertenece a una empresa. RLS: solo se ve la empresa declarada en la transacción.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la empresa (UUIDv7, ADR-0013). Es el company_id de todas las demás tablas. |
| `name` | `text` | no | — | Nombre comercial con el que se conoce a la empresa. |
| `legal_name` | `text` | sí | — | Razón social o nombre fiscal; nulo hasta que se capturen los datos fiscales. |
| `rfc` | `text` | sí | — | RFC de la empresa (12 caracteres persona moral, 13 persona física), en mayúsculas; nulo hasta que se capture. |
| `plan` | `text` | sí | — | Plan contratado de Umami (venta como SaaS, fase 4); nulo mientras no hay planes. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó la empresa; nulo si está activa. Nada se borra (convenciones del modelo). |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC); la actualiza cada consulta que la cambia. |
| `created_by` | `uuid` | sí | — | Quién creó la empresa (users.id); nulo si la creó la semilla o el sistema. |
| `logo_url` | `text` | sí | — | Dirección https del logo del restaurante (hasta 2048 caracteres), para la web de pedidos; nula si no tiene y la página muestra solo el nombre. Subir imágenes a Umami llega en la 1.6.1 (P-076). ADR-0029. |
| `brand_color` | `text` | sí | — | Color del restaurante en hexadecimal y minúsculas (#rrggbb), para la web de pedidos; nulo si no tiene y se usa el acento de Umami. Con poco contraste se usa solo de adorno. ADR-0029. |

**Restricciones:**

- `companies_brand_color_check`: `CHECK ((brand_color ~ '^#[0-9a-f]{6}$'::text))`
- `companies_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `companies_legal_name_check`: `CHECK ((legal_name <> ''::text))`
- `companies_logo_url_check`: `CHECK (((logo_url ~ '^https://[^\s]+$'::text) AND (char_length(logo_url) <= 2048)))`
- `companies_name_check`: `CHECK ((name <> ''::text))`
- `companies_pkey`: `PRIMARY KEY (id)`
- `companies_plan_check`: `CHECK ((plan <> ''::text))`
- `companies_rfc_check`: `CHECK ((rfc ~ '^[A-ZÑ&]{3,4}[0-9]{6}[A-Z0-9]{3}$'::text))`

**Políticas de RLS:**

- `auth_functions_read` (permissive, SELECT, para umami_owner): usa `true`
- `company_isolation` (permissive, ALL, para public): usa `(id = current_company_id())`; al escribir, `(id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.currencies`

Catálogo c_Moneda del SAT (CFDI 4.0): monedas en las que puede operar una sucursal. Global, sin RLS; se actualiza con una migración nueva cuando el SAT publica otra versión.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `code` | `character(3)` | no | — | Clave de la moneda en el catálogo c_Moneda del SAT (código ISO 4217), por ejemplo MXN. |
| `name` | `text` | no | — | Descripción de la moneda tal como la publica el SAT. |
| `decimals` | `smallint` | no | — | Decimales que admite la moneda en el CFDI, según el SAT (MXN: 2). Los importes se guardan en la unidad mínima (centavos, ADR-0012). |
| `variation_percent` | `smallint` | sí | — | Porcentaje de variación que el SAT permite en el tipo de cambio del CFDI; nulo si el SAT no lo define. |
| `valid_from` | `date` | no | — | Fecha de inicio de vigencia de la moneda en el catálogo del SAT. |
| `valid_to` | `date` | sí | — | Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente. |

**Restricciones:**

- `currencies_check`: `CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)))`
- `currencies_code_check`: `CHECK ((code ~ '^[A-Z]{3}$'::text))`
- `currencies_decimals_check`: `CHECK (((decimals >= 0) AND (decimals <= 4)))`
- `currencies_name_check`: `CHECK ((name <> ''::text))`
- `currencies_pkey`: `PRIMARY KEY (code)`
- `currencies_variation_percent_check`: `CHECK (((variation_percent >= 0) AND (variation_percent <= 100)))`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: SELECT.

#### `public.deliveries`

La entrega de una orden a domicilio, una por orden: a dónde va y cómo se calculó su envío (el importe es orders.delivery_fee_cents). El repartidor llega en la 3.4. Trae datos personales (domicilio y ubicación). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la entrega (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `order_id` | `uuid` | no | — | La orden (orders.id, de la misma sucursal). |
| `status` | `text` | no | `'pending'::text` | Estado (estados.md §Entrega): pending, requested, out, delivered, failed o cancelled. |
| `address_text` | `text` | no | — | Domicilio como lo escribió el cliente, hasta 300 caracteres. Dato personal. |
| `address_references` | `text` | sí | — | Señas para encontrarlo («portón azul»), hasta 200 caracteres; nulas si no hay. Dato personal. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `address_lat` | `numeric(9,6)` | sí | — | Latitud que marcó el cliente en el mapa (WGS 84, grados); nula junto con address_lng si no la marcó. Dato personal. |
| `address_lng` | `numeric(9,6)` | sí | — | Longitud que marcó el cliente en el mapa (WGS 84, grados). Dato personal. |
| `distance_m` | `integer` | sí | — | Metros por calle con que se calculó el envío: la línea recta por el factor de calles. Nulo si no se pudo calcular. |
| `charged_km` | `integer` | sí | — | Kilómetros cobrados. Nulo si no se pudo calcular. |
| `rate_kind` | `text` | sí | — | Tarifa que aplicó al pedir: normal o rain (lluvia). Nula si no se pudo calcular. |
| `attempts` | `integer` | no | `0` | Cuántas veces se ha pedido repartidor. El detalle de cada viaje (quién y cuánto cobró) llega en la 3.4. |
| `requested_at` | `timestamp with time zone` | sí | — | Cuándo se pidió repartidor por última vez (UTC). |
| `out_at` | `timestamp with time zone` | sí | — | Cuándo salió (UTC). Vuelve a ser nulo si no se pudo entregar. |
| `delivered_at` | `timestamp with time zone` | sí | — | Cuándo se entregó (UTC). |
| `failure_reason` | `text` | sí | — | Por qué no se pudo entregar la última vez (hasta 200 caracteres). Es para el personal: el cliente no lo ve. |

**Restricciones:**

- `deliveries_address_lat_check`: `CHECK (((address_lat >= ('-90'::integer)::numeric) AND (address_lat <= (90)::numeric)))`
- `deliveries_address_lng_check`: `CHECK (((address_lng >= ('-180'::integer)::numeric) AND (address_lng <= (180)::numeric)))`
- `deliveries_address_references_check`: `CHECK (((address_references <> ''::text) AND (char_length(address_references) <= 200)))`
- `deliveries_address_text_check`: `CHECK (((address_text <> ''::text) AND (char_length(address_text) <= 300)))`
- `deliveries_attempts_check`: `CHECK ((attempts >= 0))`
- `deliveries_charged_km_check`: `CHECK ((charged_km >= 1))`
- `deliveries_company_id_branch_id_order_id_fkey`: `FOREIGN KEY (company_id, branch_id, order_id) REFERENCES orders(company_id, branch_id, id)`
- `deliveries_distance_m_check`: `CHECK ((distance_m >= 0))`
- `deliveries_failure_reason_check`: `CHECK (((failure_reason <> ''::text) AND (char_length(failure_reason) <= 200)))`
- `deliveries_location_check`: `CHECK (((address_lat IS NULL) = (address_lng IS NULL)))`
- `deliveries_order_id_key`: `UNIQUE (order_id)`
- `deliveries_pkey`: `PRIMARY KEY (id)`
- `deliveries_quote_check`: `CHECK ((((distance_m IS NULL) = (charged_km IS NULL)) AND ((distance_m IS NULL) = (rate_kind IS NULL)) AND ((distance_m IS NULL) OR (address_lat IS NOT NULL))))`
- `deliveries_rate_kind_check`: `CHECK ((rate_kind = ANY (ARRAY['normal'::text, 'rain'::text])))`
- `deliveries_status_check`: `CHECK ((status = ANY (ARRAY['pending'::text, 'requested'::text, 'out'::text, 'delivered'::text, 'failed'::text, 'cancelled'::text])))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.delivery_rate_bands`

Un renglón del tarifario: hasta tantos kilómetros, tanto. No cambia: cambiar un precio guarda otra tabla. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `table_id` | `uuid` | no | — | La tabla a la que pertenece (delivery_rate_tables.id). |
| `up_to_km` | `integer` | no | — | Hasta cuántos kilómetros cobrados aplica; empieza donde termina el renglón anterior. |
| `price_cents` | `bigint` | no | — | Precio del envío en centavos. |

**Restricciones:**

- `delivery_rate_bands_company_id_branch_id_table_id_fkey`: `FOREIGN KEY (company_id, branch_id, table_id) REFERENCES delivery_rate_tables(company_id, branch_id, id)`
- `delivery_rate_bands_pkey`: `PRIMARY KEY (table_id, up_to_km)`
- `delivery_rate_bands_price_cents_check`: `CHECK (((price_cents >= 0) AND (price_cents <= 1000000)))`
- `delivery_rate_bands_up_to_km_check`: `CHECK (((up_to_km >= 1) AND (up_to_km <= 200)))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT.

#### `public.delivery_rate_tables`

Una tabla del tarifario de envío de una sucursal: la normal o la de lluvia. Al guardar otra, la anterior se archiva con sus renglones. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la tabla (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `kind` | `text` | no | — | Tarifa: normal o rain (la de lluvia, que se enciende cuando el proveedor la pide, CU-017). |
| `extra_km_cents` | `bigint` | no | — | Centavos que se suman por cada kilómetro después del último renglón. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se reemplazó por otra; nulo si está vigente. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién la guardó (users.id); nulo si lo hizo la semilla o el sistema. |

**Restricciones:**

- `delivery_rate_tables_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `delivery_rate_tables_company_id_branch_id_id_key`: `UNIQUE (company_id, branch_id, id)`
- `delivery_rate_tables_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `delivery_rate_tables_extra_km_cents_check`: `CHECK (((extra_km_cents >= 0) AND (extra_km_cents <= 1000000)))`
- `delivery_rate_tables_kind_check`: `CHECK ((kind = ANY (ARRAY['normal'::text, 'rain'::text])))`
- `delivery_rate_tables_pkey`: `PRIMARY KEY (id)`

**Índices:**

- `CREATE UNIQUE INDEX delivery_rate_tables_current_key ON public.delivery_rate_tables USING btree (branch_id, kind) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.delivery_settings`

Cómo cobra el envío una sucursal, una fila por sucursal; sin fila, valen los valores de fábrica y todo envío queda por confirmar (ADR-0032). Los precios están en delivery_rate_tables y el punto de partida, en branches.lat y lng. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa de la sucursal (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `street_factor_permille` | `integer` | no | `1300` | Por cuánto se multiplica la línea recta para estimar la distancia por calle, en milésimos (de fábrica, 1300 = 1.3). |
| `max_km` | `integer` | sí | — | Hasta cuántos kilómetros cobrados tiene precio el envío; más lejos queda por confirmar. Nulo = sin distancia máxima propia (nunca más de 200 km). |
| `rain_minutes` | `integer` | no | `120` | Minutos que dura encendida la tarifa de lluvia si nadie la apaga (de fábrica, 120). |
| `rain_until` | `timestamp with time zone` | sí | — | A qué hora deja de aplicar la tarifa de lluvia (UTC); nulo si está apagada. Una hora que ya pasó también es apagada. |
| `rain_changed_at` | `timestamp with time zone` | sí | — | Cuándo se encendió o apagó la lluvia por última vez (UTC); nulo si nunca. |
| `rain_changed_by` | `uuid` | sí | — | Quién la encendió o apagó por última vez (users.id); nulo si nunca o si fue el sistema. |
| `version` | `integer` | no | `0` | Cuántas veces se guardó el tarifario. Es el ETag con que dos personas no se pisan; encender o apagar la lluvia no la cambia. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última vez que se guardó el tarifario (UTC). |
| `updated_by` | `uuid` | sí | — | Quién lo guardó (users.id); nulo si lo hizo la semilla o el sistema. |

**Restricciones:**

- `delivery_settings_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `delivery_settings_max_km_check`: `CHECK (((max_km >= 1) AND (max_km <= 200)))`
- `delivery_settings_pkey`: `PRIMARY KEY (branch_id)`
- `delivery_settings_rain_changed_by_fkey`: `FOREIGN KEY (rain_changed_by) REFERENCES users(id)`
- `delivery_settings_rain_minutes_check`: `CHECK (((rain_minutes >= 15) AND (rain_minutes <= 720)))`
- `delivery_settings_street_factor_permille_check`: `CHECK (((street_factor_permille >= 1000) AND (street_factor_permille <= 3000)))`
- `delivery_settings_updated_by_fkey`: `FOREIGN KEY (updated_by) REFERENCES users(id)`
- `delivery_settings_version_check`: `CHECK ((version >= 0))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.device_pairing_codes`

Códigos de emparejamiento de un solo uso (10 minutos, ADR-0026 §5). Solo su huella. RLS forzado con política solo para umami_owner: se canjean antes de saber la empresa, por las funciones de auth.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del código (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa del dispositivo (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal del dispositivo (branches.id). |
| `device_id` | `uuid` | no | — | El dispositivo que se empareja con este código (devices.id). |
| `code_hash` | `text` | no | — | Huella SHA-256 (hexadecimal) del código normalizado (mayúsculas, sin guion); nunca el código. |
| `expires_at` | `timestamp with time zone` | no | — | Hasta cuándo sirve (UTC): 10 minutos después de emitirse, o antes si se emitió otro para el mismo dispositivo. |
| `used_at` | `timestamp with time zone` | sí | — | Cuándo se canjeó (UTC); nula si no se ha usado. Un código sirve una sola vez. |
| `created_at` | `timestamp with time zone` | no | — | Cuándo se emitió (UTC). |

**Restricciones:**

- `device_pairing_codes_code_hash_check`: `CHECK ((code_hash ~ '^[0-9a-f]{64}$'::text))`
- `device_pairing_codes_code_hash_key`: `UNIQUE (code_hash)`
- `device_pairing_codes_company_id_branch_id_device_id_fkey`: `FOREIGN KEY (company_id, branch_id, device_id) REFERENCES devices(company_id, branch_id, id)`
- `device_pairing_codes_pkey`: `PRIMARY KEY (id)`

**Políticas de RLS:**

- `auth_functions_only` (permissive, ALL, para umami_owner): usa `true`; al escribir, `true`

**Dueño:** `umami_owner`. **Permisos:** ninguno además del dueño.

#### `public.device_stations`

Qué estaciones muestra una pantalla de cocina o de barra; una pantalla puede mostrar varias (CU-009). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal de la pantalla y de la estación (las dos de la misma). |
| `device_id` | `uuid` | no | — | La pantalla (devices.id). |
| `station_id` | `uuid` | no | — | Una estación que muestra (stations.id). |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo dejó de mostrarla; nulo si la muestra. Volver a mostrarla la reactiva. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién la asignó (users.id); nulo si lo hizo la semilla o el sistema. |

**Restricciones:**

- `device_stations_company_id_branch_id_device_id_fkey`: `FOREIGN KEY (company_id, branch_id, device_id) REFERENCES devices(company_id, branch_id, id)`
- `device_stations_company_id_branch_id_station_id_fkey`: `FOREIGN KEY (company_id, branch_id, station_id) REFERENCES stations(company_id, branch_id, id)`
- `device_stations_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `device_stations_pkey`: `PRIMARY KEY (device_id, station_id)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.devices`

Dispositivo registrado en una sucursal (tablet, pantalla de cocina, caja, celular). El personal entra en él con su PIN (CU-023). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del dispositivo (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa del dispositivo (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal en la que está el dispositivo (branches.id, de la misma empresa). |
| `name` | `text` | no | — | Nombre para reconocerlo («Tablet de sala», «Pantalla caliente»). |
| `kind` | `text` | no | — | Tipo: tablet (mesero), kitchen_screen (cocina o barra), register (caja), phone (celular). |
| `token_hash` | `text` | sí | — | Huella (hash) del token con el que el dispositivo se identifica; nunca el token en claro. Nula hasta que se registre (sesión 1.2). |
| `last_seen_at` | `timestamp with time zone` | sí | — | Última vez que el dispositivo se conectó (UTC); nulo si nunca. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se dio de baja el dispositivo; nulo si está activo. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se registró la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC); la actualiza cada consulta que la cambia. |
| `created_by` | `uuid` | sí | — | Quién registró el dispositivo (users.id); nulo si lo hizo la semilla o el sistema. |
| `pin_failures_window_start` | `timestamp with time zone` | sí | — | Cuándo empezó la ventana actual de PIN fallidos en este dispositivo (UTC); nula si no hay. La ventana dura 15 minutos (ADR-0026 §5). |
| `pin_failures_count` | `integer` | no | `0` | PIN fallidos en la ventana actual, sumando a todas las personas. A los 20 se pausa el dispositivo. |
| `paused_until` | `timestamp with time zone` | sí | — | Hasta cuándo el dispositivo no acepta PIN (UTC) por demasiados fallidos; nula si no está pausado. |

**Restricciones:**

- `devices_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `devices_company_id_branch_id_id_key`: `UNIQUE (company_id, branch_id, id)`
- `devices_company_id_id_key`: `UNIQUE (company_id, id)`
- `devices_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `devices_kind_check`: `CHECK ((kind = ANY (ARRAY['tablet'::text, 'kitchen_screen'::text, 'register'::text, 'phone'::text])))`
- `devices_name_check`: `CHECK ((name <> ''::text))`
- `devices_pin_failures_count_check`: `CHECK ((pin_failures_count >= 0))`
- `devices_pkey`: `PRIMARY KEY (id)`
- `devices_token_hash_check`: `CHECK ((token_hash <> ''::text))`

**Índices:**

- `CREATE UNIQUE INDEX devices_token_hash_key ON public.devices USING btree (token_hash) WHERE (token_hash IS NOT NULL)`

**Políticas de RLS:**

- `auth_functions_write` (permissive, ALL, para umami_owner): usa `true`; al escribir, `true`
- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.domain_events`

Cada cambio que las pantallas tienen que saber (docs: estados.md; contrato: asyncapi.yaml), escrito en la misma transacción que el cambio. Con él se avisa por WebSocket y se le reenvía lo perdido a quien se reconecta (ADR-0034). No se modifica. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `seq` | `bigint` | no | — | Su número en la empresa, seguido y en el orden en que se confirmaron los cambios (event_counters). |
| `id` | `uuid` | no | `uuidv7()` | Identificador del evento (UUIDv7), para que quien lo reciba dos veces lo reconozca. |
| `branch_id` | `uuid` | sí | — | Sucursal del cambio (branches.id, de la misma empresa); nula si es de toda la empresa. |
| `type` | `text` | no | — | Qué pasó: entidad y transición, como order.received. Los valores son los de estados.md y asyncapi.yaml. |
| `aggregate_type` | `text` | no | — | La entidad que cambió: order, item, ticket, check, payment, delivery, shift o approval. |
| `aggregate_id` | `uuid` | no | — | El id de lo que cambió, en la tabla de su entidad. |
| `version` | `smallint` | no | `1` | Versión del formato de data. Sube si un cambio rompe a quien ya lo lee. |
| `actor_id` | `uuid` | sí | — | La persona que hizo el cambio (users.id); nula si fue el cliente o el sistema. |
| `data` | `jsonb` | no | — | Los ids y lo que cambió, no el objeto completo. Sin datos personales del cliente: esto lo ve cualquier pantalla suscrita. |
| `occurred_at` | `timestamp with time zone` | no | — | Cuándo pasó (UTC). |

**Restricciones:**

- `domain_events_actor_id_fkey`: `FOREIGN KEY (actor_id) REFERENCES users(id)`
- `domain_events_aggregate_type_check`: `CHECK ((aggregate_type = ANY (ARRAY['order'::text, 'item'::text, 'ticket'::text, 'check'::text, 'payment'::text, 'delivery'::text, 'shift'::text, 'approval'::text])))`
- `domain_events_check`: `CHECK ((split_part(type, '.'::text, 1) = aggregate_type))`
- `domain_events_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `domain_events_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `domain_events_data_check`: `CHECK ((jsonb_typeof(data) = 'object'::text))`
- `domain_events_id_key`: `UNIQUE (id)`
- `domain_events_pkey`: `PRIMARY KEY (company_id, seq)`
- `domain_events_seq_check`: `CHECK ((seq > 0))`
- `domain_events_type_check`: `CHECK ((type ~ '^[a-z]+\.[a-z_]+$'::text))`
- `domain_events_version_check`: `CHECK ((version > 0))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT.

#### `public.event_counters`

El número del último evento de cada empresa (ADR-0034). Su fila es también el candado que pone en fila las transacciones que escriben eventos. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `last_seq` | `bigint` | no | — | El seq del último evento; el siguiente es uno más. Sin fila, la empresa no tiene eventos. |
| `updated_at` | `timestamp with time zone` | no | `now()` | Cuándo se tomó el último número (UTC). |

**Restricciones:**

- `event_counters_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `event_counters_last_seq_check`: `CHECK ((last_seq > 0))`
- `event_counters_pkey`: `PRIMARY KEY (company_id)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.folio_counters`

Último número de folio usado en una sucursal en un día de operación. Se incrementa dentro de la transacción que crea la orden: si algo falla, el número no se gasta. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `business_date` | `date` | no | — | Día de operación que cuenta. |
| `kind` | `text` | no | — | Qué se numera: order (órdenes). Las comandas (ticket) llegan en la 2.3. |
| `last_value` | `integer` | no | — | El último número usado ese día; el siguiente es uno más. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |

**Restricciones:**

- `folio_counters_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `folio_counters_kind_check`: `CHECK ((kind = 'order'::text))`
- `folio_counters_last_value_check`: `CHECK ((last_value > 0))`
- `folio_counters_pkey`: `PRIMARY KEY (branch_id, business_date, kind)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.idempotency_keys`

Llaves de idempotencia de las escrituras (ADR-0013): la huella del cuerpo y la respuesta que se dio, para repetirla sin repetir el efecto. Por empresa y persona; caducan a las 24 horas. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa de la sesión que hizo la petición (companies.id). |
| `user_id` | `uuid` | no | — | Persona que hizo la petición (users.id): la llave de una persona no choca con la de otra. |
| `key` | `text` | no | — | El valor del encabezado Idempotency-Key (16 a 64 letras, números, guion o guion bajo; se recomienda un UUIDv7). |
| `method` | `text` | no | — | Método HTTP de la petición (POST, PUT, PATCH o DELETE). |
| `path` | `text` | no | — | Ruta de la petición, sin la consulta (hasta 512 caracteres). |
| `request_hash` | `text` | no | — | Huella SHA-256 (hexadecimal) del método, la ruta y el cuerpo: la misma llave con otra huella es IDEMPOTENCY_KEY_REUSED. |
| `status` | `text` | no | — | in_progress (la primera petición sigue corriendo), completed (ya tiene respuesta guardada) o failed (respondió 5xx: un reintento con la misma llave vuelve a correr). |
| `response_status` | `integer` | sí | — | Código HTTP de la respuesta guardada (200 a 499; un 5xx no se guarda). Nulo en curso. |
| `response_headers` | `jsonb` | sí | — | Encabezados que se repiten con la respuesta (Content-Type, ETag), como objeto JSON. Nulo en curso. |
| `response_body` | `bytea` | sí | — | Cuerpo de la respuesta guardada, tal cual se mandó (bytes). Nulo en curso o si no tenía cuerpo. |
| `created_at` | `timestamp with time zone` | no | — | Cuándo llegó la primera petición (UTC). La llave caduca 24 horas después. |
| `completed_at` | `timestamp with time zone` | sí | — | Cuándo se guardó la respuesta (UTC); nulo en curso o fallida. |

**Restricciones:**

- `idempotency_keys_check`: `CHECK (((status = 'completed'::text) = ((response_status IS NOT NULL) AND (completed_at IS NOT NULL))))`
- `idempotency_keys_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `idempotency_keys_key_check`: `CHECK ((key ~ '^[A-Za-z0-9_-]{16,64}$'::text))`
- `idempotency_keys_method_check`: `CHECK ((method = ANY (ARRAY['POST'::text, 'PUT'::text, 'PATCH'::text, 'DELETE'::text])))`
- `idempotency_keys_path_check`: `CHECK (((path <> ''::text) AND (length(path) <= 512)))`
- `idempotency_keys_pkey`: `PRIMARY KEY (company_id, user_id, key)`
- `idempotency_keys_request_hash_check`: `CHECK ((request_hash ~ '^[0-9a-f]{64}$'::text))`
- `idempotency_keys_response_status_check`: `CHECK (((response_status >= 200) AND (response_status <= 499)))`
- `idempotency_keys_status_check`: `CHECK ((status = ANY (ARRAY['in_progress'::text, 'completed'::text, 'failed'::text])))`
- `idempotency_keys_user_id_fkey`: `FOREIGN KEY (user_id) REFERENCES users(id)`

**Índices:**

- `CREATE INDEX idempotency_keys_created_at_idx ON public.idempotency_keys USING btree (created_at)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.invitations`

Invitación por correo a una sucursal (CU-040, ADR-0026 §4): enlace de un solo uso que dura 7 días. La asignación se crea solo al aceptarla. RLS por empresa; antes de saber la empresa solo se llega por auth.invitation_company.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la invitación (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa que invita (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal a la que se invita (branches.id, de la misma empresa). |
| `email` | `text` | no | — | Correo de la persona invitada, como lo escribió el administrador (hasta 254 caracteres). Se compara sin importar mayúsculas. No dice si ya tiene cuenta. |
| `name` | `text` | no | — | Cómo la nombró el administrador (hasta 120 caracteres), para reconocer la invitación. Si la persona crea su cuenta, usa el nombre que ella escriba; si ya tenía, se queda el suyo. |
| `roles` | `text[]` | no | — | Claves de los roles que tendrá en la sucursal al aceptar (ADM, CAJ, MES, COC, BAR, REP; al menos uno, sin repetir). |
| `can_take_orders` | `boolean` | no | `false` | Permiso «Atender pedidos» que tendrá al aceptar (CU-023, P-036). |
| `token_hash` | `text` | no | — | Huella SHA-256 (hexadecimal) del token umi_… del enlace; nunca el token. |
| `invited_by` | `uuid` | no | — | El administrador que invitó (users.id). |
| `expires_at` | `timestamp with time zone` | no | — | Hasta cuándo sirve el enlace (UTC): 7 días después de crearlo. |
| `accepted_at` | `timestamp with time zone` | sí | — | Cuándo se aceptó (UTC); nula si no. Un enlace sirve una sola vez. |
| `accepted_by` | `uuid` | sí | — | La persona que aceptó (users.id): la cuenta del correo de la invitación, nueva o existente. Nula si no se ha aceptado. |
| `superseded_at` | `timestamp with time zone` | sí | — | Cuándo otra invitación al mismo correo y sucursal la reemplazó (UTC); nula si no. Reemplazada ya no sirve. |
| `created_at` | `timestamp with time zone` | no | — | Cuándo se creó (UTC). |

**Restricciones:**

- `invitations_accepted_by_fkey`: `FOREIGN KEY (accepted_by) REFERENCES users(id)`
- `invitations_check`: `CHECK ((expires_at > created_at))`
- `invitations_check1`: `CHECK (((accepted_at IS NULL) = (accepted_by IS NULL)))`
- `invitations_check2`: `CHECK (((accepted_at IS NULL) OR (superseded_at IS NULL)))`
- `invitations_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `invitations_email_check`: `CHECK (((email ~ '^[^@\s]+@[^@\s]+$'::text) AND (char_length(email) <= 254)))`
- `invitations_invited_by_fkey`: `FOREIGN KEY (invited_by) REFERENCES users(id)`
- `invitations_name_check`: `CHECK (((name <> ''::text) AND (char_length(name) <= 120)))`
- `invitations_pkey`: `PRIMARY KEY (id)`
- `invitations_roles_check`: `CHECK (((cardinality(roles) >= 1) AND (roles <@ ARRAY['ADM'::text, 'CAJ'::text, 'MES'::text, 'COC'::text, 'BAR'::text, 'REP'::text])))`
- `invitations_token_hash_check`: `CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text))`
- `invitations_token_hash_key`: `UNIQUE (token_hash)`

**Índices:**

- `CREATE INDEX invitations_pending_email_idx ON public.invitations USING btree (company_id, branch_id, lower(email)) WHERE ((accepted_at IS NULL) AND (superseded_at IS NULL))`

**Políticas de RLS:**

- `auth_functions_read` (permissive, SELECT, para umami_owner): usa `true`
- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.login_attempts`

Intentos fallidos seguidos de inicio de sesión por correo (ADR-0026 §9). Un acierto los pone en cero. RLS forzado solo para umami_owner; la API la toca por las funciones de auth.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `email_hash` | `text` | no | — | Huella SHA-256 (hexadecimal) del correo normalizado; existe la cuenta o no. |
| `failed_count` | `integer` | no | `0` | Intentos fallidos seguidos desde el último acierto. |
| `locked_until` | `timestamp with time zone` | sí | — | Hasta cuándo se rechazan los intentos de ese correo (UTC); nulo si no está bloqueado. Lo decide Go: 1 minuto a los 5 fallidos, el doble cada vez, hasta 15. |
| `last_failed_at` | `timestamp with time zone` | sí | — | Último intento fallido (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |

**Restricciones:**

- `login_attempts_email_hash_check`: `CHECK ((email_hash ~ '^[0-9a-f]{64}$'::text))`
- `login_attempts_failed_count_check`: `CHECK ((failed_count >= 0))`
- `login_attempts_pkey`: `PRIMARY KEY (email_hash)`

**Políticas de RLS:**

- `auth_functions_only` (permissive, ALL, para umami_owner): usa `true`; al escribir, `true`

**Dueño:** `umami_owner`. **Permisos:** ninguno además del dueño.

#### `public.membership_roles`

Los roles de una asignación. Una persona puede tener varios en la misma sucursal (CU-023) y roles distintos en sucursales distintas. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa de la asignación (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal de la asignación (branches.id). |
| `membership_id` | `uuid` | no | — | La asignación a la que pertenece el rol (memberships.id). |
| `role` | `text` | no | — | Clave del rol: ADM administrador, CAJ cajero, MES mesero, COC cocinero, BAR bartender, REP repartidor (glosario). SUP no va aquí: es users.is_platform_admin. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se le quitó el rol; nulo si lo tiene. Volver a darlo lo reactiva (no se borra la fila). |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se dio el rol por primera vez (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última vez que se dio o se quitó el rol (UTC). |
| `created_by` | `uuid` | sí | — | Quién dio el rol (users.id); nulo si lo dio la semilla o el sistema. |

**Restricciones:**

- `membership_roles_company_id_branch_id_membership_id_fkey`: `FOREIGN KEY (company_id, branch_id, membership_id) REFERENCES memberships(company_id, branch_id, id)`
- `membership_roles_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `membership_roles_pkey`: `PRIMARY KEY (membership_id, role)`
- `membership_roles_role_check`: `CHECK ((role = ANY (ARRAY['ADM'::text, 'CAJ'::text, 'MES'::text, 'COC'::text, 'BAR'::text, 'REP'::text])))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.memberships`

Asignación: una persona en una sucursal, con sus roles (membership_roles) y el permiso «Atender pedidos». Sin una asignación activa, la persona no ve nada de esa empresa. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la asignación (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa de la sucursal (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal en la que trabaja la persona (branches.id, de la misma empresa). |
| `user_id` | `uuid` | no | — | La persona (users.id). |
| `can_take_orders` | `boolean` | no | `false` | Permiso «Atender pedidos»: capturar y confirmar pedidos de WhatsApp, teléfono y web, sea cual sea su rol (CU-004, CU-005, CU-023; P-036). |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se dio de baja a la persona en esta sucursal; nulo si está activa. Dar de baja le quita la entrada pero no borra lo que hizo (CU-023). |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC); la actualiza cada consulta que la cambia. |
| `created_by` | `uuid` | sí | — | Quién dio de alta la asignación (users.id); nulo si la creó la semilla o el sistema. |

**Restricciones:**

- `memberships_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `memberships_company_id_branch_id_id_key`: `UNIQUE (company_id, branch_id, id)`
- `memberships_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `memberships_pkey`: `PRIMARY KEY (id)`
- `memberships_user_id_branch_id_key`: `UNIQUE (user_id, branch_id)`
- `memberships_user_id_fkey`: `FOREIGN KEY (user_id) REFERENCES users(id)`

**Políticas de RLS:**

- `auth_functions_read` (permissive, SELECT, para umami_owner): usa `true`
- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.menu_snapshots`

Versión guardada del menú completo de una empresa y de los ajustes de cada sucursal. Cada «Guardar» del administrador crea una, que se puede consultar y restaurar (CU-022). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la versión (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa dueña del menú (companies.id). |
| `version` | `integer` | no | — | Número de versión, consecutivo por empresa: 1, 2, 3… |
| `data` | `jsonb` | no | — | El menú y los ajustes por sucursal tal como quedaron al guardar (JSON). |
| `label` | `text` | sí | — | Nota del administrador sobre el cambio («Precios de diciembre»); nula si no puso. |
| `published_by` | `uuid` | sí | — | Quién guardó la versión (users.id); nulo si la creó la semilla o el sistema. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se guardó la versión (UTC). |
| `format` | `text` | no | — | Con qué formato se guardó data: umami.menu/1 (el documento MenuVersionData del contrato, se puede restaurar) o seed (el catalog.json de la semilla, con llaves de texto; no se restaura). P-059. |

**Restricciones:**

- `menu_snapshots_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `menu_snapshots_company_id_version_key`: `UNIQUE (company_id, version)`
- `menu_snapshots_format_check`: `CHECK ((format = ANY (ARRAY['seed'::text, 'umami.menu/1'::text])))`
- `menu_snapshots_label_check`: `CHECK ((label <> ''::text))`
- `menu_snapshots_pkey`: `PRIMARY KEY (id)`
- `menu_snapshots_published_by_fkey`: `FOREIGN KEY (published_by) REFERENCES users(id)`
- `menu_snapshots_version_check`: `CHECK ((version > 0))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT.

#### `public.option_group_variants`

A qué presentaciones aplica un grupo (el camarón de la michelada solo en las que llevan camarón). Si un grupo no tiene filas activas aquí, aplica a todas. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa dueña (companies.id). |
| `product_id` | `uuid` | no | — | Producto del grupo y de la presentación: los dos tienen que ser del mismo producto. |
| `group_id` | `uuid` | no | — | El grupo (option_groups.id). |
| `variant_id` | `uuid` | no | — | Una presentación en la que se hace la pregunta (variants.id). |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo dejó de aplicar el grupo a esta presentación; nula si aplica. Volver a aplicarlo la reactiva. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última vez que se aplicó o se dejó de aplicar (UTC). |
| `created_by` | `uuid` | sí | — | Quién la creó (users.id); nulo si la creó la semilla o el sistema. |

**Restricciones:**

- `option_group_variants_company_id_product_id_group_id_fkey`: `FOREIGN KEY (company_id, product_id, group_id) REFERENCES option_groups(company_id, product_id, id)`
- `option_group_variants_company_id_product_id_variant_id_fkey`: `FOREIGN KEY (company_id, product_id, variant_id) REFERENCES variants(company_id, product_id, id)`
- `option_group_variants_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `option_group_variants_pkey`: `PRIMARY KEY (group_id, variant_id)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.option_groups`

Una pregunta al pedir un producto (marisco, sabor, picor), con cuántas respuestas se piden como mínimo y como máximo. Los grupos son del producto (ADR-0022). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del grupo (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa dueña (companies.id). |
| `product_id` | `uuid` | no | — | Producto que hace la pregunta (products.id, de la misma empresa). |
| `name` | `text` | no | — | La pregunta como la ve el cliente («Marisco», «Picor»); única en el producto. |
| `min` | `integer` | no | — | Cuántas respuestas hay que elegir como mínimo (0 = opcional). |
| `max` | `integer` | no | — | Cuántas respuestas se pueden elegir como máximo (al menos 1, y no menos que min). |
| `default_option_id` | `uuid` | sí | — | Respuesta que ya viene elegida si el cliente no elige ninguna («sin picante»); tiene que ser de este grupo. Nula si no hay. |
| `allow_repeats` | `boolean` | no | `false` | Verdadero si la misma respuesta se puede elegir varias veces («3 tacos de pastor» en un combo). |
| `sort` | `integer` | no | `0` | Orden en el que se hacen las preguntas: de menor a mayor. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó el grupo; nulo si existe. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién creó el grupo (users.id); nulo si lo creó la semilla o el sistema. |

**Restricciones:**

- `option_groups_check`: `CHECK ((max >= min))`
- `option_groups_company_id_id_key`: `UNIQUE (company_id, id)`
- `option_groups_company_id_product_id_fkey`: `FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id)`
- `option_groups_company_id_product_id_id_key`: `UNIQUE (company_id, product_id, id)`
- `option_groups_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `option_groups_default_option_fkey`: `FOREIGN KEY (company_id, id, default_option_id) REFERENCES options(company_id, group_id, id)`
- `option_groups_max_check`: `CHECK ((max >= 1))`
- `option_groups_min_check`: `CHECK ((min >= 0))`
- `option_groups_name_check`: `CHECK ((name <> ''::text))`
- `option_groups_pkey`: `PRIMARY KEY (id)`

**Índices:**

- `CREATE UNIQUE INDEX option_groups_product_id_name_key ON public.option_groups USING btree (product_id, name) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.options`

Una respuesta posible de un grupo (pescado, sabor rojo, picor 2), con su recargo si lo tiene. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la respuesta (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa dueña (companies.id). |
| `group_id` | `uuid` | no | — | Grupo al que pertenece (option_groups.id, de la misma empresa). |
| `name` | `text` | no | — | La respuesta como la ve el cliente; única en el grupo. |
| `price_delta_cents` | `bigint` | no | `0` | Recargo en centavos que suma al precio de la regla (guacamole +$15.00); 0 si no cambia el precio. Con IVA incluido. |
| `sort` | `integer` | no | `0` | Orden en el que se muestran: de menor a mayor. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó la respuesta; nula si existe. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién creó la respuesta (users.id); nulo si la creó la semilla o el sistema. |

**Restricciones:**

- `options_company_id_group_id_fkey`: `FOREIGN KEY (company_id, group_id) REFERENCES option_groups(company_id, id)`
- `options_company_id_group_id_id_key`: `UNIQUE (company_id, group_id, id)`
- `options_company_id_id_key`: `UNIQUE (company_id, id)`
- `options_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `options_name_check`: `CHECK ((name <> ''::text))`
- `options_pkey`: `PRIMARY KEY (id)`
- `options_price_delta_cents_check`: `CHECK ((price_delta_cents >= 0))`

**Índices:**

- `CREATE UNIQUE INDEX options_group_id_name_key ON public.options USING btree (group_id, name) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.order_item_options`

Las opciones de un artículo: las que eligió el cliente y las que se ponen solas (la opción por omisión de un grupo). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `order_item_id` | `uuid` | no | — | El artículo (order_items.id, de la misma sucursal). |
| `group_id` | `uuid` | no | — | La pregunta (option_groups.id), como referencia. |
| `option_id` | `uuid` | no | — | La respuesta (options.id), como referencia. |
| `seq` | `integer` | no | — | Orden en que se muestran: el de las preguntas y las respuestas del menú. |
| `group_name` | `text` | no | — | Nombre de la pregunta al pedir («Marisco»). |
| `option_name` | `text` | no | — | Nombre de la respuesta al pedir («Camarón»). |
| `quantity` | `integer` | no | — | Cuántas veces se eligió: más de una solo si el grupo permite repetir («2 de pastor» en un combo). |
| `price_delta_cents` | `bigint` | no | — | Recargo de una vez, en centavos, al pedir; ya está sumado en order_items.unit_price_cents. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |

**Restricciones:**

- `order_item_options_company_id_branch_id_order_item_id_fkey`: `FOREIGN KEY (company_id, branch_id, order_item_id) REFERENCES order_items(company_id, branch_id, id)`
- `order_item_options_company_id_group_id_option_id_fkey`: `FOREIGN KEY (company_id, group_id, option_id) REFERENCES options(company_id, group_id, id)`
- `order_item_options_group_name_check`: `CHECK ((group_name <> ''::text))`
- `order_item_options_option_name_check`: `CHECK ((option_name <> ''::text))`
- `order_item_options_pkey`: `PRIMARY KEY (order_item_id, group_id, option_id)`
- `order_item_options_price_delta_cents_check`: `CHECK ((price_delta_cents >= 0))`
- `order_item_options_quantity_check`: `CHECK ((quantity > 0))`
- `order_item_options_seq_check`: `CHECK ((seq > 0))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.order_item_taxes`

Los impuestos que traslada un artículo, copiados del perfil del producto al pedir: si la tasa cambia después, esta venta se desglosa y se factura con la suya (3.1). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `order_item_id` | `uuid` | no | — | El artículo (order_items.id, de la misma sucursal). |
| `tax_code` | `character(3)` | no | — | El impuesto; clave del catálogo c_Impuesto del SAT (taxes.code). |
| `factor_type` | `text` | no | — | Tasa, Cuota o Exento; clave del catálogo c_TipoFactor del SAT (tax_factor_types.code). |
| `rate_micros` | `bigint` | sí | — | Tasa o cuota en millonésimas (160000 = 16 %); nula si es Exento. |
| `seq` | `integer` | no | — | Orden de cálculo del impuesto: 1, 2… |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |

**Restricciones:**

- `order_item_taxes_check`: `CHECK (((factor_type = 'Exento'::text) = (rate_micros IS NULL)))`
- `order_item_taxes_company_id_branch_id_order_item_id_fkey`: `FOREIGN KEY (company_id, branch_id, order_item_id) REFERENCES order_items(company_id, branch_id, id)`
- `order_item_taxes_factor_type_fkey`: `FOREIGN KEY (factor_type) REFERENCES tax_factor_types(code)`
- `order_item_taxes_pkey`: `PRIMARY KEY (order_item_id, tax_code)`
- `order_item_taxes_rate_micros_check`: `CHECK ((rate_micros >= 0))`
- `order_item_taxes_seq_check`: `CHECK ((seq > 0))`
- `order_item_taxes_tax_code_fkey`: `FOREIGN KEY (tax_code) REFERENCES taxes(code)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT.

#### `public.order_items`

Un artículo de la orden, con id propio: dos aguachiles con distinto picor son dos filas. Los nombres y el precio son los del momento en que se pidió. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del artículo (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `order_id` | `uuid` | no | — | La orden (orders.id, de la misma sucursal). |
| `seq` | `integer` | no | — | Número de renglón en la orden: 1, 2, 3… |
| `product_id` | `uuid` | no | — | El producto del menú (products.id), como referencia. |
| `variant_id` | `uuid` | no | — | La presentación (variants.id), como referencia. |
| `product_name` | `text` | no | — | Nombre del producto al pedir. |
| `variant_name` | `text` | no | — | Nombre de la presentación al pedir. |
| `quantity` | `integer` | no | — | Cuántos, de 1 a 999. |
| `unit_price_cents` | `bigint` | no | — | Precio de uno en centavos con IVA, ya con los recargos de sus opciones; congelado al pedir. |
| `line_total_cents` | `bigint` | no | — | Precio por cantidad, en centavos. |
| `price_rule_id` | `uuid` | no | — | La regla con la que se calculó (price_rules.id), para poder revisar el precio. |
| `tax_object_code` | `character(2)` | no | — | Si el concepto es objeto de impuesto, al pedir; clave del catálogo c_ObjetoImp del SAT (tax_objects.code). |
| `tax_included` | `boolean` | no | — | Verdadero si el precio ya incluye los impuestos, según el perfil del producto al pedir. |
| `notes` | `text` | sí | — | Nota del cliente para la cocina («sin cebolla»), hasta 200 caracteres; nula si no hay. |
| `status` | `text` | no | — | Estado (estados.md §Artículo): draft (sin enviar a cocina), pending, preparing, ready, delivered o cancelled. |
| `version` | `integer` | no | `1` | Control de concurrencia: sube con cada cambio del artículo. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `sent_at` | `timestamp with time zone` | sí | — | Cuándo pasó a la cocina (UTC); nulo mientras no se ha enviado (draft). |
| `started_at` | `timestamp with time zone` | sí | — | Cuándo se empezó a preparar (UTC). |
| `ready_at` | `timestamp with time zone` | sí | — | Cuándo se marcó listo (UTC). Vuelve a ser nulo si se regresa a preparación. |
| `delivered_at` | `timestamp with time zone` | sí | — | Cuándo se entregó (UTC). |

**Restricciones:**

- `order_items_check`: `CHECK ((line_total_cents = (unit_price_cents * quantity)))`
- `order_items_company_id_branch_id_id_key`: `UNIQUE (company_id, branch_id, id)`
- `order_items_company_id_branch_id_order_id_fkey`: `FOREIGN KEY (company_id, branch_id, order_id) REFERENCES orders(company_id, branch_id, id)`
- `order_items_company_id_product_id_fkey`: `FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id)`
- `order_items_company_id_product_id_price_rule_id_fkey`: `FOREIGN KEY (company_id, product_id, price_rule_id) REFERENCES price_rules(company_id, product_id, id)`
- `order_items_company_id_product_id_variant_id_fkey`: `FOREIGN KEY (company_id, product_id, variant_id) REFERENCES variants(company_id, product_id, id)`
- `order_items_notes_check`: `CHECK (((notes <> ''::text) AND (char_length(notes) <= 200)))`
- `order_items_pkey`: `PRIMARY KEY (id)`
- `order_items_product_name_check`: `CHECK ((product_name <> ''::text))`
- `order_items_quantity_check`: `CHECK (((quantity >= 1) AND (quantity <= 999)))`
- `order_items_seq_check`: `CHECK ((seq > 0))`
- `order_items_seq_key`: `UNIQUE (order_id, seq)`
- `order_items_status_check`: `CHECK ((status = ANY (ARRAY['draft'::text, 'pending'::text, 'preparing'::text, 'ready'::text, 'delivered'::text, 'cancelled'::text])))`
- `order_items_tax_object_code_fkey`: `FOREIGN KEY (tax_object_code) REFERENCES tax_objects(code)`
- `order_items_unit_price_cents_check`: `CHECK ((unit_price_cents >= 0))`
- `order_items_variant_name_check`: `CHECK ((variant_name <> ''::text))`
- `order_items_version_check`: `CHECK ((version > 0))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.orders`

La orden: un servicio completo (una mesa, una venta de mostrador o un pedido). Desde la 1.4.3, los pedidos de la web. Trae datos personales del cliente (nombre y teléfono). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la orden (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `folio` | `text` | no | — | Folio legible, único en la sucursal: prefijo, día en que se recibió y número del día (MACH-20261223-001). |
| `business_date` | `date` | no | — | Día de operación en que se recibió. |
| `delivery_date` | `date` | no | — | Día de operación en que se entrega: hoy si es lo antes posible, o el de la hora elegida. Con el menú y lo agotado de ese día se revisó la orden. |
| `channel` | `text` | no | — | De dónde vino: floor (sala), counter (mostrador), web, whatsapp, phone (teléfono), rappi, uber_eats o didi_food. |
| `service_mode` | `text` | no | — | Modalidad: dine_in (comer aquí), pickup (para recoger) o delivery (a domicilio). |
| `status` | `text` | no | — | Estado (estados.md §Orden): received (recibida), open (abierta), closed (cerrada), rejected (rechazada) o cancelled (cancelada). |
| `scheduled_for` | `timestamp with time zone` | sí | — | Hora elegida por el cliente (UTC); nula si es lo antes posible. |
| `payment_method` | `text` | sí | — | Cómo paga: cash (efectivo) o transfer (transferencia). Es lo que eligió el cliente; cambia a cash si su transferencia no llegó y paga al recibir (CU-031). Lo que ya pagó está en payments. |
| `payment_timing` | `text` | sí | — | Cuándo paga: prepay (por adelantado: la orden espera la transferencia) u on_receipt (al recibir). |
| `customer_name` | `text` | sí | — | Nombre de quien pide, como lo escribió. Dato personal. |
| `customer_phone` | `text` | sí | — | Teléfono de quien pide, como lo escribió. Dato personal. |
| `customer_phone_key` | `character(10)` | sí | — | Los últimos 10 dígitos del teléfono: con ellos se reconoce al cliente (1.5.4). Dato personal. |
| `notes` | `text` | sí | — | Nota del cliente para todo el pedido, hasta 200 caracteres; nula si no hay. |
| `currency` | `character(3)` | no | — | Moneda de la sucursal al crear la orden; clave del catálogo c_Moneda del SAT (currencies.code). |
| `items_total_cents` | `bigint` | no | — | Consumo en centavos con IVA: la suma de los artículos. |
| `delivery_fee_cents` | `bigint` | sí | — | Envío en centavos; 0 si no es a domicilio y nulo mientras esté por confirmar. |
| `total_cents` | `bigint` | no | — | Total en centavos: consumo más envío, si ya se conoce. |
| `menu_version` | `integer` | no | — | Versión del menú con la que se calcularon los precios (menu_snapshots.version); 0 si la empresa no guarda versiones. |
| `idempotency_key` | `text` | sí | — | Llave que mandó el cliente (Idempotency-Key), única en la sucursal y sin caducidad: repetir el envío devuelve esta misma orden (CU-034). |
| `request_hash` | `text` | sí | — | Huella SHA-256 de la petición que la creó: la misma llave con otro contenido es un error. |
| `version` | `integer` | no | `1` | Control de concurrencia: sube con cada cambio de la orden. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se recibió (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `tracking_token_hash` | `character(64)` | sí | — | Huella SHA-256 (hexadecimal) del enlace de seguimiento del cliente (umr_…), única en todo Umami. El enlace no se guarda. Nula si la orden no vino de la web o si es anterior a la sesión 1.4.6. ADR-0033. |
| `promised_from` | `timestamp with time zone` | sí | — | Hora estimada, desde (UTC): «entre 14:00 y 14:10». Se pone al confirmar y se puede cambiar (CU-030); nula antes. |
| `promised_to` | `timestamp with time zone` | sí | — | Hora estimada, hasta (UTC). Va siempre con promised_from. |
| `taken_by` | `uuid` | sí | — | Quién atendió: la persona que confirmó el pedido (users.id, CU-004); nulo hasta entonces. |
| `confirmed_at` | `timestamp with time zone` | sí | — | Cuándo se confirmó (UTC): pasó de received a open. |
| `released_at` | `timestamp with time zone` | sí | — | Cuándo dejó de esperar su transferencia por adelantado y pasó a la cocina (UTC); nulo si nunca esperó o sigue esperando. |
| `closed_at` | `timestamp with time zone` | sí | — | Cuándo quedó entregado y pagado (UTC). |
| `ended_at` | `timestamp with time zone` | sí | — | Cuándo se rechazó o se canceló (UTC); nulo en los demás estados. |
| `ended_by` | `uuid` | sí | — | Quién lo rechazó o lo canceló (users.id). Quién lo autorizó está en audit_log. |
| `reason` | `text` | sí | — | Por qué se rechazó o se canceló (hasta 200 caracteres). El cliente lo ve en su seguimiento. |

**Restricciones:**

- `orders_channel_check`: `CHECK ((channel = ANY (ARRAY['floor'::text, 'counter'::text, 'web'::text, 'whatsapp'::text, 'phone'::text, 'rappi'::text, 'uber_eats'::text, 'didi_food'::text])))`
- `orders_check`: `CHECK ((total_cents = (items_total_cents + COALESCE(delivery_fee_cents, (0)::bigint))))`
- `orders_check1`: `CHECK (((service_mode = 'delivery'::text) OR (NOT (delivery_fee_cents IS DISTINCT FROM 0))))`
- `orders_check2`: `CHECK (((channel <> 'web'::text) OR (num_nulls(customer_name, customer_phone, customer_phone_key, payment_method, payment_timing, idempotency_key, request_hash) = 0)))`
- `orders_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `orders_company_id_branch_id_id_key`: `UNIQUE (company_id, branch_id, id)`
- `orders_currency_fkey`: `FOREIGN KEY (currency) REFERENCES currencies(code)`
- `orders_customer_name_check`: `CHECK ((customer_name <> ''::text))`
- `orders_customer_phone_check`: `CHECK ((customer_phone <> ''::text))`
- `orders_customer_phone_key_check`: `CHECK ((customer_phone_key ~ '^[0-9]{10}$'::text))`
- `orders_delivery_fee_cents_check`: `CHECK ((delivery_fee_cents >= 0))`
- `orders_ended_by_fkey`: `FOREIGN KEY (ended_by) REFERENCES users(id)`
- `orders_ended_check`: `CHECK ((num_nonnulls(ended_at, ended_by, reason) = CASE WHEN (status = ANY (ARRAY['rejected'::text, 'cancelled'::text])) THEN 3 ELSE 0 END))`
- `orders_folio_check`: `CHECK ((folio <> ''::text))`
- `orders_folio_key`: `UNIQUE (branch_id, folio)`
- `orders_idempotency_key`: `UNIQUE (branch_id, idempotency_key)`
- `orders_items_total_cents_check`: `CHECK ((items_total_cents >= 0))`
- `orders_menu_version_check`: `CHECK ((menu_version >= 0))`
- `orders_notes_check`: `CHECK (((notes <> ''::text) AND (char_length(notes) <= 200)))`
- `orders_payment_method_check`: `CHECK ((payment_method = ANY (ARRAY['cash'::text, 'transfer'::text])))`
- `orders_payment_timing_check`: `CHECK ((payment_timing = ANY (ARRAY['prepay'::text, 'on_receipt'::text])))`
- `orders_pkey`: `PRIMARY KEY (id)`
- `orders_promised_check`: `CHECK ((((promised_from IS NULL) = (promised_to IS NULL)) AND (promised_from <= promised_to)))`
- `orders_reason_check`: `CHECK (((reason <> ''::text) AND (char_length(reason) <= 200)))`
- `orders_service_mode_check`: `CHECK ((service_mode = ANY (ARRAY['dine_in'::text, 'pickup'::text, 'delivery'::text])))`
- `orders_status_check`: `CHECK ((status = ANY (ARRAY['received'::text, 'open'::text, 'closed'::text, 'rejected'::text, 'cancelled'::text])))`
- `orders_taken_by_fkey`: `FOREIGN KEY (taken_by) REFERENCES users(id)`
- `orders_tracking_token_hash_check`: `CHECK ((tracking_token_hash ~ '^[0-9a-f]{64}$'::text))`
- `orders_tracking_token_key`: `UNIQUE (tracking_token_hash)`
- `orders_version_check`: `CHECK ((version > 0))`

**Índices:**

- `CREATE INDEX orders_delivery_date_idx ON public.orders USING btree (branch_id, delivery_date, id)`
- `CREATE INDEX orders_live_idx ON public.orders USING btree (branch_id, id) WHERE (status = ANY (ARRAY['received'::text, 'open'::text]))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`
- `definer_functions_read` (permissive, SELECT, para umami_owner): usa `true`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.payments`

El dinero de un pedido: cobros y devoluciones (estados.md §Pago). Cómo dijo el cliente que paga está en orders.payment_method; aquí, lo que de verdad pasó. Su turno (2.1) y su cuenta (2.4) llegan después. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal (branches.id, de la misma empresa). |
| `order_id` | `uuid` | no | — | El pedido (orders.id, de la misma sucursal). |
| `kind` | `text` | no | — | sale (cobro) o refund (devolución). El importe siempre es positivo: esto dice si entra o sale. |
| `method` | `text` | no | — | cash (efectivo, 01 del catálogo c_FormaPago del SAT) o transfer (transferencia, 03). |
| `status` | `text` | no | — | pending (por confirmar; en una devolución, por devolver), confirmed o cancelled. |
| `currency` | `character(3)` | no | — | Moneda, copiada de la orden (currencies.code, catálogo c_Moneda del SAT). |
| `amount_cents` | `bigint` | no | — | La parte del consumo, en centavos y con IVA. |
| `delivery_fee_cents` | `bigint` | no | `0` | La parte del envío, en centavos: dinero que se le paga al repartidor (CU-018). En efectivo es 0, porque lo cobra él. |
| `received_from` | `text` | no | — | Quién entregó el dinero: customer (el cliente) o courier (el repartidor, que paga el pedido al recogerlo). En una devolución, a quién se le regresa. |
| `confirmed_by` | `uuid` | sí | — | Quién recibió el efectivo, vio la transferencia en el banco o devolvió el dinero (users.id). |
| `confirmed_at` | `timestamp with time zone` | sí | — | Cuándo se confirmó (UTC). |
| `last_checked_by` | `uuid` | sí | — | Quién revisó el banco por última vez sin encontrar la transferencia (users.id, CU-031). |
| `last_checked_at` | `timestamp with time zone` | sí | — | Cuándo fue esa revisión (UTC). |
| `created_at` | `timestamp with time zone` | no | — | Cuándo se registró (UTC). |
| `updated_at` | `timestamp with time zone` | no | — | Cuándo cambió por última vez (UTC). |

**Restricciones:**

- `payments_amount_cents_check`: `CHECK ((amount_cents >= 0))`
- `payments_check`: `CHECK (((amount_cents + delivery_fee_cents) > 0))`
- `payments_check1`: `CHECK ((num_nonnulls(confirmed_by, confirmed_at) = CASE WHEN (status = 'confirmed'::text) THEN 2 ELSE 0 END))`
- `payments_check2`: `CHECK (((last_checked_by IS NULL) = (last_checked_at IS NULL)))`
- `payments_company_id_branch_id_id_key`: `UNIQUE (company_id, branch_id, id)`
- `payments_company_id_branch_id_order_id_fkey`: `FOREIGN KEY (company_id, branch_id, order_id) REFERENCES orders(company_id, branch_id, id)`
- `payments_confirmed_by_fkey`: `FOREIGN KEY (confirmed_by) REFERENCES users(id)`
- `payments_currency_fkey`: `FOREIGN KEY (currency) REFERENCES currencies(code)`
- `payments_delivery_fee_cents_check`: `CHECK ((delivery_fee_cents >= 0))`
- `payments_kind_check`: `CHECK ((kind = ANY (ARRAY['sale'::text, 'refund'::text])))`
- `payments_last_checked_by_fkey`: `FOREIGN KEY (last_checked_by) REFERENCES users(id)`
- `payments_method_check`: `CHECK ((method = ANY (ARRAY['cash'::text, 'transfer'::text])))`
- `payments_pkey`: `PRIMARY KEY (id)`
- `payments_received_from_check`: `CHECK ((received_from = ANY (ARRAY['customer'::text, 'courier'::text])))`
- `payments_status_check`: `CHECK ((status = ANY (ARRAY['pending'::text, 'confirmed'::text, 'cancelled'::text])))`

**Índices:**

- `CREATE INDEX payments_order_id_idx ON public.payments USING btree (order_id)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.price_rule_conditions`

Una condición de una regla de precio. La regla coincide si se cumplen todas las suyas; una regla sin condiciones coincide siempre (para su presentación). No se modifican ni se borran: son parte de la regla. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la condición (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa dueña (companies.id). |
| `product_id` | `uuid` | no | — | Producto de la regla y del grupo: los dos tienen que ser del mismo producto. |
| `rule_id` | `uuid` | no | — | La regla a la que pertenece (price_rules.id). |
| `group_id` | `uuid` | no | — | El grupo que mira la condición (option_groups.id, del mismo producto). |
| `kind` | `text` | no | — | includes = se eligió option_id; count = se eligieron exactamente n del grupo; count_at_least = se eligieron n o más. |
| `option_id` | `uuid` | sí | — | La opción que debe estar elegida (options.id, del mismo grupo); solo con kind = includes. |
| `n` | `integer` | sí | — | Cuántas opciones del grupo; solo con kind = count o count_at_least. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién la creó (users.id); nulo si la creó la semilla o el sistema. |

**Restricciones:**

- `price_rule_conditions_check`: `CHECK ((((kind = 'includes'::text) AND (option_id IS NOT NULL) AND (n IS NULL)) OR ((kind = ANY (ARRAY['count'::text, 'count_at_least'::text])) AND (option_id IS NULL) AND (n IS NOT NULL))))`
- `price_rule_conditions_company_id_group_id_option_id_fkey`: `FOREIGN KEY (company_id, group_id, option_id) REFERENCES options(company_id, group_id, id)`
- `price_rule_conditions_company_id_product_id_group_id_fkey`: `FOREIGN KEY (company_id, product_id, group_id) REFERENCES option_groups(company_id, product_id, id)`
- `price_rule_conditions_company_id_product_id_rule_id_fkey`: `FOREIGN KEY (company_id, product_id, rule_id) REFERENCES price_rules(company_id, product_id, id)`
- `price_rule_conditions_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `price_rule_conditions_kind_check`: `CHECK ((kind = ANY (ARRAY['includes'::text, 'count'::text, 'count_at_least'::text])))`
- `price_rule_conditions_n_check`: `CHECK ((n >= 0))`
- `price_rule_conditions_pkey`: `PRIMARY KEY (id)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT.

#### `public.price_rules`

Cuánto cuesta una combinación de un producto: si se cumplen todas sus condiciones (price_rule_conditions), cuesta price_cents. Con cada combinación completa coincide exactamente una regla activa (ADR-0022). Sus condiciones no se editan: para cambiarlas se desactiva la regla y se crea otra, así un artículo ya pedido conserva la regla con la que se calculó. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la regla (UUIDv7). Los artículos de un pedido guardan con qué regla se calcularon. |
| `company_id` | `uuid` | no | — | Empresa dueña (companies.id). |
| `product_id` | `uuid` | no | — | Producto al que pone precio (products.id). |
| `variant_id` | `uuid` | sí | — | Presentación a la que aplica (variants.id, del mismo producto); nula = cualquier presentación. |
| `price_cents` | `bigint` | no | — | Precio en centavos con IVA incluido (ADR-0012), antes de recargos de opciones. Mayor que cero. |
| `active` | `boolean` | no | `true` | Falso si la regla ya no se usa (se reemplazó o se quitó); una regla inactiva no se considera al calcular. El precio sí se puede cambiar en la misma regla. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién creó la regla (users.id); nulo si la creó la semilla o el sistema. |

**Restricciones:**

- `price_rules_company_id_id_key`: `UNIQUE (company_id, id)`
- `price_rules_company_id_product_id_fkey`: `FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id)`
- `price_rules_company_id_product_id_id_key`: `UNIQUE (company_id, product_id, id)`
- `price_rules_company_id_product_id_variant_id_fkey`: `FOREIGN KEY (company_id, product_id, variant_id) REFERENCES variants(company_id, product_id, id)`
- `price_rules_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `price_rules_pkey`: `PRIMARY KEY (id)`
- `price_rules_price_cents_check`: `CHECK ((price_cents > 0))`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.products`

Lo que vende una empresa (ceviche, michelada, Coca Cola). El menú es de la empresa; cada sucursal solo lo ajusta (branch_products). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del producto (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa dueña del producto (companies.id). |
| `category_id` | `uuid` | no | — | Sección del menú en la que aparece (categories.id, de la misma empresa). |
| `name` | `text` | no | — | Nombre del producto como lo ve el cliente; único en la empresa. |
| `description` | `text` | sí | — | Descripción para el cliente; nula si no tiene. |
| `station_kind` | `text` | no | — | A qué tipo de estación va la comanda: cold (frío), hot (caliente) o bar (barra). La estación exacta de cada sucursal se elige en branch_products. |
| `tax_profile_id` | `uuid` | no | — | Perfil de impuesto con el que se cobra y se factura (tax_profiles.id, de la misma empresa). |
| `sort` | `integer` | no | `0` | Orden dentro de su sección: de menor a mayor. |
| `image_url` | `text` | sí | — | Dirección de la foto del producto; nula si no tiene. |
| `active` | `boolean` | no | `true` | Falso si el producto se quitó del menú por ahora (no se ofrece); para un agotado del día se usa availability_blocks. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó el producto; nulo si existe. Los pedidos viejos lo conservan en su instantánea. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién creó el producto (users.id); nulo si lo creó la semilla o el sistema. |

**Restricciones:**

- `products_company_id_category_id_fkey`: `FOREIGN KEY (company_id, category_id) REFERENCES categories(company_id, id)`
- `products_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `products_company_id_id_key`: `UNIQUE (company_id, id)`
- `products_company_id_tax_profile_id_fkey`: `FOREIGN KEY (company_id, tax_profile_id) REFERENCES tax_profiles(company_id, id)`
- `products_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `products_description_check`: `CHECK ((description <> ''::text))`
- `products_image_url_check`: `CHECK ((image_url <> ''::text))`
- `products_name_check`: `CHECK ((name <> ''::text))`
- `products_pkey`: `PRIMARY KEY (id)`
- `products_station_kind_check`: `CHECK ((station_kind = ANY (ARRAY['cold'::text, 'hot'::text, 'bar'::text])))`

**Índices:**

- `CREATE UNIQUE INDEX products_company_id_name_key ON public.products USING btree (company_id, name) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.realtime_tickets`

Boletos sin usar para abrir el WebSocket (ADR-0026 §12): duran 30 segundos y sirven una vez. Usarlo lo borra, y pedir uno nuevo borra los vencidos: aquí nunca se acumulan. RLS forzado solo para umami_owner; la API los toca por las funciones de auth.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `token_hash` | `text` | no | — | Huella SHA-256 (hexadecimal) del boleto umt_…; nunca el boleto. |
| `session_id` | `uuid` | sí | — | La sesión del personal que lo pidió (sessions.id); nula si es del seguimiento de un cliente. |
| `order_id` | `uuid` | sí | — | El pedido que sigue el cliente (orders.id), del que salen su empresa y su sucursal; nulo si es de una sesión. |
| `created_at` | `timestamp with time zone` | no | — | Cuándo se pidió (UTC). |
| `expires_at` | `timestamp with time zone` | no | — | Hasta cuándo sirve (UTC): 30 segundos después de pedirlo. |

**Restricciones:**

- `realtime_tickets_check`: `CHECK ((expires_at > created_at))`
- `realtime_tickets_check1`: `CHECK ((num_nonnulls(session_id, order_id) = 1))`
- `realtime_tickets_order_id_fkey`: `FOREIGN KEY (order_id) REFERENCES orders(id)`
- `realtime_tickets_pkey`: `PRIMARY KEY (token_hash)`
- `realtime_tickets_session_id_fkey`: `FOREIGN KEY (session_id) REFERENCES sessions(id)`
- `realtime_tickets_token_hash_check`: `CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text))`

**Índices:**

- `CREATE INDEX realtime_tickets_expires_at_idx ON public.realtime_tickets USING btree (expires_at)`

**Políticas de RLS:**

- `auth_functions_only` (permissive, ALL, para umami_owner): usa `true`; al escribir, `true`

**Dueño:** `umami_owner`. **Permisos:** ninguno además del dueño.

#### `public.service_hours`

Días y horas en que una sucursal recibe pedidos en línea: un rango de un día de operación en una modalidad, con una hora cada slot_minutes. Al guardar horarios nuevos, los anteriores se archivan. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del rango (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa (companies.id). |
| `branch_id` | `uuid` | no | — | La sucursal (branches.id, de la misma empresa). |
| `weekday` | `smallint` | no | — | Día de operación de la semana, de 0 (domingo) a 6 (sábado). La 01:00 del viernes de operación es la madrugada del sábado. |
| `service_mode` | `text` | no | — | Modalidad: pickup (para recoger) o delivery (a domicilio). |
| `starts_at` | `time without time zone` | no | — | Primera hora que se ofrece, en el reloj de la sucursal. |
| `ends_at` | `time without time zone` | no | — | Hasta qué hora, incluida, en el reloj de la sucursal; si es menor que starts_at, es del día siguiente del calendario. |
| `slot_minutes` | `integer` | no | — | Cada cuántos minutos se ofrece una hora (de 5 a 240). |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se reemplazó por otros horarios; nulo si está vigente. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién lo guardó (users.id); nulo si lo hizo la semilla o el sistema. |

**Restricciones:**

- `service_hours_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `service_hours_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `service_hours_pkey`: `PRIMARY KEY (id)`
- `service_hours_service_mode_check`: `CHECK ((service_mode = ANY (ARRAY['pickup'::text, 'delivery'::text])))`
- `service_hours_slot_minutes_check`: `CHECK (((slot_minutes >= 5) AND (slot_minutes <= 240)))`
- `service_hours_weekday_check`: `CHECK (((weekday >= 0) AND (weekday <= 6)))`

**Índices:**

- `CREATE INDEX service_hours_current_idx ON public.service_hours USING btree (branch_id) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.sessions`

Sesión iniciada (ADR-0026 §1): se busca por la huella del token en cada petición. Se cierra marcando revoked_at; nunca se borra. RLS forzado solo para umami_owner; la API la toca por las funciones de auth.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la sesión (UUIDv7). No es el token. |
| `token_hash` | `text` | no | — | Huella SHA-256 del token, en hexadecimal (64 caracteres). Con una copia de la base no se puede entrar. |
| `kind` | `text` | no | — | Cómo se inició: password (correo y contraseña), pin (dispositivo emparejado, 1.2.3) o customer (código del cliente, P-062). |
| `user_id` | `uuid` | no | — | La persona de la sesión (users.id). |
| `company_id` | `uuid` | sí | — | La empresa elegida (companies.id); nula mientras la persona, con asignaciones en varias, no elige. |
| `created_at` | `timestamp with time zone` | no | — | Cuándo se inició la sesión (UTC). |
| `last_used_at` | `timestamp with time zone` | no | — | Último uso registrado (UTC); se actualiza como mucho una vez por minuto. Con idle_timeout dice cuándo vence por inactividad. |
| `idle_timeout` | `interval` | sí | — | Tiempo sin uso tras el cual la sesión vence (1 hora con contraseña); nulo si no vence por inactividad. |
| `expires_at` | `timestamp with time zone` | no | — | Caducidad absoluta (UTC; 12 horas con contraseña). No se recorre con el uso. |
| `revoked_at` | `timestamp with time zone` | sí | — | Cuándo se cerró la sesión (UTC); nula si sigue abierta. |
| `revoked_reason` | `text` | sí | — | Por qué se cerró: logged_out, logged_out_everywhere, password_changed, company_changed (se emitió otra), access_removed, device_revoked (se dio de baja o se volvió a emparejar el dispositivo), replaced_on_device (otra persona entró en el mismo dispositivo) o pin_changed. |
| `ip` | `inet` | sí | — | IP desde la que se inició (dato personal: se informa en el aviso de privacidad, P-007). |
| `user_agent` | `text` | sí | — | Navegador o app que la inició (hasta 512 caracteres), para que la persona reconozca sus sesiones. |
| `device_id` | `uuid` | sí | — | En una sesión pin, el dispositivo al que está atada (devices.id, de la misma empresa); nula en las demás. |
| `must_change_pin` | `boolean` | no | `false` | Verdadero en una sesión pin abierta con un PIN temporal: toda ruta responde PIN_CHANGE_REQUIRED hasta cambiarlo. Al cambiarlo se emite otra sesión sin la marca. |

**Restricciones:**

- `sessions_check`: `CHECK ((expires_at > created_at))`
- `sessions_check1`: `CHECK (((revoked_at IS NULL) = (revoked_reason IS NULL)))`
- `sessions_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `sessions_company_id_id_key`: `UNIQUE (company_id, id)`
- `sessions_device_fkey`: `FOREIGN KEY (company_id, device_id) REFERENCES devices(company_id, id)`
- `sessions_idle_timeout_check`: `CHECK ((idle_timeout > '00:00:00'::interval))`
- `sessions_kind_check`: `CHECK ((kind = ANY (ARRAY['password'::text, 'pin'::text, 'customer'::text])))`
- `sessions_pin_has_device`: `CHECK (((kind = 'pin'::text) = (device_id IS NOT NULL)))`
- `sessions_pkey`: `PRIMARY KEY (id)`
- `sessions_revoked_reason_check`: `CHECK ((revoked_reason = ANY (ARRAY['logged_out'::text, 'logged_out_everywhere'::text, 'password_changed'::text, 'company_changed'::text, 'access_removed'::text, 'device_revoked'::text, 'replaced_on_device'::text, 'pin_changed'::text])))`
- `sessions_token_hash_check`: `CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text))`
- `sessions_token_hash_key`: `UNIQUE (token_hash)`
- `sessions_user_agent_check`: `CHECK ((length(user_agent) <= 512))`
- `sessions_user_id_fkey`: `FOREIGN KEY (user_id) REFERENCES users(id)`

**Índices:**

- `CREATE INDEX sessions_device_id_idx ON public.sessions USING btree (device_id) WHERE (revoked_at IS NULL)`
- `CREATE INDEX sessions_user_id_idx ON public.sessions USING btree (user_id) WHERE (revoked_at IS NULL)`

**Políticas de RLS:**

- `auth_functions_only` (permissive, ALL, para umami_owner): usa `true`; al escribir, `true`

**Dueño:** `umami_owner`. **Permisos:** ninguno además del dueño.

#### `public.staff_pins`

PIN de una persona en una empresa (CU-023, ADR-0026 §5): sirve en todas las sucursales de la empresa donde tenga asignación activa. RLS por empresa; umami_app lee todo menos pin_hash; el hash y las escrituras van por las funciones de auth.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `company_id` | `uuid` | no | — | Empresa del PIN (companies.id). |
| `user_id` | `uuid` | no | — | La persona (users.id). |
| `pin_hash` | `text` | no | — | Hash argon2id del PIN en formato PHC; nunca el PIN. La API no lo puede leer (permisos por columna). |
| `is_temporary` | `boolean` | no | — | Verdadero si lo puso el administrador: la persona tiene que cambiarlo al entrar (PIN_CHANGE_REQUIRED). |
| `failed_count` | `integer` | no | `0` | PIN fallidos seguidos desde el último acierto. A los 5 se bloquea y a los 10 se deshabilita. |
| `locked_until` | `timestamp with time zone` | sí | — | Hasta cuándo no se acepta el PIN (UTC); nula si no está bloqueado. 5 minutos al quinto fallido, el doble en cada uno más. |
| `disabled_at` | `timestamp with time zone` | sí | — | Cuándo se deshabilitó por 10 fallidos seguidos (UTC); nula si sirve. Solo un PIN temporal nuevo del administrador lo habilita. |
| `changed_at` | `timestamp with time zone` | no | — | Cuándo se puso el PIN actual (UTC). |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |

**Restricciones:**

- `staff_pins_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `staff_pins_failed_count_check`: `CHECK ((failed_count >= 0))`
- `staff_pins_pin_hash_check`: `CHECK ((pin_hash ~~ '$argon2id$%'::text))`
- `staff_pins_pkey`: `PRIMARY KEY (company_id, user_id)`
- `staff_pins_user_id_fkey`: `FOREIGN KEY (user_id) REFERENCES users(id)`

**Políticas de RLS:**

- `auth_functions_only` (permissive, ALL, para umami_owner): usa `true`; al escribir, `true`
- `company_isolation` (permissive, SELECT, para public): usa `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: SELECT solo en (company_id, user_id, is_temporary, failed_count, locked_until, disabled_at, changed_at, created_at, updated_at).

#### `public.stations`

Lugar de una sucursal donde se prepara algo (barra fría, cocina caliente, barra de bebidas): recibe las comandas de su tipo. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la estación (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa de la sucursal (companies.id). |
| `branch_id` | `uuid` | no | — | Sucursal en la que está (branches.id, de la misma empresa). |
| `name` | `text` | no | — | Nombre como lo ve el personal («Barra fría»); único en la sucursal. |
| `kind` | `text` | no | — | Tipo: cold (frío), hot (caliente) o bar (barra). Un producto va a la estación de su products.station_kind, salvo que branch_products diga otra. |
| `late_enabled` | `boolean` | no | `true` | Verdadero si la estación marca como retrasadas las comandas que pasan de late_after_minutes (condición «retrasado», estados.md). |
| `late_after_minutes` | `integer` | no | — | Minutos después de los cuales una comanda se marca retrasada. De fábrica: frío 20, caliente 20, barra 10 (D4). |
| `sort` | `integer` | no | `0` | Orden en el que se muestran: de menor a mayor. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó la estación; nula si está activa. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién creó la estación (users.id); nulo si la creó la semilla o el sistema. |

**Restricciones:**

- `stations_company_id_branch_id_fkey`: `FOREIGN KEY (company_id, branch_id) REFERENCES branches(company_id, id)`
- `stations_company_id_branch_id_id_key`: `UNIQUE (company_id, branch_id, id)`
- `stations_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `stations_kind_check`: `CHECK ((kind = ANY (ARRAY['cold'::text, 'hot'::text, 'bar'::text])))`
- `stations_late_after_minutes_check`: `CHECK ((late_after_minutes > 0))`
- `stations_name_check`: `CHECK ((name <> ''::text))`
- `stations_pkey`: `PRIMARY KEY (id)`

**Índices:**

- `CREATE UNIQUE INDEX stations_branch_id_name_key ON public.stations USING btree (branch_id, name) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.tax_factor_types`

Catálogo c_TipoFactor del SAT (CFDI 4.0): cómo se calcula un impuesto: Tasa (un porcentaje del importe), Cuota (una cantidad por unidad) o Exento (no se cobra).

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `code` | `text` | no | — | Clave del catálogo c_TipoFactor: Tasa, Cuota o Exento (así, con mayúscula inicial, va en el CFDI). |
| `valid_from` | `date` | no | — | Fecha de inicio de vigencia en el catálogo del SAT. |
| `valid_to` | `date` | sí | — | Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente. |

**Restricciones:**

- `tax_factor_types_check`: `CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)))`
- `tax_factor_types_code_check`: `CHECK ((code <> ''::text))`
- `tax_factor_types_pkey`: `PRIMARY KEY (code)`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: SELECT.

#### `public.tax_objects`

Catálogo c_ObjetoImp del SAT (CFDI 4.0): si un concepto de la factura es objeto de impuesto y cómo se desglosa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `code` | `character(2)` | no | — | Clave del catálogo c_ObjetoImp, dos dígitos: 01 no objeto, 02 sí objeto de impuesto… |
| `name` | `text` | no | — | Descripción tal como la publica el SAT. |
| `valid_from` | `date` | no | — | Fecha de inicio de vigencia en el catálogo del SAT. |
| `valid_to` | `date` | sí | — | Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente. |

**Restricciones:**

- `tax_objects_check`: `CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)))`
- `tax_objects_code_check`: `CHECK ((code ~ '^[0-9]{2}$'::text))`
- `tax_objects_name_check`: `CHECK ((name <> ''::text))`
- `tax_objects_pkey`: `PRIMARY KEY (code)`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: SELECT.

#### `public.tax_profile_lines`

Los impuestos que traslada un perfil, uno por renglón (la cerveza: IEPS e IVA). Solo traslados: las retenciones dependen del receptor de la factura y se resuelven al facturar (sesión 3.1). El valor tiene que estar en el catálogo c_TasaOCuota (catalog.ValidateTaxProfile). RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del renglón (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa dueña (companies.id). |
| `profile_id` | `uuid` | no | — | Perfil al que pertenece (tax_profiles.id, de la misma empresa). |
| `tax_code` | `character(3)` | no | — | Impuesto que se traslada: clave de c_Impuesto (taxes.code; 002 IVA, 003 IEPS). Uno por perfil. |
| `factor_type` | `text` | no | — | Cómo se calcula: clave de c_TipoFactor (tax_factor_types.code): Tasa, Cuota o Exento. |
| `tax_rate_id` | `integer` | sí | — | Renglón de c_TasaOCuota (tax_rates.id) que permite este valor, del mismo impuesto y factor y para traslado; nulo si es Exento. |
| `is_transfer` | `boolean` | no | `true` | Siempre verdadero: el perfil solo traslada. Sirve para que la llave exija un renglón del catálogo que permita el traslado. |
| `rate_micros` | `bigint` | sí | — | Tasa o cuota en millonésimas (0.160000 = 160000), igual al valor fijo del renglón o dentro de su rango; nula si es Exento. Entero, sin decimales (ADR-0012). |
| `sort` | `integer` | no | `0` | Orden de cálculo: primero el IEPS y después el IVA (la base del IVA incluye el IEPS; se confirma en la sesión 3.1, P-041). |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se quitó el renglón; nulo si está vigente. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién creó el renglón (users.id); nulo si lo creó la semilla o el sistema. |

**Restricciones:**

- `tax_profile_lines_check`: `CHECK (((factor_type = 'Exento'::text) = ((tax_rate_id IS NULL) AND (rate_micros IS NULL))))`
- `tax_profile_lines_check1`: `CHECK (((tax_rate_id IS NULL) = (rate_micros IS NULL)))`
- `tax_profile_lines_company_id_profile_id_fkey`: `FOREIGN KEY (company_id, profile_id) REFERENCES tax_profiles(company_id, id)`
- `tax_profile_lines_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `tax_profile_lines_factor_type_fkey`: `FOREIGN KEY (factor_type) REFERENCES tax_factor_types(code)`
- `tax_profile_lines_is_transfer_check`: `CHECK (is_transfer)`
- `tax_profile_lines_pkey`: `PRIMARY KEY (id)`
- `tax_profile_lines_profile_id_tax_code_key`: `UNIQUE (profile_id, tax_code)`
- `tax_profile_lines_rate_micros_check`: `CHECK ((rate_micros >= 0))`
- `tax_profile_lines_tax_code_fkey`: `FOREIGN KEY (tax_code) REFERENCES taxes(code)`
- `tax_profile_lines_tax_code_is_transfer_fkey`: `FOREIGN KEY (tax_code, is_transfer) REFERENCES taxes(code, allows_transfer)`
- `tax_profile_lines_tax_rate_id_tax_code_factor_type_is_tran_fkey`: `FOREIGN KEY (tax_rate_id, tax_code, factor_type, is_transfer) REFERENCES tax_rates(id, tax_code, factor_type, allows_transfer)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.tax_profiles`

Perfil de impuesto de los productos de una empresa («IVA 16 %», «Cerveza: IEPS 26.5 % e IVA 16 %»): si es objeto de impuesto y, en tax_profile_lines, qué impuestos se trasladan. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador del perfil (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa dueña del perfil (companies.id). |
| `name` | `text` | no | — | Nombre para el administrador («IVA 16 %», «Cerveza: IVA e IEPS»); único en la empresa. |
| `tax_object_code` | `character(2)` | no | — | Si el concepto es objeto de impuesto: clave del catálogo c_ObjetoImp del SAT (tax_objects.code; 02 = sí objeto de impuesto). |
| `included_in_price` | `boolean` | no | `true` | Verdadero si los precios del menú ya incluyen el impuesto (lo normal en México; ADR-0012). |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó el perfil; nulo si está activo. Nada se borra. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién creó el perfil (users.id); nulo si lo creó la semilla o el sistema. |

**Restricciones:**

- `tax_profiles_company_id_fkey`: `FOREIGN KEY (company_id) REFERENCES companies(id)`
- `tax_profiles_company_id_id_key`: `UNIQUE (company_id, id)`
- `tax_profiles_company_id_name_key`: `UNIQUE (company_id, name)`
- `tax_profiles_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `tax_profiles_name_check`: `CHECK ((name <> ''::text))`
- `tax_profiles_pkey`: `PRIMARY KEY (id)`
- `tax_profiles_tax_object_code_fkey`: `FOREIGN KEY (tax_object_code) REFERENCES tax_objects(code)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

#### `public.tax_rates`

Catálogo c_TasaOCuota del SAT (CFDI 4.0): los valores de tasa o cuota permitidos para cada impuesto y factor, fijos o en un rango, y si sirven para traslado o retención.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `integer` | no | — | Número del renglón, puesto por PostgreSQL (el catálogo del SAT no tiene una clave propia). |
| `tax_code` | `character(3)` | no | — | Impuesto del renglón (taxes.code). «IVA Crédito aplicado del 50%» es IVA (002). |
| `label` | `text` | no | — | El impuesto como lo escribe el SAT en este catálogo («IVA», «IEPS», «IVA Crédito aplicado del 50%»). |
| `factor_type` | `text` | no | — | Tipo de factor del renglón (tax_factor_types.code): Tasa o Cuota. |
| `is_range` | `boolean` | no | — | Verdadero si el renglón es un rango (cualquier valor de min_micros a max_micros); falso si es un valor fijo (max_micros). |
| `min_micros` | `bigint` | sí | — | Valor mínimo del rango en millonésimas (0.000000 = 0); nulo en un valor fijo. |
| `max_micros` | `bigint` | no | — | Valor fijo, o máximo del rango, en millonésimas: 0.160000 (16 %) = 160000; una cuota de 72.1605 = 72160500. Entero, sin decimales (ADR-0012). |
| `allows_transfer` | `boolean` | no | — | Verdadero si este valor se puede usar para trasladar el impuesto. |
| `allows_withholding` | `boolean` | no | — | Verdadero si este valor se puede usar para retener el impuesto (las retenciones se resuelven en la factura, sesión 3.1). |
| `valid_from` | `date` | no | — | Fecha de inicio de vigencia en el catálogo del SAT. |
| `valid_to` | `date` | sí | — | Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente. |

**Restricciones:**

- `tax_rates_check`: `CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)))`
- `tax_rates_check1`: `CHECK (((is_range AND (min_micros IS NOT NULL) AND (min_micros <= max_micros)) OR ((NOT is_range) AND (min_micros IS NULL))))`
- `tax_rates_factor_type_fkey`: `FOREIGN KEY (factor_type) REFERENCES tax_factor_types(code)`
- `tax_rates_id_tax_code_factor_type_allows_transfer_key`: `UNIQUE (id, tax_code, factor_type, allows_transfer)`
- `tax_rates_label_check`: `CHECK ((label <> ''::text))`
- `tax_rates_max_micros_check`: `CHECK ((max_micros >= 0))`
- `tax_rates_min_micros_check`: `CHECK ((min_micros >= 0))`
- `tax_rates_pkey`: `PRIMARY KEY (id)`
- `tax_rates_tax_code_fkey`: `FOREIGN KEY (tax_code) REFERENCES taxes(code)`
- `tax_rates_tax_code_label_factor_type_is_range_min_micros_ma_key`: `UNIQUE NULLS NOT DISTINCT (tax_code, label, factor_type, is_range, min_micros, max_micros)`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: SELECT.

#### `public.taxes`

Catálogo c_Impuesto del SAT (CFDI 4.0): los impuestos que se pueden trasladar o retener en una factura.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `code` | `character(3)` | no | — | Clave del impuesto en el catálogo c_Impuesto, tres dígitos: 001 ISR, 002 IVA, 003 IEPS. |
| `name` | `text` | no | — | Nombre del impuesto tal como lo publica el SAT. |
| `allows_withholding` | `boolean` | no | — | Verdadero si el SAT permite retener este impuesto (columna «Retención»). |
| `allows_transfer` | `boolean` | no | — | Verdadero si el SAT permite trasladar este impuesto (columna «Traslado»). El ISR solo se retiene. |
| `scope` | `text` | no | — | federal o local, según el SAT. |
| `valid_from` | `date` | no | — | Fecha de inicio de vigencia en el catálogo del SAT. |
| `valid_to` | `date` | sí | — | Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente. |

**Restricciones:**

- `taxes_check`: `CHECK (((valid_to IS NULL) OR (valid_to >= valid_from)))`
- `taxes_code_allows_transfer_key`: `UNIQUE (code, allows_transfer)`
- `taxes_code_check`: `CHECK ((code ~ '^[0-9]{3}$'::text))`
- `taxes_name_check`: `CHECK ((name <> ''::text))`
- `taxes_pkey`: `PRIMARY KEY (code)`
- `taxes_scope_check`: `CHECK ((scope = ANY (ARRAY['federal'::text, 'local'::text])))`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: SELECT.

#### `public.user_credentials`

Contraseña de una persona (argon2id). Es de la persona, no de una empresa: no lleva company_id. RLS forzado solo para umami_owner; la API no tiene permisos y la toca por las funciones de auth (ADR-0026 §2 y §3).

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `user_id` | `uuid` | no | — | La persona (users.id). Una fila por persona con contraseña; el personal que solo entra con PIN no tiene. |
| `password_hash` | `text` | no | — | Hash argon2id en formato PHC ($argon2id$v=19$m=…,t=…,p=…$sal$hash). Nunca la contraseña en claro. |
| `password_changed_at` | `timestamp with time zone` | no | — | Cuándo se puso la contraseña actual (UTC). |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |

**Restricciones:**

- `user_credentials_password_hash_check`: `CHECK ((password_hash ~~ '$argon2id$%'::text))`
- `user_credentials_pkey`: `PRIMARY KEY (user_id)`
- `user_credentials_user_id_fkey`: `FOREIGN KEY (user_id) REFERENCES users(id)`

**Políticas de RLS:**

- `auth_functions_only` (permissive, ALL, para umami_owner): usa `true`; al escribir, `true`

**Dueño:** `umami_owner`. **Permisos:** ninguno además del dueño.

#### `public.users`

Persona que entra a Umami. Identidad global: puede trabajar en varias empresas. RLS: solo se ven las personas con una asignación (memberships) en la empresa declarada.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la persona (UUIDv7, ADR-0013). Lo genera Go al crearla, porque la fila no se puede leer hasta tener su asignación. |
| `name` | `text` | no | — | Nombre de la persona como lo ve el personal (en tickets, comandas y la auditoría). |
| `email` | `text` | sí | — | Correo para entrar con contraseña (el administrador). Nulo para quien solo entra con PIN. Único sin importar mayúsculas. |
| `phone` | `text` | sí | — | Teléfono de contacto de la persona; nulo si no se capturó. |
| `is_platform_admin` | `boolean` | no | `false` | Verdadero para el superadministrador de Umami (SUP, fase 4): administra empresas y no tiene asignaciones. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó a la persona en todo Umami; nulo si está activa. Nada se borra. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC); la actualiza cada consulta que la cambia. |

**Restricciones:**

- `users_email_check`: `CHECK ((email ~ '^[^@\s]+@[^@\s]+$'::text))`
- `users_name_check`: `CHECK ((name <> ''::text))`
- `users_phone_check`: `CHECK ((phone <> ''::text))`
- `users_pkey`: `PRIMARY KEY (id)`

**Índices:**

- `CREATE UNIQUE INDEX users_email_key ON public.users USING btree (lower(email)) WHERE (email IS NOT NULL)`

**Políticas de RLS:**

- `auth_functions_read` (permissive, SELECT, para umami_owner): usa `true`
- `company_declared_insert` (permissive, INSERT, para public); al escribir, `(current_company_id() IS NOT NULL)`
- `member_of_company_read` (permissive, SELECT, para public): usa `(EXISTS ( SELECT 1 FROM memberships m WHERE ((m.user_id = users.id) AND (m.company_id = current_company_id()))))`
- `member_of_company_update` (permissive, UPDATE, para public): usa `(EXISTS ( SELECT 1 FROM memberships m WHERE ((m.user_id = users.id) AND (m.company_id = current_company_id()) AND (m.archived_at IS NULL))))`; al escribir, `(EXISTS ( SELECT 1 FROM memberships m WHERE ((m.user_id = users.id) AND (m.company_id = current_company_id()) AND (m.archived_at IS NULL))))`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT. `umami_app`: UPDATE solo en (name, phone, updated_at).

#### `public.variants`

Presentación de un producto con nombre propio (½ litro, litro, kilo, pieza, tipo de michelada). Todo producto tiene al menos una. RLS por empresa.

| Columna | Tipo | Nula | Por omisión | Qué guarda |
|---|---|---|---|---|
| `id` | `uuid` | no | `uuidv7()` | Identificador de la presentación (UUIDv7). |
| `company_id` | `uuid` | no | — | Empresa dueña (companies.id). |
| `product_id` | `uuid` | no | — | Producto al que pertenece (products.id, de la misma empresa). |
| `name` | `text` | no | — | Nombre de la presentación como lo ve el cliente; único en el producto. |
| `unit` | `text` | no | — | Qué clase de presentación es: size (tamaño), piece (pieza) o unit (unidad, la de un producto sin presentaciones). |
| `sort` | `integer` | no | `0` | Orden en el que se muestran: de menor a mayor. |
| `archived_at` | `timestamp with time zone` | sí | — | Cuándo se archivó la presentación; nula si existe. |
| `created_at` | `timestamp with time zone` | no | `now()` | Cuándo se creó la fila (UTC). |
| `updated_at` | `timestamp with time zone` | no | `now()` | Última modificación de la fila (UTC). |
| `created_by` | `uuid` | sí | — | Quién creó la presentación (users.id); nulo si la creó la semilla o el sistema. |

**Restricciones:**

- `variants_company_id_product_id_fkey`: `FOREIGN KEY (company_id, product_id) REFERENCES products(company_id, id)`
- `variants_company_id_product_id_id_key`: `UNIQUE (company_id, product_id, id)`
- `variants_created_by_fkey`: `FOREIGN KEY (created_by) REFERENCES users(id)`
- `variants_name_check`: `CHECK ((name <> ''::text))`
- `variants_pkey`: `PRIMARY KEY (id)`
- `variants_unit_check`: `CHECK ((unit = ANY (ARRAY['size'::text, 'piece'::text, 'unit'::text])))`

**Índices:**

- `CREATE UNIQUE INDEX variants_product_id_name_key ON public.variants USING btree (product_id, name) WHERE (archived_at IS NULL)`

**Políticas de RLS:**

- `company_isolation` (permissive, ALL, para public): usa `(company_id = current_company_id())`; al escribir, `(company_id = current_company_id())`

**Dueño:** `umami_owner`. **Permisos:** `umami_app`: INSERT, SELECT, UPDATE.

**Funciones y procedimientos de `public`:**

| Nombre | Recibe | Devuelve | Seguridad | La pueden llamar | Qué hace |
|---|---|---|---|---|---|
| `current_company_id` | — | `uuid` | invoker | `PUBLIC` | Empresa declarada en la transacción actual (app.company_id, con set_config local). Nula si no se declaró: las políticas de RLS no devuelven filas. ADR-0011. |
| `open_branch_company` | `p_branch_id uuid` | `uuid` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Empresa de una sucursal que existe y no está archivada; nulo si no. Para las rutas públicas del menú (sesión 1.3.2), que no tienen sesión de la que salga la empresa. |
| `open_storefront` | `p_slug text` | `TABLE(company_id uuid, branch_id uuid)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Empresa y sucursal de una dirección pública (sin importar mayúsculas), si la sucursal no está archivada; ninguna fila si no. Para la página de pedidos (ADR-0029), que no tiene sesión de la que salga la empresa. |
| `open_tracking` | `p_token_hash text` | `TABLE(company_id uuid, branch_id uuid, order_id uuid)` | definer, `search_path=pg_catalog, public, pg_temp` | `umami_app` | Empresa, sucursal y orden de la huella de un enlace de seguimiento; ninguna fila si no existe. Que el enlace siga vigente lo decide Go. Para la página de seguimiento (ADR-0033), que no tiene sesión de la que salga la empresa. |

### Vistas, triggers, tipos y secuencias

- Secuencia `public.tax_rates_id_seq`

<!-- esquema-actual:fin -->
