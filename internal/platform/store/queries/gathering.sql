-- name: CreateHonk :one
INSERT INTO honks (id, flock_id, message, objective_id, status, at, expires_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetHonk :one
SELECT * FROM honks WHERE id = ?;

-- name: ListHonks :many
SELECT * FROM honks ORDER BY at DESC, id DESC;

-- name: ListOpenHonks :many
SELECT * FROM honks WHERE status = 'open' ORDER BY at DESC;

-- name: AnswerHonk :exec
UPDATE honks SET status = 'answered', answered_by_flock_id = ? WHERE id = ?;

-- name: ExpireHonk :exec
UPDATE honks SET status = 'expired' WHERE id = ?;

-- name: CreateFlag :one
INSERT INTO flags (id, kind, flock_id, player_id, trail_seq, detail, at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetFlag :one
SELECT * FROM flags WHERE id = ?;

-- name: ListFlagsByFlock :many
SELECT * FROM flags WHERE flock_id = ? ORDER BY at DESC, id DESC;

-- name: ListFlags :many
SELECT * FROM flags ORDER BY at DESC, id DESC;

-- name: CreatePenalty :one
INSERT INTO penalties (id, flock_id, player_id, reason, points, at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListPenalties :many
SELECT * FROM penalties ORDER BY at DESC;

-- name: ListPenaltiesByFlock :many
SELECT * FROM penalties WHERE flock_id = ? ORDER BY at DESC;

-- name: GetCampaignState :one
SELECT * FROM campaign_state WHERE campaign_slug = ?;

-- name: UpsertCampaignState :one
INSERT INTO campaign_state (
    campaign_slug, current_chapter_id, completed_chapter_ids, scars, standings,
    plot_threads, cliffhanger, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (campaign_slug) DO UPDATE SET
    current_chapter_id = excluded.current_chapter_id,
    completed_chapter_ids = excluded.completed_chapter_ids,
    scars = excluded.scars, standings = excluded.standings,
    plot_threads = excluded.plot_threads, cliffhanger = excluded.cliffhanger,
    updated_at = excluded.updated_at
RETURNING *;

-- name: ListCampaignStates :many
SELECT * FROM campaign_state ORDER BY campaign_slug;
