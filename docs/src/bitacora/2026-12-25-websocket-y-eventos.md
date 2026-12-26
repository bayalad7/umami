# 25 dic 2026 · WebSocket y eventos

**Sesión:** 1.5.1 · **Área:** api, dominio, bd, contratos, paquetes, pedidos, web, docs

## Qué se hizo

- **Servidor de tiempo real** (`internal/realtime`, `GET /v1/realtime`): boletos de un solo uso, canales según el rol,
  reparto entre instancias con `LISTEN/NOTIFY`, latidos, reenvío de lo perdido y cierre limpio.
- **Eventos** (migración `00019`, `internal/events`): `order.received` se escribe en la misma transacción que la orden;
  `tracking.updated` avisa a quien sigue su pedido y `session_ended` corta la conexión al cerrarse la sesión.
- **Cliente** (`openRealtime` en `@umami/api-client`): tipos generados desde `asyncapi.yaml`, reconexión y reenvío.
- **Seguimiento:** se actualiza en vivo; sin conexión, sigue preguntando cada 15 segundos.
- **Contratos:** eventos 0.3.0 y REST 0.12.0.
- **Datos ficticios:** escena `eventos`.
- **Documentación:** ADR-0034, capítulo 7 de la guía de Go (goroutines, canales y `select`), conceptos y diagramas.
- **Revisión:** ocho hallazgos, todos corregidos. Lo de más peso: si fallaba la lectura del pedido de un cliente, el
  personal no recibía el evento; una conexión que se estaba cerrando podía aceptar mensajes después del que faltó, y la
  app podía dar por recibido un número que todavía no le llegaba. No había tope de conexiones abiertas.

## Decisiones

- [ADR-0034](../adr/0034-tiempo-real-eventos-y-reconexion.md): un contador por empresa que se toma al final de la
  transacción; el cliente no ve ese número; se guardan todos los eventos y se reenvían hasta 1 000.
- Una conexión abierta no cuenta como uso de la sesión; cada latido (25 s) revisa que siga vigente.
- **Tope de 10 conexiones por sesión y por pedido:** al abrir la 11 se cierra la más antigua.
- No hay mensaje `resume`: `subscribe` lleva `since_seq`.
- Los eventos del menú (P-077) pasan a la 1.5.3.

## Verificación

- `gofmt` vacío, `go vet` y todas las pruebas de Go con `-race` contra PostgreSQL, sin bases de prueba sobrantes.
- `pnpm turbo run lint test build` (20 de 20), Prettier, contrato y `mdbook build docs`.
- **«Terminada cuando»:** `go test -race` pasa y un cliente desconectado recupera los eventos que perdió.
- **No se probó** el apagado con una pantalla trabada de verdad (P-120) ni un celular real (P-097).
  `datos-ficticios.sh` no se corrió en la base de desarrollo: la escena pasó en una base desechable.
- **El CI falló en el primer commit (`d5e0fd2`)** por `TestTooManyMissedEventsAskForAResync`: recorría un `map`, que Go
  recorre en un orden distinto cada vez, y uno de sus casos agrega un evento. Era error de la prueba, no del servidor;
  ahora usa una lista. Ninguna otra prueba de Go que recorre un `map` depende del orden.

## Pendientes

P-119 y P-120 (nuevos); P-048, P-103 y P-115 (cerrados); P-077 (agendado en la 1.5.3); P-035 (a la 1.5.2); P-068, P-079,
P-097 y P-117 (ampliados).
