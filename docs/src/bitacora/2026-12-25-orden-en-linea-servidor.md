# 25 dic 2026 · La orden en línea en el servidor

**Sesión:** 1.4.3 · **Área:** api, dominio, bd, contratos, docs, infra

## Qué se hizo

- **Contrato 0.8.0:** 8 rutas de pedidos en línea (horarios disponibles, crear la orden, configuración, pausa y días
  cerrados), los errores `PRICE_CHANGED`, `PAYMENT_NOT_ACCEPTED` y `HOURS_OVERLAP`, y casos compartidos de horarios en
  dos negocios (`contracts/examples/ordering/`, 23 casos).
- **Horarios (CU-025, CU-035):** paquete `internal/ordering`, migración `00014`, permiso `ManageOnlineOrdering` y la
  semilla con `--ordering`.
- **La orden (CU-001, CU-002, CU-034):** migración `00015`, creación sin sesión con la llave de idempotencia en la orden,
  precio, nombres e impuestos congelados, folio por sucursal y día, y la escena `ordenes` de los datos ficticios.
- **Revisión:** sin bloqueantes; se corrigieron los nueve hallazgos (migración `00016`). Lo de más peso: se podían
  guardar horarios sin forma de pago y se rechazaban teléfonos copiados de los contactos.
- **CI:** las pruebas de Go corren cuando cambia cualquier caso compartido de `contracts/examples/`.

## Decisiones

- [ADR-0030](../adr/0030-pedidos-en-linea-horarios-y-orden.md): horarios por rangos, hora de corte, llave en la orden,
  precio cambiado y folio.
- **Corte de las 21 h (P-031):** hasta esa hora se aceptan pedidos programados para el siguiente día de servicio; el mismo
  día se puede pedir en la mañana.
- A domicilio, el envío queda «por confirmar» hasta la 1.4.5.

## Verificación

- `gofmt` vacío, `go vet` y `sqlc diff` sin diferencias; pruebas de Go con `-race` contra PostgreSQL.
- `pnpm turbo run lint test build` (20 de 20), Prettier, contrato (100 respuestas; 65 de 70 operaciones implementadas) y
  `mdbook build docs`. Quedan 0 bases de prueba; no se creó nada en Docker.
- **«Terminada cuando»:** cumplido (se crea dentro del horario, fuera se rechaza y repetir con la misma llave no duplica,
  también con ocho envíos simultáneos).
- No hay pantalla todavía: se probó por la API.

## Pendientes

P-102, P-103, P-104 y P-105 (nuevos); P-031, P-090 y P-098 (cerrados); P-069 y P-079 (ampliados).
