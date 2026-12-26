# Levantar las apps de TypeScript

Cómo ver en el navegador, compilar y revisar las partes de TypeScript del monorepo. El backend y la base de datos van
aparte, en [Levantar y detener servicios](servicios.md).

Hoy hay siete paquetes:

| Paquete | Carpeta | Qué es |
|---|---|---|
| `@umami/config` | `packages/config` | La configuración compartida de TypeScript y ESLint (P-029): los demás heredan de aquí |
| `@umami/ui` | `packages/ui` | El sistema de diseño: tokens, componentes y su vista previa |
| `@umami/api-client` | `packages/api-client` | El cliente de la API y los tipos generados desde `contracts/openapi.yaml` (sesión 1.3.3) |
| `@umami/domain` | `packages/domain` | La lógica sin pantalla: dinero (`formatMoney`, `taxBreakdown`) y la vista previa de precio, probada con los mismos casos que Go (sesión 1.3.3) |
| `@umami/bocetos` | `apps/bocetos` | Los bocetos de las pantallas por rol ([Pantallas por rol](../../ux/pantallas.md)) |
| `@umami/web` | `apps/web` | La app del personal: entrada, empresa y sucursal, y las áreas de cada rol (sesión 1.3.4) |
| `@umami/pedidos` | `apps/pedidos` | La web de pedidos de los clientes: la página de cada sucursal por su dirección pública (sesión 1.4.1, ADR-0029) |

## Antes de la primera vez

Desde la raíz del repositorio, con el entorno de [Instalación](instalacion.md) listo:

```bash
pnpm install                          # dependencias de todos los paquetes
pnpm --filter @umami/ui build         # compila @umami/ui (los bocetos lo usan ya compilado)
```

`pnpm --filter <paquete> <tarea>` corre una tarea solo en ese paquete. Turbo hace lo mismo para todos a la vez y en
orden (primero `@umami/ui`, porque los bocetos dependen de él).

## Ver en el navegador (modo desarrollo)

| Qué | Comando | Dirección |
|---|---|---|
| Vista previa de los componentes, en los tres temas | `pnpm --filter @umami/ui preview` | <http://localhost:5173> |
| Bocetos por rol (galería) | `pnpm --filter @umami/bocetos dev` | <http://localhost:5173> (o 5174 si el otro ya está corriendo) |
| Una sola pantalla de los bocetos, a tamaño real | agrega `#id` a la dirección | por ejemplo `http://localhost:5174/#cocina-comandas` |

- **Detener:** Ctrl+C en la terminal donde corre.
- **Puertos:** Vite usa el 5173; si está ocupado, toma el siguiente libre y lo dice en la terminal
  (`➜ Local: http://localhost:5174/`).
- **Cambios en vivo:** al guardar un archivo del paquete que estás viendo, el navegador se actualiza solo.
- **Si cambias `@umami/ui` mientras ves los bocetos:** los bocetos usan `@umami/ui` compilado; vuelve a correr
  `pnpm --filter @umami/ui build` para ver el cambio.
- Los ids de las pantallas están en `apps/bocetos/src/screens.ts` (`cliente-menu`, `mesero-mesas`, `caja-cobro`…).

## La app del personal (`apps/web`)

Corre en **`https://localhost:5180`** (HTTPS y ese puerto siempre: la cookie de la sesión lleva el prefijo `__Host-`
y la API arma los enlaces de las invitaciones con esa dirección, `UMAMI_WEB_URL`). Las peticiones a `/v1` las pasa
Vite a la API en `http://127.0.0.1:8090`, así que para el navegador la app y la API son el mismo sitio.

**La primera vez**, el certificado (detalle en [Instalación](instalacion.md)):

```bash
brew install mkcert && mkcert -install     # pide tu contraseña una vez
scripts/servicios/certificado-web.sh       # deja apps/web/.certs/ (no se sube a git)
```

**Cada vez**, en dos terminales:

```bash
scripts/servicios/levantar.sh              # PostgreSQL y la API (aplica las migraciones pendientes)
pnpm --filter @umami/web dev               # https://localhost:5180
```

