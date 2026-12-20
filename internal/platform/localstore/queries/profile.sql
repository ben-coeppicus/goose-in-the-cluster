-- name: GetLocalProfile :one
SELECT * FROM local_profile WHERE id = 1;

-- name: UpsertLocalProfile :one
INSERT INTO local_profile (
    id, display_name, language, career, badges, personal_bests,
    campaign_states, run_snapshots, created_at, updated_at
) VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET
    display_name = excluded.display_name, language = excluded.language,
    career = excluded.career, badges = excluded.badges,
    personal_bests = excluded.personal_bests, campaign_states = excluded.campaign_states,
    run_snapshots = excluded.run_snapshots, updated_at = excluded.updated_at
RETURNING *;

-- name: DeleteLocalProfile :exec
DELETE FROM local_profile WHERE id = 1;