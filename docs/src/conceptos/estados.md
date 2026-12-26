# Estados y transiciones

Cómo cambia de estado cada cosa que Umami guarda mientras un restaurante opera: la **orden**, sus **artículos**, las
**comandas**, la **cuenta**, los **pagos**, la **entrega** y el **turno**. Sale de los 35 casos de uso validados
([Casos de uso](../casos/README.md)) y es la base del modelo de datos (0.3.3) y de los eventos (0.3.4).

Los nombres técnicos van en inglés (ADR-0016); en la interfaz se usa el texto en español de cada estado.

## Cómo leer este documento

**Quién puede** usa estas claves:

| Clave | Quién |
|---|---|
| `CLI` | El cliente, desde la web de pedidos |
| `MES` | Mesero |
| `COC` / `BAR` | Cocinero y bartender, solo en su estación |
| `CAJ` | Cajero |
| `AP` | Cualquier persona con el permiso «Atender pedidos» (en El Machín, las cuatro; CU-004, CU-005, P-036) |
| `ADM` | Administrador. «**PIN ADM**» = la acción pide su autorización (CU-024) |
| `SIS` | El sistema: una regla o el reloj, sin persona |

El repartidor del proveedor **no usa Umami** (CU-017): quien registra lo que pasa con una entrega es `AP` o `CAJ`.

### Reglas que valen para todas las transiciones

1. **El estado de origen se comprueba al cambiar.** La acción toma el candado de la orden (`SELECT … FOR UPDATE`), lee cómo
   está y solo entonces decide ([ADR-0035](../adr/0035-estados-del-pedido-pagos-y-bitacora.md)). Si dos personas confirman a la vez
   (CU-004), una gana y la otra recibe el error «Este pedido ya lo confirmó otra persona».
2. **Cada transición deja un evento** (columna «Evento») **en la misma transacción** que el cambio. Cómo se reparte a
   las pantallas lo decide ADR-0006; el contrato de cada evento se escribe en 0.3.4. Todo evento lleva `company_id`,
   `branch_id`, el id de la cosa, quién lo hizo y cuándo.
3. **Las acciones de la persona llevan llave de idempotencia** (ADR-0013): repetir un toque o reintentar con mala red no
   repite la transición (CU-034).
4. **Nada se borra:** lo cancelado, anulado o reabierto queda con motivo, persona, hora y quién autorizó (bitácora de
   auditoría, reglas transversales de [Operación](operacion.md)).
5. **Toda transición cita los casos** que la justifican; si una no tiene caso, está marcada como hueco (§Huecos).

### Estado frente a condición

- Un **estado** se guarda, cambia por una acción (de una persona o del sistema) y tiene evento.
- Una **condición** se **calcula** a partir de un estado, el reloj o el dinero; no se guarda. Solo cuando empieza se
  publica un evento (para avisar), que genera un trabajo del sistema.

Esto responde la pregunta de P-023: **«retrasado» es una condición, no un estado** (§Condiciones).

## Orden

La orden es un servicio completo: una mesa, una venta de mostrador o un pedido (web, WhatsApp, teléfono). **La
aceptación del pedido en línea es el tramo inicial de la orden** (`received` → `open` o `rejected`), no una máquina
aparte.

```mermaid
stateDiagram-v2
    state "Recibida" as received
    state "Rechazada" as rejected
    state "Abierta" as open
    state "Cerrada" as closed
    state "Cancelada" as cancelled

    [*] --> received : O1 el cliente envía
    [*] --> open : O2 el personal la abre
    received --> open : O3 confirmar
    received --> rejected : O4 rechazar
    open --> closed : O5 se entregó y se pagó
    open --> cancelled : O6 cancelar
    closed --> open : O7 reabrir
    rejected --> [*]
    cancelled --> [*]
```

| Id | De → A | Qué pasa | Quién | Autoriza | Evento | Casos |
|---|---|---|---|---|---|---|
| O1 | — → `received` | Llega un pedido de la web, con su llave de idempotencia; se rechaza si la hora no está disponible, los pedidos están pausados o hay un platillo agotado | `CLI` | — | `order.received` | CU-001, CU-002, CU-034, CU-035, CU-025 |
| O2 | — → `open` | El personal abre una mesa, una venta de mostrador o captura un pedido de WhatsApp o teléfono; quien la abre queda como «quién atendió» y se considera confirmada | `MES`, `CAJ`, `AP` | — | `order.opened` | CU-005, CU-006, CU-007 |
| O3 | `received` → `open` | Confirmar: fija «quién atendió» y la hora estimada; los artículos pasan solos a la cocina (A3), salvo retención (§Condiciones) | `AP` | — | `order.confirmed` | CU-004 |
| O4 | `received` → `rejected` | Rechazar con motivo; el cliente recibe el motivo. Final | `AP` | — | `order.rejected` | CU-004 |
| O5 | `open` → `closed` | Automática cuando todos los artículos no cancelados están entregados (o la entrega está entregada) **y** todas las cuentas pagadas | `SIS` | — | `order.closed` | CU-006, CU-013, CU-017, CU-018 |
| O6 | `open` → `cancelled` | Cancelar la orden con motivo («El cliente no esperó», «Pago no recibido», «Se acabó»). Solo si ningún artículo se preparó, o con autorización si se preparó (los artículos preparados se anulan con A9). Si ya había un pago confirmado, crea la devolución (P6). Una entrega fallida que no se reintenta (E8) se anula siempre con PIN ADM. Final | `AP`, `MES`, `CAJ` | PIN ADM si hubo artículos preparados o entrega fallida | `order.cancelled` | CU-028, CU-029, CU-030, CU-031 |
| O7 | `closed` → `open` | Reabrir la orden para corregir una cuenta cobrada | `ADM` | PIN ADM | `order.reopened` | CU-024 |

**Cambios dentro de `open`** (no cambian el estado, sí dejan evento): cambiar la hora estimada (`order.promised_changed`,
CU-030), corregir la ubicación o el envío (`order.fee_changed`, CU-033), unir o cambiar mesas (`order.tables_changed`,
CU-007, CU-008) y pedir la cuenta (`order.bill_requested`, CU-013).

