-- name: UpsertLocalSession :one
INSERT INTO local_sessions (
    session_id, name, operator_url, player_id, context, joined_at, last_seen_at, ended
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (session_id) DO UPDATE SET
    name = excluded.name, operator_url = excluded.operator_url,
    player_id = excluded.player_id, context = excluded.context,
    last_seen_at = excluded.last_seen_at, ended = excluded.ended
RETURNING *;

-- name: GetLocalSession :one
SELECT * FROM local_sessions WHERE session_id = ?;

-- name: ListLocalSessions :many
SELECT * FROM local_sessions ORDER BY last_seen_at DESC;

-- name: TouchLocalSession :exec
UPDATE local_sessions SET last_seen_at = ? WHERE session_id = ?;

-- name: EndLocalSession :exec
UPDATE local_sessions SET ended = 1, last_seen_at = ? WHERE session_id = ?;

-- name: DeleteLocalSession :exec
DELETE FROM local_sessions WHERE session_id = ?;