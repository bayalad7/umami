# CLAUDE.md — Memoria del proyecto Umami

Este archivo es el punto de partida de cada sesión de trabajo con Claude.
Léelo completo antes de escribir código. Mantenlo actualizado al final de cada sesión.

## Qué es el proyecto

**Umami** es un sistema de operación para restaurantes (punto de venta, pedidos en línea, cocina,
caja, reparto, facturación e integraciones), hecho para el mercado mexicano: precios en pesos, CFDI 4.0,
catálogos del SAT, WhatsApp como canal principal y soporte en español.

El primer cliente (piloto) es **Mariscos El Machín**, el restaurante de Benjamín. Umami reemplaza:

- la app provisional de pedidos en línea `bayalad7/el-machin` (HTML + PHP + archivos JSON), y
- el primer intento de POS `bayalad7/umami-antiguo` (Laravel + MariaDB en modo Oracle con stored procedures).

Lo aprendido de los dos está en `docs/src/analisis/`. Se conserva lo que funcionó (menú con modificadores y matriz
de precios, tarifario de envío por distancia, flujo por WhatsApp, modelos Mesa/Mostrador, cuentas divididas, turnos
y cortes, catálogos SAT) y se corrige lo que no (precio calculado dos veces, lógica en stored procedures,
llave primaria de pedidos que impide repetir un platillo, falta de modificadores).

Umami sale primero para un restaurante, pero está diseñado desde el día uno para **varias empresas y sucursales**
(se vende después como SaaS, fase 4).

### Quién usa Umami

| Rol | Clave | Dispositivo principal | Qué hace |
|---|---|---|---|
| Cliente | — | Celular (web `apps/pedidos`, después app `apps/mobile`) | Arma su pedido, elige recoger o domicilio, paga, sigue su pedido, pide factura |
| Mesero | `MES` | Tablet o celular (`apps/web`) | Abre órdenes, asigna mesas, captura platillos, entrega |
| Cocinero | `COC` | Pantalla de cocina (`apps/desktop` o `apps/web`) | Ve comandas de su estación, las prepara y las marca listas |
| Bartender | `BAR` | Pantalla de barra | Igual que cocina, para bebidas |
| Cajero | `CAJ` | Computadora con impresora y cajón (`apps/desktop`) | Turnos, cobros, mostrador, pedidos en línea y de plataformas, cortes |
| Repartidor | `REP` | Celular | Ve sus entregas, cobra, confirma la entrega |
| Administrador | `ADM` | Computadora (`apps/web`) | Menú, precios, personal, inventario, reportes, configuración de la sucursal |
| Superadministrador | `SUP` | Computadora | Empresas, sucursales y planes (SaaS) |

Modalidades de servicio: **comer aquí** (con mesero o en mostrador), **para recoger** y **a domicilio**.
Canales de entrada: sala, mostrador, web de pedidos, WhatsApp, teléfono y plataformas (Rappi, Uber Eats, DiDi Food).
El detalle vive en `docs/src/conceptos/operacion.md`.

## Stack (aceptado el 2026-11-27 en las sesiones 0.1.1 y 0.1.3; ver `docs/src/adr/`)

| Capa | Tecnología | ADR |
|---|---|---|
| Organización | Monorepo: Go workspace + pnpm + Turborepo | 0001 |
| Backend | Go, monolito modular (`backend/`): API, tiempo real y trabajos en un mismo binario | 0002 |
| Base de datos | PostgreSQL 19 con pgx y sqlc; migraciones versionadas con goose | 0003, 0025 |
| Lógica de negocio | En Go, con pruebas; la base de datos guarda e impone integridad, no tiene la lógica | 0004 |
| Contratos | API-first: OpenAPI 3.1 (`contracts/openapi.yaml`) y AsyncAPI 3 para eventos (`contracts/asyncapi.yaml`) | 0005 |
| Tiempo real y colas | WebSocket (`coder/websocket`) + `LISTEN/NOTIFY` de PostgreSQL; trabajos con River, versión fijada (sin Redis) | 0006 |
| Pantallas web | TypeScript + React + Vite + TanStack Router/Query: `apps/web` (personal) y `apps/pedidos` (clientes) | 0007 |
| Escritorio | Wails v3, estable desde 2026-10 (`apps/desktop`): envuelve `apps/web`; Go nativo para impresoras, cajón y modo sin conexión | 0008 |
| Móvil | React Native + Expo (`apps/mobile`): app del cliente y, después, del repartidor | 0009 |
| Sistema de diseño | Umami UI: Tailwind CSS v4 + React Aria Components + Lucide en `packages/ui` (`@umami/ui`) | 0010 |
| Multiempresa | `company_id`/`branch_id` en cada tabla de negocio + Row Level Security forzado; la API usa un rol que no es dueño | 0011 |
| Dinero e impuestos | Centavos en enteros (`int64`), precios con IVA incluido y desglose al cobrar | 0012 |
| Identificadores | UUIDv7 (`uuid.NewV7()` de Go 1.27 y `uuidv7()` de PostgreSQL) + llaves de idempotencia | 0013 |
| Ramas, CI y versiones | `develop` diario, `main` solo versiones; GitHub Actions; repositorio público | 0014 |
| Contenedores y despliegue | Docker Compose: PostgreSQL sin contraseña en `127.0.0.1:5434` en desarrollo; API + Caddy (HTTPS) en un VPS | 0015 |
| Idioma y documentación | Código en inglés, documentación en español, mdBook en `docs/` | 0016 |
| Versiones | Última estable, fijada (Go 1.27, PostgreSQL 19, Node 26 LTS, React 19.3, Vite 8, Expo SDK 58…) | 0017 |
| Autenticación | Sesiones en PostgreSQL con token opaco; argon2id (`x/crypto`); cookie `__Host-` en web, Bearer en Expo; PIN en dispositivos emparejados | 0026 |
| Formato y revisión de TypeScript | Prettier (formato) + ESLint (revisión, desde el primer paquete) | 0018 |

Principio rector: **Go para todo el backend, TypeScript para todas las pantallas, un solo contrato entre los dos.**

Las versiones exactas de todo lo instalado (lenguajes, librerías, imágenes, herramientas y CI) están en
`docs/src/desarrollo/entorno/stack.md`.

