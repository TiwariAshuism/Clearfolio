package usersql

import (
	"time"
)

// User is a row from the users table including credentials.
type User struct {
	ID           uint64    `db:"id" json:"id"`
	Email        string    `db:"email" json:"email"`
	DisplayName  string    `db:"display_name" json:"display_name"`
	PasswordHash string    `db:"password_hash" json:"password_hash"`
	Role         string    `db:"role" json:"role"`
	IsSuspended  bool      `db:"is_suspended" json:"is_suspended"`
	SuspendedAt  *time.Time `db:"suspended_at" json:"suspended_at"`
	SuspendedReason string `db:"suspended_reason" json:"suspended_reason"`
	InviteTokenHash string `db:"invite_token_hash" json:"invite_token_hash"`
	InviteExpiresAt *time.Time `db:"invite_expires_at" json:"invite_expires_at"`
	PasswordResetTokenHash string `db:"password_reset_token_hash" json:"password_reset_token_hash"`
	PasswordResetExpiresAt *time.Time `db:"password_reset_expires_at" json:"password_reset_expires_at"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

// UserSummary is a non-sensitive projection for admin listings.
type UserSummary struct {
	ID          uint64    `db:"id" json:"id"`
	Email       string    `db:"email" json:"email"`
	DisplayName string    `db:"display_name" json:"display_name"`
	Role        string    `db:"role" json:"role"`
	IsSuspended bool      `db:"is_suspended" json:"is_suspended"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}
