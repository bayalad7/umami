Umami es el sistema de operación de restaurantes para México: punto de venta, pedidos en línea, cocina, caja, reparto y facturación. Umami UI es su sistema de diseño. Lo usan el personal (de pie, con prisa, a veces con las manos mojadas) y los comensales (en su celular). Toda pantalla de Umami se construye con estos tokens.

## Fuente de verdad

- Los valores viven en el repositorio, en `packages/ui/src/styles/tokens.css`. Este sistema se genera a partir de ese archivo. Si los dos no coinciden, manda el repositorio.
- Ninguna pantalla escribe un color, tamaño, radio ni sombra a mano: usa los tokens.
- No se cambia un color sin correr `node packages/ui/scripts/contrast.mjs`, que comprueba 155 parejas en los tres temas.

## Voz y contenido

- **Personalidad:** el encargado de confianza. Tiene todo bajo control, no pierde la calma en la hora pico, avisa antes de que algo se complique y al final del día las cuentas cuadran.
- **Cálida, no corporativa.** Habla como un buen encargado: directo, amable, sin tecnicismos. Trata de **tú**.
- **Español de México.** «Para llevar», «a domicilio», «comanda», «corte de caja», «propina». Nada de sombreros ni papel picado.
- **Botones con verbo y objeto:** «Enviar a cocina», «Cobrar $1 250.00», «Dividir cuenta». Nunca «Aceptar» ni «OK» solos.
- **Dinero:** `$1 250.00`, con espacio como separador de miles, dos decimales y cifras tabulares.
- **Hora:** `14:38`, en 24 horas.
- **Errores:** dicen qué pasó y qué hacer. «No se pudo imprimir el ticket. Revisa que la impresora esté encendida.» Sin disculpas largas.
- **Sin emoji** en la interfaz.

## Isotipo

**Los cinco sabores:** cinco puntos en círculo; cuatro iguales y el de arriba, más grande y de color pitaya, es el umami. Son las cinco partes del restaurante que Umami une: cliente, sala, cocina, caja y administración.

- **Versiones:** usa `isotipo-claro.svg` sobre fondos claros, `isotipo-oscuro.svg` sobre fondos oscuros, y las de una tinta (`isotipo-mono-negro.svg`, `isotipo-mono-blanco.svg`) solo donde no hay color: tickets térmicos, sellos, grabado.
- **Tamaños:** isotipo completo desde 24 px; de 16 a 23 px, `favicon-16.svg` (simplificado); `favicon-32.svg` a 32 px; ticket térmico, 6 mm o más.
- **Espacio libre:** alrededor queda libre, como mínimo, el diámetro del punto de acento (17 de 64 unidades).
- **Logotipo:** el principal es el **horizontal** (`logotipo-claro.svg` y sus versiones): isotipo + «umami» en minúsculas, peso 700, convertido a trazos. El **apilado** (`logotipo-apilado-*.svg`) es secundario: solo espacios cuadrados de 48 px o más de alto. Usa el logotipo horizontal en encabezados y documentos; el isotipo solo, en barras estrechas y avatares. «Umami» es por ahora el nombre interno del producto.
- **No se hace:** girarlo, estirarlo o aplastarlo; cambiar el color del punto de acento o pintar los cinco de acento; mover o separar los puntos; ponerlo sobre un fondo con menos de 3:1 de contraste (usa la versión de una tinta); agregarle sombras, contornos, degradados o efectos.

## Color

Tres temas. `light` (claro) es el de caja y administración. `dark` (oscuro) sigue la preferencia del sistema. `kitchen` (cocina) es el de alto contraste: siempre oscuro, con todo el texto a 7:1 o más.

