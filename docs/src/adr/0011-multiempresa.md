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

### Cómo quedó en la sesión 1.1.1 (2026-11-29, P-014)

- Los roles los crea `backend/internal/store/bootstrap/roles.sql` (`migrate bootstrap`), no una migración: los roles
  son del servidor completo y el dueño de las tablas no puede crearlos. Sin contraseñas en el repositorio.
- La empresa se declara con `set_config('app.company_id', $1, true)` dentro de `store.InCompany`, la única forma de
  llegar a las consultas de negocio. La política compara con `current_company_id()`, que es nula si no se declaró.
- **No hay una segunda política por sucursal.** Un administrador ve varias sucursales y los reportes las cruzan, así
  que la sucursal la filtran las consultas (cada una lleva `branch_id`) y sus pruebas. Si en la fase 4 hiciera falta
  separar sucursales dentro de una empresa, se agrega `app.branch_id` y una política por sucursal con su ADR.
- Pruebas: separación entre empresas, falla cerrada, el rol de la API no puede apagar ni saltarse RLS, y pruebas del
  esquema que revisan RLS forzado, llaves compuestas y comentarios en todas las tablas presentes y futuras.

### La puerta antes de saber la empresa (ADR-0026, sesión 1.2.1)

Iniciar sesión, reconocer un token o canjear un código pasa **antes** de saber la empresa. Para eso no se apaga RLS ni se
usa un rol con `BYPASSRLS`: se usan funciones `SECURITY DEFINER` del esquema `auth`, de `umami_owner`, con
`search_path` fijo, que hacen una sola cosa y devuelven lo mínimo. Las tablas de autenticación llevan RLS forzado con
una política solo para `umami_owner` y `umami_app` no tiene permisos sobre ellas. Es la **única** excepción, y cada
función nueva lleva su prueba.

En la 1.2.2 (migración `00007`) `umami_owner` recibió `CREATE` sobre la base (para crear el esquema `auth`) y políticas
de solo lectura en `users`, `memberships` y `companies`, porque el RLS forzado también aplica al dueño y las funciones
necesitan leer esas tablas sin empresa declarada. `umami_app` no gana ningún permiso; la prueba
`TestAuthTablesAreClosedToTheAppRole` lo vigila.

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
