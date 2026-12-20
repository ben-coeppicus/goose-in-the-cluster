-- name: GetSession :one
SELECT * FROM session LIMIT 1;

-- name: CreateSession :one
INSERT INTO session (
    id, phase, cluster_path, hardening, created_at, name, language,
    allow_spectators, rules_mode, metrics_consent, operator_version,
    join_code, host_key_hash
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateSessionSettings :one
UPDATE session
SET name = ?, language = ?, allow_spectators = ?, rules_mode = ?
WHERE id = ?
RETURNING *;

-- name: SetSessionPhase :exec
UPDATE session SET phase = ? WHERE id = ?;

-- name: SetSessionActiveRun :exec
UPDATE session SET active_run_id = ? WHERE id = ?;

-- name: SetSessionHost :exec
UPDATE session SET host_player_id = ? WHERE id = ?;

-- name: RotateJoinCode :exec
UPDATE session SET join_code = ? WHERE id = ?;

-- name: SetMetricsConsent :exec
UPDATE session
SET metrics_consent = ?, metrics_chosen_at = ?, metrics_chosen_by = ?
WHERE id = ?;

-- name: EndSession :exec
UPDATE session SET phase = 'ended', ended_at = ?, active_run_id = NULL WHERE id = ?;
