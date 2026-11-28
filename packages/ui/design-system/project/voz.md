# Voz y textos

Umami habla como **el encargado de confianza**: directo, amable, sin tecnicismos, en español de México.
Las reglas valen para todas las pantallas, tickets y mensajes de WhatsApp. Los ejemplos salen de los bocetos (ver «Patrones por rol»).

## Tono

- **De tú**, al personal y al comensal: «Elige recoger o cambia la dirección», no «Elija usted».
- **Corto y concreto.** Una idea por frase. Nada de «Por favor, tenga en cuenta que…».
- **Palabras del restaurante**, no del sistema: «comanda», «para llevar», «a domicilio», «corte de caja», «propina»,
  «mesa», «turno». Nunca «registro», «entidad», «transacción» ni «sincronizar».
- **Sin emoji, sin signos de admiración de adorno** y sin mayúsculas para gritar. Mayúscula solo al inicio de la frase
  y en nombres propios: «Enviar a cocina», no «Enviar A Cocina» ni «ENVIAR».
- **Signos del español**: ¿…?, ¡…!, comillas angulares « » para citar o nombrar algo en un texto.

## Botones

- **Verbo + objeto**, en infinitivo: «Enviar a cocina», «Cobrar e imprimir ticket», «Abrir mesa», «Guardar producto»,
  «Pedir factura». Nunca «Aceptar», «OK», «Enviar» o «Sí» solos.
- **Con el importe cuando mueve dinero**: «Cobrar $1 250.00», «Agregar al pedido · $300.00», «Enviar pedido · $875.00».
  El punto medio « · » separa la acción del dato.
- **Una sola acción principal por pantalla** (`Button variant="primary"`); las demás, secundarias o discretas.
- **Destructivas, con nombre y confirmación**: «Cancelar pedido», no «Eliminar»; la confirmación repite qué se pierde
  («Se cancelan 2 platillos ya enviados a cocina»).
- **Mientras carga**, el botón cambia el verbo a gerundio si cabe: «Enviando a cocina…», y no acepta otro toque.

## Íconos en botones y campos

- **El ícono acompaña al texto, nunca lo reemplaza.** La única excepción es `IconButton`, que exige su `label`.
- **Botones:** ícono antes del texto cuando ayuda a reconocer la acción de un vistazo («Cobrar e imprimir ticket» con
  impresora, «Enviar a cocina» con gorro de chef, «Continuar» con flecha, «Dividir cuenta» con dividir). Los botones
  discretos («Ver más», «Descartar cambios») van sin ícono para no saturar.
- **Campos:** ícono a la izquierda, en tinta tenue y decorativo (la etiqueta ya dice qué es): lupa para buscar,
  teléfono, ubicación para la dirección, billete para efectivo, persona para un nombre, lápiz para notas.
- **Siempre del vocabulario `appIcons`**: un significado, un dibujo. Si falta uno, se agrega al vocabulario.

## Formatos

| Dato | Formato | Ejemplo | Cómo |
|---|---|---|---|
| Dinero | Signo de pesos, miles con espacio que no se parte, dos decimales | `$1 250.00` | `formatMoney(cents)` o `<Money>`; siempre centavos enteros |
| Dinero negativo | Signo menos tipográfico | `−$125.00` | `formatMoney` |
| Porcentaje | Número, espacio, % | `10 %` | Descuentos, propina |
| Hora | 24 horas, dos dígitos | `13:40` | Nunca «1:40 p. m.» en pantallas del personal |
| Rango de hora | «entre … y …» | `entre 13:40 y 13:50` | Hora estimada de entrega |
| Tiempo transcurrido | Número y «min» | `18 min` | Cocina y mesas; con cifras tabulares |
| Fecha corta | Día, mes abreviado, año | `27 nov 2026` | Tickets, listas |
| Fecha larga | Día de la semana, día, mes | `jueves 27 de noviembre` | Pedidos programados |
| Teléfono | +52, lada y número en grupos | `+52 312 000 0000` | Campo de WhatsApp |
| Folio | Signo de número | `#132` | Pedidos; grande en el seguimiento |
| Cantidad de un platillo | Número delante del nombre | `2 Ceviche de pescado` | Comandas, cuentas, carrito |
| Distancia | Un decimal y «km» | `3.2 km` | Costo de envío |

Todo número que se compara en columna (importes, minutos, totales) lleva **cifras tabulares**.

## Mensajes de error

Dicen **qué pasó y qué hacer**, junto a donde pasó, sin culpar ni disculparse de más:

- ✅ «Esta dirección está fuera de la zona de reparto. Elige recoger o cambia la dirección.»
- ✅ «No se pudo imprimir el ticket. Revisa que la impresora esté encendida.»
- ❌ «Error 422: dirección inválida.» · ❌ «¡Ups! Algo salió mal.» · ❌ «Lo sentimos mucho, ocurrió un error inesperado.»

Si el error impide la acción principal, el botón queda deshabilitado y una línea debajo explica por qué («Corrige la
dirección para poder enviarlo»). Los avisos usan los colores de sistema (`error`, `warning`, `success`, `info`) con
su ícono, nunca solo color.

## Estados vacíos y avisos

- **Vacío:** qué falta y cómo empezar. «Todavía no hay comandas. Las nuevas aparecen aquí en cuanto el mesero las
  envía.» · «Tu pedido está vacío. Agrega un platillo del menú.»
- **Agotado:** se muestra el platillo con «Agotado por hoy»; no se esconde, para que el comensal no lo busque.
- **Éxito:** confirma lo que pasó, en pasado: «Cobro registrado», «Pedido enviado a cocina». Sin «¡Éxito!».

## WhatsApp y tickets

- El cliente recibe mensajes cortos con el folio y el siguiente paso: «Tu pedido #132 ya está en preparación. Llega
  entre 13:40 y 13:50.»
- El ticket lleva el nombre del restaurante arriba y «Pedidos con Umami» (o nada, en planes de pago) al pie.
