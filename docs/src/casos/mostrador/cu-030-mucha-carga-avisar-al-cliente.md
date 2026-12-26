# CU-030 · Mucha carga: avisar al cliente que se tarda

- **Rol:** Cajero (quien atiende los pedidos) · **Canal / modalidad:** todos / recoger y domicilio · **Sprint:** 1.5 · **Estado:** Validado con El Machín

## Situación

Cuando hay muchos pedidos, hoy se le comenta al cliente que puede tardar y él decide si espera. Los **retrasos sin
aviso** son uno de los problemas que se repiten.

## Pasos

1. Al confirmar (CU-004) o con la orden ya confirmada, quien atiende toca «Cambiar hora estimada» y elige la nueva
   («entre 14:30 y 14:40»).
2. Umami prepara el mensaje: «Tu pedido #132 va a tardar un poco más. Llega entre 14:30 y 14:40. ¿Lo esperas?»
3. Si el cliente acepta, la orden sigue con la nueva hora; si no, se cancela con motivo «El cliente no esperó».
4. Si una orden pasa su hora estimada sin estar lista o en camino, se marca «Retrasado» en el panel para que alguien
   avise.

## Reglas

- No hay tope de pedidos por horario por ahora; el personal decide cuándo avisar o pausar los pedidos en línea
  (CU-035).
- Cancelar porque el cliente no esperó no pide autorización si aún no se preparó; si ya se preparó, sí (CU-024).
- Si el cliente ya transfirió, la cancelación deja pendiente la devolución y aparece en el corte.

## Qué existe hoy

La API cambia la hora estimada (un rango de hasta 3 horas), guarda la anterior y la nueva en la bitácora, y cancela con motivo: con autorización si ya se preparó, y con la
devolución pendiente si ya se había pagado (1.5.2, [ADR-0035](../../adr/0035-estados-del-pedido-pagos-y-bitacora.md)). El cliente ve la hora nueva en su
seguimiento. Faltan el mensaje, la marca «Avisar al cliente» y «Retrasado» (1.5.3).

## Qué puede salir mal

- La hora estimada se cambió pero no se avisó: el panel marca la orden «Avisar al cliente» hasta que se mande el
  mensaje.

## Resultado esperado (lo que la prueba comprueba)

- Cambiar la hora estimada guarda la anterior y la nueva, y genera el aviso al cliente.
- Una orden que pasa su hora estimada sin estar lista se marca como retrasada (condición «Retrasada», `conceptos/estados.md` y CU-036).
