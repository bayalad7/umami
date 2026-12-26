# ADR-0026: Autenticación, sesiones y autorizaciones

- **Estado:** Aceptado — sesión 1.2.1
- **Fecha:** 2026-12-02 (sesión 1.2.1)

## Contexto

Hasta el sprint 1.1, Umami tiene personas (`users`), asignaciones con roles por sucursal (`memberships`,
`membership_roles`) y dispositivos (`devices`, con `token_hash` vacío). Nadie puede entrar todavía. Este ADR decide
**quién entra, cómo y con qué**, para que la 1.2.2 (inicio de sesión) y la 1.2.3 (permisos y dispositivos con PIN) se
programen sin volver a discutir el diseño.

Restricciones que manda lo que ya existe:

- **RLS por empresa (ADR-0011).** La API se conecta con `umami_app`, que no se salta RLS. Pero al iniciar sesión todavía
  no se sabe la empresa: la persona escribe su correo y hay que encontrarla **antes** de declarar la empresa. Lo mismo
  pasa al recibir un token (de sesión, de dispositivo o de boleto): hay que leerlo para saber de qué empresa es. `users`
  solo deja ver a personas con asignación en la empresa declarada (P-056).
- **La lógica vive en Go (ADR-0004).** La base guarda e impone integridad; no decide.
- **Varias formas de usar Umami** (`CLAUDE.md` §Quién usa Umami): el administrador en su computadora, el personal en
  tablets y pantallas compartidas de la sucursal, el cliente en su celular sin cuenta, y después la app de Expo.
- **Casos que ya están validados:** CU-023 (dar de alta al personal con PIN de 4 a 6 dígitos; «el administrador entra
  con contraseña») y CU-024 (acciones delicadas que autoriza el administrador con su PIN, en ese dispositivo o desde el
  suyo).
- **El contrato ya reservó** `bearerAuth`, `X-Approval-Token` y el boleto (`ticket`) del WebSocket (P-047), pero sin
  sus endpoints.

Se revisaron, el 2026-12-02, las guías vigentes de OWASP (Password Storage, Session Management, Authentication y CSRF
Prevention) y la NIST SP 800-63B-4 (ver «Fuentes»). Los números de este ADR salen de ahí; donde se apartan, se dice
por qué.

## Decisión

Umami tiene **su propia autenticación**, con sesiones guardadas en PostgreSQL y referidas por un **token opaco** (no
firmado), escrita sobre la librería estándar de Go más **una sola dependencia nueva:
`golang.org/x/crypto` (paquete `argon2`)**. Lo que se busca antes de conocer la empresa se lee con **funciones
controladas** (`SECURITY DEFINER`) en un esquema `auth`, nunca con un rol que se salte RLS.

### 1. Tokens y sesiones

- **Todo token** (de sesión, de dispositivo, de autorización, de boleto, de invitación y de seguimiento) son 32 bytes
  de `crypto/rand` (256 bits), en base64url y con un prefijo que dice qué es (`ums_` sesión, `umd_` dispositivo,
  `uma_` autorización, `umt_` boleto, `umi_` invitación, `umr_` seguimiento). El código de emparejamiento es aparte:
  corto, para escribirlo a mano (§5). El prefijo permite que el *secret scanning* de GitHub y los
  revisores reconozcan un token filtrado.
- **En la base solo se guarda su huella SHA-256**, nunca el token. OWASP acepta un hash rápido para secretos al azar de
  128 bits o más («A fast hash is sufficient for these random verifiers»). Con la huella, una copia robada de la base no
  sirve para entrar.
- **Tabla `sessions`** (migración de la 1.2.2): tipo (`password`, `pin`, `customer`), persona, empresa elegida (nula
  hasta elegirla), dispositivo (en las de PIN), cuándo se creó, último uso, caducidad absoluta, cuándo y por qué se
  cerró, IP y agente de usuario.
- **Cada petición** busca la sesión por la huella, revisa que no esté cerrada ni vencida y actualiza su último uso
  (como mucho una vez por minuto, para no escribir en cada petición). Los permisos **no** se copian a la sesión: se
  leen de `memberships` en cada petición, así que quitar un rol surte efecto de inmediato.
- **Token nuevo** al iniciar sesión, al elegir o cambiar de empresa y al cambiar la contraseña (OWASP: renovar el
  identificador al cambiar de privilegios). Nunca se reutiliza el de antes.
- **Cerrar sesión** marca `revoked_at` y vence la cookie. En las sesiones `password` responde además con
  `Clear-Site-Data: "cookies"`; en las `pin` no, porque borraría también la cookie del dispositivo. **Cerrar sesión en todos lados**
  cierra todas las sesiones de la persona. Cambiar la contraseña cierra las demás sesiones. Dar de baja una asignación
  cierra las sesiones de esa persona en esa empresa; archivar a la persona en todo Umami cierra todas.
- **Duraciones de fábrica** (configurables por empresa más adelante; P-035 las confirma con la operación real):

  | Sesión | Inactividad | Absoluta | Por qué |
  |---|---|---|---|
  | Contraseña (administrador) | 1 h | 12 h | NIST AAL2 pide ≤ 1 h de inactividad y ≤ 24 h en total; 12 h cubren un día de operación |
  | PIN en tablet, caja o celular de la sucursal | 15 min | 12 h | Dispositivo compartido: al quedar sin uso vuelve a la lista del personal |
  | PIN en pantalla de cocina o barra | sin límite dentro del turno | 12 h | Nadie toca la pantalla para «mantenerla viva» con las manos ocupadas |
  | Dispositivo emparejado | 30 días sin conectarse | hasta que se revoque | Es el equipo, no una persona; el administrador lo da de baja |
  | Cliente con código (fase posterior) | 30 días | 90 días | Solo ve su historial y pide facturas |

