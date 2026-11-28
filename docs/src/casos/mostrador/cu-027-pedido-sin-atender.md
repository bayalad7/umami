# CU-027 · Pedido sin atender

- **Rol:** Cajero (quien atiende los pedidos) · **Canal / modalidad:** web / recoger y domicilio · **Sprint:** 1.5 · **Estado:** Validado con El Machín

## Situación

Hoy un pedido se puede perder entre los mensajes del grupo de WhatsApp: nadie lo confirma y el cliente espera.

## Pasos

1. Llega un pedido y nadie lo confirma.
2. A los 5 minutos el aviso vuelve a sonar y el pedido se marca «Sin atender · 5 min» con color de advertencia, ícono
   y texto.
3. A los 10 minutos se avisa también al administrador.
4. Quien lo ve lo confirma o lo rechaza (CU-004).

## Reglas

- Los minutos de cada aviso son configuración de la sucursal (de fábrica: 5 y 10).
- Un pedido programado para otro día no cuenta como «sin atender» por la hora de entrega, pero sí debe confirmarse.
- El panel nunca esconde un pedido nuevo detrás de otros: los nuevos van siempre arriba.

## Qué puede salir mal

- La pantalla del panel está apagada: el aviso al administrador llega a su dispositivo.

Nota: «Sin atender» es una condición de la orden `recibida`, no un estado (`conceptos/estados.md`).

## Resultado esperado (lo que la prueba comprueba)

- Un pedido «recibido» por más de 5 minutos aparece como «sin atender»; a los 10 se genera el aviso al administrador.
