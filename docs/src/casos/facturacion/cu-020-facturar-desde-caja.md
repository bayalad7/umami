# CU-020 · Facturar desde caja

- **Rol:** Cajero · **Canal / modalidad:** todos · **Sprint:** 3.1 · **Estado:** Validado con El Machín

## Situación

El cliente pide la factura en el momento, en persona o por WhatsApp, y prefiere que la haga el restaurante.

## Pasos

1. En la orden cobrada toca «Facturar».
2. Busca al cliente por RFC o captura sus datos (como en CU-019).
3. Toca «Timbrar factura · $1 250.00» y la manda por correo o WhatsApp.

## Reglas

- Mismas reglas que CU-019: una orden se factura una sola vez.

## Resultado esperado (lo que la prueba comprueba)

- La factura desde caja y la autofactura producen el mismo CFDI para la misma orden.
