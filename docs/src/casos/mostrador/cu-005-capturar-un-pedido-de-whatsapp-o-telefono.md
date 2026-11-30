# CU-005 · Capturar un pedido de WhatsApp o teléfono

- **Rol:** Cajero (quien atiende los pedidos) · **Canal / modalidad:** WhatsApp o teléfono / recoger y domicilio · **Sprint:** 1.5 (pantalla de captura en `apps/web`, sesión 1.5.3) · **Estado:** Validado con El Machín

## Situación

Muchos clientes no usan la web: le escriben directo a uno de los cuatro o llaman. Hoy ese pedido se copia a mano al
grupo de WhatsApp, y ahí nacen los **errores al anotar** (el problema que más duele hoy, CU-026).

## Pasos

1. Toca «Nuevo pedido» y elige el canal: «WhatsApp» o «Teléfono».
2. Busca al cliente por teléfono o por **alias** («Mamá de Sofi, primaria»); si no existe, lo da de alta con
   teléfono, nombre y alias.
3. Elige la modalidad y, si es a domicilio, el domicilio guardado o uno nuevo; Umami calcula el envío.
4. Captura los platillos con las mismas pantallas de opciones que la web: no se puede agregar uno sin elegir lo
   obligatorio (tamaño, marisco, picor si aplica).
5. Elige horario y forma de pago y toca «Guardar pedido · $710.00».
6. Umami muestra el resumen para copiarlo al cliente y que lo confirme: «2 Ceviche litro · Mixto (camarón en limón y
   pulpo) · sin picante…».

## Reglas

- Lo puede hacer cualquier persona con el permiso «Atender pedidos», sea cual sea su rol (cajero, cocinero o
  mesero): en El Machín, los cuatro que ofrecen por WhatsApp atienden a sus propios clientes.
- La orden queda con el canal real (`whatsapp` o `phone`) y con quién la capturó.
- El **alias** del cliente es libre y lo ve solo el personal.
- El precio lo calcula el servidor, igual que en la web; quien captura no escribe precios.

## Qué puede salir mal

- El teléfono ya existe con otro nombre: Umami muestra el cliente existente y pregunta si es el mismo.

## Resultado esperado (lo que la prueba comprueba)

- La orden capturada por el personal tiene el mismo total que si el cliente la hubiera hecho en la web.
- El cliente se encuentra por los últimos 10 dígitos de su teléfono y por su alias.
