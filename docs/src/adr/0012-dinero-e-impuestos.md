# ADR-0012: Dinero en centavos enteros; precios con IVA incluido

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Con números decimales de punto flotante, `0.1 + 0.2` no da `0.3`; en caja eso termina en cortes que no cuadran.
En México el precio al público se muestra con IVA incluido, pero el CFDI pide el desglose (base, impuesto, tasa)
por concepto, y algunos productos tienen otra tasa.

## Decisión

- Todo importe es un **entero en centavos** (`int64` en Go, `bigint` en PostgreSQL, `number` entero en TS con
  validación). Moneda MXN por omisión, guardada junto al importe.
- Los precios del menú se capturan **con IVA incluido**; cada producto tiene su objeto de impuesto (tasa y clave SAT).
  El desglose se calcula al cerrar la cuenta con una regla de redondeo única y documentada, probada contra casos
  del SAT en `contracts/examples/pricing/`.
- El precio de cada artículo se **congela** al pedirlo (histórico), como hacía el esquema anterior.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Centavos enteros (elegida)** | Exacto; rápido; igual en Go, SQL y TS | Convertir al mostrar |
| `numeric(10,2)` + decimal en Go | Natural en SQL | Librería de decimales en Go y en TS; fácil mezclar con `float` |
| `float64` | Ninguno | Errores de redondeo |

## Consecuencias

- **Positivas:** cortes exactos; mismo cálculo en servidor y vista previa.
- **Negativas:** formatear siempre al mostrar (función única en `packages/domain`).
- **Revertir:** costoso; por eso se decide antes de la primera tabla.
