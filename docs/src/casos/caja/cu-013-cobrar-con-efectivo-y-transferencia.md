# CU-013 · Cobrar con efectivo y transferencia, con propina

- **Rol:** Cajero · **Canal / modalidad:** todos · **Sprint:** 2.4 (transferencias del pedido en línea: 1.5) · **Estado:** Validado con El Machín

## Situación

El Machín acepta **efectivo y transferencia**. Las transferencias se confirman revisando la app del banco. La propina
es libre: en efectivo o sumada al pago.

## Pasos

1. Abre la cuenta (`ux/bocetos/caja-cobro.png`) y ve el total: «Total · $1 250.00».
2. Agrega los pagos:
   - «Efectivo · $1 000.00», con «Recibido $1 000.00» y el cambio;
   - «Transferencia · $250.00»: revisa en la app del banco que llegó y toca «Confirmar transferencia».
3. Si hay propina, la agrega aparte: «Propina · $100.00» (en efectivo o en la transferencia).
4. Toca «Cobrar e imprimir ticket». El ticket lleva el código para facturar (CU-019).

## Reglas

- La propina se registra aparte del consumo y no lleva IVA.
- Una transferencia sin confirmar no cuenta como cobrada (CU-031).
- El boceto de cobro se queda como está (validado por Benjamín).
- Las formas de pago usan el catálogo del SAT (efectivo `01`, transferencia `03`); la tarjeta queda para después.

## Qué puede salir mal

- Los pagos no completan el total: «Faltan $125.00 por cobrar» y el botón queda deshabilitado.

## Resultado esperado (lo que la prueba comprueba)

- Una cuenta se cierra solo cuando los pagos confirmados suman el total; la propina no cambia el total del consumo.
- El cambio se calcula solo sobre el efectivo.
