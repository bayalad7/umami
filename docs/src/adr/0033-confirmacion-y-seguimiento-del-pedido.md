# ADR-0033: Confirmación y seguimiento del pedido

- **Estado:** Aceptado — sesión 1.4.6 (Benjamín aprobó el plan con sus cinco decisiones y el contrato 0.11.0)
- **Fecha:** 2026-12-25

## Contexto

El cliente ya puede enviar su pedido (ADR-0030, ADR-0031), pero después solo veía un folio. Faltaba que supiera cómo va, a
dónde transferir y cómo avisarle al restaurante. Tres cosas lo hacían difícil:

- **El enlace no se puede recuperar.** ADR-0026 dice que el servidor guarda solo la huella de cada token. Si el servidor
  generara el enlace y la respuesta se perdiera, el reintento recibiría la misma orden sin poder decirle su enlace.
- **Un envío sin respuesta dejaba al cliente a ciegas.** Pasadas 3 horas ya no se podía repetir, y solo quedaba llamar.
- **La cuenta para transferir decide a dónde llega el dinero.** Una cuenta vieja o enseñada a quien ya no debe pagar es
  dinero perdido.

## Decisión

1. **El celular genera el enlace** (`umr_` y 32 bytes del generador seguro del navegador) junto con la llave de
   idempotencia, y lo manda con el pedido (`tracking_token`). El servidor guarda su huella en la orden. El reintento lleva
   el mismo, así que el cliente siempre lo tiene.
   - Si un envío caduca, la página pregunta con ese enlace. Si el servidor lo encuentra, el pedido llegó; si responde `404`,
     no llegó. El envío caducado se recuerda 6 días, uno menos que el enlace, para que `404` nunca signifique «ya venció».
     Cerrar ese aviso no lo olvida: mientras no se sepa, el carrito no se envía, porque podrían quedar dos pedidos.
2. **El enlace abre el pedido sin sesión, y sin datos de la persona:** ni nombre, teléfono, domicilio, notas o ids. Se puede
   reenviar. Uno mal escrito, inexistente o vencido responde lo mismo (`404`).
   - **Vence 7 días después del día de entrega**, no de la entrega misma: un pedido que nadie cerró nunca vencería.
   - La página no se indexa, no le dice a otros sitios de dónde viene el cliente (`Referrer-Policy: no-referrer`) y su
     enlace no aparece en ningún registro **de la API**. Los del servidor web que irá delante (Caddy, 1.6.1) guardan la dirección
     completa si nadie los configura: P-117.
3. **La página pregunta cada 15 segundos** mientras está a la vista, o cada minuto si el pedido es para otro día. Se detiene
   cuando el pedido terminó. Una consulta sin respuesta se cancela a los 10 segundos y la página dice de qué hora es lo que se
   ve. Cada respuesta trae una `revision`: una menor a la que ya se enseña se descarta. **Desde la 1.5.1**, eso es solo sin
   conexión en vivo: con ella, el servidor avisa y la página pregunta cuando hay algo nuevo
   ([ADR-0034 §6](0034-tiempo-real-eventos-y-reconexion.md)).
4. **El envío pendiente se repite solo**, siempre igual y con la misma llave, al volver la señal o la pantalla y con esperas de
   5, 15, 30, 60 y 120 segundos. Solo con la página abierta.
   - «Lo antes posible» se repite solo durante **30 minutos**; después hace falta que el cliente lo toque. Con hora elegida,
     mientras el envío no caduque (ADR-0031 §6).
   - Al llegar, la confirmación se abre solo si el cliente está viendo ese envío. Si está armando otro platillo, en otra
     sucursal o en el menú, se lo dice la barra: nadie pierde lo que estaba haciendo.
5. **La cuenta para transferir es de la sucursal** (banco, titular y CLABE, cuyo dígito verificador se revisa) y la cambia
   quien tiene `ManageOnlineOrdering`. Vive en su propia tabla: cambiarla archiva la anterior con quién lo hizo.
   - Se enseña desde la confirmación, solo a quien paga por transferencia y mientras le toque pagar. El servidor decide: si el
     pedido se rechaza o se cancela, deja de mandarla.
   - Con el envío por confirmar, la pantalla pide esperar el total.
   - **La CLABE nunca se guarda en el celular.** La confirmación la pide con el enlace cada vez.
6. **El WhatsApp de la sucursal es un campo aparte** del teléfono, que puede ser fijo. Sin él no hay botón. El mensaje lleva
   el folio, lo que se pidió, el total y cómo paga; el cliente es quien lo manda.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **El celular genera el enlace (elegida)** | El reintento lo conserva y sirve para saber si el pedido llegó | Hay que confiar en el generador del navegador; el servidor revisa la forma y que sea único |
| El servidor lo genera y lo guarda sin huella | Se puede repetir en el reintento | Una copia de la base abriría todos los pedidos; contradice ADR-0026 |
| El servidor genera otro en cada reintento | Solo guarda huellas | El primero podría haberse compartido y dejaría de servir |
| Seguir con folio y teléfono | Nada que guardar | El folio se adivina: es consecutivo |
| La cuenta en `branch_settings` | Una tabla menos | Cambiarla borraría cuál era y quién la cambió |
| Repetir el envío en segundo plano (*service worker*) | Funciona con la página cerrada | Se crearía un pedido sin que el cliente lo espere; todavía no hay uno (P-092) |

## Consecuencias

- **Positivas:** en Chrome, con el servidor real, un pedido enviado sin red llegó solo en cuanto volvió la señal, y la página
  cambió de estado sin tocarla.
- **Negativas:** quien tenga el enlace ve el pedido y la cuenta de la sucursal. Es lo que ya verá cualquier cliente que
  transfiera.
- **Lo que falta y dónde llega:** el servidor hoy solo distingue recibido, esperando transferencia, confirmado, entregado,
  rechazado y cancelado; en preparación, listo y en camino, la hora estimada, lo que falta pagar, el motivo de un rechazo y la
  hora de cada paso llegan en la 1.5.2 (P-114). «Pedir factura», en la 3.1.
- **Carga:** cada cliente mirando su pedido son 4 peticiones por minuto, sin límite por IP todavía (P-079). Desde la 1.5.1, solo
  si no tiene conexión en vivo.
- **Peso:** el JavaScript de la página de pedidos quedó en 184 kB comprimido (178.55 kB en la 1.4.5; P-110).
- **Para revertirla:** la columna de la huella acepta nulos y las pantallas viven en `apps/pedidos/src/tracking/`.
