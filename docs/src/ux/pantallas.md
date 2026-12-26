# Pantallas por rol (bocetos)

> Sesión 0.2.5. Once pantallas clave hechas con los componentes reales de `@umami/ui` y datos de ejemplo, **sin
> lógica**: nada funciona al tocarlo. Sirven para acordar cómo se ve y se usa cada rol antes de construir las apps
> (fases 1 y 2). Los flujos detallados se escriben como casos de uso en la sesión 0.3.1.

- **Código:** `apps/bocetos` (Vite + React + `@umami/ui`). Comandos: `pnpm --filter @umami/bocetos dev` para verlos
  en el navegador, `build` para compilarlos y `single-file` para juntar todo en `dist/bocetos.html`.
- **Capturas:** `docs/src/ux/bocetos/`, a tamaño real. Se rehacen con `pnpm --filter @umami/bocetos capturas`
  (necesita Firefox; falla si una captura no se escribe).
- **Dónde viven:** el acuerdo de la sesión 0.1.5 decía «bocetos en `docs/src/ux/bocetos/`». En la 0.2.5 se decidió
  (opción A) que el **código** vive en `apps/bocetos`, porque usa los componentes reales y el CI lo revisa, y en
  `docs/src/ux/bocetos/` quedan las **capturas**.
- **Datos:** el menú de El Machín es público; nombres, teléfonos, domicilios y folios son inventados; los precios son
  ilustrativos (el servidor los calcula en la fase 1).

Cada pantalla dice tres cosas: **tamaño objetivo**, **qué se ve a un metro** (o de un vistazo con el celular en la
mano) y su **única acción principal** (el único botón `primary`).

## Reglas que salieron de los bocetos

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
5. **La pantalla de cocina usa el tema `kitchen`** y lo grande es el tiempo. «Retrasado» es una condición, no un
   estado: cada platillo conserva su insignia de estado y, si va tarde, lleva al lado `LateBadge`; la comanda con
   algún platillo retrasado tiene la franja y el número en ámbar y «Retrasado · +8 min» en el encabezado. Lo cancelado
   va tachado con «Cancelado». Una acción por comanda, que sigue la fase de sus platillos, no el retraso.
6. **Las mesas usan los mismos colores, íconos y textos que los estados**: libre, ocupada (en preparación), platillos
   listos (listo) y pidió la cuenta (entregado: ya se sirvió todo y falta cobrar; con su ícono de recibo). Pidió la
   cuenta ya no usa el ámbar, que se confundía con una mesa retrasada, ni el color de información, que es el mismo de
   «en preparación». Una mesa con algo retrasado lleva `LateBadge`, aparte de su estado.
7. **Agotado no es transparente.** Una opacidad baja el contraste del texto debajo de 4.5:1 («Agotado» quedaba en
   2.5:1). Se marca con fondo hundido, tinta secundaria y la palabra con su ícono (`DishTile` de `@umami/ui`).
8. **Al fijar un tema en un contenedor (`data-theme`), fija también `text-ink`**: el color del texto se hereda ya
   calculado desde `<body>` y, sin eso, un panel claro dentro de una página oscura muestra texto claro.

## Cliente (web de pedidos, celular)

### Menú

![Menú](bocetos/cliente-menu.png)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** nombre del restaurante, si está abierto, categorías y el precio «desde» de cada platillo; los
  agotados se ven pero no se pueden pedir.
- **Acción principal:** «Ver pedido · 5 platillos · $830.00».

### Platillo con opciones

![Platillo con opciones](bocetos/cliente-platillo.png)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** cada grupo con su regla («Elige 1», «Obligatorio · hasta 2 · con 2 se cobra precio Mixto») y lo elegido con
  palomita; el precio actualizado en el botón.
- **Acción principal:** «Agregar al pedido · $300.00».

### Carrito

![Carrito](bocetos/cliente-carrito.png)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** cada platillo con su detalle, cantidad e importe; el subtotal (el envío se calcula después).
- **Acción principal:** «Continuar · $830.00».

### Confirmar pedido (checkout)

![Confirmar pedido](bocetos/cliente-pago.png)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** recoger o domicilio, contacto, horario, forma de pago y total con envío; el error de la dirección
  junto al campo, con qué hacer.
- **Acción principal:** «Enviar pedido · $875.00», deshabilitada hasta corregir la dirección.

### Seguimiento

![Seguimiento](bocetos/cliente-seguimiento.png)

- **Tamaño:** celular, 390 × 844.
- **A un metro:** folio grande, estado actual con ícono y texto, hora estimada y lo que falta pagar.
- **Acción principal:** ninguna (el pedido ya va); acciones secundarias: escribir por WhatsApp y pedir factura.
- **Cómo quedó (1.4.6):** igual al boceto, con lo que se pidió y los datos para transferir. El botón dice «Escribir por WhatsApp»
  para caber en 360 px. La hora estimada llega en la 1.5.2 y «Pedir factura», en la 3.1.

## Mesero (tablet)

### Mapa de mesas

![Mapa de mesas](bocetos/mesero-mesas.png)

- **Tamaño:** tablet horizontal, 1024 × 768.
- **A un metro:** qué mesa necesita algo (platillos listos en verde con palomita; pidió la cuenta en gris con recibo;
  algo retrasado con «Retrasado · +6 min»), personas, minutos y total.
