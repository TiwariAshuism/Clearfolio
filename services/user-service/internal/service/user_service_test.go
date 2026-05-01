package service

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/user-service/api/dto"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockUserRepo struct {
	users map[string]*model.User
}

func (m *mockUserRepo) Create(ctx context.Context, user *model.User) error {
	if user.Role == "" {
		user.Role = utils.RoleUser
	}
	m.users[user.Email] = user
	user.ID = uint64(len(m.users))
	return nil
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	user, ok := m.users[email]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	return user, nil
}

func (m *mockUserRepo) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, repository.ErrUserNotFound
}

func (m *mockUserRepo) Update(ctx context.Context, user *model.User) error {
	m.users[user.Email] = user
	return nil
}

func (m *mockUserRepo) ListSummaries(ctx context.Context, limit, offset int32) ([]model.UserSummary, error) {
	_ = ctx
	out := make([]model.UserSummary, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, model.UserSummary{
			ID:          u.ID,
			Email:       u.Email,
			DisplayName: u.DisplayName,
			Role:        u.Role,
			CreatedAt:   u.CreatedAt,
			UpdatedAt:   u.UpdatedAt,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	start := int(offset)
	if start > len(out) {
		return []model.UserSummary{}, nil
	}
	end := start + int(limit)
	if end > len(out) {
		end = len(out)
	}
	return out[start:end], nil
}

func (m *mockUserRepo) CountUsers(ctx context.Context) (int64, error) {
	_ = ctx
	return int64(len(m.users)), nil
}

func (m *mockUserRepo) GetSummaryByID(ctx context.Context, id uint64) (*model.UserSummary, error) {
	u, err := m.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &model.UserSummary{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Role:        u.Role,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}, nil
}

func (m *mockUserRepo) SetSuspension(ctx context.Context, id uint64, suspended bool, reason string) error {
	u, err := m.GetByID(ctx, id)
	if err != nil {
		return err
	}
	u.IsSuspended = suspended
	if suspended {
		now := time.Now()
		u.SuspendedAt = &now
		u.SuspendedReason = reason
	} else {
		u.SuspendedAt = nil
		u.SuspendedReason = ""
	}
	return nil
}

func (m *mockUserRepo) SetInviteToken(ctx context.Context, id uint64, tokenHash string, expiresAt time.Time) error {
	u, err := m.GetByID(ctx, id)
	if err != nil {
		return err
	}
	_ = expiresAt
	u.UpdatedAt = time.Now()
	// Store token hash in PasswordHash field is wrong; keep in email-keyed side map is overkill for these tests.
	_ = tokenHash
	return nil
}

func (m *mockUserRepo) ConsumeInviteToken(ctx context.Context, tokenHash string, passwordHash string, displayName string) (*model.User, error) {
	_ = tokenHash
	// For unit tests that don't cover invite flow, return not found.
	return nil, repository.ErrUserNotFound
}

func (m *mockUserRepo) SetPasswordResetToken(ctx context.Context, id uint64, tokenHash string, expiresAt time.Time) error {
	u, err := m.GetByID(ctx, id)
	if err != nil {
		return err
	}
	_ = expiresAt
	u.UpdatedAt = time.Now()
	_ = tokenHash
	return nil
}

func (m *mockUserRepo) ConsumePasswordResetToken(ctx context.Context, tokenHash string, passwordHash string) (*model.User, error) {
	_ = tokenHash
	_ = passwordHash
	return nil, repository.ErrUserNotFound
}

func (m *mockUserRepo) AdminUpdatePasswordHash(ctx context.Context, id uint64, passwordHash string) error {
	_ = id
	_ = passwordHash
	return nil
}

func TestUserService_Register(t *testing.T) {
	repo := &mockUserRepo{users: make(map[string]*model.User)}
	jwtManager := utils.NewJWTManager("secret", "issuer", 1*time.Hour, "")
	svc := NewUserService(repo, jwtManager, nil)

	t.Run("successful registration", func(t *testing.T) {
		req := dto.RegisterRequest{
			Email:    openapi_types.Email("test@example.com"),
			Password: "password123",
		}
		err := svc.Register(context.Background(), req)
		assert.NoError(t, err)
		assert.Contains(t, repo.users, "test@example.com")
	})

	t.Run("duplicate email", func(t *testing.T) {
		req := dto.RegisterRequest{
			Email:    openapi_types.Email("test@example.com"),
			Password: "password123",
		}
		err := svc.Register(context.Background(), req)
		assert.ErrorIs(t, err, ErrEmailAlreadyExists)
	})
}

func TestUserService_Login(t *testing.T) {
	repo := &mockUserRepo{users: make(map[string]*model.User)}
	jwtManager := utils.NewJWTManager("secret", "issuer", 1*time.Hour, "")
	svc := NewUserService(repo, jwtManager, nil)

	require.NoError(t, svc.Register(context.Background(), dto.RegisterRequest{
		Email:    openapi_types.Email("test@example.com"),
		Password: "password123",
	}))

	tests := []struct {
		name      string
		req       dto.LoginRequest
		wantErr   error
		wantToken bool
	}{
		{
			name: "success",
			req: dto.LoginRequest{
				Email:    openapi_types.Email("test@example.com"),
				Password: "password123",
			},
			wantToken: true,
		},
		{
			name: "wrong password",
			req: dto.LoginRequest{
				Email:    openapi_types.Email("test@example.com"),
				Password: "wrongpassword",
			},
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "unknown user",
			req: dto.LoginRequest{
				Email:    openapi_types.Email("nobody@example.com"),
				Password: "password123",
			},
			wantErr: ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := svc.Login(context.Background(), tt.req)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, resp)
				return
			}
			require.NoError(t, err)
			if tt.wantToken {
				assert.NotEmpty(t, resp.AccessToken)
				assert.Equal(t, "Bearer", resp.TokenType)
				require.NotNil(t, resp.Role)
				assert.Equal(t, utils.RoleUser, *resp.Role)
			}
		})
	}
}