**Qué está implementado (sesión 1.5.2, [ADR-0035](../adr/0035-estados-del-pedido-pagos-y-bitacora.md)):** para los pedidos de la web, O1
(1.4.3) y O3 a O6, con la hora estimada (`order.promised_changed`). La tabla está en `internal/ordering/transitions.go`; cada acción es una
ruta de `/v1/branches/{branch_id}/orders/{order_id}/…`. Falta O2 (captura en la 1.5.5; mesas y mostrador en la 2.2), O7 (2.4) y los demás
cambios dentro de `open`. Cinco precisiones:

- O3 no se permite mientras el **envío esté por confirmar** (`DELIVERY_FEE_PENDING`). Corregirlo llega en la 1.5.5.
- O6 no se permite con el pedido **en camino**: primero se entrega o se marca «No se pudo entregar». La hacen `ADM`, `CAJ` y `AP`; el
  mesero sin «Atender pedidos», cuando haya mesas.
- El evento de O5 lleva a la persona cuya acción cerró la orden, aunque la cierre el sistema.
- O4 deja la entrega de un pedido a domicilio en `cancelled`, sin evento: `delivery.created` (E1) nunca se publicó.
- La hora estimada es un rango de hasta 3 horas.

### El pedido completo, mientras no haya pantalla de cocina

Hasta la 2.3 nadie marca platillo por platillo: quien atiende (`AP`) avanza **el pedido completo** desde el panel, y todos sus
artículos cambian juntos (decisión de Benjamín, 2026-12-25). Son las mismas transiciones del artículo, con **un evento de la
orden** en lugar de uno por artículo:

| De → A (todos los artículos) | Qué hace quien atiende | Transición del artículo | Evento |
|---|---|---|---|
| `draft` → `pending` | Nada: pasa solo al confirmar, o al soltarse la retención | A3 | `order.confirmed` u `order.released` |
| `pending` → `preparing` | «Empezar a preparar» | A4 | `order.preparing` |
| `preparing` → `ready` | «Marcar listo» | A5 | `order.ready` |
| `ready` → `preparing` | «Regresar a preparación», si no ha salido ni se ha entregado | A6 | `order.reverted` |
| `ready` → `delivered` | «Entregado» a quien recoge | A7 | `order.delivered` |

A domicilio, los artículos pasan a `delivered` con la entrega (E4) y el evento es el de ella. Cuando la cocina tenga su pantalla,
los avances vendrán de sus comandas.

Así avanza hoy un pedido de la web, con la acción de cada paso. «Autorizar» es el PIN del administrador:

```mermaid
stateDiagram-v2
    state "Recibido" as rec
    state "Esperando transferencia" as held
    state "En cola" as pend
    state "En preparación" as prep
    state "Listo" as ready
    state "Repartidor en camino" as out
    state "Entregado, por cobrar" as due
    state "Entregado y pagado" as closed
    state "Cancelado" as cancelled

    [*] --> rec
    rec --> pend : confirmar
    rec --> held : confirmar, si transfiere antes
    rec --> [*] : rechazar
    held --> pend : llegó, cambia a efectivo o autorizar
    held --> cancelled : cancelar
    pend --> prep : empezar a preparar
    pend --> cancelled : cancelar
    prep --> ready : marcar listo
    prep --> cancelled : cancelar, autorizar
    ready --> prep : regresar
    ready --> cancelled : cancelar, autorizar
    ready --> out : salió a entregar
    ready --> closed : entregar y cobrar
    ready --> due : entregar sin cobrar
    out --> closed : entregar, ya pagado
    out --> due : entregar sin cobrar
    out --> ready : no se pudo entregar
    due --> closed : cobrar o confirmar transferencia
    due --> cancelled : cancelar, autorizar
    closed --> [*]
    cancelled --> [*]
```

- «Pedir repartidor» se puede tocar desde que el pedido está en cola, y hace falta antes de «Salió a entregar».
- Si sale sin que el repartidor haya pagado (o sin la transferencia por adelantado), pide autorización.
- Al cancelar un pedido que ya se pagó queda una devolución pendiente (P6), que se confirma con autorización.

### La orden hacia el cliente

El cliente no ve los estados internos: ve una **proyección** (`CU-003`), que se calcula del estado de la orden, de sus
comandas y de la entrega:

| El cliente ve | Cuándo | Mensaje (CU-003) |
|---|---|---|
| Recibido | `received` | — |
| Rechazado | `rejected` | El motivo |
| Esperando tu transferencia | `open` retenida por pago por adelantado | «Tu pedido #132 espera tu transferencia de $710.00. En cuanto la veamos, lo preparamos.» |
| Confirmado | `open`, no retenida, y ninguna comanda ha empezado | «Tu pedido #132 ya está confirmado. Llega entre 14:00 y 14:10.» |
| En preparación | `open` y alguna comanda en `preparing` | «Tu pedido #132 ya está en preparación.» |
| Listo para recoger | Pickup y todas las comandas `ready` | «Tu pedido #132 está listo. Ya puedes pasar por él.» |
| Listo, esperando repartidor | Domicilio, todas las comandas `ready` y la entrega aún sin `out` | «Tu pedido #132 ya está listo. En cuanto salga el repartidor te avisamos.» |
| En camino | Entrega en `out` | «Tu pedido #132 va en camino. Llega entre 14:00 y 14:10.» |
| Entregado | `closed`, o la entrega `delivered` | — |
| Cancelado | `cancelled` | El motivo |

**Qué está implementado (sesión 1.5.2, ADR-0033 y ADR-0035):** los diez estados (`ordering.Progress.CustomerStatus`) y sus textos
(`apps/pedidos/src/tracking/describe.ts`), la hora estimada, la hora de cada paso, lo que falta pagar y el motivo. Una entrega que no se pudo
hacer vuelve a verse como «Listo, esperando repartidor»: el motivo es para el personal. Toda acción sube `orders.version`: es la `revision`
con la que la página descarta una respuesta atrasada. Los mensajes de WhatsApp llegan en la 1.5.3.

## Artículo de la orden

Un artículo es un platillo con sus opciones, cantidad, notas y precio congelado. **La unidad de verdad de la cocina es
el artículo**; la comanda se deriva de sus artículos (§Comanda). Los cinco estados con insignia son los de
`StatusBadge`; `draft` no lleva insignia (se ve «Sin enviar»).

