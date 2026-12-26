# Glosario

Este glosario **manda**: el mismo término significa lo mismo en la interfaz, la documentación, la base de datos y el
código (ADR-0016). Si un término nuevo aparece en una sesión, se agrega aquí primero.

| Español (interfaz y documentos) | Código (inglés) | Qué es |
|---|---|---|
| Empresa | `company` | El negocio que contrata Umami (dueño de los datos) |
| Sucursal | `branch` | Un local físico de la empresa, con su menú, horarios y personal |
| Usuario | `user` | Persona que entra al sistema |
| Rol | `role` | `SUP`, `ADM`, `CAJ`, `MES`, `COC`, `BAR`, `REP` |
| Asignación | `membership` | Un usuario en una sucursal, con sus roles y el permiso «Atender pedidos» |
| Dispositivo | `device` | Tablet, pantalla o caja registrada en la sucursal |
| Emparejar (un dispositivo) | `pair` | Darle a un equipo su token de dispositivo con el código que da el administrador |
| Código de emparejamiento | `pairing_code` | 8 caracteres (`K7QX-3M9P`) de un solo uso, válido 10 minutos |
| Sesión | `session` | Lo que queda después de entrar: con contraseña (`password`) o con PIN en un dispositivo (`pin`) |
| PIN | `pin` | 4 a 6 dígitos para entrar en un dispositivo de la sucursal; el primero lo pone el administrador y es temporal |
| Cambiar de usuario | `logout` (sesión `pin`) | Cerrar la sesión de PIN sin desemparejar el dispositivo |
| PIN temporal | `is_temporary` / `must_change_pin` | PIN que puso el administrador; con él solo se puede entrar y cambiarlo (`PIN_CHANGE_REQUIRED`) |
| Dispositivo pausado | `paused_until` | Dispositivo que no acepta PIN por 5 minutos tras 20 fallidos en 15 minutos |
| Permiso | `permission` | Lo que una ruta pide (`ManageStaff`, `ManageDevices`, `RequestApproval`, `DecideApprovals`, `Invite`); cada uno dice qué roles lo dan en una sucursal |
| Tabla de rutas | `routeTable` | La lista de todas las operaciones del contrato con lo que pide cada una; el router solo registra rutas desde ella |
| Datos ficticios / escena | `sampledata` / `scene` | Datos inventados que se cargan a propósito en la base de desarrollo recorriendo un flujo real de la API; cada flujo es una escena |
| Invitación | `invitation` | Enlace de un solo uso para agregar a una persona con correo a una sucursal |
| Área (de `apps/web`) | `area` | Parte de la app del personal para un trabajo: administración, caja, mesas, cocina y barra, reparto |
| Guarda | `beforeLoad` / `canEnter` | Revisión que hace `apps/web` antes de mostrar una pantalla: decide si se entra o a dónde se lleva a la persona; no da permisos (los da la API) |
| Autorización (del administrador) | `approval` | Permiso de un solo uso para una acción delicada (CU-024); va en `X-Approval-Token` |
| Boleto | `realtime ticket` | Llave de un solo uso que dura 30 segundos y con la que una pantalla abre el WebSocket. No confundir con la comanda (`ticket` de cocina) |
| Enlace de seguimiento | `tracking_token` | El enlace con el que el cliente sigue su pedido, sin cuenta. Lo genera su celular y vence 7 días después del día de entrega (ADR-0033) |
| Zona | `area` | Parte del local (terraza, salón) |
| Mesa | `table` | Mesa física con número |
| Categoría | `category` | Sección del menú (Ceviches, Aguachiles, Bebidas) |
| Producto / platillo | `product` | Lo que se vende |
| Presentación (antes «variante» o «tamaño») | `variant` | Cómo se vende un producto, con su propio precio (½ litro, litro, kilo, pieza); la pantalla y el contrato dicen «presentación» desde la 1.3.1 |
| Grupo de opciones | `modifier_group` | Pregunta al pedir (¿qué marisco?, ¿qué sabor?, ¿picor?), con mínimo y máximo |
| Opción | `modifier` | Respuesta de un grupo (Camarón, Pulpo; Rojo, Verde, Negro) |
| Regla de precio | `price_rule` | Precio según la combinación de variante y opciones (incluye la regla «Mixto») |
| Estación | `station` | Dónde se prepara (cocina fría, cocina caliente, barra) |
| Turno | `shift` | Periodo de una caja, de la apertura al corte final |
| Orden | `order` | Un servicio completo: una mesa, un pedido de mostrador, un pedido en línea |
| Modalidad | `service_mode` | Comer aquí (`dine_in`), para recoger (`pickup`), a domicilio (`delivery`) |
| Canal | `channel` | De dónde vino la orden: sala, mostrador, web, WhatsApp, teléfono, Rappi, Uber Eats, DiDi |
| Cuenta | `check` | Lo que paga una persona o grupo dentro de una orden (cobro único o separado) |
| Artículo (de la orden) | `order_item` | Un platillo pedido, con sus opciones, cantidad, notas y precio congelado |
| Comanda | `ticket` | Conjunto de artículos enviados juntos a una estación |
| Pago | `payment` | Un cobro aplicado a una cuenta (efectivo, tarjeta, transferencia…) |
| Propina | `tip` | Importe voluntario aparte del consumo |
| Corte | `cash_count` | Arqueo parcial (X) o final (Z) de un turno |
| Cliente | `customer` | Quien pide en línea o se registra; se identifica por teléfono |
| Domicilio | `address` | Dirección de entrega de un cliente, con coordenadas |
| Tarifario de envío | `delivery_rate_table` y sus renglones (`band`) | Precio del envío según los kilómetros cobrados: una tabla normal y una de lluvia por sucursal |
| Factor de calles | `street_factor_permille` | Por cuánto se multiplica la línea recta para acercarse a la distancia por calle (1300 = 1.3) |
| Kilómetros cobrados | `charged_km` | La distancia por calle en kilómetros enteros: desde medio kilómetro se cobra el siguiente, y al menos uno |
| Distancia máxima | `max_km` | Hasta dónde calcula el envío la sucursal; más lejos queda por confirmar. Nula = sin límite |
| Punto de entrega | `location` (`address_lat`, `address_lng`) | El punto que el cliente marca en el mapa; con él se calcula el envío. No sustituye a la dirección escrita |
| Entrega | `delivery` | El viaje de una orden a domicilio, con su repartidor |
| Repartidor | `courier` | Propio o de un proveedor externo |
| Factura | `invoice` | CFDI 4.0 timbrado por el PAC |
| Factura global | `global_invoice` | CFDI de las ventas al público en general de un periodo |
| Folio | `folio` | Número legible de una orden (`MACH-20261127-003`), aparte del id |
| Alias del cliente | `customer.nickname` | Nombre libre con el que el personal reconoce al cliente («Mamá de Sofi, primaria»); reemplaza los «grupos» de el-machin |
| Quién atendió | `order.taken_by` | Persona del personal que confirmó o capturó la orden |
| Orden programada (al cliente: «pedido programado») | `order.scheduled_for` | Orden con día y hora de entrega elegidos; se prepara antes de esa hora |
| Hora estimada | `promised_from`, `promised_to` | Rango que se le promete al cliente («entre 14:00 y 14:10»); se puede cambiar con aviso |
| Fondo de caja | `shift.opening_float` | Efectivo con el que se abre el turno para dar cambio |
| Salida de caja | `cash_movement` (`out`) | Efectivo que sale del turno: pago a proveedor, envío al repartidor, retiro |
| Liquidación del repartidor | `courier_settlement` | Lo que el repartidor paga al negocio o el negocio le paga por una entrega |
| Bloqueo de disponibilidad | `availability_block` | Producto u opción agotada en un rango de días; se mide por día de entrega |
| Instantánea del menú (en pantalla: «versión del menú») | `menu_snapshot`, `menu_version` | Versión completa del menú que se guarda en cada «Guardar» y se puede restaurar; `menu_version` es su número |
| Llave de idempotencia | `idempotency_key` | Identificador que manda el cliente en cada escritura (`Idempotency-Key`): repetirla devuelve la misma respuesta sin repetir el efecto |
| Día de operación (en el contrato: `business_date`) | `business_date` | El día que cuenta una sucursal: empieza a la hora que ella dice (05:00 de fábrica) y no coincide siempre con el del calendario |
| Vista previa de precio | `priceItem`, `offeredOptions` | El precio y las opciones que calcula la pantalla (`@umami/domain`) con los mismos casos que el servidor; el que vale es el del servidor |
| Cotización | `quote` | Precio de un carrito que calcula el servidor sin guardar nada (`POST …/quotes`) |
| Evento de dominio | `domain_event` | Registro de cada transición, escrito en la misma transacción; alimenta el tiempo real |
| Retenido («Esperando transferencia») | `held` | Pedido confirmado que no pasa a la cocina hasta que llega su transferencia por adelantado o lo autoriza el administrador; se calcula, no se guarda |
| Acción disponible | `available_actions` | Lo que una persona puede hacer ahora con un pedido, según cómo va y sus permisos; el panel pinta un botón por cada una |
| Devolución pendiente | `refund_cents`, `payments.kind = refund` | Dinero de un pedido cancelado que falta regresar |
| Lo que falta pagar | `due_cents` (cliente), `balance_cents` (restaurante) | No siempre son iguales: en efectivo a domicilio, el cliente le debe todo al repartidor aunque este ya le haya pagado al restaurante |
| Bitácora de auditoría | `audit_log` | Registro permanente de las acciones delicadas (antes, después, motivo y quién autorizó) |
| Aviso al cliente | `notice` | Mensaje preparado para el cliente (WhatsApp) sobre el estado de su pedido |
| Caja registradora | `cash_register` | Una caja; cada turno pertenece a una |
| Condición de regla de precio | `price_rule_condition` | Lo que debe cumplir una combinación para que aplique una regla (incluye una opción, cuenta N, cuenta N o más) |
| Tabla de precios | `PriceTable` (`@umami/domain`) | Cómo se ven y se editan las reglas de un producto: una columna por presentación, una fila por combinación y el importe en cada celda (ADR-0028); lo que se guarda siguen siendo las reglas |
| Fila de precios | `PriceRow` | Una combinación de condiciones de la tabla («Pescado», «Mixto», «Cualquier combinación») con su precio en cada presentación; una celda vacía no se vende |
| Crear filas faltantes | `addMissingRows` | Agregar, vacías, las filas de las opciones de un grupo que no tienen la suya, para ponerles precio o quitarlas |
| Precio propio (de la sucursal) | `branch_price_overrides` | Otro importe para una regla en una sucursal, con las mismas condiciones de la empresa |
| Ajuste de sucursal | `branch_products` / `branch_price_overrides` | Lo que una sucursal cambia del menú de la empresa: qué productos vende, dónde se preparan y otro precio para una regla |
| Número de evento | `seq`, `head_seq` | Número de cada evento, seguido y sin huecos en su empresa, en el orden en que se confirmaron los cambios. Una pantalla que vuelve pide lo que siguió al último que recibió (`since_seq`) |
| Canal (del tiempo real) | `channel` | Tema al que se suscribe una pantalla, como los pedidos de una sucursal (`branch.<id>.orders`). El servidor da solo los que le tocan a la persona |
| Latido | `heartbeat` | Mensaje que manda el servidor cada 25 segundos: la conexión sigue viva. En ese momento también revisa la sesión y los permisos |
| Volver a sincronizar | `resync_required` | Aviso de que faltaron demasiados eventos para reenviarlos: la pantalla pide el estado completo por la API |
| Autorización del administrador | `approval_token` | Permiso de un solo uso que da el administrador con su PIN para una acción delicada (CU-024) |
| Tarifa de lluvia | `rain_rate` (`rain`) | Tabla de envío que aplica cuando el proveedor la pide. Se enciende por un tiempo y se apaga sola (`rain_until`); solo cuenta para entregas del día en curso |
| Página de pedidos | `storefront` | La página pública de una sucursal donde el cliente ve el menú y pide (`apps/pedidos`, ADR-0029) |
| Dirección (de la página de pedidos) | `slug` | La parte del enlace que identifica a la sucursal (`/la-ola-centro`): única en todo Umami. No es el **domicilio** de entrega |
| Marca (del restaurante) | `brand` (`logo_url`, `brand_color`) | El logo y el color de la empresa que lleva su página de pedidos |
| Precio desde | `from_price_cents` | El precio más bajo al que hoy se puede pedir un producto, con lo que no está agotado; lo calcula el servidor («desde $150.00») |
| Hoja del platillo | `ProductSheet` (sobre `Sheet` de `@umami/ui`) | Donde el cliente arma un platillo en la página de pedidos: presentación, opciones, nota y cantidad (`?producto=<id>`, CU-042) |
| Horario (de pedidos en línea) | `service_hours` | Un rango de un día de operación en que una sucursal recibe pedidos de una modalidad («de 13:00 a 17:00, cada 30 minutos»); puede cruzar la medianoche |
| Hora (que elige el cliente) | `slot` (`OrderSlot`) | Una hora disponible de un horario, como «jueves, 13:30» |
| Hora de corte | `cutoff_time` | Hasta qué hora del día anterior se puede pedir para un día; no aplica a los pedidos del mismo día (ADR-0030) |
| Lo antes posible | `asap` | Pedido sin hora elegida; solo mientras corre un horario de hoy |
| Día cerrado | `closed_day` | Día en que la sucursal no recibe pedidos en línea |
| Día de entrega | `delivery_date` | El día de operación en que se entrega una orden; con su menú y lo agotado de ese día se revisa. No es el del folio, que es el día en que se recibió |
| Envío por confirmar | `delivery_fee_cents: null` | Pedido a domicilio sin costo de envío: el cliente no marcó su punto, la sucursal no tiene tarifario o está más lejos que su distancia máxima. Lo dice el restaurante |
| Domicilio recordado | `SavedAddress` | Domicilio que el cliente pidió guardar en su dispositivo (hasta 3, apagado de fábrica) |
| Tu pedido (el carrito) | `CartSheet`, `?paso=pedido` | Donde el cliente revisa lo que agregó antes de enviarlo; se guarda en su dispositivo (ADR-0031) |
| Extra sugerido | `suggestedExtras` | Producto de un solo precio y sin preguntas que se agrega con un toque al revisar el pedido |
| Confirmar pedido (checkout) | `CheckoutSheet`, `?paso=confirmar` | Donde el cliente dice cómo, para cuándo y a nombre de quién, y envía |
| Envío pendiente | `PendingOrder` | Pedido que se mandó y del que no hubo respuesta: solo se puede repetir igual, con la misma llave, y caduca a las 3 horas o a la hora elegida |
| Envío caducado | `ExpiredOrder` | Envío pendiente que ya no se puede repetir. Con su enlace de seguimiento se averigua si el pedido llegó |
| Revisión (del pedido) | `revision` | Número que sube con cada cambio que ve el cliente; la página descarta una respuesta con uno menor |
| Cuenta para transferir | `transfer_account` | Banco, titular y CLABE de la sucursal. Se enseña solo a quien paga por transferencia y todavía le toca pagar |
| Día no disponible | `unavailable_days` | Día con horario que ahora no se puede elegir, con su motivo: cerrado, pasó el corte o ya no quedan horas |
| Pausar los pedidos en línea | `pause` / `paused` | Dejar de recibir pedidos de la web hasta reanudar, sin tocar los que ya llegaron |
| Pedido (antes de enviarlo) | `order` (`OrderLine`) | Lo que el cliente va agregando en la página de pedidos; cada platillo armado es una línea. En la pantalla se dice «Tu pedido», no «carrito» |

## Términos que **no** se usan

- **«Pedido»** solo en la interfaz del cliente («Tu pedido»). En el sistema es **orden**. El esquema anterior usaba
  `pedidos` para los artículos, y el-machin para la orden completa: por eso se evita.
- **«Tipo de orden»**: se separa en **modalidad** y **canal**.
