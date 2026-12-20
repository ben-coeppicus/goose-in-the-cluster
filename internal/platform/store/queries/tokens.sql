-- name: CreateToken :one
INSERT INTO tokens (token_hash, principal, player_id, label, expires_at, created_at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetToken :one
SELECT * FROM tokens WHERE token_hash = ? AND revoked = 0;

-- name: RevokeToken :exec
UPDATE tokens SET revoked = 1 WHERE token_hash = ?;

-- name: RevokePlayerTokens :exec
UPDATE tokens SET revoked = 1 WHERE player_id = ?;

-- name: ListTokens :many
SELECT * FROM tokens WHERE revoked = 0 ORDER BY created_at;

-- name: DeleteExpiredTokens :exec
DELETE FROM tokens WHERE expires_at IS NOT NULL AND expires_at < ?;
