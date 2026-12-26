# CU-017 · Mandar la entrega al repartidor del proveedor

- **Rol:** Cajero (quien atiende los pedidos) · **Canal / modalidad:** todos / a domicilio · **Sprint:** 1.4 (tarifa) y 1.5 (mensaje) · **Estado:** Validado con El Machín

## Situación

El reparto lo hace un **proveedor externo**. Hoy se le pasa el pedido por WhatsApp con su plantilla. El envío se
cobra con su tarifario: una tabla normal y una de lluvia, que aplica cuando el proveedor la pide.

## Pasos

1. Cuando la orden está lista (o un poco antes), toca «Pedir repartidor».
2. Umami prepara el mensaje con la plantilla del proveedor: folio, domicilio con enlace al mapa, teléfono del
   cliente, total y **quién cobra qué** (CU-018).
3. Lo manda por WhatsApp al proveedor.
4. Cuando el repartidor sale, toca «Salió a entregar»: el cliente recibe «Tu pedido #132 va en camino.»
5. Cuando entrega, toca «Entregado».

## Reglas

- **Tarifario de fábrica de El Machín** (el que usa la app provisional; Benjamín confirmó que sigue igual):

  | Hasta km | Normal | Lluvia |
  |---|---|---|
  | 2 | $40.00 | $50.00 |
  | 5 | $40.00 | $55.00 |
  | 6 | $50.00 | $65.00 |
  | 7 | $60.00 | $80.00 |
  | 8 | $70.00 | $95.00 |
  | 9 | $80.00 | $110.00 |
  | 10 | $90.00 | $125.00 |
  | 11 | $105.00 | $145.00 |
  | 12 | $115.00 | $160.00 |
  | 13 | $125.00 | $175.00 |
  | 14 | $135.00 | $190.00 |
  | 15 | $145.00 | $205.00 |
  | 16 | $155.00 | $220.00 |
  | km extra después | $10.00 | $15.00 |

- La tabla normal empieza en 5 km (hasta 5 km cuesta $40.00); la de lluvia tiene un renglón de 2 km.
- Distancia = línea recta × factor de calles (1.3). A partir de medio km se cobra el siguiente: 5.4 km → 5 km,
  5.5 km → 6 km. Se cobra al menos 1 km. El Machín no tiene distancia máxima; otra sucursal puede ponerla y, más lejos, el
  envío queda por confirmar.
- La **tarifa de lluvia** la encienden el cajero o el administrador cuando el proveedor la pide; aplica a los pedidos
  nuevos desde ese momento. Se apaga a mano o sola, al pasar el tiempo configurado en la sucursal: 2 horas de
  fábrica, entre 15 minutos y 12 horas. Volver a encenderla empieza a contar otra vez. Solo aplica a entregas del día de
  operación en curso: un pedido para mañana paga la normal.
- El repartidor del proveedor no usa Umami: solo recibe el mensaje (después se puede mandar un enlace).

## Qué existe hoy

Desde la 1.4.5, la API guarda el tarifario de cada sucursal (`ManageDelivery`, administrador), enciende y apaga la lluvia
(`SetRainRate`, administrador y cajero) y calcula el envío de los pedidos de la web
([ADR-0032](../../adr/0032-mapa-y-distancia-del-envio.md)). Desde la 1.5.2 registra «Pedir repartidor», «Salió a
entregar» y «Entregado» ([ADR-0035](../../adr/0035-estados-del-pedido-pagos-y-bitacora.md)). Faltan las pantallas del tarifario (P-102) y, en la 1.5.3, los
botones y el mensaje al repartidor.

## Qué puede salir mal

- Se activó la lluvia con pedidos ya confirmados: esos se quedan con la tarifa normal salvo que el cliente acepte el
  cambio (CU-033).

## Resultado esperado (lo que la prueba comprueba)

- La tarifa de lluvia que nadie apagó deja de aplicar a los pedidos nuevos al pasar su tiempo; un mesero o un cocinero
  no la pueden encender.

- La tarifa calculada coincide con la tabla en los bordes: 2.0, 5.4, 5.5, 16.4 y 18 km (18 km normal = $155.00 +
  2 × $10.00 = $175.00).
- El mensaje al repartidor dice cuánto cobrar según la forma de pago.
