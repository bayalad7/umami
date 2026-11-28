# CU-006 · Venta de mostrador

- **Rol:** Cajero · **Canal / modalidad:** mostrador / comer aquí o para llevar · **Sprint:** 2.2 · **Estado:** Validado con El Machín

## Situación

Ya hay clientes que llegan, piden en persona y se llevan su pedido o comen ahí. A veces pagan al pedir y a veces al
recibir.

## Pasos

1. En la pantalla de mostrador (`ux/bocetos/caja-mostrador.png`) elige los platillos por categoría.
2. Escribe un nombre o usa el número de turno («Juan», «#14») y elige «Para llevar» o «Comer aquí».
3. Según el cliente:
   - **Paga al pedir:** «Cobrar $415.00» (CU-013) y después se manda a cocina.
   - **Paga al recibir:** «Enviar a cocina» y la orden queda abierta con lo que falta pagar.
4. Cuando está listo, se llama por nombre o número y se entrega.

## Reglas

- Las dos formas conviven: la orden se puede cobrar antes o después de prepararse.
- No se puede cerrar el turno con órdenes de mostrador entregadas y sin cobrar (CU-016).

## Qué puede salir mal

- Se entregó sin cobrar: la orden sigue en «Por cobrar» y aparece en el corte.

## Resultado esperado (lo que la prueba comprueba)

- Una orden de mostrador puede pasar a cocina sin pagos o con el pago completo.
- Una orden entregada con saldo pendiente impide el corte final hasta cobrarla o cancelarla con autorización; cancelar
  algo ya entregado es una cortesía o pérdida y solo la autoriza el administrador (`conceptos/estados.md`, A9).
