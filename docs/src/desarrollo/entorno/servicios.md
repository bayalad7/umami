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

1. Revisa que Docker esté corriendo; si no, te lo dice y se detiene.
2. Si no existe `.env`, lo crea copiando `.env.example`.
3. Levanta PostgreSQL 19 (`docker compose up -d --wait db`) y espera a que acepte conexiones.
4. Lee las variables de `.env` (línea por línea, sin ejecutarlo: un valor con `&`, `$` o espacios se toma tal
   cual) y arranca la API con `go run ./backend/cmd/api`.

Listo cuando ves la línea `"msg":"servidor escuchando"`. Compruébalo:

```bash
curl localhost:8090/health
# {"status":"ok","version":"dev"}
```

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
| PostgreSQL | `127.0.0.1:5434`, base `umami`, usuario `umami`, sin contraseña | 5432 suele ser el PostgreSQL del sistema y 5433 es cargo-3d |

PostgreSQL solo escucha en tu computadora (`127.0.0.1`), por eso en desarrollo no pide contraseña (ADR-0015).
Conéctate con cualquier cliente (`psql -h 127.0.0.1 -p 5434 -U umami umami`, DBeaver, pgAdmin).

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
| Cambié `POSTGRES_*` en `.env` y no se aplica | Esas variables solo aplican al **crear** el volumen | Borra el volumen de desarrollo (**pierdes los datos locales**): `docker compose down -v` y vuelve a levantar |
