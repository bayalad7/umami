# Autenticación: quién entra, cómo y con qué

Este documento explica, con diagramas, cómo entra cada persona a Umami y cómo se autorizan las acciones delicadas. La
decisión y sus alternativas están en el [ADR-0026](../adr/0026-autenticacion-sesiones-y-autorizaciones.md); las rutas
exactas, en `contracts/openapi.yaml` (etiquetas Autenticación, Invitaciones, Dispositivos, Autorizaciones y Tiempo
real).

## Qué está implementado (sprints 1.2 a 1.5)

| Parte | Estado | Dónde |
|---|---|---|
| Correo y contraseña, sesiones, cerrar sesión (aquí y en todos lados), elegir empresa, cambiar la contraseña | Implementado (1.2.2) | `internal/auth/service.go`, `/v1/auth/*`, migración `00007` |
| Permisos por rol en cada ruta | Implementado (1.2.3) | [Permisos por rol](permisos.md) |
| Dispositivos: registrar, emparejar, listar y dar de baja; personal con PIN; entrar con PIN; cambiar y resetear el PIN | Implementado (1.2.3) | `internal/auth/device_service.go`, migraciones `00008` y `00010` |
| Autorización del administrador en modo **local** | Implementado (1.2.3) | `internal/auth/approvals.go`, migración `00009` |
| Autorización en modo **remoto** (`grant`, `deny`, `claim`, avisos en tiempo real) | Diseñado; hoy responde `400` en `/mode` | Sesión 2.2.3 (P-066) |
| Invitaciones por correo: invitar, ver la invitación y aceptarla con la cuenta que ya existe o creando la contraseña | Implementado (1.3.4, CU-040) | `internal/auth/invitations.go`, `/v1/invitations/*`, migración `00012`; pantalla `/invitacion` de `apps/web` |
| Pantallas de entrada en `apps/web`: correo y contraseña, elegir empresa y sucursal, la tablet (emparejar, «¿Quién eres?», PIN y cambio del PIN temporal) y las guardas por rol | Implementado (1.3.4) | `apps/web/src/screens/`, `access.ts`, `router.tsx`; `PinPad` de `@umami/ui` ([ADR-0027](../adr/0027-apps-web-base.md)) |
| El enlace de seguimiento del cliente | Implementado (1.4.6, CU-003) | `internal/httpapi/tracking.go`, `/v1/tracking/*`, migración `00018`; página `/seguimiento/{enlace}` de `apps/pedidos` ([ADR-0033](../adr/0033-confirmacion-y-seguimiento-del-pedido.md)) |
| Boletos del WebSocket, y la conexión que se corta al cerrar la sesión | Implementado (1.5.1) | `internal/auth/tickets.go`, `internal/realtime`, migración `00019` ([ADR-0034](../adr/0034-tiempo-real-eventos-y-reconexion.md)) |
| Código del cliente por WhatsApp o SMS, segundo factor | Diseñado o pendiente | «Lo que todavía no existe», abajo |

## Las cuatro formas de entrar

| Quién | Dónde | Cómo | Sesión que obtiene |
|---|---|---|---|
| Administrador (y cajero con correo) | Un equipo **no** emparejado: su computadora, su celular | Correo y contraseña | `password`: 1 h sin uso, 12 h en total |
| Todo el personal, incluido el administrador | Un dispositivo **emparejado** de la sucursal | Toca su nombre y escribe su PIN | `pin`: atada al dispositivo; 15 min sin uso (sin límite en cocina y barra), 12 h en total |
| El dispositivo mismo | Tablet, pantalla de cocina, caja | Un código de emparejamiento que da el administrador, una sola vez | Token del dispositivo: dura hasta que se dé de baja (o 30 días sin conectarse) |
| Cliente | Su celular | Sin cuenta: el enlace de seguimiento de su pedido. Después, un código por WhatsApp o SMS para su historial | Ninguna para pedir; `customer` cuando llegue el código |

Las duraciones son las de fábrica y se confirman con la operación real (P-035).

## Qué es un token y dónde vive

