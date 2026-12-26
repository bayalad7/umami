# CU-043 · Revisar y enviar el pedido

- **Rol:** Cliente · **Canal / modalidad:** web / recoger y domicilio · **Sprint:** 1.4 · **Estado:** Implementado en la
  1.4.4; el envío a domicilio, en la 1.4.5; la confirmación completa, en la 1.4.6

## Situación

El cliente ya agregó sus platillos (CU-042) y quiere revisarlos, decir para cuándo los quiere y enviarlos. Es el detalle de
los últimos pasos de CU-001 y CU-002. Muchas veces tiene mala señal o deja el pedido a medias y vuelve después.

## Pasos

1. Toca «Ver pedido · 3 platillos · $660.00». Ve cada platillo con sus opciones, su nota y su importe.
2. Cambia cantidades, toca «Cambiar» para abrir un platillo con lo que ya había elegido, o quita alguno.
3. Si quiere, agrega un extra con un toque (tostadas, un refresco).
4. Toca «Continuar». Elige recoger o a domicilio, el día y la hora, y cómo paga; escribe su nombre, su teléfono y, a
   domicilio, su dirección y, si quiere, el punto en el mapa (CU-044).
5. Toca «Enviar pedido · $660.00». Ve su folio, lo que pidió, el total y, si paga por transferencia, a dónde hacerlo.
6. Toca «Mandar pedido por WhatsApp» para avisarle al restaurante, con el folio y sus platillos ya escritos, o «Seguir mi
   pedido» (CU-003).

## Reglas

- **El pedido se guarda en el dispositivo**, uno por sucursal. Sigue ahí al recargar o al volver otro día.
- **El precio es el de ahora:** el carrito usa el menú del momento y el total lo confirma el servidor para el día de
  entrega. Si cambió, se enseñan los dos totales y el cliente vuelve a confirmar.
- **Lo que no tiene alternativa se elige solo** (una modalidad, una forma de pago), y «Lo antes posible» si se puede.
- **Los días y horas son los del servidor.** Si un día falta, se dice por qué: cerrado, ya no quedan horas o pasó el corte.
- **A domicilio**, ve cuánto cuesta el envío si marca su domicilio en el mapa; si no, dice «Por confirmar» (CU-044).
- **Sus datos no se guardan** en el dispositivo, salvo mientras un envío no tiene respuesta y los domicilios que pida recordar
  (CU-044).

## Qué puede salir mal

- **Falta un dato:** se dice en cada campo y el foco va al primero.
- **El menú cambió desde la última vez:** «Se agotó por hoy», «El menú cambió: vuelve a elegir tus opciones» o «Ya no está
  en el menú». Lo que cambió o ya no está hay que arreglarlo para continuar; lo agotado hoy puede haber otro día.
- **La hora ya pasó o el restaurante pausó** mientras escribía: se dice en ese momento y se enseñan los horarios de ahora,
  sin borrar lo demás.
- **No hay respuesta al enviar:** «No sabemos si tu pedido llegó». Puede reintentar sin duplicarlo, también después de
  recargar, durante 3 horas o hasta la hora que eligió. Mientras tanto no puede cambiar el pedido (CU-034). Después ya no se
  puede repetir: la página averigua si llegó (CU-034). Si se cansa, «Dejar de intentar» le advierte que el
  restaurante pudo haberlo recibido.

- **Cierra la hoja mientras se envía:** la barra dice «Enviando pedido…» y después el resultado: su folio, o que lo rechazaron.
- **Cierra la hoja del folio:** lo vuelve a ver en «Tu último pedido», durante 15 días.
- **Paga por transferencia y todavía no se sabe el envío:** la cuenta se ve, con el aviso «Todavía no transfieras».
- **Se queda sin señal en la confirmación:** el folio y el total siguen ahí; los platillos y la cuenta, al volver.

## Resultado esperado (lo que la prueba comprueba)

- `CartSheet.test.tsx`: cambiar, quitar, extras, y qué se dice de cada platillo cuando el menú cambió.
- `store.test.ts`: el pedido se conserva, se comparte entre pestañas y nada guardado puede romper la página.
- `CheckoutSheet.test.tsx`: lo que se manda, cada rechazo del servidor y el envío sin respuesta: tres intentos, una recarga y
  siempre la misma llave y el mismo contenido.
- `sending.test.ts`: cuánto dura un envío pendiente y qué se borra del dispositivo.
- `delivery.test.tsx`: el envío a domicilio (CU-044).
- `slots.test.ts`: el corte, los cierres y la madrugada, en palabras.
- Los casos de `contracts/examples/ordering/`: por qué falta cada día, en dos negocios.
