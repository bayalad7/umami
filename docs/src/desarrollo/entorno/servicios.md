# Levantar y detener servicios

En el día a día necesitas dos cosas corriendo: **PostgreSQL** (en Docker) y la **API** (con `go run`). Los scripts
de `scripts/servicios/` hacen todo en un paso. Requisito: el entorno de [Instalación](instalacion.md) y Docker
Desktop abierto.

## Levantar

| Desde | Cómo |
|---|---|
| VS Code | **Cmd+Shift+B** (macOS) o **Ctrl+Shift+B** (Windows/Linux): tarea «Levantar servicios» |
| Terminal macOS/Linux | `scripts/servicios/levantar.sh` |
| Finder (macOS) | Doble clic en `scripts/servicios/levantar.command` |
| Windows | `powershell -ExecutionPolicy Bypass -File scripts\servicios\levantar.ps1` |

Qué hace, en orden:

1. Si no existe `.env`, lo crea copiando `.env.example`, y lee sus variables (línea por línea, sin ejecutarlo: un
   valor con `&`, `$` o espacios se toma tal cual).
2. Revisa que Docker esté corriendo; si no, te lo dice y se detiene.
3. Levanta PostgreSQL 19 (`docker compose up -d --wait db`) y espera a que acepte conexiones.
4. Prepara la base: crea los roles si faltan y aplica las migraciones pendientes (§Base de datos, abajo). Si ya
   está al día, no hace nada.
5. Arranca la API con `go run ./backend/cmd/api`.

> **Si tu `.env` es de antes de la sesión 1.1.1**, el script se detiene con «Faltan variables en tu .env» y te dice
> cuáles. Copia de `.env.example` las líneas `DATABASE_URL` (ahora con `umami_app`), `MIGRATIONS_DATABASE_URL`,
> `ADMIN_DATABASE_URL` y `UMAMI_TEST_DATABASE_URL`, o borra `.env` para que se cree de nuevo.

Listo cuando ves la línea `"msg":"servidor escuchando"`. Compruébalo:

```bash
curl localhost:8090/health
# {"status":"ok","version":"dev"}
curl localhost:8090/ready
# {"status":"ready","database":"ok"}   ← si PostgreSQL no contesta: 503 SERVICE_UNAVAILABLE
```

`/health` dice que el proceso está vivo y nunca toca la base (lo usa Docker); `/ready` dice si puede atender, con un
`ping` a PostgreSQL (lo usarán el balanceador y los monitores). Desde la 1.2.2 la API **necesita** PostgreSQL para
arrancar: si `DATABASE_URL` falta o la base no responde, se detiene con el error en español.

Desde la 1.3.4 la API también usa **`UMAMI_WEB_URL`**: la dirección de `apps/web`, con la que arma los enlaces de las
invitaciones (`<UMAMI_WEB_URL>/invitacion#<token>`). En desarrollo y en pruebas, si falta, vale `https://localhost:5180`
(el puerto de `apps/web`); en producción **no tiene valor por omisión** y la API se niega a arrancar sin ella, para no
mandar enlaces a `localhost`. Tiene que ser `https://` con servidor, sin usuario, sin `?` y sin `#`; la «/» final se
quita. Las migraciones, la semilla y `cmd/admin` no la necesitan.

Desde la 1.4.1, **`UMAMI_PEDIDOS_DIR`** (opcional) es la carpeta con la web de pedidos ya compilada
(`apps/pedidos/dist`, ADR-0029 §4). Con ella, la API sirve también la página de cada sucursal en `/<dirección>`: el
`index.html` con el título, las etiquetas para la vista previa de WhatsApp, el menú ya escrito en HTML (se ve antes
de que llegue el JavaScript) y los datos de la página dentro, y sus archivos en `/assets/`. Sin ella (lo normal en desarrollo), la API solo responde la API y Vite sirve la página en
`https://localhost:5181`. Si la carpeta no tiene `index.html`, la API se niega a arrancar. Para probarlo:

