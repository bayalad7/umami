Opciones que se pueden elegir varias veces («3 tacos: 2 de pastor y 1 de suadero»): un contador por opción y, entre todas, no más del máximo del grupo. Es lo que usa una pregunta del menú con `allow_repeats`.

## Qué pasa quien lo usa

- `label` (obligatorio): el nombre del grupo («Tacos (3)»); nombra al grupo para el lector de pantalla.
- `description`: la regla, al lado del nombre («Elige 3 · puedes repetir»).
- `max`: cuántas se eligen en total, contando las repetidas.
- `value` y `onChange`: lo elegido, con repetidos (`['pastor', 'pastor', 'suadero']`), la misma forma que reciben `@umami/domain` y la API.
- `size`: `staff` (48 px, por omisión) o `customer` (44 px).
- Cada opción es un `RepeatChoice` con `value`, `label`, `extraCents` (el recargo de cada una), `canAdd` (si se puede agregar otra con lo elegido; lo decide `offeredOptions`) y `soldOut`.

## Reglas

- Al llegar al máximo se apagan todos los «Agregar uno»; los «Quitar uno» siguen.
- Agotada dice «Agotado por hoy» con su ícono y fondo hundido, nunca con transparencia; se puede quitar lo que ya llevaba, no agregar.
- El grupo dice «Llevas 2 de 3» en una región que el lector de pantalla anuncia al cambiar.
- El recargo llega calculado; el grupo no suma precios.
