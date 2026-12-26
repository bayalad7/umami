# Arquitectura: cómo encajan web, escritorio, móvil y API

La pregunta de diseño es: *si hoy sale la app de escritorio y mañana hace falta la móvil o la web, ¿cómo se agrega
sin rehacer nada?* La respuesta son **tres capas compartidas** y **apps delgadas** encima.

```text
                 ┌──────────────────────── contracts/ ────────────────────────┐
                 │  openapi.yaml (REST) · asyncapi.yaml (eventos) · examples/ │
                 └───────────────┬───────────────────────────┬────────────────┘
                     genera      │                           │  valida
                                 ▼                           ▼
   ┌──────────── packages/ (TypeScript) ────────────┐   ┌──────── backend/ (Go) ─────────┐
   │ api-client  tipos y cliente HTTP + WebSocket   │   │ httpapi   REST                  │
   │ domain      dinero, vista previa de precio,    │   │ realtime  WebSocket             │
   │             estados, formatos (sin pantalla)   │   │ dominios  catalog, ordering,    │
   │ ui          tokens, componentes, logo, íconos  │   │           kitchen, billing,     │
   └───────┬───────────────┬───────────────┬────────┘   │           delivery, invoicing,  │
           │               │               │            │           channels, inventory   │
           ▼               ▼               ▼            │ store     PostgreSQL (único)    │
   ┌─────────────┐  ┌─────────────┐  ┌─────────────┐    │ jobs      River                 │
   │ apps/web    │  │ apps/pedidos│  │ apps/mobile │    └───────────────┬─────────────────┘
   │ personal    │  │ clientes    │  │ Expo        │                    │
   │ (PWA)       │  │ (PWA)       │  │ cliente,    │                    ▼
   └──────┬──────┘  └─────────────┘  │ repartidor  │             ┌──────────────┐
          │ se envuelve              └─────────────┘             │ PostgreSQL   │
          ▼                                                      └──────────────┘
   ┌─────────────┐   lado nativo en Go: impresoras ESC/POS, cajón,
   │ apps/desktop│   y en el sprint 3.6 el «hub» local (mismo código del backend)
   │ Wails v3    │   para operar sin internet
   └─────────────┘

   Terceros ──► webhooks ──► backend/internal/channels (Rappi, Uber Eats, DiDi, WhatsApp, pasarela, PAC)
```

El diagrama de arriba es la **meta**. Lo que ya existe está en «Lo que existe hoy», más abajo.

## Reglas que hacen que escale

1. **Ninguna app habla con la base de datos ni con terceros.** Todo pasa por la API. Agregar una app nueva es
   consumir un contrato que ya existe.
2. **El contrato manda.** `packages/api-client` se genera de `contracts/`. Si la API cambia, la compilación de cada
   app afectada falla y lo dice.
3. **La lógica sin pantalla vive en `packages/domain`** (y su gemela autoritativa en Go). Formatear `$1 250.00`,
   calcular la vista previa de un platillo, saber qué botones mostrar en cada estado: se escribe una vez y la usan
   web, escritorio y móvil.
4. **Una interfaz del personal.** `apps/web` se adapta por rol y por tamaño de pantalla (celular del mesero,
   tablet, pantalla de cocina, computadora de caja). El escritorio no es otra interfaz: es `apps/web` con
   superpoderes nativos que se detectan en tiempo de ejecución (`if (desktop) imprimirDirecto() else window.print()`).
5. **El móvil comparte todo menos las pantallas.** React Native no usa HTML, así que `packages/ui` exporta los
   tokens también como objeto de TypeScript; los componentes móviles se ven iguales porque usan los mismos valores.
6. **El backend es un solo binario.** El mismo código corre en el VPS y, en la fase 3, dentro de la app de
   escritorio como servidor local del restaurante.

## Lo que existe hoy

