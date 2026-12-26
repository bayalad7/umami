# CU-001 · Pedir a domicilio por la web

- **Rol:** Cliente · **Canal / modalidad:** web / a domicilio · **Sprint:** 1.4 · **Estado:** Validado con El Machín

## Situación

Un cliente recibe el enlace del menú por WhatsApp (de alguno de los cuatro que ofrecen a sus conocidos) y quiere que
le lleven su pedido a casa. Hoy arma el pedido en la web provisional y esta lo manda por WhatsApp; en Umami el pedido
llega directo al panel de pedidos (CU-004).

## Pasos

1. Abre el menú. Ve si el restaurante recibe pedidos ahora y para qué días y horas.
2. Elige un platillo, por ejemplo Ceviche: tamaño (½ litro, litro o kilo), marisco (uno o más; con 2 o más se cobra
   precio Mixto) y picor (opcional). El botón muestra el precio: «Agregar al pedido · $320.00».
3. Repite con otros platillos y extras (tostadas, refrescos). Abre «Ver pedido · 3 platillos · $660.00».
4. Elige «A domicilio», escribe su teléfono, su nombre y su dirección y marca su domicilio en el mapa
   (opcional, CU-044).
5. Ve el costo del envío según la distancia: «Envío (6 km) $50.00».
6. Elige el horario: «Lo antes posible» o una hora de las disponibles (por ejemplo «jueves 27 de noviembre, 14:00»).
7. Elige cómo paga: «Efectivo al recibir» o «Transferencia antes de preparar».
8. Toca «Enviar pedido · $710.00». Ve la pantalla de seguimiento con su folio (CU-003).

## Reglas

- El precio de cada platillo lo calcula el servidor con las reglas de precio; la pantalla solo muestra una vista
  previa probada con los mismos casos (`contracts/examples/pricing/`).
- **Mixto:** si el cliente elige 2 mariscos se cobra la fila «Mixto» del producto y tamaño (Ceviche litro: $320.00).
- **Pulpo:** se puede pedir solo (decisión de Benjamín, 28 nov 2026). La app provisional no lo permitía
  (`solo_combinado`); en Umami no hay esa restricción: el pulpo solo se cobra con su propio precio, que hoy es igual al
  del Mixto.
- Solo se ofrecen las combinaciones que tienen precio; lo agotado se ve con «Agotado por hoy» y no se puede pedir.
- El envío se calcula con el tarifario de la sucursal (CU-017): distancia en línea recta × factor de calles, se
  cobra el km siguiente a partir de medio km, tabla normal o de lluvia, y km extra después de la tabla.
- **No hay distancia máxima** de entrega en El Machín: más allá de la tabla se cobra el km extra.
- Un teléfono copiado de los contactos se acepta aunque traiga espacios, guiones o marcas invisibles.
- El cliente se identifica por los últimos 10 dígitos de su teléfono; si la dirección cambia o queda a más de 60 m de
  una guardada, se guarda como un domicilio nuevo.
- Con **transferencia**, el cliente transfiere pedido + envío; la orden no pasa a preparación hasta que caja confirma
  el pago (CU-013, CU-031).
- Con **efectivo al recibir**, el repartidor del proveedor cobra pedido + envío (CU-018).
- Cada envío lleva una llave de idempotencia: si se toca dos veces o se reintenta, se crea una sola orden (CU-034).

## Qué puede salir mal

- No marca su domicilio en el mapa, o el mapa no se puede ver: el pedido se manda con el envío «Por confirmar» y el
  restaurante le dice cuánto es (CU-044).
- Ya pasó la hora de corte o el día no tiene entregas (CU-035).
- Un platillo se agotó mientras armaba el pedido: «Se agotó el pulpo. Cambia el marisco de tu Ceviche mixto o quítalo para
  enviar tu pedido.»
- El precio cambió entre la vista previa y el envío: se muestra el nuevo total antes de confirmar. El servidor no crea la
  orden hasta que el cliente la manda con el total nuevo (ADR-0030).

## Resultado esperado (lo que la prueba comprueba)

- Se crea una orden con canal `web`, modalidad `delivery`, estado «recibida» (`received`), folio de la sucursal y del día, y los
  artículos con su precio congelado.
- El total de la orden es la suma de los artículos más el envío calculado por el servidor ($660.00 + $50.00); la
  cuenta del restaurante es solo el consumo ($660.00).
- El panel de pedidos recibe el aviso en tiempo real (CU-004).
