# CU-003 · Seguir el pedido y recibir avisos

- **Rol:** Cliente · **Canal / modalidad:** web y WhatsApp / recoger y domicilio · **Sprint:** 1.4 y 1.5 · **Estado:** Validado con El
  Machín; la página, implementada en la 1.4.6 y completa desde la 1.5.2; los mensajes de WhatsApp, en la 1.5.3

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
6. Desde la página puede escribir por WhatsApp o, desde la 3.1, pedir factura (CU-019).
7. Si paga por transferencia, ve ahí mismo el banco, el titular y la CLABE, con «Copiar CLABE», y el total.

## Reglas

- La pantalla de seguimiento se queda como en el boceto (`ux/bocetos/cliente-seguimiento.png`), validado por
  Benjamín.
- En la fase 1 los avisos se mandan con un enlace de WhatsApp preparado que el personal toca para enviar; la
  WhatsApp Business Cloud API para mandarlos solos se decide después.
- El seguimiento se abre con un enlace que no se puede adivinar (no basta el folio). Vence 7 días después del día de entrega
  (ADR-0033).
- **El enlace se puede reenviar:** la página no enseña nombre, teléfono, domicilio ni notas.
- **La cuenta solo se ve mientras toca pagar.** Con el envío por confirmar, la página pide no transferir todavía. Si el pedido se
  rechaza o se cancela, la cuenta desaparece y dice que, si ya transfirió, le escriba al restaurante.
- La página cambia sola en cuanto cambia el pedido (desde la 1.5.1, [ADR-0034](../../adr/0034-tiempo-real-eventos-y-reconexion.md)). Si
  la red no deja abrir esa conexión, pregunta cada 15 segundos mientras está a la vista, o cada minuto si el pedido es para otro
  día.
- **La hora estimada** se ve desde que el restaurante confirma, con el día si no es hoy. Mientras espera la transferencia no se enseña, y si
  ya pasó, dice «La hora estimada era…»: la página no promete algo falso ni inventa por qué.
- **Lo que falta pagar** lo dice el servidor. Quien transfiere al recibir su pedido ve la cuenta hasta que se confirma su pago, también ya
  entregado; con todo pagado dice «Ya está pagado».
- **El motivo** de un rechazo o una cancelación se ve como lo escribió el restaurante. El de una entrega que falló, no.

## Qué puede salir mal

- Se pierde la conexión: la página dice de qué hora es lo que se ve y se actualiza sola al volver; nunca muestra un estado
  anterior al que ya enseñó.
- El enlace está incompleto o ya venció: «No encontramos este pedido». Si vence con la página abierta, la página lo dice y deja lo
  último que supo.
- El restaurante no ha puesto su cuenta: la página dice que le manda los datos al confirmar.

## Resultado esperado (lo que la prueba comprueba)

- Cada cambio de estado de la orden produce el evento y el texto correcto para el cliente según la modalidad.
- El enlace de seguimiento no expone datos de otra orden ni de otra sucursal.
- `httpapi/tracking_test.go` y `store/tracking_test.go`: el enlace con PostgreSQL real, qué no trae, cuándo sale la cuenta y
  cuándo vence.
- `TrackingPage.test.tsx` y `describe.test.ts`: cada estado en palabras, en las dos modalidades, y la respuesta atrasada.
- `transitions_test.go` (`TestOrdersFromStartToEnd`): qué ve el cliente y qué debe después de cada paso.
- `live.test.tsx`: con conexión en vivo no pregunta; sin ella, sí.
- `realtime_test.go` (`TestCustomerOnlyHearsAboutTheirOwnOrder`): al cliente solo le llega lo de su pedido.
