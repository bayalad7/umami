El logo de Umami como componente: el isotipo «Los cinco sabores» solo o con el nombre, y cambia de tema solo.

## Qué pasa quien lo usa

- `variant`: `isotipo` (por omisión), `horizontal` (el logotipo principal) o `apilado` (secundario, solo espacios cuadrados).
- `size`: el alto en píxeles; el ancho sale solo. Mínimos: isotipo 24 (abajo de eso, el favicon de `assets/Logos`), horizontal 20, apilado 48.
- `tone`: `color` (por omisión: puntos en `color-ink` y el quinto en `color-accent`) o `mono` (todo en el color del texto que lo rodea).
- `title`: el nombre para el lector de pantalla («Umami» por omisión). Si va junto al nombre escrito, `title={null}`.

## Reglas

- Se usa tal cual: no se gira, no se estira, no se cambia el color del punto de acento (ver el manual de marca).
- En encabezados usa `variant="horizontal"`; el apilado no se usa en barras ni en tamaños chicos (el nombre se vuelve ilegible).
