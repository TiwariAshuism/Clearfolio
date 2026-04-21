package handler

import (
	"fmt"
	"strings"

	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/service"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type Handler struct {
	repo *repository.Repository
	svc  *service.Service
}

func New(repo *repository.Repository, svc *service.Service) *Handler {
	return &Handler{repo: repo, svc: svc}
}

func (h *Handler) requireUserID(ctx *gofr.Context) (string, error) {
	uid, ok := middleware.UserIDFromContext(ctx.Context)
	if !ok {
		return "", gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	return fmt.Sprintf("%d", uid), nil
}

func (h *Handler) GetPortfolio(ctx *gofr.Context) (any, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	return h.svc.GetPortfolio(ctx, userID)
}

func (h *Handler) GetAsset(ctx *gofr.Context) (any, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	asset := strings.TrimSpace(ctx.PathParam("asset"))
	if asset == "" {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"asset"}}
	}

	sum, err := h.svc.GetPortfolio(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, a := range sum.Assets {
		if strings.EqualFold(a.Asset, asset) {
			return a, nil
		}
	}
	return nil, gofrhttp.ErrorEntityNotFound{Name: "asset", Value: asset}
}

func (h *Handler) GetHistory(ctx *gofr.Context) (any, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := h.repo.ListHistory(ctx, userID, 200)
	if err != nil {
		return nil, err
	}
	out := make([]model.HistoryPoint, 0, len(rows))
	for _, r := range rows {
		out = append(out, model.HistoryPoint{
			Timestamp:        r.CreatedAt,
			TotalValueINR:    float64(r.TotalValuePaise) / 100.0,
			TotalInvestedINR: float64(r.TotalInvestedPaise) / 100.0,
			TotalPNLINR:      float64(r.TotalPNLPaise) / 100.0,
		})
	}
	return out, nil
}
