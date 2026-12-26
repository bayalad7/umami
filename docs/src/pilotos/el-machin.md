# Piloto: Mariscos El Machín

Lo que es **propio de El Machín**: cómo opera hoy y qué decidió Benjamín en la entrevista de la sesión 0.3.1 (28 nov 2026).
No es el comportamiento de Umami para todos los restaurantes: eso vive en [Operación](../conceptos/operacion.md), en los
[casos de uso](../casos/README.md) y en [Estados y transiciones](../conceptos/estados.md). Aquí está lo que un
negocio nuevo tendría que **configurar** a su manera (ver [Alta de un negocio nuevo](../conceptos/alta-de-un-negocio.md)).

## Qué es del piloto y qué es del producto

| Del piloto (este documento) | Del producto (configurable o general) |
|---|---|
| Menú, precios y mariscos | Catálogo con variantes, opciones y reglas de precio (ADR-0022) |
| Jueves a sábado, 13:00 a 17:00, corte a las 21 h | Horarios y hora de corte por sucursal |
| Cuatro personas atienden por WhatsApp | El permiso «Atender pedidos» y el panel de pedidos |
| Reparto por un proveedor externo con su tarifario | Tarifas de envío por sucursal, repartidor propio o de proveedor |
| Solo efectivo y transferencia | Formas de pago por sucursal (tarjeta en la 3.2) |
| Frío, caliente y barra; 20, 20 y 10 min de retraso | Estaciones y umbrales por sucursal |
| Folio `MACH-AAAAMMDD-###` | Prefijo de folio por sucursal |

## Cómo opera hoy

### Cómo se atiende

- **Comer aquí:** en un **espacio provisional con hasta 5 mesas**; se cobra al final. Se planea un **local formal**
  a corto plazo (más mesas, tablets, plataformas).
- **Mostrador:** ya existe; unos pagan al pedir y otros al recibir.
- **Para recoger:** pagan por transferencia antes o al recoger (efectivo o transferencia).
- **A domicilio:** pagan al recibir en efectivo o transfieren antes (pedido + envío).
- **Cuándo piden:** de todo: programado con días de anticipación, el mismo día con hora y «lo antes posible».
- **Días y horas de pedidos en línea** (configuración de la app provisional): jueves a sábado, 13:00 a 17:00 cada
  media hora, hora de corte 21 h. Benjamín confirmó los días y horas el 2026-11-29 y, el 2026-12-25, qué es el corte:
  hasta las 21 h se aceptan pedidos programados para el siguiente día de servicio. El mismo día se puede pedir en la
  mañana (ADR-0030). La semilla los carga de `contracts/examples/ordering/el-machin.json`.

### Canales

| Canal | Hoy | Con Umami |
|---|---|---|
| Web provisional | Arma el mensaje y lo manda por WhatsApp a uno de los cuatro | La orden llega directo al panel de pedidos (CU-001, CU-004) |
| WhatsApp escrito a mano | Se copia al grupo de WhatsApp | Se captura con las mismas opciones que la web (CU-005) |
| Teléfono y en persona | Papel o de palabra | Captura (CU-005) o mostrador (CU-006) |
| Plataformas | No están | Entran con el local nuevo (fase 3) |

### Quién atiende

- **Cuatro personas** ofrecen el menú por WhatsApp a sus conocidos. Cada una confirma a sus clientes y pasa el pedido
  completo a un **grupo de WhatsApp** donde están las cuatro.
- Los **«grupos» de clientes** de la app provisional (bachillerato, primaria, futbol, familia…) servían para saber de
  quién o de qué conocido era el pedido. En Umami se reemplazan por el **alias** del cliente y por **quién atendió**
  la orden.
- Con Umami tendrán **roles fijos** (caja, cocina, mesero), y además **los cuatro pueden capturar y confirmar los
  pedidos de sus clientes**, sea cual sea su rol: es un permiso aparte («Atender pedidos»), no un rol. Benjamín es el
  administrador y **solo él autoriza** lo
  delicado (CU-024).
- El menú y los precios los cambia Benjamín, rara vez (CU-022).

### Sala

- La orden se toma en papel o por WhatsApp. Con Umami debe poder tomarse **desde cualquier dispositivo**: celular,
  tablet, una estación fija o la caja (CU-007).
- Piden **por tandas**, **juntan mesas** y **dividen la cuenta** por platillo, en partes iguales o por montos libres
  (CU-008, CU-014).
- **Propina** libre: en efectivo o sumada al pago; se junta y se reparte entre todos (CU-013, CU-016).
- **Cancelar:** si no se ha preparado, se quita; si ya se preparó, se cobra (CU-029).
- Los bocetos de mesero se quedan como están, con tiempos de entradas y fuertes.

### Cocina y barra

- Hoy lo frío y la barra están juntos y la cocina caliente aparte; la meta son **tres estaciones**: frío (ceviches,
  aguachiles, tahitianas, tostiaguachiles), caliente (tacos empanizados) y barra (micheladas y refrescos) (CU-009).
