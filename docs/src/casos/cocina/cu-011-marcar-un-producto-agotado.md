# CU-011 · Marcar un producto o una opción agotada

- **Rol:** Cocinero · **Canal / modalidad:** todos · **Sprint:** 2.3; en la fase 1, desde el panel de pedidos (1.5.3) · **Estado:** Validado con El Machín

## Situación

Hoy, cuando se acaba algo (por ejemplo el pulpo), la cocina avisa a los cuatro y cada uno deja de ofrecerlo. Aun así
**se vende algo agotado**, uno de los problemas que se repiten.

## Pasos

1. Desde su pantalla, la cocina toca «Marcar agotado» y elige qué: un producto completo (Tacos empanizados) o una
   opción (Pulpo, en todos los productos que la usan).
2. Umami confirma: «El pulpo queda agotado por hoy en la web, en sala y en mostrador.»
3. En el menú se ve «Agotado por hoy» y no se puede pedir.
4. Cuando vuelve a haber, toca «Volver a ofrecer».

## Reglas

- Pueden marcarlo la cocina, la barra, la caja y el administrador de la sucursal (permiso `MarkUnavailable`, contrato
  1.3.1). En la fase 1 lo marca quien atiende los pedidos desde `apps/web`, aunque su rol no lo permita: desde la 1.5.3 lo da
  también «Atender pedidos» (decisión de Benjamín, 2026-12-25).

- Agotar algo aplica a la sucursal al mismo tiempo en todos los canales (fase 3: también plataformas).
- Lo agotado se reactiva solo al día siguiente, salvo que se marque «Agotado hasta que lo reactive».
- Una opción agotada que deja un producto sin combinaciones con precio deja agotado el producto.

## Qué puede salir mal

- Ya hay pedidos confirmados con eso: CU-028.

## Resultado esperado (lo que la prueba comprueba)

- Con «Pulpo» agotado, ningún canal puede crear un artículo con pulpo; el precio Mixto con pulpo tampoco se ofrece.
