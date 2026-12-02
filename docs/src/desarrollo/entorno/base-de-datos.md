# Base de datos: conectarse a PostgreSQL de Docker

PostgreSQL 19 corre en el contenedor `umami-db-1` ([Levantar y detener servicios](servicios.md)). Desde tu computadora
te conectas como si estuviera instalado localmente, en el puerto **5434**. Esta página explica cómo verlo con
**pgAdmin** (interfaz gráfica) o con **psql** (terminal), y qué cambia según el **rol** con el que entres.

> **Qué hay hoy (sesión 1.1.3):** los catálogos del SAT de monedas (`currencies`, 183 filas) y de impuestos (`taxes`,
> `tax_factor_types`, `tax_rates`, `tax_objects`); `companies` y `branches`;
> el personal (`users`, `memberships`, `membership_roles`) y los dispositivos (`devices`); el menú de la empresa
> (`tax_profiles` y `tax_profile_lines`, `categories`, `products`, `variants`, `option_groups`, `options`, `option_group_variants`,
> `price_rules`, `price_rule_conditions`, `menu_snapshots`) y sus ajustes por sucursal (`stations`, `branch_products`,
> `branch_price_overrides`, `availability_blocks`, `device_stations`). Todas vacías hasta que se cargue la semilla en la
> 1.1.4. Y `goose_db_version` (las migraciones aplicadas). Las tablas se
> crean con las migraciones de `backend/internal/store/migrations/` (ADR-0025); cómo se instala todo, en la sección
> siguiente.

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
4. `go run ./backend/cmd/migrate up` y `scripts/servicios/probar-go.sh`.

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