Al terminar la sesión 1.3.5 existían el backend, la base de datos, los contratos, los paquetes de TypeScript y la
primera app: `apps/web`, con la entrada del personal (correo y contraseña, la tablet con PIN y las invitaciones), la
elección de empresa y sucursal, las guardas por rol ([ADR-0027](../adr/0027-apps-web-base.md)) y la administración del
menú: las secciones, el editor de productos con su tabla de precios y la vista previa del cliente, el historial con
«Restaurar», lo de cada sucursal y sus estaciones ([ADR-0028](../adr/0028-editor-de-menu-y-tabla-de-precios.md)). Las
áreas de caja, mesas, cocina y reparto todavía son avisos que se llenan en los sprints siguientes. Desde la 1.4.1 está
también `apps/pedidos`, la web de los clientes: la página de cada sucursal por su dirección pública, con la marca del
restaurante, sus secciones y el «precio desde» de cada producto ([ADR-0029](../adr/0029-pagina-de-pedidos-direccion-marca-y-prerender.md)).
Desde la 1.4.2, el cliente arma ahí cada platillo en una hoja (`?producto=<id>`) con el precio en vivo de
`@umami/domain`, y lo que agrega queda en un pedido con su barra (ADR-0029 §7, CU-042). Desde la 1.4.4, ese pedido se guarda en el
dispositivo y el cliente lo revisa, elige para cuándo lo quiere y lo envía ([ADR-0031](../adr/0031-carrito-y-envio-del-pedido.md), CU-043). Desde la 1.4.5, marca su domicilio en un mapa y ve
cuánto cuesta el envío ([ADR-0032](../adr/0032-mapa-y-distancia-del-envio.md), CU-044). Desde la 1.4.6, la confirmación trae la
cuenta para transferir y el botón de WhatsApp, y cada pedido se sigue en `/seguimiento/{enlace}`
([ADR-0033](../adr/0033-confirmacion-y-seguimiento-del-pedido.md), CU-003). Desde la 1.5.1, el servidor avisa por WebSocket en cuanto algo cambia, y el seguimiento lo usa
([ADR-0034](../adr/0034-tiempo-real-eventos-y-reconexion.md); «Tiempo real», abajo). Desde la 1.5.2, la API lleva un pedido desde que llega hasta que
se entrega y se cobra ([ADR-0035](../adr/0035-estados-del-pedido-pagos-y-bitacora.md); «Atender un pedido», abajo); su panel llega en la 1.5.3.
En desarrollo, la web de pedidos la sirve Vite; con `UMAMI_PEDIDOS_DIR`, la sirve la API ya compilada, con el título, las etiquetas `og:`
para WhatsApp y los datos dentro del HTML (`httpapi.PedidosApp`, fuera del contrato; ver «La página de pedidos» abajo).
Las flechas punteadas son relaciones indirectas: una interfaz, o una prueba que compara dos cosas.

