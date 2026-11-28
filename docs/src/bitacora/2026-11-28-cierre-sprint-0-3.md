# 28 nov 2026 · Cierre del sprint 0.3 y de la fase 0

**Sesión:** cierre del sprint 0.3 (después de la 0.3.4) · **Área:** docs

## Qué se hizo

Se revisó el checklist del sprint 0.3 (Operación, dominio y contratos) contra el repositorio. Todas las tareas tienen
evidencia:

| Tarea | Evidencia |
|---|---|
| Operación real de El Machín por rol y modalidad; casos `CU-NNN` validados | `conceptos/operacion.md` (general) y `pilotos/el-machin.md`; 39 casos en `casos/`, los 39 en «Validado con El Machín»; bitácora del 28 nov «Operación real y casos de uso» |
| Máquinas de estado (orden, artículo, comanda, cuenta, pago, pedido en línea, entrega, turno) | `conceptos/estados.md`: 7 máquinas (la aceptación del pedido en línea es el tramo inicial de la orden), 54 eventos, tabla de cobertura de los casos; ADR-0021 (diagramas Mermaid) |
| Modelo de datos v1 con diagrama, opciones y reglas de precio | `conceptos/modelo-de-datos.md` con 3 diagramas ER; ADR-0022 (catálogo y reglas de precio) y ADR-0023 (convenciones) |
| `openapi.yaml` y `asyncapi.yaml` base | `contracts/` con README de convenciones, ADR-0024 y el job «Contratos» del CI en verde |
| Casos de precio de El Machín | `contracts/examples/pricing/`: 64 casos en dos negocios; 150 combinaciones del menú original comprobadas |

## Criterio de terminado de la fase 0

| # | Criterio | ¿Se cumple? | Evidencia |
|---|---|---|---|
| 1 | Logo elegido y tokens publicados en `packages/ui`, con vista previa en claro y oscuro | Sí | Sprint 0.2: logotipo horizontal y apilado en `packages/ui/src/brand/`, `tokens.css` con tres temas, `pnpm --filter @umami/ui preview` |
| 2 | Cada rol tiene sus casos de uso validados con la operación real de El Machín | Sí, con una precisión | Cliente, cajero (y quien atiende pedidos), mesero, cocinero y bartender, repartidor y administrador tienen casos validados (`conceptos/operacion.md` §Flujo por rol). El repartidor de El Machín es de un proveedor y no usa Umami, así que su caso (CU-018) lo registra caja. El superadministrador (`SUP`) no tiene casos: es de la fase 4 (SaaS) |
| 3 | El modelo de datos cubre el menú actual de El Machín sin forzarlo | Sí | `verify.mjs --menu`: las 119 celdas de precio caben en 65 reglas sin campos de mariscos, y un segundo catálogo (taquería ficticia) corre con la misma calculadora |
| 4 | El CI está en verde | Sí | Ejecución del commit `e4f4a55` (0.3.4): Go, Docker, TypeScript, Contratos, Documentación y «CI completo» en verde |

**La fase 0 está terminada.** Sigue la fase 1 (pedidos en línea), sprint 1.1.

## Mediciones

- **Pruebas:** Go, 25 ejecuciones (`go test -v`, con subpruebas; sin cambios de Go en este sprint); `@umami/ui`, 39 pruebas
  (Vitest); `@umami/contracts`, 236 comprobaciones de precio (387 con `--menu`), 54 eventos, 7 estados, 24 errores y 16
  eventos de ejemplo (7 válidos y 9 inválidos).
- **CI:** la ejecución completa de la 0.3.4 tardó 1 min 30 s.
- **Documentación:** 39 casos de uso, 7 máquinas de estado, 24 ADR aceptados, 10 dominios en el modelo de datos.
- **Paquetes web:** sin cambios en este sprint (los de la 0.2 siguen igual). `@umami/contracts` no se publica: son
  herramientas de desarrollo (unos 160 paquetes en su árbol).
- **Cobertura:** no se mide todavía (no hay lógica de negocio en Go ni en TypeScript).
- **Commits del sprint:** 4 en `develop` (0.3.1 a 0.3.4), con el CI en verde en todos.

## Decisiones

- **El modelo no se hace a la medida de El Machín** (pregunta de Benjamín en la 0.3.3): menú de la empresa con ajustes
  por sucursal, usuarios globales, segundo catálogo de prueba, piloto separado en `pilotos/` y la regla 10 de
  `CLAUDE.md`.
- **Ajustes al sprint 1.1 (aprobados por Benjamín y escritos en `prompts.md`):**
  1. **1.1.1:** `companies` con moneda y `branches` con zona horaria y día de operación; llaves compuestas con
     `company_id` y su prueba; incluye P-014 y P-010; decide P-044 antes de las tablas del catálogo.
  2. **1.1.2:** `users` global (sin RLS), `memberships` con el permiso «Atender pedidos» y `membership_roles`.
  3. **1.1.3:** los nombres del modelo nuevo (`option_groups`, `options`, `tax_profiles`, ajustes por sucursal,
     disponibilidad por día); `Quote` con sucursal y cantidad, que pase los casos de **los dos negocios** con los códigos de
     `ErrorCode`; la calculadora de referencia es la especificación.
  4. **1.1.4:** la semilla carga `el-machin/catalog.json` (ya verificado) y **no copia `menu-default.json`** al repositorio
     (trae nombres y un teléfono del personal).
  5. **P-046** (alinear `internal/httpapi` con las convenciones de error) pasa a la **1.3.1**, cuando aparecen los
     primeros endpoints reales.

## Revisión con Benjamín

- **Go:** cómodo (no hubo Go en este sprint). El nivel de comentarios sigue en máximo por lo que viene en la 1.1 (pgx,
  transacciones, RLS).
- **TypeScript:** cómodo; los scripts `.mjs` de contratos y precios siguen con comentarios en nivel máximo.
- **Ritmo:** bien así; el plan y las duraciones se quedan igual.

## Pendientes

Del sprint quedan abiertos P-031 a P-037, P-039 a P-042 y P-044 a P-049; P-040 y P-045 son de Benjamín. Cerrados en el
sprint: P-023, P-038 y P-043.
