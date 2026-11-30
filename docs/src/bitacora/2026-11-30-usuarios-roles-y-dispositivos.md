# 30 nov 2026 · Usuarios, roles y dispositivos

**Sesión:** 1.1.2 · **Área:** bd, dominio, docs

## Qué se hizo

- **Migración `00003_identity`:** `users`, `memberships`, `membership_roles` y `devices`, con RLS forzado, llaves
  compuestas con `company_id`, ningún `DELETE` para la API y un `COMMENT ON` en español en cada tabla y columna. También
  agrega `created_by → users` a `companies` y `branches` (P-055). `device_stations` queda para la 1.1.3, cuando exista
  `stations`.
- **`users` con RLS** (decisión de Benjamín, opción A): una persona solo se ve si tiene una asignación en la empresa
  declarada; crearla exige haber declarado una empresa y su asignación se crea en la misma transacción (el id lo genera Go
  y `CreateUser` no usa `RETURNING`).
- **Consultas de sqlc** (`queries/identity.sql`): crear persona y asignación, dar y quitar roles sin borrar filas, dar de
  baja y reactivar, cambiar el nombre, el personal de una sucursal con sus roles, las asignaciones de una persona, y crear y
  listar dispositivos.
- **Paquete `backend/internal/identity`:** `Role` como tipo propio con `ParseRole`, `Membership` y `Access`
  (`WorksIn`, `HasRole`, `CanTakeOrders`, `Branches`). Los roles no se mezclan entre sucursales, una asignación archivada no
  da permisos y `Access` guarda su propia copia de los roles.
- **Pruebas (28 de primer nivel entre `store` e `identity`, más las de la 1.1.1):**
  - visibilidad del personal por empresa, incluida una persona que trabaja en dos;
  - una persona recién creada no se lee hasta tener asignación;
  - asignación en otra empresa rechazada por RLS y por la llave compuesta;
  - quitar y volver a dar un rol, baja y reactivación, `CHECK` y únicos;
  - dispositivos separados por empresa;
  - los roles de Go y el `CHECK` de la base son los mismos.
- **Capítulo `aprendizaje/go/02-tipos-mapas-y-metodos.md`:** tipos propios, mapas, métodos con receptor de valor y campos sin
  exportar. Lo que dice de los mapas se comprobó con un programa.
- **Documentación:** `modelo-de-datos.md`, ADR-0023 §9, `base-de-datos.md` (consultas de verificación probadas contra la
  base), glosario y el prompt de la 1.1.3 (`device_stations`).
- **Revisión (`/revisar`), sin bloqueantes; se corrigieron los seis hallazgos:**
  - La API solo puede cambiar `name` y `phone` de `users`, con permisos por columna. Antes, una empresa podía cambiarle el
    correo a alguien que también trabaja en otra y quedarse con su cuenta.
  - Modificar a alguien exige una asignación activa.
  - Archivar a alguien en todo Umami le quita los permisos.
  - `ReactivateMembership`.
  - `ListUserMemberships` agrupa por asignación.
  - `Access` copia la lista de roles.
  - La prueba de roles busca el `CHECK` por su columna y el glosario ya no dice «un rol».
- **Un error más, encontrado al corregir:** una persona sin roles salía con `{NULL}` en lugar de la lista vacía; tiene su
  prueba.
- **De paso:** en la tabla de «Abiertos» de `pendientes.md` había una línea en blanco que partía la tabla y dejaba fuera a
  P-050 a P-054; ya está corregido.

## Decisiones

- **`users` lleva RLS** aunque no tenga `company_id` (ADR-0023 §9, corregido): guarda datos personales (LFPDPPP) y no debe
  ser legible entre empresas.
- **Permisos por columna en `users`** en lugar de una política más compleja: la fila es una sola para todas las empresas y
  `memberships` tiene RLS, así que una política no puede ver las asignaciones de otras empresas para contarlas. El camino para
  cambiar el correo o archivar en todo Umami se diseña en la 1.2.1 (P-056).
- **Dar de baja archiva, nunca borra** (CU-023); quien regresa se reactiva en su misma asignación.

## Verificación

- `gofmt -l backend` vacío; `go vet ./backend/...` y `go test -race -count=1 ./backend/...` pasan contra `umami-db-1`, sin
  bases `umami_test_…` huérfanas. `sqlc diff` limpio.
- Las pruebas nuevas se comprobaron a propósito contra el error original (permisos completos sobre `users`, política sin
  revisar asignaciones, filtro viejo de roles): fallan donde deben.
- `pnpm --filter @umami/contracts test`, `pnpm format:check` y `mdbook build docs` sin errores.
- El CI de la 1.1.1 (commit `39c26af`) pasó completo: PostgreSQL 19 como servicio, `sqlc diff` y `go test` (P-051).
- **No se probó:** `actionlint`; el arranque completo de `levantar.sh` con la API; los scripts de Windows (P-017).
- La migración `00003` se bajó y se volvió a subir en la base de desarrollo; las tablas estaban vacías, no se perdió nada.

## Nota de Benjamín

(Sin nota.)

## Pendientes

Nuevo: P-056 (para la 1.2.1). Cerrados: P-051 y P-055. Siguen abiertos P-050, P-052, P-053 y P-054.