Para entrar necesitas una persona con contraseña: los datos ficticios (`scripts/servicios/datos-ficticios.sh`) imprimen
los correos de su corrida; la contraseña es «mariscos de la costa 2026» ([Datos ficticios](datos-ficticios.md)).

| Qué | Dirección |
|---|---|
| Entrar | `/entrar` |
| Elegir empresa o sucursal | `/empresa`, `/sucursal` (solo si trabajas en varias) |
| La portada de una sucursal y sus áreas | `/s/<id>`, `/s/<id>/admin`, `/caja`, `/mesas`, `/cocina`, `/reparto` |
| El menú de la empresa, un producto, uno nuevo y el historial | `/s/<id>/admin/menu`, `…/menu/<producto>`, `…/menu/nuevo`, `…/menu/historial` |
| Las estaciones de la sucursal | `/s/<id>/admin/estaciones` |
| La tablet: emparejar, «¿Quién eres?» y el PIN | `/tablet` |
| Cambiar el PIN (obligatorio si es temporal) | `/tablet/cambiar-pin` |
| Aceptar una invitación | `/invitacion#umi_…` (el enlace que da la API) |

### Probar la tablet y las invitaciones

Todavía no hay pantallas para registrar una tablet ni para invitar, así que
el código y el enlace se piden a la API (P-082). La forma más corta es la consola del navegador, porque va con tu sesión y pasa
la protección contra CSRF:

1. Entra en `https://localhost:5180/entrar` con la administradora de los datos ficticios y copia el id de la sucursal
   de la dirección (`/s/<id>`).
2. Abre la consola (Cmd+Opt+K en Firefox) y pide lo que vas a probar:

   ```js
   const branch = '<id de la sucursal>';
   const post = (path, body) =>
     fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
       .then((r) => r.json());
   // Una tablet: la respuesta trae pairing_code (sirve 10 minutos, una vez).
   await post(`/v1/branches/${branch}/devices`, { name: 'Tablet de prueba', kind: 'tablet' });
   // Una invitación: la respuesta trae invite_url (sirve 7 días, una vez).
   await post(`/v1/branches/${branch}/invitations`, { email: 'nueva@umami.example', name: 'Nueva', roles: ['MES'] });
   ```

3. **La tablet:** abre `/tablet` en una ventana privada (para no mezclar tu sesión), escribe el código y elige a
   alguien. Mario tiene el PIN temporal `5937`, así que te lleva a cambiarlo; Lupe ya tiene `602815`
   ([Datos ficticios](datos-ficticios.md), escena `devices`).
4. **La invitación:** abre el `invite_url` en otra ventana privada: con un correo nuevo verás «Crear mi contraseña»;
   con el de alguien que ya tiene cuenta, «Ya tengo cuenta».

Para dejar de usar la ventana como tablet, cierra la ventana privada: la cookie del dispositivo se va con ella.

### Probar el editor del menú

Con la escena `catalogo` de los datos ficticios, La Ola ya tiene el menú de El Machín (9 secciones y 16 productos).
Ana es administradora en Centro y en Playa, así que puede editar el menú de la empresa:

1. Entra con Ana y abre **Administración → Menú** (`/s/<id>/admin/menu`).
2. Abre el ceviche, cambia un precio de la tabla y mira «Así lo ve el cliente»: el precio cambia al elegir esa
   combinación.
3. Toca «Guardar cambios», lee el resumen («1 precio cambia») y confirma con «Guardar y publicar».
4. Comprueba que la API lo devuelve: en la consola del navegador,
   `await (await fetch('/v1/branches/<id>/menu')).json()` trae el menú público de la sucursal con el precio nuevo. Es
   el criterio de terminado de la 1.3.5.
5. Para ver un conflicto, abre el mismo producto en dos pestañas, guarda en una y luego en la otra: la segunda pide
   «Volver a abrir».
6. En **Historial del menú** (`…/menu/historial`), restaura la versión de antes del cambio: queda como una versión
   nueva.

