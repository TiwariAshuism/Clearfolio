package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ashutoshkumar/crypto-app/services/user-service/api/dto"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/middleware"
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

func TestAuthHandler_UpdateProfile(t *testing.T) {
	t.Run("successful profile update", func(t *testing.T) {
		mockSvc := new(mockUserService)
		h := NewAuthHandler(mockSvc)

		reqBody := []byte(`{"display_name":"John Doe"}`)
		r := httptest.NewRequest(http.MethodPatch, "/api/v1/user/profile", bytes.NewBuffer(reqBody))
		r.Header.Set("Content-Type", "application/json")

		ctx := &gofr.Context{
			Context: middleware.WithUserID(r.Context(), 123),
			Request:   gofrhttp.NewRequest(r),
		}

		mockSvc.On("UpdateProfile", mock.Anything, uint64(123), mock.Anything).Return(nil)

		resp, err := h.UpdateProfile(ctx)

		assert.NoError(t, err)
		m, ok := resp.(map[string]string)
		assert.True(t, ok)
		assert.Equal(t, "profile updated successfully", m["message"])
	})
}
