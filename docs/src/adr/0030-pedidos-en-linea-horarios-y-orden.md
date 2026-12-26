# ADR-0030: Pedidos en línea: horarios, hora de corte y creación de la orden

- **Estado:** Aceptado — sesión 1.4.3 (Benjamín aprobó el plan y el contrato 0.8.0)
- **Fecha:** 2026-12-25

## Contexto

La web de pedidos ya enseña el menú y arma platillos (ADR-0029), pero no puede enviar nada: la base no tenía horarios,
configuración de la sucursal ni órdenes (P-090). Había que decidir:

- **Cómo se guardan los horarios.** El modelo de la 0.3.3 tenía una fila por cada hora (13:00, 13:30…), que se edita mal
  y no dice qué pasa con un negocio que cierra a las 02:00.
- **Qué es la hora de corte.** En El Machín son las 21 h. Benjamín explicó que hasta esa hora se aceptan pedidos
  programados para el siguiente día de servicio (P-031). Faltaba qué pasa el mismo día.
- **Cómo no duplicar una orden sin sesión.** La tabla `idempotency_keys` (ADR-0013) guarda la llave por persona, y quien
  pide en la web no tiene cuenta (ADR-0026 §6).
- **Qué hacer si el precio cambió** entre la vista previa y el envío.

## Decisión

1. **Un horario es un rango de un día de operación** en una modalidad: `starts_at`, `ends_at` (incluida) y cada cuántos
   minutos se ofrece una hora. Puede haber varios rangos por día. Uno puede cruzar la medianoche, pero termina antes de
   que empiece el siguiente día de operación.
2. **Qué se ofrece lo decide el servidor**, con una sola función (`ordering.Config.Available`) que usan la consulta de
   horarios y la creación de la orden. Las pantallas no calculan horarios ni usan el reloj del celular.
   - **Otro día:** hasta la hora de corte del día de operación anterior; a esa hora en punto ya no.
   - **El mismo día:** las horas a las que les faltan al menos los minutos de preparación. El corte no aplica.
   - **Lo antes posible:** solo mientras corre un rango de hoy.
   - Un día cerrado o los pedidos en pausa no ofrecen nada.
   - La noche del cambio de horario, una hora que no existe no se ofrece y una que se repite es la primera.
3. **Los casos se comparten:** `contracts/examples/ordering/` tiene casos de dos negocios que pasan Go y una
   implementación de referencia en JavaScript.
4. **La configuración es de la sucursal** (`branch_settings`, `branch_payment_options`, `service_hours`, `closed_days`) y
   la cambia quien tiene el permiso nuevo `ManageOnlineOrdering` ahí. Se guarda completa, con `ETag` e `If-Match`. Pausar
   y cerrar un día son acciones aparte que no cambian ese `ETag`. Una sucursal sin horarios no recibe pedidos en línea.
   Cada modalidad con horarios necesita una forma de pago, y no se pueden ofrecer más de 3000 horas a la vez (la
   respuesta es pública y las trae todas).
5. **La llave de idempotencia de una orden en línea vive en la orden**, única por sucursal. Repetirla con el mismo cuerpo
   devuelve la misma orden; con otro, es un error; un intento rechazado no la gasta. No caduca.
6. **El cliente manda el total que vio.** Si el servidor calcula otro, responde `409 PRICE_CHANGED` con la cotización
   nueva y no crea nada.
7. **El folio lleva el día de operación en que se recibió la orden**, no el de entrega; el día de entrega decide el menú
   y lo agotado.
8. **A domicilio, el envío queda por confirmar** (nulo) hasta que exista el tarifario (1.4.5).
   *Actualización (1.4.5):* el servidor lo calcula con el punto que marca el cliente, y sigue nulo si no hay punto, tarifario o
   está demasiado lejos ([ADR-0032](0032-mapa-y-distancia-del-envio.md)).

**Cómo se evita la orden doble.** Se busca la llave antes de revisar el pedido; si dos envíos llegan a la vez, el índice
único de la base deja pasar a uno y el otro responde la orden del primero. Y antes de rechazar un pedido se vuelve a
buscar la llave: el primer envío pudo terminar mientras tanto, y decirle «ya no hay» a quien ya tiene su orden sería
falso. El folio se toma dentro de la misma transacción, así que un intento que falla no deja huecos.

*Actualización (1.4.6):* el pedido lleva además su enlace de seguimiento, que genera el celular. Como la llave, se repite igual
en cada reintento ([ADR-0033](0033-confirmacion-y-seguimiento-del-pedido.md)).

**Un solo cálculo de precio.** La cotización y la orden usan la misma función (`catalog.Menu.QuoteLine`).

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Rangos con paso (elegida)** | Se edita como se piensa; una fila por turno; cruza la medianoche | Hay que revisar que no se encimen |
| Una fila por hora (modelo de la 0.3.3) | Permite horas sueltas | Nueve filas por día; no resuelve la madrugada |
| El corte también cierra la mañana del mismo día | Regla más simple | Contradice CU-002: muchos piden «en la mañana» |
| Calcular las horas en la pantalla | Una petición menos | Depende del reloj del celular; dos cálculos que se separan |
| Quitar la obligación de `user_id` en `idempotency_keys` | Una sola tabla de llaves | Guardaría 24 horas el nombre y el teléfono del cliente en la respuesta; y la llave de la orden ya la impide repetir |
| Cobrar el precio nuevo sin preguntar | Un paso menos | El cliente paga algo que no vio |

## Consecuencias

- **Positivas:** la misma configuración sirve para una marisquería de comida y una taquería de madrugada; lo que se enseña
  y lo que se acepta no se pueden separar.
- **Negativas:** entre la hora de corte y el inicio del día siguiente (de 21:00 a 05:00 en El Machín) no se puede pedir
  para ese día, y a las 05:00 sí otra vez. Hay que decirlo bien en la pantalla (1.4.4).
- **Para revertirla:** los rangos se pueden expandir a una fila por hora con una migración; el corte es un campo opcional.
