package handler

import (
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/service"
	"gofr.dev/pkg/gofr"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) TrackOpen(c *gofr.Context) (any, error) {
	id := c.PathParam("id")
	if err := h.svc.TrackOpen(c.Context, id); err != nil {
		return nil, err
	}
	return map[string]string{"status": "ok"}, nil
}

func (h *Handler) TrackClick(c *gofr.Context) (any, error) {
	id := c.PathParam("id")
	if err := h.svc.TrackClick(c.Context, id); err != nil {
		return nil, err
	}
	return map[string]string{"status": "ok"}, nil
}
