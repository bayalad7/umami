# CU-022 · Cambiar el precio de un platillo

- **Rol:** Administrador · **Canal / modalidad:** — · **Sprint:** 1.3 · **Estado:** Validado con El Machín · implementado en la API (1.3.2) y en `apps/web` (1.3.5)

## Situación

Benjamín cambia el menú y los precios rara vez. Los precios dependen de la combinación: producto × marisco × sabor ×
tamaño, con una fila «Mixto» cuando se eligen 2 mariscos.

## Pasos

1. Abre el producto en el editor (`/s/<id>/admin/menu/<producto>`; boceto en `ux/bocetos/admin-producto.png`), por
   ejemplo Ceviche.
2. Ve la tabla de precios por marisco y tamaño: Pescado ½ litro $150.00, litro $230.00, kilo $690.00… Mixto ½ litro
   $200.00, litro $320.00, kilo $960.00.
3. Cambia los precios. «Así lo ve el cliente» muestra el precio nuevo al elegir como el cliente. Toca «Guardar
   cambios».
4. Umami muestra qué cambia («3 precios cambian») y que aplica en cuanto guarde; confirma con «Guardar y publicar».
5. Si hace falta volver atrás, el historial del menú (`…/menu/historial`) restaura una versión anterior.

## Reglas

- El cambio aplica a los artículos nuevos; los ya pedidos conservan su precio congelado.
- **Guardar es publicar** (contrato 1.3.1): «Guardar cambios» guarda el producto completo y aplica de inmediato; no hay
  borrador ni un botón «Publicar» aparte. Si el producto quedaría con dos precios para la misma combinación o sin
  ninguna combinación con precio, no se guarda y Umami dice qué corregir (`MENU_INVALID`); las combinaciones sin precio
  son un aviso, no impiden guardar (P-042).
- Cada guardado deja una versión del menú que se puede consultar y restaurar. Restaurar crea una versión nueva; no borra
  las intermedias.
- Si otra persona guardó el mismo producto mientras se editaba, no se pisa su cambio: Umami pide volver a abrirlo
  (`EDIT_CONFLICT`).
- Solo el administrador cambia precios, y el menú de la empresa solo quien es administrador en **todas** sus sucursales
  (`ManageMenu`). El precio propio de una sucursal lo cambia el administrador de esa sucursal (la API ya lo permite;
  en `apps/web` hoy está dentro del editor, que pide `ADM` en todas: P-087).

## Resultado esperado (lo que la prueba comprueba)

- Un artículo pedido antes del cambio conserva su precio; uno nuevo usa el nuevo.
