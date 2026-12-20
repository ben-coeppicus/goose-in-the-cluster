-- name: CreateBeat :one
INSERT INTO beats (id, run_id, ord, title, kind, body, choices)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetBeat :one
SELECT * FROM beats WHERE id = ?;

-- name: ListBeatsByRun :many
SELECT * FROM beats WHERE run_id = ? ORDER BY ord;

-- name: RevealBeat :exec
UPDATE beats SET revealed_at = ? WHERE id = ?;

-- name: CreateNarratorLine :one
INSERT INTO narrator_lines (id, run_id, speaker, character_id, text, tone, at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListNarratorLines :many
SELECT * FROM narrator_lines WHERE run_id = ? ORDER BY at DESC, id DESC LIMIT ?;

-- name: CreateDeclaration :one
INSERT INTO declarations (
    id, run_id, player_id, kind, text, target_player_id, choice_id, evidence, at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetDeclaration :one
SELECT * FROM declarations WHERE id = ?;

-- name: ListDeclarations :many
SELECT * FROM declarations WHERE run_id = ? ORDER BY at, id;

-- name: UpdateDeclarationStatus :exec
UPDATE declarations SET status = ?, response = ? WHERE id = ?;

-- name: ListDeclarationsByPlayer :many
SELECT * FROM declarations WHERE player_id = ? ORDER BY at, id;

-- name: CreateHint :one
INSERT INTO hints (id, run_id, player_id, objective_id, level, text, at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListHints :many
SELECT * FROM hints WHERE run_id = ? ORDER BY at, id;

-- name: ListHintsByPlayer :many
SELECT * FROM hints WHERE run_id = ? AND player_id = ? ORDER BY at, id;

-- name: CreateMessage :one
INSERT INTO messages (id, run_id, player_id, display_name, channel, text, at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetMessage :one
SELECT * FROM messages WHERE id = ?;

-- name: ListMessages :many
SELECT * FROM messages WHERE run_id = ? ORDER BY at, id;

-- name: ListMessagesByChannel :many
SELECT * FROM messages WHERE run_id = ? AND channel = ? ORDER BY at, id;

-- name: TombstoneMessage :exec
UPDATE messages SET deleted = 1, text = '' WHERE id = ?;

-- name: CastVote :one
INSERT INTO votes (run_id, voter_id, accused_id, reason, at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (run_id, voter_id)
DO UPDATE SET accused_id = excluded.accused_id, reason = excluded.reason, at = excluded.at
RETURNING *;

-- name: ListVotes :many
SELECT * FROM votes WHERE run_id = ? ORDER BY at;

-- name: SetBeatRef :exec
UPDATE beats SET ref = ? WHERE id = ?;

-- name: GetBeatByRef :one
-- Resolves an authored (module) beat id within one run: the stored id is
-- run-scoped when the plain id was already taken by another run.
SELECT * FROM beats WHERE run_id = ? AND (ref = ? OR id = ?) LIMIT 1;
