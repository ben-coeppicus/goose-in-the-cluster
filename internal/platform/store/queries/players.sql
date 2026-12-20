-- name: CreatePlayer :one
INSERT INTO players (
    id, display_name, role, flock_id, appearance, language, joined_at, last_seen_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetPlayer :one
SELECT * FROM players WHERE id = ?;

-- name: GetPlayerByOIDCSub :one
SELECT * FROM players WHERE oidc_sub = ?;

-- name: SetPlayerOIDCSub :exec
UPDATE players SET oidc_sub = ? WHERE id = ?;

-- name: ListPlayers :many
SELECT * FROM players ORDER BY joined_at, id;

-- name: ListPlayersByFlock :many
SELECT * FROM players WHERE flock_id = ? ORDER BY joined_at, id;

-- name: UpdatePlayerProfile :one
UPDATE players SET display_name = ?, language = ? WHERE id = ?
RETURNING *;

-- name: SetPlayerRole :exec
UPDATE players SET role = ? WHERE id = ?;

-- name: SetPlayerFlock :exec
UPDATE players SET flock_id = ? WHERE id = ?;

-- name: SetPlayerConnection :exec
UPDATE players SET connection = ?, last_seen_at = ? WHERE id = ?;

-- name: TouchPlayer :exec
UPDATE players SET last_seen_at = ? WHERE id = ?;

-- name: SetPlayerMuted :exec
UPDATE players SET muted = ?, mute_until = ? WHERE id = ?;

-- name: SetPlayerHost :exec
UPDATE players SET is_host = ? WHERE id = ?;

-- name: AddCareerPoints :exec
UPDATE players SET career_points = career_points + ?, goose_rank = ? WHERE id = ?;

-- name: SetPlayerCareer :exec
UPDATE players
SET career_points = ?, goose_rank = ?, reputation = ?,
    mentor_sessions = ?, learner_sessions = ?, unlocks = ?
WHERE id = ?;

-- name: SetPlayerAppearance :exec
UPDATE players SET appearance = ? WHERE id = ?;

-- name: DeletePlayer :exec
DELETE FROM players WHERE id = ?;

-- name: CountPlayers :one
SELECT count(*) FROM players;
