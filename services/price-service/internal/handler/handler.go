package handler

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/config"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/scheduler"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/service"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type Handler struct {
	svc *service.Service
	scheduler *scheduler.Scheduler
}

func New(svc *service.Service, sched *scheduler.Scheduler) *Handler {
	return &Handler{svc: svc, scheduler: sched}
}

func (h *Handler) GetPrice(ctx *gofr.Context) (any, error) {
	asset := ctx.PathParam("asset")
	if asset == "" {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"asset"}}
	}

	q, err := h.svc.GetPrice(ctx.Context, asset)
	if err != nil {
		return nil, gofrhttp.ErrorEntityNotFound{Name: "price", Value: strings.ToUpper(asset)}
	}

	return map[string]any{
		"asset":     q.Asset,
		"price":     q.Price,
		"currency":  q.Currency,
		"timestamp": q.Timestamp.Format(time.RFC3339Nano),
		"source":    q.Source,
	}, nil
}

func parseAssetsCSV(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		v := strings.ToUpper(strings.TrimSpace(p))
		if v == "" {
			continue
		}
		out = append(out, v)
	}
	return out
}

func (h *Handler) GetPrices(ctx *gofr.Context) (any, error) {
	assetsRaw := ctx.Param("assets")
	assets := parseAssetsCSV(assetsRaw)
	if len(assets) == 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"assets"}}
	}

	m, err := h.svc.GetPrices(ctx.Context, assets)
	if err != nil {
		return nil, err
	}

	out := make([]map[string]any, 0, len(m))
	for _, a := range assets {
		q, ok := m[a]
		if !ok {
			continue
		}
		out = append(out, map[string]any{
			"asset":     q.Asset,
			"price":     q.Price,
			"currency":  q.Currency,
			"timestamp": q.Timestamp.Format(time.RFC3339Nano),
			"source":    q.Source,
		})
	}

	return map[string]any{
		"assets": out,
		"count":  len(out),
	}, nil
}

func (h *Handler) Health(ctx *gofr.Context) (any, error) {
	return map[string]string{"status": "ok"}, nil
}

func (h *Handler) ReloadScheduler(ctx *gofr.Context) (any, error) {
	if h.scheduler == nil {
		return nil, gofrhttp.ErrorEntityNotFound{Name: "scheduler", Value: "not configured"}
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	h.scheduler.Update(cfg.TopAssetsCSV, cfg.TopRefreshInterval, cfg.OtherAssetsCSV, cfg.OtherRefreshInterval)

	return map[string]any{
		"status": "ok",
		"top_assets": cfg.TopAssetsCSV,
		"top_refresh_interval": cfg.TopRefreshInterval.String(),
		"other_assets": cfg.OtherAssetsCSV,
		"other_refresh_interval": cfg.OtherRefreshInterval.String(),
	}, nil
}

func (h *Handler) Historical(ctx *gofr.Context) (any, error) {
	asset := ctx.PathParam("asset")
	if strings.TrimSpace(asset) == "" {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"asset"}}
	}

	fromRaw := strings.TrimSpace(ctx.Param("from"))
	toRaw := strings.TrimSpace(ctx.Param("to"))
	interval := strings.TrimSpace(ctx.Param("interval"))
	if interval == "" {
		interval = "daily"
	}

	if fromRaw == "" || toRaw == "" {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"from", "to"}}
	}

	from, err := time.Parse("2006-01-02", fromRaw)
	if err != nil {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"from"}}
	}
	to, err := time.Parse("2006-01-02", toRaw)
	if err != nil {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"to"}}
	}
	if !to.After(from) {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"range"}}
	}

	pts, err := h.svc.GetHistorical(ctx.Context, asset, from, to, interval)
	if err != nil {
		return nil, fmt.Errorf("historical: %w", err)
	}

	return map[string]any{
		"asset":    strings.ToUpper(strings.TrimSpace(asset)),
		"from":     from.UTC().Format("2006-01-02"),
		"to":       to.UTC().Format("2006-01-02"),
		"interval": interval,
		"currency": "INR",
		"count":    len(pts),
		"items":    pts,
	}, nil
}

