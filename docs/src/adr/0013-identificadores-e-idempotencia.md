# ADR-0013: UUIDv7 e idempotencia en toda escritura

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Las tablets pierden señal; un mesero toca «Enviar a cocina» dos veces; un webhook de Rappi llega repetido; en el
futuro la caja operará sin conexión y sincronizará después. Con ids autoincrementales asignados por el servidor, un
reintento crea duplicados y el cliente no puede crear nada sin servidor. el-machin ya resolvía parte con una cola
en `localStorage`.

## Decisión

- Llaves primarias **UUIDv7** (ordenadas por tiempo, buenas para índices). El cliente puede generarlas.
  En Go con el paquete `uuid` de la librería estándar (`uuid.NewV7()`, nuevo en Go 1.27: sin dependencia); en
  PostgreSQL con `uuidv7()` (desde la 18) como valor por omisión; en TypeScript se elige la librería en la sesión 1.3.3.
- Toda petición que escribe acepta el encabezado `Idempotency-Key`; repetirla devuelve la misma respuesta.
- Folios legibles para personas (`MACH-20261127-003`, número de mesa, número de comanda) son **aparte** del id,
  únicos por sucursal y día.
- Webhooks externos se guardan con su id de origen y se procesan una sola vez.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **UUIDv7 + idempotencia (elegida)** | Reintentos seguros; base para sin conexión | Ids largos (se muestran folios) |
| Autoincremental (anterior) | Corto | Duplicados en reintentos; imposible crear sin servidor |
| ULID | Parecido a UUIDv7 | No es tipo nativo de PostgreSQL |

## Consecuencias

- **Positivas:** el sistema tolera redes malas desde el día uno.
- **Negativas:** guardar llaves de idempotencia (tabla con caducidad).
- **Revertir:** no aplica; es base del diseño.
