# 2 dic 2026 · Cierre del sprint 1.2

**Sesión:** cierre del sprint 1.2 (1.2.4) · **Área:** docs

## Qué se hizo

Se revisó el checklist del sprint 1.2 (autenticación y permisos) contra el repositorio. Todas las tareas tienen
evidencia:

| Tarea | Evidencia |
|---|---|
| ADR de autenticación (personal, dispositivos y clientes) | ADR-0026, aceptado en la 1.2.1 (§1 a §12; los clientes en §6); `conceptos/autenticacion.md`; contrato 0.2.0 |
| Inicio de sesión del administrador, sesiones seguras, cierre de sesión, cambio de contraseña | Migración `00007`, `internal/auth` (`Login`, `Logout`, `LogoutAll`, `ChangePassword`…), las seis rutas de `/v1/auth`; `auth/service_test.go` (14 pruebas) y `httpapi/auth_test.go`; bitácora de la 1.2.2 |
| Permisos por rol en cada ruta, con pruebas | `identity/permissions.go` y `TestEveryRoleAgainstEveryPermission`; `routeTable` y `TestRouteTableIsExported`, `TestRequirePermissionChecksRoleInTheRouteBranch`; `check-routes.mjs`: las 29 operaciones declaran qué piden; `conceptos/permisos.md` |
| Registro de dispositivos y entrada rápida con PIN para el personal | Migraciones `00008` y `00010`, `DeviceService`, 11 rutas; `auth/device_service_test.go` (13 pruebas) y `httpapi/devices_test.go`; escena `devices` de los datos ficticios; bitácora de la 1.2.3 |

Además del checklist quedó la autorización local del administrador (migración `00009`, CU-024), que el plan tenía
para la 2.2.

**El sprint 1.2 está cerrado.** Sigue el sprint 1.3 (API del catálogo y administración del menú). No es el último
sprint de la fase 1, así que el criterio de terminado de la fase se revisa al cerrar la 1.6.

## Mediciones

- **Pruebas de Go:** 168 pruebas y 401 subpruebas, con `-race`, contra PostgreSQL real (`umami-db-1`, una base
  desechable por prueba); ninguna base `umami_test_…` quedó en el contenedor. En el cierre del 1.1 eran 71.
- **Cobertura por paquete:**

  | Paquete | Cobertura |
  |---|---|
  | `money`, `config` | 100 % |
  | `identity`, `catalog` | 97 % |
  | `cmd/seed` | 86 % |
  | `httpapi` | 81 % |
  | `cmd/sampledata`, `cmd/admin`, `auth` | 78 a 79 % |
  | `store` | 58 % |
  | `cmd/migrate` | 43 % |

  `store` bajó (81.5 % en el 1.1) porque las llamadas a las funciones de `auth` se prueban desde `auth` y `httpapi`,
  y Go solo cuenta la cobertura del paquete que corre la prueba. `cmd/api` sigue sin pruebas propias.
- **Base de datos:** 34 tablas (29 con RLS forzado; las 5 sin RLS son los catálogos del SAT), 10 migraciones y 30
  funciones `SECURITY DEFINER` en el esquema `auth`, todas con `search_path` fijo y comentario.
- **API:** contrato 0.5.0 con 29 operaciones, 21 implementadas; 29 respuestas reales validadas contra el contrato.
- **Código:** unas 11 600 líneas agregadas en `backend/` durante el sprint (con pruebas y comentarios al máximo).
- **Tiempos de respuesta y tamaño de paquetes web:** todavía no aplican (no hay rutas de catálogo ni apps reales); el
  primero se mide en la 1.3.2 (menú público en menos de 100 ms).

## Decisiones

- **Ajustes a los prompts del sprint 1.3** (aprobados por Benjamín):
  - 1.3.1: cada ruta nueva entra en `routeTable`, con un permiso nuevo para el menú en `identity` y `permisos.md`;
  - 1.3.2: la escena `catalogo` de los datos ficticios y la medida de los 100 ms con una prueba o un benchmark;
  - 1.3.4: la pantalla de emparejar la tablet y entrar con PIN, y Vite con HTTPS en desarrollo (las cookies `__Host-`
    lo exigen; si pide una dependencia nueva, lleva ADR).
- **P-069 se reprograma:** el sprint 1.3 no crea ni edita sucursales; se hace cuando exista esa API.

## Cómo se siente Benjamín

- **Go:** cómodo; el nivel de comentarios se mantiene al máximo.
- **TypeScript y ritmo:** bien, al mismo ritmo, con comentarios al máximo en TypeScript.

## Verificación

- `gofmt -l backend` vacío, `go vet ./backend/...` y `scripts/servicios/probar-go.sh` en verde.
- `pnpm --filter @umami/contracts lint` y `test`, `pnpm format:check` y `mdbook build docs` sin errores. El CI de
  GitHub pasó en los commits de los tramos A y B y estaba corriendo en el del cierre de la 1.2.3.

## Pendientes

P-069 (reprogramado).
