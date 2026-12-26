# Plan de trabajo

> Versión del 2026-11-27. Si cambias el plan, actualiza este archivo en el mismo commit y regístralo en la bitácora.

## Cómo usar esta guía

Este plan lleva Umami de los cimientos a un sistema que opera El Machín completo y después se vende a otros
restaurantes, en cinco fases con criterios claros de terminado, trabajando desde tu computadora con Claude Code.

**Regla de oro: no se pasa a la siguiente fase sin cumplir el criterio de terminado de la actual.**

1. **Cómo trabajar con Claude Code**: una sola vez, antes de programar.
2. **Qué modelo usar en cada paso**: consúltala al empezar cada sprint.
3. **Fases 0 a 3**: objetivo, sprints de 1 a 2 semanas, entregables y criterio de terminado.
4. **Qué debes tener en cuenta** y **Riesgos**: antes de empezar y al cerrar cada fase.

Las duraciones suponen **10 a 15 horas por semana**. Si dedicas más o menos, ajusta las fechas, no el alcance.

**Por qué este orden:** primero se reemplaza la app de pedidos en línea (fase 1), porque ya está en uso, da valor
inmediato y obliga a resolver lo más difícil del dominio (menú con opciones y precios por combinación) con un
alcance pequeño. Con eso firme se construye el punto de venta (fase 2) y al final lo que depende de terceros (fase 3).

## Cómo trabajar con Claude Code

Vive en [Flujo con Claude Code](desarrollo/flujo/claude-code.md). Resumen:

1. **Arranque.** `git switch develop && git pull`; `claude`; `/iniciar-sesion`.
2. **Plan.** `/sesion <número>`: Claude propone, tú apruebas.
3. **Operación y contrato primero.** Si es un flujo nuevo, su caso `CU-NNN`; si cambia la API, `contracts/`.
4. **Implementación en pasos chicos**, cada uno con pruebas y documentación.
5. **Verificación:** Go (`gofmt`, `go vet`, `go test`) y TypeScript (`pnpm lint`, `pnpm test`, `pnpm build`).
6. **Revisión tuya** del diff completo; `/revisar` si hace falta.
7. **Cierre:** `/cerrar-sesion`, commit y push a `develop`.

## Qué modelo usar en cada paso

| Paso | Modelo | Por qué |
|---|---|---|
| 0.1 Aceptar el stack | `opus` / `high` | Decisiones que no se revierten fácil |
| 0.1 Entorno, monorepo y CI | `sonnet` / `medium` | Configuración |
| 0.2 Brief y logo | `opus` / `high` | Criterio de diseño |
| 0.2 Tokens y componentes | `opus` / `medium` → `sonnet` / `medium` | Diseño con Opus; construcción con Sonnet |
| 0.3 Operación, estados y modelo de datos | `opus` / `high` | La base de todo lo demás |
| 0.3 Contratos base | `opus` / `medium` | Convenciones que se repiten en cada endpoint |
| 1.1 Base de datos y catálogo | `opus` / `high` | Multiempresa, modificadores y precios |
| 1.2 Autenticación | `opus` / `high` | Seguridad |
| 1.3 API del catálogo | `opusplan` / `medium` | Contrato con Opus; handlers con Sonnet |
| 1.3–1.4 Pantallas | `sonnet` / `medium` | React |
| 1.4.3 Orden en línea (servidor) | `opus` / `medium` | Horarios, orden e idempotencia |
| 1.4.5 Zonas y tarifas | `opus` / `medium` | Reglas de redondeo y mapas |
| 1.5 Tiempo real y estados | `opusplan` / `high` | Concurrencia y reconexión |
| 1.6 Despliegue y respaldos | `sonnet` / `high` | Sin margen de error |
| 2.1 Turnos y cortes | `opus` / `high` | Dinero |
| 2.2–2.3 Sala y cocina | `opusplan` / `medium` | Mucho flujo, reglas claras |
| 2.4 Cobro y cuentas divididas | `opus` / `high` | Dinero y redondeos |
| 2.5 Escritorio e impresión | `sonnet` / `medium` | Integración |
| 2.6 Inventario | `opusplan` / `medium` | |
| 3.1 CFDI 4.0 | `opus` / `high` | Obligaciones fiscales |
| 3.2 Pagos | `opus` / `high` | Dinero y seguridad |
| 3.3 Plataformas de reparto | `opusplan` / `high` | APIs de terceros, idempotencia |
| 3.6 Modo sin conexión | `opus` / `xhigh`, o `fable` si se estanca | Lo más difícil del proyecto: sincronización |
| 3.7 Revisión de seguridad | `opus` / `max` | Buscar vulnerabilidades |
| Explicar un error o concepto | `opus` / `medium` | |
| Revisar antes del commit | `opus` / `high` | |
| Bitácora, CHANGELOG, Estado | `sonnet` / `low` | |
| Commits, formato, renombres | `haiku` / `low` | |