### 2. Contraseñas (administrador; también cajero si tiene correo)

- **argon2id** con `golang.org/x/crypto/argon2`: memoria 19 MiB (19 456 KiB), 2 pasadas, paralelismo 1, sal de 16
  bytes y llave de 32 bytes. Es la primera configuración de OWASP. Se guarda en formato PHC
  (`$argon2id$v=19$m=19456,t=2,p=1$<sal>$<hash>`): si un día se suben los parámetros, al entrar con éxito se vuelve a
  calcular con los nuevos. Se mide en desarrollo en la 1.2.2 y en el VPS en la 1.6.1: debe tardar bastante menos de
  un segundo.
- **Un semáforo** limita cuántos hashes corren a la vez (para empezar, 4). Así, 50 intentos simultáneos no piden 50 ×
  19 MiB de memoria.
- **Reglas de la contraseña** (NIST y OWASP): mínimo **15** caracteres (NIST, con un solo factor), máximo 128, sin
  reglas de composición y sin caducidad periódica. Se permiten espacios y cualquier carácter Unicode; se normaliza a
  NFC antes del hash. Se rechaza una lista corta de contraseñas comunes, incluida en el binario. Revisar contra
  contraseñas filtradas (Pwned Passwords) queda pendiente.
- **Sin *pepper*** en la fase 1. OWASP lo propone como defensa adicional, pero obliga a guardar otro secreto fuera de la
  base y a rotarlo. El formato PHC permite agregarlo después.
- **Sin segundo factor** en la fase 1. Se agrega para el administrador antes de vender a otros negocios (fase 4).
- **Recuperar la contraseña** necesita envío de correo, que aún no existe. Mientras tanto, la restablece el
  superadministrador desde el servidor con un comando (`cmd/admin`, 1.2.2), que queda en el registro de accesos.

### 3. Inicio de sesión con correo (P-056)

- `users` sigue con RLS por asignación. Para encontrar a la persona por su correo **antes** de saber la empresa, la API
  llama a funciones del esquema `auth`:
  - son `SECURITY DEFINER` de `umami_owner`, con `search_path` fijo, y `umami_app` solo tiene `EXECUTE`;
  - cada una hace **una** cosa y devuelve **lo mínimo**: por ejemplo, `auth.find_login(email)` devuelve solo el id y
    el hash de la persona;
  - la lógica (comparar el hash, contar intentos, decidir el bloqueo) sigue en Go (ADR-0004).
- **Las tablas de autenticación** (`user_credentials`, `sessions`, `login_attempts` y las de los tokens) llevan RLS
  forzado con **una sola política, para `umami_owner`**, y `umami_app` no tiene permisos sobre ellas. Así cumplen la
  regla de RLS en todas las tablas (ADR-0011): un `GRANT` puesto por error no le deja ver nada a la API. Se comprobó el
  2026-12-02 en una base desechable: sin `GRANT`, `permission denied`; con la función, sí devuelve la fila; con un
  `GRANT` por error, 0 filas. La prueba de esquema de la 1.2.2 lo vuelve permanente.
- **`user_credentials`** está separada de `users`: id de la persona, hash de la contraseña y fecha de cambio. No va
  por empresa: la contraseña es de la persona, no de una empresa.
- **Después de la contraseña, la empresa.** Si la persona tiene asignaciones en una sola empresa, la sesión ya sale con
  ella. Si tiene en varias, la sesión sale sin empresa. La sesión siempre trae la lista de sus empresas
  (`companies`), para elegir o cambiar; elegir una (`PUT /v1/auth/session/company`) emite un token nuevo. Mientras no haya empresa, los endpoints de negocio responden `403
  COMPANY_NOT_SELECTED`. El superadministrador no tiene asignaciones; sus endpoints de plataforma llegan en la fase 4.
- **No se revela si un correo existe:**
  - el error es siempre el mismo (`401 INVALID_CREDENTIALS`, «El correo o la contraseña no son correctos»);
  - si el correo no existe, igual se calcula un argon2id contra un hash de relleno, para tardar lo mismo;
  - el contador de intentos se lleva por **correo normalizado**, exista o no la persona, así que el bloqueo tampoco lo
    delata.

### 4. Invitaciones, correo y baja en todo Umami (P-056)

- **El personal que solo usa PIN** (sin correo) lo crea el administrador directamente (CU-023). Esa persona es «de la
  empresa»: el administrador cambia su nombre y su PIN.
- **Una persona con correo** se agrega con una **invitación**: el administrador escribe correo, nombre, sucursal y
  roles, y Umami responde **igual** exista o no ese correo. La invitación es un enlace de un solo uso que dura 7 días.
  Mientras no haya envío de correo, el administrador lo copia y lo manda por WhatsApp. Al abrirlo:
  - si la persona ya tiene cuenta, inicia sesión y acepta la invitación;
  - si no, crea su contraseña.

  La asignación se crea solo al aceptar. La respuesta al invitar no dice si ese correo existe en otra empresa.

  **Límite mientras no haya envío de correo:** el administrador tiene el enlace, porque es quien lo comparte. Podría
  abrirlo él mismo e intentar «Crear mi contraseña»: si el correo ya tiene cuenta, la respuesta es
  `INVALID_CREDENTIALS`, y con eso lo sabría. Ninguna respuesta del servidor lo evita mientras el enlace pase por sus
  manos. La garantía completa llega con el envío de correo (P-063): el enlace irá solo al correo de la persona y
  `invite_url` dejará de aparecer en la respuesta. Con una sola empresa (el piloto) no hay nada que revelar; antes de
  vender Umami a otros negocios (fase 4), P-063 tiene que estar resuelto.
