# Sistema de diseño Umami UI

> Se construye en el sprint 0.2 (ADR-0010). Este documento crece en cada sesión del sprint y después es la
> referencia obligatoria para cualquier pantalla.

## Principios

1. **Primero la operación.** Una pantalla del personal se entiende en un vistazo a un metro de distancia.
2. **Tacto antes que ratón.** Objetivos táctiles de 48 px mínimo para el personal y 44 px para clientes;
   nada importante depende de pasar el cursor encima.
3. **Estados inconfundibles.** Pendiente, en preparación, listo, entregado y cancelado tienen color, ícono y texto
   propios; la condición «retrasado», también, en su propia insignia junto al estado.
4. **Números que se leen.** Importes y tiempos con cifras tabulares y tamaño generoso.
5. **Claro y oscuro.** La cocina suele preferir oscuro y contraste alto; la caja, claro.

## Contenido (se llena en el sprint 0.2)

- Marca y logo (0.2.2) · Color y tokens (0.2.3) · Tipografía (0.2.3) · Espacio, radios y elevación (0.2.3)
- Componentes base (0.2.4) · Patrones por rol (0.2.5, [Pantallas por rol](pantallas.md)) · Voz y textos (0.2.5)

## Logo

Elegido por Benjamín en la sesión 0.2.2: la ruta **«Los cinco sabores»** con la paleta **tinta y pitaya**, y el
**logotipo horizontal** («umami» en minúsculas, Atkinson Hyperlegible Next peso 700, a la derecha del isotipo) como
principal, con el **apilado** como secundario. «Umami» es por ahora el nombre interno; el comercial se decide antes de
la fase 4 (P-030, `ux/marca.md` §Resultado). Si cambia, se corre de nuevo `packages/ui/scripts/logotipo.py`.

**Idea:** cinco puntos en círculo; cuatro iguales y el de arriba, más grande y de color pitaya, es el umami. Son las
cinco partes del restaurante que Umami une: cliente, sala, cocina, caja y administración.

### Archivos (`packages/ui/src/brand/`)

| Archivo | Uso |
|---|---|
| `isotipo-claro.svg` | Sobre fondos claros: puntos en tinta, quinto punto en pitaya |
| `isotipo-oscuro.svg` | Sobre fondos oscuros: puntos en gris cálido, quinto punto en pitaya |
| `isotipo-mono-negro.svg` | A una tinta: ticket térmico, sellos, documentos en blanco y negro |
| `isotipo-mono-blanco.svg` | A una tinta sobre fondos oscuros o fotos |
| `favicon-16.svg` | Versión simplificada para 16 a 23 px: puntos más grandes y más juntos |
| `favicon-32.svg` | Isotipo completo a 32 px |
| `icono-app.svg` | Ícono de app y de PWA: fondo tinta a sangre, dibujo en el 62 % central (zona segura) |
| `icono-app-180.png`, `-192.png`, `-512.png` | El mismo ícono en PNG: iOS (180), Android y PWA (192 y 512) |
| `logotipo-{claro,oscuro,mono-negro,mono-blanco}.svg` | **Logotipo principal** (horizontal): isotipo + «umami» |
| `logotipo-apilado-{claro,oscuro,mono-negro,mono-blanco}.svg` | **Logotipo secundario** (apilado): solo espacios cuadrados |

El nombre va **convertido a trazos** (no depende de tener la fuente instalada). Los genera
`python3 packages/ui/scripts/logotipo.py` (necesita fontTools), que escribe también `src/logotype-paths.ts` para el
componente `<Logo>`.

### Colores del isotipo

| Nombre | Valor | Función | Contraste |
|---|---|---|---|
| Tinta | `#16213A` | Base del isotipo, texto de marca, fondo oscuro | 13.7:1 sobre gris cálido |
| Pitaya | `#D6336C` | Acento: solo el quinto punto y detalles; nunca un estado | 4.0:1 sobre gris cálido, 3.5:1 sobre tinta |
| Gris cálido | `#EFEDEA` | Superficie clara y puntos del isotipo en oscuro | — |

Mínimos usados: 4.5:1 para texto y 3:1 para gráficos (WCAG 2.2). Son los valores de `--color-ink`, `--color-accent` y
un gris cercano a `--color-surface-canvas` del tema claro (ver §Color). El riesgo con «cancelado» se resolvió en la
0.2.3 (§Estados).

