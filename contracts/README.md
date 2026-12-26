# Contratos de Umami

La fuente de verdad entre el backend en Go y las pantallas en TypeScript (ADR-0005, ADR-0024). **El contrato cambia
antes que el código** (regla 9 de `CLAUDE.md`): si cambia la API o un evento, se cambia aquí primero y después se
cambia el código; la skill `/cambiar-contrato` guía el cambio.

| Archivo | Qué es |
|---|---|
| [`openapi.yaml`](openapi.yaml) | La API REST (OpenAPI 3.1): convenciones comunes, errores y los endpoints |
| [`asyncapi.yaml`](asyncapi.yaml) | Los eventos en tiempo real por WebSocket (AsyncAPI 3.1) |
| [`examples/pricing/`](examples/pricing/README.md) | Casos de precio que Go y TypeScript tienen que pasar, en dos negocios de ejemplo |
| [`examples/brand-color/`](examples/brand-color/README.md) | Casos del color del restaurante en su página de pedidos (llenar el encabezado o solo adornar), que pasan Go y `@umami/ui` |
| [`examples/ordering/`](examples/ordering/README.md) | Casos de días y horas de los pedidos en línea, en dos negocios de ejemplo |
| [`examples/delivery/`](examples/delivery/README.md) | Casos del costo del envío a domicilio (distancia, tarifario y lluvia), en dos negocios de ejemplo |
| `fixtures/responses/` | Respuestas reales del backend que guardan las pruebas de Go y que `check-responses.mjs` revisa contra `openapi.yaml` |
| `fixtures/pages/` | La primera vista de la página de pedidos que escribe Go (`<nombre>.html`) para tres páginas, y la página inventada `storefront-completa.json`; `apps/pedidos` comprueba que React pinta lo mismo (ADR-0029 §4) |
| `redocly.yaml` | Reglas de estilo de `openapi.yaml` |
| `.redocly.lint-ignore.yaml` | Los componentes que Redocly ve sin usar pero que usa `asyncapi.yaml` (o una ruta futura), cada uno con su motivo |
| `scripts/` | Validación de AsyncAPI, de la coherencia con la documentación y de los ejemplos |