- **Una persona con correo es dueña de sus datos.** Su nombre y su correo los cambia ella, no una empresa, porque
  `users` es global y un cambio hecho por la empresa A se vería en la B. Para cambiar el correo pide la contraseña
  actual y una confirmación en el correo nuevo. Mientras no haya envío de correo, lo hace el superadministrador a
  petición de la persona.
- **Quién da de baja:** el administrador da de baja la **asignación** en su sucursal (eso ya existe). Archivar a una
  persona **en todo Umami** (`users.archived_at`) lo hace solo el superadministrador (`SUP`) y cierra todas sus
  sesiones.

### 5. Dispositivos de la sucursal y PIN

- **Emparejar** (usa `devices.token_hash`):
  1. El administrador registra el dispositivo (nombre y tipo) y recibe un **código de emparejamiento** de 8 caracteres
     del alfabeto Crockford base32 (sin letras que se confundan: `K7QX-3M9P`, también como QR). Es de un solo uso y
     dura 10 minutos.
  2. En el dispositivo se abre Umami, se escribe el código y la API responde con el **token del dispositivo**. En web y
     escritorio llega en una cookie aparte (`__Host-umami_device`).
  3. Volver a emparejar emite un código nuevo y anula el token anterior. Dar de baja el dispositivo cierra sus sesiones.
- **Entrar con PIN:**
  - el dispositivo emparejado muestra la lista del personal activo de **su** sucursal (nombre y rol) que tiene PIN;
  - la persona toca su nombre y escribe su PIN. El PIN **no** identifica a nadie solo, así que no tiene que ser único y
    no revela el de otro;
  - el resultado es una sesión `pin` atada a ese dispositivo y a esa sucursal.
- **Cambio rápido de usuario:** «Cambiar de usuario» cierra la sesión de PIN y vuelve a la lista; la sesión del
  dispositivo sigue. Entrar con otra persona reemplaza la sesión anterior del dispositivo.
- **El PIN:**
  - 4 a 6 dígitos (CU-023; NIST permite PIN de 4 y recomienda 6 para secretos que activan algo);
  - se guarda con argon2id, con los mismos parámetros, en una tabla por persona y empresa (sirve en todas las
    sucursales de la empresa donde tenga asignación);
  - se rechazan los triviales (`0000`, `1234`, `1111`…);
  - el administrador pone uno **temporal** al dar de alta y la persona lo cambia la primera vez que entra, para que el
    administrador no conozca el PIN de nadie y «cada acción queda con su nombre» (CU-023) sea cierto.
- **Bloqueo por intentos:**
  - por persona: 5 PIN fallidos seguidos bloquean su PIN 5 minutos, y el tiempo se duplica en cada bloqueo; con 10
    fallidos seguidos (el máximo de NIST para un PIN) queda deshabilitado hasta que el administrador ponga uno nuevo;
  - por dispositivo: 20 fallidos en 15 minutos, sumando a todas las personas, pausan el dispositivo 5 minutos (para
    que no se pruebe `2580` con cada nombre);
  - un acierto pone el contador en cero.
- **El administrador en un dispositivo de la sucursal** entra con su PIN como los demás. La contraseña es para entrar
  desde un equipo no emparejado. El cajero puede tener las dos: PIN en la caja y, si tiene correo, contraseña desde
  otro equipo.

### 6. Clientes

- **Para pedir no hay cuenta.** El teléfono identifica el pedido y el cliente lo sigue con un **enlace de seguimiento**
  (`umami.…/seguimiento/<token>`, 256 bits, guardado como huella), que caduca 7 días después de entregado. Ese enlace
  es lo que el contrato ya llama `tracking_token`.
  *Actualización (1.4.6, [ADR-0033](0033-confirmacion-y-seguimiento-del-pedido.md)):* lo genera **el celular**, no el
  servidor, para que un reintento lo conserve; y los 7 días cuentan desde el **día de entrega**.
- **Después, para ver su historial y pedir facturas:**
  - un **código de 6 dígitos** por WhatsApp (plantilla de autenticación) o SMS, que dura 10 minutos y acepta 5
    intentos;
  - límites: 3 envíos por teléfono cada 15 minutos y 10 al día, además de un límite por IP;
  - al acertar, se crea una sesión `customer` con acceso solo a lo de ese teléfono.

  El proveedor y la plantilla se eligen con `/buscador` cuando toque, con su ADR (canal de WhatsApp).

### 7. Cómo viaja el token en cada app

- **Web (`apps/web`) y escritorio:** cookie `__Host-umami_session` con `Secure`, `HttpOnly`, `SameSite=Strict`,
  `Path=/` y sin `Domain`. OWASP prefiere `Strict`; el prefijo `__Host-` obliga a lo demás. Para que funcione, la API
  y `apps/web` se sirven **desde el mismo origen** (Caddy: la app en `/` y la API en `/v1`, ADR-0015). Ningún token
  se guarda en `localStorage` ni en `sessionStorage` (OWASP, NIST).
