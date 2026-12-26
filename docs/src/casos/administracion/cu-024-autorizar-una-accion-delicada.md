# CU-024 · Autorizar una acción delicada

- **Rol:** Administrador · **Canal / modalidad:** — · **Sprint:** 2.2 (el modo local, en la 1.2.3) · **Estado:** Validado con El Machín; modo local implementado (1.2.3), remoto en la 2.2.3 (P-066)

## Situación

Benjamín decidió que **solo el administrador** autoriza lo delicado.

## Pasos

1. Alguien intenta una acción delicada; Umami pide: «Esta acción necesita autorización del administrador.»
2. El administrador escribe su PIN en ese mismo dispositivo (o aprueba desde el suyo).
3. La acción se hace y queda en la bitácora con quién la pidió y quién la autorizó.

## Reglas

Necesitan autorización:

- cancelar un platillo ya preparado sin cobrarlo (CU-029);
- descuentos y reabrir una cuenta cobrada;
- salidas de caja, excepto el envío al repartidor (CU-015);
- cerrar un corte con diferencia (CU-032);
- preparar antes de confirmar una transferencia (CU-031);
- mandar un pedido a entregar sin haber recibido el dinero (CU-018);
- anular una entrega que no se pudo hacer y no se reintenta (CU-039);
- mover a otra mesa un artículo que ya se envió a cocina (CU-008);
- devolver dinero al cliente (CU-028, CU-030, CU-031).

## Resultado esperado (lo que la prueba comprueba)

- Ninguna de esas acciones se completa sin el PIN de un usuario con rol de administrador en esa sucursal.