## Hoja de ruta

Del arranque al primer cliente que paga: aproximadamente de 11 a 14 meses con 10 a 15 horas por semana.

```
Fase 0 · Cimientos ............................................ TERMINADA · 4 a 6 semanas
   │  Stack aceptado, entorno, monorepo, CI, marca, Umami UI, operación documentada, contratos base.
   ◇  Puerta: logo elegido, tokens publicados, casos de uso de El Machín validados, CI en verde
   ▼
Fase 1 · Pedidos en línea (reemplaza el-machin) .................. 8 a 10 semanas
   │  Catálogo con opciones y precios, autenticación, web de pedidos, envío por distancia, recepción en tiempo real.
   ◇  Puerta: 2 semanas de pedidos reales de El Machín sin usar la app anterior          → v0.1.0
   ▼
Fase 2 · Punto de venta en el restaurante ....................... 12 a 16 semanas
   │  Turnos, mesas y mostrador, comandas y pantallas de cocina/barra, cobro, impresión, escritorio, inventario.
   ◇  Puerta: 4 semanas de operación completa de El Machín solo con Umami                → v0.2.0
   ▼
Fase 3 · Integraciones, facturación y móvil ....................... 4 a 6 meses
   │  CFDI 4.0, pagos, plataformas de reparto, repartidores, app móvil, modo sin conexión, seguridad.
   ◇  Puerta: un mes con facturación, pagos y plataformas sin intervención manual        → v1.0.0
   ▼
Fase 4 · Umami como servicio ......................................... Continua
```

## Fase 0 — Cimientos (4 a 6 semanas)

Al terminar, el stack está aceptado y montado, la marca existe y cada flujo del restaurante está escrito.

### Sprint 0.1 — Stack, entorno y monorepo

> Cerrado el 2026-11-27 (sesión 0.1.5).

- [x] ADR 0001 a 0017 revisados y aceptados (o reemplazados) con Benjamín.
- [x] Repositorio en GitHub con `main` y `develop` (P-002).
- [x] Entorno instalado y verificado: Go, Node LTS, pnpm, Docker, mdBook (`desarrollo/entorno/instalacion.md`).
- [x] Esqueleto del monorepo: `go.work`, `backend/` con `/health` y su prueba, `package.json`, `pnpm-workspace.yaml`,
      `turbo.json`, `docker-compose.yml` con PostgreSQL, `.env.example`, scripts para levantar y detener servicios.
- [x] CI en GitHub Actions: Go, TypeScript (cuando exista), contratos y documentación.

### Sprint 0.2 — Marca y sistema de diseño

- [x] Brief de marca aprobado y estudio de referentes (`ux/marca.md`).
- [x] Tres propuestas de logo en SVG, comparadas en un artifact con la recomendación de Claude; una elegida por
      Benjamín y refinada (isotipo, logotipo, claro/oscuro, favicon, ícono de app). *Logotipo horizontal (principal) y
      apilado (secundario) el 2026-11-28; «Umami» es nombre interno hasta P-030.*
- [x] Tokens: color por función con estados de operación, tipografía, espacio, radios, elevación; contraste revisado.
- [x] `packages/ui` con Tailwind v4, tokens, `<Logo>`, `<Icon>`, botón, insignia de estado y vista previa. *(`<Logo>` con isotipo, horizontal y apilado.)*
- [x] Patrones por rol: bocetos de las pantallas clave (`ux/pantallas.md`) y guía de voz.
- [x] Artifact oficial de marca y sistema de diseño (nace de la comparación de logos y crece en cada sesión), con
      su URL en `ux/sistema-diseno.md`.

