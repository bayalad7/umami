# CU-019 · El cliente pide su factura (autofactura)

- **Rol:** Cliente · **Canal / modalidad:** web / todos · **Sprint:** 3.1 · **Estado:** Validado con El Machín

## Situación

A veces piden factura. Hoy se hace a mano en el portal del SAT. Con Umami el cliente la pide solo, con el código de
su ticket o desde la página de seguimiento.

## Pasos

1. Escanea el código del ticket o toca «Pedir factura» en el seguimiento.
2. Escribe su RFC, nombre o razón social, código postal, régimen fiscal y uso del CFDI, y su correo.
3. Revisa los importes: «Consumo $1 250.00 · IVA incluido $172.41».
4. Toca «Pedir factura». La recibe por correo en PDF y XML.

## Reglas

- Los datos del cliente se guardan para la próxima vez (por RFC).
- Solo se factura una orden cobrada, una vez, y dentro del plazo que fije la sucursal (antes de la factura global del
  periodo; P-034).
- La propina no se factura como consumo.

## Qué puede salir mal

- Los datos no coinciden con el SAT: «El nombre no coincide con el RFC en el SAT. Escríbelo como aparece en tu
  constancia de situación fiscal.»

## Resultado esperado (lo que la prueba comprueba)

- Una orden ya facturada o incluida en una factura global no se puede facturar otra vez.
