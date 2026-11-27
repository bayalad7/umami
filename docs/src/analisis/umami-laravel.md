# umami en Laravel y MariaDB

**Repositorio:** `bayalad7/umami-antiguo` (privado).

**Qué es:** monorepo con `apps/api` (Laravel 12, autenticación JWT de dos pasos implementada), `apps/web`
(Vite + React + TanStack + shadcn, estructura inicial), `packages/types` y `database/` (27 tablas en MariaDB 12.2
modo Oracle, packages, triggers y un catálogo de estados), más especificaciones de issues por módulo.

## Lo que funcionó (se lleva a Umami)

- **Dos modelos de operación** en el mismo sistema: **Mesa** (con mesero) y **Mostrador** (el cajero toma la
  orden), que pueden convivir en una sucursal. Se conserva tal cual (`conceptos/operacion.md`).
- **Orden → cuentas → artículos:** una orden tiene una o varias cuentas (cobro único o separado) y cada cuenta sus
  artículos con precio histórico, descuento y notas. Se conserva.
- **Uniones de mesas:** una orden puede ocupar varias mesas. Se conserva.
- **Turnos y cortes:** fondo inicial, cortes parciales y final, efectivo esperado contra contado. Se conserva.
- **Pagos múltiples por cuenta** con catálogos del SAT (`c_FormaPago`, `c_MetodoPago`). Se conserva.
- **Totales con traslados y retenciones** en la cuenta. Se conserva con centavos enteros (ADR-0012).
- **Inventario con recetas** (`ingredientes`) y movimientos; descuento automático en segundo plano. Se conserva.
- **Canales de tiempo real por sucursal y rol** (`cocina.{id}`, `barra.{id}`, `cajero.{id}`, `mesero.{usuario}`).
  Se conserva en AsyncAPI (ADR-0006).
- **Roles** `SUP`, `ADM`, `CAJ`, `MES`, `COC`, `BAR` por sucursal (perfiles). Se conservan y se agrega `REP`.
- **Rutas por rol con guardas** en TanStack Router y la estructura por módulos del frontend. Se conserva la idea.

## Lo que se corrige

| Problema | Dónde | Corrección |
|---|---|---|
| **No se puede pedir el mismo platillo dos veces en una cuenta** (p. ej. dos aguachiles con distinto picor) | PK de `pedidos` = `(sucursal, orden, cuenta, producto)` | Cada artículo tiene su propio id (ADR-0013) |
| **No hay modificadores** (marisco, tamaño, sabor, picor) — lo central de un restaurante de mariscos | `productos` / `precios` | Grupos de modificadores y reglas de precio |
| **Lógica en stored procedures** con JSON de entrada y salida | `ddl/packages/` | Lógica en Go con pruebas (ADR-0004) |
| **MariaDB modo Oracle**, poco común | todo `database/` | PostgreSQL (ADR-0003) |
| **Ids compuestos con secuencias manuales** por sucursal | `ordenes.id_orden`, `cuentas.id_cuenta` | UUIDv7 + folios legibles (ADR-0013) |
| **Importes `DECIMAL(10,2)`** | cuentas, pedidos, pagos | Centavos enteros (ADR-0012) |
| **Tabla genérica de `estados`** compartida por todas las tablas | `estados` | Estados como enumeraciones por entidad con su máquina de estados en Go |
| **`domicilios` referenciada pero no creada**; sin tabla de clientes | `docs/app/03-MEJORAS_Y_FUTURO.md` | Clientes y domicilios desde la fase 1 |
| **`ordenes.tipo` mezcla modalidad y canal** (`Mesa`, `Recolección`, `Domicilio`, `Mostrador`) | `ordenes` | Dos campos: **modalidad** (comer aquí, recoger, domicilio) y **canal** (sala, mostrador, web, WhatsApp, Rappi…) |
| **Muchos procesos en producción** (PHP-FPM, Reverb, Horizon, Redis, MariaDB) | `docker-compose.prod.yml` | Un binario + PostgreSQL (ADR-0002, 0006) |
| **Sin estaciones de cocina** (todo va a «cocina» o «barra») | — | Estaciones configurables (cocina fría, caliente, barra) con ruteo por producto |

## Repositorio

Umami vive en `bayalad7/umami` (repositorio nuevo, 2026-11-27) y no comparte código ni historial con el proyecto anterior, que se renombró a `bayalad7/umami-antiguo` (P-002, cerrado).
