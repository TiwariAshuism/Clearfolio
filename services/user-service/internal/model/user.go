package model

import (
	"time"
)

type User struct {
	ID           uint64    `json:"id"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"display_name"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	IsSuspended  bool      `json:"is_suspended"`
	SuspendedAt  *time.Time `json:"suspended_at,omitempty"`
	SuspendedReason string `json:"suspended_reason,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
