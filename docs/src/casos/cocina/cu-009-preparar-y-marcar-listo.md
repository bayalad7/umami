# CU-009 · Preparar y marcar listo en su estación

- **Rol:** Cocinero o bartender · **Canal / modalidad:** todos · **Sprint:** 2.3 (en la fase 1 la cocina recibe la comanda impresa desde el navegador, sesión 1.5.3) · **Estado:** Validado con El Machín

## Situación

Hoy la cocina se entera por el grupo de WhatsApp, por comandas de papel o de palabra. Lo frío y la barra están juntos
y la cocina caliente aparte; Benjamín quiere **tres estaciones separadas**:

| Estación | Qué prepara (menú actual) |
|---|---|
| Frío | Ceviches, aguachiles (mariposa y en botana), tahitianas, tostiaguachiles |
| Caliente | Tacos empanizados |
| Barra | Micheladas y refrescos |

## Pasos

1. En el tablero de su estación (`ux/bocetos/cocina-comandas.png`) ve las comandas nuevas en orden de llegada, con
   los minutos transcurridos.
2. Toca «Empezar» en una comanda o en un artículo: pasa a «En preparación».
3. Al terminar toca «Marcar listo»: el mesero, la caja o quien atiende el pedido recibe el aviso.

## Reglas

- Cada producto tiene su estación; una orden con ceviche y micheladas genera dos comandas.
- Mientras no haya tablets, cada estación usa el celular de quien prepara con la misma pantalla.
- Hoy El Machín puede trabajar con frío y barra en la misma pantalla: una estación puede mostrar varias.
- El tablero se queda como en el boceto (validado por Benjamín).

## Qué existe hoy

Quien atiende marca el pedido **completo** «en preparación» y «listo», y lo puede regresar mientras no salga ni se entregue, sin límite de minutos
(1.5.2, [ADR-0035](../../adr/0035-estados-del-pedido-pagos-y-bitacora.md)). Las comandas por estación y las pantallas llegan en la 2.3.

## Qué puede salir mal

- Se marcó listo por error: «Regresar a preparación» durante unos minutos, sin autorización.

## Resultado esperado (lo que la prueba comprueba)

- Los artículos de una orden se reparten en comandas según la estación de cada producto.
- Una pantalla configurada con dos estaciones muestra las comandas de las dos.
