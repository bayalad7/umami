Un ícono del vocabulario de Umami (`appIcons`): un nombre por significado, con su ícono de Lucide.

## Qué pasa quien lo usa

- `name`: el significado (`ready`, `cash`, `kitchen`, `delivery`…). Un mismo significado tiene siempre el mismo dibujo.
- `label`: solo si el ícono va **sin** texto al lado; si va junto a un texto que dice lo mismo, se omite y el ícono queda oculto para el lector de pantalla.
- `size`: en píxeles (20 por omisión).

## Reglas

- Trazo de 2 px y el color del texto que lo rodea.
- Los íconos de estado son fijos: `pending` reloj, `preparing` flama, `ready` palomita, `delivered` doble palomita, `cancelled` equis, `late` triángulo.
- Si falta un significado, se agrega a `appIcons` en el paquete; no se usa un ícono de Lucide directo.
