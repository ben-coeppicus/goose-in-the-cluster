-- name: GetMetricsState :one
SELECT * FROM metrics_state WHERE id = 1;

-- name: SetMetricsDestination :exec
UPDATE metrics_state SET collector = ?, endpoint = ?, key_ref = ? WHERE id = 1;

-- name: SetMetricsSessionRef :exec
UPDATE metrics_state SET session_ref = ? WHERE id = 1;

-- name: SetMetricsSampling :exec
UPDATE metrics_state SET sampling_rate = ? WHERE id = 1;

-- name: AddMetricsCounters :exec
UPDATE metrics_state
SET queued = queued + ?, sent = sent + ?, last_send_at = ?, last_error = ?
WHERE id = 1;

-- name: EnqueueMetric :exec
INSERT INTO metrics_queue (id, name, at, session_ref, point, sent, created_at)
VALUES (?, ?, ?, ?, ?, 0, ?);

-- name: ListPendingMetrics :many
SELECT * FROM metrics_queue WHERE sent = 0 ORDER BY created_at LIMIT ?;

-- name: MarkMetricsSent :exec
UPDATE metrics_queue SET sent = 1 WHERE id = ?;

-- name: CountQueuedMetrics :one
SELECT count(*) FROM metrics_queue WHERE sent = 0;

-- name: GetMetricsBatch :one
SELECT * FROM metrics_batches WHERE batch_id = ?;

-- name: SaveMetricsBatch :exec
INSERT INTO metrics_batches (batch_id, accepted, received_at)
VALUES (?, ?, ?)
ON CONFLICT (batch_id) DO NOTHING;

-- name: InsertVitalsSample :exec
INSERT INTO vitals_samples (at, overall, sample) VALUES (?, ?, ?);

-- name: ListVitalsSince :many
SELECT * FROM vitals_samples WHERE at >= ? ORDER BY at;

-- name: LatestVitals :one
SELECT * FROM vitals_samples ORDER BY id DESC LIMIT 1;

-- name: TrimVitalsBefore :exec
DELETE FROM vitals_samples WHERE at < ?;

-- name: CreateOIDCState :exec
INSERT INTO oidc_states (state, nonce, verifier, created_at) VALUES (?, ?, ?, ?);

-- name: GetOIDCState :one
SELECT * FROM oidc_states WHERE state = ?;

-- name: DeleteOIDCState :exec
DELETE FROM oidc_states WHERE state = ?;

-- name: DeleteExpiredOIDCStates :exec
DELETE FROM oidc_states WHERE created_at < ?;
