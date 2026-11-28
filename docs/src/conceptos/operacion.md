# Operación: roles, modalidades y canales

Este documento es el mapa de cómo se trabaja en un restaurante con Umami: vale para **cualquier** restaurante.
Lo que es propio de un negocio (su menú, sus horarios, sus tarifas, quién atiende) es configuración y vive aparte; lo de
Mariscos El Machín, el primer cliente, está en [Piloto: Mariscos El Machín](../pilotos/el-machin.md). Cada flujo es un
caso de uso en [Casos de uso](../casos/README.md).

## Dos formas de atender (pueden convivir)

| Modelo | Quién toma la orden | Mesas | Cobro |
|---|---|---|---|
| **Servicio en mesa** | Mesero (celular, tablet, estación fija o caja) | Sí; una orden puede unir varias mesas | Al final; único o separado por cuentas |
| **Mostrador** | Cajero | No (número de turno o nombre) | Antes o después de preparar |

## Modalidades y canales

```text
Canal ──► sala · mostrador · web (apps/pedidos) · WhatsApp · teléfono · Rappi · Uber Eats · DiDi Food
Modalidad ──► comer aquí · para recoger · a domicilio
```

Cualquier canal puede llegar con cualquier modalidad que tenga sentido (una plataforma casi siempre es domicilio o
recoger). Todos terminan en el mismo flujo de cocina y caja.

## Flujo por rol (resumen)

| Rol | Flujos felices | Casos de error |
|---|---|---|
| Cliente | CU-001 domicilio por la web · CU-002 recoger programado · CU-003 seguimiento · CU-019 autofactura | CU-034 duplicado · CU-035 fuera de horario |
| Cajero (y quien atiende pedidos) | CU-004 recibir pedido en línea · CU-005 capturar de WhatsApp o teléfono · CU-006 mostrador · CU-012 abrir turno · CU-013 cobrar · CU-014 dividir · CU-015 salidas · CU-016 corte · CU-017 pedir repartidor · CU-020 facturar | CU-027 sin atender · CU-030 mucha carga · CU-031 transferencia · CU-032 corte · CU-033 envío |
| Mesero | CU-007 abrir mesa · CU-008 otra tanda · CU-014 dividir | CU-026 mal capturado · CU-029 cancelar platillo |
| Cocinero / bartender | CU-009 preparar y marcar listo · CU-010 programados · CU-011 agotado | CU-028 se acabó con pedidos |
| Repartidor | CU-018 liquidar | CU-033 envío |
| Administrador | CU-021 factura global · CU-022 precios · CU-023 personal · CU-024 autorizar · CU-025 horarios | — |

## Reglas transversales

Salieron de la entrevista con El Machín (sesión 0.3.1) y se tomaron como reglas del **producto**; todas tienen un valor
configurable por sucursal o por empresa donde hay un número (minutos, horas, tarifas).

- Un artículo ya enviado a cocina **no se borra**: se cancela con motivo. Si ya se preparó se sigue cobrando, salvo
  autorización del administrador.
- Un precio se congela al pedir el artículo. Si el cliente cambia una opción (por ejemplo, el marisco), se calcula y
  se congela el precio de la nueva versión del artículo; el anterior queda guardado (CU-028).
- Un producto u opción agotada desaparece de todos los canales al mismo tiempo (incluidas plataformas, fase 3).
- Las cancelaciones, descuentos, reaperturas de cuenta, salidas de caja y diferencias de corte quedan en la bitácora
  de auditoría y las autoriza **solo el administrador**.
- Toda orden registra su canal real y **quién la atendió**.
