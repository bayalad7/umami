Grupo de opciones elegibles (`ChoiceGroup`) con sus opciones (`Choice`): de una, como el tamaño, o de varias, como los mariscos o las formas de pago.

## Qué pasa quien lo usa

- `label` (obligatorio): el nombre del grupo. Con `hideLabel` no se ve, pero el lector de pantalla lo conserva (para cuando la pantalla ya tiene un título justo arriba).
- `description`: la regla, al lado del nombre («Obligatorio · elige 1»).
- `selectionMode`: `single` (por omisión) o `multiple`.
- `isClearable` (solo en `single`): la elegida se puede quitar tocándola otra vez, para las preguntas opcionales («¿Con queso?»). Se pinta como casillas, porque un radio no se desmarca, y elegir otra reemplaza a la anterior.
- `value`, `defaultValue` y `onChange`: la elección es **siempre una lista** de los `value` de cada opción, también en `single`, para que los dos modos se usen igual.
- `size`: `staff` (48 px, por omisión) o `customer` (44 px).
- Cada `Choice` lleva `value`, `label`, y opcionalmente `extraCents` (se ve «+ $240.00»; con 0 no se escribe nada), `isDisabled` y `soldOut`.

## Reglas

- Elegida se ve con borde y fondo de acento, en negritas y con una palomita: nunca solo con color.
- En `single` se recorre con las flechas; en `multiple`, con Tab y espacio.
- El precio extra llega calculado: la opción no suma nada.
- Deshabilitada se ve con fondo hundido y tinta secundaria, nunca con transparencia; agotada además dice «Agotado» con el ícono de aviso.
