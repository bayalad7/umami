# Alta de un negocio nuevo

Qué hay que **configurar** para que un restaurante distinto de El Machín use Umami. Todo lo de esta lista es **datos y
configuración**: ningún paso pide cambiar código, agregar campos ni crear una rama. Si algo del negocio no cabe en esta
lista, es una señal para ajustar el modelo (ADR), no para escribir una excepción.

Hoy el alta la hace Claude o el equipo de Umami; en la fase 4 (SaaS) la hará el propio negocio desde `apps/web`. El
detalle de cada tabla está en [Modelo de datos v1](modelo-de-datos.md); como ejemplo completo, el
[piloto de El Machín](../pilotos/el-machin.md).

## Lista de alta

| # | Qué se configura | Dónde queda | Quién |
|---|---|---|---|
| 1 | **Empresa:** nombre, razón social, RFC, plan | `companies` | `SUP` |
| 2 | **Sucursales:** nombre, prefijo de folio, zona horaria, a qué hora empieza el día de operación, domicilio | `branches` | `SUP` o `ADM` |
| 3 | **Reglas de la sucursal:** horarios y días de pedidos en línea, hora de corte, minutos de preparación, anticipación máxima, formas de pago por modalidad (desde la 1.4.3, por la API o con `--ordering` en la semilla); cuenta para transferir y WhatsApp de la sucursal (desde la 1.4.6, solo por la API: son datos reales y no van en un archivo del repositorio); avisos de pedido sin atender (1.5) | `branch_settings`, `branch_payment_options`, `branch_transfer_accounts`, `service_hours`, `closed_days` | `ADM` |
| 4 | **Personal:** usuarios, su rol en cada sucursal y si pueden «Atender pedidos»; PIN temporal de cada quien (desde la 1.2.3, por la API: `POST …/staff`; quien tiene correo, por invitación desde la 1.3.4) | `users`, `memberships`, `membership_roles`, `staff_pins` | `ADM` |
| 5 | **Dispositivos:** tablets, pantallas de cocina y cajas, registrados y emparejados con un código (desde la 1.2.3, por la API) | `devices`, `device_pairing_codes` | `ADM` |
| 6 | **Estaciones:** cuáles hay (frío, caliente, barra…), cuándo se considera retrasada una comanda y qué pantalla muestra cuáles | `stations`, `device_stations` | `ADM` |
| 7 | **Menú de la empresa:** categorías, productos, variantes, grupos de opciones y reglas de precio. Debe quedar **sin combinaciones sin precio por error** y sin reglas que se traslapen | `categories` … `price_rules` | `ADM` |
| 8 | **Ajustes por sucursal:** qué productos vende cada una y si cambia algún precio | `branch_products`, `branch_price_overrides` | `ADM` |
| 9 | **Impuestos:** tasa de cada tipo de producto y claves del SAT | `tax_profiles` | `ADM` |
| 10 | **Sala** (si hay): zonas y mesas | `areas`, `dining_tables` | `ADM` |
| 11 | **Cajas y formas de pago:** cajas y qué formas de pago se aceptan | `cash_registers` | `ADM` |
| 12 | **Reparto** (si hay): ubicación de la sucursal (de ahí sale el reparto), factor de calles, distancia máxima, tarifario normal y de lluvia y cuánto dura la lluvia (desde la 1.4.5, por la API o con `--delivery` y `--origin` en la semilla); repartidores o proveedor (3.4) | `branches`, `delivery_settings`, `delivery_rate_*`, `couriers` | `ADM` |
| 13 | **Canales:** WhatsApp y, en la fase 3, plataformas | `channel_accounts` | `ADM` |
| 14 | **Facturación** (fase 3): certificados, PAC y series. Los secretos van al gestor de secretos, nunca a la base ni al repositorio | `invoicing`, secretos del servidor | `ADM` |

## Prueba de aceptación del menú

Antes de abrir al público, el negocio prueba su menú como se probó el de El Machín:

1. Un `catalog.json` (el formato de `contracts/examples/pricing/`) con su menú.
2. Casos de precio de sus platillos más vendidos, de los más raros y de los que **no** deben ofrecerse, con el importe
   sacado de **su carta impresa**, no del sistema.
3. `node contracts/examples/pricing/verify.mjs` sin fallas.

Los menús y casos **de ejemplo** que se suben al repositorio son ficticios o públicos y no llevan datos de clientes
(regla «Datos reales» de `CLAUDE.md`); el menú real de un negocio nuevo vive en su base de datos.

## Si algo no cabe

1. Se escribe como un caso de uso (`docs/src/casos/`) con el negocio que lo pide.
2. Se revisa si es una **configuración** que faltaba, un **tipo nuevo de condición o de ajuste** en el modelo (como
   `allow_repeats` o los ajustes por sucursal) o algo propio de un solo negocio.
3. Lo propio de un solo negocio **no entra al producto**: se resuelve con configuración o se aplaza (pendiente).
4. Si cambia el modelo, se decide con un ADR y se prueba con **más de un catálogo** de ejemplo.
