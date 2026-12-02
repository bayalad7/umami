# 2 dic 2026 · Inicio de sesión y sesiones

**Sesión:** 1.2.2 · **Área:** api, dominio, bd, contratos, docs

## Qué se hizo

- **Contrato 0.3.0:** `GET /ready` (hace `ping` a la base y responde `503 SERVICE_UNAVAILABLE` si no contesta) y `400`
  declarado en toda ruta con sesión (`MULTIPLE_CREDENTIALS`). `/health` sigue sin tocar la base.
- **P-050 y P-046 en `internal/httpapi`:** `cmd/api` abre el pool y no arranca sin base; errores
  `application/problem+json` con `ErrorCode`, `X-Request-Id`, recuperación de `panic`, `404` y `405` en
  `problem+json`, y CSRF con `http.CrossOriginProtection` en toda escritura. La comprobación de que Go cumple el contrato
  es con respuestas reales guardadas en `contracts/fixtures/responses/` y validadas con Ajv
  (`contracts/scripts/check-responses.mjs`).
- **Migración `00007_auth`:** `user_credentials`, `sessions`, `login_attempts` y `auth_events`, con RLS forzado y una
  sola política para `umami_owner`, y el esquema `auth` con 16 funciones `SECURITY DEFINER` (`search_path` fijo con
  `pg_temp` al final). `umami_app` solo puede ejecutar las funciones.
- **`internal/auth`:** argon2id (OWASP 19 MiB, 2 pasadas) con semáforo, NFC, lista de contraseñas comunes, tokens
  (`ums_`, huella SHA-256), bloqueo progresivo por correo, límite por IP en memoria y el servicio (`Login`,
  `Authenticate`, `Logout`, `LogoutAll`, `SelectCompany`, `ChangePassword`, `ResetPassword`). `authtest` trae un
  repositorio en memoria y un reloj de prueba.
- **Rutas:** las seis de `/v1/auth` con cookie `__Host-` o `Bearer` (`delivery`), solo JSON, y `requireSession`,
  `requireCompany` y `limitByIP`.
- **`store/auth.go`:** las llamadas a las funciones de `auth`, a mano con pgx (sqlc no tipa `RETURNS TABLE`), y
  `SessionBranches` con una consulta de sqlc dentro de `InCompany`.
- **`cmd/admin reset-password`:** la contraseña por la entrada estándar; cierra las sesiones y lo registra.
- **Revisión de seguridad (`/revisar`):** 2 hallazgos importantes y 8 menores; se corrigieron los 2 importantes y los
  menores 3 a 6, y los demás se anotaron (P-067, P-068 y el ADR-0026).
- **Datos ficticios (pedido de Benjamín):** `backend/cmd/sampledata` y `scripts/servicios/datos-ficticios.sh`/`.ps1`
  cargan en la base `umami` dos empresas inventadas con su personal, levantan la API en el mismo proceso por HTTPS y
  recorren 20 pasos (entrar, contraseña mala, cambiar la contraseña, elegir empresa, cerrar sesión, CSRF, bloqueo…).
  Guía nueva `desarrollo/entorno/datos-ficticios.md`, regla «Datos ficticios» en `CLAUDE.md` y punto nuevo en
  `/cerrar-sesion`.
- **Documentación:** capítulo 05 de la guía de Go, ADR-0026 («Cómo quedó en la sesión 1.2.2»), ADR-0024 (cómo comprueba
  Go el contrato), ADR-0011, ADR-0017, `stack.md`, modelo de datos, `servicios.md`, `base-de-datos.md` y los prompts de
  la 1.2.3, 1.3.2 y 1.6.1.

## Decisiones

- **`GET /ready` aparte de `/health`:** Docker usa `/health` para decidir si reinicia el contenedor, y reiniciar la API
  no arregla una base caída.
- **`Idempotency-Key` se aplaza a la 1.3.2:** ninguna ruta de esta sesión la usa (ADR-0026), así que no se construyó una
  tabla y un middleware sin quién los use.
- **El middleware de sesión no abre la transacción de la empresa** (el prompt lo pedía): cada ruta abre la suya con
  `InCompany`, para no retener una conexión de la base mientras se escribe la respuesta.
- **Las funciones de `auth` se llaman a mano con pgx**, porque sqlc 1.31.1 las tipa como `interface{}`.
- **`umami_owner` recibe `CREATE` sobre la base y lectura de `users`, `memberships` y `companies`** (el RLS forzado
  también le aplica a él). `umami_app` no gana nada.
- **Quien tiene contraseña pero ninguna asignación activa sí entra,** con una sesión sin empresa; así entrará el
  superadministrador de la fase 4.
- **El límite por IP va solo en `login` y `password`:** en un restaurante todos los equipos comparten la IP pública y
  leer la sesión no debe gastar la cuota de entrar.
- **El intento se cuenta y el bloqueo se escribe antes de revisar la contraseña:** 20 intentos simultáneos revisan como
  mucho 5. La primera versión de la corrección estaba mal y la prueba nueva lo encontró.
- **Datos ficticios por un comando aparte, no en las pruebas.** Las pruebas siguen usando bases `umami_test_…` que se
  borran; los datos ficticios se cargan a propósito en `umami`, como un escenario por flujo, siempre por la API.
- **Medida de argon2id en la Mac de desarrollo (Apple M4):** unos 18 ms y 19 MB por hash.

## Verificación

- `gofmt -l backend` vacío; `go vet ./backend/...` y `scripts/servicios/probar-go.sh` (`-race`, contra `umami-db-1`)
  pasan en los 11 paquetes con pruebas; `sqlc diff` limpio; sin bases `umami_test_…` huérfanas.
- `pnpm --filter @umami/contracts lint` sin avisos y `test` (14 respuestas reales cumplen `openapi.yaml`, 11 códigos de
  error de Go están en el contrato), `pnpm format:check` y `mdbook build docs` sin errores.
- `scripts/servicios/datos-ficticios.sh` corrió contra la base de desarrollo: los 20 pasos respondieron lo esperado
  y la migración `00007` quedó aplicada (versión 7, 16 funciones en `auth`).
- `go.work.sum` se restauró dos veces después de que `go list` y `go mod tidy` lo cambiaran.
- **No se probó** la imagen de la API en Docker (`docker compose --profile api up --build`) ni el servidor con `curl`
  fuera de las pruebas y del comando de datos ficticios.

## Nota de Benjamín

(Sin nota.)

## Pendientes

- **Cerrados:** P-050 y P-052.
- **Nuevos:** P-068 (borrar accesos y sesiones de más de 12 meses), P-069 (validar `timezone` de la sucursal), P-071
  (historia en los datos ficticios) y P-072 (`--limpiar`).
- **Agendados:** P-046 (lo que quedó: `Idempotency-Key`, a la 1.3.2), P-067 (IP real detrás de Caddy, `X-Request-Id`,
  IPv6 por `/64`; a la 1.6.1) y P-070 (escenarios de `sampledata`; a la 1.2.3).
- **Actualizados:** P-017 (también `datos-ficticios.ps1`).
- **Siguen de Benjamín:** P-040 (ya se puede cerrar), P-054, P-061, P-031, P-035, P-030 y P-015.
