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
RETURNING id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'), created_at, updated_at
`

func (q *Queries) CreateUser(ctx context.Context, email string, passwordHash string, createdAt, updatedAt time.Time) (User, error) {
	row := q.db.QueryRow(ctx, createUser, email, passwordHash, createdAt, updatedAt)
	var u User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.DisplayName,
		&u.PasswordHash,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const getUserByEmail = `-- name: GetUserByEmail :one
SELECT id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'), created_at, updated_at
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
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const getUserByID = `-- name: GetUserByID :one
SELECT id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'), created_at, updated_at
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
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const listUsersSummaries = `-- name: ListUsersSummaries :many
SELECT id, email, COALESCE(display_name, ''), COALESCE(role, 'user'), created_at, updated_at
FROM users
ORDER BY id ASC
LIMIT $1 OFFSET $2
`

func (q *Queries) ListUsersSummaries(ctx context.Context, limit int32, offset int32) ([]UserSummary, error) {
	rows, err := q.db.Query(ctx, listUsersSummaries, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []UserSummary
	for rows.Next() {
		var s UserSummary
		if err := rows.Scan(
			&s.ID,
			&s.Email,
			&s.DisplayName,
			&s.Role,
			&s.CreatedAt,
			&s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	return items, rows.Err()
}

const countUsers = `-- name: CountUsers :one
SELECT COUNT(*) FROM users
`

func (q *Queries) CountUsers(ctx context.Context) (int64, error) {
	row := q.db.QueryRow(ctx, countUsers)
	var n int64
	err := row.Scan(&n)
	return n, err
}

const getUserSummaryByID = `-- name: GetUserSummaryByID :one
SELECT id, email, COALESCE(display_name, ''), COALESCE(role, 'user'), created_at, updated_at
FROM users
WHERE id = $1 LIMIT 1
`

func (q *Queries) GetUserSummaryByID(ctx context.Context, id uint64) (UserSummary, error) {
	row := q.db.QueryRow(ctx, getUserSummaryByID, id)
	var s UserSummary
	err := row.Scan(
		&s.ID,
		&s.Email,
		&s.DisplayName,
		&s.Role,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	return s, err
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
