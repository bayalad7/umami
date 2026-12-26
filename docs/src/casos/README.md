# Casos de uso

Cada flujo del restaurante se escribe aquí **antes** de programarlo (regla 6 de `CLAUDE.md`). Un caso de uso tiene
un id `CU-NNN` que no se reutiliza y se convierte en pruebas en el sprint que lo implementa.

> **Los casos describen capacidades del producto**, no a un cliente. Los ejemplos (ceviche, aguachile) y los valores
> (horarios, tarifas, minutos, quién autoriza) salen de Mariscos El Machín porque es el piloto que los **validó**; en otro
> negocio esos valores son configuración ([Alta de un negocio nuevo](../conceptos/alta-de-un-negocio.md)). Lo propio
> de El Machín está en [Piloto: Mariscos El Machín](../pilotos/el-machin.md).

## Formato de cada caso

```markdown
# CU-NNN · Título

- **Rol:** quién lo hace · **Canal / modalidad:** … · **Sprint:** dónde se implementa · **Estado:** Borrador | Validado con El Machín | Implementado
## Situación
## Pasos
## Reglas
## Qué puede salir mal
## Resultado esperado (lo que la prueba comprueba)
```

## Índice

Los casos CU-001 a CU-035 se escribieron en la sesión 0.3.1 con la entrevista a Benjamín sobre la operación de El Machín
([Operación](../conceptos/operacion.md)). Los ids no siguen la carpeta: del CU-001 al CU-025 son los flujos felices
de cada rol y del CU-026 al CU-035, los diez casos de error más importantes (el primero, el que más duele hoy: el
platillo mal capturado). Los **CU-036 a CU-039** son de la sesión 0.3.2: completan P-023 y los huecos que encontró
[Estados y transiciones](../conceptos/estados.md), y Benjamín los validó el 28 nov 2026.
El **CU-040** (invitar a una persona con correo) se escribió en la sesión 1.3.4 a partir de ADR-0026 §4, junto con su
implementación.
El **CU-041** (ver el menú y compartirlo) se escribió en la sesión 1.4.1 con las situaciones 8 a 10 de
[Referentes](../ux/referentes.md) (P-024) y ADR-0029, junto con su implementación.
El **CU-042** (armar un platillo) detalla el paso 2 de CU-001 y CU-002; se escribió en la sesión 1.4.2 junto con su
implementación.
El **CU-043** (revisar y enviar el pedido, sesión 1.4.4) detalla sus últimos pasos, y el **CU-044** (marcar a dónde se lleva
y ver el envío, sesión 1.4.5), los pasos 4 y 5 de CU-001; cada uno se escribió junto con su implementación.
Categorías sin casos todavía: `plataformas/` (fase 3, con el local nuevo).

Los estados y condiciones que mencionan los casos («Recibida», «Abierta», «Sin atender», «Retrasado», «Por cobrar»…) se
definen en [Estados y transiciones](../conceptos/estados.md); si un caso usa otro nombre, manda ese documento.

### Clientes

| Caso | Rol | Sprint | Tipo | Estado |
|---|---|---|---|---|
| [CU-001 · Pedir a domicilio por la web](clientes/cu-001-pedir-a-domicilio-por-la-web.md) | Cliente | 1.4 | Flujo feliz | Validado con El Machín |
| [CU-002 · Pedir para recoger, programado](clientes/cu-002-pedir-para-recoger-programado.md) | Cliente | 1.4 | Flujo feliz | Validado con El Machín |
| [CU-003 · Seguir el pedido y recibir avisos](clientes/cu-003-seguir-el-pedido.md) | Cliente | 1.4 y 1.5 | Flujo feliz | La página, completa desde la 1.5.2; los mensajes, en la 1.5.3 |
| [CU-034 · Pedido duplicado por reintento](clientes/cu-034-pedido-duplicado-por-reintento.md) | Cliente | 1.4 | Error | Validado con El Machín |
| [CU-035 · Pedir fuera de horario](clientes/cu-035-pedir-fuera-de-horario.md) | Cliente | 1.4 | Error | Validado con El Machín |
| [CU-041 · Ver el menú y compartirlo](clientes/cu-041-ver-el-menu-y-compartirlo.md) | Cliente | 1.4 | Flujo feliz | Implementado en la 1.4.1 |
| [CU-042 · Armar un platillo](clientes/cu-042-armar-un-platillo.md) | Cliente | 1.4 | Flujo feliz | Implementado en la 1.4.2 |
| [CU-043 · Revisar y enviar el pedido](clientes/cu-043-revisar-y-enviar-el-pedido.md) | Cliente | 1.4 | Flujo feliz | Implementado en la 1.4.4 |
| [CU-044 · Marcar a dónde se lleva y ver el envío](clientes/cu-044-marcar-a-donde-se-lleva.md) | Cliente | 1.4 | Flujo feliz | Implementado en la 1.4.5 |

