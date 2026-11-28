# CU-022 · Cambiar el precio de un platillo

- **Rol:** Administrador · **Canal / modalidad:** — · **Sprint:** 1.3 · **Estado:** Validado con El Machín

## Situación

Benjamín cambia el menú y los precios rara vez. Los precios dependen de la combinación: producto × marisco × sabor ×
tamaño, con una fila «Mixto» cuando se eligen 2 mariscos.

## Pasos

1. Abre el producto en el editor (`ux/bocetos/admin-producto.png`), por ejemplo Ceviche.
2. Ve la tabla de precios por marisco y tamaño: Pescado ½ litro $150.00, litro $230.00, kilo $690.00… Mixto ½ litro
   $200.00, litro $320.00, kilo $960.00.
3. Cambia los precios y toca «Guardar precios».
4. Umami muestra cuántos platillos cambian y desde cuándo aplica.

## Reglas

- El cambio aplica a los artículos nuevos; los ya pedidos conservan su precio congelado.
- Cada guardado deja una versión del menú que se puede consultar y restaurar.
- Solo el administrador cambia precios.

## Resultado esperado (lo que la prueba comprueba)

- Un artículo pedido antes del cambio conserva su precio; uno nuevo usa el nuevo.
