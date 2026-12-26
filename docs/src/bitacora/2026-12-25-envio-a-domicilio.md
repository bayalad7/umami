# 25 dic 2026 · Envío a domicilio

**Sesión:** 1.4.5 · **Área:** pedidos, api, dominio, bd, contratos, docs, infra

## Qué se hizo

- **Tarifario por sucursal:** tablas normal y de lluvia, kilómetros extra, factor de calles y distancia máxima. La lluvia
  la encienden el administrador o el cajero y se apaga sola (migración `00017`, permisos `ManageDelivery` y `SetRainRate`).
- **Costo en el servidor:** `internal/delivery` calcula distancia, kilómetros y precio; la orden los guarda. Si el envío
  cambió antes de enviar, no se crea y el cliente acepta el nuevo (contrato 0.10.0, 71 de 76 operaciones).
- **En la página de pedidos (CU-044):** marcar el domicilio en un mapa o con el GPS, ver el costo antes de enviar y
  recordar hasta 3 domicilios en el dispositivo, si el cliente lo pide.
- **Semilla y datos ficticios:** `--delivery` y `--origin`, y la escena `envios`. La ubicación real de El Machín que dio
  Benjamín vive en `docs/datos/`, fuera de git.
- **Revisión:** sin bloqueantes; se corrigieron los cinco hallazgos. Lo de más peso: una ubicación del celular que llegaba
  tarde podía cambiar el domicilio ya elegido, y un mapa sin calles se daba por bueno.

## Decisiones

- [ADR-0032](../adr/0032-mapa-y-distancia-del-envio.md): MapLibre con OpenFreeMap y línea recta por factor de calles.
- **La lluvia dura 2 horas de fábrica** y solo aplica a entregas del día de operación en curso.
- **Sin ubicación, sin tarifario o demasiado lejos**, el pedido se acepta con el envío por confirmar.
- **Recordar domicilios** está apagado de fábrica (cambia el ADR-0031 §7).
- Se cobra al menos 1 km y nunca hay precio a más de 200 km.

## Verificación

- `gofmt` vacío, `go vet` y todas las pruebas de Go con `-race` contra PostgreSQL, sin bases de prueba sobrantes.
- `pnpm turbo run lint test build` (20 de 20; 150 pruebas en `apps/pedidos`), Prettier, contrato y `mdbook build docs`.
- Los 48 casos del tarifario, en dos negocios, los pasan Go y la implementación de referencia.
- **«Terminada cuando»:** en Chrome simulando un celular, con el servidor, la base y el mapa reales, el costo de la pantalla
  fue el de la orden guardada. También se comprobó el mapa bloqueado y sin calles.
- **No se probó** en un celular real (P-097), con lector de pantalla (P-101) ni la semilla en Windows (P-017).

## Pendientes

P-111 (agendado en la 1.5.3), P-112 y P-113 (nuevos); P-007, P-079, P-094, P-097, P-101, P-102 y P-110 (ampliados).