Decisiones que se toman más adelante, con su propio ADR y con investigación (`/buscador`): PAC para CFDI (3.1),
pasarela y terminales de pago (3.2), integración con plataformas de reparto (3.3), mapas y distancias (1.4.5),
autenticación de clientes (1.2.1), impresión (2.5.1), modo sin conexión (3.6), observabilidad (3.7).

### Cómo escala a web, escritorio y móvil

- **Una sola API** (Go) atiende a todas las apps. Ninguna app habla con la base de datos.
- **Un solo contrato** (`contracts/`) genera los tipos y el cliente de TypeScript (`packages/api-client`) que usan
  todas las apps. Si cambia la API, cambia primero el contrato y el compilador avisa en cada app.
- **Una sola interfaz del personal** (`apps/web`): corre en el navegador, se instala en tablets como PWA y es la
  misma que envuelve el escritorio (`apps/desktop`). No se escribe una segunda interfaz para escritorio.
- **El móvil** (`apps/mobile`, Expo) reutiliza el cliente de la API, los tipos, la lógica sin pantalla
  (`packages/domain`) y los tokens de diseño; solo sus pantallas son propias.
- Detalle y diagrama en `docs/src/conceptos/arquitectura.md`.

## Reglas de documentación (Acuerdos OBLIGATORIOS)

1. **Idioma:** identificadores de código (variables, funciones, tipos, paquetes, archivos de código, tablas y
   columnas) en **inglés**. Comentarios, documentación, ADRs, bitácora, textos de la interfaz y mensajes al usuario
   en **español de México**. La equivalencia de términos vive en `docs/src/conceptos/glosario.md` y manda.
2. **Go muy explicado al inicio:** comentar casi cada línea del backend, explicando los conceptos de Go la primera
   vez que aparecen. Reducir el detalle de forma gradual; el nivel actual se registra en "Estado".
   Go se explica en términos de Go, sin comparar con otros lenguajes. Lo que se diga de Go tiene que ser cierto:
   si hay duda, se comprueba con un programa o una prueba antes de escribirlo.
3. **Nada se da por terminado sin documentar:** todo lo exportado lleva comentario de documentación (Go doc y
   TSDoc), con secciones "Cómo funciona" y "Por qué así" cuando aplique. En la base de datos, **cada tabla y cada
   columna lleva su `COMMENT ON` en español** (qué guarda, en qué unidad, a qué apunta y, si viene de un catálogo del
   SAT, de cuál); las tablas de catálogos del SAT no llevan el prefijo `sat_` (ADR-0023 §12 y §13).
4. **Cada decisión importante → un ADR** nuevo en `docs/src/adr/` (usar `plantilla.md`), enlazado en `SUMMARY.md`.
5. **Cada concepto grande → documento en `docs/src/conceptos/`**, con diagrama si ayuda.
6. **Operación antes que código:** cada flujo (cobrar, dividir cuenta, cancelar un platillo, recibir un pedido de
   Rappi…) se escribe primero como caso de uso en `docs/src/casos/` (`CU-NNN`) y se prueba contra ese caso.
7. **Pruebas como documentación:** nombres de prueba que describan el comportamiento
   (ej. `TestMixedSeafoodUsesMixtoPrice`), con comentario en español. Preferir pruebas de tabla.
8. **Bitácora y pendientes:** al cerrar cada sesión, agregar `docs/src/bitacora/AAAA-MM-DD-tema.md` (un archivo por
   tema, registrado en `bitacora/README.md` y en `SUMMARY.md`), actualizar `CHANGELOG.md` y la sección "Estado".
   **Todo lo que quede abierto va a `docs/src/pendientes.md`** (id `P-NNN`). Nada pendiente se queda solo en el chat.
9. **El contrato va primero:** cualquier cambio de la API empieza en `contracts/openapi.yaml`; cualquier evento en
   tiempo real, en `contracts/asyncapi.yaml`. Después el código.
10. **Nada específico de un cliente en el código ni en el modelo:** Mariscos El Machín es el piloto, no el molde. Lo
    propio de un negocio (menú, horarios, tarifas, umbrales, quién autoriza qué) es **configuración y datos** y su
    documentación vive en `docs/src/pilotos/`; los conceptos, los casos de uso y el modelo describen capacidades del
    producto. Todo cambio del modelo de datos o de las reglas de precio se prueba con **más de un catálogo** de ejemplo
    (`contracts/examples/pricing/`). Si algo de un negocio no cabe, se resuelve con configuración, con un tipo nuevo de
    condición o ajuste (con ADR) o se aplaza; nunca con un campo ni una excepción de ese negocio
    (`docs/src/conceptos/alta-de-un-negocio.md`).
11. **Los conceptos y sus diagramas siguen al código:** cada vez que se implementa una funcionalidad nueva o se cambia
    una existente, se revisa si hay que actualizar `docs/src/conceptos/` y sus diagramas (Mermaid): arquitectura y
    paquetes (`arquitectura.md`), recorrido de una petición, permisos (`permisos.md`), flujos y ciclos de vida
    (`autenticacion.md` y los que vengan), estados (`estados.md`), modelo de datos y «Qué existe hoy en la base»
    (`modelo-de-datos.md`), glosario y alta de un negocio. Si el flujo es nuevo y un diagrama lo explica mejor que el
    texto, se agrega uno. Cada documento distingue lo **implementado** de lo **diseñado** (con la sesión en que llega).
    `/cerrar-sesion` lo revisa.

## Reglas de Go para este proyecto

- Librería estándar primero; cada dependencia nueva necesita un ADR.
- Monolito modular: cada dominio es un paquete en `backend/internal/` (`catalog`, `ordering`, `kitchen`,
  `billing`, `delivery`, `invoicing`, `channels`, `inventory`…). Un dominio no importa el `store` de otro:
  se comunican por interfaces o por eventos.
- Solo `internal/store` habla con PostgreSQL. Los dominios no importan HTTP; `internal/httpapi` traduce.
- **Cada migración regenera el espejo del esquema en el mismo commit:** `backend/internal/store/schema/schema.sql` y la
  sección «El esquema actual (generado)» de `docs/src/desarrollo/entorno/base-de-datos.md`, con
  `go test ./backend/internal/store -run TestSchemaSnapshot -update`. Ninguno de los dos se edita a mano; el CI falla si
  no coinciden con la base. Las migraciones dicen cómo se llegó; el espejo, cómo está hoy.