### Pedidos y mostrador

| Caso | Rol | Sprint | Tipo | Estado |
|---|---|---|---|---|
| [CU-004 · Recibir y confirmar un pedido en línea](mostrador/cu-004-recibir-y-confirmar-un-pedido-en-linea.md) | Cajero (quien atiende los pedidos) | 1.5 | Flujo feliz | En la API desde la 1.5.2; el panel, en la 1.5.3 |
| [CU-005 · Capturar un pedido de WhatsApp o teléfono](mostrador/cu-005-capturar-un-pedido-de-whatsapp-o-telefono.md) | Cajero (quien atiende los pedidos) | 1.5 (pantalla de captura en `apps/web`) | Flujo feliz | Validado con El Machín |
| [CU-006 · Venta de mostrador](mostrador/cu-006-venta-de-mostrador.md) | Cajero | 2.2 | Flujo feliz | Validado con El Machín |
| [CU-027 · Pedido sin atender](mostrador/cu-027-pedido-sin-atender.md) | Cajero (quien atiende los pedidos) | 1.5 | Error | Validado con El Machín |
| [CU-030 · Mucha carga: avisar al cliente que se tarda](mostrador/cu-030-mucha-carga-avisar-al-cliente.md) | Cajero (quien atiende los pedidos) | 1.5 | Error | En la API desde la 1.5.2; el panel, en la 1.5.3 |

### Sala

| Caso | Rol | Sprint | Tipo | Estado |
|---|---|---|---|---|
| [CU-007 · Abrir mesa y enviar a cocina](sala/cu-007-abrir-mesa-y-enviar-a-cocina.md) | Mesero | 2.2 | Flujo feliz | Validado con El Machín |
| [CU-008 · Agregar otra tanda a la mesa](sala/cu-008-agregar-otra-tanda-a-la-mesa.md) | Mesero | 2.2 | Flujo feliz | Validado con El Machín |
| [CU-026 · Platillo mal capturado](sala/cu-026-platillo-mal-capturado.md) | Mesero, cajero y cocinero | 1.3 (opciones) y 2.3 (comandas) | Error | Validado con El Machín |
| [CU-029 · Cancelar un platillo ya enviado](sala/cu-029-cancelar-un-platillo-enviado.md) | Mesero o cajero, con el administrador | 2.2 | Error | Validado con El Machín |
| [CU-037 · Retener el plato fuerte](sala/cu-037-retener-el-plato-fuerte.md) | Mesero | 2.2 | Flujo feliz | Validado con El Machín |

### Cocina y barra

| Caso | Rol | Sprint | Tipo | Estado |
|---|---|---|---|---|
| [CU-009 · Preparar y marcar listo en su estación](cocina/cu-009-preparar-y-marcar-listo.md) | Cocinero o bartender | 2.3 (en la fase 1, comanda impresa) | Flujo feliz | Validado con El Machín |
| [CU-010 · Preparar pedidos programados con anticipación](cocina/cu-010-preparar-pedidos-programados.md) | Cocinero | 1.5 (panel) y 2.3 (cocina) | Flujo feliz | Validado con El Machín |
| [CU-011 · Marcar un producto o una opción agotada](cocina/cu-011-marcar-un-producto-agotado.md) | Cocinero | 1.5 (panel) y 2.3 (cocina) | Flujo feliz | Validado con El Machín |
| [CU-028 · Se acabó un marisco con pedidos ya confirmados](cocina/cu-028-se-acabo-un-marisco-con-pedidos-confirmados.md) | Cocinero y cajero (quien atiende) | 2.3 | Error | Validado con El Machín |
| [CU-036 · Ver retrasos en cocina y en sala](cocina/cu-036-ver-retrasos-en-cocina-y-en-sala.md) | Cocinero, bartender, mesero y cajero | 2.3 | Flujo feliz | Validado con El Machín |

### Caja

