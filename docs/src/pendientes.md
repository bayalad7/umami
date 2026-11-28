# Pendientes

Registro vivo de **todo lo que quedó abierto**, con lo necesario para retomarlo sin depender de la memoria de una
conversación. Lo actualiza `/cerrar-sesion` al final de cada sesión y lo lee `/iniciar-sesion` al empezar.

Reglas:

- Cada pendiente tiene un id `P-NNN` que **no se reutiliza**. Nunca se borra: al resolverse pasa a «Cerrados» con
  la fecha y cómo se resolvió.
- Lo que no se puede hacer antes de cierta sesión pasa a «Agendados», **solo si** ya está escrito en el prompt de
  esa sesión. Agendado no es hecho.
- La bitácora solo cita los ids; el detalle vive aquí.
- Nada de datos personales de clientes: si hace falta, se apunta a `docs/datos/` (fuera de git).
- **Quién:** «Benjamín» (algo que solo tú puedes conseguir o decidir), «Claude» (trabajo de una sesión) o
  «Decisión» (hay que elegir antes de seguir).
- **Cuándo:** la sesión de `prompts.md` antes de la cual tiene que estar resuelto, o «cuando se pueda».

## Abiertos

| Id | Quién | Cuándo | Qué falta | Por qué importa | Cómo retomarlo | Origen |
|---|---|---|---|---|---|---|
| P-004 | Benjamín | 3.3.1 y 3.5.1 | Cuentas de El Machín en Rappi, Uber Eats y DiDi Food (y si ya tiene integración); cuentas de desarrollador de Apple y Google | Sin acceso no se puede integrar ni publicar | Reunir los datos de acceso en `docs/datos/` (no en git) | 2026-11-27 · arranque |
| P-005 | Benjamín | 3.1.1 | Constancia de situación fiscal, régimen y certificados CSD de la empresa que factura | Necesarios para timbrar CFDI | Guardar en `docs/datos/fiscal/` (fuera de git); nunca en el repo | 2026-11-27 · arranque |
| P-006 | Benjamín | 1.6.1 | Dominio para Umami y para la web de pedidos de El Machín; acceso SSH al VPS | Producción y HTTPS | El nombre comercial está en P-030; para la 1.6.1 basta un dominio de El Machín o uno técnico; anotar el dominio elegido en `CLAUDE.md` | 2026-11-27 · arranque |
| P-007 | Benjamín | 1.5.4 | Aviso de privacidad y términos de uso para la web de pedidos (revisados por un abogado) | Se guardan teléfonos y domicilios de clientes (LFPDPPP) | Claude prepara un borrador en 1.5.4; Benjamín lo revisa con un abogado | 2026-11-27 · arranque |
| P-008 | Benjamín | 2.5.1 | Modelo y conexión (red o USB) de las impresoras térmicas y del cajón de El Machín | Define la estrategia de impresión | Fotos de la etiqueta de cada equipo en `docs/datos/hardware/` | 2026-11-27 · arranque |
| P-010 | Claude | 1.1.1 | Comprobar con la versión fijada de sqlc que entiende las consultas del esquema en PostgreSQL 19 (no se confirmó soporte de sintaxis exclusiva de la 19) | Si no la entiende hay que escribir esa consulta a mano con pgx | Probar `sqlc generate` con la primera migración; anotar el resultado en el ADR-0003 | 2026-11-27 · 0.1.1 |
| P-011 | Claude | 1.3.3 | Elegir la librería de UUIDv7 para TypeScript (ADR-0013) y registrar la versión | Los clientes generan ids para las escrituras idempotentes | `/buscador` si hace falta; nota o ADR corto en ADR-0013 | 2026-11-27 · 0.1.1 |
| P-012 | Claude | 2.6.2 | Fijar la versión exacta de River (sigue en 0.x) la primera vez que se use y leer su CHANGELOG | Puede romper compatibilidad entre versiones menores | Anotar versión y fuente en ADR-0017 | 2026-11-27 · 0.1.1 |
| P-015 | Benjamín | cuando se pueda | Instalar el comando `code` de VS Code en la terminal | Abrir el proyecto con `code .` y que las extensiones recomendadas se ofrezcan | VS Code → Paleta de comandos → «Shell Command: Install 'code' command in PATH»; luego pasar a «Cerrados» | 2026-11-27 · 0.1.2 |
| P-016 | Claude | cuando se pueda (antes de usar Umami en otra computadora o sistema) | Probar los pasos de Windows (winget, nvm-windows, zip de mdBook) y de Linux de `instalacion.md`: se escribieron sin ejecutarlos y los identificadores de winget y el nombre del zip de mdBook no están verificados | Una guía que falla en la computadora nueva hace perder una tarde | En una máquina con ese sistema, seguir la guía tal cual y corregirla; si no hay máquina, verificar los identificadores en los sitios oficiales | 2026-11-27 · 0.1.2 |
| P-017 | Claude | cuando se pueda (antes de usar Umami en Windows) | Probar `levantar.ps1` y `detener.ps1` en Windows y la tarea «Levantar servicios» dentro de VS Code (no se ejecutaron en la sesión 0.1.3: no hay Windows aquí y VS Code no se abrió) | Un script que falla el primer día en otra computadora quita tiempo | En Windows: `powershell -ExecutionPolicy Bypass -File scripts\servicios\levantar.ps1`; en VS Code: Cmd+Shift+B y revisar que la tarea pase a «lista» al ver «servidor escuchando». Cerrar junto con P-016 | 2026-11-27 · 0.1.3 |
| P-021 | Decisión | 1.6.5 (antes de publicar v0.1.0) | Decidir si se agrega una regla de GitHub (*ruleset*) a `main` que solo bloquee el push forzado y el borrado de la rama, sin exigir pull requests | Hoy `main` no está protegida: un push directo o forzado por error no lo impide GitHub (solo la regla de `CLAUDE.md`, `--ff-only` y `release.yml`) | Pedir «propón la regla para main de P-021»; se crea con `gh api` o en Settings → Rules; si se acepta, anotarlo en el ADR-0014 | 2026-11-27 · conversación después de 0.1.4 |
| P-023 | Claude | 0.3.2 | Convertir en casos de uso y reglas de estado las situaciones 1 a 7 de `ux/referentes.md` §Casos borde (tiempo por comanda, agregados, cancelado distinto de retrasado, tiempos del servicio, umbrales de fábrica, tinta por estado, pago dividido cancelado) | Son los errores que cometen los sistemas de referencia; si no se escriben en los estados, se repiten | Al escribir las máquinas de estado y los `CU-NNN` de comanda, cancelación y cobro, citar cada situación y marcarla como cubierta | 2026-11-27 · revisión de 0.2.1 |
| P-024 | Claude | 1.4.1 | Convertir en casos de uso las situaciones 8 a 10 de `ux/referentes.md` §Casos borde (color del restaurante con poco contraste, logo horizontal, cuadrado o ausente, recibos sin publicidad) | Son las reglas de marca blanca de `ux/marca.md` | Al escribir los `CU-NNN` de la web de pedidos, citar cada situación y marcarla como cubierta | 2026-11-27 · revisión de 0.2.1 |
| P-027 | Claude | cuando typescript-eslint soporte TypeScript 7 | Migrar `@umami/ui` (y los paquetes siguientes) de TypeScript 6.0.3 a la 7 | La 7 compila varias veces más rápido; hoy typescript-eslint 8.74 solo soporta hasta la 6.0 (ADR-0020) | Revisar `npm view typescript-eslint peerDependencies`; si incluye la 7, cambiar la versión en `packages/ui/package.json` y correr `pnpm turbo run lint test build` | 2026-11-27 · 0.2.4 |
| P-028 | Claude | 1.3.1 | Pasar a `@umami/ui` las piezas que hoy viven en `apps/bocetos/src/kit.tsx`: campo de texto con error, opción elegible (`Choice`), contador (`Stepper`), tarjeta (`Card`), barra inferior fija y renglón de importe (`SumRow`) y mosaico de platillo (`DishTile`), sobre React Aria, con pruebas y su ficha en el Design System | Las apps de la fase 1 las necesitan; en los bocetos son solo presentación y sin accesibilidad completa | Tomar `kit.tsx` como punto de partida; agregar cada pieza siguiendo «Agregar un componente» de `packages/ui/README.md` | 2026-11-27 · 0.2.5 |
| P-029 | Claude | 1.3.1 | Sacar la configuración compartida de TypeScript y ESLint a un paquete (`packages/config`: `tsconfig.base.json` y la configuración de ESLint) del que extiendan `packages/ui`, `apps/bocetos` y las apps nuevas | Hoy está copiada en dos paquetes; en la 1.3 serían cuatro, y una copia olvidada deja a un paquete con reglas más flojas sin que se note | Crear `packages/config`, hacer que cada `tsconfig.json` use `extends` y cada `eslint.config.js` importe la base; correr `pnpm turbo run lint test build` | 2026-11-28 · revisión de 0.2.5 |
| P-030 | Benjamín | antes de la fase 4 (venta como SaaS) | Consultar a un especialista en propiedad industrial sobre el nombre comercial: UMMAMI (exp. 1380382, clase 42) bloquea «UMAMI» para software; evaluar si está en uso (cancelación por falta de uso), un nombre compuesto o uno nuevo | Sin marca registrable no se puede vender ni anunciar Umami como producto; si el nombre cambia, se rehacen el logotipo y los textos de marca | Llevar al especialista la tabla de `ux/marca.md` §Resultado y los enlaces de MARCia; anotar su opinión y la decisión en `ux/marca.md` | 2026-11-28 · 0.2.2 (logotipo) |

