# Datos ficticios: cargarlos, generarlos y verlos

Las pruebas automáticas usan bases desechables (`umami_test_…`) que se borran al terminar. Para **ver** qué guarda
Umami en cada tabla, se cargan datos ficticios a propósito en tu base de desarrollo `umami`, recorriendo los flujos
reales de la API. Es una decisión de Benjamín (2026-12-02) y una regla del proyecto: cada sesión que agrega un flujo
agrega su escena (`CLAUDE.md`, «Datos ficticios»).

## Cargarlos

Necesitas Docker abierto y tu `.env` al día (`DATABASE_URL` con `umami_app` y `MIGRATIONS_DATABASE_URL`).

| Sistema | Comando |
|---|---|
| macOS / Linux | `scripts/servicios/datos-ficticios.sh` |
| Windows | `powershell -ExecutionPolicy Bypass -File scripts\servicios\datos-ficticios.ps1` (sin probar todavía: P-017) |

El script:

1. lee `.env`, levanta PostgreSQL (`umami-db-1`) y prepara la base: crea los roles que falten y aplica las migraciones
   pendientes, como `levantar.sh`;
2. corre `go run ./backend/cmd/sampledata`, que crea el mundo ficticio de esta corrida, levanta la API **dentro del
   mismo proceso** por HTTPS en un puerto local y recorre las escenas por HTTP;
3. imprime lo que respondió la API en cada paso y lo que quedó en cada tabla, con las consultas para pgAdmin.

Para correr solo algunas escenas (más rápido mientras trabajas en una): `go run ./backend/cmd/sampledata --only
devices` (o `--only catalogo,pedidos`; ver «Escenas»). Una escena que no existe se rechaza antes de tocar la base. Ojo: una
escena puede necesitar lo que dejó otra, así que cada una arma lo suyo sobre el mundo de la corrida.

Ejemplo de salida (corrida `1202-121740`):

```text
Flujos por HTTPS contra https://127.0.0.1:51688:
  Ana entra (una empresa: sale con ella)                POST /v1/auth/login          → 200
  Carla cambia su contraseña (cierra sus otras sesiones) PUT /v1/auth/password       → 200
  Una página de otro sitio intenta iniciar sesión (CSRF) POST /v1/auth/login          → 403
  Intento 6 de adivinar la contraseña de «intruso»      POST /v1/auth/login          → 429
  …
Lo que quedó guardado en la base (rol umami_owner):
  user_credentials: 3 personas con contraseña (hash argon2id, nunca la contraseña)
  sessions:         1 abiertas y 5 cerradas (solo la huella SHA-256 de cada token)
  auth_events (registro de accesos): login_succeeded 4, login_failed 7, …
```

Un paso que no responde lo esperado se marca con `⚠`.

**Cada corrida crea un mundo nuevo** (empresas y personas con la fecha y hora en el nombre) y no borra nada. Se puede
correr las veces que quieras; para empezar de cero, ver «Borrar los datos ficticios». Se niega a correr con
`UMAMI_ENV=production`.

### Quién está en el mundo ficticio

| Empresa | Sucursal (folio) | Personal |
|---|---|---|
| Mariscos La Ola (ficticia `<corrida>`) | Centro (`OLA`) | Ana (`ADM`), Carla (`CAJ`), Mario (`MES`, solo PIN); con la escena `devices`: Lupe (`MES`, solo PIN) y Jefa (`ADM`, solo PIN) y la tablet de sala; con la escena `invitaciones`: Nora (`MES`, entra por invitación). La empresa trae el perfil «IVA 16 %» (lo crea el mundo por el store: la API todavía no edita perfiles, P-078); con la escena `catalogo`, el menú de El Machín; con la escena `pedidos`, logo, color y la página `/la-ola-centro-<corrida>`; con la escena `envios`, un tarifario de envío que sale de un punto inventado |
| | Playa (`PLY`) | Ana (`ADM`), Gerardo (`ADM`); con la escena `pedidos`, la página `/la-ola-playa-<corrida>` |
| Tacos El Faro (ficticia `<corrida>`) | Centro (`FAR`) | Gerardo (`ADM`, `CAJ`); con la escena `invitaciones`, Ana (`CAJ`); con la escena `pedidos`, color y la página `/el-faro-<corrida>` (sin menú) |

Correos `<nombre>.<corrida>@la-ola.example`. Contraseña de todos: «mariscos de la costa 2026»; Carla termina con
«camarones al mojo de ajo 2026» porque la escena la cambia. PIN (escena `devices`): Mario 5937 (temporal), Lupe 602815
(lo cambió desde el temporal 4826) y Jefa 7391 (temporal). Nora (escena `invitaciones`): «ceviche de pescado fresco 2026».

