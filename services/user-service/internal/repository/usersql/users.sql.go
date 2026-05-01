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
RETURNING id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
          is_suspended, suspended_at, COALESCE(suspended_reason, ''),
          COALESCE(invite_token_hash, ''), invite_expires_at,
          COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
          created_at, updated_at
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
		&u.IsSuspended,
		&u.SuspendedAt,
		&u.SuspendedReason,
		&u.InviteTokenHash,
		&u.InviteExpiresAt,
		&u.PasswordResetTokenHash,
		&u.PasswordResetExpiresAt,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const getUserByEmail = `-- name: GetUserByEmail :one
SELECT id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
       is_suspended, suspended_at, COALESCE(suspended_reason, ''),
       COALESCE(invite_token_hash, ''), invite_expires_at,
       COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
       created_at, updated_at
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
		&u.IsSuspended,
		&u.SuspendedAt,
		&u.SuspendedReason,
		&u.InviteTokenHash,
		&u.InviteExpiresAt,
		&u.PasswordResetTokenHash,
		&u.PasswordResetExpiresAt,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const getUserByID = `-- name: GetUserByID :one
SELECT id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
       is_suspended, suspended_at, COALESCE(suspended_reason, ''),
       COALESCE(invite_token_hash, ''), invite_expires_at,
       COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
       created_at, updated_at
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
		&u.IsSuspended,
		&u.SuspendedAt,
		&u.SuspendedReason,
		&u.InviteTokenHash,
		&u.InviteExpiresAt,
		&u.PasswordResetTokenHash,
		&u.PasswordResetExpiresAt,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const listUsersSummaries = `-- name: ListUsersSummaries :many
SELECT id, email, COALESCE(display_name, ''), COALESCE(role, 'user'),
       is_suspended, created_at, updated_at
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
			&s.IsSuspended,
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
SELECT id, email, COALESCE(display_name, ''), COALESCE(role, 'user'),
       is_suspended, created_at, updated_at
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
		&s.IsSuspended,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	return s, err
}

const setUserSuspension = `-- name: SetUserSuspension :exec
UPDATE users
SET is_suspended = $1, suspended_at = $2, suspended_reason = $3, updated_at = $4
WHERE id = $5
`

func (q *Queries) SetUserSuspension(ctx context.Context, isSuspended bool, suspendedAt *time.Time, suspendedReason string, updatedAt time.Time, id uint64) error {
	_, err := q.db.Exec(ctx, setUserSuspension, isSuspended, suspendedAt, suspendedReason, updatedAt, id)
	return err
}

const setInviteToken = `-- name: SetInviteToken :exec
UPDATE users
SET invite_token_hash = $1, invite_expires_at = $2, updated_at = $3
WHERE id = $4
`

func (q *Queries) SetInviteToken(ctx context.Context, inviteTokenHash string, inviteExpiresAt *time.Time, updatedAt time.Time, id uint64) error {
	_, err := q.db.Exec(ctx, setInviteToken, inviteTokenHash, inviteExpiresAt, updatedAt, id)
	return err
}

const consumeInviteToken = `-- name: ConsumeInviteToken :one
UPDATE users
SET invite_token_hash = NULL, invite_expires_at = NULL, password_hash = $1, display_name = $2, updated_at = $3
WHERE invite_token_hash = $4 AND invite_expires_at > NOW()
RETURNING id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
          is_suspended, suspended_at, COALESCE(suspended_reason, ''),
          COALESCE(invite_token_hash, ''), invite_expires_at,
          COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
          created_at, updated_at
`

func (q *Queries) ConsumeInviteToken(ctx context.Context, passwordHash string, displayName string, updatedAt time.Time, inviteTokenHash string) (User, error) {
	row := q.db.QueryRow(ctx, consumeInviteToken, passwordHash, displayName, updatedAt, inviteTokenHash)
	var u User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.DisplayName,
		&u.PasswordHash,
		&u.Role,
		&u.IsSuspended,
		&u.SuspendedAt,
		&u.SuspendedReason,
		&u.InviteTokenHash,
		&u.InviteExpiresAt,
		&u.PasswordResetTokenHash,
		&u.PasswordResetExpiresAt,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	return u, err
}

const setPasswordResetToken = `-- name: SetPasswordResetToken :exec
UPDATE users
SET password_reset_token_hash = $1, password_reset_expires_at = $2, updated_at = $3
WHERE id = $4
`

func (q *Queries) SetPasswordResetToken(ctx context.Context, passwordResetTokenHash string, passwordResetExpiresAt *time.Time, updatedAt time.Time, id uint64) error {
	_, err := q.db.Exec(ctx, setPasswordResetToken, passwordResetTokenHash, passwordResetExpiresAt, updatedAt, id)
	return err
}

const consumePasswordResetToken = `-- name: ConsumePasswordResetToken :one
UPDATE users
SET password_reset_token_hash = NULL, password_reset_expires_at = NULL, password_hash = $1, updated_at = $2
WHERE password_reset_token_hash = $3 AND password_reset_expires_at > NOW()
RETURNING id, email, COALESCE(display_name, ''), password_hash, COALESCE(role, 'user'),
          is_suspended, suspended_at, COALESCE(suspended_reason, ''),
          COALESCE(invite_token_hash, ''), invite_expires_at,
          COALESCE(password_reset_token_hash, ''), password_reset_expires_at,
          created_at, updated_at
`

func (q *Queries) ConsumePasswordResetToken(ctx context.Context, passwordHash string, updatedAt time.Time, passwordResetTokenHash string) (User, error) {
	row := q.db.QueryRow(ctx, consumePasswordResetToken, passwordHash, updatedAt, passwordResetTokenHash)
	var u User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.DisplayName,
		&u.PasswordHash,
		&u.Role,
		&u.IsSuspended,
		&u.SuspendedAt,
		&u.SuspendedReason,
		&u.InviteTokenHash,
		&u.InviteExpiresAt,
		&u.PasswordResetTokenHash,
		&u.PasswordResetExpiresAt,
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

const adminUpdatePasswordHash = `-- name: AdminUpdatePasswordHash :one
UPDATE users
SET password_hash = $1,
    password_reset_token_hash = NULL,
    password_reset_expires_at = NULL,
    updated_at = $2
WHERE id = $3
RETURNING id
`

func (q *Queries) AdminUpdatePasswordHash(ctx context.Context, passwordHash string, updatedAt time.Time, id uint64) (uint64, error) {
	row := q.db.QueryRow(ctx, adminUpdatePasswordHash, passwordHash, updatedAt, id)
	var out uint64
	err := row.Scan(&out)
	return out, err
}

func ErrNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