```mermaid
flowchart TB
    subgraph contracts["contracts/"]
        OA["openapi.yaml 0.12.0<br/>78 operaciones, 75 implementadas"]
        AA["asyncapi.yaml 0.3.0<br/>canales y mensajes del WebSocket"]
        FX["fixtures/<br/>responses/, routes.json, channels.json<br/>y realtime-messages.json"]
        EX["examples/pricing<br/>109 casos de precio"]
        EXO["examples/ordering<br/>24 casos de horarios"]
        EXD["examples/delivery<br/>48 casos de envío"]
    end

    subgraph ts["packages/ (TypeScript)"]
        CFG["config<br/>tsconfig y ESLint compartidos"]
        APIC["api-client<br/>tipos generados, openapi-fetch<br/>y WebSocket que se reconecta"]
        DOM["domain<br/>dinero, vista previa de precio<br/>y tabla de precios del editor"]
        UI["ui<br/>Umami UI"]
    end

    subgraph backend["backend/ (un solo módulo de Go)"]
        subgraph cmd["cmd/"]
            API["api<br/>servidor HTTP :8090"]
            MIG["migrate<br/>roles y migraciones"]
            SEED["seed<br/>menú de El Machín"]
            ADMIN["admin<br/>reset-password"]
            SAMPLE["sampledata<br/>datos ficticios por escenas"]
        end
        subgraph internal["internal/"]
            HTTP["httpapi<br/>routeTable, middleware,<br/>problem+json"]
            AUTH["auth<br/>contraseña, sesiones, PIN,<br/>dispositivos, autorizaciones"]
            ID["identity<br/>roles y permisos"]
            CAT["catalog<br/>precio, precio desde, agotados,<br/>menú de la sucursal, validación y plan del editor"]
            SF["storefront<br/>dirección pública y marca"]
            ORD["ordering<br/>horarios, creación de la orden, sus estados<br/>y pagos, y lo que ve el cliente al seguirla"]
            DEL["delivery<br/>distancia, tarifario y lluvia"]
            RT["realtime<br/>conexiones, canales y reenvío"]
            EV["events<br/>tipos de evento y avisos"]
            IDEM["idempotency<br/>Idempotency-Key"]
            BDAY["businessday<br/>día de operación"]
            MONEY["money<br/>centavos e IVA"]
            TEXT["text<br/>nombres y descripciones limpios"]
            STORE["store<br/>pgx + sqlc, InCompany"]
        end
    end

    subgraph pg["PostgreSQL 19 (umami-db-1)"]
        PUB["esquema public<br/>55 tablas, RLS en las de negocio"]
        AUTHS["esquema auth<br/>34 funciones SECURITY DEFINER"]
    end

    API --> HTTP
    SAMPLE --> HTTP
    HTTP --> AUTH
    HTTP --> ID
    HTTP --> CAT
    HTTP --> IDEM
    HTTP --> BDAY
    HTTP --> TEXT
    HTTP --> SF
    API --> RT
    HTTP -->|"GET /v1/realtime"| RT
    RT --> AUTH
    RT --> ID
    RT --> EV
    ORD --> EV
    STORE --> EV
    RT -. "interfaces (eventos, avisos)" .-> STORE
    RT -. "pruebas guardan canales y mensajes" .-> FX
    SEED --> SF
    HTTP --> ORD
    SEED --> ORD
    HTTP --> DEL
    SEED --> DEL
    ORD --> DEL
    DEL --> BDAY
    ORD --> BDAY
    ORD --> CAT
    ORD -. "interfaz (Repository)" .-> STORE
    AUTH --> ID
    AUTH --> TEXT
    IDEM -. "interfaz" .-> STORE
    CAT -. "interfaz (MenuSource)" .-> STORE
    CAT --> MONEY
    AUTH -. "interfaces (repositorios)" .-> STORE
    SEED --> STORE
    ADMIN --> AUTH
    MIG --> PUB
    STORE -->|"rol umami_app"| PUB
    STORE -->|"rol umami_app"| AUTHS
    AUTHS -->|"corre como umami_owner"| PUB
    HTTP -. "pruebas guardan respuestas reales" .-> FX
    FX -. "check-responses y check-routes" .-> OA
    CAT -. "pasa los mismos casos" .-> EX
    ORD -. "pasa los mismos casos" .-> EXO
    DEL -. "pasa los mismos casos" .-> EXD
    OA -->|"openapi-typescript"| APIC
    AA -->|"openapi-typescript"| APIC
    FX -. "check-examples y check-consistency" .-> AA
    DOM -->|"tipos del contrato"| APIC
    DOM -. "pasa los mismos casos" .-> EX
    UI -->|"formatMoney y parseMoney"| DOM
    CFG -. "heredan" .-> UI

    subgraph apps["apps/"]
        WEB["web<br/>entrada, tablet con PIN, invitación,<br/>empresa, sucursal, guardas por rol<br/>y administración del menú"]
        PED["pedidos<br/>página de cada sucursal por su dirección:<br/>marca, secciones, precio desde,<br/>hoja del platillo, carrito, envío<br/>y mapa del domicilio"]
    end
    MAPA["OpenFreeMap (externo)<br/>mapas de OpenStreetMap"]

    WEB --> APIC
    WEB --> UI
    WEB -->|"tabla de precios, vista previa<br/>y resumen de cambios"| DOM
    WEB -->|"HTTPS :5180, proxy /v1<br/>(mismo origen)"| HTTP
    PED --> APIC
    PED -->|"solo al abrir el mapa<br/>(MapLibre, VITE_MAP_STYLE_URL)"| MAPA
    PED -->|"restaurantTheme"| UI
    PED -->|"desarrollo: HTTPS :5181, proxy /v1<br/>(GET /v1/storefronts/…)"| HTTP
    HTTP -->|"UMAMI_PEDIDOS_DIR: sirve dist/<br/>en /{slug} con og: y los datos,<br/>y en /seguimiento/{enlace}"| PED
```

Reglas que el diagrama muestra:

- **Los dominios no hablan con PostgreSQL.** `auth` y `catalog` declaran interfaces (por ejemplo `DeviceRepository`) y
  `store` las cumple; `httpapi` traduce HTTP y no tiene lógica de negocio.