- Se enteran por el grupo de WhatsApp, por comandas de papel o de palabra.
- Los tiempos de preparación varían mucho. Los **programados se dejan listos antes**; lo que se pide al momento se
  prepara al momento (CU-010).
- Cuando algo se acaba, **cocina avisa a los cuatro** (CU-011); si había pedidos con eso, se ofrece un cambio
  (CU-028).
- Pantallas: tablets por estación; mientras no haya, los celulares de cada quien. El boceto se queda como está.

### Caja

- **Una sola persona** maneja la caja, con **fondo inicial** para cambio (CU-012).
- Formas de pago: **efectivo y transferencia** (se confirma revisando la app del banco). Sin terminal de tarjeta por
  ahora (CU-013, CU-031).
- Del efectivo se **paga a proveedores** (CU-015).
- **Corte:** se cuentan efectivo y transferencias y se comparan con los pedidos (CU-016, CU-032).
- El boceto de cobro se queda como está.

### Reparto

- Lo hace un **proveedor externo**; se le pasa el pedido por WhatsApp con su plantilla (CU-017).
- El tarifario de la app provisional sigue igual: tabla normal y de lluvia, km extra, línea recta × 1.3, **sin
  distancia máxima**. La tarifa de lluvia aplica **cuando el proveedor la pide**. Está en
  `contracts/examples/delivery/el-machin.json` y la carga la semilla (`--delivery`, 1.4.5). La ubicación real del
  restaurante vive fuera de git, en `docs/datos/`; el archivo de ejemplo usa un punto inventado.
- **Efectivo al recibir:** el repartidor le paga el pedido al negocio al recogerlo y le cobra al cliente pedido +
  envío. **Transferencia:** el cliente transfiere pedido + envío y el negocio le paga el envío al repartidor
  (CU-018).

### Facturación

- La piden **a veces**; hoy se hace a mano en el portal del SAT y el contador hace la **factura global**.
- Con Umami: **autofactura** del cliente y también **desde caja** (CU-019, CU-020, CU-021).

### Lo que más falla hoy

| Problema | Caso que lo atiende |
|---|---|
| **Errores al anotar** (el que más duele) | CU-026, CU-005 |
| Pedidos perdidos en WhatsApp | CU-027, CU-004 |
| Cobros que no cuadran | CU-016, CU-031, CU-032 |
| Se vende algo agotado | CU-011, CU-028 |
| Retrasos sin aviso | CU-030, CU-003 |
| Mal cálculo del envío | CU-033, CU-017 |

## Semilla: el menú en Umami (sesión 1.1.4)

El menú de El Machín se carga con la semilla, a partir de `contracts/examples/pricing/el-machin/catalog.json`. Ese
archivo sale del menú público de la app provisional (`menu-default.json` del repositorio `el-machin`) con
`build-catalog.mjs`, y `verify.mjs --menu` comprueba que reproduce las 150 combinaciones del menú original.
`menu-default.json` **no se copia** al repositorio, porque trae nombres y un teléfono del personal.

```bash
scripts/servicios/semilla.sh    # lee .env, prepara la base y corre lo de abajo
# o a mano, con las variables de .env exportadas:
go run ./backend/cmd/seed --catalog contracts/examples/pricing/el-machin/catalog.json \
  --company "Mariscos El Machín" --branch Matriz --folio MACH
```

Con `--slug`, `--logo-url` y `--brand-color` deja también la página de pedidos (1.4.1,
[Base de datos](../desarrollo/entorno/base-de-datos.md)). La dirección, el logo y el color de El Machín los decide
Benjamín antes del piloto (P-091).

Lo que carga:
- 16 productos en 9 secciones, 26 presentaciones, 19 grupos, 65 opciones, 77 reglas de precio y 116 condiciones;
- un perfil «IVA 16 %», objeto de impuesto 02, con su renglón de `c_TasaOCuota`;
- una sucursal con tres estaciones: barra fría (20 min), cocina caliente (20 min) y barra de bebidas (10 min);
- la versión 1 del menú.

Avisa de 3 productos con combinaciones sin precio, que son a propósito (por ejemplo, no hay aguachile mariposa de
pulpo solo). La prueba `TestImportedCatalogsReproduceSharedCases` comprueba que el menú cargado en la base da exactamente
lo que dicen todos los casos de `el-machin/`.

**Valores supuestos, por confirmar con la operación real:** el día de operación empieza a las **05:00**
(`--day-start`; P-061) y los minutos para marcar una comanda como retrasada son los de fábrica (P-035). El nombre y el
prefijo de folio de la sucursal (`Matriz`, `MACH`) también se pueden cambiar después.

## Por verificar

- **¿Cómo se factura el envío?** Ya se decidió (sesión 0.3.2) que el envío **no entra a la cuenta** del restaurante: el
  repartidor lo cobra, o el negocio lo paga al proveedor. Falta verificar cómo se factura cuando el cliente se lo paga
  al negocio por transferencia (P-034).

