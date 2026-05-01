package handler

import (
	"errors"
	"strconv"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/service"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListNotifications(c *gofr.Context) (any, error) {
	uid, ok := middleware.UserIDFromContext(c.Context)
	if !ok {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	limit := 50
	if raw := c.Param("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	items, err := h.svc.ListNotificationsForUser(c.Context, uid, limit)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": items}, nil
}

func (h *Handler) TrackOpen(c *gofr.Context) (any, error) {
	uid, ok := middleware.UserIDFromContext(c.Context)
	if !ok {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	id := c.PathParam("id")
	if err := h.svc.TrackOpen(c.Context, uid, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "notification", Value: id}
		}
		return nil, err
	}
	return map[string]string{"status": "ok"}, nil
}

func (h *Handler) TrackClick(c *gofr.Context) (any, error) {
	uid, ok := middleware.UserIDFromContext(c.Context)
	if !ok {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	id := c.PathParam("id")
	if err := h.svc.TrackClick(c.Context, uid, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "notification", Value: id}
		}
		return nil, err
	}
	return map[string]string{"status": "ok"}, nil
}
