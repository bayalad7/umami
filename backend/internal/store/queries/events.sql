-- Los eventos en tiempo real (ADR-0034, sesión 1.5.1). Todas filtran por company_id además de RLS (ADR-0011: doble candado).

-- name: NextEventSeq :one
-- El número del siguiente evento de la empresa. La fila queda con candado hasta el final de la transacción: por eso se toma
-- al último (InCompanyEmitting), y por eso el orden de los números es el de confirmación.
INSERT INTO event_counters (company_id, last_seq) VALUES ($1, 1)
ON CONFLICT (company_id) DO UPDATE SET last_seq = event_counters.last_seq + 1, updated_at = now()
RETURNING last_seq;

-- name: AddEvent :exec
INSERT INTO domain_events (company_id, seq, branch_id, type, aggregate_type, aggregate_id, version, actor_id, data, occurred_at)
VALUES (sqlc.arg(company_id), sqlc.arg(seq), sqlc.narg(branch_id), sqlc.arg(type), sqlc.arg(aggregate_type),
  sqlc.arg(aggregate_id), sqlc.arg(version), sqlc.narg(actor_id), sqlc.arg(data), sqlc.arg(occurred_at));

-- name: NotifyEvents :exec
-- Avisa a los servidores que la empresa tiene eventos hasta ese número. PostgreSQL lo manda al confirmar, y si la
-- transacción se deshace no lo manda. Solo va el número: un aviso no puede pasar de 8000 bytes, y así el que lo recibe lee
-- los eventos con RLS.
SELECT pg_notify('umami_events', sqlc.arg(payload)::text);

-- name: ListEventsAfter :many
-- Los eventos de la empresa después de un número, en orden.
SELECT seq, id, branch_id, type, aggregate_type, aggregate_id, version, actor_id, data, occurred_at
FROM domain_events
WHERE company_id = $1 AND seq > $2
ORDER BY seq
LIMIT $3;

-- name: GetLastEventSeq :one
-- El número del último evento de la empresa; 0 si no tiene.
SELECT coalesce((SELECT last_seq FROM event_counters WHERE company_id = $1), 0)::bigint AS last_seq;