Carla (solo `CAJ`) no entra a la administración. El aviso «El menú es de toda la empresa» sale para quien es `ADM` en
una sucursal y no en otra; nadie de los datos ficticios está así (lo cubre `areas/admin/menu.test.tsx`). Las
estaciones solo piden ser `ADM` de esa sucursal.

Las áreas que no son la administración todavía muestran en qué sesión llegan sus pantallas; las guardas ya deciden quién entra a cada una
(`apps/web/src/access.ts`). `pnpm --filter @umami/web build` deja lo compilado en `apps/web/dist/` (cada área en su
propio archivo) y `pnpm --filter @umami/web preview` lo sirve en la misma dirección, con el service worker de la PWA.

## La web de pedidos (`apps/pedidos`)

Corre en **`https://localhost:5181`**, con el mismo certificado de mkcert que `apps/web`
(`scripts/servicios/certificado-web.sh` lo deja en las dos carpetas `.certs/`; si ya lo tenías de la 1.3.4, córrelo
otra vez para que llegue la copia de `apps/pedidos`). Como `apps/web`, pasa `/v1` a la API, así que necesita
`scripts/servicios/levantar.sh` en otra terminal.

```bash
pnpm --filter @umami/pedidos dev           # https://localhost:5181
scripts/servicios/datos-ficticios.sh       # o solo: go run ./backend/cmd/sampledata --only catalogo,pedidos
```

La escena `pedidos` imprime la dirección de cada sucursal (`la-ola-centro-<corrida>`, `la-ola-playa-<corrida>`,
`el-faro-<corrida>`); ábrela en `https://localhost:5181/<dirección>`. Con la escena `catalogo`, La Ola trae el menú de
El Machín con su «desde $X»; El Faro no tiene menú. En el celular, abre la misma dirección con la IP de tu computadora
solo si el celular confía en tu autoridad de mkcert (si no, el navegador advierte del certificado).

Lo que hace la página (ADR-0029):

- El nombre del restaurante va primero, el logo es de adorno y Umami solo aparece en el pie («Pedidos con Umami»).
- El color del restaurante llena el encabezado solo si se lee; si tiene poco contraste, queda como una franja arriba
  (`restaurantTheme` de `@umami/ui`, [Sistema de diseño](../../ux/sistema-diseno.md)).
- Cada producto muestra el precio que calculó el servidor: «Desde $150.00», «$45.00» si solo tiene un precio, o
  «Agotado por hoy».
- Usa siempre el tema claro (los logos suelen venir sobre fondo blanco).
- Al tocar un producto se abre su hoja (`/<dirección>?producto=<id>`): presentación, preguntas con su regla, nota,
  cantidad y «Agregar al pedido · $X» con el precio de `@umami/domain` (CU-042). Lo agregado se guarda en el
  dispositivo desde la 1.4.4 (ADR-0031): para empezar de cero, borra `umami.pedido.…` y `umami.envio.…` en el
  almacenamiento local del navegador. Para enviar un pedido, la sucursal necesita horarios: los ponen la escena `ordenes`
  y la semilla con `--ordering`. Para revisarla, en las pruebas del menú de El Machín están el aguachile, el ceviche,
  la michelada y los productos simples; el combo taquero está en la taquería.
- A domicilio, el cliente marca su punto en un mapa y ve el costo del envío (CU-044, ADR-0032). Para verlo, la sucursal
  necesita ubicación y tarifario: los ponen la escena `envios` y la semilla con `--delivery`. El mapa sale de internet
  (OpenFreeMap) y pide WebGL2; sin él, el pedido sigue con el envío por confirmar. Los domicilios que el cliente pide
  recordar están en `umami.domicilios`.
- Al enviar, la confirmación enseña el folio, lo que se pidió, la cuenta para transferir y el botón de WhatsApp, y «Seguir mi
  pedido» abre `/seguimiento/<enlace>` (CU-003, ADR-0033). La cuenta y el WhatsApp los pone la escena `seguimiento`; sin ellos, la
  página dice que el restaurante manda los datos y no hay botón.
- **Para ver el reintento automático:** en las herramientas del navegador, pon la red en «Sin conexión», envía un pedido y vuelve a
  conectarla: llega solo.
