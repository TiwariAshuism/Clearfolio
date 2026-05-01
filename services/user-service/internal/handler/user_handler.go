package handler

import (
	"errors"
	"fmt"

	"github.com/ashutoshkumar/crypto-app/services/user-service/api/dto"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/service"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type AuthHandler struct {
	authService service.UserService
}

func NewAuthHandler(authService service.UserService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(ctx *gofr.Context) (interface{}, error) {
	var req dto.RegisterRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}

	if err := h.authService.Register(ctx, req); err != nil {
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			return nil, gofrhttp.ErrorEntityAlreadyExist{}
		}
		if errors.Is(err, service.ErrWeakPassword) {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"password"}}
		}
		return nil, err
	}

	return map[string]string{"message": "user registered successfully"}, nil
}

func (h *AuthHandler) Login(ctx *gofr.Context) (interface{}, error) {
	var req dto.LoginRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}

	resp, err := h.authService.Login(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return nil, errUnauthorized{}
		}
		return nil, err
	}

	return resp, nil
}

func (h *AuthHandler) AcceptInvite(ctx *gofr.Context) (interface{}, error) {
	var req dto.AcceptInviteRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}
	resp, err := h.authService.AcceptInvite(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrWeakPassword) {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"password"}}
		}
		return nil, err
	}
	return resp, nil
}

func (h *AuthHandler) ResetPassword(ctx *gofr.Context) (interface{}, error) {
	var req dto.ResetPasswordRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}
	resp, err := h.authService.ResetPassword(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrWeakPassword) {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"password"}}
		}
		return nil, err
	}
	return resp, nil
}

func (h *AuthHandler) UpdateProfile(ctx *gofr.Context) (interface{}, error) {
	var req dto.UpdateProfileRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}

	userID, ok := middleware.UserIDFromContext(ctx.Context)
	if !ok {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}

	if err := h.authService.UpdateProfile(ctx, userID, req); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "user", Value: fmt.Sprintf("%d", userID)}
		}
		return nil, err
	}

	return map[string]string{"message": "profile updated successfully"}, nil
}
