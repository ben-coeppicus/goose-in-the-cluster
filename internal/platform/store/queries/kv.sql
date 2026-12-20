-- name: GetKV :one
SELECT * FROM kv_store WHERE key = ?;

-- name: SetKV :exec
INSERT INTO kv_store (key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at;

-- name: DeleteKV :exec
DELETE FROM kv_store WHERE key = ?;

-- name: ListKVByPrefix :many
SELECT * FROM kv_store WHERE key LIKE ? ORDER BY key;