### Tamaños mínimos y espacio libre

| Dónde | Tamaño | Versión |
|---|---|---|
| Encabezados, documentos, tickets impresos con espacio | 20 px o más de alto | **Logotipo horizontal** (el principal) |
| Espacios cuadrados: arranque de la app, sellos, empaque | 48 px o más de alto | Logotipo apilado (secundario) |
| Barras estrechas, avatares, íconos | 24 px o más | Isotipo solo |
| Pestaña del navegador, listas | 16 a 23 px | Favicon simplificado (`favicon-16.svg`) |
| Ticket térmico | 6 mm o más | A una tinta, negro |
| Ícono de app | Lo define el sistema | `icono-app.svg` |

Alrededor del isotipo queda libre, como mínimo, el **diámetro del punto de acento** (17 de 64 unidades).

### Lo que no se hace

- Girarlo, estirarlo o aplastarlo.
- Cambiar el color del punto de acento, o pintar los cinco puntos de acento.
- Separar, mover o cambiar el tamaño de los puntos.
- Ponerlo sobre un fondo con poco contraste (por debajo de 3:1); en ese caso se usa la versión a una tinta.
- Agregarle sombras, contornos, degradados o efectos.
- Usar la pitaya para comunicar un estado de operación.

## Color

Valores en `packages/ui/src/styles/tokens.css` (ADR-0019), en OKLCH; aquí van en hexadecimal como referencia. Claro y
oscuro se escriben juntos con `light-dark()` y siguen al sistema; `data-theme="light"` o `"dark"` los fija.
`data-theme="kitchen"` es el tema de alto contraste de la cocina, siempre oscuro.

| Token | Uso | Claro | Oscuro | Cocina |
|---|---|---|---|---|
| `--color-surface-canvas` | Fondo de la página | `#F5F3F0` | `#0C1323` | `#05070C` |
| `--color-surface-raised` | Tarjetas, paneles, diálogos | `#FEFDFC` | `#151E31` | `#10141B` |
| `--color-surface-sunken` | Campos, zonas hundidas | `#EAE7E3` | `#060C19` | `#020306` |
| `--color-surface-overlay` | Menús y capas flotantes | `#FEFDFC` | `#1E273B` | `#191D24` |
| `--color-ink` | Texto principal | `#16213A` | `#F1EEEA` | `#FCFCFC` |
| `--color-ink-secondary` | Texto de apoyo | `#424C5F` | `#C0C4CC` | `#C0C4CC` |
| `--color-ink-muted` | Notas y leyendas (mínimo legible) | `#616877` | `#A0A5AE` | `#A3A8B1` |
| `--color-ink-inverse` | Texto sobre tinta | `#F5F3F0` | `#0C1323` | `#05070C` |
| `--color-accent` | Acción principal (botón de cobro); el quinto punto del isotipo | `#D6336C` | `#FA618E` | `#FF85A4` |
| `--color-on-accent` | Texto sobre el acento | `#FFFFFF` | `#060C19` | `#020306` |
| `--color-accent-text` | Enlaces y texto de acento | `#C62160` | `#FE799C` | `#FF9CB3` |
| `--color-accent-subtle` | Fondo suave de acento | `#FFE6EA` | `#4A1D29` | `#411522` |
| `--color-accent-hover` | Botón principal bajo el ratón: se aleja de su tinta para conservar el contraste | `#BF1F5C` | `#FF7DA2` | `#FF9FB8` |
| `--color-error-hover` | Botón «peligro» bajo el ratón (`color-error` es el alias de «cancelado») | `#B93200` | `#FF926E` | `#FF926E` |
| `--color-border-subtle` | Divisores | `#DCD8D3` | `#2E3545` | `#3A3D44` |
| `--color-border-strong` | Bordes de campos y botones secundarios (3:1) | `#808693` | `#6A7281` | `#777E8D` |
| `--color-border-focus` | Anillo de foco del teclado (3:1) | `#C62160` | `#FE799C` | `#FF9CB3` |

**Reglas:**

- La pitaya (`accent`) se usa poco: la acción principal de la pantalla y la marca. **Nunca** comunica un estado.
- Los colores `status-*` son solo para mostrar estados. Las acciones destructivas y los avisos de error usan los
  colores de sistema `error-*` (mismo tono que «cancelado»).