- **Escritorio (Wails, 2.5):** si carga `apps/web` desde el servidor, usa la misma cookie. Si en la 2.5.1 se decide
  servir los archivos desde el equipo (por el modo sin conexión), la parte en Go guarda el token en el llavero del
  sistema y lo manda como `Authorization: Bearer`. Se decide en esa sesión.
- **Expo (`apps/mobile`):** `Authorization: Bearer <token>`, guardado con `expo-secure-store` (llavero de iOS, Keystore
  de Android). Las duraciones de la sesión del repartidor se fijan en la 3.5.
- **La API acepta las dos formas**, la cookie o el encabezado, y las trata igual. El contrato declara las dos
  (`cookieAuth` y `bearerAuth`); el dispositivo, con `deviceCookie` o `deviceHeader`. Una petición que trae **las dos**
  se rechaza con `400 MULTIPLE_CREDENTIALS`: si fueran sesiones distintas, adivinar cuál usar sería un error de
  seguridad, y ninguna app legítima manda las dos.

### 8. CSRF

**Toda** petición que cambia algo se protege, con cookie o sin ella. Eso incluye las públicas (`login`, `pairDevice`,
`acceptInvitation`): sin la protección, un sitio ajeno podría hacer que el navegador de la víctima entre con la cuenta
del atacante (*login CSRF*) o empareje ese navegador como dispositivo. Son tres capas:

1. **`http.CrossOriginProtection`** de la librería estándar de Go (desde la 1.25). Rechaza los métodos que cambian algo
   si `Sec-Fetch-Site` dice `cross-site` o `same-site`. Si el navegador no manda ese encabezado, compara `Origin` con
   `Host`. Es la verificación con Fetch Metadata y la verificación de origen como respaldo que pide OWASP. Se comprobó
   el 2026-12-02 con un programa en Go 1.27.4: `cross-site` y `same-site` se rechazan; `same-origin`, `none`, una
   petición sin esos encabezados (app nativa, `curl`) y un `Origin` agregado con `AddTrustedOrigin` pasan; un `Origin`
   ajeno sin `Sec-Fetch-Site` se rechaza; `GET` siempre pasa.
2. **`SameSite=Strict`** en la cookie, como defensa adicional.
3. **Solo `application/json`** en los cuerpos. Un formulario de otro sitio no puede mandar ese tipo sin una consulta
   CORS previa, y la API no habilita CORS para otros orígenes.

Ningún `GET` cambia nada (ya es regla del contrato). Las apps nativas no se ven afectadas: no mandan `Sec-Fetch-Site`
ni `Origin`, y `CrossOriginProtection` las deja pasar (comprobado).

NIST pide que el cuerpo de un `POST` lleve un identificador de sesión contra CSRF (token sincronizador). No se usa: la
combinación de arriba es la que OWASP acepta para navegadores modernos, y un token sincronizador obligaría a cada
pantalla a llevarlo sin agregar protección real a una API JSON con `SameSite=Strict`.

### 9. Límites de intentos

- **Por cuenta, en la base** (sobreviven a un reinicio y sirven si un día hay dos instancias), en `login_attempts`, por
  correo normalizado:
  - 5 fallidos seguidos: espera de 1 minuto, que se duplica hasta un máximo de 15 minutos;
  - sin bloqueo permanente: OWASP advierte que eso deja a un atacante bloquear al dueño;
  - un acierto lo pone en cero.
- **Por IP, en memoria:** una ventana fija de 30 intentos por minuto en `/v1/auth/*`, `/v1/devices/pair` y, después, en
  los códigos del cliente. Responde `429 RATE_LIMITED` (el código que ya tenía el contrato) con `Retry-After`. Se
  escribe con la librería estándar (un mapa con candado y limpieza periódica); no hace falta `golang.org/x/time/rate`.
- **PIN y emparejamiento:** los de §5.

### 10. Registro de accesos

- **Tabla `auth_events`**:
  - qué pasó: inicio de sesión, inicio fallido, cierre, cierre en todos lados, PIN correcto, PIN fallido, PIN
    bloqueado, dispositivo emparejado o revocado, autorización concedida o negada, contraseña cambiada, invitación
    creada o aceptada;
  - datos: persona (si se sabe), empresa (si se sabe), dispositivo, IP, agente de usuario y fecha.
- Los eventos con empresa se ven solo desde esa empresa (RLS); los que no tienen, solo desde la plataforma.
- **Nunca** se guardan contraseñas, PIN, tokens ni sus huellas completas. Los logs del servidor solo llevan los
  primeros 8 caracteres de la huella, para correlacionar.
- Se guardan **12 meses** y después se borran: la IP es dato personal (LFPDPPP; el aviso de privacidad de P-007 lo
  menciona).

### 11. Autorización del administrador (`X-Approval-Token`, CU-024, P-047)

- **En el mismo dispositivo:**
  1. La acción delicada responde `403 AUTHORIZATION_REQUIRED` (ya está en el contrato).
  2. La pantalla pide al administrador elegir su nombre y escribir su PIN y llama a `POST
     /v1/branches/{branch_id}/approvals` con la acción, lo que se va a tocar (por ejemplo, el renglón de la orden) y el
     PIN.
  3. Si la persona tiene `ADM` en esa sucursal y el PIN es correcto, responde un **token de autorización** `uma_…`.
  4. La pantalla repite la petición original con `X-Approval-Token`.
- **El token de autorización:**
  - es de un solo uso y dura 2 minutos;
  - está atado a la acción, a lo que se toca, a la sucursal y a la sesión que lo pidió: no sirve para otra acción ni en
    otro dispositivo;
  - al usarlo se marca como usado en la misma transacción que hace la acción.
