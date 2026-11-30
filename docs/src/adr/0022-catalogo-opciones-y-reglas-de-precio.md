# ADR-0022: Catálogo con variantes, grupos de opciones y reglas de precio

- **Estado:** Aceptado — sesión 0.3.3
- **Fecha:** 2026-11-28

## Contexto

El menú de El Machín es una matriz: **producto × marisco × sabor × tamaño**, con una fila «Mixto» cuando se eligen dos o
más mariscos, precios distintos por tamaño en cada producto, productos que se cobran por pieza, micheladas cuyo precio
depende de su tipo y extras simples. La app provisional lo resolvía con columnas y banderas escritas para mariscos
(`flujo`, `cobro`, `sabores`, `tostitos`, `solo_combinado`) y calculaba el precio dos veces (JavaScript y PHP). El POS
anterior no tenía modificadores. Umami se va a vender a otros restaurantes (fase 4): el modelo no puede traer palabras
como «marisco» en sus columnas.

Se agregó después de una pregunta de Benjamín (28 nov 2026): *¿qué pasa si otro negocio, o una cadena, contrata Umami?*
Por eso el ADR cubre también el menú por empresa y la prueba con un segundo negocio.

## Decisión

1. **Producto → variantes.** Un producto tiene una o más **variantes**: presentaciones con nombre propio (½ litro,
   litro, kilo, pieza, el tipo de una michelada). Un producto sin presentaciones (un refresco) tiene una sola.
2. **Producto → grupos de opciones → opciones.** Un **grupo** es una pregunta (marisco, sabor, picor) con mínimo y máximo
   y, si se quiere, una opción por omisión (el picor «sin picante»). Un grupo puede aplicar solo a ciertas variantes
   (el camarón de la michelada). Los grupos **pertenecen al producto** (no hay biblioteca compartida en v1).
3. **Reglas de precio con condiciones.** Una **regla** dice «para esta variante, si se cumplen estas condiciones, cuesta
   X». Una condición es `includes` (se eligió esa opción), `count` (se eligieron exactamente N del grupo) o
   `count_at_least` (N o más). «Mixto» es la regla `marisco count_at_least 2`; un marisco solo es `includes` +
   `count 1`.
4. **Exactamente una regla coincide.** Si ninguna coincide, la combinación **no se ofrece** («solo se ofrece lo que
   tiene precio»); si coinciden dos, el catálogo está mal y **no se puede guardar**. Así el precio no depende del orden
   de las reglas.
5. **El precio de un artículo** es el de la regla más los recargos de las opciones (`price_delta_cents`, que El Machín no
   usa), por la cantidad. Se calcula **solo en el servidor** (ADR-0004); la vista previa de las apps usa los mismos
   casos de `contracts/examples/pricing/` (ADR-0005).
6. **El menú es de la empresa; la sucursal solo lo ajusta.** Productos, variantes, grupos y reglas son `[E]`. Cada
   sucursal guarda `branch_products` (qué productos vende y en qué estación) y `branch_price_overrides` (otro importe
   para una regla, con las mismas condiciones). Una cadena edita el menú una vez; un restaurante de una sola sucursal
   no crea ningún ajuste.
7. **Grupos con repeticiones** (`allow_repeats`): la misma opción se puede elegir varias veces en un grupo («3 tacos de
   pastor» en un combo). Por omisión no.
8. **Dos catálogos de prueba, no uno.** `contracts/examples/pricing/` tiene el de El Machín (real) y el de una taquería
   ficticia de dos sucursales; el verificador exige al menos dos. Un modelo que solo se prueba con un menú termina
   siendo ese menú.