Todo token es un texto al azar de 256 bits con un prefijo que dice qué es: `ums_` sesión, `umd_` dispositivo, `uma_`
autorización, `umt_` boleto del WebSocket, `umi_` invitación y `umr_` seguimiento. **El servidor nunca guarda el token**,
solo su huella SHA-256: con una copia robada de la base no se puede entrar. Los genera el servidor, menos el de seguimiento, que
lo genera el celular del cliente.

| App | Dónde guarda la sesión | Por qué |
|---|---|---|
| `apps/web` y escritorio | Cookie `__Host-umami_session` (`HttpOnly`, `Secure`, `SameSite=Strict`) | JavaScript no la puede leer: un error de XSS no se lleva la sesión |
| Dispositivo emparejado (web) | Además, la cookie `__Host-umami_device` | Se queda aunque la persona cambie |
| Expo | `expo-secure-store` (llavero del sistema) y `Authorization: Bearer` | Las apps nativas no usan cookies del navegador |
| Cliente (`apps/pedidos`) | El enlace de seguimiento, en `localStorage`, con su último pedido | No es una sesión: solo abre ese pedido, sin datos de la persona, y vence. Así el cliente lo encuentra al volver |

Ningún otro token se guarda en `localStorage`.

## Iniciar sesión con correo

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant W as apps/web
    participant API as API (Go)
    participant DB as PostgreSQL

    A->>W: correo y contraseña
    W->>API: POST /v1/auth/login
    API->>DB: auth.find_login(correo)
    Note over API,DB: Función controlada: devuelve solo el id y el hash.<br/>Si el correo no existe, la API compara contra un<br/>hash de relleno para tardar lo mismo.
    DB-->>API: id y hash (o nada)
    API->>API: argon2id(contraseña) = hash?
    alt correcta
        API->>DB: crear sesión (solo la huella del token)
        API-->>W: 200 Session + Set-Cookie __Host-umami_session
    else incorrecta o no existe
        API->>DB: contar el intento por correo
        API-->>W: 401 INVALID_CREDENTIALS (igual en los dos casos)
    end
```

Si la persona trabaja en varias empresas, la sesión sale sin empresa y con la lista para elegir
(`PUT /v1/auth/session/company`, que emite un token nuevo).

### Por qué una función y no una consulta normal

`users` tiene RLS por asignación: la API solo ve a las personas de la empresa declarada. Al iniciar sesión todavía no
hay empresa, así que una consulta normal no encontraría a nadie. La salida es una **función `SECURITY DEFINER`** del
esquema `auth`: corre con los permisos de `umami_owner`, hace una sola cosa y devuelve lo mínimo. Las tablas de
credenciales y sesiones tienen RLS forzado con una política solo para `umami_owner`, y `umami_app` no tiene permisos
sobre ellas: aunque alguien le diera un `GRANT` por error, no vería nada (se comprobó el 2026-12-02).

## Emparejar un dispositivo y entrar con PIN

```mermaid
sequenceDiagram
    autonumber
    actor ADM as Administrador
    actor P as Mesero
    participant T as Tablet nueva
    participant API as API (Go)

    ADM->>API: POST /v1/branches/{id}/devices («Tablet de sala»)
    API-->>ADM: código K7QX-3M9P (10 min, un solo uso)
    ADM->>T: dicta el código o muestra el QR
    T->>API: POST /v1/devices/pair { pairing_code }
    API-->>T: Set-Cookie __Host-umami_device
    Note over T: Desde aquí la tablet es de la sucursal.

    T->>API: GET /v1/device/staff
    API-->>T: personal con PIN (nombre, roles, bloqueado hasta)
    P->>T: toca su nombre y escribe su PIN
    T->>API: POST /v1/device/sessions { user_id, pin }
    alt PIN correcto
        API-->>T: Session pin + Set-Cookie __Host-umami_session
    else PIN incorrecto
        API-->>T: 401 INVALID_PIN (a los 5 seguidos, 429 PIN_LOCKED)
    end
    P->>T: «Cambiar de usuario»
    T->>API: POST /v1/auth/logout
    Note over T: La sesión de PIN se cierra, pero el dispositivo sigue emparejado.