- **Fila en `approvals`:** quién pidió, quién autorizó, qué acción, sobre qué, cuándo y si se usó. Es el registro que
  pide CU-024. Los PIN fallidos cuentan para el bloqueo del administrador (§5).
- **Desde otro dispositivo:**
  1. La pantalla crea la solicitud sin PIN (`mode: remote`) y el evento `approval.requested` llega a los dispositivos
     con una sesión de `ADM` de esa sucursal.
  2. El administrador la aprueba desde el suyo con su sesión, confirmando con su PIN o su contraseña.
  3. El evento `approval.granted` le llega a la pantalla que la pidió, que recoge el token.
  4. Si nadie responde en 5 minutos, la solicitud vence y se publica `approval.expired`. Eso necesita un reloj que
     revise cada minuto; River llega después (2.6.2), así que en la 2.2.3 es uno sencillo dentro del servidor. El
     vencimiento del token (2 minutos sin usarlo) no publica nada: se revisa al usarlo.

  Se programa con CU-024 en el sprint 2.2; el contrato la declara desde ahora.

### 12. Boleto del WebSocket (P-047)

- **Personal:** `POST /v1/realtime/tickets` con su sesión devuelve un boleto `umt_…`:
  - es de un solo uso y dura 30 segundos;
  - está atado a la sesión;
  - se manda como `?ticket=` al abrir el WebSocket (los navegadores no permiten el encabezado `Authorization` ahí);
  - al conectar, los canales permitidos salen del rol (ya descrito en `asyncapi.yaml`).

  Si la sesión se cierra, el servidor cierra sus conexiones.
- **Cliente del seguimiento:** `POST /v1/tracking/{tracking_token}/realtime-tickets`, sin sesión, devuelve un boleto
  que solo abre el canal `tracking.{tracking_token}`.
- Los boletos se guardan como huella en la base (no en memoria) para que funcionen igual si un día hay dos instancias.
- **Implementado en la 1.5.1** (`internal/auth/tickets.go`, migración `00019`). La conexión se revisa en cada latido, y estar
  conectado no cuenta como uso de la sesión ([ADR-0034 §5](0034-tiempo-real-eventos-y-reconexion.md)).

### Cómo quedó en la sesión 1.2.2

- **Medida de argon2id** con los parámetros de fábrica en la Mac de desarrollo (Apple M4): unos **18 ms** y 19 MB por
  hash. En el VPS se mide en la 1.6.1.
- **Dependencias:** `golang.org/x/crypto` v0.59.0 (`argon2`) y `golang.org/x/text` v0.44.0 (`unicode/norm`, para la
  normalización NFC de §2; ya estaba en `go.mod` como indirecta y pasó a directa).
- **Las funciones del esquema `auth` se llaman con pgx a mano** (`store/auth.go`), no con sqlc: sqlc 1.31.1 no tipa
  las columnas de una función `RETURNS TABLE` (las da como `interface{}`). Las demás consultas siguen con sqlc.
- **Dos permisos nuevos para `umami_owner`**, que no amplían nada a la API:
  - `CREATE` sobre la base (en `bootstrap/roles.sql`), para que la migración cree el esquema `auth`;
  - políticas de **solo lectura** en `users`, `memberships` y `companies`: el RLS forzado también aplica al dueño, y
    sin ellas las funciones no verían a nadie.
- **Quien tiene contraseña pero ninguna asignación activa** sí entra, con una sesión sin empresa y sin empresas que
  elegir; las rutas de negocio le responden `COMPANY_NOT_SELECTED`. Así entrará el superadministrador (fase 4).
- **Si a alguien le quitan la asignación** de la empresa de su sesión, la sesión sigue, pero `GET /v1/auth/session` ya
  no trae esa empresa ni sus sucursales (los permisos se leen en cada petición).
- **`Service` recibe el hasher como interfaz** (`PasswordHasher`): las pruebas cuentan que un correo desconocido
  también calcula el hash de relleno, sin medir tiempos.
- **La IP es la de `RemoteAddr`.** Detrás de Caddy será la del proxy; leer `X-Forwarded-For` solo de un proxy de
  confianza queda para la 1.6.1 (P-067).
- **Toda ruta con sesión declara `400`** en el contrato (`MULTIPLE_CREDENTIALS`); lo encontró la comprobación de las
  respuestas reales.
- **Correcciones de la revisión de seguridad** (la de la propia sesión):
  - el límite por IP va solo en las rutas que comprueban una contraseña (`login` y `password`): en un restaurante todos
    los equipos comparten la IP pública, y leer la sesión no debe gastar la cuota de entrar;
  - el intento se cuenta y, si se llega al límite, el bloqueo se escribe **antes** de revisar la contraseña: 20
    intentos simultáneos revisan como mucho 5 contraseñas;
  - si falla el registro de accesos, la persona entra igual pero queda un error en el registro del servidor;
  - las funciones fijan `search_path = pg_catalog, public, pg_temp` (`pg_temp` al final, como recomienda PostgreSQL);
  - volver a iniciar sesión cierra la sesión que traía el navegador, y una sesión que no se pudo entregar se cierra;
  - `auth.user_id_by_email` solo la usa `cmd/admin`, pero la puede ejecutar `umami_app` porque `cmd/admin` corre con
    ese rol. Es aceptable: no la expone ninguna ruta. Si un día la usara una, permitiría saber qué correos existen,
    así que antes habría que darle un rol propio a `cmd/admin`.

### Cómo quedó en la sesión 1.2.3

