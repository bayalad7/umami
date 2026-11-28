# CU-029 · Cancelar un platillo ya enviado

- **Rol:** Mesero o cajero, con el administrador · **Canal / modalidad:** todos · **Sprint:** 2.2 · **Estado:** Validado con El Machín

## Situación

Un cliente cambia de opinión después de pedir. Hoy: si no se ha preparado, se quita; si ya se preparó, se cobra.

## Pasos

1. Abre la orden y toca el platillo; elige «Cancelar platillo» y un motivo («El cliente cambió de opinión», «Error al
   capturar», «Se acabó»).
2. Según el estado en cocina:
   - **Aún no se prepara:** se cancela, se quita de la comanda y no se cobra. La cocina ve «Cancelado» con ícono.
   - **Ya está en preparación o listo:** Umami avisa «Este platillo ya se preparó. Se sigue cobrando salvo que el
     administrador lo autorice.» Para quitarlo del cobro hace falta el PIN del administrador (CU-024).
3. La confirmación repite qué se pierde: «Se cancela 1 Ceviche litro ya enviado a cocina.»

## Reglas

- Un artículo enviado nunca se borra: se cancela con motivo, persona y hora (bitácora de auditoría).
- Antes de enviarse a cocina, un artículo se puede quitar sin motivo.

## Qué puede salir mal

- La cocina ya lo terminó mientras se cancelaba: manda el estado de cocina en el momento de cancelar.

## Resultado esperado (lo que la prueba comprueba)

- Cancelar un artículo no preparado lo quita del total; uno preparado sigue en el total salvo autorización del
  administrador.
- Toda cancelación de un artículo enviado guarda motivo, persona, hora y quién autorizó.