Trae las convenciones, `GET /health` y `GET /ready` (sesión 1.2.2), el personal con PIN y la lista de dispositivos (versión `0.4.0`, sesión 1.2.3), el cambio de PIN que devuelve la sesión nueva (versión `0.5.0`; las autorizaciones en modo remoto responden `400` en `/mode` hasta la 2.2.3) y, desde la 1.2.1, la autenticación, los dispositivos, las
autorizaciones del administrador y los boletos del WebSocket (ADR-0026). La versión `0.6.0` (sesión 1.3.1) agrega el
menú: el menú público de una sucursal y la cotización de un carrito, la administración del menú de la empresa
(categorías, productos completos, historial y restaurar), los ajustes de cada sucursal, las estaciones y los agotados.
La `0.6.1` (sesión 1.3.4) solo precisa cómo se comportan las invitaciones (CU-040): el enlace con el token en el
fragmento, el reemplazo de una invitación anterior y las respuestas de aceptar con y sin sesión.
La `0.6.2` (sesión 1.3.5) solo precisa los nombres y la descripción del menú: se guardan sin espacios en las orillas,
no llevan caracteres de control y dos piezas pueden intercambiar sus nombres en un mismo guardado; y si un producto
cambia de tipo de estación, la estación que una sucursal le eligió de otro tipo vuelve a la de siempre.
La `0.7.0` (sesión 1.4.1) agrega la página de pedidos (ADR-0029): la página de una sucursal por su dirección pública
(`GET /v1/storefronts/{slug}`, con el restaurante, la sucursal y el menú del día), la marca de la empresa y la dirección
de cada sucursal (`/v1/storefront` y `PUT /v1/branches/{branch_id}/storefront`, permiso `ManageStorefront`) y el
«precio desde» de cada producto del menú público (`from_price_cents`).
La `0.8.0` (sesión 1.4.3) agrega los pedidos en línea (ADR-0030): los días y horas que puede elegir el cliente
(`GET …/order-slots`), la orden que envía (`POST /v1/branches/{branch_id}/orders`) y la configuración de la sucursal con su
pausa y sus días cerrados (`…/online-ordering`, permiso `ManageOnlineOrdering`).
La `0.9.0` (sesión 1.4.4) agrega a los horarios la hora de corte (`cutoff_time`) y, de cada día que tiene horario y no se
puede elegir, el motivo (`unavailable_days`).
La `0.10.0` (sesión 1.4.5) agrega el costo del envío (ADR-0032): la cotización por ubicación (`POST …/delivery-quotes`), el
tarifario de la sucursal (`…/delivery-settings`, permiso `ManageDelivery`), la tarifa de lluvia (`…/rain-rate`, permiso
`SetRainRate`) y la ubicación de la sucursal en su página. **Rompe** `createOnlineOrder` a domicilio: `delivery` pide
`location` y `expected_fee_cents`, que pueden ser `null`.
La `0.11.0` (sesión 1.4.6) agrega el seguimiento del pedido (ADR-0033): el cliente lo ve con su enlace
(`GET /v1/tracking/{tracking_token}`), y la sucursal configura su cuenta para transferir y su WhatsApp. **Rompe**
`createOnlineOrder`, que pide `tracking_token`, y `saveOnlineOrdering`, que pide `transfer_account` y `whatsapp_phone` (los dos
pueden ser `null`).
La `0.12.0` (sesión 1.5.1) agrega la ruta que abre el WebSocket (`GET /v1/realtime`). Con ella, `asyncapi.yaml` pasa a la
`0.3.0` (ADR-0034): define el latido, los códigos de cierre y cuántos eventos se reenvían, y el evento del cliente
(`tracking.updated`) lleva solo el estado y la revisión de su pedido.
Los demás endpoints se agregan en sus sesiones (atender pedidos en la 1.5…). La versión del contrato es `0.x`; mientras sea `0.x`, un cambio que
rompe compatibilidad sube la versión menor, y uno que solo agrega, también.

## Cómo se valida

```bash
pnpm install                                # una vez
pnpm --filter @umami/contracts lint         # openapi.yaml (Redocly) y asyncapi.yaml (analizador oficial)
pnpm --filter @umami/contracts test         # casos de precio, coherencia con la documentación y ejemplos de eventos
```

`test` comprueba los casos de precio, los de horarios (`examples/ordering/verify.mjs`) y los del envío
(`examples/delivery/verify.mjs`), y que **los contratos y la
documentación dicen lo mismo**: cada evento de `docs/src/conceptos/estados.md` está en `asyncapi.yaml` (y no sobra
ninguno), los estados y catálogos de `openapi.yaml` son los de `docs/src/conceptos/modelo-de-datos.md`, y todo código de
error de los casos de precio existe en `ErrorCode`.
Los dos corren en el job «Contratos» del CI, que también corre cuando cambian esos dos documentos.

## Convenciones de la API REST

**Rutas.**

- Todo empieza con `/v1`, salvo `/health` y `/ready`.
- **Las páginas HTML no están en el contrato, a propósito.** Con `UMAMI_PEDIDOS_DIR`, la API sirve también la web de
  pedidos compilada: `GET /` (portada), `GET /{slug}` (la página de una sucursal, con sus etiquetas `og:` y la respuesta
  de `GET /v1/storefronts/{slug}` dentro) y `GET /assets/…` (sus archivos). No son operaciones que llame una app, sino
  lo que abre el navegador o lo que descarga WhatsApp para la vista previa (ADR-0029 §4). Sus datos son los de
  `GET /v1/storefronts/{slug}`, que sí está en el contrato; las pruebas de Go comprueban que son los mismos. Por eso
  ninguna dirección pública puede ser una palabra reservada como `v1`, `health` o `assets`. Desde el ajuste de la 1.4.1
  (P-095), `GET /{slug}` trae además la primera vista escrita en HTML (`fixtures/pages/`).
