# CU-002 · Pedir para recoger, programado

- **Rol:** Cliente · **Canal / modalidad:** web / para recoger · **Sprint:** 1.4 · **Estado:** Validado con El Machín

## Situación

Muchos clientes piden con anticipación (un día antes o en la mañana) para pasar por su pedido a una hora. Los pedidos
programados se dejan listos antes de la hora (CU-010).

## Pasos

1. Arma su pedido como en CU-001.
2. Elige «Para recoger». No hay costo de envío.
3. Elige el día y la hora de las disponibles: «viernes 28 de noviembre, 13:30».
4. Elige cómo paga: «Pagar al recoger» (efectivo o transferencia en el momento) o «Transferencia antes».
5. Toca «Enviar pedido · $660.00» y ve su folio y la dirección del local.

## Reglas

- Los días y horas disponibles salen de la configuración de la sucursal (en el piloto: jueves a sábado, de 13:00 a 17:00
  cada media hora, con corte a las 21 h). Los calcula el servidor (ADR-0030).
- **Para otro día** se puede pedir hasta la hora de corte del día anterior: para el jueves, hasta el miércoles a las 21 h.
- **Para el mismo día** se puede pedir desde que empieza el día de operación, con al menos los minutos de preparación de
  anticipación: el jueves a las 10:00 se puede pedir para las 13:00.
- Para recoger se puede pagar por transferencia antes o al recoger, en efectivo o transferencia.
- Un pedido programado aparece en cocina con anticipación según el tiempo de preparación configurado (CU-010).

## Qué puede salir mal

- Elige una hora que ya pasó mientras armaba el pedido: «Las 13:30 ya no están disponibles. Elige otra hora.»
- La hora tiene muchos pedidos: el restaurante avisa que puede tardar y el cliente decide (CU-030).

## Resultado esperado (lo que la prueba comprueba)

- La orden queda con modalidad `pickup`, hora programada y sin envío.
- La orden no aparece en las pantallas de cocina antes del momento de preparación.
