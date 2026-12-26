# ADR-0035: Estados del pedido en línea, sus pagos y la bitácora

- **Estado:** Aceptado
- **Fecha:** 2026-12-25 (sesión 1.5.2)
- **Completa a:** [ADR-0013](0013-identificadores-e-idempotencia.md) (qué respuestas gastan la llave),
  [ADR-0026 §11](0026-autenticacion-sesiones-y-autorizaciones.md) (cuándo se gasta una autorización) y
  [ADR-0033](0033-confirmacion-y-seguimiento-del-pedido.md) (qué ve el cliente)

## Contexto

Un pedido de la web llegaba y ahí se quedaba: nadie podía confirmarlo, prepararlo, entregarlo ni cobrarlo. Las reglas ya estaban en
[Estados y transiciones](../conceptos/estados.md); faltaba decidir cómo se escriben para que:

- la regla, el botón que ve cada persona y la prueba digan siempre lo mismo;
- dos personas que tocan el mismo botón no confirmen ni cobren dos veces;
- se sepa después quién hizo qué y quién lo autorizó;
- sirva **hoy**, cuando todavía no hay pantalla de cocina (2.3), turnos de caja (2.1) ni cuentas (2.4).

## Decisión

### Cómo está hecho

1. **La máquina de estados es una tabla de datos** (`transitions`, en `internal/ordering`). Cada renglón dice qué acción se permite desde
   qué estados, qué autorización pide y qué cambia. La misma tabla decide si una acción se hace y arma la lista `available_actions` con la
   que el panel pinta sus botones: la pantalla no repite reglas.
2. **Una acción se calcula sin tocar la base.** `Progress.Apply` recibe cómo está el pedido y devuelve cómo queda, con sus pagos y eventos.
   `store.ApplyToOrder` lee el pedido con candado (`FOR UPDATE`), la llama y guarda todo en una transacción: pedido, artículos, entrega,
   pagos, autorización, bitácora y eventos. Queda todo o no queda nada. Quien llega segundo recibe `409 INVALID_STATE_TRANSITION`.
3. **Cada botón es una ruta** (`POST …/orders/{order_id}/confirm`, `…/ready`…), con su permiso. La respuesta es cómo quedó el pedido y qué
   puede hacer con él esa persona. **No trae datos del cliente**, porque se guarda para poder repetirla con la misma llave.
4. **La autorización se gasta en la transacción de la acción** (cierra P-074). Si la acción falla, el token sigue sirviendo.
5. **Un `403` no gasta la `Idempotency-Key`.** La acción respondió «hace falta autorización» y no hizo nada: la misma petición, con la misma
   llave y ahora con el token, sí se hace. Si gastara la llave, repetirla devolvería el `403` guardado.
6. **La bitácora (`audit_log`) solo se agrega.** Guarda el antes y el después de lo que cambió, quién, desde qué dispositivo, el motivo y
   quién autorizó. El antes y el después no llevan datos del cliente, porque no se pueden corregir ni borrar. El motivo es texto libre y sí
   puede traerlos: el panel pide no escribirlos (P-007). Los eventos son otra cosa: avisan a las pantallas y
   algún día se limpian.

### Cómo se opera (decisiones de Benjamín, 2026-12-25)

7. **El pedido avanza completo** hasta que haya pantalla de cocina: quien atiende lo marca «en preparación» y «listo», con un evento de la
   orden por paso.
8. **Una transferencia se confirma sin turno abierto** hasta que existan los turnos (2.1). Se guarda quién la vio y cuándo.
9. **Al entregar se pregunta si se recibió el dinero** y se guarda como pago. A domicilio en efectivo es lo que paga el repartidor al recoger
   el pedido, sin el envío. Que salga sin pagar pide autorización.
10. **Sin costo de envío no se confirma** (`DELIVERY_FEE_PENDING`): el cliente aceptaría un total que no conoce. Ponerlo a mano llega en la
    1.5.5; mientras tanto, ese pedido solo se puede rechazar.
11. **Cancelar un pedido pagado deja la devolución pendiente**, y marcarla devuelta pide el PIN del administrador, por ese importe.

### Qué ve el cliente

12. En su enlace ve la hora estimada, la hora de cada paso, lo que le falta pagar y el motivo de un rechazo o una cancelación, **como lo
    escribió el restaurante**. No ve por qué falló una entrega ni quién lo atendió.
13. **Cuando la hora estimada pasa, la página deja de prometerla** («La hora estimada era entre 14:00 y 14:10»), sin inventar por qué.
14. **La cuenta para transferir se ve mientras falte pagar**, también con el pedido entregado si paga al recibirlo.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Tabla de datos (elegida)** | Se recorre: la usan la regla, los botones y la prueba de todos los estados | Hay que aprender a leerla |
| Un `if` en cada acción | Nada nuevo que aprender | El botón y la regla se escriben dos veces y acaban distintos; no se pueden revisar todas las combinaciones |
| Reglas en la base (`trigger`) | Nadie se las salta | Contra el ADR-0004: difícil de probar y de leer |
| `UPDATE … WHERE status = 'received'` sin candado | Una sola instrucción | Una acción toca seis tablas y decide con lo que leyó: entre leer y escribir, otra persona pudo cambiarlo |
| Una sola ruta `PATCH` con el estado nuevo | Menos rutas | Cada paso pide datos, permiso y autorización distintos |
| Guardar «retenido» como estado | Se ve en la tabla | Puede contradecir al pago; se calcula |
| Que el `403` gaste la llave | Regla más simple | Autorizar obligaría a la app a usar otra llave, y con dos llaves una acción se puede hacer dos veces |

## Consecuencias

- **Positivas:** la prueba recorre todos los estados a los que se puede llegar y los compara con una lista escrita aparte; 17 acciones y 23
  tipos de evento pasan por HTTP contra PostgreSQL. Con 12 personas a la vez, una lo logra.
- **Negativas:**
  - Un renglón mal ordenado cambia una regla, porque vale el primero que coincide. La prueba lo detecta.
  - Un pedido con el envío por confirmar no puede avanzar hasta la 1.5.5.
  - Los pagos no tienen turno ni cuenta: se agregan en la 2.1 y la 2.4. Pagarle el envío al repartidor (CU-018) también llega con la caja.
  - No se puede registrar que alguien pague de otra forma en dos casos: eligió efectivo y transfiere, o ya se le entregó en su casa y quiere
    dar en efectivo lo que no transfirió. El pedido sigue por cobrar hasta la caja (P-122).
  - Una transferencia que llega a un pedido ya rechazado o cancelado no tiene dónde anotarse (P-121).
- **Lo que falta y dónde llega:** el panel, los avisos «sin atender» y «retrasado» y los mensajes de WhatsApp, en la 1.5.3; cancelar o cambiar
  un solo platillo, en la fase 2; reabrir una orden, en la 2.4.
- **Para revertirla:** las reglas viven en `internal/ordering` sin saber de HTTP ni de SQL. Cambiar una es cambiar un renglón y su prueba.