- Bajo el ratón, un fondo se aleja de su tinta (`accent-hover`, `error-hover`); nunca se aclara con un filtro de brillo,
  que en el tema claro bajaba el contraste del botón principal de 4.6:1 a cerca de 3.6:1.
- En cocina y caja manda el color de los estados, no el del acento.
- Ninguna pantalla escribe un color a mano: usa estos tokens (o los de Tailwind que los leen, desde la 0.2.4).

### El color del restaurante (página de pedidos)

Desde la 1.4.1 (ADR-0029), la página de pedidos de cada sucursal lleva el color del restaurante. Es **marca blanca
ligera** (`ux/marca.md`): la pitaya no aparece y Umami solo queda en el pie («Pedidos con Umami»). Tres tokens:

| Token | Uso | De fábrica |
|---|---|---|
| `--color-brand` | Fondo de lo que lleva la marca: el encabezado; el botón principal, pendiente (P-107) | `ink` |
| `--color-on-brand` | Texto e íconos sobre `brand` | `ink-inverse` |
| `--color-brand-stripe` | Adorno: la franja de arriba y marcas pequeñas; nunca texto | `brand` |

La página no escribe el color a mano: lo toma de los datos del restaurante (`restaurant.brand_color`) y se lo pasa a
`restaurantTheme()` de `@umami/ui`, que devuelve las variables para el atributo `style` del contenedor. La función
decide con las dos reglas de WCAG 2.2 que usa `contrast.mjs` (situación 8 de `ux/referentes.md`):

1. **Sólido** si su texto (blanco o tinta, el que se lea mejor) llega a **4.5:1** y el color se distingue del lienzo
   claro con **3:1**: llena el encabezado. Ejemplos: azul petróleo `#0e7490`, rojo `#be123c`, negro.
2. **De adorno** si no: solo la franja de arriba lleva el color; el encabezado y los botones conservan la superficie y
   la tinta. Ejemplos: amarillo `#facc15`, naranja `#f97316`, verde claro `#16a34a`, blanco.
3. **Sin color** (o uno que no es `#rrggbb`): todo con los valores de fábrica.

La misma regla vive también en Go (`storefront.ThemeFor`): la API escribe la primera vista de la página en HTML antes
de que llegue el JavaScript (ADR-0029 §4) y el encabezado no puede cambiar de color cuando React la reemplaza. Las dos
pasan los mismos casos, en [`contracts/examples/brand-color/`](../../../contracts/examples/brand-color/README.md),
con los colores de los tokens del tema claro; si cambia la tinta o el lienzo, las dos pruebas lo notan. Un ejemplo de
sólido con **tinta** encima: el verde bosque `#2f9e44`.

La página usa siempre el **tema claro** (`data-theme="light"`): los logos casi siempre vienen sobre fondo blanco, y
las reglas se revisan contra ese lienzo. El logo va en una caja clara de tamaño fijo, después del nombre, con
`object-contain` (sirve horizontal o cuadrado), y sin logo solo queda el nombre (situación 9).

## Estados

**Cinco estados y una condición.** Los estados son pendiente, en preparación, listo, entregado y cancelado; un
platillo o un pedido está en uno a la vez. **Retrasado es una condición** que se suma a cualquiera de ellos (un
platillo puede estar «En preparación» y retrasado) y se muestra con su propia insignia, `LateBadge`, **junto** a la
del estado (conceptos/estados.md; sesión 1.3.4, P-037).

Cada estado tiene cuatro tokens: `--color-status-<estado>` (sólido: insignia y franja), `-on` (texto sobre el
sólido), `-subtle` (fondo suave) y `-text` (texto sobre fondo suave o sobre la superficie). **Siempre** van con su
ícono de Lucide y su texto; nunca solo color.

| Estado | Token | Ícono | Sólido claro | Sólido oscuro | Sólido cocina |
|---|---|---|---|---|---|
| Pendiente | `status-pending` | `clock` | `#6E7789` | `#9BA5B8` | `#9BA5B8` |
| En preparación | `status-preparing` | `flame` | `#2F77CC` | `#60A7FF` | `#60A7FF` |
| Listo | `status-ready` | `check` | `#05893E` | `#53BE70` | `#53BE70` |
| Entregado | `status-delivered` | `check-check` | `#73777E` | `#A1A5AC` | `#A1A5AC` |
| Cancelado | `status-cancelled` | `x` y texto tachado | `#D24100` | `#FF754A` | `#FF754A` |
| *Retrasado (condición)* | `status-late` | `triangle-alert` | `#FCAB05` | `#DB9400` | `#DB9400` |