- **Toda consulta lleva la empresa y la sucursal** (ADR-0011). Una prueba de separación de datos por cada consulta nueva.
- **Dinero en centavos `int64`**, nunca `float64` (ADR-0012). Los precios se calculan solo en el servidor;
  las apps muestran una vista previa que se comprueba con los mismos casos de `contracts/examples/pricing/`.
- Los errores siempre se revisan; nunca se ignoran con `_` sin comentario. Nada de `panic` en la lógica.
- Configuración solo por variables de entorno.
- Antes de dar algo por terminado: `gofmt -l backend` vacío, `go vet ./backend/...` y `scripts/servicios/probar-go.sh`
  sin errores (`go test` solo, sin `UMAMI_TEST_DATABASE_URL`, se salta las pruebas de base de datos).

## Reglas de TypeScript para este proyecto

- `strict` siempre. Nada de `any` sin comentario que explique por qué.
- Las apps solo hablan con la API por `packages/api-client` (generado del contrato). Nada de `fetch` suelto.
- Estado del servidor con TanStack Query; estado local mínimo. Las pantallas no calculan precios ni impuestos
  por su cuenta: usan `packages/domain`, probado contra los mismos casos que el backend.
- Antes de dar algo por terminado: `pnpm lint`, `pnpm test` y `pnpm build` sin errores en lo que se tocó.

## Reglas de Docker (OBLIGATORIAS — el disco duro puede llenarse rápido)

**El contenedor oficial se queda.** `umami-db-1` (proyecto `umami`, volumen `umami_db-data`, imagen
`postgres:19.0`) es el PostgreSQL de desarrollo **y el de todas las pruebas**: no se apaga con `down -v`, no se
borra su volumen ni su imagen (decisión de Benjamín, 2026-11-29: crear y borrar contenedores en cada prueba gasta
disco y descargas). Las pruebas de Go no crean nada en Docker: cada prueba crea su propia base `umami_test_…` dentro
de ese contenedor y la borra al terminar (`storetest`, `scripts/servicios/probar-go.sh`); la base `umami` no se toca.
Para **ver** qué guarda Umami, los datos ficticios se cargan a propósito en `umami` con
`scripts/servicios/datos-ficticios.sh` (decisión de Benjamín, 2026-12-02): empresas y personal inventados, nunca reales.

Lo que **sí** se crea aparte para probar (otro contenedor, una imagen construida, un volumen o una red) **se elimina al
terminar la prueba**, pase o falle:

1. Antes de probar: `docker system df` y `docker image ls`, para no borrar recursos ajenos.
2. Solo se usa un proyecto aparte (`-p umami-test`) cuando la prueba cambiaría el contenedor oficial: probar
   `docker-compose.yml`, el `Dockerfile` o los scripts de `scripts/servicios/` que crean o borran contenedores. Para
   todo lo demás, el contenedor oficial.
3. Al terminar una prueba aparte: `docker compose -p umami-test --profile api down -v --remove-orphans` y las
   imágenes construidas para la prueba con `docker image rm <imagen>`. **No** se usa `--rmi all` si la imagen es
   `postgres:19.0`, porque la usa el contenedor oficial. Confirmar con `docker system df`; que no quede ninguna base
   `umami_test_…` en el contenedor oficial (si una prueba se interrumpió, se borran por nombre, ver
   `desarrollo/entorno/base-de-datos.md`).
   **Caché de build:** `docker builder prune -f` borra la caché de **todos** los proyectos. Solo se corre si antes
   de la prueba no había caché de otros proyectos; si la había, se reporta cuánto creció y se pregunta.
4. Reportar qué se creó, qué se eliminó y cuánto espacio se liberó.
5. Nunca usar `docker system prune -a --volumes` ni borrar recursos que no se crearon en la sesión sin preguntar.
   Eso incluye el contenedor oficial `umami-db-1` y su volumen: borrarlos pierde los datos de desarrollo.

## Reglas de diseño (ver ADR-0010 y `docs/src/ux/sistema-diseno.md`) — OBLIGATORIO

Todas las pantallas (web, escritorio y móvil) usan el sistema de diseño **Umami UI** de `packages/ui` (`@umami/ui`).
El sistema se construye en el sprint 0.2; hasta entonces estas reglas son la meta.

- **Fuente única de verdad:** `packages/ui/src/styles/tokens.css`. Un valor se cambia ahí, nunca en una pantalla.
- **Nada escrito a mano:** ningún color hex, tamaño de letra, radio ni sombra en una pantalla; solo tokens.
- **Colores por función:** superficies, tinta y un acento; los **estados de operación** (pendiente, en preparación,
  listo, entregado, cancelado, retrasado) tienen su token, nunca se comunican solo con color (texto + ícono).
- **Pensado para el uso real:** botones táctiles de al menos 48 px en pantallas del personal, contraste alto en
  cocina, números grandes y tabulares en caja, todo usable con una mano en el celular del cliente.
- **Componentes solo de presentación:** `@umami/ui` no importa la API ni estado global.
- **Voz:** español de México, directo y cálido; botones con verbo + objeto («Enviar a cocina», «Cobrar $1 250.00»).

## Datos reales (OBLIGATORIO)

- Los datos reales (clientes, teléfonos, domicilios, pedidos, ventas, datos fiscales, menús exportados) viven en
  `docs/datos/`, que **no se sube a git**.
- Lo que sí se sube (casos, fixtures, semillas, ejemplos, pruebas) va **anonimizado**: sin nombres, teléfonos,
  domicilios, RFC ni folios reales. El menú de El Machín sí se puede usar como semilla (es público).
- Nunca copiar un archivo de `docs/datos/` fuera de esa carpeta tal cual.
- Secretos (llaves del PAC, certificados CSD, tokens de plataformas y pasarelas) solo en `.env` o en el gestor
  de secretos del servidor. Nunca en el repo, nunca en un log.

## Datos ficticios (OBLIGATORIO)