## Agendados

| Id | Sesión | Qué |
|---|---|---|
| P-020 | 1.6.5 | Comprobar la visibilidad del paquete `ghcr.io/bayalad7/umami/api` tras publicar `v0.1.0` (puede quedar privado aunque el repositorio sea público) y probar `release.yml` por primera vez (escrito en el prompt de 1.6.5) |
| P-014 | 1.1.1 | Roles `umami_owner` y `umami_app`, `ENABLE` + `FORCE ROW LEVEL SECURITY` y falla cerrada sin empresa (ADR-0011; escrito en el prompt de 1.1.1) |

## Cerrados

| Id | Fecha | Cómo se resolvió |
|---|---|---|
| P-025 | 2026-11-28 | Logotipo horizontal (principal) y apilado (secundario) elegidos por Benjamín en la 0.2.2; SVG en `packages/ui/src/brand/` generados por `scripts/logotipo.py`; `<Logo variant>` con pruebas; PNG del ícono de app en 180, 192 y 512 px; Design System actualizado |
| P-003 | 2026-11-28 | Benjamín hizo la búsqueda en MARCia: conflicto en clase 42 (UMMAMI, registrada, cubre diseño y desarrollo de software) y riesgo en la 9 y la 35. Decisión: «Umami» como nombre interno; el nombre comercial se decide antes de la fase 4 con un especialista (P-030). Detalle en `ux/marca.md` §Resultado |
| P-026 | 2026-11-27 | Sesión 0.2.4: `contrast.mjs` y `tokens.mjs --check` corren dentro de `pnpm lint` (y en el CI); `src/tokens.ts` con colores en hexadecimal por tema para Expo; el generador del Design System vive en el repo (`scripts/tokens.mjs` escribe `design-system/project/tokens.json`; `scripts/design-system.mjs` arma el bundle) |
| P-018 | 2026-11-27 | Sesión 0.2.4: ESLint 10 con typescript-eslint `strictTypeChecked` y `react-hooks` en `packages/ui/eslint.config.js`; `prettier-plugin-tailwindcss` 0.8.1 en `.prettierrc.json` (también ordena clases dentro de `cx(...)`). Sin `jsx-a11y` (no soporta ESLint 10; ADR-0020) |
| P-022 | 2026-11-27 | Sesión 0.2.3: se revisaron en un navegador los sitios de Soft Restaurant (`#ED6C20` con morado), Parrot (rojo coral `#FC4747`), Poster (negro y azul; sí vende en México), Toast (naranja) y Loyverse; `ux/referentes.md` corregido. Quedan sin verificar, sin efecto en la paleta: el «Powered by» de las webs de pedidos (requiere la página de un restaurante real) y las reseñas de Capterra y G2 (bloquean la consulta) |
| P-001 | 2026-11-27 | Sesión 0.1.1: los 17 ADR pasaron a Aceptado con seis correcciones (RLS forzado, `coder/websocket`, Wails v3 estable, `uuid.NewV7()`, PostgreSQL sin contraseña en local, tabla de versiones) |
| P-019 | 2026-11-27 | *Dependabot alerts* activadas con `gh api` en la sesión 0.1.4 (solo alertas, sin *security updates*; ADR-0014) |
| P-013 | 2026-11-27 | `ci.yml` y `release.yml` con permisos mínimos, `pull_request` (nunca `pull_request_target`), sin secretos en archivos y acción de terceros fijada por SHA; CI en verde con `actionlint` y con la ejecución real de GitHub |
| P-009 | 2026-11-27 | *Secret scanning* y *push protection* quedaron activos en `bayalad7/umami` (comprobado con `gh api` en la sesión 0.1.3) |
| P-002 | 2026-11-27 | El proyecto en Laravel se renombró a `bayalad7/umami-antiguo` (privado) y Umami se subió a `bayalad7/umami` con `main` y `develop`, igual que cargo-3d |