## Verlos en pgAdmin

Conéctate a la base **`umami`** (no a `postgres`) con el usuario **`umami`**: es el único con el que se ven todas las
filas sin declarar empresa (ver [Base de datos](base-de-datos.md) §3). Después de cargar datos, clic derecho en la base
→ *Refresh*.

**Dónde está cada cosa de la autenticación:**

| Qué | Dónde en pgAdmin | Por qué ahí |
|---|---|---|
| Las 4 tablas: `user_credentials`, `sessions`, `login_attempts`, `auth_events` | `umami` → Schemas → **`public`** → Tables | Todas las tablas viven en `public`: así las pruebas de esquema les exigen RLS forzado y comentarios igual que a las demás |
| Las 16 funciones (`find_login`, `session_by_token`, `create_session`…) | `umami` → Schemas → **`auth`** → Functions | El esquema `auth` solo tiene funciones: es la puerta controlada para leer credenciales antes de saber la empresa (ADR-0026, ADR-0011). **No tiene tablas a propósito** |

Si el esquema `auth` se ve vacío, casi siempre es una de dos: estás en la base `postgres` en vez de `umami`, o pgAdmin no
se ha refrescado desde que se aplicó la migración `00007`. Para comprobarlo:

```sql
-- En la base umami: cuántas funciones hay en auth (16) y en qué versión de migración vas (7 o más).
SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE n.nspname = 'auth';
SELECT max(version_id) FROM goose_db_version;
```

**Consultas útiles** (cambia `<corrida>` por la etiqueta que imprimió el script):

```sql
-- El registro de accesos de una corrida, en orden.
SELECT kind, created_at, host(ip), user_id FROM auth_events
WHERE user_agent = 'datos-ficticios/<corrida>' ORDER BY created_at;

-- Las sesiones: quién, cuándo vencen y por qué se cerraron.
SELECT s.kind, u.name, s.created_at, s.expires_at, s.revoked_at, s.revoked_reason
FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.user_agent = 'datos-ficticios/<corrida>' ORDER BY s.created_at;

-- Las contraseñas: solo el hash argon2id (la contraseña nunca se guarda).
SELECT u.name, left(c.password_hash, 40) || '…' AS hash
FROM user_credentials c JOIN users u ON u.id = c.user_id WHERE u.email LIKE '%.example';

-- Las empresas ficticias de todas las corridas.
SELECT id, name, created_at FROM companies WHERE name LIKE '%(ficticia %' ORDER BY created_at;
```

## Generarlos: agregar una escena (cada sesión que agrega un flujo)

El código vive en `backend/cmd/sampledata`: `main.go` arma el mundo, levanta la API y corre las escenas de la lista
`scenes`; cada escena vive en su archivo (`scene_devices.go`…) con su función de pasos y la de su resumen. Agregar una
escena es:

1. **Su archivo y su fila en `scenes`** (`main.go`), con un nombre corto para `--only`.
2. **Por la API, nunca con inserts directos.** La escena manda peticiones HTTP a la API del mismo proceso, con un
   «navegador» por persona (`http.Client` con su `cookiejar`). Así los datos son los que generaría la operación real y
   la escena prueba el flujo de punta a punta. Solo el arranque del mundo (empresas, sucursales, personal) usa el store
   mientras no existan sus endpoints; cuando existan, también eso pasa a la API.
3. **Sobre el mismo mundo.** La escena usa las empresas y el personal que ya existen en la corrida y deja sus datos
   para la siguiente (por ejemplo, la escena de pedidos usa el menú que cargó la escena de catálogo).
4. **Con lo esperado de cada paso.** Cada petición declara el código que espera; si responde otro, se marca `⚠`.
5. **Con su resumen.** La escena agrega al final las líneas de «lo que quedó guardado» de sus tablas y la consulta para
   pgAdmin.
6. **Con su prueba.** `cmd/sampledata/main_test.go` corre todo contra una base desechable y falla con un `⚠`; se agrega
   lo que la escena debe dejar en el resumen. Así, si un cambio rompe un flujo, también lo ves aquí.
7. **Documentada.** Se agrega su fila a «Escenas» (abajo) y, si cambia el mundo, a «Quién está en el mundo ficticio».

### Escenas