- Para **ver** qué guarda Umami, los datos ficticios se cargan en la base de desarrollo `umami` con
  `scripts/servicios/datos-ficticios.sh` (`backend/cmd/sampledata`). Guía: `docs/src/desarrollo/entorno/datos-ficticios.md`.
- **Cada sesión que agrega un flujo agrega su escena** a `cmd/sampledata`: por la API (nunca con inserts directos),
  sobre el mismo mundo ficticio, con el código esperado de cada paso, su resumen de tablas, su prueba en
  `cmd/sampledata/main_test.go` y su fila en la guía. `/cerrar-sesion` lo revisa.
- Todo inventado y reconocible: correos `.example`, `(ficticia …)` en el nombre de la empresa, RFC genérico o de
  prueba del SAT; nunca datos de `docs/datos/`. Nunca en producción.

## Ramas (ver ADR-0014) — OBLIGATORIO

- **El repositorio es público:** nada sensible entra nunca (ver «Datos reales»). Secretos del CI solo en los
  *secrets* de GitHub.

- **Todo se trabaja directo en `develop`.** No se crean ramas de trabajo ni pull requests.
- **`main` solo recibe versiones oficiales:** se une `develop` a `main` y se etiqueta `vX.Y.Z`.
- Si un prompt, skill o documento menciona crear una rama o un pull request, esta sección manda.

## Plan de trabajo

El plan completo vive en `docs/src/plan.md`: fases, sprints, criterios de terminado y el modelo sugerido para cada
paso. Antes de empezar un sprint, léelo y confirma con Benjamín en qué sprint estamos.
**No se pasa de fase sin cumplir su criterio de terminado.**

## Cómo se trabaja con Claude Code

- Cada sesión tiene su prompt en `docs/src/prompts.md`, identificado por número (`0.1.2`).
- Skills del proyecto (`.claude/skills/`): `/iniciar-sesion`, `/sesion <número>`, `/revisar`, `/cerrar-sesion`,
  `/cerrar-sprint <sprint>`, `/explicar <algo>`, `/nuevo-adr <título>`, `/cambiar-contrato <cambio>` y
  `/buscador <tema>` (lanza el agente `.claude/agents/investigador-restaurantero.md`: investiga con fuentes
  SAT/CFDI, plataformas de reparto, pasarelas y hardware de punto de venta; no escribe archivos).
  Guía completa en `docs/src/desarrollo/flujo/claude-code.md`.
- Siempre se propone un plan y se espera la aprobación de Benjamín antes de escribir código.
- Claude nunca hace commit ni push: propone el mensaje y Benjamín los ejecuta.
- **Artifacts de claude.ai solo cuando sea muy importante que algo quede guardado o publicado** (por ejemplo, el
  Design System oficial «Umami UI»). Para revisar pantallas, propuestas o documentos, basta con los archivos del repo,
  las capturas y el resumen en el chat; no se crean artifacts temporales «para ver». Si Claude cree que uno vale la
  pena, lo propone y espera el sí de Benjamín.
- Si cambias una sesión de `prompts.md`, conserva el formato de encabezado `### <número> — <título>`.

## Estructura

Lo que ya existe (sesión 1.5.2). Lo marcado con «(sprint X)» se crea en ese sprint (las carpetas vacías de apps y
paquetes ya están, para que el workspace las conozca).

