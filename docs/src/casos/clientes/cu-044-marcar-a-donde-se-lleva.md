# CU-044 · Marcar a dónde se lleva y ver el envío

- **Rol:** Cliente · **Canal / modalidad:** web / a domicilio · **Sprint:** 1.4 · **Estado:** Implementado en la 1.4.5

## Situación

El cliente pide a domicilio y quiere saber cuánto cuesta el envío **antes** de mandar su pedido. Puede estar en su casa, en
el trabajo o pidiendo para alguien más, y no siempre deja que el navegador vea su ubicación. Es el detalle de los pasos 4 y 5
de CU-001.

## Pasos

1. En «Confirmar pedido» elige «A domicilio» y escribe su dirección y, si quiere, señas para encontrarla.
2. En «Tu domicilio en el mapa (opcional)» toca «Usar mi ubicación actual» o «Marcar en el mapa».
3. En el mapa, el marcador está quieto al centro: mueve el mapa hasta que quede en su domicilio y toca «Usar este punto».
4. Ve el envío y el total: «Envío (6 km) $50.00».
5. Si quiere, activa «Recordar este domicilio en este dispositivo» y envía su pedido (CU-043). La próxima vez lo elige en
   «¿A dónde lo llevamos?».

## Reglas

- **El envío lo calcula el servidor** con el tarifario de la sucursal (CU-017), para el día de entrega. La pantalla solo lo
  enseña.
- **Marcar el punto es opcional.** Sin él, el pedido se manda con el envío «Por confirmar» y el restaurante dice cuánto es.
- **La dirección escrita y el punto son dos datos:** el punto calcula el envío; la dirección y las señas sirven para llegar. No
  hay buscador de direcciones (ADR-0032).
- **La ubicación del celular** se pide solo al tocar el botón. Si puede fallar por más de 100 m, no se cobra con ella: se abre
  el mapa ahí para que el cliente la revise. Si llega cuando el cliente ya eligió otro domicilio, abrió el mapa o envió, se
  ignora.
- **El marcador sin mover no cuenta:** a menos de 25 m del restaurante se pide moverlo.
- **La tarifa de lluvia** solo aplica a entregas del día de operación en curso, y se dice junto al costo.
- **Recordar domicilios** está apagado de fábrica. Se guardan hasta 3, solo en el dispositivo y sin nombre ni teléfono, cuando
  la orden ya existe. Al guardar un cuarto se olvida el que hace
  más que no se usa. «Borrar domicilios guardados» los quita todos (ADR-0031 §7).
- **El mapa se descarga al abrirlo.** Quien pasa a recoger nunca lo pide.

## Qué puede salir mal

- **No da permiso o el celular no encuentra su ubicación:** se le dice y puede marcarla en el mapa.
- **El mapa no se ve** (sin señal, un navegador viejo, el proveedor caído o que no manda las calles): «No pudimos mostrar el mapa», con «Reintentar» y
  «Seguir sin el mapa».
- **Está más lejos de lo que la sucursal lleva:** se le explica y puede mandar el pedido con el envío por confirmar.
- **La sucursal no tiene tarifario:** el envío queda por confirmar. Si no tiene ubicación, tampoco se ofrece el mapa.
- **No se pudo calcular el envío:** puede reintentar o pedir así. Al enviar, el servidor contesta con el costo de verdad y el
  cliente lo acepta.
- **El envío cambió antes de enviar** (empezó a llover, cambió el tarifario): la orden no se crea. Ve «El envío cambió: era de
  $50.00 y ahora es de $65.00» y solo se manda si lo acepta.
- **Marca mal el punto:** lo corrige quien atiende (CU-033, sesión 1.5.3).

## Resultado esperado (lo que la prueba comprueba)

- `delivery.test.tsx`: el mapa, el GPS preciso y el que no lo es, demasiado lejos, la lluvia, el envío que cambia y los
  domicilios recordados. Usa un mapa simulado.
- `map-engine.test.ts`: cuándo el mapa está listo y cuándo no se puede ver.
- `location.test.ts`: redondeo de los puntos, cercanía en metros y qué se guarda y se borra en el dispositivo.
- Los casos de `contracts/examples/delivery/`: distancia, kilómetros cobrados, precio y tarifa, en dos negocios.
- `online_orders_test.go` y `delivery_test.go` (API): la orden guarda el punto, la distancia, los kilómetros y la tarifa; con un
  envío distinto al que vio el cliente no se crea.
