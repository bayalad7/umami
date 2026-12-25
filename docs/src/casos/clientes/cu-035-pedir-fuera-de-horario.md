# CU-035 · Pedir fuera de horario

- **Rol:** Cliente · **Canal / modalidad:** web / recoger y domicilio · **Sprint:** 1.4 · **Estado:** Validado con El Machín

## Situación

Un cliente abre el menú un día sin entregas o después de la hora de corte (en el piloto, las 21 h).

## Pasos

1. El menú se ve completo, con el aviso: «Hoy ya no recibimos pedidos. Puedes programar para el viernes 28 de
   noviembre.»
2. Si arma su pedido, en el horario solo aparecen los días y horas disponibles.
3. Si no hay ningún horario disponible en los próximos días, el botón queda deshabilitado con la línea «Por ahora no
   hay horarios disponibles».

## Reglas

- **La hora de corte es para el día siguiente:** el miércoles después de las 21 h ya no se puede pedir para el jueves;
  desde que empieza el jueves (05:00) se puede otra vez, para ese mismo día (ADR-0030).
- «Lo antes posible» solo se ofrece mientras corre un horario de hoy.
- **Se explica por qué falta un día** (1.4.4): «Para mañana jueves recibimos pedidos hasta las 21:00 del día anterior.
  Desde las 05:00 de ese día puedes pedir para ese mismo día».
- Los días, horas, hora de corte y días cerrados (festivos o cierre manual) son configuración de la sucursal.
- El administrador puede cerrar los pedidos en línea en el momento («Pausar pedidos en línea»), por ejemplo cuando hay
  demasiados.
- El servidor rechaza una orden con una hora no disponible aunque la app lo permita.

## Qué puede salir mal

- La hora del celular del cliente está mal: manda la hora del servidor, en la zona horaria de la sucursal.

## Resultado esperado (lo que la prueba comprueba)

- Una orden con hora fuera de los horarios configurados se rechaza con un error que explica qué horarios hay.
- Pausar los pedidos en línea impide crear órdenes por la web sin afectar a sala ni mostrador.
