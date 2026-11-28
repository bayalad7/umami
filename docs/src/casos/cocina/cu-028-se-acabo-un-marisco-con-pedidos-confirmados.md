# CU-028 · Se acabó un marisco con pedidos ya confirmados

- **Rol:** Cocinero y cajero (quien atiende) · **Canal / modalidad:** todos · **Sprint:** 2.3 · **Estado:** Validado con El Machín

## Situación

Se acaba el pulpo y hay pedidos confirmados o programados que lo llevan. Hoy se le ofrece al cliente cambiarlo.

## Pasos

1. Al marcar agotado (CU-011), Umami muestra las órdenes abiertas afectadas: «3 pedidos llevan pulpo».
2. Quien atiende cada pedido ve el artículo marcado «Agotado: ofrecer cambio» y prepara el mensaje: «Se nos acabó el
   pulpo. ¿Te lo cambiamos por camarón en limón? El precio queda en $250.00.»
3. Según el cliente: cambia la opción (con el precio nuevo), cancela el platillo o cancela el pedido.

## Reglas

- El cambio recalcula el precio en el servidor y avisa si sube o baja.
- Si el cliente ya transfirió y el total baja, queda la diferencia a su favor y aparece en el corte.
- Cancelar por agotado no pide autorización.

## Qué puede salir mal

- El platillo ya se estaba preparando con lo último: la cocina puede marcar ese artículo como «Sí alcanzó».

## Resultado esperado (lo que la prueba comprueba)

- Marcar agotada una opción lista las órdenes abiertas que la llevan.
- Cambiar la opción de un artículo confirmado recalcula su precio y el total de la orden.
