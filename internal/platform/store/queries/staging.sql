-- name: CreateStagingJob :one
INSERT INTO staging_jobs (id, module_slug, state, progress, started_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: GetStagingJob :one
SELECT * FROM staging_jobs WHERE id = ?;

-- name: UpdateStagingJob :exec
UPDATE staging_jobs
SET state = ?, progress = ?, error = ?, finished_at = ?
WHERE id = ?;

-- name: CreateStagingToken :one
INSERT INTO staging_tokens (
    token, module_slug, scar_ids, changes, namespaces, warnings, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetStagingToken :one
SELECT * FROM staging_tokens WHERE token = ?;

-- name: ConsumeStagingToken :exec
UPDATE staging_tokens SET consumed = 1 WHERE token = ? AND consumed = 0;

-- name: SaveIdempotencyKey :exec
INSERT INTO idempotency_keys (
    key, method, path, request_hash, status_code, response, content_type, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (key) DO NOTHING;

-- name: GetIdempotencyKey :one
SELECT * FROM idempotency_keys WHERE key = ?;

-- name: DeleteExpiredIdempotencyKeys :exec
DELETE FROM idempotency_keys WHERE created_at < ?;
