-- name: AwardBadge :exec
INSERT INTO badge_awards (player_id, badge_id, awarded_at, run_id, evidence)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (player_id, badge_id) DO NOTHING;

-- name: ListBadgeAwards :many
SELECT * FROM badge_awards WHERE player_id = ? ORDER BY awarded_at;

-- name: UpsertPersonalBest :exec
INSERT INTO personal_bests (player_id, module_slug, score, achieved_at, run_id)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (player_id, module_slug) DO UPDATE SET
    score = excluded.score, achieved_at = excluded.achieved_at, run_id = excluded.run_id
WHERE excluded.score > personal_bests.score;

-- name: ListPersonalBests :many
SELECT * FROM personal_bests WHERE player_id = ? ORDER BY module_slug;

-- name: GrantAbility :exec
INSERT INTO ability_grants (player_id, ability_id, kind, name, description, uses_left)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (player_id, ability_id) DO UPDATE SET
    kind = excluded.kind, name = excluded.name, description = excluded.description,
    uses_left = excluded.uses_left;

-- name: RevokeAbilityGrants :exec
DELETE FROM ability_grants WHERE player_id = ?;

-- name: ListAbilityGrants :many
SELECT * FROM ability_grants WHERE player_id = ? ORDER BY ability_id;

-- name: GetAbilityGrant :one
SELECT * FROM ability_grants WHERE player_id = ? AND ability_id = ?;

-- name: ConsumeAbilityUse :exec
UPDATE ability_grants SET uses_left = uses_left - 1
WHERE player_id = ? AND ability_id = ? AND uses_left IS NOT NULL AND uses_left > 0;

-- name: CreateRoleRequest :one
INSERT INTO role_requests (id, player_id, current_role, requested_role, reason, at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListRoleRequests :many
SELECT * FROM role_requests ORDER BY at;

-- name: ListPendingRoleRequests :many
SELECT * FROM role_requests WHERE state = 'pending' ORDER BY at;

-- name: GetRoleRequest :one
SELECT * FROM role_requests WHERE id = ?;

-- name: ResolveRoleRequest :exec
UPDATE role_requests SET state = ? WHERE id = ?;

-- name: CreateMentorship :one
INSERT INTO mentorships (id, mentor_id, learner_id, objective_id, cross_flock, at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetMentorship :one
SELECT * FROM mentorships WHERE id = ?;

-- name: ListMentorships :many
SELECT * FROM mentorships ORDER BY at;

-- name: ListMentorshipsByPlayer :many
SELECT * FROM mentorships
WHERE mentor_id = ? OR learner_id = ? ORDER BY at;

-- name: EndMentorship :exec
UPDATE mentorships SET state = 'ended' WHERE id = ?;

-- name: IncrementHandoffs :exec
UPDATE mentorships SET handoffs = handoffs + 1 WHERE id = ?;

-- name: CreateHandoff :one
INSERT INTO mentorship_handoffs (id, mentorship_id, objective_id, note, at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: UpsertQuizAnswers :one
INSERT INTO quiz_answers (id, run_id, player_id, phase, answers, score, correct, total, at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (run_id, player_id, phase) DO UPDATE SET
    answers = excluded.answers, score = excluded.score, correct = excluded.correct,
    total = excluded.total, at = excluded.at
RETURNING *;

-- name: GetQuizAnswers :one
SELECT * FROM quiz_answers WHERE run_id = ? AND player_id = ? AND phase = ?;

-- name: CreateFeedback :one
INSERT INTO feedback (id, run_id, author_id, player_id, flock_id, text, rating, at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListFeedback :many
SELECT * FROM feedback WHERE run_id = ? ORDER BY at;

-- name: ListFeedbackByPlayer :many
SELECT * FROM feedback WHERE player_id = ? ORDER BY at;