```
go.work                  workspace de Go (une ./backend)
package.json             raíz de TypeScript: pnpm 12.23.0, Turbo y Prettier (ADR-0001, 0018)
pnpm-workspace.yaml      paquetes: apps/*, packages/* y contracts; scripts de instalación permitidos y la regla de peers de openapi-typescript
turbo.json               tareas lint, test y build
.prettierrc.json         formato de TypeScript, JSON, YAML y CSS (ADR-0018)
.nvmrc                   Node 26.13.1
.env.example             variables de desarrollo (copiar a .env; .env nunca se sube)
docker-compose.yml       proyecto "umami": db (PostgreSQL 19.0, 127.0.0.1:5434) y api (perfil api, 127.0.0.1:8090)
backend/                 Go — módulo github.com/bayalad7/umami/backend
  cmd/api/               servidor: API REST y WebSocket (después también trabajos), un binario
  cmd/migrate/           roles (bootstrap) y migraciones (up, down, status) con goose
  cmd/seed/              carga un catálogo de contracts/examples/pricing/ (el menú de El Machín) en la base; con --slug, --logo-url y --brand-color, también su página de pedidos; con --ordering, sus horarios de pedidos en línea; con --delivery y --origin, su tarifario de envío y su ubicación
  cmd/admin/             tareas del superadministrador en el servidor (reset-password)
  cmd/sampledata/        datos ficticios en la base de desarrollo por escenas (auth, devices, catalogo, invitaciones, pedidos, ordenes, envios, seguimiento, eventos, estados) y los flujos reales por HTTPS (datos-ficticios.sh)
  internal/platform/config/  configuración desde variables de entorno
  internal/httpapi/      rutas y respuestas HTTP (traduce; no tiene lógica de negocio): routeTable, problem+json, X-Request-Id, CSRF, permisos (de sucursal y de toda la empresa), Idempotency-Key; autenticación, dispositivos, autorizaciones, invitaciones, las 29 rutas del menú, los pedidos en línea (horarios, configuración y crear la orden, sin sesión), ver y atender los pedidos (lista, detalle y una ruta por acción: staff_orders.go), el envío (tarifario, tarifa de lluvia y cotización sin sesión), el seguimiento de un pedido por su enlace (/v1/tracking, sin sesión), los boletos y la conexión de tiempo real (/v1/realtime) y la página de pedidos (/v1/storefronts y, con UMAMI_PEDIDOS_DIR, el HTML de /{slug} con la primera vista escrita por Go en storefront_page.tmpl y el de /seguimiento/{enlace})
  internal/auth/         contraseñas (argon2id), tokens, sesiones, PIN, dispositivos, autorizaciones, invitaciones y boletos del WebSocket (ADR-0026); authtest/ para las pruebas
  internal/identity/     roles y permisos por sucursal (Permission, Access.Can y CanEverywhere)
  internal/catalog/      el menú: precio (Quote, OfferedOptions), agotados, validación, menú de la sucursal, plan del editor y el formato umami.menu/1; catalogfile/ lee los catálogos de ejemplo
  internal/money/        centavos e IVA incluido (ADR-0012); Format escribe «$1 250.00» igual que formatMoney
  internal/storefront/   la página de pedidos (ADR-0029): reglas de la dirección pública, el logo y el color, y ThemeFor (si el color del restaurante llena el encabezado o solo adorna)
  internal/ordering/     pedidos en línea (ADR-0030): qué días y horas se ofrecen y por qué falta un día (Config.Available), revisión de la configuración y creación de la orden sin duplicados (Service.Place); lo que ve el cliente al seguirla, cuándo vence su enlace y la cuenta para transferir (Tracking, ValidCLABE; ADR-0033); la máquina de estados del pedido, como tabla: qué se puede hacer, con qué permiso y autorización, y qué pagos, eventos y bitácora deja (transitions.go, Progress.Apply; ADR-0035)
  internal/delivery/     el envío a domicilio (ADR-0032): distancia en línea recta por factor de calles, kilómetros cobrados, precio del tarifario y tarifa de lluvia que se apaga sola
  internal/text/         limpia y revisa los nombres y descripciones que escribe una persona (CleanName, CleanText)
  internal/idempotency/  reglas de Idempotency-Key (ADR-0013): huella, repetir, en curso u otra petición
  internal/businessday/  día de operación de una sucursal (zona horaria y hora de inicio) y el instante de una hora de ese día (At, con los cambios de horario)
  internal/events/       los eventos de Umami: sus tipos y los avisos de LISTEN/NOTIFY (ADR-0034)
  internal/realtime/     servidor WebSocket (Hub): canales según el rol, reparto de eventos entre instancias, latidos, reenvío de lo perdido y tope de 10 conexiones por sesión o pedido (ADR-0034)
  internal/store/        único paquete que habla con PostgreSQL (InCompany declara la empresa; InCompanyEmitting, además, escribe los eventos en la misma transacción; ApplyToOrder hace una acción sobre un pedido, con candado; Global, catálogos)
    migrations/          migraciones SQL de goose, dentro del binario (00001 monedas del SAT … 00007 autenticación y esquema auth, 00008 dispositivos y PIN, 00009 autorizaciones, 00010 ajustes del PIN, 00011 API del menú: llaves de idempotencia y versiones, 00012 invitaciones, 00013 página de pedidos: marca y dirección pública, 00014 horarios de pedidos en línea, 00015 órdenes, 00016 correcciones de su revisión, 00017 tarifario de envío y punto de entrega, 00018 seguimiento: enlace, cuenta para transferir y WhatsApp, 00019 eventos numerados por empresa y boletos del WebSocket, 00020 estados del pedido: pagos y bitácora de auditoría)
    queries/ sqlcgen/    consultas SQL y el código Go que genera sqlc (sqlc.yaml; no se edita a mano)
    schema/schema.sql    espejo del esquema real tras todas las migraciones (lo genera TestSchemaSnapshot; no se edita a mano)
    bootstrap/roles.sql  roles umami_owner y umami_app (ADR-0011) y el comentario del esquema public
    storetest/           una base de PostgreSQL desechable por prueba
  internal/<dominio>/    kitchen, billing, channels, invoicing, inventory (por sprint)
  Dockerfile             imagen de producción: compila con golang:1.27.4, corre en distroless nonroot
contracts/               openapi.yaml (0.13.0), asyncapi.yaml (0.4.0), examples/pricing/ (casos de precio en dos negocios), examples/ordering/ (casos de horarios de pedidos en línea en dos negocios), examples/delivery/ (casos del envío en dos negocios), examples/brand-color/ (cuándo el color del restaurante se lee, para Go y @umami/ui), fixtures/ (respuestas reales del backend, routes.json, channels.json y realtime-messages.json: canales y mensajes del tiempo real, order-events.json: un evento real de cada tipo del pedido, y pages/: la primera vista que Go y React comparan) y scripts/ (las pruebas del contrato)
packages/config          TS — configuración compartida de TypeScript y ESLint (@umami/config): tsconfig base y de React, umamiEslint()
packages/ui              TS — sistema de diseño Umami UI (@umami/ui): botones (también LinkButton, un enlace con aspecto de botón), campos (también MoneyField, Select, Switch y TextArea), opciones (Choice con soldOut, ChoiceGroup con isClearable y RepeatChoiceGroup con contador para las que se repiten), Sheet (hoja a pantalla completa), Notice (aviso dentro de una pantalla), PinPad, ConfirmDialog, insignias de estado y LateBadge; restaurantTheme y los tokens brand, on-brand y brand-stripe; @umami/ui/tokens en hexadecimal; formatMoney viene de @umami/domain
packages/api-client      TS — cliente de la API (openapi-fetch) y tipos generados desde contracts/openapi.yaml en src/schema.ts, y los de los eventos desde contracts/asyncapi.yaml en src/events.ts (ninguno se edita a mano); withIdempotencyKey, newId (UUIDv7), isProblem y openRealtime (WebSocket que se reconecta y pide lo perdido)
packages/domain          TS — lógica sin pantalla: dinero (formatMoney, parseMoney, taxBreakdown), vista previa de precio (priceItem, offeredOptions, fromPublicMenu) con los mismos casos que Go, y la tabla de precios y el resumen de cambios del editor; estados (después)
apps/bocetos             bocetos de pantallas por rol con @umami/ui (sprint 0.2; capturas en docs/src/ux/bocetos/)
apps/web                 personal: entrada, empresa y sucursal, guardas por rol, tablet con PIN, invitaciones y PWA (1.3.4, HTTPS en :5180, proxy /v1 a la API; ADR-0027); administración del menú: secciones, editor de productos con tabla de precios y vista previa, historial con «Restaurar», ajustes de la sucursal y estaciones (1.3.5, ADR-0028); las demás áreas llegan por sprint
apps/pedidos             clientes: la página de pedidos de cada sucursal en /{slug}, con la marca del restaurante, el menú y el «precio desde» (1.4.1, HTTPS en :5181, proxy /v1 a la API; ADR-0029); la hoja para armar un platillo en ?producto=<id> con precio en vivo (1.4.2, CU-042, ADR-0029 §7); src/order/: el carrito guardado en el dispositivo (?paso=pedido), el checkout (?paso=confirmar) y el envío que se repite con la misma llave (1.4.4, CU-043, ADR-0031), y el domicilio en el mapa (?paso=mapa, MapLibre con OpenFreeMap; se descarga al abrirlo) con el costo del envío y los domicilios recordados (1.4.5, CU-044, ADR-0032); la confirmación (?paso=listo) y el reintento automático del envío; src/tracking/: la página de seguimiento en /seguimiento/<enlace> (1.4.6, CU-003, ADR-0033), en vivo por WebSocket y, sin conexión, preguntando cada 15 segundos (1.5.1, ADR-0034), con la hora estimada, la hora de cada paso, lo que falta pagar y el motivo (1.5.2, ADR-0035)
apps/desktop             Wails v3: envuelve apps/web (sprint 2.5)
apps/mobile              Expo (sprint 3.5)
scripts/servicios/       levantar (con roles y migraciones), detener, probar-go, semilla, datos-ficticios y certificado-web (mkcert para apps/web) (.sh/.command en macOS/Linux, .ps1 en Windows)
scripts/sat/             generadores de catálogos del SAT (c_moneda.py)
.vscode/                 extensions.json (recomendadas) y tasks.json (Levantar / Detener servicios)
docs/                    mdBook: plan, prompts, ADRs, conceptos, casos, análisis, UX, bitácora, pendientes
.claude/skills/          comandos de Claude Code del proyecto
.claude/agents/          subagentes del proyecto (investigador-restaurantero)
```

