# ADR-0027: La base de `apps/web`: HTTPS en desarrollo, mismo origen, rutas y guardas, PWA y tablet

- **Estado:** Aceptado
- **Fecha:** 2026-12-23 (sesión 1.3.4)

## Contexto

La sesión 1.3.4 crea `apps/web`, la app del personal (ADR-0007). Ya estaban decididos React, Vite, TanStack Router y
TanStack Query (ADR-0007), el sistema de diseño (ADR-0010), el cliente generado del contrato (ADR-0024) y la
autenticación (ADR-0026). Faltaba decidir cómo encajan en la app:

- **La cookie de la sesión lleva el prefijo `__Host-`** y `Secure` (ADR-0026 §7): el navegador solo la guarda y la
  manda por HTTPS, y además la API protege contra CSRF comparando `Origin` y `Sec-Fetch-Site` (ADR-0026 §8). En
  desarrollo la API corre por `http://127.0.0.1:8090`.
- **El service worker** de una PWA solo se registra con un certificado en el que el navegador confía.
- **Las rutas tienen que respetar los roles** («Terminada cuando» de la 1.3.4) sin duplicar las reglas de permisos, que
  viven en Go (`identity.Permission`).
- **Una tablet compartida** entra con PIN (ADR-0026 §5), no con correo.
- **La invitación** llega como `<UMAMI_WEB_URL>/invitacion#<token>` (ADR-0026, «Cómo quedó en la sesión 1.3.4»).

## Decisión

1. **HTTPS también en desarrollo, con `mkcert`.** `apps/web` corre siempre en `https://localhost:5180` (puerto fijo:
   es el `UMAMI_WEB_URL` de desarrollo). `scripts/servicios/certificado-web.sh` (y `.ps1`) genera el certificado en
   `apps/web/.certs/`, que no se sube a git. Si falta, Vite se detiene con el comando que hay que correr. `mkcert` es
   una herramienta de la computadora, no una dependencia de npm (`instalacion.md`).
2. **Mismo origen: Vite pasa `/v1` a la API.** Para el navegador, la app y la API son `https://localhost:5180`. La
   cookie `SameSite=Strict` viaja sola y la protección contra CSRF de la API deja pasar las peticiones de la app sin
   cambiar Go (el proxy conserva `Host`). En producción, Caddy hace lo mismo (1.6.1). El cliente se crea con
   `baseUrl: ''`.
3. **Rutas escritas en código, con la sucursal en la dirección.** `createRoute` en `apps/web/src/router.tsx` (sin el
   complemento de rutas por archivos). Las pantallas de una sucursal viven en `/s/<branchId>/…`; cada área
   (administración, caja, mesas, cocina y reparto) se carga bajo demanda.
4. **Guardas puras que repiten las decisiones de la API, sin reemplazarlas.** `apps/web/src/access.ts`
   (`canEnter`, `landing`) revisa en el mismo orden que la API: sesión, PIN temporal, empresa, sucursal y rol del
   área. Corren en `beforeLoad`, antes de descargar el código del área. Una sucursal donde la persona no trabaja es
   «no encontrada» (como el `404` de la API); sin el rol, «No tienes acceso a esta área» dentro de su sucursal. Las
   guardas solo evitan mostrar lo que no sirve: lo que protege los datos es la API.
5. **El administrador (`ADM`) entra a todas las áreas.** Supervisa la operación y cubre a quien falte; lo que puede
   hacer dentro lo sigue decidiendo cada ruta de la API con sus permisos. Cocina y barra comparten área (la pantalla
   filtra por estación).
6. **La sesión vive en la caché de TanStack Query**, con la llave `['session']`, y nunca en `localStorage`. Las guardas
   la leen con `queryClient.query` (como mucho 30 s de antigüedad: los roles se leen frescos en la API, ADR-0026 §1).
   Entrar, elegir empresa, aceptar una invitación o cambiar el PIN guardan ahí la sesión que respondió la API; salir
   borra toda la caché.
7. **La tablet es una ruta de la misma app (`/tablet`)**, no otra app. La app pregunta `GET /v1/device`: un navegador
   emparejado, sin sesión, va a «¿Quién eres?»; cualquier otro, a `/entrar`. En una sesión de PIN, «Salir» se llama
   «Cambiar de usuario» y regresa a la lista del personal. El PIN temporal lleva a `/tablet/cambiar-pin` antes que a
   cualquier otra pantalla. El teclado es un componente de `@umami/ui` (`PinPad`): puntos en lugar de números y teclas
   de 64 px.
