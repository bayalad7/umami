# ADR-0004: La lógica de negocio vive en Go, no en stored procedures

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

El proyecto anterior seguía «SQL-First»: cada operación era un stored procedure que recibía y devolvía JSON, y PHP
solo era un gateway. Eso hizo difícil probar reglas (cada prueba necesita una base viva), versionar cambios,
depurar y reutilizar la lógica fuera del servidor (por ejemplo, en el modo sin conexión).

## Decisión

Las reglas de negocio (precios, estados, cobros, impuestos, cortes) se escriben en **Go**, en el paquete de su
dominio, con pruebas de tabla que no necesitan base de datos. PostgreSQL **impone integridad** (llaves, únicos,
`CHECK`, RLS) y guarda; no decide. Se permiten triggers solo para auditoría y `updated_at`.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Lógica en Go (elegida)** | Pruebas rápidas sin base; reutilizable en el hub local; un solo lugar para cada regla | Hay que cuidar transacciones desde Go |
| Stored procedures (anterior) | Atomicidad natural; un cliente SQL ve todo | Pruebas lentas, difícil versionar y depurar, atado al motor |

## Consecuencias

- **Positivas:** cada regla tiene prueba y documentación; el motor de base se puede cambiar.
- **Negativas:** se pierde el trabajo de los packages anteriores (se conserva como referencia de reglas).
- **Revertir:** mover una regla a SQL es posible caso por caso, con ADR.