- Colecciones en plural y en inglés (ADR-0016): `/v1/branches/{branch_id}/orders`.
- La **empresa** sale del token; la **sucursal** va en la ruta (`/v1/branches/{branch_id}/…`) para todo lo que es de una
  sucursal. El **menú** es de la empresa y va en `/v1/menu/…`; los ajustes de una sucursal, en
  `/v1/branches/{branch_id}/menu/…`.
- **Los cambios de estado son acciones**, no ediciones: `POST /v1/branches/{branch_id}/orders/{order_id}/confirm`, nunca
  `PATCH … { "status": "open" }`. Cada acción es una transición de `estados.md` y falla con `409
  INVALID_STATE_TRANSITION` si el estado de origen ya cambió (dos personas confirmando a la vez, CU-004).
- JSON en `snake_case`; los nombres de campos salen del [Glosario](../docs/src/conceptos/glosario.md).

**Autenticación y permisos (ADR-0026).**

- **Sesión:** un token opaco (`ums_…`). En web y escritorio viaja en la cookie `__Host-umami_session` (`HttpOnly`,
  `Secure`, `SameSite=Strict`), que pone el servidor; en Expo, en `Authorization: Bearer`. Cada ruta acepta una de
  las dos (`cookieAuth` o `bearerAuth`), nunca las dos juntas: por eso **toda ruta con sesión declara `400`**
  (`MULTIPLE_CREDENTIALS`); las públicas lo dicen con `security: []`. Las apps eligen con `delivery` (`cookie` o `bearer`) al iniciar sesión.
- **Dispositivo emparejado:** su propio token (`umd_…`) en la cookie `__Host-umami_device` o en `X-Device-Token`. Solo
  sirve para ver el personal del dispositivo y entrar con PIN (`/v1/device/…`).
- **La empresa** sale de la sesión. Quien tiene asignaciones en varias empresas elige una con
  `PUT /v1/auth/session/company`; mientras no elija, las rutas de negocio responden `403 COMPANY_NOT_SELECTED`.
- **Permisos:** salen del rol de la persona en la sucursal, leído en cada petición; una acción que no le toca responde
  `403 FORBIDDEN`.
- **Acción delicada (CU-024):** responde `403 AUTHORIZATION_REQUIRED` con `required_role: ADM`. El administrador
  escribe su PIN (`POST /v1/branches/{branch_id}/approvals`), se obtiene una autorización de un solo uso (`uma_…`, 2
  minutos) y la misma petición se repite con el encabezado `X-Approval-Token`. Si no sirve para esa acción, ya se usó o
  venció: `403 APPROVAL_INVALID`.
- **Credenciales incorrectas:** el error no revela si la cuenta existe (`401 INVALID_CREDENTIALS`, igual para un correo
  desconocido que para una contraseña equivocada). Demasiados intentos: `429 RATE_LIMITED` o `PIN_LOCKED`, con
  `Retry-After`.
- **CSRF:** toda petición que cambia algo, con cookie o sin ella (también `login` y el emparejamiento), tiene que venir
  del mismo origen (`Sec-Fetch-Site` u `Origin`) y traer `Content-Type: application/json`. Las apps nativas no mandan
  esos encabezados y pasan.

**Idempotencia (ADR-0013).** Toda escritura (`POST`, `PUT`, `PATCH`, `DELETE`) lleva `Idempotency-Key` (un UUIDv7 que el
cliente genera por cada intento). Repetirla con el mismo cuerpo devuelve **la misma respuesta**, con
`Idempotency-Replayed: true`. La misma llave con otro cuerpo es `422 IDEMPOTENCY_KEY_REUSED`; si la primera petición
sigue en curso, `409 IDEMPOTENCY_IN_PROGRESS` con `Retry-After`. Las llaves caducan a las 24 horas. Una respuesta `403` o `5xx`
no gasta la llave, porque no se hizo nada: la petición que pidió autorización se repite con la **misma** llave y su
`X-Approval-Token`.

