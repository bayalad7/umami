# CU-015 · Pagar a un proveedor desde la caja

- **Rol:** Cajero, con el administrador · **Canal / modalidad:** — · **Sprint:** 2.1 · **Estado:** Validado con El Machín

## Situación

Durante el día se paga a proveedores con el efectivo de la caja (hielo, limones, marisco) y al repartidor de una
entrega pagada por transferencia (CU-018).

## Pasos

1. Toca «Registrar salida» y elige el motivo: «Pago a proveedor», «Envío al repartidor» u «Otro».
2. Escribe el importe y una nota («Hielo, 4 bolsas») y, si hay, toma foto del comprobante.
3. Para «Pago a proveedor» y «Otro», el administrador autoriza con su PIN (CU-024).
4. Toca «Registrar salida · $180.00».

## Reglas

- Toda salida queda en la bitácora de auditoría con persona, autorización, motivo e importe.
- «Envío al repartidor» de una entrega no pide autorización: el importe es el envío calculado de esa orden.
- Una salida baja el efectivo esperado del corte.

## Qué puede salir mal

- No hay efectivo suficiente: «En caja hay $120.00. No alcanza para esta salida.»

## Resultado esperado (lo que la prueba comprueba)

- Una salida sin autorización del administrador se rechaza, salvo el envío al repartidor de una orden.
- El efectivo esperado del turno baja en el importe de cada salida.
