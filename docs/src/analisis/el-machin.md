# el-machin: app provisional de pedidos

**Qué es:** página única (`index.html`, ~1 750 líneas) donde el cliente arma su pedido y lo manda por WhatsApp,
más un panel de administración (`admin/index.html`) y una API en PHP sin base de datos: el menú es un JSON y cada
pedido es un archivo `datos/pedidos/AAAA-MM/FOLIO.json`. Corre en un VPS de Hostinger.

## Lo que funcionó (se lleva a Umami)

| Idea | Cómo está hoy | Cómo queda en Umami |
|---|---|---|
| **Menú guiado por datos, no por nombres** | Cada producto tiene `flujo` (`marisco`, `michelada`, `simple`), `cobro` (`tamano` o `pieza`), grupo de `sabores`, `picor`, `tostitos` | Productos con **grupos de modificadores** (mínimo y máximo de elecciones, obligatorio u opcional) y **variantes** de tamaño |
| **Matriz de precios por combinación** | Fila en `precios` por producto × marisco × sabor, con columnas kg/lt/medio/pieza; si el cliente elige 2+ mariscos se usa el precio `Mixto` | **Reglas de precio** por combinación de opciones, con la regla «Mixto» como caso de prueba obligatorio (`contracts/examples/pricing/`) |
| **Solo se ofrece lo que tiene precio** | Un marisco sin fila de precio no aparece | Disponibilidad derivada de las reglas de precio + bandera de agotado por sucursal |
| **Precio recalculado en el servidor** | `pedido.php` recalcula el total y marca «⚠️ revisar» si no coincide | El servidor siempre calcula; la app muestra una vista previa y un aviso si cambió |
| **Folio legible** | `MACH-AAAAMMDD-###` con contador y `flock` | Folio por sucursal y día (ADR-0013), separado del id |
| **WhatsApp como canal** | `wa.me` con el mensaje y el folio | Se conserva el enlace; después WhatsApp Business Cloud API para confirmaciones |
| **Tarifario de envío por distancia** | Tablas `normal` y `lluvia` (`hasta_km` → precio), redondeo a partir de 0.5 km, km extra después de la tabla, distancia en línea recta × `factor_calles` | **Zonas y tarifas** por sucursal con los mismos conceptos, más mapa y cálculo de ruta (ADR en la sesión 1.4.4) |
| **Mensaje al repartidor** | Plantilla del proveedor; efectivo vs transferencia cambia quién cobra qué | Entrega con forma de pago y cobro al repartidor modelados |
| **Catálogo de clientes** | Llave = últimos 10 dígitos del teléfono; varios domicilios; un domicilio nuevo si el texto cambia o está a más de 60 m | Clientes y domicilios con la misma regla de duplicados |
| **Pedido sin conexión** | Si falla el POST, se encola en `localStorage` y se reintenta | Idempotencia desde el día uno (ADR-0013) |
| **Respaldos del menú** | Cada guardado deja copia y se puede restaurar | Historial de versiones del menú |
| **Confirmación en cada acción** | Todo cambio pide confirmar en un modal | Patrón del sistema de diseño |
| **Estados del pedido** | `nuevo → confirmado → entregado`, `nuevo → cancelado` | Máquina de estados más completa (sesión 0.3.2) |

## Lo que no escala

- **La regla de precio está escrita dos veces** (`buscarPrecio` en JS y `buscar_precio` en PHP) y se mantienen
  iguales a mano. En Umami se calcula en un solo lugar y la vista previa se prueba con los mismos casos (ADR-0005).
- **Archivos JSON como base de datos:** sin consultas, sin reportes, sin varias personas editando a la vez.
- **Una sola contraseña de administrador**, sin roles.
- **Días y horarios de entrega fijos en `config`** (`jueves,viernes,sabado`): Umami necesita horarios por sucursal,
  días festivos y cierre manual.
- **Un solo restaurante**, sin sucursales.
- **Todo en un archivo HTML** con CSS y JS en línea: difícil de probar y de cambiar.

## Datos que hay que migrar (sesión 1.6.3)

- `menu-default.json` / `datos/menu.json`: productos, precios, mariscos, sabores, niveles de picor, tamaños,
  micheladas, extras, operadores, grupos, configuración. **Es la semilla del catálogo** (sesión 1.1.4).
- `datos/clientes.json`: clientes y domicilios (datos personales: pasan por `docs/datos/`, nunca al repo).
- `datos/envio.json`: tarifario.
- `datos/pedidos/`: historial (opcional, para reportes).