**La orden en línea** (`POST /v1/branches/{branch_id}/orders`) también lleva `Idempotency-Key`, pero quien pide no tiene
sesión: la llave se guarda en la orden, es única en la sucursal y no caduca (CU-034). Repetirla devuelve la misma orden con
su estado actual; una petición rechazada no la gasta. Dos peticiones iguales a la vez dan la misma orden, sin `409`.

**Excepción:** las rutas de autenticación del ADR-0026 (`/v1/auth/…`, invitaciones, dispositivos, `/v1/device/…`,
personal con PIN, autorizaciones y boletos) **no** llevan `Idempotency-Key`. O emiten un secreto (la respuesta guardada
para repetirla tendría el token en claro), o su cuerpo lleva un PIN (no se guarda para repetirlo), o repetirlas no
cambia nada (cerrar sesión, dar de baja, aprobar algo ya aprobado responde `409`). Repetir una que emite un secreto
emite otro; repetir el alta de personal crea otra persona (la pantalla desactiva el botón; P-046).

Tampoco la llevan los `POST` que **no escriben**: la cotización de un carrito (`POST /v1/branches/{branch_id}/quotes`) y
la revisión de un producto sin guardarlo (`POST /v1/menu/products/validate`). Son `POST` solo porque lo que revisan va en
el cuerpo; repetirlos da lo mismo.

**Permisos.** Cada ruta declara qué pide: nada (pública), una sesión, un dispositivo emparejado o un **permiso** de la
tabla de `docs/src/conceptos/permisos.md` (`ManageStaff`, `ManageDevices`…). Una ruta con permiso **que no lleva
`{branch_id}`** es de la empresa (el menú, `/v1/menu/…`) y pide el permiso en **todas** las sucursales donde trabaja la
persona (`all_branches` en `fixtures/routes.json`). La tabla vive en Go
(`internal/identity/permissions.go`) y en `fixtures/routes.json`; `scripts/check-routes.mjs` comprueba que toda
operación de `openapi.yaml` tenga su permiso declarado y que no sobre ninguna.

**Errores (RFC 9457).** Toda respuesta de error es `application/problem+json`:

```json
{
  "type": "/problems/invalid-state-transition",
  "title": "La acción no se puede hacer en el estado actual",
  "status": 409,
  "detail": "Este pedido ya lo confirmó otra persona.",
  "instance": "/v1/branches/019350a4-…/orders/019350a4-…/confirm",
  "code": "INVALID_STATE_TRANSITION",
  "request_id": "req_01HZ"
}
```

- **Los clientes deciden por `code`**, no por `title` ni `detail` (que están en español y siguen la guía de voz de
  `ux/sistema-diseno.md`). `code` es un valor de `ErrorCode` en `openapi.yaml`; cada endpoint nuevo agrega los suyos.
- Un dato inválido es `400 VALIDATION_FAILED` con `errors: [{ pointer, code, message }]` (JSON Pointer al campo).
- Las reglas de precio (`NOT_OFFERED`, `MISSING_REQUIRED_OPTION`…) son `422`. En los casos de
  `examples/pricing/` el error va como `{ "error": { "code", "group", "option" } }` (con llaves de texto). En la API
  se nombra con ids: la cotización de un carrito (`createQuote`) pone el `code` del primer problema arriba y **todos**
  los problemas en `errors`, cada uno con el `pointer` del artículo, grupo u opción
  (`/items/0/options/<group_id>`).
- Un recurso que no existe **o** es de otra empresa es siempre `404 NOT_FOUND`: nunca se revela cuál de las dos.
  `UNKNOWN_PRODUCT` y `UNKNOWN_BRANCH` son códigos de los **casos de precio** (donde la sucursal es un dato de la
  entrada); en la API, una sucursal de la ruta que no existe es `404 NOT_FOUND`.
- Toda respuesta lleva `X-Request-Id`, el mismo valor que `request_id`.

