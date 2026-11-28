Botón de Umami: la acción que una persona toca, con texto de verbo y objeto («Enviar a cocina», «Cobrar $1 250.00»).

## Cuándo usarlo

- `variant="primary"` (pitaya) para la acción principal de la pantalla. **Una sola por pantalla.**
- `variant="secondary"` para acciones de apoyo («Dividir cuenta», «Cancelar»).
- `variant="danger"` para acciones que destruyen o anulan («Cancelar pedido», «Borrar platillo»); pide confirmación en la pantalla que lo usa.
- `variant="ghost"` para acciones discretas en barras y listas.

## Qué pasa quien lo usa

- `children`: el texto. Verbo + objeto, en español de México. Nunca «Aceptar» ni «OK» solos.
- `onPress`: la acción. Funciona igual con dedo, ratón y teclado (Enter y espacio).
- `isPending`: mientras la acción corre. Muestra el ícono de carga e **ignora más toques**: así un cajero que toca dos veces «Cobrar» no cobra dos veces.
- `isDisabled`: cuando la acción no se puede hacer todavía; explica cerca por qué.
- `icon`: un ícono del vocabulario (`appIcons`) antes del texto.
- `size`: `staff` (por omisión, 48 px de alto) en pantallas del personal; `customer` (44 px) en la web de pedidos.

## Lo que no se hace

- Dos botones `primary` en la misma pantalla.
- Un botón con solo ícono: usa `IconButton`, que exige su nombre.
- Colores a mano: el botón ya usa `color-accent` y `color-accent-hover`, `color-border-strong`, y `color-error` y `color-error-hover` en «peligro». Bajo el ratón el fondo se aleja de su tinta para no perder contraste.