```

Reglas del PIN:

- Tiene de 4 a 6 dígitos y no puede ser trivial (`0000`, `1234`…).
- **No identifica a nadie solo** (primero se elige el nombre), así que dos personas pueden tener el mismo.
- El administrador pone uno **temporal** al dar de alta; la persona lo cambia la primera vez que entra, para que nadie
  más lo conozca y cada acción quede de verdad con su nombre (CU-023).
- **Bloqueos:** 5 fallidos seguidos de una persona bloquean su PIN 5 minutos (y se duplica: 10, 20, 40 y 80); 10 lo
  deshabilitan hasta que el administrador ponga uno nuevo; 20 fallidos en 15 minutos en un dispositivo, sumando a todos,
  pausan el dispositivo 5 minutos. El intento se cuenta **antes** de revisar el PIN: muchos intentos al mismo tiempo no
  se saltan el bloqueo.
- **Un PIN es de la empresa**, no de la sucursal: sirve en todas las sucursales donde la persona trabaja. Por eso solo
  lo resetea quien administra al personal en **todas** esas sucursales.
- **Cambiar o resetear un PIN cierra las sesiones de PIN** de esa persona en todos los dispositivos: un PIN que se
  filtró deja de servir en todos lados.
- **Una sesión de PIN solo actúa en la sucursal de su dispositivo**, aunque la persona trabaje en otras.
- **El PIN no tiene límite por IP:** todas las tablets de un restaurante salen a internet con la misma IP y cambian de
  usuario todo el día; lo protegen los límites por persona y por dispositivo.

### Cómo se ve en `apps/web` (1.3.4)

La tablet usa la misma app del personal, no otra ([ADR-0027](../adr/0027-apps-web-base.md)):

| Dirección | Qué muestra |
|---|---|
| `/tablet` sin emparejar | El campo «Código de emparejamiento» y el botón «Emparejar tablet» |
| `/tablet` emparejada | «¿Quién eres?»: la lista del personal con PIN. Un PIN bloqueado o deshabilitado aparece con su motivo y no se puede tocar; al elegir a alguien sale el teclado del PIN (`PinPad` de `@umami/ui`) |
| `/tablet/cambiar-pin` | Tres pasos con el mismo teclado: PIN actual, PIN nuevo y confirmarlo. Si la sesión tiene `must_change_pin`, todas las rutas llevan aquí |

- **A dónde va cada quien al abrir la app:** sin sesión, una tablet emparejada va a `/tablet` y cualquier otro equipo a
  `/entrar` (la app pregunta `GET /v1/device`: `200` si está emparejada, `401` si no).
- **Salir en una sesión de PIN** se llama «Cambiar de usuario» y vuelve a «¿Quién eres?»; la tablet sigue emparejada.
- **Si la API no pudo cerrar la sesión** (se cortó la red), la app no finge que salió: se queda donde está y lo dice. La
  cookie es `HttpOnly` y solo la API la puede quitar; si la pantalla dijera «ya saliste», la siguiente persona entraría
  con la cuenta anterior.
- **La lista de «¿Quién eres?» se actualiza sola cada minuto:** se entera de un alta, de un PIN nuevo, de que venció un
  bloqueo o de que dieron de baja la tablet, sin que nadie la recargue.
- **El teclado del PIN** muestra puntos y nunca los números, tiene teclas de al menos 64 px, acepta el teclado físico y
  anuncia a los lectores de pantalla cuántos números van.

### El ciclo de vida de un PIN

```mermaid
stateDiagram-v2
    state "Temporal" as temp
    state "Definitivo" as def
    state "Bloqueado" as locked
    state "Deshabilitado" as disabled

    [*] --> temp : el administrador da de alta a la persona
    temp --> def : la persona entra y lo cambia
    def --> def : la persona lo cambia
    temp --> locked : 5 fallidos seguidos
    def --> locked : 5 fallidos seguidos
    locked --> temp : vence el bloqueo (era temporal)
    locked --> def : vence el bloqueo (era definitivo)
    locked --> disabled : 10 fallidos al entrar o al cambiarlo
    disabled --> temp : el administrador pone un PIN temporal nuevo
    def --> temp : el administrador lo resetea
    locked --> temp : el administrador lo resetea