- **Acción principal:** «Abrir mesa».

### Orden de una mesa

![Orden de una mesa](bocetos/mesero-orden.png)

- **Tamaño:** tablet horizontal, 1024 × 768.
- **A un metro:** lo que ya está en cocina con su estado y lo que falta enviar, separado por tiempos.
- **Acción principal:** «Enviar fuertes a cocina».

## Cocina

### Tablero de comandas

![Tablero de comandas](bocetos/cocina-comandas.png)

- **Tamaño:** pantalla de cocina, 1920 × 1080, tema `kitchen`.
- **A un metro:** los minutos de cada comanda en grande; las retrasadas con franja y número en ámbar y «Retrasado · +8
  min»; los platillos con cantidad, su estado y, si van tarde, «Retrasado» al lado; las notas en ámbar y lo cancelado
  tachado.
- **Acción principal:** una por comanda: «Empezar», «Marcar listo» o «Entregar».

## Caja (computadora)

### Cobro

![Cobro](bocetos/caja-cobro.png)

- **Tamaño:** computadora, 1440 × 900.
- **A un metro:** el total a cobrar en grande, cuánto falta y los pagos registrados (pueden ser varios).
- **Acción principal:** «Cobrar e imprimir ticket · $1 237.50».

### Mostrador

![Mostrador](bocetos/caja-mostrador.png)

- **Tamaño:** computadora, 1440 × 900.
- **A un metro:** pedidos en línea por aceptar (arriba, con borde de acento), la orden actual y su total.
- **Acción principal:** «Enviar a cocina y cobrar · $350.00».

## Administración (computadora)

### Editor de producto

![Editor de producto](bocetos/admin-producto.png)

- **Tamaño:** computadora, 1440 × 900.
- **A un metro:** datos del platillo, grupos de opciones con su regla, la tabla de precios por combinación con
  «Mixto» y dónde se vende.
- **Acción principal:** «Guardar producto».

### Lo que ya existe en `apps/web` (sesión 1.3.5)

El boceto se volvió las pantallas de verdad de la administración ([ADR-0028](../adr/0028-editor-de-menu-y-tabla-de-precios.md),
CU-022). Lo que cambió respecto al boceto: la acción principal se llama «Guardar cambios» («Crear producto» si es
nuevo) y pide confirmación con el resumen de lo que cambia; «dónde se vende» es la tarjeta de la sucursal, que se guarda
al momento.

| Pantalla | Dirección | A un metro | Acción principal |
|---|---|---|---|
| Portada de administración | `/s/<id>/admin` | Tarjetas «Menú» y «Estaciones»; lo que llega después | — (son enlaces) |
| Menú de la empresa | `/s/<id>/admin/menu` | Las secciones en orden con sus productos («2 presentaciones · desde $150.00»), «Ver archivados» | «Agregar sección» |
| Editor de producto | `/s/<id>/admin/menu/<producto>` y `…/menu/nuevo?seccion=<id>` | Datos, presentaciones, grupos y opciones, la tabla de precios, «Así lo ve el cliente» y «En {sucursal}»; arriba, lo que impide guardar | «Guardar cambios» (barra inferior fija) |
| Historial del menú | `/s/<id>/admin/menu/historial` | Cada versión con quién y cuándo; la actual marcada | «Restaurar la versión N» (con confirmación) |
| Estaciones de la sucursal | `/s/<id>/admin/estaciones` | Cada estación con su tipo y su aviso de retraso | «Agregar estación» |

Reglas que salieron de construirlas:

- **Guardar es publicar, así que se confirma.** La ventana dice qué cambia («1 precio cambia», «Producto nuevo con
  1 presentación y 1 precio») y que lo ya pedido conserva su precio. «Cancelar» recibe el foco.
- **Los problemas van junto a su pieza.** La revisión del servidor llega medio segundo después de dejar de escribir.
  Cada problema sale junto a la presentación, el grupo, la opción o la celda que lo tiene, y arriba en un resumen:
  primero «Para guardar, corrige esto» y luego «Avisos (se puede guardar)».
- **Salir con cambios pregunta** («¿Salir sin guardar?»), también al cerrar la pestaña.
- **Lo de la sucursal no espera.** Si se vende, la estación, los precios propios y «Agotar por hoy» se guardan al
  momento: el título de su tarjeta lo dice («Se guarda al momento»).
- **Quien no puede, sabe por qué.** Sin `ADM` en todas sus sucursales, el menú muestra «El menú es de toda la empresa»
  y en qué sucursales le falta.

## Piezas de los bocetos

Desde la sesión 1.3.4 (P-028), los bocetos solo usan componentes de `@umami/ui`: las piezas propias que tenían
(`apps/bocetos/src/kit.tsx`) pasaron al sistema con React Aria, pruebas y su ficha en el Design System. Son
`TextField` (campo con ayuda y error), `ChoiceGroup` y `Choice` (opciones de una o de varias), `Stepper` (contador de
cantidad), `Card` y `SectionTitle`, `SumRow`, `BottomBar` y `DishTile` (mosaico de platillo con agotado). Ver
[Sistema de diseño](sistema-diseno.md#componentes).
