-- name: CreateInvite :one
INSERT INTO invites (token_hash, email, created_by, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetOpenInvite :one
SELECT * FROM invites
WHERE token_hash = $1 AND used_at IS NULL AND revoked_at IS NULL AND expires_at > now();

-- Marks the invite used only if it is still open. Two people accepting at once
-- cannot both get a row back.
-- name: UseInvite :one
UPDATE invites SET used_at = now()
WHERE token_hash = $1 AND used_at IS NULL AND revoked_at IS NULL AND expires_at > now()
RETURNING *;

-- name: ListOpenInvites :many
SELECT * FROM invites
WHERE used_at IS NULL AND revoked_at IS NULL AND expires_at > now()
ORDER BY created_at DESC;

-- name: RevokeInvite :execrows
UPDATE invites SET revoked_at = now()
WHERE id = $1 AND used_at IS NULL AND revoked_at IS NULL;