- **Tres tramos con pausa** (decisión de Benjamín): A, permisos por rol y la tabla de rutas (contrato 0.4.0); B,
  dispositivos, PIN y personal (contrato 0.5.0); C, autorizaciones locales y la escena de datos ficticios.
- **Tres rutas nuevas en el contrato**: `POST …/staff` (persona solo con PIN, con PIN temporal), `PUT
  …/staff/{user_id}/pin` (PIN temporal nuevo; desbloquea) y `GET …/devices`. No llevan `Idempotency-Key` porque el
  cuerpo trae un PIN (P-046). Las **invitaciones** pasaron a la 1.3.4 (P-073).
- **`PUT /v1/device/session/pin` responde `200` con la sesión nueva** (contrato 0.5.0): cambiar el PIN cierra la
  sesión del PIN temporal (`pin_changed`) y emite otra, para que la app con *Bearer* reciba su token.
- **`must_change_pin` vive en la sesión**, no se calcula en cada petición: una sesión con PIN temporal solo puede
  cerrar sesión, verse y cambiar el PIN (`AllowTemporaryPIN`); lo demás responde `403 PIN_CHANGE_REQUIRED`.
- **Una sesión de PIN solo actúa en la sucursal de su dispositivo** (404 en otra), aunque la persona trabaje en ambas.
- **El hash del PIN no lo puede leer la API**: `umami_app` tiene permisos por columna en `staff_pins` sin `pin_hash`;
  verificarlo y contar intentos va por funciones de `auth`. Como en la 1.2.2, el intento se cuenta **antes** de revisar
  el PIN; dar de alta a una persona con su PIN usa una transacción con la empresa declarada (`inCompanyTx`).
- **Autorización local (§11)**: tabla `approvals` (migración `00009`, RLS por empresa). Se revisa que el aprobador
  tenga `DecideApprovals` **antes** de revisar su PIN (así la ruta no sirve para probar el PIN de cualquiera); su PIN
  equivocado cuenta para su bloqueo. El token `uma_` dura 2 minutos, es de un solo uso y se consume con un único
  `UPDATE` atómico que exige la misma acción, objetivo, sucursal y sesión; el importe autorizado es un **tope** (sirve
  para uno menor). Desde la 1.5.2 lo gasta `store.ConsumeApproval`, dentro de la
  transacción de la acción ([ADR-0035 §4](0035-estados-del-pedido-pagos-y-bitacora.md)).
- **El modo remoto responde `400 VALIDATION_FAILED` en `/mode`** hasta la 2.2.3 (P-066), igual que `grant`, `deny` y
  `claim`, que siguen sin implementar.
- **Datos ficticios por escenas** (P-070): `cmd/sampledata --only auth,devices`. Al escribir la escena de dispositivos
  apareció un error de la 1.2.2: `srv.Client()` devuelve siempre el mismo cliente, así que todos los «navegadores»
  compartían una sola caja de cookies. Ahora cada uno tiene su propio `http.Client`.
- **Correcciones de la revisión** (`/revisar` de los tres tramos; migración `00010`):
  - **resetear un PIN pide administrar todas las sucursales de la persona**: el PIN es de la empresa, y sin esta regla
    el gerente de una sucursal podía ponerle PIN a la dueña y entrar como ella en otra (403 si no);
  - **cambiar o resetear un PIN cierra las sesiones de PIN de la persona en todos los dispositivos**
    (`auth.revoke_user_pin_sessions`), y el cambio cierra antes de emitir la sesión nueva;
  - **el PIN ya no lleva límite por IP** (entrar con PIN, cambiarlo, pedir autorización): todas las tablets comparten
    la IP del restaurante; lo protegen los límites por persona y por dispositivo. §9 queda como estaba;
  - **la autorización respeta la pausa del dispositivo** y sus PIN equivocados **bloquean pero nunca deshabilitan** el
    PIN del administrador (quien escribe es otra persona); pasados 10, queda en el bloqueo máximo de 80 minutos;
  - **el vencimiento de una autorización se calcula al leer** (AU5 y AU7): una concedida sin usar a los 2 minutos sale
    como `expired`;
  - **`auth.set_pin` revisa en la base** que la persona tenga una asignación activa en esa empresa;
  - el token se marcaba usado en su propia transacción; desde la 1.5.2, en la de la acción, como pide AU6 (P-074,
    [ADR-0035](0035-estados-del-pedido-pagos-y-bitacora.md)).

### Cómo quedó en la sesión 1.3.4 (invitaciones, CU-040)

- **El enlace lleva el token en el fragmento**: `<UMAMI_WEB_URL>/invitacion#umi_…`. El navegador no manda lo que va
  después de `#` al servidor web ni en `Referer`, así que el token solo viaja a la API cuando la pantalla lo usa.
  `UMAMI_WEB_URL` es obligatoria en producción (la API no arranca sin ella) y en desarrollo vale `https://localhost:5180`.
- **Invitar otra vez reemplaza**: una invitación nueva al mismo correo (sin importar mayúsculas) en la misma sucursal
  marca las pendientes anteriores con `superseded_at`, para que el enlace equivocado deje de servir. Es una columna
  propia y no un `expires_at` adelantado: así el registro dice qué pasó.
- **Por el token solo se averigua la empresa** (`auth.invitation_company`, `SECURITY DEFINER`); lo demás se lee y se
  escribe como `umami_app` con la empresa declarada y RLS, como cualquier tabla de negocio (migración `00012`).
