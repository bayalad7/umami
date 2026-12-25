Hoja a pantalla completa (`Sheet`) para lo que necesita toda la pantalla del celular sin perder el lugar de abajo: el cliente arma su platillo y, al volver, el menú sigue donde lo dejó.

## Qué pasa quien lo usa

- `isOpen` y `onClose`: la pantalla la abre y la cierra (en la web de pedidos, con la dirección: `?producto=<id>`).
- `title` (obligatorio): lo que se está viendo («Ceviche»); nombra a la hoja para el lector de pantalla.
- `backLabel`: lo que dice la flecha de arriba al lector de pantalla («Volver al menú»; por omisión, «Volver»).
- `children`: el contenido, que se desliza si no cabe.
- `footer`: lo que se queda fijo abajo, casi siempre la acción principal («Agregar al pedido · $300.00»).
- `size`: `customer` (44 px, por omisión) o `staff` (48 px) para la flecha.

## Reglas

- Mientras está abierta, el foco no sale de la hoja; Esc y la flecha la cierran y el foco regresa a lo que la abrió.
- No se cierra al tocar fuera: ocupa toda la pantalla.
- Una sola acción `primary`, en el pie; el contenido no repite el botón.
