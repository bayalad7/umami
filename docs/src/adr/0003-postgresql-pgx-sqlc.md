# ADR-0003: PostgreSQL con pgx, sqlc y migraciones versionadas

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

El esquema anterior (`bayalad7/umami-antiguo/database`) usa MariaDB 12.2 en **modo Oracle** con packages. Es un modo poco
común, con poca documentación y herramientas. Necesitamos: integridad fuerte (llaves foráneas, `CHECK`),
JSON para datos flexibles (respuestas de plataformas y del PAC), separación de datos por empresa a nivel de base
(ADR-0011), una cola de trabajos sin Redis (ADR-0006) y `LISTEN/NOTIFY` para tiempo real.

## Decisión

**PostgreSQL 19** (estable desde el 2026-11-19), acceso desde Go con **pgx**, consultas SQL escritas a mano y convertidas en
código Go tipado con **sqlc**, y migraciones versionadas en `backend/internal/store/migrations/` (la herramienta
exacta se decide en la sesión 1.1.1).

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **PostgreSQL + pgx + sqlc (elegida)** | Row Level Security, JSONB, `LISTEN/NOTIFY`, colas sobre la misma base (River), `uuidv7()` nativo; SQL real con tipos en Go | Benjamín conoce más MariaDB |
| MariaDB modo Oracle (anterior) | Ya hay 27 tablas escritas | Modo de nicho; sin RLS; no sirve para la cola; packages difíciles de probar |
| ORM (GORM, ent) | Menos SQL | Esconde las consultas; peor control del rendimiento y de la separación por empresa |

## Notas de la aceptación (2026-11-27)

- Se eligió la 19 y no la 18: producción llega en unos tres meses, ya con 19.1 o 19.2, y así no habrá que migrar de
  versión mayor pronto.
- sqlc analiza el SQL con su propio parser; no se confirmó que reconozca sintaxis exclusiva de PostgreSQL 19. Si una
  consulta usa algo nuevo de la 19 y sqlc no lo entiende, se anota en pendientes y se escribe esa consulta a mano con pgx.

## Notas de la sesión 1.1.1 (2026-11-29)

- **sqlc con PostgreSQL 19 (P-010):** sqlc 1.31.1 entiende las dos primeras migraciones sin cambios, incluido
  `DEFAULT uuidv7()`, y genera el código de las consultas. También pasa los `COMMENT ON` de tablas y columnas a la
  documentación de los tipos de Go. Si una consulta futura usa sintaxis que no entienda, se anota y se escribe a mano
  con pgx, como dice la nota de arriba.
- **Versiones fijadas:** pgx v5.13.0 y sqlc 1.31.1 (ADR-0017). Las migraciones usan goose (ADR-0025).
- **uuid:** el tipo `uuid.UUID` de la librería estándar (Go 1.27) se lee y se escribe con pgx sin adaptadores, también
  como puntero nulo; sqlc lo usa con un `override` en `sqlc.yaml`.

## Consecuencias

- **Positivas:** una sola base para datos, cola y eventos; el SQL se lee y se revisa.
- **Negativas:** hay que portar el esquema anterior (se hace rediseñando, no traduciendo; ver `analisis/umami-laravel.md`).
- **Revertir:** las consultas están en archivos `.sql`; otro motor exigiría reescribirlas.
