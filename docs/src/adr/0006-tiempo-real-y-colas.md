# ADR-0006: Tiempo real con WebSocket y colas con River sobre PostgreSQL

- **Estado:** Propuesto
- **Fecha:** 2026-11-27

## Contexto

Las comandas deben llegar a cocina y barra al instante; el mesero debe ver cuando un platillo está listo; el cajero,
cuando entra un pedido en línea o de una plataforma. Además hay trabajo que no debe hacer esperar a nadie: timbrar
un CFDI, reintentar un webhook, descontar inventario, mandar un WhatsApp.

## Decisión

- **Tiempo real:** WebSocket servido por el mismo binario de Go, con canales por sucursal y por rol definidos en
  `contracts/asyncapi.yaml`. Entre varias instancias del servidor, los eventos se reparten con `LISTEN/NOTIFY` de
  PostgreSQL. Al reconectar, el cliente pide lo que se perdió (cada evento lleva número de secuencia).
- **Colas:** **River** (cola de trabajos para Go que vive en PostgreSQL): el trabajo se encola en la misma
  transacción que lo origina, así nunca se pierde ni se duplica.
- **Sin Redis** mientras no haga falta.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **WebSocket + LISTEN/NOTIFY + River (elegida)** | Un solo servicio de datos; trabajos transaccionales | `NOTIFY` tiene límite de tamaño (se manda el id, no el objeto) |
| Redis + colas | Muy conocido | Otro servicio que operar y respaldar; trabajos fuera de la transacción |
| NATS | Muy rápido | Otro servicio; se considera si hay muchas sucursales |
| Servicio externo (Pusher, Ably) | Nada que operar | Costo mensual; no funciona sin internet en el restaurante |

## Consecuencias

- **Positivas:** operar solo PostgreSQL + el binario; el mismo modelo funciona en el hub local.
- **Negativas:** River es una dependencia importante (se fija la versión).
- **Revertir:** la difusión está detrás de una interfaz en `internal/realtime`; se puede cambiar a NATS o Redis.
