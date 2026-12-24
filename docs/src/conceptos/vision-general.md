# Visión general del sistema

Umami es el sistema con el que un restaurante **recibe, prepara, cobra, entrega y factura** cada orden, venga de
donde venga: la mesa, el mostrador, la web, WhatsApp, el teléfono o una plataforma de reparto.

## Qué resuelve

1. **Un solo lugar para todas las órdenes.** Hoy los pedidos de WhatsApp, los de Rappi y los de la mesa viven en
   lugares distintos. En Umami todos son órdenes de la misma sucursal, con el mismo flujo hacia cocina y caja.
2. **La cocina sabe qué hacer y en qué orden.** Cada artículo va a su estación (cocina fría, caliente, barra) en
   cuanto se envía, con tiempos y alertas.
3. **La caja cuadra.** Turnos, pagos múltiples, propinas, cortes; dinero en centavos exactos.
4. **El cliente pide fácil.** Menú en el celular con las opciones reales (marisco, tamaño, sabor, picor), recoger o
   domicilio con tarifa por distancia, y seguimiento del pedido.
5. **Facturar no es un trámite.** El cliente se factura solo con el código de su ticket; lo que no se factura va a
   la factura global.
6. **El dueño ve el negocio.** Ventas por día, platillo, mesero y canal; inventario y mermas.

## Fases

| Fase | Qué entrega | Quién lo usa |
|---|---|---|
| 0 · Cimientos | Entorno, marca, sistema de diseño, operación documentada, contratos base | Benjamín |
| 1 · Pedidos en línea | Reemplazo de el-machin: menú, pedidos, envío, recepción en tiempo real | Clientes y encargado de El Machín |
| 2 · Punto de venta | Mesas, mostrador, cocina, barra, caja, cortes, impresión, inventario | Todo el personal de El Machín |
| 3 · Integraciones | CFDI, pagos en línea y terminales, plataformas de reparto, repartidores, app móvil, sin conexión | El Machín completo |
| 4 · SaaS | Otras empresas y sucursales, planes, lealtad, reservaciones, analítica | Otros restaurantes |

**Dónde va (2026-12-24):** fase 1. Los sprints 1.1 (base de datos, multiempresa y catálogo), 1.2 (autenticación y
permisos) y 1.3 (API del catálogo y administración del menú) están cerrados: existen el backend, la base de datos, los
contratos y la primera app, `apps/web`, con la entrada del personal y el editor del menú. Sigue el 1.4 (web de pedidos).
Lo que ya existe y cómo encaja está en [Arquitectura](arquitectura.md#lo-que-existe-hoy).

## Lo que Umami no es (por ahora)

- No es contabilidad (exporta a contabilidad).
- No es nómina.
- No es un marketplace de restaurantes: cada restaurante tiene su propia web de pedidos.
