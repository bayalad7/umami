Insignia de la condición «retrasado»: ícono de alerta, texto y, si se sabe, los minutos de retraso («Retrasado · +8 min»).

## Qué pasa quien lo usa

- `minutes`: los minutos que va pasado de su tiempo. Solo se muestran si son un entero mayor que cero.
- `size`: `md` en listas y tarjetas; `lg` en la pantalla de cocina.

## Por qué es una insignia aparte

«Retrasado» no es un estado: es una **condición** que se suma a uno. Un platillo puede estar «En preparación» y retrasado a la vez, y en la cocina importan las dos cosas. Por eso `LateBadge` va **junto** a la `StatusBadge` del estado, nunca en su lugar.

## Lo que no se hace

- Usar `color-status-late` para otra cosa (por ejemplo, para una mesa que pidió la cuenta: esa usa `color-info`).
- Mostrar el retraso solo con el color de la franja: la insignia lleva ícono y texto.