Estados del sistema, que reutilizan los de operación: **éxito** = listo, **aviso** = retrasado, **error** =
cancelado, **información** = en preparación (`--color-success-*`, `--color-warning-*`, `--color-error-*`,
`--color-info-*`).

- **Cancelado contra la pitaya:** «cancelado» está en 38° de tono y la pitaya en 5°: 33° de diferencia, para que
  un platillo cancelado no se confunda con la marca. «Retrasado» es ámbar (75°).
- **Excepción de contraste:** en el tema claro, el sólido ámbar de «retrasado» no llega a 3:1 contra el fondo.
  Su texto oscuro sí pasa 4.5:1, y ese texto es el que da el estado; oscurecerlo lo volvería color mostaza. El
  script de contraste tiene esta excepción escrita.

### Contraste

`node packages/ui/scripts/contrast.mjs` lee `tokens.css` y comprueba 167 parejas en los tres temas: texto a 4.5:1
(7:1 en cocina) y bordes e indicadores a 3:1. Sale con error si alguna falla. **No se cambia un color sin correrlo.**

## Tipografía

- **Familia:** Atkinson Hyperlegible Next 2.001 (SIL OFL 1.1), variable de 200 a 800, recortada a español y latín
  básico (32 KB, woff2), en `packages/ui/src/fonts/` con su `OFL.txt`. Se eligió porque distingue letras que se
  confunden a distancia (I, l y 1; O y 0 con diagonal). Ver ADR-0019.
- **Cifras tabulares** en importes, tiempos y tablas: `font-feature-settings: var(--font-numeric)`.
- **Pesos:** 400 (texto), 500 (énfasis suave), 600 (botones, insignias), 700 (títulos, importes).

| Token | Tamaño | Interlineado | Uso |
|---|---|---|---|
| `--text-xs` | 12 px | 16 px | Leyendas |
| `--text-sm` | 14 px | 20 px | Etiquetas, insignias |
| `--text-base` | 16 px | 24 px | Texto general |
| `--text-lg` | 18 px | 25.6 px | Texto destacado, platillos en cocina |
| `--text-xl` | 20 px | 28 px | Subtítulos |
| `--text-2xl` | 24 px | 32 px | Títulos de sección |
| `--text-3xl` | 30 px | 36 px | Títulos de pantalla |
| `--text-4xl` | 36 px | 40 px | Números destacados |
| `--text-5xl` | 48 px | 52 px | Total en caja |
| `--text-6xl` | 60 px | 64 px | Tiempos en cocina |

## Espacio, radios, sombras y tacto

- **Espacio:** base de 4 px; `--space-N` mide N × 4 px (`--space-0` a `--space-24`).
- **Radios:** `--radius-sm` 6 px, `-md` 10 px, `-lg` 14 px, `-xl` 20 px, `-full` (píldora).
- **Sombras:** `--shadow-sm`, `-md` y `-lg`, tintadas con la tinta de la marca (nunca negro puro).
- **Tacto:** `--size-touch-staff` 48 px (personal) y `--size-touch-customer` 44 px (clientes) como mínimo.
- **Anchos:** `--width-phone` 448 px, `--width-tablet` 1024 px, `--width-desktop` 1280 px, `--width-prose` 65
  caracteres.
- **Movimiento:** `--duration-fast` 120 ms, `--duration-base` 200 ms, `--ease-standard`; se apaga con
  `prefers-reduced-motion`.
## Componentes

Viven en `packages/ui` (`@umami/ui`); su guía de uso detallada está en el Design System «Umami UI» (cada componente
con su README y su vista previa) y en `packages/ui/README.md`. Todos son de presentación: no hablan con la API ni
guardan estado global. Los controles (campo, opciones, contador, lista, interruptor, ventana de confirmación y
importe) usan React Aria Components para el teclado, el
tacto y el lector de pantalla; desde la sesión 1.3.4 también son las piezas de los bocetos (P-028).