```

Un acierto pone en cero los fallidos. En una **autorización** los fallidos del administrador cuentan igual, pero
**nunca lo deshabilitan**: quien escribe es otra persona, y deshabilitarlo dejaría a la sucursal sin quien autorice;
pasados 10, se queda en el bloqueo máximo de 80 minutos.

### Entrar por primera vez con un PIN temporal

```mermaid
sequenceDiagram
    autonumber
    actor P as Mesero
    participant T as Tablet emparejada
    participant API as API (Go)

    P->>T: toca su nombre y escribe el PIN temporal
    T->>API: POST /v1/device/sessions
    API-->>T: 200 Session pin (must_change_pin = true)
    T->>API: cualquier otra ruta
    API-->>T: 403 PIN_CHANGE_REQUIRED
    P->>T: PIN actual y PIN nuevo (4 a 6 dígitos, no trivial)
    T->>API: PUT /v1/device/session/pin
    Note over API: Guarda el PIN como definitivo, cierra sus sesiones<br/>de PIN en todos los dispositivos y emite una nueva.
    API-->>T: 200 Session nueva (must_change_pin = false)
```

Mientras la sesión tenga `must_change_pin`, solo se puede ver la sesión, cerrarla o cambiar el PIN.

### El ciclo de vida de un dispositivo

```mermaid
stateDiagram-v2
    state "Registrado (sin emparejar)" as reg
    state "Emparejado" as paired
    state "Pausado" as paused
    state "Dado de baja" as archived
    state "Token vencido" as stale

    [*] --> reg : el administrador lo registra (código de 10 min)
    reg --> paired : el equipo canjea el código
    paired --> paired : código nuevo y se vuelve a emparejar (cierra sus sesiones)
    paired --> paused : 20 PIN fallidos en 15 min
    paused --> paired : pasan 5 minutos
    paired --> stale : 30 días sin conectarse
    stale --> paired : el administrador da un código nuevo
    stale --> archived : el administrador lo da de baja
    reg --> archived : el administrador lo da de baja
    paired --> archived : el administrador lo da de baja (cierra sus sesiones)
    archived --> [*]
```

## Autorizar una acción delicada (CU-024)

```mermaid
sequenceDiagram
    autonumber
    actor M as Mesero
    actor ADM as Administrador
    participant T as Tablet
    participant API as API (Go)

    M->>T: «Cancelar platillo» (ya preparado)
    T->>API: POST …/items/{id}/cancel
    API-->>T: 403 AUTHORIZATION_REQUIRED (required_role ADM)
    T->>ADM: «Esta acción necesita autorización del administrador»
    ADM->>T: elige su nombre y escribe su PIN
    T->>API: POST /v1/branches/{id}/approvals { action, subject, mode: local, approver_id, pin }
    API-->>T: 201 approval_token uma_… (2 min, un solo uso)
    T->>API: POST …/items/{id}/cancel + X-Approval-Token
    API-->>T: 200 (la autorización queda usada y en el registro)
