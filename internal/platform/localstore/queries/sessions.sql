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

-- name: ListActiveLocalSessions :many
SELECT * FROM local_sessions WHERE ended = 0 ORDER BY last_seen_at DESC;

-- name: SetLocalSessionRuntime :exec
UPDATE local_sessions
SET kubeconfig_path = ?, provision_job_id = ?, display_name = ?, is_host = ?, last_seen_at = ?
WHERE session_id = ?;

-- name: SetLocalSessionKubeconfig :exec
UPDATE local_sessions SET kubeconfig_path = ?, last_seen_at = ? WHERE session_id = ?;

-- name: SetLocalSessionLastEvent :exec
UPDATE local_sessions SET last_event_id = ?, last_seen_at = ? WHERE session_id = ?;

-- name: SetLocalSessionHost :exec
UPDATE local_sessions SET is_host = ?, last_seen_at = ? WHERE session_id = ?;

-- name: SetLocalSessionOperatorURL :exec
UPDATE local_sessions SET operator_url = ?, last_seen_at = ? WHERE session_id = ?;
