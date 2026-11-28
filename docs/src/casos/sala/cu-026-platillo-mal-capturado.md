# CU-026 · Platillo mal capturado

- **Rol:** Mesero, cajero y cocinero · **Canal / modalidad:** todos · **Sprint:** 1.3 (opciones) y 2.3 (comandas) · **Estado:** Validado con El Machín

## Situación

Es **el problema que más duele hoy**: se prepara algo distinto a lo pedido (otro marisco, otro tamaño, otro picor)
porque el pedido pasó de boca en boca, por papel o se copió a mano en WhatsApp.

## Pasos

1. Quien captura (cliente en la web, mesero o cajero) elige el platillo y Umami pregunta **cada grupo de opciones**
   en orden: tamaño, marisco, sabor y picor según el producto.
2. Si falta una respuesta obligatoria, el botón «Agregar al pedido» queda deshabilitado y debajo dice qué falta:
   «Elige el picor para agregarlo».
3. Antes de enviar, el resumen repite cada platillo completo para leerlo con el cliente.
4. En cocina, la comanda muestra en letra grande el tamaño y el marisco, y las notas destacadas.

## Reglas

- Nadie captura texto libre en lugar de opciones: las notas son para lo que no tiene opción («sin cebolla»).
- La comanda nunca abrevia el marisco ni el picor.
- Si la cocina detecta un error, puede marcar el artículo «Revisar con el mesero» en vez de prepararlo.

## Qué puede salir mal

- Ya se preparó mal: se cancela con motivo «Error al capturar» (CU-029) y se prepara de nuevo; el reporte de
  cancelaciones muestra cuántos errores hay por semana.

## Resultado esperado (lo que la prueba comprueba)

- No se puede crear un artículo sin las opciones obligatorias de su producto, por ningún canal.
- La comanda contiene todas las opciones elegidas y las notas, en el orden del producto.
