# CU-031 · Transferencia que no llega

- **Rol:** Cajero · **Canal / modalidad:** todos · **Sprint:** 1.5 · **Estado:** Validado con El Machín

## Situación

El cliente dice que ya transfirió (o manda una captura), pero en la app del banco no aparece.

## Pasos

1. La orden está en «Esperando transferencia».
2. Caja revisa el banco y no la encuentra. Toca «Aún no llega» y Umami prepara el mensaje: «Todavía no vemos tu
   transferencia de $710.00. ¿Nos mandas el comprobante?»
3. Si llega, toca «Confirmar transferencia» y la orden sigue.
4. Si el cliente cambia a efectivo, se cambia la forma de pago y la orden sigue.
5. Si no se resuelve, se cancela con motivo «Pago no recibido».

## Reglas

- La captura de pantalla del cliente **no** confirma el pago; solo lo confirma quien revisa el banco.
- Para un pedido de cliente conocido, el administrador puede autorizar que se prepare antes de confirmar.

## Qué existe hoy

En la API (1.5.2, [ADR-0035](../../adr/0035-estados-del-pedido-pagos-y-bitacora.md)): «Confirmar transferencia», «Aún no llega» (guarda quién revisó y cuándo),
cambiar a efectivo, preparar antes con autorización y cancelar. Las hacen el administrador y el cajero, no quien solo tiene «Atender pedidos».
Hasta la 2.1 no piden turno abierto. Faltan sus botones y el mensaje (1.5.3). Qué hacer si el dinero llega cuando el pedido ya se rechazó o se
canceló está por decidirse (P-121).

A domicilio, cambiar a efectivo solo se puede antes de entregar, porque lo cobra el repartidor en la puerta. Si ya se entregó, el pedido sigue
por cobrar. Recibir después ese efectivo, y que alguien que eligió efectivo termine transfiriendo, llegan con la caja (P-122, sesión 2.4.2).

## Qué puede salir mal

- Se confirmó una transferencia que no llegó: se ve en el corte (CU-016, CU-032).

## Resultado esperado (lo que la prueba comprueba)

- Una orden con transferencia no pasa a preparación sin confirmar el pago, salvo autorización del administrador.
