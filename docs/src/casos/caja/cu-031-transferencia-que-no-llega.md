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

## Qué puede salir mal

- Se confirmó una transferencia que no llegó: se ve en el corte (CU-016, CU-032).

## Resultado esperado (lo que la prueba comprueba)

- Una orden con transferencia no pasa a preparación sin confirmar el pago, salvo autorización del administrador.
