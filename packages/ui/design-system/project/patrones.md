# Patrones por rol

Cómo se ven y se usan las pantallas clave de cada rol. Son bocetos aprobados en la sesión 0.2.5, hechos con los componentes de este sistema y datos de ejemplo. Al construir una pantalla de Umami, parte del boceto de su rol y respeta sus tres notas: **tamaño objetivo**, **qué se ve a un metro** y **una sola acción principal**.

## Reglas

1. **Una sola acción principal por pantalla.** En el mostrador, «Aceptar» un pedido en línea es secundario; la
   principal es «Enviar a cocina y cobrar». La urgencia de los pedidos por aceptar la marca su recuadro con borde de
   acento, no un segundo botón principal.
2. **La acción principal del celular va abajo, en una barra fija**, al alcance del pulgar, con el importe en el texto
   («Agregar al pedido · $300.00»). «Pedidos con Umami» va antes de esa barra.
3. **Marca blanca:** en las pantallas del cliente, el acento (botones, opciones elegidas, enlaces) es el color del
   restaurante; lo demás (superficies, tinta, estados) es de Umami. Se hace con `data-brand` y las variables
   `--brand-*`, que en la app real llegan de la configuración del restaurante.
4. **Los errores van junto al campo** y dicen qué hacer; mientras haya un error, la acción principal está
   deshabilitada y una línea debajo explica por qué.
5. **La pantalla de cocina usa el tema `kitchen`** y lo grande es el tiempo; los retrasados llevan «Retrasado» y el
   número en ámbar; lo cancelado va tachado con «Cancelado». Una acción por comanda.
6. **Las mesas usan los mismos colores, íconos y textos que los estados**: libre, ocupada (en preparación), platillos
   listos (listo) y pidió la cuenta (aviso).
7. **Agotado no es transparente.** Una opacidad baja el contraste del texto debajo de 4.5:1 («Agotado» quedaba en
   2.5:1). Se marca con fondo hundido, tinta secundaria y la palabra con su ícono.
8. **Al fijar un tema en un contenedor (`data-theme`), fija también `text-ink`**: el color del texto se hereda ya
   calculado desde `<body>` y, sin eso, un panel claro dentro de una página oscura muestra texto claro.

## Cliente (web de pedidos, celular)

### Menú

![Menú](/_blob/cc76c4967937ab4833e8976d048c2a31)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** nombre del restaurante, si está abierto, categorías y el precio «desde» de cada platillo; los
  agotados se ven pero no se pueden pedir.
- **Acción principal:** «Ver pedido · 5 platillos · $830.00».

### Platillo con opciones

![Platillo con opciones](/_blob/210d2d96b75de448c4916b79a361a82d)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** cada grupo con su regla («Elige 1», «Obligatorio · hasta 2 · con 2 se cobra precio Mixto») y lo elegido con
  palomita; el precio actualizado en el botón.
- **Acción principal:** «Agregar al pedido · $300.00».

### Carrito

![Carrito](/_blob/7a0c757a4a5b96b6b9f6ecae9af7d0e6)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** cada platillo con su detalle, cantidad e importe; el subtotal (el envío se calcula después).
- **Acción principal:** «Continuar · $830.00».

### Confirmar pedido (checkout)

![Confirmar pedido](/_blob/e5343258f7886da010aa7fd56e5e01db)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** recoger o domicilio, contacto, horario, forma de pago y total con envío; el error de la dirección
  junto al campo, con qué hacer.
- **Acción principal:** «Enviar pedido · $875.00», deshabilitada hasta corregir la dirección.

### Seguimiento

![Seguimiento](/_blob/bcd856cc06a6866cf9ec30fa4552b2c1)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** folio grande, estado actual con ícono y texto, hora estimada y lo que falta pagar.
- **Acción principal:** ninguna (el pedido ya va); acciones secundarias: escribir por WhatsApp y pedir factura.

## Mesero (tablet)

### Mapa de mesas

![Mapa de mesas](/_blob/f24d258c1f6d1311b8a3b797f40ddf27)

- **Tamaño:** tablet horizontal, 1024 × 768.
- **A un metro:** qué mesa necesita algo (platillos listos en verde con palomita; pidió la cuenta en ámbar), personas,
  minutos y total.
- **Acción principal:** «Abrir mesa».

### Orden de una mesa

![Orden de una mesa](/_blob/d6101d0786a10cb88c47346a4623795f)

- **Tamaño:** tablet horizontal, 1024 × 768.
- **A un metro:** lo que ya está en cocina con su estado y lo que falta enviar, separado por tiempos.
- **Acción principal:** «Enviar fuertes a cocina».

## Cocina

### Tablero de comandas

![Tablero de comandas](/_blob/92076344317f6a20550aed9b5a396b14)

- **Tamaño:** pantalla de cocina, 1920 × 1080, tema `kitchen`.
- **A un metro:** los minutos de cada comanda en grande, los retrasados en ámbar con «Retrasado», los platillos con
  cantidad, las notas en ámbar y lo cancelado tachado.
- **Acción principal:** una por comanda: «Empezar», «Marcar listo» o «Entregar».

## Caja (computadora)

### Cobro

![Cobro](/_blob/26251c758e3c96af1c8428e60f47a498)

- **Tamaño:** computadora, 1440 × 900.
- **A un metro:** el total a cobrar en grande, cuánto falta y los pagos registrados (pueden ser varios).
- **Acción principal:** «Cobrar e imprimir ticket · $1 237.50».

### Mostrador

![Mostrador](/_blob/a7242f53ddeb80d6a53d98f460dfd1b4)

- **Tamaño:** computadora, 1440 × 900.
- **A un metro:** pedidos en línea por aceptar (arriba, con borde de acento), la orden actual y su total.
- **Acción principal:** «Enviar a cocina y cobrar · $350.00».

## Administración (computadora)

### Editor de producto

![Editor de producto](/_blob/1cbfe573eb4d3b38f9e0557742e26ff7)

- **Tamaño:** computadora, 1440 × 900.
- **A un metro:** datos del platillo, grupos de opciones con su regla, la tabla de precios por combinación con
  «Mixto» y dónde se vende.
- **Acción principal:** «Guardar producto».

## Piezas que todavía no son componentes

Los bocetos usan un campo de texto con ícono y error, una opción elegible (`Choice`), un contador (`Stepper`), una tarjeta (`Card`), una barra inferior fija, un renglón de importe (`SumRow`) y un mosaico de platillo con agotado (`DishTile`). Llegan como componentes en una etapa posterior; mientras tanto, constrúyelas con los tokens de este sistema como se ven en las capturas.
