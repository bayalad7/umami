# 30 nov 2026 · Cierre del sprint 1.1

**Sesión:** cierre del sprint 1.1 (1.1.5) · **Área:** docs

## Qué se hizo

Se revisó el checklist del sprint 1.1 (base de datos, multiempresa y catálogo) contra el repositorio. Todas las tareas
tienen evidencia:

| Tarea | Evidencia |
|---|---|
| `internal/store` con migraciones (herramienta elegida en un ADR), sqlc y pgx | `backend/internal/store`, `cmd/migrate`, 6 migraciones; ADR-0025 (goose), **aceptado en este cierre**; `sqlc diff` en el CI |
| Empresas, sucursales y Row Level Security con pruebas de separación | Migración `00002`, `store.InCompany`, `separation_test.go` y pruebas de esquema que revisan todas las tablas |
| Usuarios, roles por sucursal, dispositivos | Migración `00003`, `internal/identity`, `identity_test.go` |
| Catálogo: categorías, productos, variantes, grupos de opciones, reglas de precio, estaciones, disponibilidad | Migraciones `00004` a `00006` (con los catálogos de impuestos del SAT), `catalog_test.go` |
| Cálculo de precio en Go que pasa todos los casos de `contracts/examples/pricing/` | `internal/catalog`: `TestSharedPricingCases` pasa los 74 casos de los dos negocios; `money`, los 7 de IVA |
| Importación del menú de El Machín como semilla | `cmd/seed`, `store.ImportCatalog`, `scripts/servicios/semilla.sh`; el menú cargado desde la base reproduce todos sus casos |

**El sprint 1.1 está cerrado.** Sigue el sprint 1.2 (autenticación y permisos). No es el último sprint de la fase 1, así
que el criterio de terminado de la fase se revisa al cerrar la 1.6.

## Mediciones

- **Pruebas de Go:** 71 pruebas y 348 subpruebas, con `-race`, contra PostgreSQL real (`umami-db-1`, una base desechable
  por prueba).
- **Cobertura por paquete:**

  | Paquete | Cobertura |
  |---|---|
  | `identity`, `money`, `config` | 100 % |
  | `catalog` | 97 % |
  | `httpapi` | 89 % |
  | `cmd/seed` | 86 % |
  | `store` | 81.5 % |
  | `cmd/migrate` | 43 % |

  `catalogfile` y `storetest` se ejercitan desde las pruebas de otros paquetes; `cmd/api` aún no tiene pruebas propias.
- **Base de datos:** 27 tablas (22 con RLS forzado; las 5 sin RLS son los catálogos del SAT), 6 migraciones, todas las
  tablas y columnas con comentario en español.
- **Casos de precio:** 81 en dos negocios (la referencia), más 150 combinaciones del menú original de El Machín con
  `verify.mjs --menu`.
- **Código:** unas 7 000 líneas de Go escritas a mano (sin el código que genera sqlc), de ellas unas 3 500 de pruebas.
- **CI:** la última ejecución completa tardó 1 min 30 s; los cuatro commits del sprint, en verde.
- **Aprendizaje:** 4 capítulos de la guía de Go (`docs/src/aprendizaje/go/`).
- **Paquetes web:** sin cambios en este sprint (no hubo TypeScript).

## Decisiones

- **ADR-0025 aceptado** (migraciones con goose); P-053 cerrado. Son 25 ADR aceptados.
- **Ajustes al sprint 1.2, aprobados por Benjamín y escritos en `prompts.md`:**
  1. **1.2.1** resuelve también P-056 (el inicio de sesión con `users` con RLS, las invitaciones entre empresas y el
     correo que revela a alguien de otra empresa), P-047 (la autorización del administrador y el boleto del WebSocket)
     y el emparejamiento de dispositivos (`devices.token_hash`).
  2. **1.2.2** conecta antes la API a PostgreSQL (P-050) y alinea sus errores con el contrato (P-046). Se adelantaron
     de la 1.3.1, porque el middleware de sesión ya los necesita. Explica el middleware en el capítulo 05 de la guía.
  3. **1.2.3** construye la tabla de permisos sobre `identity.Access`.
  - P-046, P-047, P-050 y P-056 pasaron a «Agendados».

## Revisión con Benjamín

- **Go:** cómodo; el nivel de comentarios sigue en máximo.
- **TypeScript:** no hubo en este sprint; vuelve en la 1.3.
- **Ritmo:** bien así; el plan y las duraciones se quedan igual.

## Pendientes

- **Cerrado:** P-053.
- **Agendados:** P-046, P-047, P-050 y P-056.
- **Siguen de Benjamín:** P-052 (instalar sqlc), P-054 (caché de build de Docker), P-061 (inicio del día de operación),
  P-031, P-035, P-040, P-030 y P-015.
