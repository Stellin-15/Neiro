-- name: CreateDeviceToken :one
INSERT INTO device_tokens (user_id, token_hash, device_name, platform)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- Returns nothing for a revoked token or a disabled user.
-- name: GetDeviceUser :one
SELECT users.id AS user_id, users.role, device_tokens.id AS device_id
FROM device_tokens
JOIN users ON users.id = device_tokens.user_id
WHERE device_tokens.token_hash = $1
  AND device_tokens.revoked_at IS NULL
  AND users.disabled_at IS NULL;

-- Writes at most once every five minutes per device.
-- name: TouchDeviceToken :exec
UPDATE device_tokens SET last_used_at = now()
WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < now() - interval '5 minutes');

-- name: ListDeviceTokens :many
SELECT * FROM device_tokens
WHERE user_id = $1 AND revoked_at IS NULL
ORDER BY created_at DESC;

-- The user id is part of the condition, so nobody can revoke another's device.
-- name: RevokeDeviceToken :execrows
UPDATE device_tokens SET revoked_at = now()
WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;

-- name: RevokeAllDeviceTokens :exec
UPDATE device_tokens SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;
