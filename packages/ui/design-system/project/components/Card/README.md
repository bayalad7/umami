Tarjeta (`Card`): superficie elevada con borde sutil; y título de sección (`SectionTitle`), con un dato opcional a la derecha.

## Qué pasa quien lo usa

- `Card`: `children` y `className` para acomodar el contenido (`grid gap-3`).
- `SectionTitle`: `children` (el título), `aside` (el dato en tinta tenue, «4 personas · 41 min») y `level` (`2` por omisión, `3` dentro de una sección).

## Reglas

- La tarjeta no se toca. Si todo el recuadro debe responder al toque, se usa un botón con ese aspecto (como `DishTile`).
- El título es un encabezado de verdad (`h2` o `h3`): el lector de pantalla salta de sección en sección por ellos.