```mermaid
stateDiagram-v2
    state "Sin enviar" as draft
    state "Pendiente" as pending
    state "En preparación" as preparing
    state "Listo" as ready
    state "Entregado" as delivered
    state "Cancelado" as cancelled

    [*] --> draft : A1 agregar
    draft --> [*] : A2 quitar
    draft --> pending : A3 enviar a cocina
    pending --> preparing : A4 empezar
    preparing --> ready : A5 marcar listo
    ready --> preparing : A6 regresar
    ready --> delivered : A7 entregar
    pending --> cancelled : A8 cancelar sin cobrar
    preparing --> cancelled : A9 cancelar
    ready --> cancelled : A9 cancelar
    delivered --> cancelled : A9 cancelar
    cancelled --> [*]
```

| Id | De → A | Qué pasa | Quién | Autoriza | Evento | Casos |
|---|---|---|---|---|---|---|
| A1 | — → `draft` | Agregar con todas las opciones obligatorias del producto (no se puede sin ellas); el servidor calcula y congela el precio | `CLI`, `MES`, `CAJ`, `AP` | — | — (no sale de la orden) | CU-001, CU-005, CU-007, CU-008, CU-026 |
| A2 | `draft` → — | Quitar un artículo que no se envió, sin motivo, **en una orden abierta por el personal** (O2). En un pedido en línea, quitar o cambiar un artículo deja `item.changed` con motivo | `MES`, `CAJ`, `AP` | — | — | CU-029 |
| A3 | `draft` → `pending` | Enviar a cocina, **por tiempos** (entradas, fuertes): crea una comanda por estación (K1). En un pedido en línea es automática al confirmar (O3) | `MES`, `CAJ`, `AP`; `SIS` en línea | — | `item.sent` | CU-007, CU-008, CU-009, CU-004 |
| A4 | `pending` → `preparing` | Empezar el artículo o toda su comanda | `COC`, `BAR` | — | `item.started` | CU-009 |
| A5 | `preparing` → `ready` | Marcar listo; avisa al mesero o a quien atiende | `COC`, `BAR` | — | `item.ready` | CU-009 |
| A6 | `ready` → `preparing` | Regresar a preparación por error, solo durante unos minutos (valor de fábrica en P-035) y si no se ha entregado | `COC`, `BAR` | — | `item.reverted` | CU-009 |
| A7 | `ready` → `delivered` | Entregar: el mesero a la mesa, caja o `AP` al cliente que recoge; en domicilio se marcan solos cuando la entrega es `delivered` (E4) | `MES`, `CAJ`, `AP`; `SIS` en domicilio | — | `item.delivered` | CU-007, CU-006, CU-017 |
| A8 | `pending` → `cancelled` | Cancelar con motivo un artículo que no empezó: **no se cobra** (`charged = false`). También cubre «agotado: ofrecer cambio» (CU-028) | `MES`, `CAJ`, `AP` | — | `item.cancelled` | CU-029, CU-028, CU-030 |
| A9 | `preparing`, `ready`, `delivered` → `cancelled` | Cancelar con motivo un artículo ya preparado: queda `charged = true` (**se sigue cobrando**). Con autorización, `charged = false` (merma o cortesía) | `MES`, `CAJ`, `AP` | PIN ADM para no cobrarlo | `item.cancelled` | CU-029, CU-024, CU-006, CU-030 |

**Otros cambios en un artículo** (no cambian el estado): **cambiar una opción** mientras está `pending` o `draft`
(CU-028): recalcula el precio, guarda el anterior y deja `item.changed`; mover artículos entre mesas (`item.moved`,
CU-008).

**Reglas:**

- Un artículo enviado **no se borra**: A8 y A9 lo cancelan con motivo, persona y hora (CU-029).
- Un artículo cancelado se ve **tachado, con ícono y la palabra «Cancelado»**, distinto de «Retrasado» (P-023, caso 3).
- Un artículo cancelado con `charged = true` suma al total de la cuenta; con `charged = false`, no.
- El **plato fuerte retenido** es un artículo `draft` de ese tiempo: todavía no se envió, así que no cuenta para
  ningún retraso ni pone en rojo la mesa (P-023, caso 4; CU-037).

## Comanda

Es el conjunto de artículos enviados **juntos a una estación** (frío, caliente o barra). **Se deriva de sus artículos**:
cambia sola cuando cambian ellos; los botones «Empezar comanda» y «Marcar comanda lista» aplican la acción a todos sus
artículos no cancelados.

```mermaid
stateDiagram-v2
    state "Programada" as scheduled
    state "Pendiente" as pending
    state "En preparación" as preparing
    state "Lista" as ready
    state "Entregada" as completed
    state "Cancelada" as cancelled

    [*] --> pending : K1 enviar
    [*] --> scheduled : K1 enviar (programada)
    scheduled --> pending : K2 llega su hora
    pending --> preparing : K3 empieza un artículo
    preparing --> ready : K4 todos listos
    ready --> preparing : K5 regresar
    ready --> completed : K6 todos entregados
    ready --> cancelled : K7 sin artículos
    scheduled --> cancelled : K7 sin artículos
    pending --> cancelled : K7 sin artículos
    preparing --> cancelled : K7 sin artículos
    cancelled --> [*]
    completed --> [*]
```

| Id | De → A | Qué pasa | Quién | Evento | Casos |
|---|---|---|---|---|---|
| K1 | — → `pending` o `scheduled` | Se crea al enviar (A3): una comanda por estación, con los artículos de **ese** envío. Si la orden es programada, nace `scheduled`. El reloj de la comanda empieza **en 0** en este momento, sin heredar el tiempo de la mesa (P-023, caso 1) | `SIS` | `ticket.created` | CU-007, CU-008, CU-009, CU-010 |
| K2 | `scheduled` → `pending` | Llega la hora de preparar (hora de entrega menos el tiempo de preparación de la sucursal) | `SIS` | `ticket.released` | CU-010 |
| K3 | `pending` → `preparing` | Empieza el primer artículo (A4) | `SIS` | `ticket.started` | CU-009 |
| K4 | `preparing` → `ready` | Todos los artículos no cancelados están listos (A5); avisa al mesero y a caja | `SIS` | `ticket.ready` | CU-009 |
| K5 | `ready` → `preparing` | Un artículo regresa a preparación (A6) | `SIS` | `ticket.reverted` | CU-009 |
| K6 | `ready` → `completed` | Todos los artículos **no cancelados** están entregados (A7) | `SIS` | `ticket.completed` | CU-007 |
| K7 | `scheduled`, `pending`, `preparing`, `ready` → `cancelled` | Todos sus artículos se cancelaron (también si estaba lista y se cancela lo último que quedaba) | `SIS` | `ticket.cancelled` | CU-029, CU-028 |

