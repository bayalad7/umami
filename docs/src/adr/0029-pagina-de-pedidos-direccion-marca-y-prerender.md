# ADR-0029: La página de pedidos: dirección pública, marca del restaurante y HTML preparado por el servidor

- **Estado:** Aceptado
- **Fecha:** 2026-12-24 (sesión 1.4.1)

## Contexto

La sesión 1.4.1 empieza `apps/pedidos`, la web donde el cliente ve el menú y pide (ADR-0007). Su prompt pide tres
cosas que el servidor no tenía al cerrar el sprint 1.3 (P-089):

- **Una dirección pública por sucursal** (`/el-machin`), que es lo que el restaurante comparte por WhatsApp. El menú
  público solo se podía pedir por `branch_id`, un UUID que nadie escribe ni recuerda.
- **La marca del restaurante:** nombre, logo y color. La web de pedidos es de marca blanca ligera (`ux/marca.md`): la
  marca del restaurante manda y Umami solo aparece como «Pedidos con Umami» en el pie.
- **Una página «prerenderizada»** (ADR-0007), por dos motivos:
  - **Para compartirla.** WhatsApp arma la vista previa del enlace (título, descripción e imagen) leyendo las
    etiquetas `og:` del HTML que recibe. No ejecuta JavaScript: con una página que se arma solo en el navegador, la
    vista previa saldría vacía.
  - **Para que cargue rápido.** El presupuesto es que se pueda usar en menos de 2 s con 4G lenta.

Además, el menú de cada producto necesita un **«precio desde»**. Las pantallas no calculan precios por su cuenta
(CLAUDE.md, reglas de TypeScript), y el menú público no lo traía.

Restricciones: Go para todo el backend (ADR-0002), nada específico de un cliente (regla 10), RLS forzado y la empresa
declarada en cada consulta (ADR-0011), y ninguna dependencia nueva sin ADR.

## Decisión

1. **La marca es de la empresa y la dirección es de la sucursal.**
   - `companies.logo_url` (una dirección `https`, como las fotos de los productos; subir imágenes llega en la 1.6.1,
     P-076) y `companies.brand_color` (`#rrggbb`, en minúsculas). El nombre que se muestra es `companies.name`.
     Todas las sucursales de un restaurante comparten su marca.
   - `branches.slug`: la dirección pública de la sucursal. Es **única en todo Umami**, entre las sucursales no
     archivadas, y corta: de 3 a 40 letras minúsculas sin acentos, números y guiones sueltos (`el-machin`,
     `el-faro-norte`). Algunas palabras están reservadas porque son rutas del servidor o se prestan a confusión (`v1`,
     `health`, `assets`, `admin`, `umami`…); la lista vive en Go (`internal/storefront`). Nula significa que la sucursal
     no tiene página. Archivar una sucursal libera su dirección.
   - Las rutas públicas encuentran la sucursal con una sola función de la base, `open_storefront(slug)`, que devuelve
     solo la empresa y la sucursal (como `open_branch_company`, sesión 1.3.2). Todo lo demás se lee con la empresa
     declarada y RLS normal.
2. **Quién los cambia:** un permiso nuevo, `ManageStorefront` («Página de pedidos»), que tiene el administrador.
   - La marca, que es de la empresa, la cambia quien tiene el permiso **en todas** sus sucursales (como el menú).
   - La dirección de una sucursal la cambia quien tiene el permiso **en esa** sucursal.
   - Rutas: `GET` y `PATCH /v1/storefront` (marca y direcciones de la empresa) y
     `PUT /v1/branches/{branch_id}/storefront` (dirección de una sucursal). La pantalla para cambiarlos en `apps/web`,
     con la vista previa en celular que pide `ux/marca.md`, se hace después (P-091).
3. **La página la arma un solo endpoint público:** `GET /v1/storefronts/{slug}` devuelve el restaurante (nombre, logo
   y color), la sucursal, las otras sucursales con página y el menú público del día, en una sola respuesta y con
   `ETag`. El menú sigue en `GET /v1/branches/{branch_id}/menu` para quien ya tiene el id (la vista previa del editor).