- **Aceptar es una sola transacción**: crear la cuenta (si es nueva) y su contraseña, tomar la invitación con un
  `UPDATE` que solo la toma si sigue pendiente y vigente, crear o reactivar la asignación y dejar **exactamente** los
  roles de la invitación. Dos aceptaciones al mismo tiempo: una gana y la otra recibe `404`.
- **Las respuestas al aceptar** siguen §3 y §4: «Crear mi contraseña» con un correo que ya existe responde
  `401 INVALID_CREDENTIALS` y calcula el hash igual (mismo tiempo); con sesión de otra persona o de PIN, `403`; con
  sesión y además nombre o contraseña, `400`. Aceptar con sesión emite una sesión nueva en la empresa que invita (con
  el mismo vencimiento) y cierra la anterior (`company_changed`), como elegir empresa.
- **El log de errores guarda el patrón de la ruta** (`/v1/invitations/{token}`), no la ruta real: la real llevaba el
  token. Las rutas no llevan `Idempotency-Key` porque la respuesta trae un secreto.
- **Registro de accesos**: `invitation_created` (quien invita) e `invitation_accepted` (quien acepta).
- **Falta**: la pantalla para invitar (P-082) y el envío por correo (P-063). La que abre el enlace ya existe
  (`/invitacion` de `apps/web`, 1.3.4, ADR-0027).

## Alternativas consideradas

**Sesiones**

| Opción | A favor | En contra |
|---|---|---|
| **Token opaco y sesión en PostgreSQL (elegida)** | Se revoca al instante (cerrar en todos lados, dar de baja); los permisos se leen frescos; sin llaves de firma que rotar | Una lectura a la base por petición (por llave única: barata para este tamaño) |
| Tokens firmados (JWT o PASETO) sin estado | No consultan la base para validar | No se pueden revocar antes de que venzan sin una lista negra, que vuelve a ser una consulta; los roles copiados al token quedan viejos; hay que rotar las llaves de firma |
| Token firmado de vida corta con *refresh token* en la base | Pocas consultas | Dos tokens, dos caducidades y la renovación en cada app; más complejo sin ganancia real con un solo servidor |

**Contraseñas**

| Opción | A favor | En contra |
|---|---|---|
| **argon2id con `x/crypto/argon2` (elegida)** | Primera recomendación de OWASP; lo mantiene el equipo de Go | Dependencia nueva (oficial de Go); consume memoria (con semáforo) |
| bcrypt (`x/crypto/bcrypt`) | Muy probado y fácil de usar | OWASP lo deja solo para sistemas viejos; corta la contraseña en 72 bytes |
| scrypt o PBKDF2 | En `x/crypto` o en la librería estándar | OWASP los recomienda solo si argon2id no está disponible o se exige FIPS |

**Librería contra código propio**

| Opción | A favor | En contra |
|---|---|---|
| **Código propio sobre la librería estándar y `x/crypto` (elegida)** | Poco código y todo visible; se integra con RLS, con los mensajes en español y con el PIN por dispositivo; cero costo | Lo escribimos y lo probamos nosotros (con OWASP y NIST como lista de revisión) |
| Librería de sesiones (`alexedwards/scs`, `gorilla/sessions`) | Sesiones listas | No resuelve contraseña, PIN, dispositivos ni autorizaciones; otra dependencia para la parte más fácil |
| Servicio externo (Auth0, Clerk, Supabase Auth, Keycloak) | Recuperar contraseña, segundo factor y correo resueltos | Costo por usuario o un servidor más que operar; no modela el PIN en un dispositivo compartido ni la autorización del administrador; datos personales con un tercero |

**Buscar a la persona antes de saber la empresa**

| Opción | A favor | En contra |
|---|---|---|
| **Funciones `SECURITY DEFINER` en un esquema `auth` (elegida)** | Cada una hace una sola cosa y se revisa sola; un solo pool de conexiones; la API sigue sin poder leer la tabla | Cada búsqueda nueva necesita su función (con su prueba) |
| Un rol `umami_auth` con sus propias políticas y un segundo pool | Consultas normales de sqlc | Dos cadenas de conexión; ese rol ve tablas completas; un error de Go con el pool equivocado expone más |
| Quitar RLS de `users` | Lo más simple | Deshace la decisión de la 1.1.2 (opción A de Benjamín): una empresa podría leer a las personas de otra |

**PIN en el dispositivo**

| Opción | A favor | En contra |
|---|---|---|
| **Elegir el nombre y después el PIN (elegida)** | El PIN no tiene que ser único; no revela el de otro; el bloqueo es por persona | Un toque más |
| Solo el PIN identifica a la persona | Más rápido | Los PIN tendrían que ser únicos en la sucursal: al rechazar uno repetido se revela el de un compañero; con 4 dígitos, un PIN al azar acierta a alguien |

**Web y escritorio**

| Opción | A favor | En contra |
|---|---|---|
| **Cookie `__Host-` HttpOnly SameSite=Strict (elegida)** | JavaScript no la puede leer (un XSS no se lleva la sesión); el navegador la manda solo | Exige el mismo origen para la app y la API y protección CSRF |
| Token en `localStorage` con `Authorization` | Sin CSRF; la app y la API pueden estar en orígenes distintos | Un XSS se lleva el token; OWASP y NIST lo desaconsejan |

**CSRF**

