# Operación: roles, modalidades y canales

Este documento es el mapa de cómo se trabaja en un restaurante con Umami. En la sesión 0.3.1 se completa con la
operación real de El Machín y cada flujo se vuelve un caso de uso (`CU-NNN`) en `docs/src/casos/`.

## Dos formas de atender (pueden convivir)

| Modelo | Quién toma la orden | Mesas | Cobro |
|---|---|---|---|
| **Servicio en mesa** | Mesero (tablet o celular) | Sí; una orden puede unir varias mesas | Al final; único o separado por cuentas |
| **Mostrador** | Cajero | No (número de turno o nombre) | Antes o después de preparar |

## Modalidades y canales

```text
Canal ──► sala · mostrador · web (apps/pedidos) · WhatsApp · teléfono · Rappi · Uber Eats · DiDi Food
Modalidad ──► comer aquí · para recoger · a domicilio
```

Cualquier canal puede llegar con cualquier modalidad que tenga sentido (una plataforma casi siempre es domicilio o
recoger). Todos terminan en el mismo flujo de cocina y caja.

## Flujo por rol (resumen)

### Cliente
1. Abre el menú (enlace de WhatsApp, QR en mesa o app).
2. Arma platillos con sus opciones; ve el precio al instante.
3. Elige recoger o domicilio; para domicilio da su ubicación y ve el costo del envío.
4. Elige horario (lo antes posible o programado) y forma de pago.
5. Recibe folio y confirmación; sigue el estado (recibido → en preparación → listo / en camino → entregado).
6. Pide su factura con el código del ticket.

### Mesero
1. Abre una orden en una o varias mesas, con número de comensales.
2. Captura artículos (con opciones y notas) y los **envía a cocina** por tiempos (entradas, fuertes).
3. Recibe aviso cuando algo está listo y lo entrega.
4. Divide la cuenta si se pide; pide la cuenta a caja o cobra en la mesa con terminal.

### Cocinero / Bartender
1. Ve en su pantalla solo las comandas de su estación, en orden de llegada, con el tiempo transcurrido.
2. Marca en preparación y listo (por artículo o comanda completa).
3. Puede marcar un producto como **agotado** y deja de ofrecerse en todos los canales.

### Cajero
1. Abre turno con fondo.
2. Toma órdenes de mostrador y teléfono; recibe y acepta los pedidos en línea y de plataformas.
3. Cobra cuentas con varios pagos, propina y descuentos autorizados; imprime ticket con código de factura.
4. Registra retiros y gastos; hace cortes parciales y el final.

### Repartidor
1. Ve las entregas asignadas, con mapa, teléfono, total y quién cobra qué.
2. Marca salida y entrega; registra el cobro si es en efectivo.

### Administrador
1. Mantiene menú, precios, opciones, estaciones, horarios y zonas de reparto.
2. Da de alta al personal y sus roles; registra dispositivos.
3. Autoriza cancelaciones y descuentos; ve reportes, inventario y facturas.

## Reglas transversales (a confirmar en 0.3.1)

- Un artículo ya enviado a cocina **no se borra**: se cancela con motivo y, según la configuración, con autorización.
- Un precio se congela al pedir el artículo.
- Un producto agotado desaparece de todos los canales al mismo tiempo (incluidas plataformas, fase 3).
- Las cancelaciones, descuentos, reaperturas de cuenta y retiros de caja quedan en la bitácora de auditoría.