- **La conexión en vivo del seguimiento** (ADR-0034) se ve en las herramientas del navegador, en Red, con el filtro «WS»: al abrirla
  llega `hello` y luego un latido cada 25 segundos. Vite la pasa a la API igual que lo demás. Sin ella, la página pregunta cada
  15 segundos.
- **Para ver los demás estados,** abre los enlaces que imprime la escena `estados` de los datos ficticios (`GET /v1/tracking/umr_…`: el
  enlace es `/seguimiento/umr_…`): uno rechazado con su motivo, uno entregado y uno cancelado. Mientras no haya panel (1.5.3), un pedido se
  avanza con la API. No cambies la orden a mano en la base: no deja evento, y la página no se entera sola.
- Para usar otro proveedor de mapas, pon la dirección de su estilo en `VITE_MAP_STYLE_URL` en el `.env` de la raíz y vuelve
  a compilar (o reinicia `dev`): Vite la lee al compilar y queda a la vista en el navegador, así que no lleva llaves secretas.
- «Usar mi ubicación actual» solo sale con HTTPS (o en `localhost`): sin él, el navegador no da la ubicación. Con
  `http://<IP>:8090` queda marcarla en el mapa.

Con `UMAMI_PEDIDOS_DIR=apps/pedidos/dist` en `.env`, la API sirve lo compilado en `http://localhost:8090/<dirección>`,
como en producción: con el título, las etiquetas para WhatsApp, el color en `theme-color` y los datos de la página
dentro del HTML, así que no espera otra petición (ADR-0029 §4; cómo probarlo en
[Servicios](servicios.md)). Después de cambiar `apps/pedidos`, vuelve a compilar y reinicia la API: lee `index.html`
una sola vez al arrancar. En desarrollo, con Vite, la página pide los datos a la API. En la imagen de Docker todavía no
está (P-093). Sin service worker: todavía no se instala como app (P-092).

**Si cambias `StorefrontPage`** (lo que se ve de la página), cambia también la primera vista que escribe Go
(`backend/internal/httpapi/storefront_page.tmpl`): la API manda el menú ya escrito en HTML para que se vea antes del
JavaScript, y React lo reemplaza con lo suyo. `src/prerender.test.tsx` falla si las dos no son la misma página. Después
de cambiar la plantilla: `go test ./backend/internal/httpapi -update` (rehace `contracts/fixtures/pages/*.html`) y
`pnpm --filter @umami/pedidos test`.

Las pruebas (`pnpm --filter @umami/pedidos test`) usan respuestas **reales** del servidor guardadas en
`contracts/fixtures/responses/`: la taquería (`get-storefront-page-200`) y El Machín
(`get-storefront-page-el-machin-200`, con un amarillo de poco contraste y un producto agotado). Si cambia la
respuesta, se regeneran con `go test ./backend/internal/httpapi -update`.

## Compilar y ver lo compilado

```bash
pnpm --filter @umami/ui build              # dist/ (JS + tipos) y la vista previa en dist/preview/
pnpm --filter @umami/bocetos build         # revisa tipos y compila a apps/bocetos/dist/
pnpm --filter @umami/bocetos preview       # sirve lo compilado en http://localhost:4173
```

## Revisar antes de un commit

Lo mismo que corre el CI (ver [Ramas, commits y versiones](../flujo/ramas-y-commits.md)):

```bash
pnpm turbo run lint test build    # todos los paquetes: ESLint, tipos, contraste, pruebas y compilación
pnpm format:check                 # formato con Prettier (pnpm format lo corrige)
```

`pnpm --filter @umami/ui lint` incluye la revisión de contraste de los colores (`scripts/contrast.mjs`) y que los
archivos generados desde `tokens.css` estén al día (`scripts/tokens.mjs --check`). `pnpm --filter @umami/api-client
lint` incluye que los tipos generados estén al día con el contrato (`scripts/generate.mjs --check`): si cambias
`contracts/openapi.yaml`, corre `pnpm --filter @umami/api-client generate`.

## Tareas de mantenimiento

