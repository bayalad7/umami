# 28 nov 2026 · Modelo de datos v1

**Sesión:** 0.3.3 · **Área:** docs, contratos

## Qué se hizo

- **Inicio:** Benjamín aceptó D1 a D4 de `estados.md` y validó CU-036 a CU-039 (P-038 cerrado). Decidió además que el
  pulpo se puede pedir solo (la app provisional no lo permitía) y quedó escrito en CU-001.
- **`conceptos/modelo-de-datos.md`:** modelo lógico (sin SQL) de los diez dominios: campos con tipo, llaves, únicos,
  alcance por empresa y sucursal, tres diagramas ER, estados como columnas, invariantes y la sección «Cómo se
  representa el menú de El Machín» con 5 ejemplos reales. Artículos con id propio (corrige la llave primaria del
  esquema anterior), desglose de impuestos al cobrar, eventos y auditoría.
- **ADR-0022** (catálogo con variantes, grupos de opciones y reglas de precio con condiciones; «Mixto» es la regla
  «2 o más»; «no se ofrece» es una combinación sin regla; menú de la empresa con ajustes por sucursal; grupos con
  repeticiones; regla propuesta de desglose de IVA) y **ADR-0023** (llaves compuestas con `company_id`, estados como
  `text` con `CHECK`, totales guardados con invariantes, instantáneas, eventos y auditoría separados, usuarios globales).
- **`contracts/examples/pricing/`:** `catalog.json` de El Machín generado de su menú público, 64 casos de precio en dos
  negocios, el convertidor (`build-catalog.mjs`), una calculadora de referencia y `verify.mjs`. Las 119 celdas de precio
  de la matriz original son 65 reglas (77 con micheladas y extras); el verificador recorre 150 combinaciones del menú
  original (lo que tenía precio da ese precio; lo que no, «no se ofrece»).
- **Pregunta de Benjamín sobre otros negocios** («¿qué pasa si otro negocio contrata Umami?»): se hicieron cuatro
  cosas.
  - El menú pasó a ser **de la empresa**, con `branch_products` y `branch_price_overrides` por sucursal.
  - Se probó con un **segundo catálogo ficticio** (una taquería de dos sucursales); de ahí salió `allow_repeats` en los
    grupos de opciones (un combo de tres tacos iguales no cabía).
  - Lo propio de El Machín pasó a `docs/src/pilotos/el-machin.md` y `operacion.md` quedó general.
  - Se escribió `conceptos/alta-de-un-negocio.md`, y la **regla 10 de `CLAUDE.md`** (nada específico de un cliente en el
    código ni en el modelo; todo cambio del modelo se prueba con más de un catálogo).
- **`/revisar`** (dos veces) encontró 4 importantes y 6 menores en la segunda y ninguno bloqueante en la primera; se
  corrigieron todos: usuarios globales con pertenencia por empresa, `delivery_attempts` para el costo de cada reintento,
  eventos y auditoría de empresa, recálculo de una cuenta dividida, permiso «Atender pedidos» por usuario y sucursal,
  formas de pago aceptadas, signo de las devoluciones, estaciones explícitas en el convertidor y texto viejo del piloto.

## Decisiones

- **El menú es de la empresa; la sucursal solo ajusta** (precio y qué vende). Cambia el alcance de las tablas del
  catálogo respecto al primer borrador de la sesión.
- **Regla de desglose de IVA propuesta, no verificada:** base redondeada con la mitad hacia arriba e impuesto = total −
  base, por grupo de impuesto de la cuenta. Se confirma contra el PAC en la 3.1 (P-041).
- **Disponibilidad por día de entrega** (`availability_blocks`): un platillo «agotado por hoy» no bloquea un pedido
  programado para otro día (resuelve H6).
- **Una persona, una identidad:** `users` es global; lo que ve lo decide `memberships`.
- **El «Vaso con hielo» pasó a la barra** al hacer explícita la estación de cada producto (antes caía en la fría por el
  nombre de su sección): es una bebida; si El Machín prefiere la fría es una línea en `STATION_BY_PRODUCT`.
- El catálogo de la taquería y la calculadora de referencia son del mismo autor: un tercer negocio real tendría que
  verificarlos de forma independiente.

## Verificación

- `node contracts/examples/pricing/verify.mjs --menu <menu-default.json>`: 2 negocios, 64 casos, 150 combinaciones del
  menú original, 387 comprobaciones sin fallas. Se rompieron a propósito un precio del catálogo, uno de un caso y uno de
  una sucursal: el verificador los detectó en cada caso.
- `prettier --check .`, `mdbook build docs` (con `mdbook-mermaid` en el `PATH`) y la sintaxis de los 10 diagramas
  (jsdom con el Mermaid del libro) sin errores. No se revisó cómo se dibujan en el navegador.
- No hubo cambios de Go ni de TypeScript, ni consultas nuevas: no aplican pruebas de separación por empresa.
- El CI de la 0.3.2 quedó en verde, con el paso nuevo de `mdbook-mermaid`.

## Pendientes

P-041, P-042, P-043 (agendado) y P-044 (nuevos); P-038 (cerrado). P-040 sigue abierto: el CI ya pasó, falta que Benjamín
instale `mdbook-mermaid` en su Mac.
