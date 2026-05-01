package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ashutoshkumar/crypto-app/services/user-service/api/dto"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type mockUserService struct {
	mock.Mock
}

func (m *mockUserService) Register(ctx context.Context, req dto.RegisterRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *mockUserService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.AuthResponse), args.Error(1)
}

func (m *mockUserService) UpdateProfile(ctx context.Context, userID uint64, req dto.UpdateProfileRequest) error {
	args := m.Called(ctx, userID, req)
	return args.Error(0)
}

func (m *mockUserService) AdminListUsers(ctx context.Context, limit, offset int32) ([]model.UserSummary, int64, error) {
	args := m.Called(ctx, limit, offset)
	var items []model.UserSummary
	if v := args.Get(0); v != nil {
		if typed, ok := v.([]model.UserSummary); ok {
			items = typed
		}
	}
	var total int64
	if v := args.Get(1); v != nil {
		if n, ok := v.(int64); ok {
			total = n
		}
	}
	return items, total, args.Error(2)
}

func (m *mockUserService) AdminGetUser(ctx context.Context, id uint64) (*model.UserSummary, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	u, ok := args.Get(0).(*model.UserSummary)
	if !ok {
		return nil, args.Error(1)
	}
	return u, args.Error(1)
}

func (m *mockUserService) AdminGetUserByEmail(ctx context.Context, email string) (*model.UserSummary, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	u, ok := args.Get(0).(*model.UserSummary)
	if !ok {
		return nil, args.Error(1)
	}
	return u, args.Error(1)
}

func (m *mockUserService) AdminSetSuspended(ctx context.Context, id uint64, suspended bool, reason string) error {
	args := m.Called(ctx, id, suspended, reason)
	return args.Error(0)
}

func (m *mockUserService) AdminCreateInvite(ctx context.Context, id uint64) (*dto.AdminInviteResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.AdminInviteResponse), args.Error(1)
}

func (m *mockUserService) AdminCreatePasswordReset(ctx context.Context, id uint64) (*dto.AdminPasswordResetResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.AdminPasswordResetResponse), args.Error(1)
}

func (m *mockUserService) AdminSetPassword(ctx context.Context, id uint64, password string) error {
	args := m.Called(ctx, id, password)
	return args.Error(0)
}

func (m *mockUserService) AcceptInvite(ctx context.Context, req dto.AcceptInviteRequest) (*dto.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.AuthResponse), args.Error(1)
}

func (m *mockUserService) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) (*dto.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.AuthResponse), args.Error(1)
}

func TestAuthHandler_UpdateProfile(t *testing.T) {
	t.Run("successful profile update", func(t *testing.T) {
		mockSvc := new(mockUserService)
		t.Cleanup(func() { mockSvc.AssertExpectations(t) })
		h := NewAuthHandler(mockSvc)

		reqBody := []byte(`{"display_name":"John Doe"}`)
		r := httptest.NewRequest(http.MethodPatch, "/api/v1/user/profile", bytes.NewBuffer(reqBody))
		r.Header.Set("Content-Type", "application/json")

		ctx := &gofr.Context{
			Context: middleware.WithUserID(r.Context(), 123),
			Request: gofrhttp.NewRequest(r),
		}

		mockSvc.On("UpdateProfile", mock.Anything, uint64(123), mock.Anything).Return(nil)

		resp, err := h.UpdateProfile(ctx)

		assert.NoError(t, err)
		m, ok := resp.(map[string]string)
		assert.True(t, ok)
		assert.Equal(t, "profile updated successfully", m["message"])
	})
}
