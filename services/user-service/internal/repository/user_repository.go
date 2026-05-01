package repository

import (
	"context"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, id uint64) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	ListSummaries(ctx context.Context, limit, offset int32) ([]model.UserSummary, error)
	CountUsers(ctx context.Context) (int64, error)
	GetSummaryByID(ctx context.Context, id uint64) (*model.UserSummary, error)
	SetSuspension(ctx context.Context, id uint64, suspended bool, reason string) error
	SetInviteToken(ctx context.Context, id uint64, tokenHash string, expiresAt time.Time) error
	ConsumeInviteToken(ctx context.Context, tokenHash string, passwordHash string, displayName string) (*model.User, error)
	SetPasswordResetToken(ctx context.Context, id uint64, tokenHash string, expiresAt time.Time) error
	ConsumePasswordResetToken(ctx context.Context, tokenHash string, passwordHash string) (*model.User, error)
	AdminUpdatePasswordHash(ctx context.Context, id uint64, passwordHash string) error
}
