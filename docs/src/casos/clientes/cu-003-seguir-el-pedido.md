# CU-003 · Seguir el pedido y recibir avisos

- **Rol:** Cliente · **Canal / modalidad:** web y WhatsApp / recoger y domicilio · **Sprint:** 1.4 y 1.5 · **Estado:** Validado con El Machín

## Situación

Hoy cada uno de los cuatro le escribe a mano a su cliente cuando el pedido va en camino, cuando está listo para
recoger o cuando se va a tardar. Con Umami, la página de seguimiento y los mensajes salen del estado de la orden.

## Pasos

1. Después de enviar, el cliente ve la página de seguimiento: folio grande («#132»), estado con ícono y texto, hora
   estimada y lo que falta pagar.
2. Si paga por transferencia por adelantado, mientras caja no la confirma: «Tu pedido #132 espera tu transferencia de
   $710.00. En cuanto la veamos, lo preparamos.» Cuando el restaurante acepta (y la transferencia ya llegó): «Tu
   pedido #132 ya está confirmado. Llega entre 14:00 y 14:10.»
3. Cuando pasa a preparación: «Tu pedido #132 ya está en preparación.»
4. Según la modalidad:
   - Recoger: «Tu pedido #132 está listo. Ya puedes pasar por él.»
   - Domicilio, ya listo y esperando al repartidor: «Tu pedido #132 ya está listo. En cuanto salga el repartidor te
     avisamos.»
   - Domicilio, ya en camino: «Tu pedido #132 va en camino. Llega entre 14:00 y 14:10.»
5. Si se retrasa: «Tu pedido #132 va a tardar un poco más. Llega entre 14:30 y 14:40.» (CU-030).
6. Desde la página puede escribir por WhatsApp o pedir factura (CU-019).

## Reglas

- La pantalla de seguimiento se queda como en el boceto (`ux/bocetos/cliente-seguimiento.png`), validado por
  Benjamín.
- En la fase 1 los avisos se mandan con un enlace de WhatsApp preparado que el personal toca para enviar; la
  WhatsApp Business Cloud API para mandarlos solos se decide después.
- El seguimiento se abre con un enlace que no se puede adivinar (no basta el folio).

## Qué puede salir mal

- Se pierde la conexión: la página se actualiza sola al volver; nunca muestra un estado anterior al real.

## Resultado esperado (lo que la prueba comprueba)

- Cada cambio de estado de la orden produce el evento y el texto correcto para el cliente según la modalidad.
- El enlace de seguimiento no expone datos de otra orden ni de otra sucursal.