- **Superficies:** `color-surface-canvas` es el fondo de la página; `color-surface-raised`, el de tarjetas y paneles; `color-surface-sunken`, el de campos de texto; `color-surface-overlay`, el de menús flotantes.
- **Tinta:** `color-ink` para el texto principal, `color-ink-secondary` para texto de apoyo y `color-ink-muted` para notas. No hay un gris más claro que `color-ink-muted` para texto.
- **Acento (pitaya):** `color-accent` es solo para la acción principal de la pantalla (una por pantalla, como «Cobrar») y para la marca. El texto sobre él va en `color-on-accent`; los enlaces, en `color-accent-text`. **Nunca comunica un estado.**
- **Bordes:** `color-border-subtle` para divisores, `color-border-strong` para campos y botones secundarios, `color-border-focus` para el anillo de foco del teclado (sólido, 2 a 3 px).
- En cocina y caja manda el color de los estados, no el del acento.

## Estados de operación

Hay **cinco estados y una condición**. Un estado **siempre** lleva ícono y texto; nunca solo color. Cada estado tiene cuatro tokens: el sólido (`color-status-<estado>`, para insignias y franjas), `-on` (texto sobre el sólido), `-subtle` (fondo suave) y `-text` (texto sobre fondo suave o sobre `color-surface-raised`).

| Estado | Token | Ícono (Lucide) | Texto |
|---|---|---|---|
| Pendiente | `color-status-pending` | `clock` | «Pendiente» |
| En preparación | `color-status-preparing` | `flame` | «En preparación» |
| Listo | `color-status-ready` | `check` | «Listo» |
| Entregado | `color-status-delivered` | `check-check` | «Entregado» |
| Cancelado | `color-status-cancelled` | `x`, y el platillo tachado | «Cancelado» |

**Retrasado es una condición, no un estado:** se suma a uno («En preparación» y retrasado a la vez). Usa los tokens `color-status-late*`, el ícono `triangle-alert` y el texto «Retrasado» (con minutos opcionales: «Retrasado · +8 min»), en su propia insignia (`LateBadge`) **junto** a la del estado.

- «Cancelado» (bermellón, 38° de tono) está lejos de la pitaya (5°) y de «retrasado» (ámbar, 75°). No los acerques.
- Los estados del sistema reutilizan los de operación: `color-success` = listo, `color-warning` = retrasado, `color-error` = cancelado, `color-info` = en preparación (con sus `-on`, `-subtle` y `-text`).
- **Excepción conocida:** en el tema claro, el sólido ámbar de «retrasado» no llega a 3:1 contra el lienzo. Su texto oscuro sí pasa 4.5:1 y es el que da el estado. No lo oscurezcas: se volvería color mostaza.

## Tipografía

- **Atkinson Hyperlegible Next** (licencia SIL OFL 1.1, en `licenses/`), variable de 200 a 800. La diseñó el Braille Institute para que las letras no se confundan a distancia: la I, la l y el 1 son distintos, y el 0 lleva diagonal.
- **Cifras tabulares** (`font-feature-settings: "tnum" 1`) en importes, tiempos, cantidades y tablas, para que los números se alineen.
- **Pesos:** 400 para texto, 500 para énfasis suave, 600 para botones e insignias, 700 para títulos e importes.
- **Escala** (base 16 px): `text-base` es el texto general. `text-lg` es para platillos en la pantalla de cocina. `text-5xl` es el total a cobrar en caja y `text-6xl` los tiempos en cocina, los dos con cifras tabulares y peso 700. No bajes de `text-xs` (12 px), y para el personal no bajes de `text-sm` en datos que se leen de pie.

## Espacio, forma y tacto

- **Espacio:** base de 4 px (`space-1` = 4 px, `space-4` = 16 px). Usa la escala; no inventes medidas intermedias.
- **Radios:** `radius-md` (10 px) para botones y campos, `radius-lg` (14 px) para tarjetas, `radius-xl` (20 px) para paneles y `radius-full` para insignias de estado.
- **Sombras:** `shadow-sm` para tarjetas, `shadow-md` para menús y `shadow-lg` para diálogos. Están tintadas con la tinta de la marca, nunca en negro puro.
- **Tacto:** todo control del personal mide al menos `size-touch-staff` (48 px); todo control del comensal, al menos `size-touch-customer` (44 px). Nada importante depende de pasar el cursor encima.
- **Anchos:** `width-phone` para la web de pedidos, `width-tablet` para meseros, `width-desktop` para caja y administración, `width-prose` para texto corrido.
- **Movimiento:** corto, de 120 a 200 ms, y se apaga con `prefers-reduced-motion`.

