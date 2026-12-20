-- name: UpsertScore :exec
INSERT INTO scores (run_id, player_id, dimension, raw, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (run_id, player_id, dimension)
DO UPDATE SET raw = excluded.raw, updated_at = excluded.updated_at;

-- name: ListScoresByRun :many
SELECT * FROM scores WHERE run_id = ? ORDER BY player_id, dimension;

-- name: ListScoresByPlayer :many
SELECT * FROM scores WHERE run_id = ? AND player_id = ? ORDER BY dimension;

-- name: CreateScoreAdjustment :one
INSERT INTO score_adjustments (id, run_id, player_id, dimension, delta, reason, author_id, at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListScoreAdjustments :many
SELECT * FROM score_adjustments WHERE run_id = ? ORDER BY at;
