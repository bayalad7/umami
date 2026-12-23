Contador de cantidad: quitar uno, el número y agregar uno.

## Qué pasa quien lo usa

- `label` (obligatorio): qué se cuenta. Con `hideLabel` no se ve, pero sigue nombrando al campo («Cantidad de Ceviche de pescado»).
- `value`, `defaultValue` y `onChange`: la cantidad, un entero.
- `minValue` y `maxValue`: por omisión, de 1 a 99.
- `size`: `staff` (48 px, por omisión) o `customer` (44 px).

## Reglas

- Pasar de 1 a 0 no borra el platillo: quitarlo del pedido es una acción aparte, para que un toque de más no lo pierda.
- Siempre cuenta de uno en uno, sin decimales. Se puede escribir el número y usar las flechas ↑ ↓.
