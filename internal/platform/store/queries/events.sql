-- name: AppendEvent :one
INSERT INTO events (id, type, time, run_id, visibility, role_id, player_id, actor, payload)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetEvent :one
SELECT * FROM events WHERE id = ?;

-- name: ListEventsAfter :many
SELECT * FROM events WHERE id > ? ORDER BY id LIMIT ?;

-- name: ListEventsByRun :many
SELECT * FROM events WHERE run_id = ? ORDER BY id;

-- name: ListEventsByRunAfter :many
SELECT * FROM events WHERE run_id = ? AND id > ? ORDER BY id LIMIT ?;

-- name: ListRecentEvents :many
SELECT * FROM events ORDER BY id DESC LIMIT ?;

-- name: ListEventsByType :many
SELECT * FROM events WHERE type = ? ORDER BY id DESC LIMIT ?;

-- name: CreateTrailEntry :one
INSERT INTO trail_entries (
    run_id, seq, time, actor_player_id, actor_flock_id, action, resource_ref,
    attribution, cross_flock
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListTrailEntries :many
SELECT * FROM trail_entries WHERE run_id = ? ORDER BY seq LIMIT ? OFFSET ?;

-- name: GetTrailEntry :one
SELECT * FROM trail_entries WHERE run_id = ? AND seq = ?;

-- name: NextTrailSeq :one
SELECT COALESCE(MAX(seq), 0) + 1 FROM trail_entries WHERE run_id = ?;

-- name: UnmaskTrailEntry :exec
UPDATE trail_entries SET attribution = 'unmasked' WHERE run_id = ? AND seq = ?;

-- name: CreateChaosAlert :one
INSERT INTO chaos_alerts (
    id, run_id, incident_id, layer, severity, title, target_ref, status, fired_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListChaosAlerts :many
SELECT * FROM chaos_alerts WHERE run_id = ? ORDER BY fired_at DESC, id DESC;

-- name: GetChaosAlert :one
SELECT * FROM chaos_alerts WHERE id = ?;

-- name: ContainChaosAlert :exec
UPDATE chaos_alerts SET status = 'contained', contained_at = ? WHERE id = ?;

-- name: ExpireChaosAlert :exec
UPDATE chaos_alerts SET status = 'expired' WHERE id = ?;

-- name: ListActiveAlerts :many
SELECT * FROM chaos_alerts WHERE status = 'active' ORDER BY fired_at DESC;
