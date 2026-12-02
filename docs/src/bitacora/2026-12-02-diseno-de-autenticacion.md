# 2 dic 2026 · Diseño de la autenticación

**Sesión:** 1.2.1 · **Área:** docs, contratos

## Qué se hizo

- **ADR-0026 «Autenticación, sesiones y autorizaciones»,** aceptado por Benjamín. Cubre contraseña, dispositivos con PIN,
  clientes, cómo viaja el token en cada app, CSRF, límites de intentos, registro de accesos, la autorización del
  administrador y el boleto del WebSocket. Cada punto compara al menos dos alternativas. Las fuentes (OWASP Password
  Storage, Session Management, Authentication y CSRF; NIST SP 800-63B-4) están citadas con fecha.
- **Se comprobó antes de escribirlo:**
  - `http.CrossOriginProtection` existe desde Go 1.25 (`api/go1.25.txt`) y, con un programa en Go 1.27.4, rechaza
    `cross-site` y `same-site`, y deja pasar `same-origin`, las peticiones sin encabezados y un origen confiable;
  - en una base desechable, `umami_app` no lee una tabla con RLS forzado y política solo para `umami_owner`, ni con un
    `GRANT` por error (0 filas), pero sí por una función `SECURITY DEFINER`. La base se borró.
- **Contrato 0.2.0** (`openapi.yaml` y `asyncapi.yaml`):
  - 22 rutas nuevas (`/v1/auth`, invitaciones, dispositivos, `/v1/device`, autorizaciones y boletos);
  - cuatro esquemas de seguridad (`cookieAuth`, `bearerAuth`, `deviceCookie`, `deviceHeader`);
  - 14 códigos de error nuevos;
  - canal `branch.{branch_id}.approvals`, el evento `approval.*` y el mensaje `session_ended`.

  `check-consistency.mjs` y `estados.md` ganan la máquina «Autorización» (`AU1` a `AU7`).
- **Documentación:** `conceptos/autenticacion.md` (con cuatro diagramas de secuencia), tablas planeadas en
  `modelo-de-datos.md`, glosario, nota en el ADR-0011 sobre el esquema `auth`, CU-023 (PIN temporal) y prompts de la
  1.2.2, 1.2.3, 1.5.1, 1.6.1 y 2.2.3.
- **`desarrollo/entorno/stack.md` (pedido de Benjamín):** versiones exactas de todo lo instalado y dónde está fijada cada
  una, qué tipo de app es cada pieza y una matriz de trazabilidad de qué tecnología usa cada app. Enlazado en
  `SUMMARY.md`, `desarrollo/README.md` y `CLAUDE.md`.
- **`/revisar`:** 4 hallazgos importantes y 7 menores; Benjamín pidió corregirlos todos y se corrigieron (ver
  «Decisiones»).

## Decisiones

- **Sesiones con token opaco guardado como huella SHA-256**, en vez de tokens firmados: se revocan al instante y los
  roles se leen frescos en cada petición.
- **argon2id** (19 MiB, 2 pasadas, paralelismo 1), contraseña de 15 a 128 caracteres. `golang.org/x/crypto` v0.59.0 es la
  única dependencia nueva; se instala en la 1.2.2.
- **Lo que se busca antes de conocer la empresa** usa funciones `SECURITY DEFINER` del esquema `auth`; las tablas de
  autenticación llevan RLS forzado y `umami_app` no tiene permisos sobre ellas.
- **PIN:** se elige primero el nombre, así que no tiene que ser único. Lo pone temporal el administrador y la persona lo
  cambia al entrar. Bloqueos: 5 fallidos 5 minutos, 10 lo deshabilitan, 20 en 15 minutos pausan el dispositivo.
- **En un dispositivo emparejado todos entran con PIN,** también el cajero y el administrador; la contraseña es para
  equipos no emparejados (aceptado por Benjamín, se aparta del «correo y contraseña» del prompt para cajeros).
- **Cookie `__Host-` con `SameSite=Strict`** en web y escritorio, `Bearer` en Expo; cookie y `Bearer` juntos se rechazan
  (`MULTIPLE_CREDENTIALS`).
- **CSRF en toda petición que cambia algo,** también las públicas (`login`, emparejar, aceptar invitación).
- **Cambiar la contraseña responde `200` con la sesión** para que Expo reciba su token nuevo.
- **El contrato dice un límite que no se puede cerrar todavía:** mientras el administrador comparta el enlace de
  invitación a mano, puede averiguar si el correo existe en otra empresa. Se cierra con el envío de correo (P-063).
- **`approval.expired` solo para solicitudes pendientes,** con un reloj sencillo dentro del servidor en la 2.2.3 (River
  llega hasta la 2.6.2). El vencimiento del token no publica nada.
- **La aprobación desde otro dispositivo** queda en el contrato pero se programa en la 2.2.3 (P-066).
- **Las rutas que emiten un secreto no llevan `Idempotency-Key`** (excepción anotada en `contracts/README.md`).
- **`ApprovalRequest` es una unión** de `LocalApprovalRequest` y `RemoteApprovalRequest`: `if`/`then` daba avisos falsos
  en Redocly y la unión además se vuelve discriminada en TypeScript.
- **Las duraciones y los bloqueos son de fábrica** y se confirman con la operación real (se sumaron a P-035).

## Verificación

- `pnpm --filter @umami/contracts lint` (sin avisos) y `test` (58 eventos, 8 estados, 9 ejemplos válidos y 9 inválidos
  rechazados), `pnpm format:check` y `mdbook build docs` sin errores.
- `gofmt -l backend` vacío; `go vet ./backend/...` y `go test ./backend/...` pasan (sin `UMAMI_TEST_DATABASE_URL`, las
  de base de datos se saltan; esta sesión no tocó código de Go).
- Los esquemas con condiciones se comprobaron con Ajv: se rechazan «local sin PIN», «remote con PIN», un campo de más y
  «nombre sin contraseña».
- Sin bases `umami_test_…` huérfanas en `umami-db-1`. `go.work.sum` se restauró después de que `go list` lo cambiara.

## Nota de Benjamín

(Sin nota.)

## Pendientes

- **Cerrados:** P-056 y P-047.
- **Nuevos:** P-062 (código del cliente por WhatsApp o SMS), P-063 (envío de correo; antes de la fase 4), P-064 (segundo
  factor y contraseñas filtradas), P-065 (cómo viaja la sesión en el escritorio) y P-066 (aprobación remota, agendada
  en la 2.2.3).
- **Actualizado:** P-035 (duraciones y bloqueos de sesión).
- **Siguen:** P-052 (instalar sqlc, la 1.2.2 lo necesita), P-040 (`mdbook-mermaid` ya está instalado: se puede cerrar),
  P-054, P-061, P-031, P-030 y P-015 de Benjamín.
