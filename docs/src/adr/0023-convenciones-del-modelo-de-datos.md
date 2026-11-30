# ADR-0023: Convenciones del modelo de datos

- **Estado:** Aceptado — sesión 0.3.3
- **Fecha:** 2026-11-28

## Contexto

El modelo v1 tiene unas sesenta tablas en diez dominios. Antes de escribir la primera migración (1.1.1) hay que fijar
las reglas que repiten todas, porque cambiarlas después obliga a tocar cada tabla. ADR-0011 pide separación por empresa,
ADR-0012 dinero en centavos y ADR-0013 UUIDv7 e idempotencia; faltaba decidir cómo se amarran entre sí.

## Decisión

1. **Llaves foráneas compuestas con `company_id`.** Cada tabla de negocio tiene `UNIQUE (company_id, id)` y sus hijas la
   referencian con `(company_id, parent_id)`. Así, aunque una consulta olvide el filtro, una fila de una empresa no
   puede apuntar a una de otra (segunda barrera además de Row Level Security).
2. **Estados como `text` con `CHECK`**, no `enum` de PostgreSQL: agregar o quitar un valor es una migración normal, sin
   bloquear la tabla. Las transiciones actualizan con `WHERE status = <origen>` y suben `version`.
3. **Totales guardados** (`orders.total_cents`, `checks.due_cents`…) que se actualizan en la misma transacción que sus
   partes, con **invariantes** comprobadas por pruebas (la suma de las partes es el total).
4. **Instantáneas** de nombre, precio, tasa de impuesto y domicilio en el artículo y en la entrega: la historia no
   cambia cuando cambia el menú.
5. **Dos registros distintos:** `domain_events` (cada transición, para el tiempo real y las integraciones; se puede
   limpiar) y `audit_log` (las acciones delicadas, con antes, después, motivo y quién autorizó; **solo insertar**: el rol
   de la API no tiene `UPDATE` ni `DELETE`).
6. **Disponibilidad por día** (`availability_blocks` con `from_date` y `to_date`): «agotado por hoy» no bloquea un pedido
   programado para otro día.
7. **El menú se versiona completo** (`menu_snapshots`, `jsonb`, de la empresa con los ajustes de sus sucursales): cada
   «Guardar» deja una versión consultable y restaurable. Es más simple que versionar cada fila y alcanza para un menú de decenas de productos.
8. **Nombres:** tablas en inglés, plural, `snake_case`; `orders`, `checks` y `dining_tables` porque `order`, `check` y
   `table` son palabras reservadas.
9. **Usuarios globales:** `users` y `user_credentials` no llevan `company_id`, porque una persona puede trabajar en
   varias empresas con un solo correo. Lo que puede ver y hacer lo decide `memberships` (de empresa y sucursal, con RLS).
   El `user_id` es llave simple.
   *Corrección del 2026-11-29 (decisión de Benjamín en la sesión 1.1.2):* `users` **sí lleva RLS**, porque guarda nombre,
   correo y teléfono (datos personales, LFPDPPP). Una persona solo se ve si tiene una asignación en la empresa declarada
   (la política consulta `memberships`); crearla exige haber declarado una empresa, y su asignación se crea en la misma
   transacción. Modificarla exige una asignación activa, y la API solo puede cambiar `name` y `phone` (permisos por
   columna): si cualquier empresa pudiera cambiar el correo de una persona que trabaja en varias, podría quedarse con su
   cuenta en las otras (revisión de la 1.1.2). Lo que haya que buscar sin empresa (el inicio de sesión por correo) y sumar a una persona que ya existe en
   otra empresa se resuelven en la sesión 1.2.1 (P-056). `user_credentials` se decide en esa misma sesión.
10. **Eventos y auditoría de empresa:** `domain_events` y `audit_log` son de empresa con `branch_id` nulo, para cambios
    que no son de una sucursal (el menú, el personal).
11. **Moneda** (`currency`): es de la **sucursal** (`branches.currency`, llave foránea al catálogo `c_Moneda` del SAT,
    `currencies`); `orders`, `payments` y `cash_movements` guardan una copia al crearse y las demás la heredan.
    *Corrección del 2026-11-29 (decisión de Benjamín): antes la moneda era de la empresa.*
12. **Comentarios en español en cada tabla y columna** (`COMMENT ON`), en la misma migración que la crea; una prueba
    del `store` falla si falta alguno. *Agregado el 2026-11-29 (decisión de Benjamín).*
13. **Catálogos del SAT sin prefijo `sat_`**: la tabla se nombra por lo que guarda (`currencies`, `payment_forms`…) y su
    comentario dice de qué catálogo sale (`c_Moneda`, `c_FormaPago`…). Las columnas que guardan una clave del SAT
    tampoco llevan el prefijo (`payment_form_code`, `tax_object_code`). *Agregado el 2026-11-29 (decisión de
    Benjamín).*
    Su llave primaria es la **clave oficial del SAT** (`code`), no un UUID ni un entero: es lo que va en el CFDI y lo
    que guardan las demás tablas (`branches.currency = 'MXN'`), así que una fila se entiende sin unir con el catálogo;
    la clave no cambia (si el SAT retira una, le pone fecha de fin: `valid_to`), y las filas no las crea Umami, así que
    no aplican las razones del UUIDv7 (generarlo en el cliente, que no se adivine). La diferencia de velocidad frente a
    un entero no se nota en tablas de este tamaño. *Agregado el 2026-11-29 (pregunta de Benjamín en la 1.1.1).*

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **FK compuestas + RLS (elegida)** | Doble barrera; un error de código no cruza empresas | Más columnas en cada llave; hay que declarar el `UNIQUE` de cada padre |
| Solo RLS con FK simples | Esquema más corto | Una fila de una empresa podría apuntar a otra si la política falla o se desactiva |
| `enum` de PostgreSQL | Tipado en la base | Cambiarlo es incómodo; no se puede quitar un valor |
| Calcular siempre los totales al leer | Sin duplicar datos | Reportes y cortes lentos; difícil de cotejar con lo que se cobró |
| Una sola tabla de eventos y auditoría | Menos tablas | Se mezcla lo que se puede limpiar con lo que no |
| Versionar cada fila del menú | Historia fina | Mucho más complejo que una instantánea completa |

## Consecuencias

- **Positivas:** el modelo se puede traducir a SQL sin más decisiones; las pruebas de separación tienen una segunda
  barrera; los reportes y el corte leen totales guardados.
- **Negativas / costos:** más trabajo al escribir cada migración y cada consulta; los totales guardados obligan a
  probar las invariantes; la instantánea del menú crece con cada versión.
- **Qué tendríamos que hacer para revertirla:** las llaves compuestas se pueden cambiar por simples con una migración;
  las demás son convenciones de código.
