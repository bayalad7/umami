# CU-010 · Preparar pedidos programados con anticipación

- **Rol:** Cocinero · **Canal / modalidad:** todos / recoger y domicilio · **Sprint:** 2.3; en la fase 1, desde el panel de pedidos (1.5.3) · **Estado:** Validado con El Machín

## Situación

Los pedidos programados se dejan listos antes de la hora; lo que se pide al momento se prepara al momento.

## Pasos

1. La cocina ve una sección «Programados de hoy» con cada orden, su hora de entrega y lo que lleva, para planear.
2. A la hora de preparar (hora de entrega menos el tiempo de preparación de la sucursal) la comanda pasa a «Nuevas».
3. Se prepara y se marca listo como en CU-009.

## Reglas

- **En la fase 1 no hay pantalla de cocina.** Quien atiende ve «Programados de hoy» en el panel de pedidos de `apps/web`. A la hora
  de preparar, el panel avisa y esa persona imprime la comanda desde el navegador (decisión de Benjamín, 2026-12-25).
- El tiempo de preparación es configuración de la sucursal (de fábrica: 30 minutos antes de la hora de entrega; a
  domicilio se suma lo que tarde el repartidor en llegar).
- En los programados importa más la **hora de entrega** que los minutos transcurridos: la comanda muestra las dos.

## Qué puede salir mal

- La comanda programada no se preparó a tiempo: se marca retrasada (regla de la 0.3.2) y el panel avisa (CU-030).

## Resultado esperado (lo que la prueba comprueba)

- Una orden programada no aparece en «Nuevas» antes de su momento de preparación y sí en «Programados de hoy».
