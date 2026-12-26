# CU-004 · Recibir y confirmar un pedido en línea

- **Rol:** Cajero (quien atiende los pedidos) · **Canal / modalidad:** web / recoger y domicilio · **Sprint:** 1.5 · **Estado:** Validado con El Machín

## Situación

Hoy cada uno de los cuatro confirma a sus clientes por WhatsApp y pasa el pedido completo a un grupo donde están
los cuatro. Con Umami, el grupo se reemplaza por el **panel de pedidos**: todos ven todos los pedidos en el mismo
lugar y cada uno sabe cuáles son de sus clientes.

## Pasos

1. Llega un pedido: suena el aviso y aparece arriba en «Nuevos», con folio, hora pedida, modalidad, total, forma de
   pago y alias del cliente.
2. Quien lo atiende lo abre, revisa los platillos y toca «Confirmar pedido · llega entre 14:00 y 14:10» (puede
   cambiar la hora estimada).
3. Si el pago es por transferencia **por adelantado**, la orden queda retenida («Esperando transferencia») hasta que
   caja la confirma (CU-013). La retención depende de cuándo se paga, no del método: una transferencia «al recoger» no
   retiene la orden.
4. Umami prepara el mensaje para el cliente (CU-003) y manda los artículos a su estación (CU-009), o los deja
   programados (CU-010).
5. La orden queda registrada con **quién la atendió**.

## Reglas

- Lo puede hacer cualquier persona con el permiso «Atender pedidos», sea cual sea su rol (cajero, cocinero o
  mesero): en El Machín, los cuatro que ofrecen por WhatsApp atienden a sus propios clientes.
- Un pedido nuevo no se puede quedar sin atender: si pasan 5 minutos sin confirmar, el aviso se repite y se marca
  «Sin atender · 5 min» (CU-027).
- Se puede **rechazar** con motivo («Se acabó el pulpo», «No hay entregas a esa hora»); el cliente recibe el motivo.
- Si falta algo, se ofrece un cambio antes de confirmar (CU-028); si hay mucha carga, se avisa y el cliente decide
  (CU-030).
- «Quién atendió» reemplaza a los «grupos» de la app provisional: sirve para saber de quién es el cliente, no para
  repartir el dinero.

## Qué existe hoy

La API confirma y rechaza (1.5.2, [ADR-0035](../../adr/0035-estados-del-pedido-pagos-y-bitacora.md)): exige la hora estimada o el motivo, guarda quién
atendió y deja pasar a una sola persona (`TestOnlyOneOfManyPeopleConfirms`). Un pedido con el envío por confirmar solo se puede rechazar hasta
la 1.5.5. Faltan el panel, el aviso sonoro y el mensaje al cliente (1.5.3).

## Qué puede salir mal

- Dos personas tocan «Confirmar» al mismo tiempo: solo una lo logra; la otra ve «Este pedido ya lo confirmó otra
  persona».
- Se cae el internet del local: al volver, el panel recupera los pedidos que llegaron mientras tanto (sin perderse).

## Resultado esperado (lo que la prueba comprueba)

- La orden pasa de «recibida» a «abierta» (el cliente la ve «Confirmada») una sola vez, con la persona y la hora
  registradas.
- Rechazar exige un motivo y deja la orden en «rechazada» (estado final) sin mandarla a cocina.