| Opción | A favor | En contra |
|---|---|---|
| **`CrossOriginProtection` + `SameSite=Strict` + solo JSON (elegida)** | Viene en la librería estándar; sin estado; nada que mandar desde cada pantalla | Un navegador de antes de 2020 sin `Sec-Fetch-Site` ni `Origin` pasaría (no los hay en la operación; `SameSite` sigue protegiendo) |
| Token sincronizador (o *double submit* firmado) | Lo que más citan OWASP y NIST | Hay que guardarlo, mandarlo en cada petición y rotarlo; no agrega protección real sobre la elegida para esta API |

**Autorización del administrador**

| Opción | A favor | En contra |
|---|---|---|
| **Token de un solo uso emitido por `/approvals` (elegida)** | Un solo endpoint que valida el PIN; cada acción delicada solo revisa el encabezado; queda registro de quién pidió y quién autorizó | Una petición más |
| Mandar el PIN del administrador en cada endpoint delicado | Una sola petición | El PIN viaja a muchos endpoints y cada uno tendría que validarlo y bloquearlo |

**Boleto del WebSocket**

| Opción | A favor | En contra |
|---|---|---|
| **Boleto de un solo uso por REST (elegida)** | Lo que el navegador permite; si un proxy registra la URL, el boleto ya no sirve | Una petición antes de conectar |
| La cookie en el *upgrade* | Sin petición previa | No sirve para Expo ni para el cliente del seguimiento; el *upgrade* también necesitaría protección CSRF (*cross-site WebSocket hijacking*) |

## Consecuencias

- **Positivas:**
  - una sola forma de sesión para todas las apps, revocable al momento;
  - RLS sigue intacto: la API nunca lee credenciales ni sesiones directamente;
  - una sola dependencia nueva, oficial de Go;
  - el PIN y la autorización del administrador quedan modelados como el restaurante trabaja (CU-023 y CU-024).
- **Negativas / costos:**
  - la autenticación es código nuestro: se prueba con tablas de casos contra estas reglas y se revisa con OWASP antes
    de producción;
  - una lectura a PostgreSQL por petición;
  - la API y `apps/web` deben servirse desde el mismo origen;
  - mientras no haya envío de correo, recuperar la contraseña, cambiar el correo e invitar dependen del
    superadministrador o de un enlace que se manda a mano.
- **Qué tendríamos que hacer para revertirla:**
  - pasar a tokens firmados: cambiar el *middleware* y la emisión, sin tocar el contrato (el token es opaco para las
    apps);
  - pasar a un servicio externo: migrar las cuentas con contraseña (los hashes argon2id en formato PHC se pueden
    importar en la mayoría) y rehacer los endpoints de `/v1/auth`.

## Qué cambia en el resto del proyecto

- **Contrato (esta sesión, con `/cambiar-contrato`):** esquemas `cookieAuth`, `bearerAuth` y `deviceAuth`; rutas de
  `/v1/auth`, del emparejamiento y el PIN, de `/approvals` y de los boletos; errores nuevos.
- **`asyncapi.yaml`:** el boleto apunta a su endpoint; eventos `approval.requested` y `approval.granted`.
- **1.2.2:**
  - migraciones (`user_credentials`, `sessions`, `login_attempts`, `auth_events` y el esquema `auth`);
  - el *middleware*, el inicio de sesión, `x/crypto` en `go.mod` y `cmd/admin`;
  - la medición de argon2id en desarrollo (en el VPS, en la 1.6.1).
- **1.2.3:** emparejamiento, PIN, bloqueo, permisos por ruta y `approvals` en modo `local` (el `remote`,
  en el sprint 2.2).
- **1.3.4:** las invitaciones (P-073).
- **1.5.1:** los boletos del WebSocket y `session_ended`.
- **ADR-0011:** nota sobre el esquema `auth` como la única puerta antes de declarar la empresa.
- **ADR-0017 y `stack.md`:** `golang.org/x/crypto` v0.59.0 (2026-11-11).

## Fuentes (consultadas el 2026-12-02)

- OWASP, [Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html):
  argon2id m=19 MiB, t=2, p=1; bcrypt solo para sistemas viejos y limitado a 72 bytes; *pepper* opcional.
- OWASP, [Session Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html):
  ≥ 64 bits de entropía (≥ 128 si es propio); un hash rápido basta para tokens al azar; `Secure`, `HttpOnly`,
  `SameSite=Strict` preferido y prefijo `__Host-`; renovar al cambiar de privilegios; nada en `localStorage`.
- OWASP, [Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html):
  mensajes genéricos, mismo tiempo de respuesta, contadores por cuenta, contraseña máxima de al menos 64 caracteres,
  pedir la credencial actual para cambiar la contraseña o el correo.
- OWASP, [Cross-Site Request Forgery Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html):
  Fetch Metadata con verificación de origen como respaldo para navegadores modernos; `SameSite` como defensa adicional.
- NIST, [SP 800-63B-4](https://pages.nist.gov/800-63-4/sp800-63b.html) (y sus secciones de
  [sesiones](https://pages.nist.gov/800-63-4/sp800-63b/session/) y
  [autenticadores](https://pages.nist.gov/800-63-4/sp800-63b/authenticators/)): contraseña de un solo factor ≥ 15
  caracteres; ≤ 100 intentos fallidos por autenticador; PIN de activación ≥ 4 (se recomiendan 6) y ≤ 10 intentos; AAL2
  con ≤ 1 h de inactividad y ≤ 24 h en total; cookies `__Host-`, `HttpOnly` y `SameSite`.
- Go: `go doc net/http.CrossOriginProtection` y un programa de prueba en Go 1.27.4;
  [`golang.org/x/crypto/argon2`](https://pkg.go.dev/golang.org/x/crypto/argon2) (v0.59.0, publicada el 2026-11-11).