```bash
pnpm --filter @umami/pedidos build
# en tu .env: UMAMI_PEDIDOS_DIR=apps/pedidos/dist   (levantar.sh lee .env; la ruta es desde la raíz del repositorio)
scripts/servicios/levantar.sh
curl -s http://localhost:8090/<dirección> | grep og:title    # la vista previa que verá WhatsApp
```

Después, abre `http://localhost:8090/<dirección>` en el navegador: es la misma página que en Vite, servida por la API
como en producción. Para volver a lo normal, deja `UMAMI_PEDIDOS_DIR=` vacía.

### Datos ficticios: ver qué guarda Umami

`scripts/servicios/datos-ficticios.sh` carga datos inventados en tu base `umami` recorriendo los flujos reales de la
API e imprime qué quedó en cada tabla. Cómo cargarlos, generarlos (una escena por flujo) y verlos en pgAdmin:
[Datos ficticios](datos-ficticios.md).

### Restablecer una contraseña (superadministrador)

Mientras Umami no envía correos, una contraseña olvidada se restablece desde el servidor (ADR-0026 §2). La contraseña
se lee de la entrada estándar, nunca de un argumento (quedaría en el historial):

```bash
set -a; source .env; set +a                       # DATABASE_URL, con el rol umami_app
read -rs PASS                                     # escribe la contraseña nueva (no se ve) y Enter
printf '%s\n' "$PASS" | go run ./backend/cmd/admin reset-password --email persona@ejemplo.mx
unset PASS
```

Cierra todas las sesiones de esa persona y queda en el registro de accesos.

**Ctrl+C** detiene la API (de forma limpia: termina lo que estaba atendiendo). PostgreSQL sigue corriendo.

## Detener

| Desde | Cómo |
|---|---|
| VS Code | Paleta de comandos → «Tasks: Run Task» → «Detener servicios» |
| Terminal macOS/Linux | `scripts/servicios/detener.sh` |
| Finder (macOS) | Doble clic en `scripts/servicios/detener.command` |
| Windows | `powershell -ExecutionPolicy Bypass -File scripts\servicios\detener.ps1` |

Apaga PostgreSQL (y la API si la levantaste dentro de Docker). **Los datos se conservan** en el volumen
`umami_db-data`.

## Puertos

| Servicio | Dirección | Por qué ese puerto |
|---|---|---|
| API | `http://localhost:8090` (con `go run` escucha solo en `127.0.0.1`: `HOST` en `.env`) | 8080 lo usa cargo-3d; así pueden correr los dos a la vez |
| PostgreSQL | `127.0.0.1:5434`, base `umami`; usuarios `umami`, `umami_owner` y `umami_app`, sin contraseña | 5432 suele ser el PostgreSQL del sistema y 5433 es cargo-3d |

PostgreSQL solo escucha en tu computadora (`127.0.0.1`), por eso en desarrollo no pide contraseña (ADR-0015).
Conéctate con cualquier cliente (`psql -h 127.0.0.1 -p 5434 -U umami umami`, DBeaver, pgAdmin): ver
[Base de datos](base-de-datos.md).

## Base de datos: roles y migraciones

Umami se conecta a PostgreSQL con **tres roles**, cada uno con lo mínimo que necesita (ADR-0011):

| Rol | Variable de `.env` | Para qué | Qué puede hacer |
|---|---|---|---|
| `umami` (administrador de Docker) | `ADMIN_DATABASE_URL` | Crear los otros dos roles | Todo; se salta Row Level Security |
| `umami_owner` | `MIGRATIONS_DATABASE_URL` | Aplicar las migraciones | Es dueño de las tablas; RLS forzado también le aplica |
| `umami_app` | `DATABASE_URL` | La API | Leer, crear y modificar filas de **su empresa**; no borra, no cambia el esquema, no apaga RLS |

Los comandos (los corre `levantar.sh`; a mano, con las variables de `.env` cargadas):

```bash
go run ./backend/cmd/migrate bootstrap   # crea umami_owner y umami_app si faltan
go run ./backend/cmd/migrate up          # aplica las migraciones pendientes
go run ./backend/cmd/migrate status      # lista cuáles están aplicadas
go run ./backend/cmd/migrate down        # revierte la última (se niega con UMAMI_ENV=production)
```

