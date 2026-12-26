# ADR-0006: Tiempo real con WebSocket y colas con River sobre PostgreSQL

- **Estado:** Aceptado — sesión 0.1.1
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
- **Librería de WebSocket:** `github.com/coder/websocket` (la librería estándar de Go no trae WebSocket); mínima,
  usa `context` y `net/http` sin envoltorios.
- **River sigue en versiones 0.x** (v0.4x al 2026-11-27): puede romper compatibilidad entre versiones menores, así que
  se fija la versión exacta en `go.mod` y se actualiza a propósito, leyendo su CHANGELOG.
- **Sin Redis** mientras no haga falta.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **WebSocket + LISTEN/NOTIFY + River (elegida)** | Un solo servicio de datos; trabajos transaccionales | `NOTIFY` tiene límite de tamaño (se manda el id, no el objeto) |
| Redis + colas | Muy conocido | Otro servicio que operar y respaldar; trabajos fuera de la transacción |
| NATS | Muy rápido | Otro servicio; se considera si hay muchas sucursales |
| Cola propia con `SELECT … FOR UPDATE SKIP LOCKED` | Sin dependencia | Reintentos, programación, prioridades y limpieza escritos a mano |
| `gorilla/websocket` o `golang.org/x/net/websocket` en lugar de `coder/websocket` | Muy conocidos | API sin `context`; `x/net/websocket` no cubre bien el protocolo |
| Servicio externo (Pusher, Ably) | Nada que operar | Costo mensual; no funciona sin internet en el restaurante |

## Consecuencias

- **Positivas:** operar solo PostgreSQL + el binario; el mismo modelo funciona en el hub local.
- **Negativas:** River es una dependencia importante (se fija la versión).
- **Revertir:** la difusión está detrás de una interfaz en `internal/realtime`; se puede cambiar a NATS o Redis.

## Cómo quedó en la sesión 1.5.1

`github.com/coder/websocket` v1.8.17 y `internal/realtime`. Cómo se numeran los eventos, qué se reenvía al reconectar y qué pasa
con una conexión cuando cambia su sesión está en el [ADR-0034](0034-tiempo-real-eventos-y-reconexion.md). River llega en la 2.6.2.
