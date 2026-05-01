package repository

import (
	"context"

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
}