### Sprint 0.3 — Operación, dominio y contratos

> Cerrado el 2026-11-28 (sesiones 0.3.1 a 0.3.4). **Con él termina la fase 0.**

- [x] Operación real de El Machín documentada por rol y modalidad; casos de uso `CU-NNN` validados con Benjamín.
- [x] Máquinas de estado: orden, artículo, comanda, cuenta, pago, pedido en línea, entrega, turno.
- [x] Modelo de datos v1 con diagrama (`conceptos/modelo-de-datos.md`), incluyendo opciones y reglas de precio.
- [x] `contracts/openapi.yaml` y `contracts/asyncapi.yaml` base: convenciones, errores, paginación, idempotencia.
- [x] Casos de precio de El Machín en `contracts/examples/pricing/`.

### Criterio de terminado

1. Logo elegido y tokens publicados en `packages/ui`, con vista previa en claro y oscuro.
2. Cada rol tiene sus casos de uso validados con la operación real de El Machín.
3. El modelo de datos cubre el menú actual de El Machín sin forzarlo.
4. El CI está en verde.

## Fase 1 — Pedidos en línea (8 a 10 semanas)

Al terminar, los clientes de El Machín piden en la web de Umami y el encargado recibe y atiende los pedidos en
tiempo real. La app el-machin se apaga.

### Sprint 1.1 — Base de datos, multiempresa y catálogo

- [x] `internal/store` con migraciones (herramienta elegida en un ADR), sqlc y pgx.
- [x] Empresas, sucursales y Row Level Security con pruebas de separación.
- [x] Usuarios, roles por sucursal, dispositivos.
- [x] Catálogo: categorías, productos, variantes, grupos de opciones, reglas de precio, estaciones, disponibilidad.
- [x] Cálculo de precio en Go que pasa todos los casos de `contracts/examples/pricing/`.
- [x] Importación del menú de El Machín como semilla.

### Sprint 1.2 — Autenticación y permisos

- [x] ADR de autenticación (personal, dispositivos y clientes). ADR-0026, sesión 1.2.1.
- [x] Inicio de sesión del administrador, sesiones seguras, cierre de sesión, cambio de contraseña. Sesión 1.2.2.
- [x] Permisos por rol en cada ruta, con pruebas. Sesión 1.2.3.
- [x] Registro de dispositivos y entrada rápida con PIN para el personal. Sesión 1.2.3.

### Sprint 1.3 — API del catálogo y administración del menú

- [x] Endpoints de catálogo (público y administración) primero en el contrato.
- [x] `packages/api-client` generado y `packages/domain` con dinero y vista previa de precio (mismos casos que Go).
- [x] `apps/web` con Umami UI: entrada, selección de sucursal y editor de menú (productos, opciones, precios,
      disponibilidad, historial de versiones).

### Sprint 1.4 — Web de pedidos para clientes

- [x] `apps/pedidos`: menú por categorías, platillo con opciones y precio en vivo. Instalarla como app (PWA) pasa a la 1.6.1
      (ADR-0029 §6, P-092).
- [x] Carrito, horario (lo antes posible o programado), recoger o domicilio, datos del cliente.
- [x] Zonas y tarifas de envío por distancia (normal y lluvia), mapa (ADR de mapas).
- [x] Confirmación con folio, mensaje de WhatsApp y página de seguimiento. Sesión 1.4.6.

### Sprint 1.5 — Recepción de pedidos en tiempo real

- [x] WebSocket y eventos según `contracts/asyncapi.yaml`, con reconexión sin pérdidas.
- [x] Máquina de estados del pedido en línea en el backend.
- [x] Transferencias de los pedidos por adelantado: registrar, confirmar y «aún no llega».
- [ ] Panel de pedidos en `apps/web`: aviso sonoro, aceptar o rechazar, tiempo estimado, avanzar estados, imprimir,
      programados con anticipación y marcar agotado.
- [ ] Clientes y domicilios (regla de duplicados de el-machin).
- [ ] Captura de pedidos de WhatsApp y teléfono, y corrección del envío.
- [ ] Ajustes en `apps/web`: horarios, pausa, cuenta, WhatsApp, tarifario, lluvia y página de pedidos.
- [ ] Reporte de ventas del día y descarga en CSV.

