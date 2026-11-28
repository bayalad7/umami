# CU-025 · Configurar horarios y pausar los pedidos en línea

- **Rol:** Administrador · **Canal / modalidad:** web · **Sprint:** 1.4 · **Estado:** Validado con El Machín

## Situación

Hoy los días y horas de entrega están fijos en la configuración (jueves a sábado, 13:00 a 17:00). Umami necesita
horarios por sucursal, festivos y cierre manual.

## Pasos

1. Abre «Horarios» y define, por día, si hay pedidos en línea, las horas disponibles y la hora de corte.
2. Agrega días cerrados («24 dic · Cerrado»).
3. Cuando hace falta, toca «Pausar pedidos en línea»; la web dice «Por ahora no recibimos pedidos» hasta que toca
   «Reanudar pedidos».

## Reglas

- La configuración es por sucursal y se aplica en el servidor (CU-035).
- Pausar no cancela los pedidos ya recibidos.

## Resultado esperado (lo que la prueba comprueba)

- Con los pedidos pausados, la web no crea órdenes; al reanudar, sí.
