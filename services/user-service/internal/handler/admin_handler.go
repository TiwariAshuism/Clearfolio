package handler

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/ashutoshkumar/crypto-app/services/user-service/api/dto"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/service"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type AdminHandler struct {
	svc service.UserService
}

func NewAdminHandler(svc service.UserService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

func parseLimitOffset(ctx *gofr.Context) (int32, int32, error) {
	limit := int32(50)
	offset := int32(0)
	if raw := ctx.Param("limit"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || v < 1 || v > 200 {
			return 0, 0, gofrhttp.ErrorInvalidParam{Params: []string{"limit"}}
		}
		limit = int32(v)
	}
	if raw := ctx.Param("offset"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || v < 0 {
			return 0, 0, gofrhttp.ErrorInvalidParam{Params: []string{"offset"}}
		}
		offset = int32(v)
	}
	return limit, offset, nil
}

func (h *AdminHandler) ListUsers(ctx *gofr.Context) (interface{}, error) {
	limit, offset, err := parseLimitOffset(ctx)
	if err != nil {
		return nil, err
	}

	items, total, err := h.svc.AdminListUsers(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"items": items,
		"total": total,
	}, nil
}

func (h *AdminHandler) GetUser(ctx *gofr.Context) (interface{}, error) {
	raw := ctx.PathParam("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"id"}}
	}

	user, err := h.svc.AdminGetUser(ctx, id)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "user", Value: fmt.Sprintf("%d", id)}
		}
		return nil, err
	}
	return user, nil
}

func (h *AdminHandler) GetUserByEmail(ctx *gofr.Context) (interface{}, error) {
	raw := strings.TrimSpace(ctx.Param("email"))
	if raw == "" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"email"}}
	}

	user, err := h.svc.AdminGetUserByEmail(ctx, raw)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "user", Value: raw}
		}
		return nil, err
	}
	return user, nil
}

func (h *AdminHandler) SetSuspended(ctx *gofr.Context) (interface{}, error) {
	raw := ctx.PathParam("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"id"}}
	}

	var req dto.AdminSetSuspendedRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}

	if err := h.svc.AdminSetSuspended(ctx, id, req.Suspended, req.Reason); err != nil {
		if err == repository.ErrUserNotFound {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "user", Value: fmt.Sprintf("%d", id)}
		}
		return nil, err
	}
	return map[string]string{"message": "updated suspension state"}, nil
}

func (h *AdminHandler) CreateInvite(ctx *gofr.Context) (interface{}, error) {
	raw := ctx.PathParam("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"id"}}
	}
	resp, err := h.svc.AdminCreateInvite(ctx, id)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "user", Value: fmt.Sprintf("%d", id)}
		}
		return nil, err
	}
	return resp, nil
}

func (h *AdminHandler) CreatePasswordReset(ctx *gofr.Context) (interface{}, error) {
	raw := ctx.PathParam("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"id"}}
	}
	resp, err := h.svc.AdminCreatePasswordReset(ctx, id)
	if err != nil {
		if err == repository.ErrUserNotFound {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "user", Value: fmt.Sprintf("%d", id)}
		}
		return nil, err
	}
	return resp, nil
}

func (h *AdminHandler) SetPassword(ctx *gofr.Context) (interface{}, error) {
	raw := ctx.PathParam("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"id"}}
	}
	var req dto.AdminSetPasswordRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Password) == "" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"password"}}
	}
	if err := h.svc.AdminSetPassword(ctx, id, req.Password); err != nil {
		if errors.Is(err, service.ErrWeakPassword) {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"password"}}
		}
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "user", Value: fmt.Sprintf("%d", id)}
		}
		return nil, err
	}
	return map[string]string{"message": "password updated"}, nil
}