```

El token solo sirve para **esa** acción, sobre **ese** platillo, con **ese** importe, en esa sucursal y desde esa
sesión; el importe autorizado es un **tope** (sirve para uno menor). Si la tablet está pausada por PIN fallidos,
tampoco acepta el PIN del administrador.

**Hoy** funciona completo para los pedidos en línea (1.5.2): cancelar uno ya preparado, anular una entrega que falló, devolver dinero, y
preparar o mandar un pedido sin haber recibido su pago. El token se gasta **en la misma transacción** que la acción: si algo falla, sigue
sirviendo ([ADR-0035](../adr/0035-estados-del-pedido-pagos-y-bitacora.md)). La petición autorizada se repite con la misma `Idempotency-Key`,
porque un `403` no la gasta. Cancelar un solo platillo, el del diagrama, llega en la 2.2.3.

Si el administrador no está, la tablet pide la autorización en modo `remote`: a él le llega `approval.requested`, la
aprueba desde su dispositivo con su PIN o su contraseña, a la tablet le llega `approval.granted` y recoge el token con
`…/claim`. Esa variante llega en la 2.2.3 (P-066); mientras, `mode: remote` responde `400 VALIDATION_FAILED`.

## Seguir un pedido sin cuenta (CU-003)

Implementado en la 1.4.6 ([ADR-0033](../adr/0033-confirmacion-y-seguimiento-del-pedido.md)). El enlace lo genera el celular
**antes** de mandar el pedido. Por eso no importa si la respuesta se pierde: el cliente ya lo tiene.

```mermaid
sequenceDiagram
    autonumber
    participant C as Celular del cliente
    participant API as API (Go)
    participant DB as PostgreSQL

    Note over C: genera la llave y el enlace umr_…<br/>y los guarda con el pedido
    C->>API: POST …/orders con la llave y el enlace
    API->>DB: guarda la orden con la huella del enlace
    API--xC: 201, pero la respuesta se pierde
    Note over C: vuelve la señal: repite solo, con la misma llave y el mismo enlace
    C->>API: el mismo POST …/orders
    API-->>C: 201 con la misma orden
    loop cada 15 s mientras la página está a la vista
        C->>API: GET /v1/tracking/umr_…
        API->>DB: open_tracking(huella): empresa, sucursal y orden
        API->>DB: con la empresa declarada, lee el pedido (RLS)
        alt existe y no han pasado 7 días del día de entrega
            API-->>C: estado, revisión, artículos y, si toca pagar, la cuenta
        else mal escrito, no existe o ya venció
            API-->>C: 404, siempre igual
        end
    end
```

Si el envío caduca sin respuesta, la página hace la misma pregunta una vez: si el servidor encuentra el pedido, sí había llegado.

## Abrir el WebSocket

Los navegadores no dejan poner `Authorization` en un WebSocket, y un token en la URL podría quedar en el registro de
un proxy. Por eso la app pide primero un **boleto** con su sesión (`POST /v1/realtime/tickets`): dura 30 segundos, sirve
una sola vez y va en `?ticket=`. El cliente del seguimiento pide su boleto con el token de su enlace y solo puede abrir el
canal de su pedido.

Una conexión puede durar horas, así que no basta con revisar la sesión al abrirla:

```mermaid
sequenceDiagram
    participant T as Pantalla
    participant S as Servidor
    participant P as PostgreSQL
    T->>S: POST /v1/realtime/tickets, con su sesión
    S->>P: guarda la huella del boleto
    S-->>T: umt_…
    T->>S: GET /v1/realtime?ticket=umt_…
    S->>P: gasta el boleto (se borra) y busca su sesión
    S-->>T: conexión abierta
    loop cada latido, 25 segundos
        S->>P: ¿la sesión sigue abierta?, ¿qué puede ver ahora?
        S-->>T: latido, o los canales que perdió
    end
    Note over S,P: alguien cierra la sesión, en este servidor o en otro
    P-->>S: NOTIFY umami_sessions
    S->>P: ¿cómo quedó la sesión?
    S-->>T: session_ended con el motivo, y se cierra
