# CU-037 · Retener el plato fuerte

- **Rol:** Mesero · **Canal / modalidad:** sala / comer aquí · **Sprint:** 2.2 · **Estado:** Validado con El Machín

## Situación

Un grupo pide entradas y fuertes. El mesero captura todo, pero manda a cocina primero las entradas y deja el fuerte
para cuando las entradas ya salieron. Ese fuerte no debe poner en rojo la mesa.

## Pasos

1. Captura los platillos de cada tiempo: entradas y fuertes (`ux/bocetos/mesero-orden.png`).
2. Toca «Enviar entradas». Los fuertes quedan en la orden con la etiqueta «Retenido · sin enviar».
3. Cuando las entradas están entregadas, toca «Enviar fuertes»: se crea la comanda de los fuertes y su reloj empieza en 0.

## Reglas

- Un fuerte retenido es un artículo **sin enviar**: no está en ninguna comanda, no cuenta para el retraso y no pone en
  rojo la mesa (CU-036).
- El mapa de mesas toma su estado solo de lo **enviado**: la mesa con entradas entregadas y fuertes retenidos se ve
  «Ocupada», no «Retrasado».
- Al cobrar, un artículo retenido que nunca se envió se puede quitar sin motivo (CU-029).

## Qué puede salir mal

- Se pide la cuenta con fuertes sin enviar: «Hay 2 fuertes sin enviar. Envíalos o quítalos para cobrar.»

## Resultado esperado (lo que la prueba comprueba)

- Una mesa con todas las comandas enviadas entregadas y artículos sin enviar no aparece como retrasada.
- Enviar los fuertes crea una comanda nueva con reloj en 0.
