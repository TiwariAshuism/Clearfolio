package dto

import "time"

type AdminSetSuspendedRequest struct {
	Suspended bool   `json:"suspended"`
	Reason    string `json:"reason,omitempty"`
}

// AdminSetPasswordRequest sets a user's password directly (admin JWT only).
type AdminSetPasswordRequest struct {
	Password string `json:"password"`
}

type AdminInviteResponse struct {
	InviteToken string    `json:"invite_token"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type AdminPasswordResetResponse struct {
	ResetToken string    `json:"reset_token"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type AcceptInviteRequest struct {
	InviteToken string `json:"invite_token"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type ResetPasswordRequest struct {
	ResetToken string `json:"reset_token"`
	Password   string `json:"password"`
}