| Caso | Rol | Sprint | Tipo | Estado |
|---|---|---|---|---|
| [CU-012 · Abrir turno con fondo](caja/cu-012-abrir-turno-con-fondo.md) | Cajero | 2.1 | Flujo feliz | Validado con El Machín |
| [CU-013 · Cobrar con efectivo y transferencia, con propina](caja/cu-013-cobrar-con-efectivo-y-transferencia.md) | Cajero | 2.4 (transferencias del pedido en línea: 1.5) | Flujo feliz | Validado con El Machín |
| [CU-014 · Dividir la cuenta](caja/cu-014-dividir-la-cuenta.md) | Cajero o mesero | 2.4 | Flujo feliz | Validado con El Machín |
| [CU-015 · Pagar a un proveedor desde la caja](caja/cu-015-pagar-a-un-proveedor-desde-caja.md) | Cajero, con el administrador | 2.1 | Flujo feliz | Validado con El Machín |
| [CU-016 · Corte de caja y reparto de propinas](caja/cu-016-corte-de-caja.md) | Cajero | 2.1 | Flujo feliz | Validado con El Machín |
| [CU-031 · Transferencia que no llega](caja/cu-031-transferencia-que-no-llega.md) | Cajero | 1.5 | Error | En la API desde la 1.5.2; el panel, en la 1.5.3 |
| [CU-032 · El corte no cuadra](caja/cu-032-el-corte-no-cuadra.md) | Cajero, con el administrador | 2.1 | Error | Validado con El Machín |
| [CU-038 · Cancelar un pago de una cuenta dividida](caja/cu-038-cancelar-un-pago-de-una-cuenta-dividida.md) | Cajero, con el administrador | 2.4 | Error | Validado con El Machín |

### Reparto

| Caso | Rol | Sprint | Tipo | Estado |
|---|---|---|---|---|
| [CU-017 · Mandar la entrega al repartidor del proveedor](reparto/cu-017-mandar-la-entrega-al-repartidor.md) | Cajero (quien atiende los pedidos) | 1.4 (tarifa) y 1.5 (mensaje) | Flujo feliz | En la API desde la 1.5.2; el panel, en la 1.5.3 |
| [CU-018 · Liquidar con el repartidor](reparto/cu-018-liquidar-con-el-repartidor.md) | Repartidor (del proveedor) y cajero | 1.5 y 2.1 | Flujo feliz | En la API desde la 1.5.2; el panel, en la 1.5.3 |
| [CU-033 · Envío mal calculado](reparto/cu-033-envio-mal-calculado.md) | Cajero (quien atiende) | 1.5 | Error | Validado con El Machín |
| [CU-039 · Entrega que no se pudo hacer](reparto/cu-039-entrega-que-no-se-pudo-hacer.md) | Cajero (quien atiende los pedidos) | 1.5 | Error | En la API desde la 1.5.2; el panel, en la 1.5.3 |

### Facturación

| Caso | Rol | Sprint | Tipo | Estado |
|---|---|---|---|---|
| [CU-019 · El cliente pide su factura (autofactura)](facturacion/cu-019-autofactura-del-cliente.md) | Cliente | 3.1 | Flujo feliz | Validado con El Machín |
| [CU-020 · Facturar desde caja](facturacion/cu-020-facturar-desde-caja.md) | Cajero | 3.1 | Flujo feliz | Validado con El Machín |
| [CU-021 · Factura global del periodo](facturacion/cu-021-factura-global.md) | Administrador | 3.1 | Flujo feliz | Validado con El Machín |

### Administración

| Caso | Rol | Sprint | Tipo | Estado |
|---|---|---|---|---|
| [CU-022 · Cambiar el precio de un platillo](administracion/cu-022-cambiar-el-precio-de-un-platillo.md) | Administrador | 1.3 | Flujo feliz | Validado con El Machín |
| [CU-023 · Dar de alta al personal con su rol](administracion/cu-023-dar-de-alta-al-personal.md) | Administrador | 1.2 | Flujo feliz | Validado con El Machín |
| [CU-024 · Autorizar una acción delicada](administracion/cu-024-autorizar-una-accion-delicada.md) | Administrador | 2.2 | Flujo feliz | Validado con El Machín |
| [CU-025 · Configurar horarios y pausar los pedidos en línea](administracion/cu-025-configurar-horarios-y-pausar-pedidos.md) | Administrador | 1.4 | Flujo feliz | Validado con El Machín |
| [CU-040 · Invitar a una persona con correo](administracion/cu-040-invitar-a-una-persona-con-correo.md) | Administrador y la persona invitada | 1.3 | Flujo feliz | Implementado en la 1.3.4 |
