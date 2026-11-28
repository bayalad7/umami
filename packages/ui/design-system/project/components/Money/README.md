Importe en pesos con el formato de Umami (`$1 250.00`) y cifras tabulares, para que las columnas de números se alineen.

## Qué pasa quien lo usa

- `cents`: el importe en **centavos enteros** (`125000` = $1 250.00). Un número con decimales es un error del programa y el componente falla a propósito.
- `className`: el tamaño (por ejemplo `text-5xl font-bold` para el total en caja).

## Reglas

- Este componente **muestra** precios; nunca los calcula. Los precios los calcula el servidor.
- Los miles se separan con un espacio que no se parte; dos decimales siempre; negativos con signo menos («−$35.00»).
- Para escribir el importe en un texto (un botón «Cobrar $1 250.00»), usa `formatMoney(cents)`.