**Ediciones a la vez (sesión 1.3.1).** Lo que se edita como un documento completo (hoy, un producto del menú) responde
`ETag`, y guardarlo pide `If-Match` con ese valor. Si alguien lo guardó después, `412 EDIT_CONFLICT` y no se guarda nada;
sin `If-Match`, `428 IF_MATCH_REQUIRED`. Así el último en guardar no borra sin aviso lo que guardó otro. El menú público
también responde `ETag`, y con `If-None-Match` igual responde `304` sin cuerpo.

**El menú (sesión 1.3.1).** El editor guarda un **producto completo** (presentaciones, grupos, opciones y reglas) en un
solo `PUT`, validado con `catalog.Validate`: con un error responde `422 MENU_INVALID` y `problems` (cada uno con su
`MenuProblemCode` y los ids de lo que hay que corregir); los avisos no impiden guardar. **Guardar es publicar:** cada
cambio del menú o de los ajustes de una sucursal aplica de inmediato y crea una versión (`menu_version`) que se puede
consultar y restaurar (CU-022). El cliente genera el UUIDv7 de cada pieza nueva, para que una regla pueda apuntar a una
opción nueva en el mismo documento. Los agotados y las estaciones no crean versión: son operación de la sucursal.

**La página de pedidos (sesión 1.4.1).** Cada sucursal puede tener una dirección pública (`slug`), única en todo
Umami, con la que la web de pedidos encuentra su página sin saber el id (ADR-0029). La marca (nombre, logo y color) es de
la empresa. `GET /v1/storefronts/{slug}` es público y trae todo lo de la página en una respuesta, con `ETag`.

**Los pedidos en línea (sesión 1.4.3).** El servidor dice qué días y horas hay (`getOrderSlots`); las pantallas no los
calculan ni usan el reloj del dispositivo. Al enviar el pedido, el cliente manda el total que vio
(`expected_items_total_cents`): si el del servidor es otro, `409 PRICE_CHANGED` con la cotización nueva en `quote` y no se
crea nada. Una hora que ya no está disponible es `422 OUTSIDE_SERVICE_HOURS`, con las que sí están en `order_slots`.

**El envío (sesión 1.4.5).** Igual que el precio, lo calcula solo el servidor y el cliente manda el que vio
(`delivery.expected_fee_cents`); si cambió, `409 DELIVERY_FEE_CHANGED` con la cotización nueva en `delivery_quote`. Un envío
que no se puede calcular es `null` («por confirmar»), nunca `0`, y no impide enviar el pedido. La ubicación del cliente es
un dato personal: viaja en el cuerpo, nunca en la dirección.

**El seguimiento (sesión 1.4.6).** El enlace (`umr_…`) lo genera la app y lo manda al crear la orden; el servidor solo guarda
su huella. Así un reintento con la misma llave lleva el mismo enlace y no hay que devolverlo ni recuperarlo. Quien lo tenga
ve el pedido, pero no el nombre, el teléfono, el domicilio ni las notas del cliente. La cuenta para transferir solo sale en
esa ruta, y solo mientras al cliente le toca pagar. El token nunca se escribe en un registro.

**Atender un pedido (sesión 1.5.2, ADR-0035).** Cada botón del panel es una ruta `POST …/orders/{order_id}/…`, y todas
responden `OrderProgress`: cómo quedó el pedido y qué puede hacer con él esa persona (`available_actions`, con la autorización
que pide cada cosa). El panel enseña esos botones y no repite las reglas. `OrderProgress` no trae datos personales porque
la respuesta se guarda para repetirla con la misma `Idempotency-Key`; el pedido completo lo da `getOrder`. Hasta que haya
pantalla de cocina (2.3), el pedido se prepara **completo**: no hay acciones por platillo. **La autorización se gasta en la
misma transacción que la acción:** si la acción no se hizo, el mismo `X-Approval-Token` sigue sirviendo.

