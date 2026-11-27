# ADR-0011: Multiempresa y sucursales desde el inicio, con Row Level Security

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

El piloto es un restaurante, pero el plan es vender Umami a otros (fase 4) y El Machín puede abrir otra sucursal.
Agregar la separación de datos después obliga a tocar cada tabla y cada consulta. Un error aquí expone las ventas
de un cliente a otro.

## Decisión

Cada tabla de negocio lleva `company_id` (empresa) y, si aplica, `branch_id` (sucursal). Cada consulta filtra por
ellos y, además, PostgreSQL lo impone con **Row Level Security**: la conexión declara la empresa de la petición
(`SET LOCAL app.company_id`) y la política rechaza cualquier fila de otra. Cada consulta nueva tiene una prueba de
separación.

Para que RLS sí aplique:

- Las tablas son de un rol **dueño** (`umami_owner`) que solo usan las migraciones. La API se conecta con otro rol
  (`umami_app`) **sin** `BYPASSRLS`, sin ser superusuario y sin ser dueño de las tablas.
- Cada tabla de negocio tiene `ENABLE ROW LEVEL SECURITY` **y** `FORCE ROW LEVEL SECURITY` (sin `FORCE`, el dueño de
  la tabla se salta las políticas).
- Si la petición no declaró empresa, la política no devuelve filas (falla cerrada, nunca abierta).
- Las tablas de River y de idempotencia no son de negocio: se documenta por qué no llevan RLS.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Columna + RLS (elegida)** | Una base, un esquema; doble candado (código y base) | Cuidar el `SET LOCAL` en cada transacción |
| Un esquema por empresa | Separación fuerte | Migraciones por cada esquema; difícil con cientos |
| Una base por empresa | La más fuerte | Costosa de operar para un solo desarrollador |
| Solo filtro en el código | Simple | Un olvido expone datos |

## Consecuencias

- **Positivas:** listo para SaaS sin migraciones dolorosas.
- **Negativas:** un poco más de cuidado en cada consulta y prueba.
- **Revertir:** quitar RLS es fácil; la columna se queda.
