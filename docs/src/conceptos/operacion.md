# Operación: roles, modalidades y canales

Este documento es el mapa de cómo se trabaja en un restaurante con Umami. La primera parte es general (vale para
cualquier restaurante); la segunda es la **operación real de El Machín**, sacada de la entrevista con Benjamín en la
sesión 0.3.1 (28 nov 2026). Cada flujo es un caso de uso en [Casos de uso](../casos/README.md).

## Dos formas de atender (pueden convivir)

| Modelo | Quién toma la orden | Mesas | Cobro |
|---|---|---|---|
| **Servicio en mesa** | Mesero (celular, tablet, estación fija o caja) | Sí; una orden puede unir varias mesas | Al final; único o separado por cuentas |
| **Mostrador** | Cajero | No (número de turno o nombre) | Antes o después de preparar |

## Modalidades y canales

```text
Canal ──► sala · mostrador · web (apps/pedidos) · WhatsApp · teléfono · Rappi · Uber Eats · DiDi Food
Modalidad ──► comer aquí · para recoger · a domicilio
```

Cualquier canal puede llegar con cualquier modalidad que tenga sentido (una plataforma casi siempre es domicilio o
recoger). Todos terminan en el mismo flujo de cocina y caja.

## Flujo por rol (resumen)

| Rol | Flujos felices | Casos de error |
|---|---|---|
| Cliente | CU-001 domicilio por la web · CU-002 recoger programado · CU-003 seguimiento · CU-019 autofactura | CU-034 duplicado · CU-035 fuera de horario |
| Cajero (y quien atiende pedidos) | CU-004 recibir pedido en línea · CU-005 capturar de WhatsApp o teléfono · CU-006 mostrador · CU-012 abrir turno · CU-013 cobrar · CU-014 dividir · CU-015 salidas · CU-016 corte · CU-017 pedir repartidor · CU-020 facturar | CU-027 sin atender · CU-030 mucha carga · CU-031 transferencia · CU-032 corte · CU-033 envío |
| Mesero | CU-007 abrir mesa · CU-008 otra tanda · CU-014 dividir | CU-026 mal capturado · CU-029 cancelar platillo |
| Cocinero / bartender | CU-009 preparar y marcar listo · CU-010 programados · CU-011 agotado | CU-028 se acabó con pedidos |
| Repartidor (del proveedor) | CU-018 liquidar | CU-033 envío |
| Administrador | CU-021 factura global · CU-022 precios · CU-023 personal · CU-024 autorizar · CU-025 horarios | — |

## Operación real de El Machín (hoy)

### Cómo se atiende

- **Comer aquí:** en un **espacio provisional con hasta 5 mesas**; se cobra al final. Se planea un **local formal**
  a corto plazo (más mesas, tablets, plataformas).
- **Mostrador:** ya existe; unos pagan al pedir y otros al recibir.
- **Para recoger:** pagan por transferencia antes o al recoger (efectivo o transferencia).
- **A domicilio:** pagan al recibir en efectivo o transfieren antes (pedido + envío).
- **Cuándo piden:** de todo: programado con días de anticipación, el mismo día con hora y «lo antes posible».
- **Días y horas de pedidos en línea** (configuración de la app provisional): jueves a sábado, 13:00 a 17:00 cada
  media hora, hora de corte 21 h. Falta confirmar si es la operación real (P-031).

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
  distancia máxima**. La tarifa de lluvia aplica **cuando el proveedor la pide**.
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

## Por verificar

- **El envío, ¿aparte del consumo?** Propuesta: registrar el envío aparte de la venta del restaurante, porque se le
  paga al proveedor. Cómo se factura cuando el cliente se lo paga al negocio se verifica en P-034.

## Reglas transversales (confirmadas en 0.3.1)

- Un artículo ya enviado a cocina **no se borra**: se cancela con motivo. Si ya se preparó se sigue cobrando, salvo
  autorización del administrador.
- Un precio se congela al pedir el artículo. Si el cliente cambia una opción (por ejemplo, el marisco), se calcula y
  se congela el precio de la nueva versión del artículo; el anterior queda guardado (CU-028).
- Un producto u opción agotada desaparece de todos los canales al mismo tiempo (incluidas plataformas, fase 3).
- Las cancelaciones, descuentos, reaperturas de cuenta, salidas de caja y diferencias de corte quedan en la bitácora
  de auditoría y las autoriza **solo el administrador**.
- Toda orden registra su canal real y **quién la atendió**.