| Componente | Para qué | Reglas |
|---|---|---|
| `Button` | La acción con texto (verbo + objeto) | Una sola `primary` por pantalla; `isPending` ignora más toques (evita cobros dobles); `size="staff"` 48 px, `"customer"` 44 px |
| `LinkButton` | Un enlace con aspecto de botón, para salir de la app o abrir otra (WhatsApp) (1.4.6) | `href` obligatorio; para hacer algo en la misma pantalla se usa `Button`: el celular y el lector de pantalla los tratan distinto |
| `IconButton` | Acción de solo ícono | `label` obligatorio (lector de pantalla y pruebas) |
| `StatusBadge` | Uno de los cinco estados de operación | Color + ícono + texto, siempre; `size="lg"` en cocina; `label` e `icon` cambian el texto cuando el cliente lo llama distinto («Listo para recoger», «En camino»), nunca el color (1.4.6) |
| `LateBadge` | La condición «retrasado» | Va junto a la insignia del estado, nunca en su lugar; `minutes` se lee «Retrasado · +8 min» |
| `TextField` | Campo de texto | Etiqueta obligatoria (el marcador no la sustituye); `errorMessage` marca el campo inválido, con ícono y texto; `size` como en `Button` |
| `ChoiceGroup` y `Choice` | Opciones elegibles, de una (`single`) o de varias (`multiple`) | La elección siempre es una lista; elegida lleva palomita y negritas, no solo color; `extraCents` llega calculado y con 0 no se escribe; deshabilitada se ve con fondo hundido y tinta secundaria, nunca con transparencia; `soldOut` dice «Agotado» con ícono; `isClearable` deja quitar la elegida en `single` (casillas que se reemplazan), para las preguntas opcionales (1.4.2) |
| `Stepper` | Contador de cantidad | De 1 a 99 por omisión; llegar a 1 no borra el platillo (quitarlo es otra acción); `description` pone un texto bajo la etiqueta y `strongLabel` la pinta en tinta principal |
| `RepeatChoiceGroup` y `RepeatChoice` | Opciones que se pueden repetir, como los tacos de un combo («Tacos (3)»: 2 de pastor y 1 de suadero) (1.4.2, P-088) | Un contador por opción y un máximo para todo el grupo; lo elegido es una lista con repetidos, la forma de `@umami/domain` y la API; al llegar al máximo se apagan todos los «Agregar uno»; agotada dice «Agotado por hoy» con ícono y fondo hundido; «Llevas 2 de 3» en una región `aria-live` |
| `PinPad` | Teclado del PIN en tablets y pantallas de la sucursal (1.3.4) | Puntos, nunca los números; de 4 a 6; teclas de 64 px; el error con ícono y texto |
| `ConfirmDialog` | Pregunta antes de una acción que publica o no se deshace sola (1.3.5) | `alertdialog` con título en forma de pregunta; «Cancelar» va primero y recibe el foco; el botón que confirma dice verbo + objeto («Guardar y publicar»); `variant="danger"` para descartar o archivar; con `isPending` no se cierra |
| `Sheet` | Hoja a pantalla completa para armar un platillo en el celular sin perder el lugar en el menú (1.4.2) | Flecha para volver y título arriba (el título nombra a la hoja); el contenido se desliza y la acción principal queda fija abajo; el foco no sale mientras está abierta; Esc y la flecha cierran y el foco regresa a lo que la abrió; no se cierra al tocar fuera |
| `Notice` | Aviso dentro de una pantalla: algo que conviene saber o corregir (1.4.4) | `tone` dice qué tan importante es (`info`, `warning`, `error`, `success`) y trae su ícono; `isLive` lo lee el lector de pantalla al aparecer (`role="alert"`: un `status` que aparece ya con su texto casi nunca se lee); el error de un campo va en el campo, no aquí |
| `Select` | Elegir uno de una lista corta (sección, estación, impuestos) (1.3.5) | Etiqueta obligatoria; cada opción con `label` y, si ayuda, `description`; para dos o tres opciones visibles, mejor `ChoiceGroup` |
| `Switch` | Sí o no que aplica de inmediato en el formulario («A la venta», «Ver archivados») (1.3.5) | Dice «Sí» o «No» junto al interruptor (nunca solo el color); `description` explica qué pasa al apagarlo |
| `TextArea` | Texto de varias líneas (la descripción de un producto) (1.3.5) | Contador de caracteres visible cuando hay `maxLength`; cuenta como la API (puntos de código) |
| `MoneyField` | Escribir un importe en pesos (precios, recargos, precios propios) (1.3.5) | Entrega centavos enteros o `null` (con `allowEmpty`); `minCents={1}` para precios; acepta «230», «230.50» o «1,250» y al salir muestra dos decimales; en una tabla, `hideLabel` con una etiqueta que diga fila y columna |
| `Card` y `SectionTitle` | Tarjeta y título de sección | La tarjeta no se toca; el título es un encabezado de verdad (`h2` o `h3`) |
| `SumRow` | Renglón de un resumen de importes | Centavos; no suma nada |
| `BottomBar` | Barra inferior fija del celular | La acción principal al alcance del pulgar |
| `DishTile` | Mosaico de un platillo para capturar rápido | Es un botón; agotado dice «Agotado» con fondo hundido, nunca con transparencia |
| `Money` | Un importe | Recibe centavos enteros (ADR-0012); falla con decimales; solo muestra, no calcula |
| `Logo` | El logo | `variant`: `isotipo` (por omisión), `horizontal` (principal) o `apilado` (solo 48 px o más); `size` es el alto. Cambia de tema solo (usa `--color-ink` y `--color-accent`) |
| `Icon` | Un ícono del vocabulario `appIcons` | Un significado, un dibujo; sin `label` es decorativo |