8. **La invitación se lee del fragmento.** `/invitacion` toma el token de `location.hash` (que el navegador no manda al
   servidor web ni en `Referer`), revisa su forma antes de preguntar a la API y, al aceptar, reemplaza la entrada del
   historial para no dejar el enlace atrás. Ofrece los dos caminos («primera vez» y «ya tengo cuenta») porque la API no
   dice si el correo existe.
9. **PWA escrita a mano, sin `vite-plugin-pwa`.** El manifiesto lo arma un complemento de `vite.config.ts` con los
   colores de `@umami/ui/tokens` (nada copiado a mano); los íconos salen del isotipo con
   `pnpm --filter @umami/web iconos` (Firefox sin ventana); el service worker (`public/sw.js`) no intercepta ni guarda
   nada: qué funciona sin conexión es la decisión 3.6.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **`mkcert` (elegida)** | El navegador confía sin advertencias; el service worker se registra; ninguna dependencia de npm | Se instala una vez por computadora (`mkcert -install` pide la contraseña) |
| `@vitejs/plugin-basic-ssl` | Nada que instalar | El navegador advierte cada vez; con un certificado que no es de confianza el service worker no se registra |
| HTTP en desarrollo y cookie sin `__Host-` | Más simple | El desarrollo ya no se parecería a producción; un error de cookies aparecería hasta el VPS |
| **Proxy de `/v1` (elegida)** | Mismo origen, como en producción; sin CORS ni cambios en la protección contra CSRF | La API se ve detrás de Vite (los registros ven a `127.0.0.1`) |
| CORS con la API en otro origen | Sin proxy | `SameSite=Strict` no viajaría entre puertos de forma confiable; habría que abrir CORS con credenciales en Go |
| **Rutas en código (elegida)** | El árbol se lee en un archivo; sin complemento ni código generado | Más texto que las rutas por archivos cuando haya muchas pantallas (se revisa en la 1.3.5) |
| Rutas por archivos (`@tanstack/router-plugin`) | Divide el código solo | Otra dependencia y un archivo generado (`routeTree.gen.ts`) que mantener |
| **Guardas puras en el cliente (elegida)** | Se prueban con una tabla; el código del área no se descarga si no sirve | Repiten la tabla de roles de las áreas (no los permisos): si difiere, la API responde `403` |
| Pedir los permisos a la API en cada pantalla | Una sola fuente | Una petición más por navegación y nada que mostrar mientras llega |
| **Tablet dentro de `apps/web` (elegida)** | Una sola app que instalar y mantener; el escritorio la envuelve igual | La app tiene que distinguir un navegador emparejado |
| Una app aparte para la tablet | Separación total | Duplicaría el marco, las guardas y las áreas |
| **PWA a mano (elegida)** | Sin dependencias; basta para instalarla | Cuando llegue el modo sin conexión habrá que escribir el service worker de verdad (3.6) |
| `vite-plugin-pwa` 2.0 con Workbox | Precaché y actualizaciones resueltas | Trae una estrategia de caché antes de decidir qué funciona sin conexión |

## Consecuencias

- **Positivas:** el desarrollo usa las mismas cookies, el mismo origen y la misma protección contra CSRF que
  producción; las guardas se prueban con una tabla de rol por área y con el router completo sobre una API falsa; la tablet y la invitación usan la misma sesión, la
  misma caché y los mismos componentes que el resto de la app.
- **Negativas / costos:** cada computadora necesita `mkcert` y el certificado antes de `pnpm --filter @umami/web dev`;
  para probar en una tablet real de la red local, la tablet tiene que confiar en la autoridad de `mkcert` y Vite
  escuchar fuera de `localhost` (P-081); la tabla de roles por área (`areas` en `access.ts`) es una segunda lista que
  hay que mantener junto a `identity.Permission`.
- **Qué tendríamos que hacer para revertirla:** cambiar `mkcert` por `@vitejs/plugin-basic-ssl` es una línea en
  `vite.config.ts`; quitar el proxy exige CORS con credenciales en la API y otra forma de proteger contra CSRF; pasar a
  rutas por archivos es mover cada `createRoute` a su archivo.

## Versiones

TanStack Router **1.171.0** (la 1.172.1 salió el mismo día y pnpm la rechazó por su antigüedad mínima: se usó la
anterior, sin excepciones), TanStack Query **5.108.9**, mkcert **1.4.4**. El resto, en
[Versiones del stack](../desarrollo/entorno/stack.md).
