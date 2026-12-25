# CU-042 · Armar un platillo

- **Rol:** Cliente · **Canal / modalidad:** web (la página de pedidos de la sucursal) · **Sprint:** 1.4 ·
  **Estado:** Implementado en la 1.4.2

## Situación

El cliente ya está viendo el menú en su celular (CU-041) y quiere un platillo con sus opciones: el tamaño, el marisco,
el sabor, el picor o, en un combo, cuántos tacos de cada uno. Lo arma con una mano, a veces con un lector de pantalla,
y antes de agregarlo quiere saber cuánto va a pagar. Este caso es el paso 2 de CU-001 y CU-002 en detalle; ver el
pedido, enviarlo y pagarlo siguen en esos casos (sesiones 1.4.3 y 1.4.4).

Se escribió en la sesión 1.4.2 junto con su implementación (ADR-0029 §7).

## Pasos

1. En el menú, el cliente toca un platillo. Se abre una hoja a pantalla completa con su nombre arriba y una flecha
   para volver. La dirección cambia a `/{dirección}?producto=<id>`: el botón «Atrás» del celular la cierra, y el
   enlace se puede compartir para abrir directo ese platillo.
2. Si el platillo tiene varias presentaciones, la primera pregunta es «Tamaño» (½ litro, litro, kilo) o
   «Presentación» (sencilla, con camarón); viene elegida la primera. Al cambiarla pueden cambiar las preguntas: la
   michelada «Con Camarón» pregunta el camarón y la sencilla no.
3. Cada pregunta dice su regla al lado del nombre: «Elige 1», «Obligatorio · hasta 4», «Opcional», «Elige 3 · puedes
   repetir». Si tiene respuesta por omisión (el picor «Sin picante»), ya viene elegida.
4. Elige sus opciones. Solo puede tocar las que se pueden pedir con lo que ya eligió; una opción agotada se ve con
   «Agotado» y su ícono, y no se puede elegir. En una pregunta que permite repetir (los tacos del combo), cada opción
   tiene un contador y el grupo dice «Llevas 2 de 3».
5. Si quiere, escribe una nota para la cocina («sin cebolla», hasta 200 caracteres, con contador) y cambia la
   cantidad (de 1 a 99).
6. El botón de abajo muestra el precio de lo que lleva, con la cantidad: «Agregar al pedido · $320.00». El precio
   cambia en cuanto cambia una opción (con dos mariscos, el ceviche cobra el precio Mixto).
7. Toca el botón. Si falta algo, la hoja no se cierra: dice qué falta («Falta elegir Sabor.») debajo de esa pregunta
   y lleva el foco ahí. Si está completo, la hoja se cierra, el menú sigue donde estaba y la barra de abajo dice
   «Agregaste Ceviche» y «Tu pedido · 1 platillo · $320.00».

## Reglas

- **El precio es una vista previa.** La hoja lo calcula con `@umami/domain` (`priceItem` y `offeredOptions`), que pasa
  los mismos casos de `contracts/examples/pricing/` que el servidor; el servidor lo vuelve a calcular al recibir el
  pedido (1.4.3) y, si cambió, avisa (CU-001).
- **Solo se ofrece lo que tiene precio.** Una opción que no tiene precio con lo ya elegido (o que llevaría la pregunta
  más allá de su máximo) no se puede tocar; un platillo sin ninguna combinación con precio se ve «Agotado por hoy» en
  el menú y no abre la hoja (el servidor lo marca agotado desde la 1.3.2; los casos compartidos lo prueban desde la
  1.4.2, P-096).
- **Lo agotado nunca se comunica solo con color ni con transparencia:** texto, ícono y fondo hundido
  ([Sistema de diseño](../../ux/sistema-diseno.md)).
- **Una pregunta opcional de una respuesta se puede desmarcar** («¿Con queso?»): se toca otra vez la elegida.
- **Lo agotado nunca cuenta como elegido.** Si una respuesta se agota con la hoja abierta (la página se actualiza sola
  cada minuto), se quita de lo elegido y el precio cambia; si se agota el platillo, la hoja se queda abierta y al tocar
  el botón dice que ya no se puede pedir.
- **Las preguntas que no aplican se olvidan.** Lo elegido en una pregunta que deja de aplicar al cambiar la
  presentación no viaja con el platillo.
- **El pedido vive en el navegador mientras la página está abierta.** Hasta la 1.4.4 no se guarda en el dispositivo:
  al recargar se pierde (ADR-0029 §7).
- Nada específico de un restaurante: las preguntas, las reglas, las respuestas por omisión y los precios salen del
  menú de cada sucursal. Se prueba con El Machín y con la taquería de ejemplo.

## Qué puede salir mal

- **Falta una pregunta obligatoria:** «Falta elegir Marisco.» bajo esa pregunta, anunciado por el lector de pantalla,
  con el foco en ella.
- **Se agota mientras lo arma** (el menú del día cambió y la página ya lo sabe): «Se agotó por hoy: ya no se puede
  pedir.» y el botón no lo agrega.
- **Una combinación que el menú no permite** (no debería pasar si la hoja solo ofrece lo que tiene precio): «Esta
  combinación no se puede pedir. Cambia alguna opción.»
- **Un enlace viejo** con un producto que ya no está en el menú, o que está agotado: solo se ve el menú, sin error.
- **Recarga la página:** pierde lo que llevaba (hasta la 1.4.4).

## Resultado esperado (lo que la prueba comprueba)

- `apps/pedidos/src/storefront/ProductSheet.test.tsx`, con el menú de El Machín y el de la taquería:
  - el aguachile no se agrega hasta elegir marisco, sabor y picor; cada vez dice qué falta y lleva el foco ahí; con
    todo, «$160.00», y con cantidad 2, «$320.00»; las reglas «Obligatorio · hasta 4» y «Elige 1»;
  - el ceviche con dos mariscos cobra el litro Mixto ($320.00) con el picor ya elegido; el pulpo agotado dice
    «Agotado» y no se puede elegir;
  - los tacos empanizados (una sola presentación) no preguntan la presentación: pescado $35.00, camarón o los dos
    $45.00;
  - la michelada sencilla no pregunta el camarón y «Con Camarón» sí ($185.00);
  - un producto simple se agrega de una vez, la hoja se cierra y la barra dice «Tu pedido · 2 platillos» con su total;
    la nota con su contador;
  - el combo taquero con 3 tacos repetidos y una bebida, con el recargo del bistec y del agua fresca;
  - un platillo agotado no es enlace; «Volver al menú» regresa en el historial; con el enlace del platillo se abre
    directo y al cerrar queda el menú; un producto que no existe solo muestra el menú.
- `apps/pedidos/src/storefront/product.test.ts`: la regla de cada pregunta y el mensaje de lo que falta.
- `packages/ui/src/Sheet.test.tsx`, `RepeatChoice.test.tsx` y `controls.test.tsx` («Choice agotada o sin recargo»).
- `TestPublicMenuShowsAsSoldOutWhatCannotBeBuilt` (Go) y los casos `sold_out` de `from-price.json` en los dos
  negocios: lo que no se puede armar sale agotado.
- `TestFirstViewMatchesTheSavedPages` (Go) y `apps/pedidos/src/prerender.test.tsx`: la tarjeta es un enlace al
  platillo también en la primera vista que escribe Go.