| Desde | Escena | Qué deja en la base |
|---|---|---|
| 1.2.2 (`auth`) | Autenticación: entrar, contraseña mala, cambiar la contraseña, elegir empresa, cerrar sesión, cerrar en todos lados, correo desconocido, CSRF, bloqueo por intentos | `user_credentials`, `sessions`, `login_attempts`, `auth_events` |
| 1.2.3 (`devices`) | Dispositivos, PIN y autorizaciones: registrar y emparejar una tablet (y un código inventado), dar de alta personal con PIN temporal, PIN equivocado, entrar con PIN, `PIN_CHANGE_REQUIRED`, cambiar el PIN, autorización del administrador (PIN malo y bueno), cambio de usuario en la tablet, dar de baja la tablet | `devices`, `device_pairing_codes`, `staff_pins`, `sessions` de PIN, `approvals`, `auth_events` |
| 1.3.2 y 1.3.5 (`catalogo`) | El menú: Ana carga el menú público de El Machín en La Ola por la API (9 secciones y 16 productos completos), sube el ceviche de litro, otra pestaña guarda con el ETag viejo (`412`), cruza por error los nombres del litro y el kilo en un solo guardado (`200`: dos piezas pueden intercambiar nombres, P-080), ve el historial y restaura la versión de antes de los dos cambios; pone en Playa un precio propio, crea una estación en Centro y agota el pulpo de los 5 productos que lo usan; un cliente sin sesión ve el menú público de Centro y cotiza (con pulpo, `422 PRODUCT_UNAVAILABLE`) | `categories`, `products` y sus piezas, `price_rules`, `menu_snapshots` (una versión por cambio), `branch_price_overrides`, `stations`, `availability_blocks`, `idempotency_keys` |
| 1.3.4 (`invitaciones`) | Invitaciones por correo: Ana invita a Nora a Centro y la vuelve a invitar con otro rol (el primer enlace ya no sirve, `404`); Nora ve quién la invita, toca «Ya tengo cuenta» sin sesión (`401`), crea su contraseña y entra; el enlace usado ya no sirve. Gerardo invita a Ana a El Faro: «Crear mi contraseña» con su correo responde como un inicio de sesión fallido (`401`), Nora no puede aceptarla con su sesión (`403`) y Ana la acepta con la suya y queda con dos empresas | `invitations` (aceptadas y reemplazadas, solo la huella del token), `users`, `user_credentials`, `memberships` y `membership_roles` de Nora y de Ana en El Faro, `sessions`, `auth_events` (`invitation_created`, `invitation_accepted`) |
| 1.4.1 (`pedidos`) | La página de pedidos: Ana elige La Ola, ve que no tiene página, pone el logo y el color y le da una dirección a Centro y otra a Playa; «admin» (palabra reservada) y la dirección de Centro para Playa se rechazan (`400 SLUG_RESERVED` y `SLUG_IN_USE`); Carla (`CAJ`) no puede cambiar el color (`403`); Gerardo elige El Faro y le pone color y dirección. Un cliente sin sesión abre la página de Centro (con la escena `catalogo`, los 16 productos con su «desde $X»), la vuelve a pedir con su ETag (`304`), la escribe en mayúsculas (la misma) y prueba una dirección que no existe (`404`). WhatsApp descarga el enlace de Centro (la página HTML `/la-ola-centro-<corrida>`, no la API) y el reporte imprime su `og:title`; un enlace viejo da la página «no encontrada» (`404`). Sin `UMAMI_PEDIDOS_DIR` en `.env` se usa un `index.html` mínimo en memoria (trae las etiquetas y el menú escrito en HTML, sin el JavaScript); con `apps/pedidos/dist`, la página real. Las direcciones llevan la corrida (`la-ola-centro-<corrida>`) porque son únicas en todo Umami | `companies.logo_url` y `companies.brand_color`, `branches.slug`, `idempotency_keys`, `sessions` |
| 1.4.3 (`ordenes`) | Los pedidos en línea (ADR-0030), sobre el menú de `catalogo` (con `--only` van las dos: `--only catalogo,ordenes`): Ana pone el horario de Centro, choca con otra pestaña suya (`412`) y cierra un día; Carla (`CAJ`) no puede pausar (`403`). Un cliente sin sesión ve los horarios, cotiza ceviche con pulpo para otro día (hoy está agotado), lo manda con un total viejo (`409 PRICE_CHANGED`), con el correcto (`201`) y lo repite con la misma llave (la misma orden); otro pide a domicilio con el envío por confirmar; una hora que ya pasó y un pedido durante la pausa se rechazan (`422`) | `branch_settings`, `branch_payment_options`, `service_hours`, `closed_days`, `orders`, `deliveries`, `order_items`, `order_item_options`, `order_item_taxes`, `folio_counters` |
| 1.4.5 (`envios`) | El envío a domicilio (ADR-0032), con el platillo y los horarios de `ordenes` (con `--only` van las tres: `--only catalogo,ordenes,envios`): un cliente sin sesión pregunta por su envío antes de que haya tarifario (por confirmar); Ana lo pone con su tarifa de lluvia y choca con otra pestaña suya (`412`); Carla (`CAJ`) no puede verlo (`403`) pero sí enciende la lluvia, que sube el envío de hoy y no el de otro día. El cliente manda su pedido con un envío viejo (`409 DELIVERY_FEE_CHANGED`) y con el correcto (`201`); otro, a 14 km, pide y su envío queda por confirmar; Carla apaga la lluvia. Los puntos son inventados, con números redondos | `delivery_settings`, `delivery_rate_tables`, `delivery_rate_bands`, `branches.lat` y `lng`, `orders.delivery_fee_cents`, `deliveries` (ubicación, distancia, kilómetros y tarifa) |
| 1.4.6 (`seguimiento`) | La confirmación y el seguimiento (ADR-0033), con lo que dejó `ordenes` (`--only catalogo,ordenes,seguimiento`): Ana captura la cuenta para transferir de Centro con un dígito mal (`400`) y después bien, con su WhatsApp. Un cliente pide con transferencia, no le llega la respuesta y repite con la misma llave y el mismo enlace (la misma orden); el enlace le enseña su pedido y la cuenta, sin sus datos. Otro paga en efectivo y su enlace no trae la cuenta; un enlace inventado no abre nada (`404`). La CLABE es inventada: el banco `000` no existe | `branch_transfer_accounts`, `branch_settings.whatsapp_phone`, `orders.tracking_token_hash` |
| 1.5.1 (`eventos`) | El tiempo real (ADR-0034), con los horarios de `ordenes` (`--only catalogo,ordenes,eventos`): Carla (`CAJ`, «Atender pedidos») pide un boleto y abre el panel de Centro; el canal de autorizaciones no le toca. Un cliente manda un pedido y a ella le llega al instante, sin sus datos. Se le corta la conexión, llega otro pedido, vuelve con otro boleto y recibe el que se perdió. Al cerrar sesión, su conexión se termina | `domain_events` (un `order.received` por cada pedido de la corrida), `event_counters`; `realtime_tickets` queda vacía, porque un boleto usado se borra |
| 1.5.2 (`estados`) | Atender los pedidos (CU-004, CU-009, CU-017, CU-018, CU-030 y CU-031), con los horarios de `ordenes` y el tarifario de `envios` (`--only catalogo,ordenes,envios,estados`): Carla (`CAJ`, «Atender pedidos») no puede confirmar uno sin costo de envío y rechaza otro con su motivo, que el cliente ve en su enlace. Uno para recoger lo confirma (y lo repite sin duplicarlo; Ana llega tarde y recibe 409), se prepara, se entrega y se cobra. Uno a domicilio espera su transferencia, sale con el repartidor y nadie abre: Sofía (`ADM`) autoriza con su PIN anularlo y, después, marcar devuelto el dinero | `payments` (cobros y una devolución), `audit_log` (una fila por acción, con quién autorizó), `approvals` usadas, `orders` cerrada, rechazada y cancelada, y sus eventos en `domain_events` |
| 1.5.3 en adelante (planeada) | El panel de pedidos y los clientes | clientes |
| 2.x (planeada) | Mesas, comandas, cuentas, pagos, turnos y cortes | sala, cocina y caja |
| 3.x (planeada) | Facturas al RFC genérico y a RFC de prueba del SAT | CFDI de prueba |

