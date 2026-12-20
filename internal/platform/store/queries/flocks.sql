-- name: CreateFlock :one
INSERT INTO flocks (id, name, home_namespaces, created_at)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: GetFlock :one
SELECT * FROM flocks WHERE id = ?;

-- name: ListFlocks :many
SELECT * FROM flocks ORDER BY created_at, id;

-- name: UpdateFlock :one
UPDATE flocks SET name = ?, home_namespaces = ? WHERE id = ?
RETURNING *;

-- name: SetFlockActiveRun :exec
UPDATE flocks SET active_run_id = ? WHERE id = ?;

-- name: DeleteFlock :exec
DELETE FROM flocks WHERE id = ?;