**Reglas:**

- **Agregados:** cada envío crea comandas **nuevas** (CU-008); nunca se reabre una comanda. Si al enviar ya hay una
  comanda abierta de la misma orden y estación, la nueva se muestra **agrupada con la mesa y marcada «Agregado»**
  (`addition = true` en el evento), con su propio reloj en 0 (P-023, casos 1 y 2). Así no se fragmenta la mesa (como
  pasa en Loyverse) ni se pierde el contexto.
- Una estación puede mostrar las comandas de varias estaciones (CU-009).
- Una comanda `scheduled` aparece en «Programados de hoy», no en «Nuevas» (CU-010).

## Cuenta

Lo que paga una persona o grupo dentro de una orden. Toda orden empieza con **una** cuenta; dividir crea más.

```mermaid
stateDiagram-v2
    state "Abierta" as open
    state "Pagada" as paid
    state "Anulada" as void

    [*] --> open : C1 se abre con la orden
    open --> open : C2 dividir
    open --> paid : C3 pagos suman el total
    paid --> open : C4 reabrir
    open --> void : C5 sin nada que cobrar
    void --> [*]
```

| Id | De → A | Qué pasa | Quién | Autoriza | Evento | Casos |
|---|---|---|---|---|---|---|
| C1 | — → `open` | Se crea con la orden. También cuando se agrega un artículo y **todas las cuentas ya están pagadas**, o la orden está dividida y alguna ya tiene pagos: se abre una cuenta nueva solo con lo agregado, sin autorización (reabrir, C4, queda para corregir lo ya cobrado) | `SIS` | — | `check.opened` | CU-006, CU-007, CU-008 |
| C2 | `open` → `open` | Dividir: **por platillo**, **en partes iguales** o **por montos libres**. En partes iguales, el sobrante de centavos va a la primera cuenta. Lo ya cobrado se queda; se divide solo lo que falta. La suma de las cuentas es siempre el total de la orden | `MES`, `CAJ` | — | `check.split` | CU-014 |
| C3 | `open` → `paid` | Los pagos **confirmados** suman el total **del consumo** (el envío no es parte de la cuenta, ver abajo); imprime el ticket con el código de factura | `SIS` | — | `check.paid` | CU-013 |
| C4 | `paid` → `open` | Reabrir una cuenta cobrada (anula o corrige un pago) | `ADM` | PIN ADM | `check.reopened` | CU-024, CU-038 |
| C5 | `open` → `void` | La cuenta quedó sin nada que cobrar (todos sus artículos cancelados sin cobro) | `SIS` | — | `check.voided` | CU-029, CU-030 |

**Reglas:**

- Una orden `closed` no acepta artículos: lo que pida el cliente después es una orden nueva (o la reabre el administrador, O7).
- **Pagada a medias** es una condición (hay pagos confirmados y falta saldo), nunca un estado «pagada». Una cuenta no
  pasa a `paid` con saldo pendiente (P-023, caso 7).
- **Por cobrar:** orden con todo entregado y saldo pendiente (condición, CU-006). Impide el corte final (CU-016).
- La **propina** se registra por cuenta, aparte del consumo y sin IVA (CU-013, CU-014).
- **El envío no entra a la cuenta.** El total de la **orden** es consumo + envío (lo que ve el cliente); el total de la
  **cuenta** es solo el consumo, porque el envío es un cobro por cuenta del repartidor. En efectivo el envío nunca pasa
  por el negocio (el repartidor lo cobra y se lo queda). En transferencia, el cliente transfiere consumo + envío: al
  registrarse el pago se separa en la parte del consumo (se aplica a la cuenta) y la del envío (queda como «envío por
  pagar al repartidor» y se salda con la salida de caja de CU-015). Cómo se factura se verifica en P-034.

## Pago

Un cobro aplicado a una cuenta. El efectivo nace confirmado; la **transferencia** necesita que caja revise la app del
banco. Una **devolución** es un pago con `kind = refund`, que sigue la misma máquina.

```mermaid
stateDiagram-v2
    state "Por confirmar" as pending
    state "Confirmado" as confirmed
    state "Cancelado" as cancelled
    state "Anulado" as voided

    [*] --> confirmed : P1 efectivo
    [*] --> pending : P2 transferencia
    pending --> confirmed : P3 confirmar
    pending --> cancelled : P4 cancelar
    confirmed --> voided : P5 anular
    cancelled --> [*]
    voided --> [*]
```

| Id | De → A | Qué pasa | Quién | Autoriza | Evento | Casos |
|---|---|---|---|---|---|---|
| P1 | — → `confirmed` | Efectivo: con «Recibido» y cambio. También el efectivo que el repartidor entrega al negocio (`received_from = courier`), que el corte cuenta aparte | `CAJ` | — | `payment.confirmed` | CU-013, CU-018 |
| P2 | — → `pending` | Transferencia registrada: por caja, o por el sistema cuando el cliente elige pagar antes | `CAJ`, `AP`, `SIS` | — | `payment.registered` | CU-001, CU-013, CU-031 |
| — | `pending` → `pending` | «Aún no llega»: caja revisó el banco y no está. No cambia el estado; guarda quién revisó y cuándo | `CAJ` | — | `payment.not_arrived` | CU-031 |
| P3 | `pending` → `confirmed` | «Confirmar transferencia» después de ver que llegó en la app del banco. La captura del cliente **no** la confirma | `CAJ` | — | `payment.confirmed` | CU-013, CU-031 |
| P4 | `pending` → `cancelled` | No llegó: se cambia a efectivo, se cancela el pago o la orden («Pago no recibido») | `CAJ` | — | `payment.cancelled` | CU-031 |
| P5 | `confirmed` → `voided` | Anular un pago ya confirmado (error de captura, división que cambia). Reabre su cuenta (C4) | `ADM` | PIN ADM | `payment.voided` | CU-024, CU-038 |
| P6 | — → `pending` (`kind = refund`) → `confirmed` | Devolución: al cancelar una orden que ya tenía un pago confirmado queda **pendiente** y aparece en el corte; caja la confirma al devolver el dinero | `SIS`, `CAJ` | PIN ADM (D2) | `payment.refund_registered`, `payment.confirmed` | CU-028, CU-030 |