func TestUserService_AdminListUsers(t *testing.T) {
	repo := &mockUserRepo{users: make(map[string]*model.User)}
	jwtManager := utils.NewJWTManager("secret", "issuer", 1*time.Hour, "")
	svc := NewUserService(repo, jwtManager, nil)
	ctx := context.Background()

	require.NoError(t, svc.Register(ctx, dto.RegisterRequest{
		Email:    openapi_types.Email("a@example.com"),
		Password: "password123",
	}))
	require.NoError(t, svc.Register(ctx, dto.RegisterRequest{
		Email:    openapi_types.Email("b@example.com"),
		Password: "password123",
	}))

	items, total, err := svc.AdminListUsers(ctx, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, items, 2)
	assert.Equal(t, uint64(1), items[0].ID)
	assert.Equal(t, uint64(2), items[1].ID)

	page, total2, err := svc.AdminListUsers(ctx, 1, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total2)
	require.Len(t, page, 1)
	assert.Equal(t, uint64(2), page[0].ID)
}

func TestUserService_AdminGetUser(t *testing.T) {
	repo := &mockUserRepo{users: make(map[string]*model.User)}
	jwtManager := utils.NewJWTManager("secret", "issuer", 1*time.Hour, "")
	svc := NewUserService(repo, jwtManager, nil)
	ctx := context.Background()

	require.NoError(t, svc.Register(ctx, dto.RegisterRequest{
		Email:    openapi_types.Email("who@example.com"),
		Password: "password123",
	}))
	user, _ := repo.GetByEmail(ctx, "who@example.com")

	got, err := svc.AdminGetUser(ctx, user.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, user.ID, got.ID)
	assert.Equal(t, "who@example.com", got.Email)
	assert.Equal(t, utils.RoleUser, got.Role)

	_, err = svc.AdminGetUser(ctx, 99999)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserService_UpdateProfile(t *testing.T) {
	repo := &mockUserRepo{users: make(map[string]*model.User)}
	jwtManager := utils.NewJWTManager("secret", "issuer", 1*time.Hour, "")
	svc := NewUserService(repo, jwtManager, nil)

	ctx := context.Background()
	email := "test@example.com"
	require.NoError(t, svc.Register(ctx, dto.RegisterRequest{
		Email:    openapi_types.Email(email),
		Password: "password123",
	}))
	user, _ := repo.GetByEmail(ctx, email)

	t.Run("successful profile update", func(t *testing.T) {
		req := dto.UpdateProfileRequest{
			DisplayName: "John Doe",
		}
		err := svc.UpdateProfile(ctx, user.ID, req)
		assert.NoError(t, err)

		updatedUser, _ := repo.GetByID(ctx, user.ID)
		assert.Equal(t, "John Doe", updatedUser.DisplayName)
	})
}