## Iconografía

- **Lucide**, con trazo de 2 px y esquinas redondeadas, siempre junto a un texto en estados y acciones.
- Los íconos de estado son fijos (ver la tabla de estados); no los cambies por otros parecidos.
- Sin emoji ni ilustraciones decorativas en pantallas de operación.

## Marca blanca (web de pedidos)

- En la web de pedidos manda la marca del **restaurante**: su logo, su nombre y su color.
- Umami aparece solo como una línea discreta en el pie, «Pedidos con Umami», en `text-xs` con `color-ink-muted`.
- Si el color del restaurante no llega a 4.5:1 con su texto, úsalo solo de adorno y deja los botones en los colores de Umami.

## Patrones y voz

- **Patrones por rol:** la sección «Patrones por rol» muestra las pantallas clave de cada rol (cliente, mesero, cocina, caja y administración) con su tamaño objetivo, qué se ve a un metro y su única acción principal. Parte de ahí al construir una pantalla.
- **Voz y textos:** la sección «Voz y textos» tiene el tono, los botones, los formatos (dinero, hora, fecha, teléfono, folio) y los mensajes de error.

## Componentes

Los componentes de `@umami/ui` son de presentación: no hablan con la API ni guardan estado global. Cada uno tiene su guía y su vista previa.

- `Button`: la acción con texto. Una sola `primary` por pantalla. `isPending` bloquea el doble toque.
- `IconButton`: solo ícono, con `label` obligatorio.
- `StatusBadge`: uno de los cinco estados de operación con color, ícono y texto.
- `LateBadge`: la condición «retrasado», junto a la insignia del estado.
- `TextField`: campo de texto con etiqueta, ayuda y error.
- `ChoiceGroup` y `Choice`: opciones elegibles, de una o de varias; la elección siempre es una lista. Una opción agotada dice «Agotado» con su ícono.
- `Stepper`: contador de cantidad, de 1 a 99 por omisión.
- `RepeatChoiceGroup` y `RepeatChoice`: opciones que se repiten («3 tacos»), con un contador por opción y un máximo para el grupo.
- `PinPad`: el teclado del PIN en las tablets; muestra puntos, nunca los números.
- `Select`: elegir uno de una lista corta (sección, estación, impuestos).
- `Switch`: sí o no que aplica de inmediato; dice «Sí» o «No», no solo el color.
- `TextArea`: texto de varias líneas con contador.
- `MoneyField`: escribir un importe en pesos; entrega centavos enteros.
- `ConfirmDialog`: pregunta antes de publicar o de algo que no se deshace solo; «Cancelar» recibe el foco.
- `Sheet`: hoja a pantalla completa para armar un platillo en el celular; flecha para volver, contenido que se desliza y la acción fija abajo.
- `Card` y `SectionTitle`: la tarjeta y el título de una sección.
- `SumRow`: un renglón de un resumen de importes.
- `BottomBar`: la barra inferior fija del celular, con la acción principal.
- `DishTile`: mosaico de un platillo para capturar rápido; agotado no es transparente.
- `Money`: un importe en centavos enteros (`$1 250.00`), con cifras tabulares.
- `Logo`: el isotipo; cambia de tema solo.
- `Icon`: un ícono del vocabulario `appIcons`.

**En una app:** `@import '@umami/ui/styles.css'` y, en su `vite.config.ts`, `build.cssTarget` igual a `['chrome123', 'edge123', 'firefox120', 'safari17.5']`. Sin eso, el minificador convierte `light-dark()` en variables que se resuelven en la raíz y un panel con `data-theme="light"` dentro de una página oscura se ve oscuro.

El bundle (`components/bundle.js`) trae React 19 dentro, porque React 19 no se distribuye como script suelto. Expone `window.UmamiUI` con `React`, `createRoot` y los componentes. En las apps se usa el paquete: `import { Button } from '@umami/ui'`.