**Reglas:**

- Una transferencia sin confirmar **no cuenta** como cobrada ni cierra la cuenta (CU-013).
- **Implementado en la 1.5.2, para los pedidos de la web:** P1 (también `AP`, al entregar), P2 (la registra el sistema al confirmar el
  pedido), «Aún no llega», P3, P4 y P6. P5 y las cuentas llegan en la 2.4; hasta la 2.1, P3 no pide turno abierto (D3).
- **Cambiar a efectivo (P4) a domicilio solo se puede antes de entregar.** Después, el repartidor ya se fue sin cobrar: el cliente debe el
  consumo y el envío, y el pedido sigue por cobrar. Recibir ese efectivo llega con la caja (P-122).
- Las formas de pago usan el catálogo del SAT (efectivo `01`, transferencia `03`).
- Una venta de mostrador entregada y sin pagos sigue `open` hasta cobrarse (CU-006).

## Entrega

El viaje de una orden a domicilio. Lo hace un **proveedor externo**; Umami prepara el mensaje y registra lo que pasa.

```mermaid
stateDiagram-v2
    state "Por pedir" as pending
    state "Repartidor pedido" as requested
    state "En camino" as out
    state "Entregada" as delivered
    state "No entregada" as failed
    state "Cancelada" as cancelled

    [*] --> pending : E1 se confirma la orden
    pending --> requested : E2 pedir repartidor
    requested --> out : E3 salió a entregar
    out --> delivered : E4 entregado
    out --> failed : E5 no se pudo entregar
    failed --> requested : E7 reintentar
    failed --> cancelled : E8 anular
    pending --> cancelled : E6 cancelar
    requested --> cancelled : E6 cancelar
    delivered --> [*]
    cancelled --> [*]
```

| Id | De → A | Qué pasa | Quién | Autoriza | Evento | Casos |
|---|---|---|---|---|---|---|
| E1 | — → `pending` | Al confirmar una orden a domicilio (O3 u O2) | `SIS` | — | `delivery.created` | CU-001, CU-017 |
| E2 | `pending` → `requested` | «Pedir repartidor»: arma el mensaje con folio, domicilio, teléfono, total y quién cobra qué; se manda por WhatsApp | `AP`, `CAJ` | — | `delivery.requested` | CU-017 |
| E3 | `requested` → `out` | «Salió a entregar». Condiciones: todos los artículos no cancelados están `ready` y el cobro del repartidor está registrado (efectivo: P1 con `received_from = courier`; transferencia: pago confirmado y envío pagado) | `AP`, `CAJ` | PIN ADM para saltarse el cobro | `delivery.out` | CU-017, CU-018, CU-003 |
| E4 | `out` → `delivered` | «Entregado»: los artículos pasan a `delivered` (A7) | `AP`, `CAJ` | — | `delivery.delivered` | CU-017, CU-018 |
| E5 | `out` → `failed` | No se pudo entregar (nadie contesta, domicilio equivocado), con motivo | `AP`, `CAJ` | — | `delivery.failed` | CU-039 |
| E7 | `failed` → `requested` | Reintentar con otro repartidor, mientras la orden siga abierta: la **misma** entrega vuelve a pedirse y deja un nuevo intento con su propio costo (`delivery_attempts`); no se repite el cobro del pedido | `AP`, `CAJ` | — | `delivery.requested` | CU-039 |
| E8 | `failed` → `cancelled` | El cliente ya no lo quiere: **solo el administrador la anula** y es una **pérdida del negocio**. Anula con A9 (sin cobro) los artículos preparados, cancela la orden (O6) y, si ya había un pago confirmado, crea la devolución (P6) | `ADM` | PIN ADM | `delivery.cancelled` | CU-039, CU-024 |
| E6 | `pending`, `requested` → `cancelled` | La orden se cancela antes de que salga | `SIS` | — | `delivery.cancelled` | CU-030, CU-031 |

**Reglas:**

- Una entrega puede intentarse más de una vez (E7); lo que no se entrega se anula solo con el administrador (E8).
- El **envío** se calcula con el tarifario vigente y se puede corregir (1.5.5) mientras la entrega no esté `out`; deja el valor
  anterior, el nuevo, el motivo y quién (`order.fee_changed`, CU-033).
- Cuando el proveedor pide la tarifa de lluvia, aplica solo a órdenes nuevas (CU-017, CU-033). La encienden el cajero o el administrador; se apaga a mano o sola.
- Efectivo: el repartidor **paga el pedido** al recogerlo y cobra pedido + envío. Transferencia: el negocio le **paga el
  envío** (salida de caja, CU-015). Ver CU-018.
- **Implementado en la 1.5.2:** todas (E1 a E8). E3 todavía no revisa que se le haya pagado el envío, porque la salida de caja llega en la
  2.1; y cada reintento solo se cuenta (`deliveries.attempts`): el costo de cada viaje llega en la 3.4.

## Turno

El periodo de una caja, de la apertura al corte final.

```mermaid
stateDiagram-v2
    state "Abierto" as open
    state "Cerrado" as closed

    [*] --> open : S1 abrir con fondo
    open --> open : S2 corte parcial
    open --> closed : S3 corte final
    closed --> open : S4 reabrir
    closed --> [*]
```

| Id | De → A | Qué pasa | Quién | Autoriza | Evento | Casos |
|---|---|---|---|---|---|---|
| S1 | — → `open` | Abrir con el fondo contado. Solo un turno abierto por caja; si el de ayer sigue abierto, hay que hacer su corte primero | `CAJ` | — | `shift.opened` | CU-012 |
| S2 | `open` → `open` | Corte parcial (X): compara sin cerrar | `CAJ` | — | `shift.partial_cut` | CU-016 |
| S3 | `open` → `closed` | Corte final (Z). Condiciones: ninguna orden entregada con saldo pendiente y ninguna transferencia sin confirmar (o con autorización, quedan «pendientes»). Con diferencia, hace falta explicación y autorización | `CAJ` | PIN ADM si hay diferencia | `shift.closed` | CU-016, CU-032 |
| S4 | `closed` → `open` | Reabrir un turno cerrado por error | `ADM` | PIN ADM | `shift.reopened` | **hueco H3** |

