# CU-038 · Cancelar un pago de una cuenta dividida

- **Rol:** Cajero, con el administrador · **Canal / modalidad:** sala / comer aquí · **Sprint:** 2.4 · **Estado:** Validado con El Machín

## Situación

En una mesa de cuatro ya pagaron dos cuentas. Una de las dos pagó de más, o por error con la forma de pago
equivocada, y hay que cancelar ese pago. La cuenta nunca debe quedar «pagada a medias» sin aviso.

## Pasos

1. En la cuenta pagada toca el pago y «Cancelar pago».
2. Umami pide el PIN del administrador (CU-024) y muestra qué pasa: «Se cancela el pago en efectivo de $500.00. La
   cuenta 2 queda con $500.00 por cobrar y la orden se reabre.»
3. El administrador confirma con «Cancelar pago · $500.00».
4. La cuenta vuelve a «Abierta» con su saldo y la orden a «Abierta». Se registra el nuevo pago.

## Reglas

- **Una cuenta no pasa a «Pagada» con saldo pendiente.** Si un pago confirmado se anula, la cuenta se reabre y se ve
  «Por cobrar» con el importe.
- Las otras cuentas de la mesa no cambian.
- Lo cancelado no se borra: queda con quién, cuándo, motivo y autorización.
- Si el pago era una transferencia ya confirmada y hay que devolver dinero, se registra la devolución (decisión D2 de
  `conceptos/estados.md`).
- Cancelar **la división** completa (volver a una sola cuenta) solo se puede si no hay pagos confirmados; si los hay,
  lo cobrado se queda y se divide lo que falta (CU-014).

## Qué puede salir mal

- No está el administrador: la acción no se hace y el cobro sigue como está.

## Resultado esperado (lo que la prueba comprueba)

- Anular un pago confirmado deja la cuenta `open` con saldo, reabre la orden y publica `payment.voided` y
  `check.reopened`.
- Sin PIN del administrador, anular un pago se rechaza.
