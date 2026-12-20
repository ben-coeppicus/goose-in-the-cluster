-- name: CreateRun :one
INSERT INTO runs (
    id, flock_id, module_slug, module_title, frame, phase, day_index,
    started_at, solo, settings, chaos, director_state, campaign_slug,
    chapter_id, narrator_mood, scoring_variant, skin, modifiers, chaos_packs,
    story_cursor
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetRun :one
SELECT * FROM runs WHERE id = ?;

-- name: ListRuns :many
SELECT * FROM runs ORDER BY started_at DESC, id DESC;

-- name: ListRunsByFlock :many
SELECT * FROM runs WHERE flock_id = ? ORDER BY started_at DESC, id DESC;

-- name: ListRunsByPhase :many
SELECT * FROM runs WHERE phase = ? ORDER BY started_at DESC, id DESC;

-- name: GetActiveRunByFlock :one
SELECT * FROM runs
WHERE flock_id = ? AND phase != 'ended'
ORDER BY started_at DESC LIMIT 1;

-- name: GetActiveRun :one
SELECT * FROM runs
WHERE phase != 'ended'
ORDER BY started_at DESC LIMIT 1;

-- name: ListLiveRuns :many
SELECT * FROM runs
WHERE phase IN ('brief', 'adventure', 'reckoning')
ORDER BY started_at DESC, id DESC;

-- name: SetRunPhase :exec
UPDATE runs SET phase = ? WHERE id = ?;

-- name: SetRunPaused :exec
UPDATE runs SET paused = ? WHERE id = ?;

-- name: SetRunEnded :exec
UPDATE runs SET phase = 'ended', ended_at = ?, debrief_available = 1 WHERE id = ?;

-- name: SetRunCurrentBeat :exec
UPDATE runs SET current_beat_id = ?, narrator_mood = ? WHERE id = ?;

-- name: SetRunChaos :exec
UPDATE runs SET chaos = ?, director_state = ? WHERE id = ?;

-- name: SetRunStoryCursor :exec
UPDATE runs SET story_cursor = ? WHERE id = ?;

-- name: SetRunNarratorMood :exec
UPDATE runs SET narrator_mood = ? WHERE id = ?;

-- name: SetRunDebriefAvailable :exec
UPDATE runs SET debrief_available = ? WHERE id = ?;

-- name: AddRunPlayer :exec
INSERT INTO run_players (run_id, player_id, role) VALUES (?, ?, ?)
ON CONFLICT (run_id, player_id) DO UPDATE SET role = excluded.role;

-- name: ListRunPlayers :many
SELECT * FROM run_players WHERE run_id = ?;

-- name: IncrementHintsUsed :exec
UPDATE run_players SET hints_used = hints_used + 1 WHERE run_id = ? AND player_id = ?;

-- name: SetRunPauseClock :exec
UPDATE runs SET paused = ?, paused_at = ?, paused_seconds = ? WHERE id = ?;
