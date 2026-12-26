# 25 dic 2026 · Cierre del sprint 1.4

**Sesión:** cierre del sprint 1.4 (1.4.7) · **Área:** docs, paquetes

## Qué se hizo

Se revisó el checklist del sprint 1.4 (web de pedidos para clientes) contra el repositorio. Todas las tareas tienen evidencia:

| Tarea | Evidencia |
|---|---|
| `apps/pedidos`: menú por categorías, platillo con opciones y precio en vivo | ADR-0029, CU-041 y CU-042; `StorefrontPage` y `ProductSheet` con sus pruebas, sobre los menús de dos negocios; bitácoras de la [página](2026-12-24-pagina-de-pedidos.md) y del [platillo](2026-12-24-armar-un-platillo.md) |
| Carrito, horario, recoger o domicilio, datos del cliente | ADR-0030 y ADR-0031, CU-025, CU-034, CU-035 y CU-043; `internal/ordering`, migraciones `00014` a `00016` y casos de `contracts/examples/ordering/`; `CartSheet` y `CheckoutSheet`; bitácoras del [servidor](2026-12-25-orden-en-linea-servidor.md) y del [checkout](2026-12-25-carrito-y-checkout.md) |
| Zonas y tarifas de envío por distancia (normal y lluvia), mapa | ADR-0032 y CU-044; `internal/delivery`, migración `00017` y los 48 casos de `contracts/examples/delivery/`; `MapSheet`; [bitácora](2026-12-25-envio-a-domicilio.md) |
| Confirmación con folio, mensaje de WhatsApp y página de seguimiento | ADR-0033 y CU-003; `internal/httpapi/tracking.go`, migración `00018`; `ReceivedSheet` y `TrackingPage`; [bitácora](2026-12-25-confirmacion-y-seguimiento.md) |

La primera tarea pedía además una **PWA**. El ADR-0029 §6 la dejó fuera porque cada restaurante necesita su propio manifiesto, así
que se quitó del texto y se hace en la 1.6.1 (P-092).

También se actualizaron `cross-spawn` (7.1.2) y `minimatch` (11.0.23), solo en el lockfile: `pnpm audit` ya no avisa de nada.

**El sprint 1.4 está cerrado.** Sigue el 1.5 (recepción de pedidos en tiempo real). No es el último sprint de la fase 1, así que el
criterio de terminado de la fase se revisa al cerrar la 1.6.

## Mediciones

- **Pruebas de Go:** 288 pruebas y 597 subpruebas contra PostgreSQL real, sin fallas ni saltadas, y ninguna base de prueba
  sobrante. En el cierre del 1.3 eran 222 y 470.
- **Pruebas de TypeScript:** 743 (493 en el 1.3): `domain` 293, `apps/pedidos` 207, `apps/web` 120, `ui` 115 y `api-client` 8.
- **Cobertura de Go por paquete:**

  | Paquete | Cobertura |
  |---|---|
  | `money`, `idempotency`, `businessday`, `text` | 100 % |
  | `delivery`, `config`, `identity`, `storefront` | 96 a 99 % |
  | `cmd/seed`, `catalog` | 87 a 89 % |
  | `httpapi` | 83 % |
  | `cmd/admin`, `auth`, `cmd/sampledata` | 77 a 79 % |
  | `ordering` | 74 % |
  | `store` | 71 % |
  | `cmd/migrate` | 43 % |

- **API:** contrato 0.11.0 con 77 operaciones, 72 implementadas; 114 respuestas reales validadas contra el contrato.
- **Base de datos:** 50 tablas (45 con RLS forzado) y 18 migraciones.
- **Carga de la página de pedidos** (Lighthouse 13.9.1, celular, 4G lenta y CPU 4×, con gzip, mediana de 3, menú de El Machín):
  se ve en **1.30 s**, igual que en la 1.4.2, y la meta es 2 s. El puntaje bajó de 100 a 97: React vuelve a pintar la página a los
  2.47 s, cuando termina de bajar su JavaScript, y antes de eso los toques no responden (P-118).
- **Tamaño de `apps/pedidos`** (con gzip): 185 kB de JavaScript (163 en la 1.4.2), 7 kB de estilos y 32 kB de letra. El mapa pesa
  262 kB y solo lo baja quien lo abre.

## Decisiones

- **P-032:** en la fase 1, quien atiende pedidos marca lo agotado desde el panel, y los programados se imprimen a la hora de
  preparar, no a la de entrega.
- **Ajustes al sprint 1.5** (aprobados por Benjamín), que pasa de 6 a 8 sesiones:
  - 1.5.2: registrar y confirmar transferencias. Ningún prompt lo pedía, y sin eso un pedido por adelantado no avanza;
  - 1.5.3: solo el panel, con programados y agotados;
  - **1.5.5, nueva:** la captura de WhatsApp y teléfono y la corrección del envío, que estaban en la 1.5.3. Va después de clientes
    (1.5.4) para poder buscarlos por teléfono;
  - **1.5.6, nueva:** las pantallas de ajustes que faltaban para el piloto (P-091 y P-102). Reportes pasa a la 1.5.7 y el cierre, a
    la 1.5.8.

## Cómo se siente Benjamín

- **Go, TypeScript y ritmo:** cómodo con todo; se sigue al mismo ritmo y con los comentarios al máximo.

## Verificación

- `gofmt -l backend` vacío, `go vet` y todas las pruebas de Go, también con `-race`.
- `pnpm turbo run lint test build` (20 tareas, repetidas con las dependencias nuevas), contrato, `pnpm format:check` y
  `mdbook build docs`, sin errores.
- **No se probó** en un celular real (P-097) ni con lector de pantalla (P-101).
- **El CI falló en la 1.4.5 y en el cierre**, solo por tiempo: pruebas de `apps/web` y `apps/pedidos` que recorren una pantalla
  completa pasaban de 5 s en las máquinas de GitHub. Se subieron los límites (30 s por prueba y 5 s por espera). Falta verlo en
  verde al subirlo.

## Pendientes

P-118 (nuevo); P-091 y P-102 (agendados en la 1.5.6); P-071 y P-111 (reprogramados); P-116 (ampliado); P-032, P-105, P-110 y P-112
(cerrados).
