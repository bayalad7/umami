# CU-016 · Corte de caja y reparto de propinas

- **Rol:** Cajero · **Canal / modalidad:** — · **Sprint:** 2.1 · **Estado:** Validado con El Machín

## Situación

Al cerrar, hoy se cuentan el efectivo y las transferencias y se comparan con los pedidos. Las propinas se juntan y se
reparten entre todos. Los **cobros que no cuadran** son un problema que se repite.

## Pasos

1. Toca «Hacer corte final».
2. Cuenta el efectivo y lo escribe; Umami lo compara con lo esperado:
   fondo + ventas en efectivo (importe de la venta, ya sin el cambio) + propinas en efectivo + efectivo recibido de
   repartidores − salidas (incluidos los envíos pagados a repartidores) − devoluciones en efectivo.

   Ejemplo: fondo $500.00; una venta de $415.00 que el cliente paga con $500.00 (se le dan $85.00 de cambio) y deja
   $50.00 de propina en efectivo. Esperado: $500.00 + $415.00 + $50.00 = **$965.00**.

   El efectivo que el repartidor paga al negocio se cuenta **una sola vez**, como «recibido de repartidores», no
   también como venta en efectivo: con fondo $500.00 y una entrega en efectivo de $660.00, el esperado es
   **$1 160.00**.
3. Revisa la lista de transferencias confirmadas del turno contra la app del banco.
4. Ve las propinas del turno y entre cuántas personas se reparten.
5. Toca «Cerrar turno · diferencia $0.00».

## Reglas

- El corte muestra por separado: ventas por forma de pago, propinas, salidas, envíos pagados a repartidores y
  devoluciones pendientes.
- No se cierra el turno con órdenes entregadas y sin cobrar, ni con transferencias sin confirmar (o se marcan
  pendientes con autorización).
- Se puede hacer un corte parcial (X) en cualquier momento sin cerrar el turno.

## Qué puede salir mal

- Hay diferencia: CU-032.

## Resultado esperado (lo que la prueba comprueba)

- El efectivo esperado es $965.00 en el ejemplo, y coincide con la fórmula en un turno con ventas, propinas,
  salidas, devoluciones y entregas en efectivo.
- El turno no se cierra con órdenes por cobrar.