4. **«Prerenderizada» lo resuelve Go, sin Node en el servidor.** La API sirve la página compilada de `apps/pedidos`
   (los archivos de `vite build`, en la carpeta de `UMAMI_PEDIDOS_DIR`). Para cada dirección toma el `index.html` y le
   agrega, con todo escapado:
   - el título y las etiquetas `og:` (nombre del restaurante, descripción e imagen), para la vista previa de WhatsApp;
   - el color del restaurante en `<meta name="theme-color">` (la barra del navegador del celular);
   - la respuesta de `GET /v1/storefronts/{slug}` dentro del HTML, para que la página no espere otra petición.

   La app de React usa esos datos si vienen y, si no (en desarrollo, con Vite), los pide a la API. Si con esto no se
   cumple el presupuesto de 2 s, el siguiente paso es que Go escriba también el encabezado (nombre y logo) en el HTML.
   Dónde corre en producción (la misma API detrás de Caddy) se confirma en la 1.6.1 (P-093).

   **Ajuste del tramo C de la 1.4.1 (2026-12-24):** el color **no** va como variable de CSS, como decía el borrador.
   Decidir si un color se puede usar de fondo o solo como franja es la regla de contraste de `restaurantTheme()`
   (`@umami/ui`), y esa regla vive en un solo lugar: la página la aplica al cargar. Go solo pone `theme-color`, que no
   lleva texto encima. Las páginas HTML (`/`, `/{slug}` y `/assets/…`) no son operaciones de la API: quedan fuera de
   `contracts/openapi.yaml` y de `routeTable` (`contracts/README.md`), y solo se registran si hay `UMAMI_PEDIDOS_DIR`.
5. **El «precio desde» lo calcula el servidor.** `from_price_cents` en cada producto del menú público: el precio de
   uno más bajo entre las combinaciones que se pueden pedir ese día en la sucursal (con su precio propio, los recargos
   de las opciones y sin lo agotado). Es nulo si el producto está agotado o tiene demasiadas combinaciones para
   revisarlas. Lo prueban casos nuevos (`from_price`) en `contracts/examples/pricing/` de los dos negocios, que pasan
   Go y la calculadora de referencia. `@umami/domain` no lo calcula: la pantalla solo lo muestra.
6. **Por ahora la página no se instala como app.** Para instalarla, cada restaurante necesita su propio manifiesto e
   íconos de 192 y 512 px hechos con su logo, y eso depende de poder subir imágenes (P-076, 1.6.1). Queda en P-092.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Marca en la empresa, dirección en la sucursal (elegida)** | Una sola marca por restaurante; cada sucursal comparte su menú; direcciones cortas | Las direcciones compiten en todo Umami («el-faro» lo toma el primero) |
| Dirección de la empresa más la de la sucursal (`/el-faro/norte`) | Las direcciones no compiten entre restaurantes | Más largas; un restaurante de una sucursal pagaría un segmento de más |
| Marca por sucursal | Una sucursal podría verse distinta | Repetir logo y color en cada una; casi nunca cambia |
| **Go agrega etiquetas y datos al `index.html` (elegida)** | Sin otro servidor ni dependencia; WhatsApp ve las etiquetas; la página no espera otra petición | El primer dibujo espera al JavaScript; Go tiene que conocer el `index.html` compilado |
| Prerender al compilar (una página por restaurante) | HTML completo, servido como archivo | Hay que recompilar cada vez que cambia el menú o se agrega un restaurante |
| Servidor de Node con React en el servidor (SSR) | HTML completo con el menú dibujado | Otro proceso en producción y otro lenguaje en el backend (ADR-0002) |
| Go dibuja el menú con `html/template` | HTML completo sin Node | Repite en Go la pantalla de React; dos lugares que se separan con el tiempo |
| **«Precio desde» en el servidor (elegida)** | La pantalla no calcula precios; un solo cálculo, probado con casos | El menú público crece un campo por producto y tarda un poco más en armarse |
| «Precio desde» en `@umami/domain` | Sin cambiar el contrato | La pantalla calcularía precios; habría que mantener el cálculo en dos lenguajes |

## Consecuencias

- **Positivas:** el restaurante comparte un enlace corto con su nombre, su logo y su color; la vista previa de WhatsApp
  funciona; la página trae todo en el primer viaje; la regla «las pantallas no calculan precios» se mantiene.
- **Negativas / costos:**
  - Cambiar la dirección rompe los enlaces que ya se compartieron. No se guardan direcciones viejas para redirigir;
    si hace falta, va en otro ADR.
  - La API sirve también los archivos de `apps/pedidos` y depende de `UMAMI_PEDIDOS_DIR`.
  - Hasta la 1.6.1 el logo vive en otro servidor.
  - Recorrer las combinaciones para el «precio desde» cuesta tiempo en cada menú público; se mide con el benchmark del
    menú (meta: menos de 100 ms).
- **Qué tendríamos que hacer para revertirla:**
  - Para pasar a direcciones por empresa, una columna `companies.slug` y otra ruta pública, sin tocar la marca.
  - Para dibujar el menú en el servidor, cambiar solo cómo se sirve el `index.html`; el contrato y la app no cambian.