### Sprint 1.6 — Despliegue y piloto

- [ ] Producción en el VPS con Docker Compose y Caddy (HTTPS), dominio propio.
- [ ] Respaldos diarios fuera del VPS y una restauración de prueba.
- [ ] Migración de menú, tarifario y clientes desde el-machin.
- [ ] Dos semanas de piloto con seguimiento semanal y la app anterior apagada.

### Criterio de terminado

1. Dos semanas de pedidos reales sin volver a el-machin.
2. Ningún pedido con precio distinto entre lo que vio el cliente y lo que cobró el restaurante.
3. Restauraste la base de datos desde un respaldo al menos una vez.
4. Se publica la versión `v0.1.0`.

## Fase 2 — Punto de venta en el restaurante (12 a 16 semanas)

Al terminar, todo El Machín (sala, mostrador, cocina, barra y caja) trabaja solo con Umami.

### Sprint 2.1 — Turnos y caja

- [ ] Apertura con fondo, entradas y retiros, cortes parciales (X) y final (Z), efectivo esperado contra contado.
- [ ] Auditoría de movimientos de caja.

### Sprint 2.2 — Sala y mostrador

- [ ] Zonas y mesas con plano sencillo; unir y cambiar mesas.
- [ ] Órdenes de mesa (mesero) y de mostrador (cajero); comensales; envío a cocina por tiempos.
- [ ] Cancelar un artículo enviado con motivo y autorización.

### Sprint 2.3 — Comandas y pantallas de cocina y barra

- [ ] Ruteo de artículos a su estación; comandas por estación.
- [ ] Pantalla de cocina/barra: en preparación, listo, recuperar; tiempos y alertas de retraso.
- [ ] Aviso al mesero y a caja cuando algo está listo; agotar un producto desde cocina.

### Sprint 2.4 — Cobro

- [ ] Cuentas divididas (por artículo, por partes iguales), descuentos autorizados, propinas.
- [ ] Varios pagos por cuenta con catálogos del SAT; cambio.
- [ ] Ticket con código para facturar; reimpresión; reabrir cuenta con autorización.

### Sprint 2.5 — Escritorio e impresión

- [ ] ADR de impresión (ESC/POS en red y USB).
- [ ] `apps/desktop` con Wails v3 cargando `apps/web`; modo quiosco para cocina.
- [ ] Impresión de comandas por estación y tickets; apertura del cajón.
- [ ] Instalador y actualización automática.

### Sprint 2.6 — Inventario y recetas

- [ ] Insumos, unidades, proveedores, recetas por producto y opción.
- [ ] Descuento automático al vender (trabajo en segundo plano), mermas, compras, conteo físico.
- [ ] Alertas de existencia baja.

### Sprint 2.7 — Reportes y piloto en sala

- [ ] Reportes: ventas por día, hora, platillo, mesero, canal y forma de pago; tiempos de cocina; cancelaciones.
- [ ] Capacitación por rol y cuatro semanas de operación completa con seguimiento semanal.

### Criterio de terminado

1. Cuatro semanas de operación completa sin volver a papel ni a otro sistema.
2. Todos los cortes Z cuadran o la diferencia tiene explicación registrada.
3. Ninguna comanda perdida entre sala y cocina.
4. Se publica la versión `v0.2.0`.

## Fase 3 — Integraciones, facturación y móvil (4 a 6 meses)

Cada bloque empieza con investigación (`/buscador`) y un ADR, porque depende de terceros.

- **3.1 Facturación CFDI 4.0:** ADR del PAC; datos fiscales de la empresa y certificados; portal de autofacturación
  con el código del ticket; factura global; cancelación; complemento de pago si aplica.
- **3.2 Pagos:** ADR de pasarela y terminales; pago en línea en `apps/pedidos`; terminal en mesa o caja; conciliación.
- **3.3 Plataformas de reparto:** ADR (API directa de cada plataforma o agregador); recepción automática de pedidos;
  sincronización de menú, precios y agotados; estados de vuelta a la plataforma.
