-- name: CreateObjective :one
INSERT INTO objectives (
    id, run_id, title, description, verb, verification, state, progress,
    weight, scope, assignee_player_id, assigned_role_ids, concepts, secret,
    check_spec
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetObjective :one
SELECT * FROM objectives WHERE id = ?;

-- name: SetObjectiveAssignee :exec
UPDATE objectives SET assignee_player_id = ? WHERE id = ?;

-- name: SetObjectiveRef :exec
UPDATE objectives SET ref = ? WHERE id = ?;

-- name: GetObjectiveByRef :one
-- Resolves an authored (module) objective id within one run: the stored id is
-- run-scoped, ref keeps the module's own id.
SELECT * FROM objectives WHERE run_id = ? AND (ref = ? OR id = ?) LIMIT 1;

-- name: ListObjectivesByRun :many
SELECT * FROM objectives WHERE run_id = ? ORDER BY id;

-- name: ListVisibleObjectivesByRun :many
SELECT * FROM objectives
WHERE run_id = ? AND secret = 0
ORDER BY id;

-- name: ListSecretObjectivesByPlayer :many
SELECT * FROM objectives
WHERE run_id = ? AND assignee_player_id = ? AND secret = 1
ORDER BY id;

-- name: UpdateObjectiveState :exec
UPDATE objectives
SET state = ?, progress = ?, verified_at = ?, evidence = ?
WHERE id = ?;

-- name: SetObjectiveProgress :exec
UPDATE objectives SET progress = ? WHERE id = ?;

-- name: ListActiveMonitoringObjectives :many
SELECT o.* FROM objectives o
JOIN runs r ON r.id = o.run_id
WHERE o.verification IN ('monitoring', 'hybrid')
  AND o.state IN ('pending', 'active')
  AND r.phase IN ('brief', 'adventure', 'reckoning')
ORDER BY o.id;
