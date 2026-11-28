# Arquitectura: cómo encajan web, escritorio, móvil y API

La pregunta de diseño es: *si hoy sale la app de escritorio y mañana hace falta la móvil o la web, ¿cómo se agrega
sin rehacer nada?* La respuesta son **tres capas compartidas** y **apps delgadas** encima.

```text
                 ┌──────────────────────── contracts/ ────────────────────────┐
                 │  openapi.yaml (REST) · asyncapi.yaml (eventos) · examples/ │
                 └───────────────┬───────────────────────────┬────────────────┘
                     genera      │                           │  valida
                                 ▼                           ▼
   ┌──────────── packages/ (TypeScript) ────────────┐   ┌──────── backend/ (Go) ─────────┐
   │ api-client  tipos y cliente HTTP + WebSocket   │   │ httpapi   REST                  │
   │ domain      dinero, vista previa de precio,    │   │ realtime  WebSocket             │
   │             estados, formatos (sin pantalla)   │   │ dominios  catalog, ordering,    │
   │ ui          tokens, componentes, logo, íconos  │   │           kitchen, billing,     │
   └───────┬───────────────┬───────────────┬────────┘   │           delivery, invoicing,  │
           │               │               │            │           channels, inventory   │
           ▼               ▼               ▼            │ store     PostgreSQL (único)    │
   ┌─────────────┐  ┌─────────────┐  ┌─────────────┐    │ jobs      River                 │
   │ apps/web    │  │ apps/pedidos│  │ apps/mobile │    └───────────────┬─────────────────┘
   │ personal    │  │ clientes    │  │ Expo        │                    │
   │ (PWA)       │  │ (PWA)       │  │ cliente,    │                    ▼
   └──────┬──────┘  └─────────────┘  │ repartidor  │             ┌──────────────┐
          │ se envuelve              └─────────────┘             │ PostgreSQL   │
          ▼                                                      └──────────────┘
   ┌─────────────┐   lado nativo en Go: impresoras ESC/POS, cajón,
   │ apps/desktop│   y en el sprint 3.6 el «hub» local (mismo código del backend)
   │ Wails v3    │   para operar sin internet
   └─────────────┘

   Terceros ──► webhooks ──► backend/internal/channels (Rappi, Uber Eats, DiDi, WhatsApp, pasarela, PAC)
```

## Reglas que hacen que escale

1. **Ninguna app habla con la base de datos ni con terceros.** Todo pasa por la API. Agregar una app nueva es
   consumir un contrato que ya existe.
2. **El contrato manda.** `packages/api-client` se genera de `contracts/`. Si la API cambia, la compilación de cada
   app afectada falla y lo dice.
3. **La lógica sin pantalla vive en `packages/domain`** (y su gemela autoritativa en Go). Formatear `$1 250.00`,
   calcular la vista previa de un platillo, saber qué botones mostrar en cada estado: se escribe una vez y la usan
   web, escritorio y móvil.
4. **Una interfaz del personal.** `apps/web` se adapta por rol y por tamaño de pantalla (celular del mesero,
   tablet, pantalla de cocina, computadora de caja). El escritorio no es otra interfaz: es `apps/web` con
   superpoderes nativos que se detectan en tiempo de ejecución (`if (desktop) imprimirDirecto() else window.print()`).
5. **El móvil comparte todo menos las pantallas.** React Native no usa HTML, así que `packages/ui` exporta los
   tokens también como objeto de TypeScript; los componentes móviles se ven iguales porque usan los mismos valores.
6. **El backend es un solo binario.** El mismo código corre en el VPS y, en la fase 3, dentro de la app de
   escritorio como servidor local del restaurante.

## Orden en que aparecen las apps

| Sprint | App | Por qué en ese orden |
|---|---|---|
| 1.3 | `apps/web` (administración del menú) | Sin menú no hay pedidos |
| 1.4 | `apps/pedidos` | Reemplaza a el-machin: valor inmediato para El Machín |
| 1.5 | `apps/web` (recepción de pedidos) | Quien recibe los pedidos en línea |
| 2.2–2.4 | `apps/web` (mesero, cocina, barra, caja) | Punto de venta completo |
| 2.5 | `apps/desktop` | Impresión y cajón en la caja |
| 3.4–3.5 | `apps/mobile` | Cliente frecuente y repartidor |

## Tiempo real

Cada sucursal tiene canales por rol (`branch.{id}.kitchen.{station}`, `branch.{id}.cashier`,
`branch.{id}.floor`, `branch.{id}.orders` para quien tiene el permiso «Atender pedidos», `user.{id}`) y cada pedido en
línea tiene su canal de seguimiento para el cliente (`tracking.{token}`). El backend publica un evento cuando cambia algo (artículo enviado, listo,
pagado, pedido en línea nuevo); las apps se suscriben a los canales que su rol permite. Cada evento lleva un número
de secuencia para que una tablet que se reconecta pida solo lo que se perdió. Detalle en ADR-0006, ADR-0024 y en
`contracts/asyncapi.yaml` y `contracts/README.md`.