Para reportes y cortes (1.5.7 en adelante) hará falta **historia**: semanas de operación simuladas con un reloj que
avanza (`--dias 30`, P-071). El código ya recibe el reloj como función, así que es posible.

## Reglas de los datos ficticios

- **Todo inventado y reconocible como tal:** nombres de fantasía, la etiqueta de la corrida en el nombre de la empresa
  y `(ficticia …)`.
- **Correos** en el dominio reservado `.example` (RFC 2606: no existe en internet, ningún correo llega a nadie).
- **Teléfonos, domicilios y RFC** (cuando lleguen sus escenas): un patrón fijo de prueba que se documenta aquí antes de
  usarlo; RFC genérico `XAXX010101000` o los de prueba que publica el SAT. Nunca datos de `docs/datos/`.
- **Contraseñas ficticias conocidas**, impresas en el reporte: estos datos solo existen en desarrollo.
- **Nunca en producción:** el comando se niega con `UMAMI_ENV=production`.

## Borrar los datos ficticios

Hoy no hay un comando: nada en Umami se borra, y la API no puede borrar. Mientras llega `--limpiar` (P-072), la forma
de empezar de cero es reconstruir la base de desarrollo completa, con lo que también se pierde todo lo demás que tengas
en ella (ver [Base de datos](base-de-datos.md) §«Desde cero»).