| Cuándo | Comando | Qué hace |
|---|---|---|
| Cambiaste `packages/ui/src/styles/tokens.css` | `pnpm --filter @umami/ui tokens` | Regenera `theme.css`, `tailwind-theme.css`, `tokens.ts` y el `tokens.json` del Design System |
| Cambiaste un componente y lo publicarás en el Design System | `pnpm --filter @umami/ui design-system` | Arma el bundle en `packages/ui/dist/design-system/` |
| Cambiaste el isotipo o los colores de fondo | `pnpm --filter @umami/web iconos` | Rehace los íconos de la PWA en `apps/web/public/icons/` (necesita Firefox y `@umami/ui` compilado) |
| Cambiaste un boceto | `pnpm --filter @umami/bocetos capturas` | Rehace las capturas de `docs/src/ux/bocetos/` (necesita Firefox) |
| Vas a publicar los bocetos como artifact | `pnpm --filter @umami/bocetos build` y luego `pnpm --filter @umami/bocetos single-file` | Junta todo en `apps/bocetos/dist/bocetos.html` |

**Orden importa en la última fila:** `build` vacía `dist/`, así que `single-file` va siempre después.

## Si algo falla

| Síntoma | Causa probable | Qué hacer |
|---|---|---|
| `Cannot find module '@umami/ui'` en los bocetos | `@umami/ui` no está compilado | `pnpm --filter @umami/ui build` |
| El paquete compila pero los colores salen mal o un panel claro se ve oscuro | Falta `build.cssTarget` en el `vite.config.ts` de la app | Ver ADR-0020 y `packages/ui/README.md` |
| `pnpm install` rechaza un paquete «within the minimumReleaseAge cutoff» | La versión salió hace menos de un día | Usa la versión anterior; no agregues excepciones (ADR-0020) |
| `capturas` dice «No encontré Firefox» | Firefox no está en `/Applications` | `FIREFOX=/ruta/a/firefox pnpm --filter @umami/bocetos capturas` |
| `pnpm --filter @umami/web dev` dice «Falta el certificado HTTPS de desarrollo» | No has generado el certificado | `mkcert -install` y `scripts/servicios/certificado-web.sh` |
| `pnpm --filter @umami/pedidos dev` dice «Falta el certificado HTTPS de desarrollo en apps/pedidos/.certs/» | El certificado es de antes de la 1.4.1 (solo estaba en `apps/web`) | `scripts/servicios/certificado-web.sh` otra vez |
| La API no arranca: «la web de pedidos no tiene index.html» | `UMAMI_PEDIDOS_DIR` apunta a una carpeta sin compilar (o la ruta no es desde la raíz del repositorio) | `pnpm --filter @umami/pedidos build`, o deja `UMAMI_PEDIDOS_DIR=` vacía |
| La web de pedidos dice «No encontramos esta página» | La dirección no existe en tu base (cada corrida de los datos ficticios tiene las suyas) | Copia la dirección del reporte de la escena `pedidos` |
| «No pudimos mostrar el mapa» | Sin internet, un bloqueador que corta `tiles.openfreemap.org`, un navegador sin WebGL2 o un `VITE_MAP_STYLE_URL` equivocado | Mira la consola del navegador; deja `VITE_MAP_STYLE_URL=` vacía y vuelve a compilar. El pedido se puede enviar sin mapa |
| «Port 5180 is already in use» | Quedó otro Vite de `apps/web` abierto | `lsof -nP -iTCP:5180 -sTCP:LISTEN` para ver cuál es; ciérralo con Ctrl+C en su terminal |
| La app dice «Algo salió mal» al abrir | La API no está corriendo (el proxy responde 502) | `scripts/servicios/levantar.sh` en otra terminal |
| Entras y vuelves a la pantalla de entrada | El navegador descartó la cookie: abriste `http://` en vez de `https://`, o el certificado no es de confianza | Usa `https://localhost:5180`; si el navegador advierte del certificado, corre `mkcert -install` |
| El puerto 5173 está ocupado por algo viejo | Quedó un servidor de Vite abierto | Ciérralo con Ctrl+C en su terminal, o `lsof -nP -iTCP:5173 -sTCP:LISTEN` para ver cuál es |