**Movimientos de caja** (`cash_movement`): no tienen estados. Una salida (pago a proveedor, envío al repartidor, otro) se
registra con motivo y no se edita; las de proveedor y otras piden PIN ADM, el envío al repartidor no (CU-015).

**Efectivo esperado** (CU-016): fondo + ventas en efectivo cobradas en caja (importe de la venta, sin el cambio, y **sin**
los pagos con `received_from = courier`) + propinas en efectivo + efectivo recibido de repartidores (**solo** esos
pagos, para no contarlos dos veces) − salidas − devoluciones en efectivo.

Ejemplo: fondo $500.00 y una entrega en efectivo de $660.00 (el repartidor paga el pedido al recogerlo). Esperado:
$500.00 + $660.00 = **$1 160.00**, no $1 820.00.

## Autorización

La autorización del administrador para una acción delicada (CU-024, ADR-0026 §11). Es a la vez la solicitud y el
registro de quién pidió y quién autorizó. La tabla es `approvals`.

```mermaid
stateDiagram-v2
    state "Pendiente" as pending
    state "Aprobada" as granted
    state "Negada" as denied
    state "Vencida" as expired
    state "Usada" as used

    [*] --> pending : AU1 pedir desde otro dispositivo
    [*] --> granted : AU2 PIN ADM aquí mismo
    pending --> granted : AU3 aprobar
    pending --> denied : AU4 negar
    pending --> expired : AU5 5 min sin respuesta
    granted --> used : AU6 hacer la acción
    granted --> expired : AU7 2 min sin usarla
    denied --> [*]
    expired --> [*]
    used --> [*]
```

| Id | De → A | Qué pasa | Quién | Autoriza | Evento | Casos |
|---|---|---|---|---|---|---|
| AU1 | — → `pending` | Una acción delicada respondió `AUTHORIZATION_REQUIRED` y se pide al administrador que está en otro lado (`mode = remote`). Vence a los 5 minutos | Quien intenta la acción | — | `approval.requested` | CU-024 |
| AU2 | — → `granted` | El administrador está ahí: elige su nombre y escribe su PIN en ese dispositivo (`mode = local`). Sale el token de un solo uso | Quien intenta la acción | PIN ADM | `approval.granted` | CU-024 |
| AU3 | `pending` → `granted` | El administrador la aprueba desde su dispositivo, confirmando con su PIN o su contraseña. Quien la pidió recoge el token (`claim`) | `ADM` | PIN o contraseña ADM | `approval.granted` | CU-024 |
| AU4 | `pending` → `denied` | El administrador la niega | `ADM` | — | `approval.denied` | CU-024 |
| AU5 | `pending` → `expired` | Nadie respondió en 5 minutos | Sistema | — | `approval.expired` | CU-024 |
| AU6 | `granted` → `used` | La acción delicada se hace con el token, en la misma transacción. Sin evento propio: el evento es el de la acción (por ejemplo, `item.cancelled`) | Quien intenta la acción | — | — | CU-024 |
| AU7 | `granted` → `expired` | El token no se usó en 2 minutos. Sin evento: a nadie le sirve el aviso, y el vencimiento se revisa al intentar usarlo | Sistema | — | — | CU-024 |

Los ids llevan `AU` para no confundirse con los de «Artículo» (`A1` a `A9`).

**Quién vence las solicitudes:** AU5 necesita algo que revise cada minuto y publique `approval.expired`. River llega en la
2.6.2, después de la 2.2.3 que programa el modo `remote`, así que ahí se usa un reloj sencillo dentro del servidor
(P-066). AU7 no publica nada: el estado vencido se calcula comparando con la caducidad al usar el token.

El token solo sirve para la acción, lo que toca (`subject`), el importe, la sucursal y la sesión de la solicitud. Los PIN
fallidos del administrador cuentan para su bloqueo (ADR-0026 §5), pero en una autorización nunca lo deshabilitan.

**Qué existe hoy:** AU2 (`POST …/approvals` en modo `local`, 1.2.3) y AU6 (`store.ConsumeApproval`, 1.5.2: dentro de la transacción de
las acciones de un pedido que piden autorización). AU7 se calcula al leer: `GET …/approvals` muestra como
`expired` una autorización concedida cuyo token pasó sus 2 minutos, y lo mismo hará con AU5. AU1, AU3, AU4 y AU5 llegan
en la 2.2.3 (P-066). Los eventos `approval.*`
llegan con ellas: el tiempo real existe desde la 1.5.1 y sus tipos ya caben en `domain_events`.

## Condiciones (lo que no es un estado)

| Condición | Se calcula | Dónde se ve | Evento al empezar | Casos |
|---|---|---|---|---|
| **Retrasada** (comanda) | `pending` o `preparing` y pasaron más minutos que el umbral de su estación, contados desde `ticket.created`; en una `scheduled`, desde su hora de entrega | Comanda y artículos en cocina; mesa en sala | `ticket.late` | CU-036 |
| **Retrasada** (orden) | `open`, con alguna comanda que aún no está `ready` o, a domicilio, con la entrega sin `out`, y ya pasó su hora estimada | Panel de pedidos | `order.late` | CU-030, CU-036 |
| **Retrasada** (entrega) | `out` y pasó su hora estimada | Panel de pedidos | `delivery.late` | CU-036 |
| **Sin atender** | `received` por más de 5 min (nivel 1) o 10 min (nivel 2 → avisa al administrador) | Panel de pedidos | `order.unattended`, `order.unattended_escalated` | CU-027 |
| **Retenida por pago** | Orden con pago por adelantado sin confirmar: sus artículos **no** pasan a cocina hasta confirmar la transferencia o autorizar el administrador (`order.released`). Depende de **cuándo** se paga (por adelantado), no del método | Panel de pedidos («Esperando transferencia») | `order.held` | CU-001, CU-004, CU-031 |
| **Avisar al cliente** | Se cambió la hora estimada y no se mandó el mensaje | Panel de pedidos | `order.notice_pending` | CU-030 |
| **Por cobrar** | Todo entregado y saldo pendiente | Mostrador, corte | — | CU-006, CU-016 |
| **Pagada a medias** | Pagos confirmados que no cubren el total | Cuenta | — | CU-014, CU-038 |
| **Posible duplicado** | Mismo teléfono, dos órdenes en pocos minutos (valor de fábrica en P-035) | Panel de pedidos | — | CU-034 |
| **Agotado: ofrecer cambio** | Artículo `pending` con una opción que se agotó | Panel de pedidos | — | CU-028 |
| **Agregado** | Comanda enviada mientras otra de la misma orden y estación seguía abierta | Cocina | — (campo `addition`) | CU-008 |

