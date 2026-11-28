# CU-012 · Abrir turno con fondo

- **Rol:** Cajero · **Canal / modalidad:** — · **Sprint:** 2.1 · **Estado:** Validado con El Machín

## Situación

Una sola persona maneja la caja. El día empieza con un fondo en efectivo para dar cambio.

## Pasos

1. Entra con su PIN y toca «Abrir turno».
2. Cuenta el fondo y lo escribe: «Fondo inicial · $500.00».
3. Toca «Abrir turno · $500.00». Ya se pueden cobrar órdenes.

## Reglas

- Hay un solo turno abierto por caja.
- No se puede cobrar en efectivo sin un turno abierto.

## Qué puede salir mal

- El turno anterior no se cerró: «El turno de ayer sigue abierto. Haz su corte antes de abrir uno nuevo.»

## Resultado esperado (lo que la prueba comprueba)

- Un turno nuevo guarda fondo, persona y hora; un segundo turno en la misma caja se rechaza.
