# CU-007 · Abrir mesa y enviar a cocina

- **Rol:** Mesero · **Canal / modalidad:** sala / comer aquí · **Sprint:** 2.2 · **Estado:** Validado con El Machín

## Situación

Hoy hay hasta 5 mesas en un espacio provisional y pronto un local. La orden se toma en papel o por WhatsApp. Con
Umami se toma desde **cualquier dispositivo**: el celular del mesero, una tablet, una estación fija o la caja.

## Pasos

1. En el mapa de mesas (`ux/bocetos/mesero-mesas.png`) toca una mesa libre y «Abrir mesa», con número de comensales.
   Si es un grupo grande, une varias mesas en una sola orden.
2. Captura los platillos con sus opciones y notas (`ux/bocetos/mesero-orden.png`), por tiempos: entradas y fuertes.
3. Toca «Enviar a cocina»: cada artículo va a su estación (frío, caliente o barra, CU-009).
4. Cuando algo está listo, recibe el aviso y lo entrega.

## Reglas

- Los bocetos de mesero se quedan como están (validados por Benjamín), con tiempos de entradas y fuertes.
- La misma orden se puede seguir desde otro dispositivo: si el mesero cambia de la tablet a la caja, ve lo mismo.
- Un platillo no se puede agregar sin sus opciones obligatorias (CU-026).
- El precio se congela al agregar el artículo.

## Qué puede salir mal

- La mesa ya la abrió otra persona: «La mesa 3 ya está abierta. Abre su orden o elige otra mesa.»

## Resultado esperado (lo que la prueba comprueba)

- Una orden de sala puede tener varias mesas; una mesa solo puede estar en una orden abierta.
- Enviar a cocina crea una comanda por estación con los artículos de ese envío.
