# Casos de horarios de los pedidos en línea

Qué días y horas puede elegir el cliente según la configuración de la sucursal y la hora (CU-002, CU-025, CU-035). Es lo
que responde `GET /v1/branches/{branch_id}/order-slots` y lo que revisa el servidor al crear una orden.

| Archivo | Negocio | Qué prueba |
|---|---|---|
| `el-machin.json` | Jueves a sábado, de 13:00 a 17:00 cada media hora, corte a las 21:00 | El corte, el mismo día, «lo antes posible», días cerrados y pausa |
| `taqueria.json` | Una taquería ficticia de Tijuana: viernes y sábado, de 19:00 a 02:00, sin corte | Rangos que cruzan la medianoche y los dos cambios de horario del año |

## Reglas

1. Los días son **días de operación**: empiezan a la hora `day_start`. Una hora del reloj anterior a `day_start` es del
   día siguiente del calendario (la 01:00 del viernes de operación es la madrugada del sábado).
2. Un rango ofrece `starts_at` y después una hora cada `slot_minutes`, sin pasar de `ends_at` (que sí se incluye).
3. Se ofrecen los días de hoy a `max_days_ahead` días después, menos los cerrados.
4. Una hora se ofrece si faltan al menos `prep_minutes`.
5. Para un día que no es hoy, además tiene que ser **antes** de la hora de corte del día de operación anterior. A las
   21:00:00 ya no se puede. Sin corte (`null`), no aplica.
6. **Lo antes posible** se acepta desde `starts_at` hasta `ends_at` de un rango de hoy, incluidos los dos, si el día no
   está cerrado.
7. En pausa no se ofrece nada.
8. Una hora que no existe porque el reloj se adelanta no se ofrece; una que se repite porque se atrasa es la primera de
   las dos.
9. **Por qué falta un día** (`unavailable_days`): se dice de cada día que tiene horario y no se ofrece. El motivo es el
   primero que aplique: `closed` (cerrado), `past_cutoff` (pasó el corte; `available_from` es cuando empieza ese día de
   operación) o `no_slots_left` (ya no queda una hora con tiempo para prepararla). Un día sin horario no aparece, y en
   pausa no aparece ninguno.

## Formato

Cada archivo trae la zona horaria, `day_start`, la configuración (`settings`, como `OnlineOrderingInput`) y los casos.
`case_settings`, si viene, reemplaza campos de `settings` en todos los casos (menos días, para que sean cortos).
Un caso da `now` (UTC) y `service_mode`; puede traer `closed_days`, `paused` y `settings` (reemplaza esos campos).
`expected.days` son las horas locales de cada día; `expected.starts_at`, el instante de algunas de ellas, cuando importa
(cambios de horario). Un día sin horas no aparece en `days`; si tiene horario, su motivo va en `unavailable_days`.

## Quién los pasa

| Implementación | Prueba |
|---|---|
| `verify.mjs` (de referencia, con `Temporal`) | `pnpm --filter @umami/contracts test` |
| Go (`ordering.Config.Available`) | `internal/ordering/availability_test.go` |

Las pantallas no calculan horarios: enseñan los que manda el servidor.
