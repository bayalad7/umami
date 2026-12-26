# CU-018 · Liquidar con el repartidor

- **Rol:** Repartidor (del proveedor) y cajero · **Canal / modalidad:** todos / a domicilio · **Sprint:** 1.5 y 2.1 · **Estado:** Validado con El Machín

## Situación

Quién paga qué depende de la forma de pago. Ejemplo: pedido de $660.00 con envío de $50.00.

| Forma de pago | Al recoger el pedido | Al entregar |
|---|---|---|
| **Efectivo al recibir** | El repartidor **paga al negocio el pedido** ($660.00) | Cobra al cliente pedido + envío ($710.00) y se queda el envío |
| **Transferencia antes** | El negocio **le paga el envío** al repartidor ($50.00) | No cobra nada al cliente |

## Pasos

1. Al entregar el pedido al repartidor, caja abre la orden y toca, según el caso:
   - «Recibir del repartidor · $660.00» (efectivo), o
   - «Pagar envío al repartidor · $50.00» (transferencia; es una salida de caja, CU-015).
2. El mensaje del repartidor (CU-017) dice: «Cobrar al cliente $710.00» o «Pagado. No cobrar.»

## Reglas

- En efectivo al recibir, el negocio cobra el pedido **antes** de que salga: el riesgo de cobro queda con el
  repartidor del proveedor.
- El envío se registra aparte del consumo del restaurante y **no entra a la cuenta**: con transferencia, la parte del
  envío ($50.00) queda «por pagar al repartidor» y se salda con la salida de caja; con efectivo, el repartidor se lo
  queda. Cómo se factura se verifica en P-034.
- El corte muestra lo recibido de repartidores y los envíos pagados (CU-016).
- El rol «Repartidor» con app propia queda para cuando El Machín tenga repartidor propio (fase 3).

## Qué existe hoy

En efectivo, «Salió a entregar» pregunta si el repartidor pagó y guarda ese pago, sin el envío; si no pagó, pide autorización del administrador
(1.5.2, [ADR-0035](../../adr/0035-estados-del-pedido-pagos-y-bitacora.md)). Pagarle el envío cuando el cliente transfirió, y lo que sale en el corte, llegan con la
caja (2.1).

## Qué puede salir mal

- El repartidor no trae el efectivo del pedido: la orden no puede marcarse «Salió a entregar» sin registrar el cobro,
  salvo autorización del administrador.

## Resultado esperado (lo que la prueba comprueba)

- Con efectivo, la orden queda pagada con el importe del pedido recibido del repartidor, y el envío fuera de la venta.
- Con transferencia, el envío pagado al repartidor sale del efectivo esperado del turno.
