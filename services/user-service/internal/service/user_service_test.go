package service

import (
	"context"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/ashutoshkumar/crypto-app/services/user-service/api/dto"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockUserRepo struct {
	users map[string]*model.User
}

func (m *mockUserRepo) Create(ctx context.Context, user *model.User) error {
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
			}
		})
	}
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