**Listas y paginación.** Por cursor: `?limit=` (1 a 100, 25 por omisión) y `?cursor=` (opaco, se devuelve tal cual). La
respuesta es `{ "data": [ … ], "page": { "next_cursor": "…" | null, "has_more": true } }`. El orden es estable
(más reciente primero; los UUIDv7 se ordenan por tiempo), así que una página no se «corre» cuando llegan órdenes nuevas.
**Filtros:** parámetros con el nombre del campo (`?status=open&status=ready`, valores repetidos = «cualquiera de»);
rangos de tiempo con `created_from` (incluido) y `created_to` (excluido); `?business_date=2026-11-28` para el día de
operación. Cada endpoint dice qué filtros acepta.

**Datos.**

- **Dinero:** enteros en **centavos**, en campos que terminan en `_cents` (`23000` = $230.00). Nunca decimales ni
  `float` (ADR-0012). La moneda va en el recurso (`currency`).
- **Fechas:** RFC 3339 en UTC (`2026-11-28T19:40:00Z`, campos `*_at`); el día de operación es `business_date`
  (`2026-11-28`) y no coincide siempre con el del calendario. La zona horaria de la sucursal va en `branch.timezone`.
- **Ids:** UUIDv7 en minúsculas (ADR-0013). El folio legible (`MACH-20261128-003`) es aparte del id.
- **Estados:** los de [Estados y transiciones](../docs/src/conceptos/estados.md), como textos en inglés (`open`,
  `preparing`). Una **condición** (retrasada, sin atender) no es un estado y nunca se manda como tal.
- **Precios:** el servidor es el único que los calcula (ADR-0004); la vista previa de las apps usa los casos de
  `examples/pricing/`.

**Agregar un endpoint.** (1) Escribir el caso de uso (`docs/src/casos/`); (2) agregar la ruta a `openapi.yaml` con sus
respuestas de error de `components/responses`, su `Idempotency-Key` si escribe y un ejemplo; (3) `pnpm --filter
@umami/contracts lint`; (4) recién entonces, el código en Go y el cliente.

## Convenciones de los eventos (WebSocket)

**Canales** (por sucursal y rol; `arquitectura.md` §Tiempo real). Una pantalla se suscribe a los que su rol permite:

| Canal | Qué lleva | Quién se suscribe |
|---|---|---|
| `branch.{branch_id}.kitchen.{station_id}` | Comandas y artículos de una estación | `COC`, `BAR`, `ADM` |
| `branch.{branch_id}.cashier` | Órdenes, cuentas, pagos, entregas y turnos | `CAJ`, `ADM` |
| `branch.{branch_id}.floor` | Mesas, platillos listos, retrasos y cuentas | `MES`, `CAJ`, `ADM` |
| `branch.{branch_id}.orders` | El panel de pedidos: nuevos, sin atender, retrasados, sus pagos y sus entregas | Quien tiene el permiso «Atender pedidos», y `ADM` |
| `branch.{branch_id}.approvals` | Solicitudes de autorización de la sucursal (CU-024) | `ADM` |
| `user.{user_id}` | Avisos para una persona (por ejemplo, un pedido sin atender para el administrador, o la respuesta a su solicitud de autorización) | La propia persona |
| `tracking.{tracking_token}` | El seguimiento del pedido de un cliente, sin ids internos | Quien tenga el enlace |

**Sobre común.** Todo evento de operación trae `id`, `type` (`<entidad>.<transición>`, por ejemplo `order.confirmed`),
`seq`, `branch_id` (nulo si es de toda la empresa), `occurred_at`, `actor_id` (nulo si lo hizo el sistema),
`aggregate_type`, `aggregate_id`, `version` y `data`. Ejemplo:

```json
{
  "id": "019350a4-8f00-7c11-a2b3-5d6e7f809a1b",
  "type": "order.confirmed",
  "seq": 42,
  "branch_id": "019350a4-6c1e-7b3a-9d2f-4e8a1c5b7f60",
  "occurred_at": "2026-11-28T19:40:00Z",
  "actor_id": "019350a4-7a00-7000-8000-0000000000a1",
  "aggregate_type": "order",
  "aggregate_id": "019350a4-9000-7000-8000-000000000001",
  "version": 1,
  "data": { "order_id": "019350a4-9000-7000-8000-000000000001", "status": "open", "folio": "MACH-20261128-003" }
}
```

