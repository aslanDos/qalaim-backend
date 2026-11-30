-- name: CreateCredentials :exec
INSERT INTO auth_credentials (user_id, password_hash, updated_at)
VALUES ($1, $2, $3);

-- name: GetCredentialsByUserID :one
SELECT user_id, password_hash, updated_at
FROM auth_credentials
WHERE user_id = $1;

-- name: UpdatePasswordHash :execrows
UPDATE auth_credentials
SET password_hash = $2, updated_at = $3
WHERE user_id = $1;

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (id, user_id, token_hash, family_id, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, user_id, token_hash, family_id, expires_at, revoked_at, replaced_by_id, created_at;

-- name: GetRefreshTokenByHashForUpdate :one
SELECT id, user_id, token_hash, family_id, expires_at, revoked_at, replaced_by_id, created_at
FROM refresh_tokens
WHERE token_hash = $1
FOR UPDATE;

-- name: RevokeRefreshToken :execrows
UPDATE refresh_tokens
SET revoked_at = $2, replaced_by_id = $3
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeRefreshTokenFamily :exec
UPDATE refresh_tokens
SET revoked_at = $2
WHERE family_id = $1 AND revoked_at IS NULL;

-- name: RevokeUserRefreshTokens :exec
UPDATE refresh_tokens
SET revoked_at = $2
WHERE user_id = $1 AND revoked_at IS NULL;