```

- **Se corta en ese momento** al salir, cerrar en todos lados, cambiar la contraseña o el PIN, y al dar de baja el dispositivo o
  volver a emparejarlo. Quien cambió su contraseña sigue conectado donde la cambió.
- **Lo que solo pasa con el tiempo** (15 minutos sin uso, 12 horas en total), los cambios de rol y quitarle a una persona su
  sucursal se notan en el siguiente latido, a más tardar en 25 segundos.
- **Hasta 10 conexiones por sesión, y 10 por pedido** de un cliente. Al abrir otra se cierra la más antigua.
- **Estar conectado no cuenta como uso.** Una tablet olvidada se cierra a su hora aunque le lleguen eventos.
- **La página tiene que ser de Umami:** además del boleto, se revisa el encabezado `Origin`.

## Lo que protege a todas las rutas

- **CSRF:** toda petición que cambia algo, también las públicas como `login`, tiene que venir del mismo origen
  (`http.CrossOriginProtection` de Go revisa `Sec-Fetch-Site` y, si falta, `Origin`) y ser JSON. La cookie además es
  `SameSite=Strict`. Una petición con la cookie **y** `Authorization` a la vez se rechaza.
- **Límites de intentos:** por correo (en la base, exista o no la cuenta), por persona y dispositivo (PIN) y por IP (en
  memoria, solo en las rutas que revisan una contraseña o un código: iniciar sesión, cambiar la contraseña, emparejar,
  ver y aceptar una invitación). El seguimiento no lo tiene todavía: su enlace no se puede adivinar, pero sí cargar el servidor
  (P-079). Responden `429` con `Retry-After`.
- **Registro de accesos** (`auth_events`): cada inicio, cierre, fallo, bloqueo, emparejamiento, autorización e
  invitación (creada y aceptada), con persona, empresa, dispositivo, IP y fecha. Nunca contraseñas, PIN ni tokens. Se
  guarda 12 meses. El registro del servidor tampoco guarda tokens: un error anota el patrón de la ruta
  (`/v1/invitations/{invitation_token}/accept`), no la ruta con el token (1.3.4).
- **Permisos frescos:** los roles se leen de `memberships` en cada petición. Quitar un rol o dar de baja a alguien
  surte efecto en la siguiente petición; dar de baja una asignación cierra además sus sesiones.

## Personas con cuenta en varias empresas

- El **personal de PIN** (sin correo) es «de la empresa»: el administrador lo da de alta y cambia su nombre y su PIN.
- Una **persona con correo** se agrega por **invitación** (CU-040, sección siguiente). La respuesta es igual exista o no
  su cuenta. Ella acepta con su cuenta o crea su contraseña. Mientras el enlace lo comparta el administrador a mano, él
  podría averiguar si el correo ya existe abriéndolo; eso se cierra cuando haya envío de correo (P-063).
- Si la persona trabaja en varias empresas, su sesión trae la lista (`companies`) para elegir o cambiar.
- Su nombre y su correo los cambia **ella**, no una empresa. Archivarla en todo Umami lo hace solo el superadministrador.

## Invitar a una persona con correo (CU-040)

Implementado en la sesión 1.3.4: la API y la pantalla `/invitacion` de `apps/web`, que abre el enlace.

La pantalla elige qué mostrar según quién la abre:

| Quién abre el enlace | Qué ve |
|---|---|
| Nadie con sesión | «¿Ya usas Umami?»: **Crear mi contraseña** (nombre y contraseña de 15 a 128 caracteres) o **Ya tengo cuenta** (contraseña; entra y acepta con un solo botón) |
| La persona invitada, con su sesión de contraseña | «Aceptar invitación» |
| Otra persona con sesión (o una sesión de PIN) | «Salir para aceptarla»: cierra esa sesión y se queda en la invitación |
| Un enlace vencido, usado, reemplazado o mal copiado | «Este enlace ya no sirve» |

Si «Crear mi contraseña» responde que el correo ya tiene cuenta, la pantalla pasa sola a «Ya tengo cuenta» con un aviso.
Al aceptar, la sesión ya está en la empresa que invitó y la app lleva a la sucursal.

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    actor P as Persona invitada
    participant W as apps/web
    participant API as API (Go)
    participant DB as PostgreSQL

    A->>API: POST /v1/branches/{id}/invitations (correo, nombre, roles)
    Note over API: Permiso Invite en esa sucursal.<br/>No busca si el correo ya tiene cuenta.
    API->>DB: reemplazar las pendientes a ese correo y guardar la nueva (solo la huella del token)
    API-->>A: 201 invite_url = …/invitacion#umi_… (7 días)
    A-->>P: el enlace, por WhatsApp (mientras no haya correo, P-063)
    P->>W: abre el enlace (el token va después de #: no llega al servidor web)
    W->>API: GET /v1/invitations/{token}
    API->>DB: auth.invitation_company(huella) → solo la empresa
    API->>DB: con la empresa declarada: la invitación, la sucursal y quién invitó
    API-->>W: 200 empresa, sucursal, quién invitó y roles (o 404 si ya no sirve)
    alt «Crear mi contraseña» (sin sesión)
        P->>W: nombre y contraseña
        W->>API: POST /v1/invitations/{token}/accept {name, password}
        API->>API: argon2id de la contraseña (siempre, para tardar lo mismo)
        API->>DB: en UNA transacción: crear la persona, su contraseña, aceptar, asignación y roles
        alt el correo ya tenía cuenta
            DB-->>API: users_email_key
            API-->>W: 401 INVALID_CREDENTIALS (como un inicio de sesión fallido)
        else cuenta nueva
            API-->>W: 200 Session ya en la empresa + Set-Cookie
        end
    else «Ya tengo cuenta»
        alt sin sesión
            P->>W: su contraseña (el correo es el de la invitación)
            W->>API: POST /v1/auth/login
            API-->>W: 200 Session + Set-Cookie
        else ya con su sesión de contraseña
            P->>W: toca «Aceptar invitación»
        end
        W->>API: POST /v1/invitations/{token}/accept {} con su cookie
        Note over API: La sesión tiene que ser con contraseña<br/>y del correo de la invitación. Si no, 403.
        API->>DB: en UNA transacción: aceptar, crear o reactivar la asignación, roles exactos
        API->>DB: sesión nueva en la empresa que invitó y cerrar la anterior
        API-->>W: 200 Session + Set-Cookie
    end
```