- **`data` lleva ids y lo que cambió**, no el objeto completo; para el detalle, la app consulta la API REST.
- **Un mensaje por entidad.** Cada evento de `estados.md` es un valor de `type` de su entidad (`order`, `item`,
  `ticket`, `check`, `payment`, `delivery`, `shift`, `approval`). Una transición nueva se agrega **primero** a `estados.md` y a su
  `enum`, y `pnpm test` falla si una de las dos cosas falta.
- **Reconexión sin pérdidas.** `seq` es creciente por empresa, en el orden en que se guardaron los cambios (ADR-0034). Una
  pantalla no recibe números seguidos, porque los demás son de otros canales; la garantía es que el servidor publica un
  evento solo cuando ya publicó todos los de `seq` menor. La app que vuelve manda `subscribe { channels, since_seq }` y recibe
  los posteriores de los canales aceptados, con `replayed: true`, antes que los nuevos. Si hubo más de 1 000, el servidor
  manda `resync_required` y la app pide el estado por REST. Va en un solo mensaje: con dos, un evento nuevo podría colarse
  entre ellos y la app daría por recibidos los anteriores.
- **Latido.** El servidor manda `heartbeat` cada 25 segundos; si pasan dos sin que llegue nada, la app se reconecta. Los
  códigos de cierre (`1000`, `1001`, `1008` y `1013`) dicen si hay que volver a intentarlo: están en `asyncapi.yaml`.
- **Hasta 10 conexiones** por sesión, y 10 por pedido de un cliente. Al abrir otra se cierra la más antigua, con `1008`.
- **El cliente del seguimiento no ve el `seq`**, porque diría cuánto se mueve el restaurante. Su evento solo avisa que hay una
  `revision` nueva, y la página vuelve a pedir el pedido.
- **Conexión.** En producción siempre `wss`. Se abre con un boleto de un solo uso que dura 30 segundos (`?ticket=umt_…`)
  que la app pide con su sesión en `POST /v1/realtime/tickets`: los navegadores no pueden poner `Authorization` en un
  WebSocket, y el token no debe quedar en un registro de URLs. El cliente del seguimiento no tiene sesión: su boleto se
  pide con el token del enlace (`POST /v1/tracking/{tracking_token}/realtime-tickets`) y solo sirve para su canal.
- **Fin de la sesión.** Si la sesión se cierra o vence (cambiar de usuario, cerrar en todos lados, dar de baja el
  dispositivo), el servidor manda `session_ended` con el motivo y cierra la conexión; la app vuelve a la pantalla de
  entrada.

## Lo que el backend de hoy todavía no cumple

El contrato va por delante del código. Desde la 1.2.2 el backend cumple `GET /health`, `GET /ready` y las seis rutas de
`/v1/auth`, con errores en `application/problem+json`, `X-Request-Id` en toda respuesta y CSRF (P-046). Las respuestas
reales se comprueban contra este contrato: las pruebas de Go las guardan en `fixtures/responses/` y
`scripts/check-responses.mjs` las valida con Ajv (ADR-0024).

Desde la 1.3.2 también las 29 rutas del menú (el menú público, la cotización, los perfiles de impuestos, el editor del
menú de la empresa con su historial y restaurar, los ajustes de cada sucursal, las estaciones y los agotados) y el
middleware de `Idempotency-Key` para las escrituras que lo declaran. Desde la 1.3.4, las 3 rutas de las invitaciones
(53 de 58). Desde la 1.4.1, las 4 rutas de la página de pedidos (57 de 62). Desde la 1.4.3, las 8 rutas de los pedidos en línea (65 de 70); desde la 1.4.5, las del tarifario de envío (71 de 76); desde la 1.4.6, el
seguimiento (72 de 77); desde la 1.5.1, los boletos del WebSocket, y desde la 1.5.2, las 19 rutas de quien atiende los
pedidos (94 de 97). Todavía no: las 3 de las autorizaciones remotas (2.2.3). `fixtures/routes.json` dice en `since` en qué sesión llega cada una.