- **Vista previa:** `pnpm --filter @umami/ui preview` (los tres temas lado a lado).
- **Apps:** importan `@umami/ui/styles.css` y fijan `build.cssTarget` a los navegadores del ADR-0019 (ADR-0020); sin
  eso, los temas por elemento dejan de funcionar.
- **Temas por contenedor:** un elemento con `data-theme` fija también `text-ink` (y su fondo): el color del texto se
  hereda ya calculado y, sin eso, un panel claro dentro de una página oscura muestra texto claro (sesión 0.2.5).
- **Patrones por rol:** ver [Pantallas por rol](pantallas.md).

## Voz y textos

Umami habla como **el encargado de confianza** (ux/marca.md): directo, amable, sin tecnicismos, en español de México.
Las reglas valen para todas las pantallas, tickets y mensajes de WhatsApp. Los ejemplos salen de los bocetos
([Pantallas por rol](pantallas.md)).

### Tono

- **De tú**, al personal y al comensal: «Elige recoger o cambia la dirección», no «Elija usted».
- **Corto y concreto.** Una idea por frase. Nada de «Por favor, tenga en cuenta que…».
- **Palabras del restaurante**, no del sistema: «comanda», «para llevar», «a domicilio», «corte de caja», «propina»,
  «mesa», «turno». Nunca «registro», «entidad», «transacción» ni «sincronizar».
- **Sin emoji, sin signos de admiración de adorno** y sin mayúsculas para gritar. Mayúscula solo al inicio de la frase
  y en nombres propios: «Enviar a cocina», no «Enviar A Cocina» ni «ENVIAR».
- **Signos del español**: ¿…?, ¡…!, comillas angulares « » para citar o nombrar algo en un texto.

### Botones

- **Verbo + objeto**, en infinitivo: «Enviar a cocina», «Cobrar e imprimir ticket», «Abrir mesa», «Guardar producto»,
  «Pedir factura». Nunca «Aceptar», «OK», «Enviar» o «Sí» solos.
- **Con el importe cuando mueve dinero**: «Cobrar $1 250.00», «Agregar al pedido · $300.00», «Enviar pedido · $875.00».
  El punto medio « · » separa la acción del dato.
- **Una sola acción principal por pantalla** (`Button variant="primary"`); las demás, secundarias o discretas.
- **Destructivas, con nombre y confirmación**: «Cancelar pedido», no «Eliminar»; la confirmación repite qué se pierde
  («Se cancelan 2 platillos ya enviados a cocina»).
- **Mientras carga**, el botón cambia el verbo a gerundio si cabe: «Enviando a cocina…», y no acepta otro toque.

### Íconos en botones y campos

- **El ícono acompaña al texto, nunca lo reemplaza.** La única excepción es `IconButton`, que exige su `label`.
- **Botones:** ícono antes del texto cuando ayuda a reconocer la acción de un vistazo («Cobrar e imprimir ticket» con
  impresora, «Enviar a cocina» con gorro de chef, «Continuar» con flecha, «Dividir cuenta» con dividir). Los botones
  discretos («Ver más», «Descartar cambios») van sin ícono para no saturar.