- **Por qué una sola transacción:** aceptar marca la invitación con un `UPDATE` que solo la toma si sigue pendiente.
  Si dos personas aceptan a la vez, la segunda espera el candado de la fila y ya no la encuentra: `404`. Si algo falla
  (el correo ya existía), no queda nada: ni la persona, ni la contraseña, ni la invitación aceptada.
- **Invitar dos veces a la vez** al mismo correo en la misma sucursal (un doble toque) deja sirviendo un solo enlace: las
  dos peticiones se forman en fila con un candado de PostgreSQL y la segunda reemplaza a la primera.
- **Por qué el token va después de `#`:** el fragmento de una dirección no se manda al servidor web ni en el encabezado
  `Referer`, así que el enlace no queda en los registros de Caddy. La pantalla lo lee y lo manda a la API.
- **Por qué la función devuelve solo la empresa:** igual que al iniciar sesión, antes de saber la empresa la única puerta
  es una función `SECURITY DEFINER` que devuelve lo mínimo; lo demás se lee con RLS normal, ya con la empresa declarada.

### El ciclo de vida de una invitación

```mermaid
stateDiagram-v2
    [*] --> Pendiente: el administrador invita (7 días)
    Pendiente --> Aceptada: la persona acepta (crea su cuenta o con su sesión)
    Pendiente --> Reemplazada: el administrador invita otra vez al mismo correo en la misma sucursal
    Pendiente --> Vencida: pasan 7 días
    Aceptada --> [*]
    Reemplazada --> [*]
    Vencida --> [*]
```

«Vencida» no se guarda: es una pendiente con `expires_at` en el pasado. Aceptada, reemplazada y vencida se ven igual
desde el enlace (`404`, «Esta invitación ya no sirve»). Si la empresa o la sucursal se dan de baja, la invitación
pendiente tampoco sirve.

## Lo que todavía no existe

- **Envío de correo:** mientras no haya, el enlace de invitación se comparte a mano y la contraseña olvidada la
  restablece el superadministrador desde el servidor.
- **Código del cliente por WhatsApp o SMS:** diseñado, sin proveedor elegido.
- **Segundo factor** para el administrador: antes de vender Umami a otros negocios (fase 4).
- **La tablet en la red local:** las pantallas de la tablet se probaron en la computadora; abrirlas desde una tablet
  real pide un certificado con la IP de la computadora (P-081).

Están en `pendientes.md`.
