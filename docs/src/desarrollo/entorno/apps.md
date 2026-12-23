# Levantar las apps de TypeScript

Cómo ver en el navegador, compilar y revisar las partes de TypeScript del monorepo. El backend y la base de datos van
aparte, en [Levantar y detener servicios](servicios.md).

Hoy hay cinco paquetes:

| Paquete | Carpeta | Qué es |
|---|---|---|
| `@umami/config` | `packages/config` | La configuración compartida de TypeScript y ESLint (P-029): los demás heredan de aquí |
| `@umami/ui` | `packages/ui` | El sistema de diseño: tokens, componentes y su vista previa |
| `@umami/api-client` | `packages/api-client` | El cliente de la API y los tipos generados desde `contracts/openapi.yaml` (sesión 1.3.3) |
| `@umami/domain` | `packages/domain` | La lógica sin pantalla: dinero (`formatMoney`, `taxBreakdown`) y la vista previa de precio, probada con los mismos casos que Go (sesión 1.3.3) |
| `@umami/bocetos` | `apps/bocetos` | Los bocetos de las pantallas por rol ([Pantallas por rol](../../ux/pantallas.md)) |

Las apps de verdad (`apps/web`, `apps/pedidos`) llegan en las fases 1 y 2 y se agregarán aquí.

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
| El puerto 5173 está ocupado por algo viejo | Quedó un servidor de Vite abierto | Ciérralo con Ctrl+C en su terminal, o `lsof -nP -iTCP:5173 -sTCP:LISTEN` para ver cuál es |
