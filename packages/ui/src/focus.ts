// focus.ts — el anillo de foco de Umami, compartido por todos los componentes que se pueden tocar.

/**
 * Clases del anillo de foco para un elemento de React Aria (botón, opción, mosaico).
 *
 * Cómo funciona: `outline-none` quita el contorno del navegador y, cuando el foco llega con el teclado
 * (`data-focus-visible`, que pone React Aria), se dibuja el de Umami con el token `border-focus`.
 *
 * Por qué así: un solo lugar para el foco hace que se vea igual en toda la app. `outline-solid` es necesario: en
 * Tailwind v4, `outline-none` deja el estilo del contorno en «ninguno» y sin `outline-solid` el anillo tendría ancho
 * pero no se vería (revisión de la sesión 0.2.4). El texto está escrito completo porque Tailwind encuentra las clases
 * leyendo el código: una clase armada al vuelo no la generaría.
 */
export const FOCUS_RING =
  'outline-none data-focus-visible:outline-3 data-focus-visible:outline-offset-2 ' +
  'data-focus-visible:outline-solid data-focus-visible:outline-border-focus';

/**
 * El mismo anillo de foco para un elemento HTML común (un enlace `<a>` del router, por ejemplo), que no pasa por React
 * Aria y por eso no recibe `data-focus-visible`: usa la variante `focus-visible:` del navegador, que se activa igual,
 * solo cuando el foco llega con el teclado.
 */
export const FOCUS_RING_NATIVE =
  'outline-none focus-visible:outline-3 focus-visible:outline-offset-2 ' +
  'focus-visible:outline-solid focus-visible:outline-border-focus';
