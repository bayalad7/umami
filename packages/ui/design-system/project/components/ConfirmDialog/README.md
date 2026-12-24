Pregunta antes de una acción que publica o que no se deshace sola: guardar el menú, descartar cambios, archivar, restaurar una versión.

## Qué pasa quien lo usa

- `isOpen`, `onConfirm` y `onCancel` (Cancelar, la tecla Esc o tocar fuera).
- `title`: la pregunta, con verbo («¿Guardar los cambios del ceviche?»).
- `children`: lo que va a pasar («1 precio cambia»; «lo ya pedido conserva su precio»).
- `confirmLabel` con verbo + objeto («Guardar y publicar»); `cancelLabel` («Seguir editando»).
- `variant="danger"` para descartar o archivar; `isPending` mientras la acción corre.

## Reglas

- «Cancelar» va primero y recibe el foco: con prisa, Enter no confirma por accidente.
- Con `isPending` la ventana no se cierra sola y el botón espera.
