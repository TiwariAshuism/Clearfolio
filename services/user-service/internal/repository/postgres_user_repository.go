package repository

import (
	"context"
	"errors"
	"time"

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
		Role:         u.Role,
		IsSuspended:  u.IsSuspended,
		SuspendedAt:  u.SuspendedAt,
		SuspendedReason: u.SuspendedReason,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

func summaryToModel(s usersql.UserSummary) *model.UserSummary {
	return &model.UserSummary{
		ID:          s.ID,
		Email:       s.Email,
		DisplayName: s.DisplayName,
		Role:        s.Role,
		IsSuspended: s.IsSuspended,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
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
	user.Role = m.Role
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

func (r *postgresUserRepository) ListSummaries(ctx context.Context, limit, offset int32) ([]model.UserSummary, error) {
	rows, err := r.q.ListUsersSummaries(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]model.UserSummary, 0, len(rows))
	for _, row := range rows {
		s := summaryToModel(row)
		out = append(out, *s)
	}
	return out, nil
}

func (r *postgresUserRepository) CountUsers(ctx context.Context) (int64, error) {
	return r.q.CountUsers(ctx)
}

func (r *postgresUserRepository) GetSummaryByID(ctx context.Context, id uint64) (*model.UserSummary, error) {
	row, err := r.q.GetUserSummaryByID(ctx, id)
	if err != nil {
		if usersql.ErrNoRows(err) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return summaryToModel(row), nil
}

func (r *postgresUserRepository) SetSuspension(ctx context.Context, id uint64, suspended bool, reason string) error {
	now := time.Now()
	var suspendedAt *time.Time
	if suspended {
		suspendedAt = &now
	} else {
		suspendedAt = nil
		reason = ""
	}
	return r.q.SetUserSuspension(ctx, suspended, suspendedAt, reason, now, id)
}

func (r *postgresUserRepository) SetInviteToken(ctx context.Context, id uint64, tokenHash string, expiresAt time.Time) error {
	now := time.Now()
	return r.q.SetInviteToken(ctx, tokenHash, &expiresAt, now, id)
}

func (r *postgresUserRepository) ConsumeInviteToken(ctx context.Context, tokenHash string, passwordHash string, displayName string) (*model.User, error) {
	now := time.Now()
	row, err := r.q.ConsumeInviteToken(ctx, passwordHash, displayName, now, tokenHash)
	if err != nil {
		if usersql.ErrNoRows(err) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return rowToModel(row), nil
}

func (r *postgresUserRepository) SetPasswordResetToken(ctx context.Context, id uint64, tokenHash string, expiresAt time.Time) error {
	now := time.Now()
	return r.q.SetPasswordResetToken(ctx, tokenHash, &expiresAt, now, id)
}

func (r *postgresUserRepository) ConsumePasswordResetToken(ctx context.Context, tokenHash string, passwordHash string) (*model.User, error) {
	now := time.Now()
	row, err := r.q.ConsumePasswordResetToken(ctx, passwordHash, now, tokenHash)
	if err != nil {
		if usersql.ErrNoRows(err) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return rowToModel(row), nil
}

func (r *postgresUserRepository) AdminUpdatePasswordHash(ctx context.Context, id uint64, passwordHash string) error {
	now := time.Now()
	_, err := r.q.AdminUpdatePasswordHash(ctx, passwordHash, now, id)
	if err != nil {
		if usersql.ErrNoRows(err) {
			return ErrUserNotFound
		}
		return err
	}
	return nil
}
