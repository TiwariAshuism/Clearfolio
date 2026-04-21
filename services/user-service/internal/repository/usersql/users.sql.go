package usersql

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

const createUser = `-- name: CreateUser :one
INSERT INTO users (email, password_hash, created_at, updated_at)
VALUES ($1, $2, $3, $4)
RETURNING id, email, COALESCE(display_name, ''), password_hash, created_at, updated_at
`

func (q *Queries) CreateUser(ctx context.Context, email string, passwordHash string, createdAt, updatedAt time.Time) (User, error) {
	row := q.db.QueryRow(ctx, createUser, email, passwordHash, createdAt, updatedAt)
	var u User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.DisplayName,
		&u.PasswordHash,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const getUserByEmail = `-- name: GetUserByEmail :one
SELECT id, email, COALESCE(display_name, ''), password_hash, created_at, updated_at
FROM users
WHERE email = $1 LIMIT 1
`

func (q *Queries) GetUserByEmail(ctx context.Context, email string) (User, error) {
	row := q.db.QueryRow(ctx, getUserByEmail, email)
	var u User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.DisplayName,
		&u.PasswordHash,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const getUserByID = `-- name: GetUserByID :one
SELECT id, email, COALESCE(display_name, ''), password_hash, created_at, updated_at
FROM users
WHERE id = $1 LIMIT 1
`

func (q *Queries) GetUserByID(ctx context.Context, id uint64) (User, error) {
	row := q.db.QueryRow(ctx, getUserByID, id)
	var u User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.DisplayName,
		&u.PasswordHash,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const updateUserProfile = `-- name: UpdateUserProfile :exec
UPDATE users
SET display_name = $1, updated_at = $2
WHERE id = $3
`

func (q *Queries) UpdateUserProfile(ctx context.Context, displayName string, updatedAt time.Time, id uint64) error {
	_, err := q.db.Exec(ctx, updateUserProfile, displayName, updatedAt, id)
	return err
}

func ErrNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
