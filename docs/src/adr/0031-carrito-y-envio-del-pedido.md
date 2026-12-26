# ADR-0031: Carrito en el dispositivo y envío del pedido sin duplicarlo

- **Estado:** Aceptado — sesión 1.4.4 (Benjamín aprobó el plan y el contrato 0.9.0)
- **Fecha:** 2026-12-25

## Contexto

El servidor ya recibe órdenes en línea (ADR-0030). Faltaba la pantalla: el carrito, el checkout y el envío. Lo difícil no
es el formulario, sino lo que pasa en un celular con mala señal: la página se recarga, el pedido se arma hoy y se envía
mañana con otro menú, o el servidor crea la orden y la respuesta se pierde en el camino.

## Decisión

1. **El carrito se guarda en el dispositivo**, uno por sucursal (`localStorage`). Guarda qué se eligió, no el precio: el
   precio se calcula con el menú del momento. Lo guardado se revisa campo por campo al leerlo, y lo que no se entiende se
   descarta. Un platillo que se agotó, cambió o ya no está se dice y no se cuenta.
2. **Cada paso es una hoja en la dirección**, sobre el menú: `?paso=pedido`, `?paso=confirmar` y `?paso=listo`, como la
   hoja del platillo (ADR-0029 §7). «Atrás» las cierra y el servidor no necesita rutas nuevas.
3. **Los extras sugeridos salen del menú:** productos a la venta con un solo precio, sin preguntas y que el pedido no
   lleva, por sección (hasta 3 secciones de 6). El restaurante no configura nada.
4. **El total del checkout es el del servidor**, cotizado para el día de entrega. Si no es el del carrito, o si cambia al
   enviar, se enseñan los dos y el cliente vuelve a confirmar. El total nunca cambia solo mientras lo está viendo.
5. **La pantalla explica por qué falta un día.** El contrato 0.9.0 dice el motivo (`unavailable_days`): cerrado, pasó el
   corte (y desde cuándo se puede otra vez) o ya no quedan horas. Las pantallas no lo deducen.
6. **Un envío se guarda antes de mandarse**, con su llave y exactamente lo que se manda. Solo se borra con una respuesta
   definitiva. Sin respuesta, con un `5xx` o con un `429`, lo único que se ofrece es repetir **ese mismo** envío, también
   después de recargar; el carrito queda cerrado hasta saber qué pasó. La pantalla dice qué era y para cuándo.
   - **Caduca a las 3 horas**, o a la hora elegida si llega antes (decisión de Benjamín). Repetir dos días después un «lo
     antes posible» que nunca llegó crearía una orden para hoy. Al caducar solo queda qué era, y se sugiere llamar.
     *Actualización (1.4.6):* queda también su enlace de seguimiento, con el que se pregunta si el pedido llegó
     ([ADR-0033](0033-confirmacion-y-seguimiento-del-pedido.md) §1).
   - **Mandar vive por encima de las hojas** (`useSending`): si el cliente cierra el checkout mientras se envía, la barra dice
     «Enviando pedido…» y, si lo rechazan, que no se envió y dónde ver por qué.
7. **Los datos del cliente no se guardan en el dispositivo**, salvo dentro de un envío pendiente. Con la respuesta, o al
   «Dejar de intentar», se borran. Al caducar también, aunque el cliente no vuelva a ese restaurante: se revisa al abrir
   la página de cualquiera. El navegador puede ofrecer los suyos (`autocomplete`).
   - *Actualización (1.4.5, decisión de Benjamín):* el cliente puede pedir que se **recuerde su domicilio**. Está apagado de
     fábrica; se guardan hasta 3 en `umami.domicilios` (dirección, señas y punto, sin nombre ni teléfono), solo cuando la orden
     ya existe, y se borran con un botón. Son del dispositivo y no de una sucursal. Nombre y teléfono siguen sin guardarse.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Guardar el envío exacto y repetirlo (elegida)** | No duplica, ni recargando la página | El carrito se bloquea mientras no hay respuesta |
| Una llave nueva en cada intento | Más simple | Dos órdenes cada vez que se pierde una respuesta |
| Guardar solo la llave y volver a armar el pedido | Se guarda menos | Si algo cambió, la llave ya no sirve (`IDEMPOTENCY_KEY_REUSED`) |
| Recordar nombre, teléfono y dirección | Menos que escribir la próxima vez | Datos personales en un celular prestado, y todavía no hay aviso de privacidad (P-007). Desde la 1.4.5, solo el domicilio y solo si el cliente lo pide (§7) |
| Que el restaurante marque sus extras | Más control | Otra cosa que configurar; se puede agregar después |
| Rutas propias (`/{slug}/pedido`) | Direcciones más limpias | Go tendría que servirlas, y el menú perdería su lugar |

## Consecuencias

- **Positivas:** probado con un navegador real y respuestas perdidas a propósito: tres envíos, una recarga y una sola
  orden. Chrome repite por su cuenta un envío cuando se corta la conexión, así que la llave hace falta aunque la app no
  reintente.
- **Negativas:** quien arma su pedido en un celular no lo ve en otro. El JavaScript creció de 163 a 174 kB comprimido.
- **Reintentar solo al volver la señal:** desde la 1.4.6 (ADR-0033 §4).
- **Para revertirla:** el carrito y el envío viven en `apps/pedidos/src/order/`; el servidor no depende de ellos.
