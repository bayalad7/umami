# CU-036 · Ver retrasos en cocina y en sala

- **Rol:** Cocinero, bartender, mesero y cajero · **Canal / modalidad:** todos · **Sprint:** 2.3 · **Estado:** Validado con El Machín

## Situación

Con mucha carga, nadie sabe qué comanda se pasó de tiempo. «Retrasado» no es un estado: una comanda puede estar «En
preparación» y además retrasada (`conceptos/estados.md` §Condiciones). Salió de P-023.

## Pasos

1. Una comanda se envía a cocina. Su reloj empieza en **0** en ese momento, aunque la mesa lleve 40 minutos abierta.
2. Mientras no pase del umbral de su estación, se ve solo con su estado y los minutos: «En preparación · 12 min».
3. Al pasar el umbral, la comanda conserva su estado y suma la marca «Retrasado · +3 min», con ícono y texto. Su franja
   cambia a ámbar.
4. En el mapa de mesas, la mesa muestra «Retrasado» solo si tiene una comanda **enviada** retrasada.
5. Si se agrega algo a una mesa con una comanda abierta de la misma estación, la comanda nueva se ve agrupada con la
   mesa y marcada «Agregado», con su propio reloj en 0.
6. Si un artículo se cancela, se ve tachado con «Cancelado» y deja de contar para el retraso.

## Reglas

- **Los umbrales vienen encendidos de fábrica** en una sucursal nueva: frío 20 min, caliente 20 min y barra 10 min
  (propuesta; se afinan en el piloto, P-038). El administrador los cambia o apaga por estación.
- Los pedidos **programados** se comparan con su hora de entrega, no con el reloj de la comanda (CU-010).
- Una orden pasada de su hora estimada también se marca «Retrasado» en el panel (CU-030) y el sistema avisa a quien
  atiende; una entrega `En camino` pasada de su hora, también.
- Cada estado y cada condición lleva su propia tinta con contraste comprobado, y nunca se comunica solo con color.

## Qué puede salir mal

- El umbral está en cero o apagado: no se marca nada y el panel lo dice en la configuración, no en la comanda.

## Resultado esperado (lo que la prueba comprueba)

- Una comanda enviada a los 40 minutos de abrir la mesa empieza con 0 minutos transcurridos.
- Una comanda `preparing` que pasa el umbral sigue `preparing`, se marca retrasada y publica `ticket.late` una sola vez.
- Un artículo cancelado no cuenta para el retraso de la comanda ni de la mesa.