### Umbrales de retraso de fábrica (P-023, caso 5)

- **Una sucursal nueva nace con los retrasos encendidos**, con valores de fábrica por estación, sin que nadie los
  configure.
- El administrador puede cambiar el umbral de cada estación o apagar el retraso de una (`branch_settings`).
- Los minutos de fábrica son **propuestas mías, no salieron de la entrevista** (Benjamín dijo que el tiempo «depende
  mucho»): **frío 20 min, caliente 20 min, barra 10 min**. Se afinan en el piloto de sala.
- Los **pedidos programados** no usan el reloj de la comanda: se comparan con su **hora de entrega** (CU-010).

### Cómo se ve cada superficie de estado (P-023, casos 3 y 6)

- **Cada estado y cada condición lleva su tinta propia** (texto sobre su fondo) con contraste comprobado por
  `scripts/contrast.mjs`: una condición nueva que se muestre como superficie entra al script antes de usarse.
- **Nunca solo color:** texto + ícono. «Retrasado» (`triangle-alert`, ámbar) y «Cancelado» (`x`, tachado, rojo
  anaranjado) se distinguen por forma, por texto y por tono.
- Un artículo **retrasado** se ve con su estado real («En preparación») **y** la marca «Retrasado»; uno **cancelado**
  se ve tachado y deja de contar para el retraso.

## Qué cambió en `@umami/ui` y en los bocetos (implementado en la sesión 1.3.4)

Hasta la sesión 1.3.3, `StatusBadge` trataba «retrasado» como uno de seis estados, y una comanda «en preparación» y
retrasada no cabía: la insignia tenía que elegir una de las dos cosas. En la sesión 1.3.4 (P-037) quedó así:

1. **`StatusBadge` tiene cinco estados:** `pending`, `preparing`, `ready`, `delivered` y `cancelled`. `late` salió de
   `OperationStatus` (`packages/ui/src/StatusBadge.tsx`).
2. **Componente nuevo `LateBadge`** (ícono `triangle-alert`, texto «Retrasado», con minutos opcionales: «Retrasado · +8
   min»), que se pone **junto** a la insignia del estado. Conserva los tokens `status-late*`; el contraste no cambió.
3. **Bocetos de cocina** (`apps/bocetos/src/screens/cocina.tsx`): cada platillo conserva su estado y tiene un
   `late: boolean`. `urgency()` se separó en `phase()` (la fase de los platillos, que decide el botón) y `stripe()`
   (la franja, ámbar si alguno está retrasado).
4. **Bocetos de mesas** (`apps/bocetos/src/screens/mesero.tsx`): «Pidió la cuenta» usaba el color de `status-late` y
   se confundía con una mesa retrasada. Ahora usa los tokens de «entregado» (neutro: ya se sirvió todo y falta
   cobrar), con su ícono de recibo y su texto. No se usó el color de información, como se había propuesto, porque
   `info` es el mismo color que «en preparación», el de una mesa ocupada. Una mesa con algo retrasado lleva
   `LateBadge` aparte de su estado.
5. **Documentación:** `ux/sistema-diseno.md` (§Estados: «cinco estados y una condición») y `ux/pantallas.md`; las
   capturas de `docs/src/ux/bocetos/` se rehicieron.

## Casos recorridos sin huecos

Cada caso de uso **recorre** las máquinas con estas transiciones (tabla de cobertura):

| Caso | Transiciones |
|---|---|
| CU-001 pedir a domicilio por la web | O1, A1, O3, A3, K1, E1, E2, E3, E4, O5; P2 (pagar antes) o P1 (efectivo del repartidor) |
| CU-002 pedir para recoger, programado | O1, A1, O3, K1 (`scheduled`), K2, A4–A5, A7; pago: P2 y P3 (antes) o P1 y P3 (al recoger), C3, O5 |
| CU-003 seguir el pedido | Proyección de la orden; eventos de O3, K3, K4, E3, E4; condición «Avisar al cliente» |
| CU-004 recibir y confirmar | O3, O4; condiciones «Sin atender» y «Retenida por pago» |
| CU-005 capturar de WhatsApp o teléfono | O2, A1, A3 (o programada), P2 |
| CU-006 venta de mostrador | O2, A1, A3, A7, C3, O5; «Por cobrar» |
| CU-007 abrir mesa y enviar a cocina | O2, C1, A1, A3, K1, A5, A7, K6, C3, O5, `order.tables_changed` |
| CU-008 otra tanda | A1, A3, K1 (agregado) |
| CU-009 preparar y marcar listo | K1, A4, K3, A5, K4, A6, K5 |
| CU-010 preparar programados | K1 (`scheduled`), K2 |
| CU-011 marcar agotado | Disponibilidad del catálogo (no cambia estados); condición «Agotado: ofrecer cambio» |
| CU-012 abrir turno | S1 |
| CU-013 cobrar | P1, P2, P3, C3, O5; `order.bill_requested` |
| CU-014 dividir la cuenta | C2, P1, C3 |
| CU-015 pagar a un proveedor | Movimiento de caja (sin estados) |
| CU-016 corte de caja | S2, S3 |
| CU-017 mandar la entrega | E1–E4, A7 (al entregar), C3, O5 |
| CU-018 liquidar con el repartidor | P1 (`received_from = courier`), E3, salida de caja |
| CU-019 autofactura / CU-020 / CU-021 | Orden `closed`; la factura no cambia el estado de la orden (máquina de factura en la fase 3) |
| CU-022, CU-023, CU-025 | Administración (catálogo, personal, horarios): sin máquinas de estado |
| CU-024 autorizar | Columna «Autoriza»: A9, O6, O7, C4, P5, S3, S4 |
| CU-026 platillo mal capturado | A1 (validación de opciones), A9 |
| CU-027 pedido sin atender | Condición «Sin atender», O3, O4 |
| CU-028 se acabó un marisco | A8, `item.changed`, O6, P6 |
| CU-029 cancelar un platillo | A2, A8, A9, K7, C5 |
| CU-030 mucha carga | `order.promised_changed`, «Avisar al cliente», O6, A8, A9, P6 |
| CU-031 transferencia que no llega | P3, P4, O6, `order.released` |
| CU-032 el corte no cuadra | S3 con diferencia |
| CU-033 envío mal calculado | `order.fee_changed`, E2 |
| CU-034 pedido duplicado | O1 con llave de idempotencia; condición «Posible duplicado» |
| CU-035 pedir fuera de horario | Guarda de O1 |
| CU-036 ver retrasos (validado) | K1 (reloj en 0 y «agregado»), condiciones «Retrasada»; A9 (cancelado no cuenta) |
| CU-037 retener el plato fuerte (validado) | A1 (`draft` por tiempos), A3 por tiempos, K1; el mapa de mesas solo mira lo enviado |
| CU-038 cancelar un pago dividido (validado) | P5, C4, O7, C3 |
| CU-039 entrega que no se pudo hacer (validado) | E5, E7, E8, A9, O6, P6 |

