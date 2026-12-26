# 25 dic 2026 · Confirmación y seguimiento

**Sesión:** 1.4.6 · **Área:** pedidos, api, dominio, bd, contratos, ui, docs

## Qué se hizo

- **Confirmación completa:** folio, platillos, totales, cuenta para transferir con «Copiar CLABE», «Mandar pedido por
  WhatsApp» y «Seguir mi pedido».
- **Página de seguimiento** (`/seguimiento/<enlace>`, CU-003): estado, pasos y datos para transferir; se actualiza sola.
- **Enlace de seguimiento:** lo genera el celular y el servidor guarda su huella. No enseña datos de la persona (contrato
  0.11.0, migración `00018`).
- **Cuenta y WhatsApp por sucursal:** se guardan con la configuración de pedidos en línea; la CLABE se revisa con su dígito
  verificador y cambiarla archiva la anterior.
- **Reintento automático** del envío al volver la señal o la pantalla. Un envío caducado pregunta si el pedido llegó.
- **`@umami/ui`:** `LinkButton`, y `StatusBadge` acepta otro texto e ícono.
- **Datos ficticios:** escena `seguimiento`.
- **Revisión:** sin bloqueantes; se corrigieron los cinco hallazgos. Lo de más peso: cerrar el aviso de un envío caducado
  perdía el pedido, una consulta colgada detenía el seguimiento sin avisar y el reintento movía al cliente de donde estaba.

## Decisiones

- [ADR-0033](../adr/0033-confirmacion-y-seguimiento-del-pedido.md): enlace generado por el celular, consulta cada 15 segundos
  y cuenta en su propia tabla.
- **«Lo antes posible» se repite solo durante 30 minutos**; con hora elegida, mientras el envío no caduque.
- **El WhatsApp es un campo aparte** del teléfono, y **el enlace vence 7 días después del día de entrega**.
- **Una orden aceptada que se paga por adelantado dice «esperando tu transferencia»**, porque todavía no se registran pagos.

## Verificación

- `gofmt` vacío, `go vet` y todas las pruebas de Go con `-race` contra PostgreSQL, sin bases de prueba sobrantes.
- `pnpm turbo run lint test build` (20 de 20; 207 pruebas en `apps/pedidos`), Prettier, contrato y `mdbook build docs`.
- **«Terminada cuando»:** en Chrome simulando un celular, con el servidor y la base reales, un pedido enviado sin red llegó con
  folio al volver la señal y se siguió por su enlace, que cambió de estado solo.
- **No se probó** en un celular real (P-097) ni con lector de pantalla (P-101). «En preparación», «listo» y «en camino» solo con
  respuestas simuladas (P-114). `datos-ficticios.sh` no se corrió en la base de desarrollo: la escena pasó en una base desechable.

## Pendientes

P-114 y P-115 (agendados en la 1.5.2 y la 1.5.1), P-116 (nuevo) y P-117 (agendado en la 1.6.1); P-104 y P-109 (cerrados);
P-079, P-097, P-101, P-102, P-108 y P-110 (ampliados).
