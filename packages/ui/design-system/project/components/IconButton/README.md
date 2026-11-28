Botón de solo ícono (cerrar, agregar, borrar), cuadrado y del tamaño táctil mínimo.

## Qué pasa quien lo usa

- `icon`: el ícono, del vocabulario `appIcons`.
- `label`: **obligatorio**. Lo que hace el botón en palabras («Cerrar», «Agregar platillo»). Lo lee el lector de pantalla y lo usan las pruebas.
- `variant`: `ghost` por omisión; `secondary` o `danger` cuando hace falta.
- `size`: `staff` (48 × 48 px) o `customer` (44 × 44 px).

## Lo que no se hace

- Usarlo para la acción principal de la pantalla: esa lleva texto (`Button`).
- Íconos que no están en `appIcons`.