## Comandos

```bash
scripts/servicios/levantar.sh         # PostgreSQL + API con go run (Cmd/Ctrl+Shift+B en VS Code); Ctrl+C detiene la API
scripts/servicios/detener.sh          # apaga PostgreSQL (los datos se conservan); .ps1 en Windows
docker compose up -d --wait db        # solo PostgreSQL en 127.0.0.1:5434
docker compose --profile api up -d --build   # también la API dentro de Docker
docker compose --profile api down     # apagar todo (el volumen se conserva)
go run ./backend/cmd/api              # API en http://localhost:8090/health
scripts/servicios/probar-go.sh        # TODAS las pruebas de Go, con PostgreSQL (bases desechables umami_test_…)
go test ./backend/...                 # pruebas de Go (sin UMAMI_TEST_DATABASE_URL se saltan las de base de datos)
go run ./backend/cmd/migrate up       # aplica migraciones (bootstrap | up | down | status)
scripts/servicios/semilla.sh          # carga el menú, los horarios y el tarifario de envío de El Machín en la base de desarrollo (lee .env; crea empresa nueva)
scripts/servicios/datos-ficticios.sh  # datos ficticios en umami y los flujos de la API; imprime qué quedó en cada tabla
go run ./backend/cmd/sampledata --only catalogo,ordenes,envios   # solo esas escenas, con las variables de .env exportadas (ordenes necesita catalogo; envios, seguimiento y eventos, las dos; estados, las tres)
go run ./backend/cmd/admin reset-password --email <correo>   # contraseña nueva por la entrada estándar (servicios.md)
go test ./backend/internal/httpapi -update   # regenera contracts/fixtures/responses y order-events.json tras cambiar una respuesta o un evento del pedido a propósito
go test ./backend/internal/realtime -run TestChannelSubscribers -update   # rehace contracts/fixtures/channels.json tras cambiar a propósito quién recibe cada canal
(cd backend/internal/store && sqlc generate)   # regenera sqlcgen/ tras cambiar queries/ o migrations/ (sqlc 1.31.1)
go test ./backend/internal/store -run TestSchemaSnapshot -update   # regenera el espejo del esquema tras cada migración
go vet ./backend/...                  # revisión estática
gofmt -l backend                      # archivos sin formato (debe salir vacío)
pnpm install                          # dependencias de TypeScript
pnpm lint | pnpm test | pnpm build    # tareas de todos los paquetes con Turbo
pnpm format:check                     # formato con Prettier (pnpm format lo corrige)
pnpm turbo run lint test build        # lo mismo que corre el CI en TypeScript (lint incluye contraste y tokens al día)
pnpm --filter @umami/api-client generate   # regenera los tipos de la API y de los eventos tras cambiar contracts/openapi.yaml o asyncapi.yaml (pnpm lint falla si no)
pnpm --filter @umami/contracts test   # casos de precio, de horarios y de envío, y que contrato, rutas, permisos, canales, respuestas y mensajes reales coincidan
pnpm --filter @umami/domain test      # vista previa de precio contra los casos de contracts/examples/pricing/
pnpm --filter @umami/ui build         # compila @umami/ui (los bocetos y las apps lo usan ya compilado)
pnpm --filter @umami/ui preview       # vista previa de componentes en los tres temas: http://localhost:5173
pnpm --filter @umami/ui tokens        # regenera lo que sale de tokens.css (theme.css, tokens.ts, tokens.json)
pnpm --filter @umami/ui design-system # arma el bundle del Design System «Umami UI» en packages/ui/dist/
pnpm --filter @umami/bocetos dev      # bocetos por rol (5173, o 5174 si otro Vite ya corre); #id = una pantalla
pnpm --filter @umami/bocetos capturas # rehace las capturas de docs/src/ux/bocetos/ (necesita Firefox)
scripts/servicios/certificado-web.sh  # una vez: certificado HTTPS de apps/web y apps/pedidos (antes: brew install mkcert && mkcert -install)
pnpm --filter @umami/web dev          # la app del personal en https://localhost:5180 (con la API de levantar.sh; para probar el editor del menú, antes datos-ficticios.sh: apps.md)
pnpm --filter @umami/web build        # compila apps/web en apps/web/dist/; `preview` lo sirve en el mismo puerto
pnpm --filter @umami/web iconos       # rehace los íconos de la PWA (necesita Firefox y @umami/ui compilado)
pnpm --filter @umami/pedidos dev      # la web de pedidos en https://localhost:5181/<dirección> (la dirección sale del reporte de la escena pedidos; un platillo: ?producto=<id>; para enviar un pedido la sucursal necesita horarios: escena ordenes o semilla con --ordering; para ver el costo del envío, tarifario y ubicación: escena envios o semilla con --delivery; para ver la cuenta para transferir y el botón de WhatsApp: escena seguimiento; otro proveedor de mapas: VITE_MAP_STYLE_URL en .env)
pnpm --filter @umami/pedidos test     # menú, hoja del platillo, carrito, checkout, domicilio y costo del envío, envío sin respuesta y su reintento, confirmación y seguimiento, también en vivo (menús y seguimiento reales del servidor; horarios, órdenes, mapa y WebSocket simulados)
pnpm --filter @umami/pedidos build    # compila en apps/pedidos/dist/; con UMAMI_PEDIDOS_DIR=apps/pedidos/dist en .env, la API la sirve en :8090/<dirección> y el seguimiento en :8090/seguimiento/<enlace>
go test ./backend/internal/httpapi -run TestFirstView -update   # rehace contracts/fixtures/pages/ tras cambiar a propósito la primera vista (y StorefrontPage)
mdbook serve docs --open              # sitio de documentación (necesita `mdbook-mermaid` en el PATH: ADR-0021, instalacion.md)
```

