# CU-041 · Ver el menú y compartirlo

- **Rol:** Cliente · **Canal / modalidad:** web (enlace compartido por WhatsApp o redes) · **Sprint:** 1.4 ·
  **Estado:** Implementado en la 1.4.1

## Situación

El restaurante comparte la dirección de su página de pedidos (`https://…/la-ola-centro`) en WhatsApp, en sus redes o
en un cartel. Un cliente la recibe en su celular, a veces con señal mala, y quiere ver qué hay y cuánto cuesta antes de
pedir. Este caso cubre ver el menú; armar el pedido y pagarlo son CU-001 y CU-002.

Se escribió en la sesión 1.4.1 con las situaciones 8 a 10 de [Referentes](../../ux/referentes.md) («Casos borde para
sprints siguientes»; P-024) y con ADR-0029.

## Pasos

1. En el chat, antes de abrir el enlace, WhatsApp muestra la vista previa: el nombre del restaurante (y la sucursal si
   tiene más de una con página), «Menú y pedidos en línea de …» con su domicilio y, si tiene, su logo.
2. El cliente lo abre. El menú se ve en cuanto llega la página, antes que el JavaScript: el servidor la manda con el
   menú del día ya escrito (y con sus datos dentro, para que la app no tenga que pedirlos).
3. Arriba, el encabezado del restaurante: su nombre, su logo, la sucursal, el domicilio y el teléfono (al tocarlo se
   marca). Si el restaurante tiene otras sucursales con página, «También en:» con un enlace a cada una.
4. Abajo, una barra con las secciones del menú que se queda arriba al bajar; al tocar una, la página va a esa sección.
5. Cada producto muestra su foto (se descarga al acercarse), su descripción y su precio: «$95.00» si solo hay una
   forma de pedirlo, «desde $85.00» si cambia con lo que se elija, o «Agotado por hoy».
6. Al final de la página, una sola línea discreta: «Pedidos con Umami».
7. El cliente copia la dirección y se la manda a alguien más: es la misma para todos, y escrita en mayúsculas lleva a
   la misma página.

## Reglas

- **El color del restaurante con poco contraste se usa solo de adorno (situación 8).** Si el blanco o la tinta sobre
  ese color no llegan a 4.5:1, o el color no se distingue del fondo (3:1), el encabezado conserva la superficie y la
  tinta de Umami y el color queda en una franja. La regla vive en un solo lugar, `restaurantTheme()` de `@umami/ui`
  ([Sistema de diseño](../../ux/sistema-diseno.md), «El color del restaurante»).
- **Con cualquier logo, el nombre va primero (situación 9).** El logo cabe en una caja fija, horizontal o cuadrado, y es
  una imagen de adorno (el nombre ya está escrito). Sin logo, o si el logo no carga, no queda una caja vacía.
- **Marca blanca (situación 10).** Umami aparece una sola vez, en el pie. Lo mismo valdrá para los recibos y las
  confirmaciones cuando lleguen (CU-001 y CU-003).
- **El precio lo calcula el servidor.** «Desde» es el precio más bajo de lo que se puede pedir ese día en esa sucursal,
  con su precio propio y sin lo agotado (ADR-0029 §5). La página solo lo muestra.
- La dirección es de la sucursal, única en todo Umami, y no puede ser una palabra reservada (`admin`, `assets`…). La
  marca (nombre, logo y color) es de la empresa.

## Qué puede salir mal

- **El enlace ya no existe** (el restaurante cambió la dirección o archivó la sucursal): la página dice «No encontramos
  esta página» y pide revisar el enlace. Los buscadores no la guardan (`noindex`).
- **La base no contesta** cuando el servidor arma la página: la manda sin datos y la página los pide a la API; si
  tampoco puede, dice «No pudimos cargar el menú» con «Reintentar». El cliente nunca ve una página en blanco.
- **Red lenta:** la página trae el menú escrito y las fotos se descargan al acercarse. El presupuesto es que se pueda
  usar en menos de 2 s con 4G lenta, medido con Lighthouse en un celular: 1.30 s con El Machín (sesión 1.4.1, P-095).
- **Sin JavaScript** (o mientras llega): el menú ya se ve, con sus secciones y sus precios.
- **Un nombre con caracteres raros** (comillas, `<script>`): se muestra como texto, en la página y en la vista previa.

## Resultado esperado (lo que la prueba comprueba)

- `TestPedidosPagesWithTheElMachinMenu` (Go): `GET /mariscos-ficticios` responde 200 en HTML con el título, `og:title`,
  la descripción y `theme-color`, y con los mismos datos que `GET /v1/storefronts/{slug}`; con su `ETag`, 304; en
  mayúsculas, la misma página; una dirección que no existe, 404 con la página «no encontrada» y `noindex`.
- `TestPedidosPageWithoutTheDatabaseStillServesThePage` y `TestPedidosPageEscapesRestaurantText` (Go): sin base, la
  página sin datos con 200; un nombre con `</script>` y comillas no rompe la página.
- `TestFirstViewMatchesTheSavedPages` y `TestFirstViewEscapesAndDecides` (Go) y `apps/pedidos/src/prerender.test.tsx`:
  la primera vista que escribe Go es la misma página que pinta React, con tres páginas (la taquería, El Machín y una
  inventada con logo, teléfono, fotos y los cuatro tipos de precio).
- `TestThemeForPassesTheSharedCases` (Go) y `restaurant-theme.test.ts`: los mismos casos del color.
- `apps/pedidos/src/router.test.tsx`: las 9 secciones y los 16 productos de El Machín con la tostiaguachile «Agotado
  por hoy»; el amarillo solo de adorno (situación 8); Umami una vez en el pie y el nombre antes que el logo
  (situaciones 9 y 10); sin caja si el logo no carga; «No encontramos esta página» y «Reintentar».
- `packages/ui/src/restaurant-theme.test.ts`: qué colores son sólidos, de adorno o ninguno.
- La escena `pedidos` de los datos ficticios: «WhatsApp arma la vista previa del enlace de Centro».
