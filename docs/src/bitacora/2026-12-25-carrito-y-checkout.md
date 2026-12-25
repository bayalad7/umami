# 25 dic 2026 · Carrito y checkout

**Sesión:** 1.4.4 · **Área:** pedidos, api, dominio, contratos, ui, docs

## Qué se hizo

- **Carrito (CU-043):** se guarda en el dispositivo por sucursal; se cambia, se quita, se ajusta la cantidad y se sugieren
  extras. Si el menú cambió, dice qué platillo se agotó, cambió o ya no está.
- **Checkout:** recoger o domicilio, día y hora del servidor, datos, pago, nota y total cotizado. Si el precio cambia,
  enseña los dos totales y pide confirmar.
- **Envío sin duplicados (CU-034):** el envío se guarda antes de mandarse y sin respuesta solo se puede repetir igual,
  también después de recargar.
- **Contrato 0.9.0:** los horarios dicen la hora de corte y por qué falta un día (cerrado, pasó el corte o ya no quedan
  horas), con sus casos compartidos.
- **`@umami/ui`:** `Notice`.
- **Revisión:** sin bloqueantes; se corrigieron los once hallazgos. Lo de más peso: un envío sin respuesta no caducaba, un
  rechazo se perdía si el cliente cerraba la hoja y «se acabó» se quedaba pegado.

## Decisiones

- [ADR-0031](../adr/0031-carrito-y-envio-del-pedido.md): carrito en el dispositivo y envío con la misma llave.
- **Un envío sin respuesta caduca a las 3 horas**, o a la hora elegida si llega antes (Benjamín).
- Los extras salen del menú; los datos del cliente no se guardan salvo mientras un envío no tiene respuesta.
- Los datos para transferir quedan para la 1.4.6 (P-109); por ahora dice que los manda el restaurante.

## Verificación

- `gofmt` vacío, `go vet` y `sqlc diff` sin diferencias; pruebas de Go con `-race` contra PostgreSQL.
- `pnpm turbo run lint test build` (20 de 20; 114 pruebas en `apps/pedidos`), Prettier, contrato y `mdbook build docs`.
- **«Terminada cuando»:** en Chrome simulando un celular, contra la API y PostgreSQL reales: tres envíos, dos respuestas
  perdidas y una recarga dejaron una sola orden. **No se probó en un celular real** (P-097).
- El JavaScript pasó de 163 a 174 kB comprimido; el tiempo de carga no se volvió a medir con Lighthouse (P-110).
- No se probó con un lector de pantalla (P-101).

## Pendientes

P-106 a P-110 (nuevos); P-079 y P-101 (ampliados); P-097 (reprogramado al piloto).