Guía completa de las apps de TypeScript (puertos, compilar, mantenimiento y fallas comunes):
`docs/src/desarrollo/entorno/apps.md`.

## Estado

- **Fase actual:** 1 — pedidos en línea. **La fase 0 terminó el 2026-11-28** (sprints 0.1, 0.2 y 0.3 cerrados; criterio de
  terminado cumplido). **El sprint 1.1** (base de datos, multiempresa y catálogo) **se cerró el 2026-11-30** y **el sprint
  1.2** (autenticación y permisos) **el 2026-12-02**. **El sprint 1.3** (API del catálogo y
  administración del menú) **se cerró el 2026-12-24**. **El sprint 1.4** (web de pedidos para clientes) **se
  cerró el 2026-12-25**. En curso **el sprint 1.5** (recepción de pedidos en tiempo real).
- **Hecho:** documentación base, los **35 ADR aceptados**, entorno instalado, esqueleto del monorepo (backend en Go con
  `GET /health` en el puerto 8090, PostgreSQL 19 en Docker en el 5434, workspace de TypeScript con Turbo y Prettier,
  imagen Docker de la API) y **CI en verde** en GitHub. Repositorio `bayalad7/umami` (público) con `main` y `develop`,
  *secret scanning* y alertas de Dependabot activos. Sprint 0.2: marca (isotipo y logotipo «Los cinco sabores» en
  tinta y pitaya), tokens con tres temas, `@umami/ui` con seis componentes, bocetos de 11 pantallas (`apps/bocetos`),
  guía de voz y el Design System «Umami UI» en claude.ai. Sprint 0.3: 39 casos de uso validados, 7 máquinas de estado,
  modelo de datos v1, casos de precio en dos negocios y los contratos base (`contracts/`, validados en el CI). Sesión
  1.1.1: `internal/store` con goose y sqlc, roles `umami_owner` y `umami_app`, tablas `currencies` (monedas del SAT),
  `companies` y `branches` con RLS forzado y comentarios en español, y pruebas de separación por empresa contra
  PostgreSQL real. Sesión 1.1.2: `users` (con RLS por asignación), `memberships`, `membership_roles` y `devices`, y el
  paquete `internal/identity` (roles y permisos por sucursal). Sesión 1.1.3: el catálogo del menú y sus ajustes por
  sucursal, los catálogos de impuestos del SAT con perfiles de varios impuestos, `internal/catalog` (precio, opciones
  ofrecidas y validación del menú, que pasan los 81 casos compartidos) y `store.LoadMenu`. Sesión 1.1.4: la semilla
  (`cmd/seed`, `store.ImportCatalog`) carga el menú de El Machín en la base y reproduce todos sus casos de precio. Sesión 1.2.1: ADR-0026 (autenticación: sesiones con token opaco, argon2id, PIN en dispositivos emparejados,
  autorización del administrador y boleto del WebSocket), contrato 0.2.0 con las rutas de autenticación y
  `docs/src/desarrollo/entorno/stack.md` (versiones y matriz de qué usa cada app). Sesión 1.2.2: la API se conecta a la base
  (`GET /ready`), inicia y cierra sesiones con contraseña (`internal/auth`, `/v1/auth`, migración `00007` con el esquema
  `auth`), responde errores `problem+json` y trae los datos ficticios (`cmd/sampledata`). Sesión 1.2.3: permisos por rol en cada ruta
  (`routeTable`, ninguna sin permiso declarado), dispositivos emparejados, entrada con PIN, alta del personal con PIN y
  autorización local del administrador (migraciones `00008` a `00010`, contrato 0.5.0, 21 de 29 rutas); datos ficticios por
  escenas (`--only`). Sesión 1.3.1: contrato 0.6.0 con el menú público, la cotización, la administración del menú (producto completo, versiones, restaurar), los ajustes por sucursal, las estaciones y los agotados (58 operaciones), y los permisos `ManageMenu` y `MarkUnavailable`; Sesión 1.3.2: las 29 rutas del menú (50 de 58 operaciones implementadas) con idempotencia, versiones del menú `umami.menu/1`, agotados por día y la escena `catalogo` de los datos ficticios (migración `00011`). Sesión 1.3.3: `@umami/config`, `@umami/api-client` (generado del contrato) y `@umami/domain` (dinero y vista previa de precio con los mismos casos que Go). Sesión 1.3.4: la primera app, `apps/web` (entrada, sucursal, guardas por rol, tablet con PIN e invitaciones; sus áreas todavía son avisos), invitaciones por correo en la API (migración `00012`, 53 de 58 operaciones) y más piezas en `@umami/ui`. Sesión 1.3.5: el editor de menú en `apps/web` (secciones, productos, tabla de precios, vista previa, historial, ajustes de sucursal y estaciones; ADR-0028) y contrato 0.6.2. Sesión 1.4.1: la segunda app, `apps/pedidos` (la página de cada sucursal con su dirección pública, color y logo; CU-041, ADR-0029), que la API sirve con la vista previa de WhatsApp y el menú escrito en HTML (1.30 s al primer dibujo en 4G lenta), y contrato 0.7.0 (57 de 62 operaciones, migración `00013`). Sesión 1.4.2: la hoja para armar un platillo en `apps/pedidos` (CU-042, ADR-0029 §7) con precio en vivo y el pedido en memoria; `RepeatChoiceGroup` y `Sheet` en `@umami/ui`. Sesión 1.4.3: la orden en línea en el servidor (CU-025, CU-034, CU-035; ADR-0030): horarios con corte a las 21 h del día anterior, pausa, días cerrados y creación de la orden sin sesión ni duplicados (`internal/ordering`, contrato 0.8.0, 65 de 70 operaciones, migraciones `00014` a `00016`, escena `ordenes`). Sesión 1.4.4: carrito y checkout en `apps/pedidos` (CU-043, ADR-0031): pedido guardado en el dispositivo, horarios con el motivo de los días que faltan (contrato 0.9.0), envío con la misma llave que caduca a las 3 horas y `Notice` en `@umami/ui`. Sesión 1.4.5: envío a domicilio (CU-044, ADR-0032): tarifario y tarifa de lluvia por sucursal, costo calculado en el servidor y domicilio marcado en el mapa o con el GPS en `apps/pedidos` (contrato 0.10.0, 71 de 76 operaciones, migración `00017`, escena `envios`). Sesión 1.4.6: confirmación y seguimiento (CU-003, ADR-0033): enlace privado que genera el celular, página `/seguimiento/<enlace>`, cuenta para transferir y WhatsApp por sucursal y envío que se repite solo (contrato 0.11.0, 72 de 77 operaciones, migración `00018`, `LinkButton` en `@umami/ui`, escena `seguimiento`). Sesión 1.5.1: tiempo real (ADR-0034): WebSocket con boletos, canales por rol, eventos guardados y reenviados al reconectar, `openRealtime` en `@umami/api-client` y seguimiento en vivo (contratos 0.12.0 y de eventos 0.3.0, migración `00019`, escena `eventos`). Sesión 1.5.2: estados del pedido en línea (ADR-0035): 17 acciones del personal en una tabla de estados, pagos, bitácora de auditoría, autorización en la misma transacción y seguimiento con hora, pasos y saldo (contratos 0.13.0 y de eventos 0.4.0, 94 de 97 operaciones, migración `00020`, escena `estados`).
