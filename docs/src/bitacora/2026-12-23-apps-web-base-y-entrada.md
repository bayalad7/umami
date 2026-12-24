# 23 dic 2026 · La primera app: entrada, tablet con PIN e invitaciones

**Sesión:** 1.3.4 · **Área:** web, ui, api, bd, contratos, docs

## Qué se hizo

- **Antes de la app (P-028 y P-037):** las piezas de los bocetos pasaron a `@umami/ui` (`TextField`, `ChoiceGroup`,
  `Stepper`, `Card`, `SumRow`, `BottomBar`, `DishTile`) y «retrasado» quedó como condición (`LateBadge`), no como estado.
- **Invitaciones por correo (CU-040):** las tres rutas del contrato en Go, la migración `00012`, sus pruebas de
  separación por empresa y la escena `invitaciones` de los datos ficticios (53 de 58 operaciones implementadas).
- **`apps/web`:** Vite con HTTPS en el 5180, TanStack Router y Query, entrada con correo, elección de empresa y
  sucursal, guardas por rol con carga bajo demanda, PWA, la tablet (emparejar, «¿Quién eres?», PIN con `PinPad` y cambio
  del PIN temporal) y la pantalla para aceptar una invitación. Las áreas de cada rol todavía son avisos.
- **Revisión:** 12 problemas corregidos. Los de más peso: la app decía «ya saliste» aunque la sesión siguiera abierta,
  un bloqueo de PIN vencido seguía en pantalla, en celular no se podía cambiar de sucursal y varias invitaciones a la vez
  dejaban varios enlaces activos.

## Decisiones

- [ADR-0027](../adr/0027-apps-web-base.md): la base de `apps/web`.
- TanStack Router se quedó en 1.171.0: la versión siguiente no cumplía la antigüedad mínima de pnpm y no se agregó
  ninguna excepción.

## Verificación

- Pruebas de Go contra PostgreSQL, `pnpm turbo run lint test build` (17 tareas), `pnpm format:check` y
  `mdbook build docs`, sin errores. Ninguna base `umami_test_…` quedó en el contenedor.
- Prueba de punta a punta con la API real y una base temporal (entrar, registrar y emparejar una tablet, PIN temporal,
  cambiarlo, invitar y aceptar), antes de las correcciones de la revisión.
- **No se probó** a mano en un navegador ni en una tablet real, y tampoco la instalación de la PWA (P-084).

## Pendientes

P-081 a P-085 (nuevos) y P-028, P-037 y P-073 (cerrados).