- **Dos roles de base de datos.** La API se conecta como `umami_app`, que no es dueño de nada y vive bajo RLS forzado;
  las migraciones corren como `umami_owner` (ADR-0011).
- **Antes de saber la empresa** (iniciar sesión, reconocer un token) la API solo puede llamar funciones del esquema
  `auth`; ese esquema no tiene tablas (ADR-0026).

## La página de pedidos: un enlace, una página completa

El restaurante comparte `https://…/la-ola-centro`. Quien lo abre puede ser WhatsApp (que no ejecuta JavaScript y solo
lee el `<head>` para la vista previa) o el celular de un cliente con señal mala. Por eso la API no manda una página
vacía que después pide el menú: con `UMAMI_PEDIDOS_DIR`, toma el `index.html` que compiló Vite y le agrega lo de cada
sucursal (ADR-0029 §4): las etiquetas para WhatsApp, los datos y **la primera vista**, el encabezado y los productos
ya escritos en HTML con las mismas clases que `StorefrontPage` (`storefront_page.tmpl`). Así el menú se ve antes de que
llegue el JavaScript (P-095: de 2.02 s a 1.30 s en 4G lenta). React no la hidrata: espera a que el router tenga la
página y la vuelve a pintar igual. Que las dos vistas no se separen lo cuidan las páginas de `contracts/fixtures/pages/`
(Go las escribe y `apps/pedidos` las compara con lo que pinta React) y los casos compartidos del color
(`contracts/examples/brand-color/`). Implementado en la 1.4.1, tramo C; en producción, con la imagen de Docker de la
1.6.1 (P-093).

```mermaid
sequenceDiagram
    autonumber
    participant W as WhatsApp o navegador
    participant M as httpapi: mux
    participant P as PedidosApp (index.html partido al arrancar)
    participant S as store
    W->>M: GET /la-ola-centro
    Note over M: «GET /health» y «GET /v1/…» son más específicos<br/>y ganan. Una palabra reservada (favicon.ico) da 404 problem+json
    M->>S: FindStorefront + FindOpenBranch + LoadMenuOn (día de entrega)
    alt la dirección no existe
        M-->>W: 404 · página «No encontramos esta página» (noindex)
    else existe
        M->>P: título, og:, theme-color, la primera vista (el menú en HTML)<br/>y la respuesta de GET /v1/storefronts/{slug}
        P-->>M: HTML (todo escapado) con ETag
        M-->>W: 200 text/html, no-cache (304 si el ETag coincide)
    end
    W->>M: GET /assets/index-….js (y el CSS y la fuente)
    M-->>W: 200, immutable por un año (el nombre lleva la huella)
    Note over W: el menú ya se ve (≈1.3 s en 4G lenta) · al llegar el JavaScript,<br/>React lee los datos del script umami-storefront y vuelve a pintar lo mismo
```

Si la base falla al armar la página, la API la manda sin datos (200) y la página los pide a la API; si tampoco puede,
dice «No pudimos cargar el menú» con «Reintentar». Estas rutas no están en `routeTable` ni en el contrato: no son
operaciones de la API, sino páginas (`contracts/README.md`). Sus datos son los de `GET /v1/storefronts/{slug}`, y las
pruebas comprueban que coinciden.

## Un pedido en línea: una sola orden aunque se envíe dos veces