- **Nivel de comentarios Go:** máximo (casi cada línea). Benjamín se siente cómodo (cierre del sprint 1.2) y prefiere
  mantenerlo así.
- **Nivel de comentarios TypeScript:** máximo desde el primer paquete (0.2.4), igual que Go: explicar los conceptos de
  TypeScript y React la primera vez que aparecen.
- **Siguiente paso:** sesión 1.5.3 (panel de pedidos en `apps/web`). Modelo sugerido: `sonnet` / `medium`.
- **Pendientes:** registro completo en `docs/src/pendientes.md`. Los de Benjamín: P-097 (ver el menú y enviar un pedido en un
  celular), P-101 (probar con un lector de pantalla), P-108 (¿actualizar el Design System con `Notice` y `LinkButton`?), P-116 (cuenta, WhatsApp, dirección, logo y color de El Machín; antes del piloto), P-084 (probar en el
  navegador la tablet con PIN, la invitación y la PWA), P-007 (aviso de privacidad con un abogado; antes de la 1.5.4),
  P-106 (armar para otro día lo agotado hoy), P-054 (caché de build
  de Docker), P-061 (a qué hora empieza el día de operación), P-121 (transferencia que llega a un pedido rechazado o cancelado; antes del piloto), P-035 (valores de fábrica; en el piloto, 1.6.4), P-030 (nombre comercial con un
  especialista antes de la fase 4) y P-015 (comando `code`, opcional). Decisión aplazada: P-021 (protección de `main`, antes de `v0.1.0`).
- **Última sesión:** 2026-12-26, la 1.5.2 (estados del pedido en línea, en cinco tramos, más las correcciones de su revisión); antes, 2026-12-25, la 1.5.1 (WebSocket y eventos, en cinco tramos, más las correcciones de su revisión); antes, el mismo día, el cierre del sprint 1.4; antes, el mismo día, la 1.4.6 (confirmación y seguimiento, en cuatro tramos, más las correcciones de su revisión); antes, el mismo día, la 1.4.5 (envío a domicilio, en cinco tramos, más las correcciones de su revisión); antes, el mismo día, la 1.4.4 (carrito y checkout, más las correcciones de su revisión); antes, el mismo día, la 1.4.3 (la orden en línea en el servidor, en tres tramos, más las correcciones de su revisión); antes, 2026-12-24, la 1.4.2 (armar un platillo, en tres tramos, más las correcciones de su revisión); antes, el mismo día, la 1.4.1 (`apps/pedidos`: la página de cada sucursal, en tres tramos, el HTML desde Go y su revisión); antes, el mismo día, el cierre del sprint 1.3; antes, la sesión 1.3.5 (editor de menú, en cuatro tramos y con su revisión); antes, 2026-12-23, la 1.3.4 (`apps/web`: base, tablet e invitaciones, en cuatro tramos y con su revisión); antes, la 1.3.3 (cliente generado y `packages/domain`, en dos tramos y con su revisión); antes, la 1.3.2 (endpoints del catálogo); antes, la 1.3.1 (contrato del catálogo); antes, 2026-12-02, cierre del sprint 1.2; antes, la 1.2.3 (permisos, dispositivos con PIN y autorizaciones, en tres tramos, más las
  correcciones de su revisión); antes, la 1.2.2 (inicio de sesión y sesiones, datos ficticios); antes, la 1.2.1 (diseño de la autenticación, ADR-0026 y contrato 0.2.0); antes, 2026-11-30, cierre del sprint 1.1; antes, la sesión 1.1.4 (semilla del menú de El Machín); antes, el mismo día, la 1.1.3 (catálogo,
  cálculo de precio e impuestos del SAT) y la 1.1.2 (usuarios, roles y dispositivos). Antes, 2026-11-29: sesión 1.1.1
  (migraciones, sqlc y separación por empresa) y, fuera del plan, moneda por sucursal, `LICENSE` propietario y respuestas a P-031, P-032, P-033, P-036 y P-045. Antes: 2026-11-28, cierre del sprint 0.3 y de la fase 0, después de la 0.3.4 (contratos base). Antes:
  0.3.1 a 0.3.3, el sprint 0.2 y el sprint 0.1.