Las migraciones viven en `backend/internal/store/migrations/` (formato de goose, ADR-0025) y van dentro del binario.
**Una migración ya aplicada no se edita:** el cambio va en una migración nueva. Cada tabla y columna nueva lleva su
`COMMENT ON` en español; una prueba falla si falta (ADR-0023 §12).

Para mirar la base con pgAdmin o `psql`, con qué rol entrar y cómo ver lo que ve la API: [Base de datos: conectarse a
PostgreSQL de Docker](base-de-datos.md).

## Pruebas con base de datos

Las pruebas de `internal/store` (separación por empresa, esquema, migraciones) necesitan PostgreSQL:

| Desde | Cómo |
|---|---|
| Terminal macOS/Linux | `scripts/servicios/probar-go.sh` (acepta argumentos de `go test`: `-run TestCompany -v`) |
| Windows | `powershell -ExecutionPolicy Bypass -File scripts\servicios\probar-go.ps1` |

Usan el **mismo PostgreSQL de desarrollo**, sin crear contenedores ni volúmenes: cada prueba crea su propia base
desechable (`umami_test_…`), la migra, la usa y la borra al terminar. La base `umami` no se toca. La URL viene de
`UMAMI_TEST_DATABASE_URL`.

`go test ./backend/...` sin esa variable **se salta** esas pruebas en tu computadora (dice «ok» igual); en el CI
fallan si falta. Por eso, antes de dar algo por terminado, usa `probar-go.sh`.

## Consultas y código generado

Las consultas SQL viven en `backend/internal/store/queries/*.sql` y **sqlc** las convierte en funciones de Go en
`backend/internal/store/sqlcgen/` (no se edita a mano). Al cambiar una consulta o una migración:

```bash
cd backend/internal/store && sqlc generate   # sqlc 1.31.1, ver Instalación
```

y se sube el código generado. El CI corre `sqlc diff` y falla si está desactualizado. Los comentarios de las
consultas y los `COMMENT ON` de las columnas pasan a la documentación del código generado.

## La API dentro de Docker (opcional)

Para probar la misma imagen que irá a producción:

```bash
docker compose --profile api up -d --build    # construye la imagen y la corre en 127.0.0.1:8090
docker compose --profile api down             # la apaga (con la base)
```

No corras a la vez la API con `go run` y la de Docker: las dos usan el puerto 8090.

## Problemas comunes

| Síntoma | Causa | Solución |
|---|---|---|
| `Docker no está corriendo` | Docker Desktop cerrado | Ábrelo y espera a que diga «Engine running» |
| `bind: address already in use` en 8090 | Otra API (o la de Docker) ya usa el puerto | `lsof -i :8090` para ver quién; detenla |
| `port is already allocated` en 5434 | Otro contenedor usa el puerto | `docker ps` y detén el que sobra |
| La base no arranca y `docker compose logs db` dice que falta la contraseña | No hay `.env` (o le falta `POSTGRES_HOST_AUTH_METHOD=trust`) | Copia `.env.example` a `.env` |
| `Faltan variables en tu .env` | Tu `.env` es de antes de la sesión 1.1.1 | Copia las líneas nuevas de `.env.example` (ver arriba) |
| `migrate` dice `relation "…" already exists` | La tabla se creó a mano, fuera de goose | En desarrollo: `docker compose down -v` (**pierdes los datos locales**) y vuelve a levantar |
| `role "umami_app" does not exist` | Todavía no se crearon los roles | `go run ./backend/cmd/migrate bootstrap` (lo hace `levantar.sh`) |
| Las pruebas de `store` dicen «ok» pero no se probó la base | Corriste `go test` sin `UMAMI_TEST_DATABASE_URL` | Usa `scripts/servicios/probar-go.sh` |
| Cambié `POSTGRES_*` en `.env` y no se aplica | Esas variables solo aplican al **crear** el volumen | Borra el volumen de desarrollo (**pierdes los datos locales**): `docker compose down -v` y vuelve a levantar |
