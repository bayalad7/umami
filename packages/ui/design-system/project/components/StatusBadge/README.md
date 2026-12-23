Insignia de un estado de operación: color, ícono y texto, siempre los tres.

## Qué pasa quien lo usa

- `status`: `pending`, `preparing`, `ready`, `delivered` o `cancelled`. El texto («Pendiente», «En preparación», «Listo», «Entregado», «Cancelado») y el ícono los pone el componente.
- «Retrasado» no es un estado sino una condición: se muestra con `LateBadge`, junto a esta insignia.
- `size`: `md` en listas y tarjetas; `lg` en la pantalla de cocina, que se lee a un metro.

## Por qué el texto no se puede quitar

Un estado nunca se comunica solo con color: alguien que no distingue el rojo del verde, o una pantalla de cocina con reflejos, tiene que poder leerlo. El color (`color-status-*`) y el ícono ayudan a reconocerlo de un vistazo; el texto lo dice.

## Lo que no se hace

- Usar los colores `color-status-*` para otra cosa que no sea mostrar un estado. Para acciones destructivas (el `Button` «peligro») y avisos de error se usan los colores de sistema `color-error-*`.
- Usar el acento (pitaya) para un estado.
