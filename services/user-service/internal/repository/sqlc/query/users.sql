-- name: CreateUser :one
INSERT INTO users (email, password_hash, created_at, updated_at)
VALUES ($1, $2, $3, $4)
RETURNING id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
          is_suspended, suspended_at, COALESCE(suspended_reason, ''),
          COALESCE(invite_token_hash, ''), invite_expires_at,
          COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
          created_at, updated_at;

-- name: GetUserByEmail :one
SELECT id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
       is_suspended, suspended_at, COALESCE(suspended_reason, ''),
       COALESCE(invite_token_hash, ''), invite_expires_at,
       COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
       created_at, updated_at
FROM users
WHERE email = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
       is_suspended, suspended_at, COALESCE(suspended_reason, ''),
       COALESCE(invite_token_hash, ''), invite_expires_at,
       COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
       created_at, updated_at
FROM users
WHERE id = $1 LIMIT 1;

-- name: ListUsersSummaries :many
SELECT id, email, COALESCE(display_name, ''), COALESCE(role, 'user'),
       is_suspended, created_at, updated_at
FROM users
ORDER BY id ASC
LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: GetUserSummaryByID :one
SELECT id, email, COALESCE(display_name, ''), COALESCE(role, 'user'),
       is_suspended, created_at, updated_at
FROM users
WHERE id = $1 LIMIT 1;

-- name: SetUserSuspension :exec
UPDATE users
SET is_suspended = $1, suspended_at = $2, suspended_reason = $3, updated_at = $4
WHERE id = $5;

-- name: SetInviteToken :exec
UPDATE users
SET invite_token_hash = $1, invite_expires_at = $2, updated_at = $3
WHERE id = $4;

-- name: ConsumeInviteToken :one
UPDATE users
SET invite_token_hash = NULL, invite_expires_at = NULL, password_hash = $1, display_name = $2, updated_at = $3
WHERE invite_token_hash = $4 AND invite_expires_at > NOW()
RETURNING id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
          is_suspended, suspended_at, COALESCE(suspended_reason, ''),
          COALESCE(invite_token_hash, ''), invite_expires_at,
          COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
          created_at, updated_at;

-- name: SetPasswordResetToken :exec
UPDATE users
SET password_reset_token_hash = $1, password_reset_expires_at = $2, updated_at = $3
WHERE id = $4;

-- name: ConsumePasswordResetToken :one
UPDATE users
SET password_reset_token_hash = NULL, password_reset_expires_at = NULL, password_hash = $1, updated_at = $2
WHERE password_reset_token_hash = $3 AND password_reset_expires_at > NOW()
RETURNING id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
          is_suspended, suspended_at, COALESCE(suspended_reason, ''),
          COALESCE(invite_token_hash, ''), invite_expires_at,
          COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
          created_at, updated_at;

-- name: UpdateUserProfile :exec
UPDATE users
SET display_name = $1, updated_at = $2
WHERE id = $3;

-- name: AdminUpdatePasswordHash :one
UPDATE users
SET password_hash = $1,
    password_reset_token_hash = NULL,
    password_reset_expires_at = NULL,
    updated_at = $2
WHERE id = $3
RETURNING id;
