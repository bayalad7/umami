# Changelog

Todos los cambios importantes del proyecto se anotan aquí. Formato basado en
[Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones con [SemVer](https://semver.org/lang/es/).

## [Sin publicar]

### Agregado

- Sesión 1.5.2: estados del pedido en línea (ADR-0035). El personal confirma, rechaza, prepara, entrega, cancela y cobra un
  pedido por la API, con permisos, autorización del administrador en lo delicado, bitácora de auditoría y eventos; las
  transferencias se confirman, se marcan «aún no llega» o se cambian a efectivo, y las devoluciones quedan pendientes. El
  cliente ve en su seguimiento la hora estimada, cada paso, lo que le falta pagar y el motivo. Un `403` ya no gasta la
  `Idempotency-Key` y la autorización se gasta junto con su acción. Contrato 0.13.0, eventos 0.4.0, migración `00020` y
  escena `estados`. Pendientes P-121 y P-122. `/cerrar-sesion` revisa además que el código de sqlc esté al día, como el CI.
- Sesión 1.5.1: tiempo real (ADR-0034): WebSocket con boletos de un solo uso, canales por rol, eventos guardados y
  reenvío de lo perdido al reconectar, con un tope de 10 conexiones por sesión o pedido. La página de seguimiento se
  actualiza en vivo. `openRealtime` en `@umami/api-client`. Contrato de eventos 0.3.0 y REST 0.12.0, migración `00019` y
  escena `eventos`. Pendientes P-119 y P-120.
- Cierre del sprint 1.4 (web de pedidos para clientes): el cliente ve el menú, arma su pedido, lo envía y lo sigue. `cross-spawn` y
  `minimatch` al día: `pnpm audit` sin avisos. Pendiente P-118.
- Sesión 1.4.6: confirmación y seguimiento del pedido (CU-003, ADR-0033): folio con lo que se pidió, cuenta para transferir,
  mensaje de WhatsApp y página `/seguimiento/<enlace>` sin datos de la persona; el envío sin respuesta se repite solo al
  volver la señal. Cuenta y WhatsApp por sucursal. Contrato 0.11.0, migración `00018`, `LinkButton` en `@umami/ui` y escena
  `seguimiento`. Pendientes P-114 a P-117.
- Sesión 1.4.5: envío a domicilio (CU-044, ADR-0032): tarifario por sucursal con tarifa de lluvia que se apaga sola, costo
  calculado en el servidor y domicilio marcado en un mapa o con el GPS; recordar domicilios si el cliente lo pide.
  Contrato 0.10.0, migración `00017`, permisos `ManageDelivery` y `SetRainRate`, `--delivery` y `--origin` en la semilla y
  escena `envios`. Pendientes P-111 a P-113.
- Sesión 1.4.4: carrito y checkout en la página de pedidos (CU-043, ADR-0031): pedido guardado en el dispositivo, extras,
  día y hora según los horarios, total del servidor y envío que no se duplica al reintentar, con caducidad de 3 horas.
  Contrato 0.9.0 (por qué falta un día) y `Notice` en `@umami/ui`. Pendientes P-106 a P-110.
- Sesión 1.4.3: pedidos en línea en el servidor (CU-001, CU-002, CU-025, CU-034, CU-035; ADR-0030). Horarios por sucursal
  con hora de corte, pausa y días cerrados; crear la orden sin cuenta y sin duplicarla al reintentar, con precio,
  nombres e impuestos congelados y folio. Contrato 0.8.0 (65 de 70 operaciones), permiso `ManageOnlineOrdering`,
  migraciones `00014` a `00016`, casos compartidos de horarios, `--ordering` en la semilla y escena `ordenes`.
  Pendientes P-102 a P-105.
- Sesión 1.4.2: armar un platillo en la página de pedidos (CU-042, ADR-0029 §7): presentación, opciones con su regla,
  lo agotado, nota, cantidad y precio en vivo, y el pedido en memoria con su barra. `RepeatChoiceGroup`, `Sheet`,
  `Choice` con `soldOut` e `isClearable` en `@umami/ui`, y el Design System al día. Los casos del «precio desde» dicen
  si el producto se puede pedir. Pendientes P-098, P-099 y P-101.
- Sesión 1.4.1: la página de pedidos de cada sucursal (`apps/pedidos`, CU-041, ADR-0029), en su dirección pública, con
  el color y el logo del restaurante, las secciones del menú, el «precio desde» y lo agotado. La API la sirve con la
  vista previa para WhatsApp y el menú ya escrito en HTML (1.30 s al primer dibujo en 4G lenta). Marca y dirección en la
  API (`ManageStorefront`, migración `00013`, contrato 0.7.0), en la semilla y en la escena `pedidos` de los datos
  ficticios. Tokens `brand`, `on-brand` y `brand-stripe` en `@umami/ui`. Pendientes P-091 a P-094, P-096 y P-097.
- Sesión 1.3.5: el editor de menú en `apps/web` (CU-022, ADR-0028): secciones, productos, presentaciones, grupos de
  opciones, tabla de precios, vista previa del cliente, historial con «Restaurar», lo de cada sucursal y estaciones.
  `Select`, `Switch`, `TextArea`, `MoneyField` y `ConfirmDialog` en `@umami/ui`; la tabla de precios y el resumen de
  cambios en `@umami/domain`. Contrato 0.6.2. Pendientes P-086 a P-088.
- Sesión 1.3.4: `apps/web`, la primera app: entrada con correo, empresa y sucursal, guardas por rol, PWA, la tablet con
  PIN y la pantalla para aceptar invitaciones (ADR-0027). Invitaciones por correo en la API (CU-040, migración `00012`,
  53 de 58 operaciones) y su escena de datos ficticios. En `@umami/ui`: `TextField`, `ChoiceGroup`, `Stepper`, `Card`,
  `SumRow`, `BottomBar`, `DishTile`, `PinPad` y `LateBadge`. Pendientes P-081 a P-085.
- Sesión 1.3.3: paquetes de TypeScript `@umami/config` (configuración compartida), `@umami/api-client` (cliente y tipos
  generados desde el contrato, revisados en `pnpm lint`) y `@umami/domain` (dinero y vista previa de precio, con los
  mismos casos que Go). `formatMoney` pasa de `@umami/ui` a `domain`.
- Sesión 1.3.2: las 29 rutas del menú del contrato 0.6.0 (50 de 58 operaciones implementadas): menú público con `ETag`
  (mediana de 4.7 ms con El Machín) y cotización, editor del menú de la empresa (secciones, producto completo con
  `If-Match`, archivar y regresar, historial y restaurar), ajustes de la sucursal, estaciones y agotados por día
  (CU-011). `Idempotency-Key` en las escrituras (`internal/idempotency`, ADR-0013), permiso de empresa (`CanEverywhere`),
  `internal/businessday`, agotados en el precio (`PRODUCT_UNAVAILABLE`, casos `sold-out`) y versiones del menú
  `umami.menu/1` con candado por empresa. Migración `00011`. Escena `catalogo` de los datos ficticios. Pendiente P-080.
- Sesión 1.3.1: contrato 0.6.0 del catálogo (58 operaciones, 29 nuevas): menú público de una sucursal con lo agotado del
  día, cotización de un carrito, administración del menú de la empresa (categorías, producto completo con validación,
  historial y restaurar), ajustes por sucursal, estaciones y agotados; `ETag`/`If-Match` para ediciones simultáneas.
  Permisos `ManageMenu` (en todas las sucursales de la persona para lo de la empresa) y `MarkUnavailable`; las rutas
  entran en `routeTable` con `Since: "1.3.2"`. `check-consistency.mjs` compara `MenuProblemCode` con
  `catalog.Validate` y `check-routes.mjs` revisa `all_branches`. Pendientes P-076 a P-079.

- Espejo del esquema real de la base: `backend/internal/store/schema/schema.sql` y la sección «El esquema actual
  (generado)» de `desarrollo/entorno/base-de-datos.md` (esquemas, tablas con sus columnas finales, restricciones,
  índices, RLS, permisos y funciones). Los escribe `TestSchemaSnapshot` desde el catálogo de PostgreSQL con
  `-update`; sin él, el CI falla si una migración no los regeneró. Regla nueva en `CLAUDE.md` y revisión en
  `/cerrar-sesion`.
- Sesión 1.2.3: permisos por rol en cada ruta (`identity.Permission`, `routeTable` exportada a
  `contracts/fixtures/routes.json` y `check-routes.mjs`: ninguna ruta sin permiso declarado); dispositivos emparejados,
  entrada con PIN, PIN temporal, bloqueos por persona y pausa por dispositivo, y alta del personal con PIN (migración
  `00008`, 11 rutas); autorización del administrador en modo local con token `uma_` de un solo uso (migración `00009`,
  `POST` y `GET …/approvals`); ajustes del PIN de la revisión (migración `00010`). Contratos 0.4.0 y 0.5.0 (21 de 29
  rutas implementadas). `cmd/sampledata` por escenas (`--only`) con la escena `devices`. Capítulo
  `aprendizaje/go/06-tablas-genericos-y-punteros.md` y `conceptos/permisos.md`. Pendientes P-073 y P-074.
- Sesión 1.2.2: inicio de sesión con contraseña y sesiones. Migración `00007_auth` (`user_credentials`, `sessions`,
  `login_attempts`, `auth_events` y el esquema `auth` con 16 funciones `SECURITY DEFINER`); paquete `internal/auth`
  (argon2id, tokens, bloqueo por intentos, límite por IP y servicio); las rutas de `/v1/auth` (iniciar y cerrar sesión,
  cerrar en todos lados, sesión actual, elegir empresa y cambiar la contraseña) con cookie `__Host-` o `Bearer`, CSRF y
  solo JSON; `GET /ready`; errores `problem+json` y `X-Request-Id` en toda la API; `cmd/admin reset-password`.
- Contrato 0.3.0 y `contracts/scripts/check-responses.mjs`: las respuestas reales del backend, guardadas en
  `contracts/fixtures/responses/`, se validan contra `openapi.yaml`.
- Datos ficticios: `backend/cmd/sampledata` y `scripts/servicios/datos-ficticios.sh`/`.ps1` cargan en la base de
  desarrollo empresas y personal inventados y recorren los flujos reales de la API por HTTPS; guía
  `desarrollo/entorno/datos-ficticios.md` y regla «Datos ficticios» en `CLAUDE.md`.
- Capítulo `aprendizaje/go/05-http-middleware-y-seguridad.md`. Pendientes P-067 a P-072.
- Sesión 1.2.1: ADR-0026 (autenticación, sesiones y autorizaciones, aceptado) y `conceptos/autenticacion.md`. Contrato
  0.2.0: 22 rutas de autenticación, invitaciones, dispositivos con PIN, autorizaciones del administrador y boletos del
  WebSocket; cuatro esquemas de seguridad, 14 códigos de error, el canal `branch.{branch_id}.approvals`, los eventos
  `approval.*` y `session_ended`. Máquina de estados «Autorización» (`AU1` a `AU7`) y tablas planeadas de autenticación en
  `modelo-de-datos.md`.
- `docs/src/desarrollo/entorno/stack.md`: versiones exactas de todo lo instalado, tipo de cada app y matriz de qué
  tecnología usa cada una. Pendientes P-062 a P-066.
- Sesión 1.1.4: comando `backend/cmd/seed` y `store.ImportCatalog`, que cargan un catálogo de `contracts/examples/pricing/`
  (el menú de El Machín o la taquería de prueba) en una empresa con sus sucursales y sus tres estaciones; el paquete
  `internal/catalog/catalogfile`; y `catalog.FormatPercent`. Las pruebas comprueban que el menú cargado en la base
  reproduce todos los casos de precio de su negocio.
- `scripts/servicios/semilla.sh` y `semilla.ps1`: cargan el menú en la base de desarrollo leyendo `.env`.
- Capítulo `aprendizaje/go/04-comandos-y-paquetes.md`. Pendiente P-061.
- Sesión 1.1.3: catálogo del menú (migraciones `00005_catalog` y `00006_branch_catalog`), catálogos de impuestos del SAT
  (`00004_tax_catalogs`: `c_Impuesto`, `c_TipoFactor`, `c_TasaOCuota`, `c_ObjetoImp`), paquete `internal/catalog`
  (`Quote`, `OfferedOptions`, `Validate`, `ValidateTaxProfile`), `internal/money` (`TaxBreakdown`) y `store.LoadMenu`; las
  pruebas de Go corren los casos compartidos de `contracts/examples/pricing/`.
- Casos de precio: `offered_options` («solo se ofrece lo que tiene precio» con una selección a medias), la torta de la
  taquería ficticia y el tope de cantidad (999); `offeredOptions` y `MAX_QUANTITY` en la calculadora de referencia.
- `scripts/sat/c_impuestos.py` y el capítulo `aprendizaje/go/03-interfaces-y-pruebas-de-tabla.md`. Pendientes P-057 a P-060.
- Sesión 1.1.2: migración `00003_identity` (`users` con RLS por asignación, `memberships`, `membership_roles`, `devices`,
  `created_by` en `companies` y `branches`), consultas de sqlc de identidad, paquete `backend/internal/identity` (roles,
  asignaciones y `Access`) y sus pruebas de separación y de reglas.
- Capítulo `aprendizaje/go/02-tipos-mapas-y-metodos.md`.
- Pendiente P-056 (inicio de sesión, invitaciones y cambio de correo con `users` con RLS).
- Sesión 1.1.1: `backend/internal/store` (pool de pgx, `InCompany` con la empresa declarada por transacción, `Global`,
  migraciones con goose y roles), comando `backend/cmd/migrate` (`bootstrap`, `up`, `down`, `status`), migraciones
  `00001_currencies` (183 monedas del catálogo `c_Moneda` del SAT) y `00002_companies_and_branches` (Row Level Security
  forzado, llaves compuestas y comentarios en español), consultas de sqlc y `storetest` (una base desechable por prueba).
- Pruebas de separación por empresa, de esquema (comentarios, RLS, llaves y privilegios), de migraciones y de `cmd/migrate`;
  el CI levanta PostgreSQL 19 y corre `sqlc diff`.
- ADR-0025 (migraciones con goose, propuesto); notas de la 1.1.1 en los ADR-0003, 0011, 0017, 0022 y 0023.
- Guías: `desarrollo/entorno/base-de-datos.md` (conectarse con pgAdmin o psql, roles e instalación completa de la base) y
  `aprendizaje/go/01-pgx-transacciones-context.md`; `scripts/servicios/probar-go.sh` y `.ps1`, y `scripts/sat/c_moneda.py`.
- Pendientes P-050 a P-055.
- `desarrollo/entorno/documentacion.md`: cómo ver la documentación con mdBook, escribir páginas y resolver fallas;
  `instalacion.md` con los comandos para instalar `mdbook-mermaid` en macOS.
- `LICENSE` propietario («todos los derechos reservados») e `info.license` en `contracts/openapi.yaml` (P-045).
- Contratos base (sesión 0.3.4): `contracts/openapi.yaml` (OpenAPI 3.1, con `GET /health`) y `contracts/asyncapi.yaml`
  (AsyncAPI 3.1, con los 54 eventos de `estados.md`), `contracts/README.md` con las convenciones, ADR-0024 y el paquete
  `@umami/contracts` con validación, coherencia con la documentación, ejemplos de eventos y los casos de precio.
- El job «Contratos» del CI valida los contratos y corre las pruebas (sustituye al aviso provisional).
- Pendientes P-045 a P-049.

### Corregido

- Sesión 1.4.2: en la vista previa del cliente del editor, una pregunta opcional de una sola respuesta ya se puede
  desmarcar.
- Sesión 1.3.5: los nombres y la descripción del menú se guardan sin espacios sobrantes ni caracteres de control, y dos
  piezas pueden intercambiar nombres en un guardado. Si un producto cambia de tipo de estación, la estación que una
  sucursal le eligió de otro tipo vuelve a la de siempre. El CI ya no falla según la hora del día.
- Sesión 1.3.4: un correo con espacios invisibles en una invitación respondía `500` (ahora `400`); invitar varias veces
  a la vez al mismo correo dejaba varios enlaces activos; y en `apps/web`, salir sin red, bloqueos de PIN vencidos,
  formularios que se borraban y enlaces que faltaban en celular.
- Un grupo de opciones donde había que elegir todas o casi todas dejaba calculando al servidor al revisar el producto o
  mostrar el menú (`catalog`, y la misma lógica en `@umami/domain`).
- `cmd/seed` guarda, además de la versión `seed` del menú, una `umami.menu/1` que sí se puede restaurar. El comentario
  del esquema `public` está en español (`bootstrap/roles.sql`, P-075).
- `cmd/sampledata`: todos los «navegadores» compartían una caja de cookies porque `httptest.Server.Client()` devuelve
  siempre el mismo cliente; ahora cada persona tiene el suyo.

### Cambiado

- Cierre del sprint 1.3 (API del catálogo y administración del menú): la 1.4.1 empieza por la dirección pública, el
  logo y el color del restaurante (P-089); la 1.4.2 trae el selector con contador (P-088); la antigua 1.4.3 se parte en
  el servidor de la orden en línea (1.4.3, P-090) y el carrito y checkout (1.4.4), y las sesiones siguientes se recorren
  (zonas y tarifas en la 1.4.5, cierre en la 1.4.7).
- Sesión 1.3.4: «retrasado» ya no es un estado de `StatusBadge` sino la insignia `LateBadge`. La API quita los espacios
  de las orillas de los nombres de personas y dispositivos, y rechaza los vacíos o con caracteres de control.
- La regla `no-unused-components` de Redocly está encendida (P-049); las excepciones, con su motivo, están en
  `contracts/.redocly.lint-ignore.yaml`.
- `docs/src/conceptos/` al día con lo implementado hasta el sprint 1.2: diagramas nuevos de lo que existe hoy, del
  recorrido de una petición y de la comprobación del contrato (`arquitectura.md`), de cómo se decide una ruta con
  permiso (`permisos.md`), de los ciclos de vida del PIN y del dispositivo y del primer ingreso con PIN temporal
  (`autenticacion.md`) y de identidad y autenticación como están en la base (`modelo-de-datos.md`, con «Qué existe hoy
  en la base»). Se corrigió el diagrama de emparejar y entrar con PIN, que Mermaid no dibujaba por un `;`. Regla de
  documentación 11 en `CLAUDE.md` y su revisión en `/cerrar-sesion`.
- Cierre del sprint 1.2 (autenticación y permisos): los prompts del sprint 1.3 incluyen el permiso del menú en
  `routeTable`, la escena `catalogo` de los datos ficticios, la medida de los 100 ms del menú público, la pantalla de
  emparejar y entrar con PIN y HTTPS en desarrollo. P-069 se reprograma.
- El límite por IP ya no se aplica a entrar con PIN, cambiar el PIN ni pedir una autorización (todas las tablets de un
  restaurante comparten la IP); resetear un PIN pide administrar todas las sucursales de la persona, y cambiarlo o
  resetearlo cierra sus sesiones de PIN en todos los dispositivos (revisión de la 1.2.3). Las invitaciones pasan a la
  1.3.4.
- CU-023: el PIN que pone el administrador es temporal y la persona lo cambia al entrar. `contracts/README.md`:
  autenticación del ADR-0026 y excepción de idempotencia para las rutas que emiten un secreto. El ADR-0011 anota el
  esquema `auth` como única puerta antes de saber la empresa. Prompts de la 1.2.2, 1.2.3, 1.5.1, 1.6.1 y 2.2.3.
- Cada presentación de los catálogos de ejemplo lleva `unit` (`size`, `piece` o `unit`), y `verify.mjs` lo revisa.
- Las pruebas de `catalog` son externas (`package catalog_test`) y leen los casos con `catalogfile`.
- El perfil de impuesto usa los catálogos del SAT y tiene un renglón por impuesto trasladado, en millonésimas
  (`tax_profile_lines`); las retenciones se resuelven al facturar (P-057). `availability_blocks` usa `product_id` y
  `option_id` con llave.
- `scripts/sat/c_moneda.py` lee por omisión `docs/SAT/Anexo 20/v4.0/`, que no se sube a git (`.gitignore`).
- El job de Go del CI también corre cuando cambian los casos de precio.
- ADR-0023 §9: `users` sí lleva RLS (solo se ve a quien tiene una asignación en la empresa declarada), y la API solo puede
  cambiar su `name` y `phone`. Glosario: una asignación tiene varios roles.
- P-051 y P-055 cerrados.
- `levantar.sh` y `levantar.ps1` crean los roles y aplican las migraciones antes de arrancar la API; `.env.example` tiene
  `DATABASE_URL` (con `umami_app`), `MIGRATIONS_DATABASE_URL`, `ADMIN_DATABASE_URL` y `UMAMI_TEST_DATABASE_URL`.
- Reglas de Docker de `CLAUDE.md`: el contenedor `umami-db-1` es el oficial para desarrollo y pruebas y no se borra.
- Convención 1 del modelo de datos: UUIDv7 en las tablas de negocio; los catálogos del SAT usan su clave oficial como llave.
- P-010, P-014 y P-044 cerrados: precios por horario y combos con productos reales quedan para la fase 4.
- La moneda es de la sucursal (`branches.currency`, del catálogo `c_Moneda` del SAT) y no de la empresa (ADR-0023).
- Las tablas de catálogos del SAT no llevan el prefijo `sat_` (`currencies`, `payment_forms`…) y cada tabla y columna
  lleva su comentario en español (`COMMENT ON`), comprobado por una prueba (ADR-0023 §12 y §13; regla 3 de `CLAUDE.md`).
- La tarifa de lluvia la encienden o apagan el cajero o el administrador y se apaga sola (`rain_until`, CU-017).
- Los pedidos de WhatsApp y teléfono se capturan en `apps/web` y en la fase 1 la cocina recibe la comanda impresa
  (CU-005, prompt de la 1.5.3).
- La sucursal va en la ruta de la API (`/v1/branches/{branch_id}/…`) y los cambios de estado son acciones.
- `arquitectura.md` agrega los canales `branch.{id}.orders` y `tracking.{token}`.
- `pnpm-workspace.yaml` incluye `contracts` y ignora a propósito el script de `@scarf/scarf` (`allowBuilds`).

- `conceptos/modelo-de-datos.md`: modelo lógico v1 de los diez dominios, con diagramas ER, invariantes y cinco ejemplos
  del menú real de El Machín (sesión 0.3.3). ADR-0022 (catálogo, opciones y reglas de precio) y ADR-0023 (convenciones
  del modelo de datos).
- `contracts/examples/pricing/`: catálogo de El Machín generado de su menú público, 64 casos de precio en dos negocios
  (El Machín y una taquería ficticia con dos sucursales), convertidor, calculadora de referencia y verificador. Las 150
  combinaciones del menú original salen iguales.
- `conceptos/alta-de-un-negocio.md` y `pilotos/el-machin.md`: lo configurable de un negocio nuevo y lo propio del piloto.
- Regla 10 de `CLAUDE.md`: nada específico de un cliente en el código ni en el modelo; el modelo se prueba con más de un
  catálogo.
- Pendientes P-041 a P-044.

### Cambiado

- El menú del modelo es **de la empresa** con ajustes por sucursal; `users` es una identidad global.
- `conceptos/operacion.md` quedó general; la operación de El Machín pasó a `pilotos/el-machin.md`.
- CU-036 a CU-039 validados; D1 a D5 de `estados.md` decididas; en CU-001 el pulpo se puede pedir solo.

- `conceptos/estados.md`: máquinas de estado de orden, artículo, comanda, cuenta, pago, entrega y turno, con diagramas
  Mermaid, tablas de transiciones con casos y eventos, condiciones («retrasado» no es un estado), tabla de cobertura de
  los 35 casos, contradicciones, huecos y decisiones (sesión 0.3.2). Casos CU-036 a CU-039 en borrador.
- ADR-0021: diagramas con `mdbook-mermaid` 0.17.1 (Mermaid 11.6.0) en la documentación, con paso nuevo en el CI que
  verifica la suma SHA-256 del binario.
- Pendientes P-037 a P-040.

### Cambiado

- Casos de uso validados (CU-001, 003, 004, 006, 008, 016, 018, 024, 027 y 030) con nombres de estado definitivos y
  aclaraciones de reglas: el envío queda fuera de la cuenta, cuenta nueva al agregar algo a una cuenta pagada, el
  efectivo del repartidor no se cuenta dos veces en el corte y una entrega fallida solo la anula el administrador.
- `mdbook serve` y `mdbook build` ahora necesitan `mdbook-mermaid` en el `PATH` (ADR-0021).

- Operación real de El Machín en `conceptos/operacion.md` y 35 casos de uso (`docs/src/casos/`: 25 flujos felices y
  10 casos de error), validados con Benjamín (sesión 0.3.1). Tarifario de envío y ejemplo de corte de caja con
  números. Ocho términos nuevos en el glosario.
- Pendientes P-031 a P-036 (horarios reales, captura de pedidos de WhatsApp, tarifa de lluvia, facturación del envío,
  valores de fábrica y permiso «Atender pedidos»).

- Bocetos de once pantallas por rol (`apps/bocetos`, `docs/src/ux/pantallas.md`) con los componentes reales de
  `@umami/ui`, y guía de voz y textos (tono, botones, íconos, formatos y errores) en `ux/sistema-diseno.md`.
- Íconos `location`, `forward` y `split` en `@umami/ui`. El script de contraste revisa 161 parejas.
- Design System «Umami UI» completo: logo, tokens, componentes, patrones por rol y voz.
- Guía `desarrollo/entorno/apps.md` y comandos de TypeScript en `CLAUDE.md`.
- Regla de `CLAUDE.md`: artifacts de claude.ai solo cuando sea muy importante que algo quede guardado.

- Paquete `@umami/ui` (`packages/ui`), el primer paquete de TypeScript: componentes `Button`, `IconButton`,
  `StatusBadge`, `Money`, `Logo` e `Icon` sobre React Aria y Tailwind v4, tokens como datos de TypeScript para Expo,
  vista previa en los tres temas y 35 pruebas. ESLint estricto y `prettier-plugin-tailwindcss`.
- Scripts del paquete: `tokens.mjs` (genera lo que depende de `tokens.css` y falla si queda viejo),
  `design-system.mjs` (bundle del Design System) y el contraste (155 parejas) dentro de `pnpm lint`. ADR-0020.
- Componentes en el Design System «Umami UI» de claude.ai, con su guía y vista previa.

- Tokens de diseño en `packages/ui/src/styles/tokens.css` (OKLCH con `light-dark()`): tres temas (claro, oscuro y cocina
  de alto contraste), seis estados de operación y cuatro del sistema, tipografía Atkinson Hyperlegible Next (alojada en
  el repo), espacio, radios, sombras y tamaños táctiles. `packages/ui/scripts/contrast.mjs` comprueba 155 parejas de
  contraste. ADR-0019.
- Design System «Umami UI» en claude.ai (manual de marca, tokens, fuente e isotipo), que Claude puede leer como referencia.

- Isotipo oficial de Umami, «Los cinco sabores» en tinta y pitaya: SVG en claro, oscuro y a una tinta, favicons de 16 y
  32 px e ícono de app (`packages/ui/src/brand/`), con la sección «Logo» de `ux/sistema-diseno.md`. Página oficial de
  marca y sistema de diseño como artifact (`docs/src/ux/sistema/index.html`).

- Estudio de referentes de siete sistemas de restaurante (`ux/referentes.md`) y brief de marca aprobado en sus rutas:
  personalidad, regla de marca blanca, tres rutas creativas con paleta tentativa y guía para la búsqueda de la marca
  en el IMPI.
- Flujo del artifact oficial de marca y sistema de diseño en el plan, los prompts 0.2.2 a 0.2.5 y
  `ux/sistema-diseno.md`.

### Cambiado

- La API escucha por omisión solo en `127.0.0.1` (variable `HOST`); la contraseña de la base nunca se escribe en los logs.
- Regla de Docker sobre la caché de build: solo se borra si no había caché de otros proyectos.

- pnpm se instala con npm, sin Corepack (Node 25+ ya no lo incluye); versiones exactas en el ADR-0017.
- Los 17 ADR del stack pasaron a **Aceptado** con correcciones: PostgreSQL 19, RLS forzado con rol de aplicación sin
  privilegios, `coder/websocket`, River con versión fijada, Wails v3 estable, `uuid.NewV7()` de Go 1.27, base de
  desarrollo sin contraseña solo en local y repositorio público con protecciones.

### Agregado

- Integración continua con GitHub Actions: Go, imagen Docker, TypeScript, contratos y documentación, solo lo que cambió,
  con un resultado único («CI completo»). Publicación de la imagen en `ghcr.io` y creación del Release desde una
  etiqueta `vX.Y.Z`.

- Esqueleto del monorepo: backend en Go con `GET /health` y apagado limpio, configuración por variables de entorno,
  workspace de TypeScript (pnpm, Turbo, Prettier), `docker-compose.yml` con PostgreSQL 19, imagen Docker de la API
  (15.5 MB, usuario sin privilegios), `.env.example` y scripts para levantar y detener el entorno.
- ADR-0018 (Prettier + ESLint) y guía de servicios.

- Guía de instalación del entorno con versiones fijadas (Go 1.27.4, Node 26.13.1, pnpm 12.23.0, Docker, mdBook),
  pasos para macOS, Windows y Linux y comandos de verificación.
- `.nvmrc` y extensiones recomendadas de VS Code (`.vscode/extensions.json`).

- Tabla de versiones verificadas el 2026-11-27 en el ADR-0017.

- Documentación base del proyecto: `CLAUDE.md`, plan de trabajo por fases, biblioteca de prompts por sesión,
  registro de pendientes y bitácora.
- ADR 0001 a 0017 con el stack propuesto (Go, PostgreSQL, OpenAPI/AsyncAPI, React, Wails v3, Expo, Umami UI).
- Análisis de los proyectos anteriores (`el-machin` y `umami` en Laravel).
- Conceptos: visión general, arquitectura, operación por rol, glosario y brief de marca.
- Skills de Claude Code (`/iniciar-sesion`, `/sesion`, `/revisar`, `/cerrar-sesion`, `/cerrar-sprint`,
  `/explicar`, `/nuevo-adr`, `/cambiar-contrato`, `/buscador`) y agente `investigador-restaurantero`.