## Casos nuevos que salieron de la sesión 0.3.2

Para cerrar P-023 y los huecos que encontré se escribieron cuatro casos. Benjamín los **validó el 28 nov 2026**
(P-038, cerrado).

| Caso | Por qué |
|---|---|
| [CU-036 · Ver retrasos en cocina y en sala](../casos/cocina/cu-036-ver-retrasos-en-cocina-y-en-sala.md) | P-023 casos 1, 3, 5 y 6: «retrasado» como condición, reloj por comanda, umbrales de fábrica |
| [CU-037 · Retener el plato fuerte](../casos/sala/cu-037-retener-el-plato-fuerte.md) | P-023 caso 4: una mesa con las entradas ya entregadas no se pone en rojo por el fuerte retenido |
| [CU-038 · Cancelar un pago de una cuenta dividida](../casos/caja/cu-038-cancelar-un-pago-de-una-cuenta-dividida.md) | P-023 caso 7: nunca queda «pagada a medias» sin aviso |
| [CU-039 · Entrega que no se pudo hacer](../casos/reparto/cu-039-entrega-que-no-se-pudo-hacer.md) | Hueco H1: entrega fallida (E5, E7, E8) |

## Contradicciones entre los casos y las transiciones

| # | Dónde | Qué choca | Cómo se resolvió |
|---|---|---|---|
| X1 | CU-004, CU-027, CU-030, CU-031 | Usan «confirmada», «Esperando transferencia», «Sin atender», «Retrasado» y «Por cobrar» como si fueran estados | Son **condiciones** o el estado `open` con «quién atendió»: se corrigieron los resultados esperados (sin cambiar lo validado) |
| X2 | CU-008 frente a P-023, caso 2 | CU-008: cada envío crea comandas nuevas. Los referentes: un agregado a una comanda abierta se marca «agregado» | No chocan: **comanda nueva, mostrada agrupada y marcada «Agregado»** (K1). Se agregó a CU-008 |
| X3 | Reglas transversales frente a CU-028 | «Un precio se congela al pedir el artículo», pero cambiar el marisco recalcula el precio | El precio se congela en cada versión del artículo; cambiar una opción guarda el anterior y el nuevo (`item.changed`). Aplicado en [operacion.md](operacion.md) |
| X4 | CU-006 frente a CU-029 | CU-006: una orden entregada y sin cobrar «se cobra o se cancela con autorización», pero CU-029 solo cancela artículos preparados con cobro | Se agregó A9 también desde `delivered` (cortesía o pérdida, solo con PIN ADM) |
| X5 | CU-008 frente a CU-024 | CU-008: mover un artículo **ya enviado** a otra mesa pide autorización (CU-024), pero CU-024 no lo lista | **Resuelto (D1):** mover un artículo ya enviado pide PIN del administrador y se agregó a CU-024 |

## Huecos (sin caso de uso)

| # | Qué falta | Qué se hizo |
|---|---|---|
| H1 | Entrega que no se pudo hacer (E5) | **Resuelto:** CU-039 en borrador; Benjamín decidió que la anula el administrador (E8, pérdida del negocio) |
| H2 | Descuentos (CU-024 los menciona, no hay caso) | P-039: escribir el caso en la 2.4.1 |
| H3 | Reabrir un turno cerrado por error (S4) | P-039: escribir el caso en la 2.1.1 |
| H4 | Quién autoriza una **devolución** al cliente (P6) y si sale de caja (CU-016 ya resta «devoluciones en efectivo») | **Resuelto (D2):** solo el administrador autoriza una devolución |
| H5 | Una **transferencia pendiente** cuando se cierra el turno: ¿pasa al turno siguiente? | Propuesta: se queda pendiente y se confirma en el turno donde caja la revise; no mueve el efectivo del corte |
| H6 | **Agotado y pedidos programados:** «Agotado por hoy» (CU-011) no debería bloquear un pedido programado para otro día | Propuesta: la disponibilidad se mide **por día de entrega**. Va al modelo de datos (0.3.3) |
| H7 | Una transferencia llega **fuera de turno** (el cliente paga antes de que caja abra) | **Resuelto (D3):** la transferencia queda `pending` hasta que caja la confirme con turno abierto |

## Decisiones que necesitan a Benjamín

| # | Pregunta | Mi propuesta |
|---|---|---|
| D1 | ¿Mover un artículo ya enviado a otra mesa necesita PIN del administrador? | **Decidida por Benjamín (28 nov 2026):** sí, igual que cancelar: se agrega a CU-024 |
| D2 | ¿Quién autoriza una devolución de dinero al cliente? | **Decidida por Benjamín (28 nov 2026):** solo `ADM`, igual que una salida de caja |
| D3 | ¿Puede un pago por transferencia confirmarse sin turno abierto? | **Decidida por Benjamín (28 nov 2026):** no: la confirmación la hace caja con turno abierto. **Desde el 25 dic 2026 y hasta la 2.1**, sí: todavía no hay turnos, y se guarda quién y cuándo |
| D5 | ¿Quién anula una entrega fallida que no se reintenta? | **Decidida por Benjamín:** solo el administrador, como pérdida del negocio (E8) |
| D4 | ¿Los umbrales de retraso de fábrica (frío 20 min, caliente 20, barra 10) son razonables para empezar? | **Decidida por Benjamín (28 nov 2026):** sí, y se afinan en el piloto de sala |