9. **Impuestos:** cada producto tiene un perfil de impuesto; los precios llevan IVA incluido (ADR-0012). **Regla
   propuesta de desglose:** `base = round_half_up(total × 10 000 ÷ (10 000 + tasa en puntos base))` e `impuesto = total −
   base`, aplicada al **total de cada grupo de impuesto de la cuenta** (no por unidad), con aritmética entera. Así
   `base + impuesto = total` siempre. **Se confirma contra la validación del PAC en la sesión 3.1** (P-041): si el SAT
   exige otra cosa, cambia esta regla y sus casos, no el modelo.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Reglas con condiciones, grupos por producto (elegida)** | Representa todo el menú sin campos propios de mariscos; «no se ofrece» sale solo; una sola fuente del cálculo | Los grupos se repiten entre productos (la lista de picor está en cinco); hay que validar que no se traslapen las reglas |
| Matriz plana como el-machin (una fila por combinación) | Lo más sencillo de leer | 119 filas para un menú chico; explota con más opciones; sin lógica del grupo |
| Recargo por opción (precio base + suma de extras) | Natural en pizzerías y cafeterías | No representa «Mixto» ni los precios por combinación de mariscos sin una regla especial |
| Biblioteca de grupos compartida entre productos | Cambiar «picor» una vez | Más tablas y un editor más complejo; se puede agregar después (copiar un grupo de otro producto) sin cambiar el modelo |
| Menú por sucursal (cada una con su copia) | Más simple para un solo local | Una cadena de diez edita diez menús; los precios se desalinean |
| Reglas con prioridad (gana la más específica) | Menos reglas | El precio depende de un orden o de una puntuación difícil de explicar a quien edita el menú |

## Consecuencias

- **Positivas:** el menú de El Machín cabe entero (45 filas y 119 precios → 65 reglas de matriz, más 12 de micheladas y
  extras), comprobado contra 150 combinaciones del menú original; los casos de precio (64 en dos negocios) son el contrato de Go y de TypeScript.
- **Positivas (segunda prueba):** el catálogo ficticio de la taquería (recargos por extras, combo con tacos repetidos y
  precios distintos por sucursal) corre con la misma calculadora; lo que no cabía (`allow_repeats`, menú por empresa) se
  arregló en el modelo antes de escribir la primera migración.
- **Negativas / costos:** el administrador edita reglas, no una tabla; el editor de la 1.3 tiene que mostrar «qué
  combinaciones no tienen precio» y avisar de reglas que se traslapan. Más condiciones en una regla cuestan más de
  calcular (irrelevante a este tamaño).
- **Lo que no cubre todavía:** precios por horario y combos que escogen productos reales. *Decidido en la sesión
  1.1.1 (P-044): quedan para la fase 4.* Ninguno de los dos lo necesita el piloto. Los precios por horario se pueden
  agregar después como un tipo nuevo de condición en `price_rule_conditions` (con su ADR), sin rehacer las tablas.
  Los combos con productos reales dependen del inventario (sprint 2.6), que es el que descuenta cada producto elegido.
- **Implementación (sesión 1.1.3):** `backend/internal/catalog` (`Quote`, `OfferedOptions`, `Validate`) pasa todos los
  casos de los dos negocios. Se agregó a la calculadora de referencia `offeredOptions` («solo se ofrece lo que tiene
  precio» con una selección a medias) y sus casos (`"kind": "offered_options"`), para que la vista previa de las apps dé
  lo mismo. Las condiciones de una regla no se editan: para cambiarla se desactiva y se crea otra. `availability_blocks`
  usa `product_id` y `option_id` con llave, en lugar de `target_type` y `target_id`.
- **Impuestos del producto (sesión 1.1.3, a pedido de Benjamín):** el perfil de impuesto usa los catálogos del SAT
  (`c_Impuesto`, `c_TipoFactor`, `c_TasaOCuota`, `c_ObjetoImp`) y tiene un renglón por impuesto que traslada, con la tasa
  o cuota en millonésimas. Las retenciones se resuelven al facturar, según el receptor (P-057). El cálculo de precio no
  cambia: los precios del menú incluyen los impuestos.
- **Qué tendríamos que hacer para revertirla:** cambiar `price_rules` y `price_rule_conditions` por otra forma de
  precio; los artículos ya pedidos no se afectan porque guardan su precio y la regla con la que se calcularon.
