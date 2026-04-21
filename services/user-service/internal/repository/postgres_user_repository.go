package repository

import (
	"context"
	"errors"

	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/repository/usersql"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type postgresUserRepository struct {
	q *usersql.Queries
}

func NewPostgresUserRepository(db *pgxpool.Pool) UserRepository {
	return &postgresUserRepository{q: usersql.New(db)}
}

func rowToModel(u usersql.User) *model.User {
	return &model.User{
		ID:           u.ID,
		Email:        u.Email,
		DisplayName:  u.DisplayName,
		PasswordHash: u.PasswordHash,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

func (r *postgresUserRepository) Create(ctx context.Context, user *model.User) error {
	row, err := r.q.CreateUser(ctx, user.Email, user.PasswordHash, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return err
	}
	m := rowToModel(row)
	user.ID = m.ID
	user.DisplayName = m.DisplayName
	user.CreatedAt = m.CreatedAt
	user.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if usersql.ErrNoRows(err) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return rowToModel(row), nil
}

func (r *postgresUserRepository) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		if usersql.ErrNoRows(err) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return rowToModel(row), nil
}

func (r *postgresUserRepository) Update(ctx context.Context, user *model.User) error {
	return r.q.UpdateUserProfile(ctx, user.DisplayName, user.UpdatedAt, user.ID)
}
