Escribir un importe en pesos: precios, recargos y precios propios de una sucursal.

## Qué pasa quien lo usa

- `label` (obligatorio aunque no se vea): «Precio de Pescado, Litro». Con `hideLabel`, solo lo lee el lector de pantalla (en una tabla, la fila y la columna ya lo dicen a la vista).
- `valueCents` y `onChange`: centavos enteros (ADR-0012); `null` si se vació, solo con `allowEmpty`.
- `minCents`: 1 para un precio (nunca cero), 0 para un recargo.
- `description`, `errorMessage`, `size` e `isDisabled`.

## Reglas

- Acepta «230», «230.50» o «1,250»; al salir del campo muestra dos decimales.
- Lo que no es un importe se marca con su ayuda («Escribe el importe en pesos, por ejemplo 230.50.») y el valor se queda con el último importe bueno.
- El `$` es fijo y el teclado del celular es el decimal.
