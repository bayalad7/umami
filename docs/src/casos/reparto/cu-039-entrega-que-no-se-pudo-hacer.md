# CU-039 · Entrega que no se pudo hacer

- **Rol:** Cajero (quien atiende los pedidos) · **Canal / modalidad:** todos / a domicilio · **Sprint:** 1.5 · **Estado:** Validado con El Machín

## Situación

El repartidor llega y nadie contesta, o el domicilio es otro. No hay hoy una regla para este caso (hueco H1 de
`conceptos/estados.md`).

## Pasos

1. El proveedor avisa por WhatsApp que no pudo entregar.
2. Quien atiende abre la entrega y toca «No se pudo entregar», con el motivo («No contestó», «Domicilio incorrecto»).
3. Umami prepara el mensaje al cliente: «No pudimos entregar tu pedido #132. ¿Quieres que lo volvamos a intentar?»
4. Según el cliente:
   - **Reintentar:** la misma entrega se vuelve a pedir con otro repartidor (CU-017); se registra un **nuevo viaje** con su
     costo y quién lo paga: el cliente o el negocio.
   - **No lo quiere:** **solo el administrador** anula la entrega y la orden (PIN, CU-024): es una **pérdida del
     negocio**, los platillos preparados no se cobran y no se vuelven a ofrecer.

## Reglas

- Pedido y envío ya cobrados quedan registrados; la devolución, si la hay, sigue la regla de devoluciones (D2).
- Una entrega fallida que no se reintenta la anula solo el administrador; el negocio absorbe la pérdida.
- Si el repartidor ya había pagado el pedido al negocio (efectivo), se le devuelve al liquidar (CU-018).

## Qué existe hoy

En la API (1.5.2, [ADR-0035](../../adr/0035-estados-del-pedido-pagos-y-bitacora.md)): «No se pudo entregar» con su motivo, volver a pedir repartidor (se cuenta el intento)
y anular con autorización. Si ya se había pagado, queda la devolución pendiente; en efectivo, para el repartidor. Faltan los botones y el mensaje
(1.5.3), y el costo de cada viaje (3.4).

## Qué puede salir mal

- El cliente aparece después: se puede volver a pedir el repartidor mientras la orden siga abierta.

## Resultado esperado (lo que la prueba comprueba)

- Una entrega `out` pasa a `failed` con motivo; la orden sigue `open` hasta reintentar o anular.
- Reintentar vuelve a pedir la misma entrega (`failed` → `requested`), agrega un intento con su costo y no repite el cobro
  del pedido.
- Anular una entrega fallida sin el PIN del administrador se rechaza; con él, la orden queda `cancelled` y los artículos
  preparados sin cobro.
