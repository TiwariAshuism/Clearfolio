-- name: CreateUser :one
INSERT INTO users (email, password_hash, created_at, updated_at)
VALUES ($1, $2, $3, $4)
RETURNING id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'), created_at, updated_at;

-- name: GetUserByEmail :one
SELECT id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'), created_at, updated_at
FROM users
WHERE email = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'), created_at, updated_at
FROM users
WHERE id = $1 LIMIT 1;

-- name: ListUsersSummaries :many
SELECT id, email, COALESCE(display_name, ''), COALESCE(role, 'user'), created_at, updated_at
FROM users
ORDER BY id ASC
LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: GetUserSummaryByID :one
SELECT id, email, COALESCE(display_name, ''), COALESCE(role, 'user'), created_at, updated_at
FROM users
WHERE id = $1 LIMIT 1;

-- name: UpdateUserProfile :exec
UPDATE users
SET display_name = $1, updated_at = $2
WHERE id = $3;
