# CU-034 · Pedido duplicado por reintento

- **Rol:** Cliente · **Canal / modalidad:** web / recoger y domicilio · **Sprint:** 1.4 · **Estado:** Validado con El Machín

## Situación

El cliente toca «Enviar pedido» con mala señal; la página no recibe respuesta y reintenta, o el cliente vuelve a
tocar. La app provisional encola el pedido en el celular y lo reintenta; si el primero sí llegó, se pueden crear dos.

## Pasos

1. La app genera una llave de idempotencia al preparar el envío y la guarda con el pedido.
2. El primer intento llega al servidor, pero la respuesta se pierde.
3. La app reintenta con la misma llave.
4. El servidor reconoce la llave y responde con la misma orden y el mismo folio.

## Reglas

- Una llave de idempotencia crea como máximo una orden por sucursal (ADR-0013, ADR-0030) y no caduca.
- Un intento rechazado (agotado, precio cambiado, hora no disponible) no gasta la llave: el cliente corrige y reintenta.
- Si el restaurante pausó los pedidos o algo se agotó entre el primer envío y el reintento, el cliente recibe la orden que
  ya tenía, no un rechazo.
- Mientras envía, el botón dice «Enviando pedido…» y no acepta otro toque.
- Si el mismo teléfono manda dos pedidos distintos en pocos minutos (llaves distintas), se crean los dos, pero el
  panel los marca «Posible duplicado» para que el personal confirme con el cliente.

## Qué puede salir mal

- Sin respuesta: «No sabemos si tu pedido llegó» y «Reintentar envío», también después de recargar (1.4.4, ADR-0031).
  Mientras tanto no se puede cambiar el pedido.
- Reintentar solo en cuanto vuelva la señal llega en la 1.4.6.

## Resultado esperado (lo que la prueba comprueba)

- Dos solicitudes con la misma llave devuelven la misma orden y solo hay una en la base de datos.
- La misma llave usada en otra sucursal no choca con la primera.
