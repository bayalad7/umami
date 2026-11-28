# CU-008 · Agregar otra tanda a la mesa

- **Rol:** Mesero · **Canal / modalidad:** sala / comer aquí · **Sprint:** 2.2 · **Estado:** Validado con El Machín

## Situación

En El Machín los clientes piden por tandas: primero unas micheladas y un ceviche, después otro aguachile.

## Pasos

1. Abre la orden de la mesa.
2. Agrega los platillos nuevos; los ya enviados se ven aparte, con su estado.
3. Toca «Enviar a cocina». Solo se mandan los nuevos.

## Reglas

- Cada envío crea comandas nuevas; nunca se vuelve a mandar lo que ya estaba en cocina.
- Si ya hay una comanda abierta de la misma orden y estación, la nueva se muestra **agrupada con la mesa y marcada
  «Agregado»**, con su propio reloj en 0 (CU-036).
- La cuenta acumula todas las tandas hasta cobrar (CU-013, CU-014). Si la cuenta ya se pagó y piden algo más, se abre
  una cuenta nueva con lo agregado; no hace falta autorización del administrador.

## Qué puede salir mal

- El mesero agrega a la mesa equivocada: puede mover los artículos no enviados a otra mesa; los enviados, con
  autorización (CU-024).

## Resultado esperado (lo que la prueba comprueba)

- Un segundo envío crea comandas solo con los artículos nuevos.
