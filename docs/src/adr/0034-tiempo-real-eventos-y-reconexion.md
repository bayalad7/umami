# ADR-0034: Tiempo real: eventos numerados, canales y reconexión

- **Estado:** Aceptado
- **Fecha:** 2026-12-25 (sesión 1.5.1)
- **Completa a:** [ADR-0006](0006-tiempo-real-y-colas.md) (WebSocket y `LISTEN/NOTIFY`),
  [ADR-0024](0024-herramientas-y-convenciones-de-contratos.md) (el `seq` y cómo se reanuda) y
  [ADR-0026 §12](0026-autenticacion-sesiones-y-autorizaciones.md) (el boleto)

## Contexto

El ADR-0006 eligió WebSocket con `LISTEN/NOTIFY`. Faltaba decidir lo que hace confiable al tiempo real en un restaurante,
donde el WiFi se corta y una tablet se duerme:

- **Qué número lleva cada evento** (P-048). Una pantalla que vuelve pide «lo que siguió al 41». Si el 41 se confirmó antes que
  el 40, el 40 se pierde, y puede ser un pedido.
- **Qué pasa con una conexión abierta** cuando se cierra la sesión, cambian los permisos o se apaga el servidor.
- **Qué se le dice al cliente** que sigue su pedido (P-115) sin contarle cómo va el restaurante.

## Decisión

1. **Cada empresa tiene su contador de eventos** (`event_counters`), y el número se toma en el **último paso** de la
   transacción que hace el cambio. La fila del contador queda con candado hasta confirmar, así que el orden de los números es el
   orden en que se confirmaron los cambios, sin huecos. Los eventos se guardan en `domain_events`; la API puede agregarlos y
   leerlos, no cambiarlos ni borrarlos.
   - `store.InCompanyEmitting` es la única forma de escribirlos: quien hace el cambio **devuelve** sus eventos y ella los numera
     al final. Así el candado dura un instante y dos transacciones no se pueden trabar entre sí.
2. **El aviso de PostgreSQL solo despierta.** `NOTIFY` lleva la empresa y el último número; cada servidor lee los eventos de la
   base, con RLS y desde el último que repartió. Un aviso perdido o repetido no cambia nada, y además se revisa en cada latido.
3. **Una conexión se suscribe una vez, con un solo mensaje.** `subscribe` lleva los canales y, si ya había recibido eventos,
   `since_seq`. El servidor confirma los canales y reenvía lo que faltó antes de mandar lo nuevo. El borrador del contrato tenía
   un `resume` aparte: entre los dos mensajes podía llegar un evento nuevo antes que los viejos, y la app los daría por recibidos.
   - Se reenvían hasta **1 000** eventos. Con más, `resync_required`: la pantalla pide el estado completo por la API.
   - La primera vez no se manda `since_seq`: la pantalla pide el estado cuando le confirman los canales.
4. **Un canal se da según el rol de la persona en esa sucursal**, y la sesión de PIN solo ve la sucursal de su dispositivo. La
   tabla de quién entra a cada canal está en `asyncapi.yaml` y en Go; una prueba las compara.
5. **La conexión sigue a la sesión:**
   - cerrar la sesión, cambiar la contraseña o el PIN, dar de baja el dispositivo o volver a emparejarlo corta la conexión en ese
     momento, con `session_ended`;
   - en cada latido (**25 s**) se revisa que no haya vencido y qué permisos quedan: un canal que ya no toca se quita, y a
     quien ya no trabaja ahí se le cierra;
   - **una conexión abierta no cuenta como uso.** Una tablet olvidada en el mostrador se cierra a la misma hora que sin ella.
6. **El cliente recibe solo el estado de su pedido y su `revision`**, nunca el número de la empresa: con dos números y dos horas se
   sabría cuánto vende el restaurante. La página vuelve a pedir `GET /v1/tracking` cuando la revisión es nueva. Sin conexión,
   sigue preguntando cada 15 segundos, como antes (ADR-0033 §3).
7. **Quien no alcanza a leer se desconecta** (64 grupos de mensajes en fila) y al volver pide lo que le falta. Esperarlo
   detendría los avisos de todos los demás.
   - **Hasta 10 conexiones por sesión y 10 por pedido.** Al abrir otra se cierra la más antigua, y no se rechaza la nueva: tras un
     corte de WiFi, el servidor sigue contando por un rato conexiones que ya no existen.
8. **La app se reconecta sola** (`openRealtime`, en `packages/api-client`): pide un boleto nuevo, espera 1, 2, 5, 10 y 30 segundos con
   una parte al azar, para que no vuelvan todas a la vez, y da la conexión por muerta si pasan dos latidos en silencio.

Los códigos de cierre le dicen a la app qué hacer:

| Código | Qué pasó | ¿Vuelve sola? |
|---|---|---|
| 1000 | La sesión terminó | No: va a la entrada |
| 1001 | El servidor se apaga | Sí |
| 1008 | La app mandó algo que no es del contrato, o era la más antigua de más de 10 | No |
| 1011 | Algo falló en el servidor | Sí |
| 1013 | La app no alcanza a leer | Sí, y pide lo que le falta |

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Contador por empresa al final de la transacción (elegida)** | Orden garantizado, sin huecos y sin otro proceso | Los cambios de una misma empresa esperan turno un instante al confirmar |
| `identity` de PostgreSQL | Nada que esperar | El orden no es el de confirmación: se pierden eventos al reanudar |
| Un publicador que numera después de confirmar | Los cambios no se esperan | Un proceso único por empresa que elegir, vigilar y recuperar si se cae; el evento sale más tarde |
| Mandar el evento completo en `NOTIFY` | Una lectura menos | Límite de 8 000 bytes, no pasa por RLS y uno perdido no se recupera |
| `subscribe` y luego `resume` | Dos mensajes más simples | Un evento nuevo se puede colar en medio |
| Que la conexión abierta cuente como uso | El panel de pedidos no se cierra solo | Una pantalla olvidada nunca pediría el PIN |
| *Server-Sent Events* | Más simple que WebSocket | Los canales irían en la dirección y habría que volver a abrir para cambiarlos; el ADR-0006 ya decidió |

## Consecuencias

- **Positivas:** en Chrome, con el servidor real, un cambio de estado se vio en el seguimiento en 113 a 144 ms, sin una sola consulta
  de más mientras hubo conexión. Un cliente desconectado recibe lo que se perdió, en orden y sin repetir.
- **Negativas:**
  - El orden depende de que **todo** cambio que emite eventos use `InCompanyEmitting`.
  - Cada servidor ocupa una conexión de PostgreSQL para escuchar.
  - Los eventos se guardan todos hasta que exista su limpieza (River, 2.6.2).
  - En caja, la sesión de PIN se cierra a los 15 minutos sin uso y el panel deja de avisar. Los valores se confirman en la 1.5.2
    (P-035) y el panel se diseña con eso en la 1.5.3.
- **Lo que falta y dónde llega:** hoy solo existe `order.received`; los demás estados llegan en la 1.5.2, y los avisos del menú y lo
  agotado, en la 1.5.3 (P-077).
- **Para revertirla:** la difusión vive en `internal/realtime` y habla con lo demás por interfaces. Las apps siguen funcionando sin
  conexión en vivo si preguntan por la API, como ya hace el seguimiento.