- **3.4 Reparto propio:** asignación de repartidores, vista del repartidor, cobro en efectivo, seguimiento para el cliente.
- **3.5 App móvil del cliente (Expo):** volver a pedir, notificaciones del estado, direcciones guardadas, lealtad básica.
- **3.6 Modo sin conexión:** hub local dentro de `apps/desktop`; la sala, la cocina y la caja siguen operando sin
  internet y sincronizan al volver.
- **3.7 Operación y seguridad:** monitoreo de errores, ambientes separados, revisión de seguridad, plan de recuperación probado.

### Criterio de terminado

1. Un mes con facturación y pagos sin intervención manual.
2. Pedidos de al menos una plataforma entran solos a cocina.
3. Una caída de internet de prueba de 30 minutos sin detener la operación.
4. Se publica la versión `v1.0.0`.

## Qué debes tener en cuenta

### Técnico

- **El precio es sagrado.** Se calcula en un solo lugar (Go) y la vista previa se prueba con los mismos casos.
- **El contrato va primero.** Cambiar `contracts/` antes que el código evita que backend y pantallas se separen.
- **La operación manda.** Si el personal no lo puede usar con prisa y de pie, no está terminado.
- **Separación por empresa desde la primera tabla.** Una fuga de datos entre restaurantes mata el producto.
- **Redes malas son lo normal.** Idempotencia y reintentos en todo; la tablet que se reconecta no pierde nada.

### Aprendizaje

- Go: la concurrencia (WebSocket, trabajos) aparece en el sprint 1.5; con calma y `go test -race`.
- React: TanStack Query y Router aparecen en 1.3; se explican con las pantallas reales.
- Escribe tú una función pequeña por sprint, con Claude Code como revisor.

### Negocio, legal y seguridad

- Registrar la marca (P-003), aviso de privacidad (datos de clientes y domicilios), términos de uso.
- Los datos fiscales y certificados CSD son tan delicados como el dinero: nunca en el repo ni en logs.
- Verificación en dos pasos en GitHub, VPS, PAC, pasarela y plataformas.

## Riesgos y cómo mitigarlos

| Riesgo | Señal de alerta | Mitigación |
|---|---|---|
| Precio distinto entre lo que ve el cliente y lo que se cobra | Avisos de «revisar» en pedidos | Un solo cálculo en Go + casos compartidos; vista previa marcada como tal |
| El personal no adopta el sistema | Regresan a papel en hora pico | Casos de uso validados antes de programar; piloto por partes; capacitación por rol |
| Caída de internet en servicio | Comandas que no llegan | Fase 2: impresión local de respaldo; fase 3: hub local |
| Fuga de datos entre empresas | Una prueba de separación falla | RLS + filtro en código + prueba por consulta |
| Dependencia de terceros (plataformas, PAC) | Cambian su API o sus requisitos | Adaptadores detrás de interfaces; ADR con fecha y fuentes; revisar cada fase |
| Alcance que crece | Ideas nuevas antes de cerrar la fase | Lista para la fase siguiente en pendientes; la actual no cambia |
| Pérdida de datos | Respaldo nunca restaurado | Respaldos diarios y restauración de prueba mensual |
| Conflicto de marca | Oposición o marca registrada por otro | Búsqueda en el IMPI antes de diseñar el logo final (P-003) |

## Después del plan: fase 4

- **SaaS:** alta de restaurantes por su cuenta, planes y cobro de suscripción, panel del superadministrador.
- **Cliente:** reservaciones, lealtad y cupones, menú con QR en mesa y pago desde la mesa.
- **Dueño:** analítica (platillos estrella, horas pico, costo de recetas), varias sucursales, compras a proveedores.
- **Integraciones:** contabilidad, WhatsApp con catálogo, kioscos de autoservicio.

## Checklist para la primera sesión

- [ ] Leíste `CLAUDE.md`, este plan y los ADR 0001 a 0017.
- [x] Decidiste qué repositorio usar (P-002): `bayalad7/umami`.
- [ ] Tienes a la mano el menú actual, el tarifario y cómo opera hoy El Machín (para el sprint 0.3).

Primer mensaje sugerido para Claude Code (con `/model opus` y `/effort high`):

```
/iniciar-sesion
/sesion 0.1.1
```
