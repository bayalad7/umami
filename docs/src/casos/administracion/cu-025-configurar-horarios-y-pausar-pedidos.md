# CU-025 · Configurar horarios y pausar los pedidos en línea

- **Rol:** Administrador · **Canal / modalidad:** web · **Sprint:** 1.4 · **Estado:** Validado con El Machín

## Situación

Hoy los días y horas de entrega están fijos en la configuración (jueves a sábado, 13:00 a 17:00). Umami necesita
horarios por sucursal, festivos y cierre manual.

## Pasos

1. Abre «Horarios» y define, por día y modalidad, uno o varios rangos («de 13:00 a 17:00, cada 30 minutos»). Un día sin
   rangos no recibe pedidos en línea.
2. Pone lo que vale para toda la sucursal: la hora de corte, los minutos de preparación, con cuántos días de anticipación
   se puede programar y las formas de pago de cada modalidad.
   También la **cuenta para transferir** (banco, titular y CLABE) y el **WhatsApp** de la sucursal, si los tiene (1.4.6).
3. Agrega días cerrados («24 dic · Cerrado»).
4. Cuando hace falta, toca «Pausar pedidos en línea»; la web dice «Por ahora no recibimos pedidos» hasta que toca
   «Reanudar pedidos».

## Reglas

- La configuración es por sucursal y se aplica en el servidor (CU-035).
- Pausar o cerrar un día no cancela los pedidos ya recibidos.
- Un rango puede cruzar la medianoche (de 19:00 a 02:00): cuenta para el día en que empieza. Dos rangos del mismo día y
  modalidad no se pueden encimar.
- Si dos personas editan los horarios a la vez, la segunda recibe un aviso y no borra lo que guardó la primera.
- Cada modalidad con horarios necesita al menos una forma de pago: sin ella, el cliente podría elegir la hora pero no
  enviar su pedido.
- Una CLABE con un dígito mal se rechaza: su último dígito comprueba los demás.
- Cambiar la cuenta no borra la anterior: queda archivada, con quién la cambió y cuándo. Los pedidos por pagar enseñan la nueva.
- Sin cuenta, quien paga por transferencia lee que el restaurante le manda los datos. Sin WhatsApp, no hay botón para escribirle.
- Queda registrado quién cerró un día y quién lo volvió a abrir.
- Una sucursal nueva no tiene horarios: no recibe pedidos en línea hasta que alguien los pone.

## Resultado esperado (lo que la prueba comprueba)

- Con los pedidos pausados, la web no crea órdenes; al reanudar, sí.
