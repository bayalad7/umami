-- Llaves de idempotencia (ADR-0013, sesión 1.3.2). La lógica (qué responder en cada caso) está en Go, en httpapi; aquí
-- solo se toma, se lee, se completa o se marca fallida una llave, siempre dentro de InCompany.

-- name: ClaimIdempotencyKey :one
-- Toma la llave «en curso». Si ya existe, solo la vuelve a tomar si quedó libre: fallida (respondió 5xx), caducada
-- (más de 24 horas) o abandonada en curso (el servidor se cayó a la mitad; stale_before). Devuelve true si la tomó;
-- si la llave existe y no estaba libre, no devuelve fila (pgx.ErrNoRows) y quien llama la lee con GetIdempotencyKey.
INSERT INTO idempotency_keys (company_id, user_id, key, method, path, request_hash, status, created_at)
VALUES (sqlc.arg(company_id), sqlc.arg(user_id), sqlc.arg(key), sqlc.arg(method), sqlc.arg(path), sqlc.arg(request_hash),
        'in_progress', sqlc.arg(now))
ON CONFLICT (company_id, user_id, key) DO UPDATE
  SET method = EXCLUDED.method, path = EXCLUDED.path, request_hash = EXCLUDED.request_hash, status = 'in_progress',
      response_status = NULL, response_headers = NULL, response_body = NULL, created_at = EXCLUDED.created_at,
      completed_at = NULL
  WHERE idempotency_keys.status = 'failed'
     OR idempotency_keys.created_at < sqlc.arg(expired_before)
     OR (idempotency_keys.status = 'in_progress' AND idempotency_keys.created_at < sqlc.arg(stale_before))
RETURNING true AS claimed;

-- name: GetIdempotencyKey :one
-- La llave tal como está, para decidir: repetir la respuesta, 409 en curso o 422 con otro cuerpo.
SELECT method, path, request_hash, status, response_status, response_headers, response_body, created_at
FROM idempotency_keys
WHERE company_id = sqlc.arg(company_id) AND user_id = sqlc.arg(user_id) AND key = sqlc.arg(key);

-- name: CompleteIdempotencyKey :execrows
-- Guarda la respuesta final (200 a 499) de una llave en curso.
UPDATE idempotency_keys
SET status = 'completed', response_status = sqlc.arg(response_status), response_headers = sqlc.arg(response_headers),
    response_body = sqlc.arg(response_body), completed_at = sqlc.arg(now)
WHERE company_id = sqlc.arg(company_id) AND user_id = sqlc.arg(user_id) AND key = sqlc.arg(key)
  AND status = 'in_progress';

-- name: FailIdempotencyKey :execrows
-- La petición respondió 5xx: la llave queda libre para que el reintento vuelva a correr.
UPDATE idempotency_keys
SET status = 'failed'
WHERE company_id = sqlc.arg(company_id) AND user_id = sqlc.arg(user_id) AND key = sqlc.arg(key)
  AND status = 'in_progress';