Quien pide en la web no tiene sesión y muchas veces tiene mala señal. La llave de idempotencia (`Idempotency-Key`) vive en
la orden y es única en la sucursal ([ADR-0030](../adr/0030-pedidos-en-linea-horarios-y-orden.md), CU-034). Implementado en
la API desde la 1.4.3 y en la pantalla desde la 1.4.4: guarda el envío antes de mandarlo y, sin respuesta, solo deja
repetir ese mismo, también después de recargar ([ADR-0031](../adr/0031-carrito-y-envio-del-pedido.md)). Desde la 1.4.6 lo repite
solo al volver la señal, y el enlace de seguimiento viaja en el mismo envío: el recorrido completo está en
[Autenticación](autenticacion.md#seguir-un-pedido-sin-cuenta-cu-003).

```mermaid
sequenceDiagram
    participant C as Celular del cliente
    participant H as httpapi
    participant O as ordering.Service
    participant P as PostgreSQL

    C->>H: POST …/orders con su llave y el total que vio
    H->>O: Place(pedido)
    O->>P: ¿ya hay una orden con esta llave?
    P-->>O: no
    O->>O: pausa, hora, forma de pago, artículos, envío y total
    O->>P: una transacción: folio, orden, artículos, opciones e impuestos
    P-->>H: orden OLA-20261225-001
    H--xC: 201, pero la respuesta se pierde
    C->>H: el mismo pedido con la misma llave
    H->>O: Place(pedido)
    O->>P: ¿ya hay una orden con esta llave?
    P-->>O: sí, OLA-20261225-001
    O-->>C: 201 con la misma orden (Idempotency-Replayed)
    Note over O,P: Si los dos envíos llegan a la vez, el índice único deja pasar a uno<br/>y el otro responde la orden del primero.
    Note over O,P: Antes de rechazar un pedido se busca la llave otra vez:<br/>el primer envío pudo terminar mientras tanto.
```

## Atender un pedido: todo o nada

Cada botón del panel es una petición. El servidor decide con el pedido **apartado** (`FOR UPDATE`) y guarda en una sola transacción lo que
cambió, quién lo hizo y el aviso ([ADR-0035](../adr/0035-estados-del-pedido-pagos-y-bitacora.md)). Implementado en la 1.5.2; el panel llega en la
1.5.3.

```mermaid
sequenceDiagram
    participant T as Pantalla del personal
    participant H as httpapi
    participant S as store.ApplyToOrder
    participant O as ordering.Progress
    participant P as PostgreSQL

    T->>H: POST …/orders/{id}/cancel con su llave y el motivo
    H->>H: sesión, permiso en la sucursal, Idempotency-Key
    H->>S: ApplyToOrder
    S->>P: BEGIN, SELECT … FOR UPDATE
    Note over S,P: otra persona con el mismo pedido espera aquí
    S->>O: ¿qué autorización pide?
    alt pide una y no viene
        S->>P: ROLLBACK
        H-->>T: 403 AUTHORIZATION_REQUIRED (la llave no se gasta)
        T->>H: la misma petición con X-Approval-Token
    else ya no se puede
        S->>P: ROLLBACK
        H-->>T: 409 INVALID_STATE_TRANSITION
    else se puede
        S->>P: gasta la autorización
        S->>O: Apply, que devuelve cómo queda, sus pagos y sus eventos
        S->>P: pedido, artículos, entrega, pagos, bitácora y eventos
        S->>P: COMMIT
        H-->>T: 200, cómo quedó y qué sigue (available_actions)
    end
```

Las reglas están en `ordering` y no saben de HTTP ni de SQL: reciben cómo está el pedido y devuelven cómo queda. Por eso se prueban todas
sin base de datos.

## El costo del envío: el servidor lo calcula dos veces

El cliente marca su domicilio y ve cuánto cuesta antes de enviar. El servidor lo vuelve a calcular al crear la orden, porque
entre los dos momentos pudo encenderse la tarifa de lluvia o cambiar el tarifario
([ADR-0032](../adr/0032-mapa-y-distancia-del-envio.md), CU-044). Implementado en la 1.4.5; corregirlo después de recibido
el pedido (CU-033) llega en la 1.5.5.

```mermaid
sequenceDiagram
    participant C as Celular del cliente
    participant M as OpenFreeMap
    participant H as httpapi
    participant D as delivery y ordering

    opt abre el mapa
        C->>M: mapas de la zona (ve su IP, no su nombre ni su pedido)
    end
    C->>H: POST …/delivery-quotes con el punto y el día
    H->>D: línea recta × factor de calles, kilómetros cobrados y tarifa
    D-->>C: 6 km, $50.00 (o por confirmar, con el motivo)
    Note over C: ve el total con envío y toca «Enviar pedido»
    C->>H: POST …/orders con el punto y el envío que vio
    H->>D: vuelve a calcular con la tarifa de ahora
    alt el envío es el mismo
        D-->>C: 201, la orden guarda punto, distancia, kilómetros y tarifa
    else cambió
        D-->>C: DELIVERY_FEE_CHANGED con el nuevo, sin crear la orden
        Note over C: ve los dos costos y decide si lo acepta
    end
```

## Cómo atraviesa una petición el backend

Ejemplo: una tablet registra un dispositivo nuevo (`POST /v1/branches/{branch_id}/devices`, permiso `ManageDevices`).

```mermaid
sequenceDiagram
    autonumber
    participant C as App (cookie o Bearer)
    participant MW as httpapi: middleware
    participant H as httpapi: handler
    participant D as auth: DeviceService
    participant S as store
    participant DB as PostgreSQL

    C->>MW: POST /v1/branches/{id}/devices
    Note over MW: X-Request-Id · recover · CrossOriginProtection (CSRF)
    MW->>S: requireSession: auth.session_by_token(huella)
    S->>DB: función de auth (umami_owner)
    DB-->>MW: sesión, empresa, dispositivo, must_change_pin
    Note over MW: requireCompany: ¿eligió empresa?<br/>PIN temporal → 403 PIN_CHANGE_REQUIRED
    MW->>S: requirePermission: LoadAccess(empresa, persona)
    S->>DB: BEGIN · SET LOCAL app.company_id · memberships
    DB-->>MW: roles por sucursal
    Note over MW: no trabaja ahí → 404 · sin permiso → 403<br/>sesión pin de otra sucursal → 404
    MW->>H: pasa
    H->>H: lee y valida el JSON (límite de tamaño)
    H->>D: CreateDevice(actor, sucursal, nombre, tipo)
    D->>S: CreateDevice y CreatePairingCode
    S->>DB: InCompany: INSERT bajo RLS
    DB-->>S: fila
    S-->>D: dispositivo
    D-->>H: dispositivo y código (una sola vez)
    H-->>C: 201 JSON · o problem+json con su ErrorCode
```

El orden del middleware lo arma `wrap` en `routes.go` a partir de lo que declara cada fila de `routeTable`: límite por
IP (solo las rutas que revisan una contraseña o un código), sesión, empresa, permiso (en la sucursal de la ruta, o en
todas las de la persona si la ruta es de la empresa: `AllBranches`) y, desde la 1.3.2, la **idempotencia** de las
escrituras que la declaran (`Idempotent`). La idempotencia va lo más adentro a propósito: una petición sin permiso no
deja llave guardada.

```mermaid
flowchart LR
    R["Escritura con<br/>Idempotency-Key"] --> K{"¿Llave válida?"}
    K -->|"falta o mal formada"| E400["400"]
    K -->|sí| C{"Tomar la llave<br/>(huella del cuerpo)"}
    C -->|"la tomó"| H["Handler"]
    H -->|"2xx y 4xx, menos 403"| G["Guardar respuesta"]
    H -->|"403 o 5xx"| F["Marcar fallida<br/>(el reintento corre)"]
    C -->|"misma huella, terminada"| RP["Repetir respuesta<br/>Idempotency-Replayed: true"]
    C -->|"misma huella, en curso"| E409["409 + Retry-After"]
    C -->|"otra huella"| E422["422 IDEMPOTENCY_KEY_REUSED"]
```

Detalle en [Permisos por rol](permisos.md) y [Autenticación](autenticacion.md).

## Cómo se comprueba que el backend cumple el contrato

```mermaid
flowchart LR
    A["Cambio en openapi.yaml<br/>(/cambiar-contrato)"] --> B["Fila en routeTable<br/>y handler en Go"]
    B --> C["Prueba de Go contra PostgreSQL<br/>guarda la respuesta real<br/>(go test -update)"]
    C --> D["contracts/fixtures/responses/*.json<br/>contracts/fixtures/routes.json"]
    D --> E["check-responses.mjs (Ajv)<br/>check-routes.mjs"]
    A --> E
    E --> F{"¿Coinciden?"}
    F -->|sí| G["CI en verde"]
    F -->|no| H["Falla: se corrige el contrato o el código"]
```

Las pruebas de Go también comparan cada respuesta con el contrato al correr (`checkContract`), así que una diferencia
se ve antes de llegar al CI (ADR-0024).

## Orden en que aparecen las apps

| Sprint | App | Por qué en ese orden |
|---|---|---|
| 1.3 | `apps/web` (administración del menú) | Sin menú no hay pedidos |
| 1.4 | `apps/pedidos` | Reemplaza a el-machin: valor inmediato para El Machín |
| 1.5 | `apps/web` (recepción de pedidos) | Quien recibe los pedidos en línea |
| 2.2–2.4 | `apps/web` (mesero, cocina, barra, caja) | Punto de venta completo |
| 2.5 | `apps/desktop` | Impresión y cajón en la caja |
| 3.4–3.5 | `apps/mobile` | Cliente frecuente y repartidor |

## Tiempo real

Una pantalla no pregunta «¿hay algo nuevo?» cada pocos segundos: el servidor le avisa. **Implementado en la 1.5.1**
([ADR-0034](../adr/0034-tiempo-real-eventos-y-reconexion.md)). Desde la 1.5.2 cada paso de un pedido, su pago y su entrega
tiene su evento (23 tipos). El panel que los usa y los avisos del menú llegan en la 1.5.3, y los de sala, cocina y caja, en la fase 2.

```mermaid
sequenceDiagram
    participant C as Celular del cliente
    participant A as API (httpapi, ordering, store)
    participant P as PostgreSQL
    participant R as realtime (Hub y feed)
    participant T as Pantalla del personal
    C->>A: manda su pedido
    A->>P: guarda la orden
    A->>P: último paso, toma el número 42 y guarda el evento
    A->>P: COMMIT
    P-->>R: NOTIFY umami_events (empresa, 42)
    A-->>C: 201, folio
    R->>P: eventos de la empresa después del 41
    P-->>R: evento 42
    R-->>T: order.received, seq 42
    T->>A: pide por la API lo que necesite mostrar
```

- **El evento se guarda en la misma transacción que el cambio.** Si algo falla, no queda ni el cambio ni el aviso.
- **El número se toma al final** y queda con candado hasta confirmar: por eso los números van en el orden en que se confirmaron
  los cambios y sin huecos.
- **`NOTIFY` solo despierta.** Los eventos se leen de la base, con RLS. Si un aviso se pierde, el siguiente latido los encuentra.
- **El evento dice qué cambió, no trae el pedido completo** ni datos del cliente.

### Reconectarse sin perder nada

```mermaid
sequenceDiagram
    participant T as Pantalla
    participant S as Servidor
    T->>S: POST /v1/realtime/tickets
    S-->>T: boleto, 30 segundos y un solo uso
    T->>S: GET /v1/realtime?ticket=…
    S-->>T: hello
    T->>S: subscribe, canales
    S-->>T: subscribed
    T->>S: pide el estado completo por la API
    S-->>T: evento 41
    Note over T,S: se corta el WiFi y ocurren el 42 y el 43
    T->>S: otro boleto y otra conexión
    T->>S: subscribe, canales y since_seq 41
    S-->>T: subscribed
    alt faltaron 1 000 o menos
        S-->>T: 42 y 43, marcados como reenviados
    else faltaron más
        S-->>T: resync_required
        T->>S: pide el estado completo por la API
    end
    S-->>T: lo nuevo, 44 en adelante
```

Todo esto lo hace `openRealtime` de `packages/api-client`: la app solo dice qué canales quiere, qué hacer con un evento y cómo pedir el
estado completo. Cada 25 segundos llega un latido; si pasan dos sin que llegue nada, la app da la conexión por muerta y vuelve a
empezar.

### Cómo está hecho por dentro

```mermaid
flowchart LR
    PG["PostgreSQL<br/>NOTIFY"] -->|"un aviso"| HUB["Hub<br/>uno por proceso"]
    HUB -->|"despierta"| F1["feed de La Ola<br/>una goroutine"]
    HUB -->|"despierta"| F2["feed de otra empresa"]
    F1 -->|"lee desde el último"| DB["domain_events"]
    F1 -->|"fila de 64"| C1["conexión: caja"]
    F1 -->|"fila de 64"| C2["conexión: panel de pedidos"]
    F1 -->|"solo estado y revisión"| C3["conexión: un cliente"]
```

- **Un `feed` por empresa** con alguien conectado. Una sola goroutine reparte todo lo suyo, y por eso el orden no se rompe.
- **Una pantalla lenta no detiene a las demás:** si su fila se llena, se desconecta y al volver pide lo que le falta.
- **Con dos servidores** funciona igual: PostgreSQL les avisa a los dos.

El [capítulo 07 de la guía de Go](../aprendizaje/go/07-goroutines-canales-y-select.md) lo explica con el código.

### Los canales

Quién entra a cada uno está en [Permisos](permisos.md#los-canales-del-tiempo-real). El cliente que sigue su pedido tiene el suyo,
`tracking.{enlace}`, y recibe solo el estado y la revisión: nunca el número de eventos de la empresa. Si su red no deja abrir un
WebSocket, la página pregunta cada 15 segundos (ADR-0033 §3).