- **Campos:** ícono a la izquierda, en tinta tenue y decorativo (la etiqueta ya dice qué es): lupa para buscar,
  teléfono, ubicación para la dirección, billete para efectivo, persona para un nombre, lápiz para notas.
- **Siempre del vocabulario `appIcons`**: un significado, un dibujo. Si falta uno, se agrega al vocabulario.

### Formatos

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

### Mensajes de error

Dicen **qué pasó y qué hacer**, junto a donde pasó, sin culpar ni disculparse de más:

- ✅ «Esta dirección está fuera de la zona de reparto. Elige recoger o cambia la dirección.»
- ✅ «No se pudo imprimir el ticket. Revisa que la impresora esté encendida.»
- ❌ «Error 422: dirección inválida.» · ❌ «¡Ups! Algo salió mal.» · ❌ «Lo sentimos mucho, ocurrió un error inesperado.»

Si el error impide la acción principal, el botón queda deshabilitado y una línea debajo explica por qué («Corrige la
dirección para poder enviarlo»). Los avisos usan los colores de sistema (`error`, `warning`, `success`, `info`) con
su ícono, nunca solo color.

### Estados vacíos y avisos

- **Vacío:** qué falta y cómo empezar. «Todavía no hay comandas. Las nuevas aparecen aquí en cuanto el mesero las
  envía.» · «Tu pedido está vacío. Agrega un platillo del menú.»
- **Agotado:** se muestra el platillo con «Agotado por hoy»; no se esconde, para que el comensal no lo busque.
- **Éxito:** confirma lo que pasó, en pasado: «Cobro registrado», «Pedido enviado a cocina». Sin «¡Éxito!».

### WhatsApp y tickets

- El cliente recibe mensajes cortos con el folio y el siguiente paso: «Tu pedido #132 ya está en preparación. Llega
  entre 13:40 y 13:50.»
- El ticket lleva el nombre del restaurante arriba y «Pedidos con Umami» (o nada, en planes de pago) al pie
  (ux/marca.md).

## Página oficial

El sistema de diseño se publica como un **Design System de claude.ai** llamado **«Umami UI»**. Aparece en
claude.ai → Artifacts → Configuración → *Design systems*, y Claude lo puede leer como referencia en cualquier sesión
o proyecto.

- **URL:** <https://claude.ai/artifact/3umCWy53X7FoAokvc3ZuP1> (privado; se comparte desde su menú). Cada sesión
  **actualiza este artifact** con esa URL; no crea otro.
- **Qué tiene:** el manual de marca (`README.md`: voz, isotipo, color, estados, tipografía, espacio, iconografía y
  marca blanca), los tokens (`tokens.json`, con los temas claro, oscuro y cocina), la fuente con su licencia, los
  siete SVG del isotipo y la portada.
- **Cómo crece:** la 0.2.4 sumó los componentes de `@umami/ui` (README, vista previa y bundle con React 19); la
  0.2.5, los patrones por rol y la guía de voz; la 1.3.5 (P-085), las fichas de los controles de la 1.3.4 y del editor
  de menú (22 componentes); la 1.4.2, `RepeatChoiceGroup`, `Sheet`, `Choice` agotada e `isClearable` (24 fichas). Se
  actualiza solo con el sí de Benjamín, mandando únicamente los archivos de `project/`
  que cambiaron y el índice (`design-system.json`) al final.
- **Cómo se genera:** los archivos viven en `packages/ui/design-system/project/`. `tokens.json` lo genera
  `scripts/tokens.mjs` desde `tokens.css` (y `pnpm lint` falla si quedó viejo); el bundle de componentes lo arma
  `pnpm --filter @umami/ui design-system`. Después se publican en el artifact.
- **Fuente de verdad:** el repositorio. Si el Design System y `tokens.css` difieren, manda `tokens.css` y el Design
  System se regenera. No se editan los tokens desde la página del Design System.

### Vista rápida (anterior)

La página de las sesiones 0.2.2 y 0.2.3 (<https://claude.ai/artifact/Vp1KQ3ucg7VKrAdtzDwy8n>, fuente
`docs/src/ux/sistema/index.html`) sigue publicada como vista rápida de los tres temas y la tabla de contraste. Ya no
es la oficial y no se actualiza; copia `tokens.css` dentro de su `<style>`, así que puede quedar atrás si los tokens
cambian. Las propuestas de logo se borraron al elegir; el registro está en `ux/marca.md` §Resultado de la 0.2.2.
