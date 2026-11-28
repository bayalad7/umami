# CU-033 · Envío mal calculado

- **Rol:** Cajero (quien atiende) · **Canal / modalidad:** todos / a domicilio · **Sprint:** 1.4 · **Estado:** Validado con El Machín

## Situación

Hoy se cobra de más o de menos el envío: el cliente marca mal su ubicación, el texto de la dirección no coincide con
el mapa o el proveedor pide la tarifa de lluvia después de confirmar.

## Pasos

1. Al confirmar (CU-004), quien atiende ve la distancia en el mapa y la tarifa aplicada.
2. Si la ubicación está mal, toca «Corregir ubicación», mueve el marcador y Umami recalcula: «Envío · 6 km · $50.00
   → 8 km · $70.00».
3. Umami prepara el mensaje para el cliente con el nuevo total; si no acepta, puede cambiar a recoger o cancelar.

## Reglas

- El envío solo lo calcula el servidor con el tarifario vigente.
- Un cambio de envío después de enviar el pedido guarda el valor anterior, el nuevo, el motivo y quién lo cambió.
- El cambio de tarifa normal a lluvia no se aplica solo a pedidos ya confirmados.

## Resultado esperado (lo que la prueba comprueba)

- Corregir la ubicación recalcula el envío y el total, y deja registro del cambio.
