# 26 dic 2026 · Estados del pedido en línea

**Sesión:** 1.5.2 · **Área:** api, dominio, bd, contratos, pedidos, docs

## Qué se hizo

- La máquina de estados del pedido en línea como una tabla en `internal/ordering`: 17 acciones, con su permiso y, en las
  delicadas, la autorización del administrador.
- Guardado en una sola transacción con candado: pedido, artículos, entrega, pagos, autorización gastada, bitácora de
  auditoría y eventos. Migración `00020` (`payments` y `audit_log`).
- La API para el personal: lista y detalle de pedidos y una ruta por acción. Contrato REST 0.13.0 (94 de 97 operaciones) y
  de eventos 0.4.0.
- La página de seguimiento enseña los diez estados, la hora estimada, lo que falta pagar, el motivo y la hora de cada paso.
- Escena `estados` de los datos ficticios, ADR-0035 y guía `aprendizaje/go/08`.
- `/revisar`: cinco hallazgos, todos corregidos. Cambiar a efectivo a domicilio solo antes de entregar; hora estimada de
  hasta 3 horas; al rechazar, la entrega queda cancelada; el motivo se documenta como texto libre que puede traer datos del
  cliente; y cobrar de otra forma que la elegida queda para la 2.4.2.

## Decisiones

- Hasta que haya pantalla de cocina (2.3), quien atiende avanza el pedido completo.
- Las transferencias se confirman sin turno abierto hasta la 2.1; se guarda quién y cuándo.
- Al entregar o salir a entregar se pregunta si se recibió el dinero y se guarda como pago; a domicilio, lo que paga el
  repartidor, sin el envío.
- Un pedido sin costo de envío no se puede confirmar hasta la 1.5.5.
- Cancelar un pedido pagado deja la devolución pendiente; marcarla devuelta pide el PIN del administrador.
- Con el panel de pedidos abierto, la sesión con PIN no se cierra por falta de uso (parte de P-035, para la 1.5.3).
- Fuera de esta sesión: cancelar o cambiar un solo platillo (2.3), reabrir (2.4), y los avisos «sin atender» y «retrasado»
  con los mensajes de WhatsApp (1.5.3).

## Verificación

- Go: `gofmt` sin archivos, `go vet` y todas las pruebas con `-race` contra PostgreSQL; no quedó ninguna base `umami_test_…`.
- Contratos: `lint` y `test` (142 respuestas, 30 mensajes reales, 15 permisos).
- TypeScript: `lint`, `test` y `build` de lo que cambió y de lo que depende de ello; Prettier sin diferencias.
- Documentación: `mdbook build` sin enlaces rotos (avisa la diferencia de versiones de `mdbook-mermaid`, sin efecto).
- La página y los diagramas se revisaron en Firefox con un servidor simulado.
- La base de desarrollo `umami` todavía no tiene la migración `00020`: la aplica `levantar.sh`.

## Después del cierre

- El CI del commit de la sesión falló en «sqlc diff»: al corregir la revisión cambió el comentario de una columna en la
  migración `00020` y no se corrió `sqlc generate`. Se regeneró `sqlcgen/models.go` (solo un comentario) y el CI quedó en
  verde.
- `/cerrar-sesion` corre ahora `sqlc diff` cuando cambian las consultas o las migraciones.

## Pendientes

P-121 y P-122 (agendado) nuevos; P-007 ampliado; P-035 movido al piloto (1.6.4); P-074 y P-114 cerrados.
