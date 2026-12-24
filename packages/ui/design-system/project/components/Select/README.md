Elegir uno de una lista corta: la sección de un producto, la estación, el perfil de impuestos.

## Qué pasa quien lo usa

- `label` (obligatorio): qué se elige («Sección», «Se prepara en»).
- `options`: la lista, cada una con `id`, `label` y, si ayuda, `description` o `isDisabled`.
- `value` y `onChange`: el `id` elegido (`null` si nada).
- `placeholder`, `description`, `errorMessage`, `size` e `isDisabled`.

## Reglas

- Para dos o tres opciones que conviene ver juntas, mejor `ChoiceGroup`.
- La lista se abre en una capa encima de la pantalla; con el teclado se busca escribiendo la primera letra.
