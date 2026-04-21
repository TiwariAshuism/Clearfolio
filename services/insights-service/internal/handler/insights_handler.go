package handler

import (
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/engine"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/repository"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type Handler struct {
	repo  *repository.Repository
	cache *cache.InsightsCache
}

func New(repo *repository.Repository, cache *cache.InsightsCache) *Handler {
	return &Handler{repo: repo, cache: cache}
}

func (h *Handler) ListInsights(c *gofr.Context) (any, error) {
	uid, ok := middleware.UserIDFromContext(c.Context)
	if !ok {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	userID := engine.ParseUserID(uid)

	var typ *string
	q := c.Param("type")
	if q != "" {
		typ = &q
	}

	if h.cache != nil {
		if cached, ok := h.cache.Get(c.Context, userID, typ); ok {
			return cached, nil
		}
	}

	items, err := h.repo.ListInsights(c.Context, repository.ListInsightsFilter{
		UserID: userID,
		Type:   typ,
		Limit:  50,
	})
	if err != nil {
		return nil, err
	}

	if h.cache != nil {
		h.cache.Set(c.Context, userID, typ, items)
	}

	return items, nil
}

func (h *Handler) MarkRead(c *gofr.Context) (any, error) {
	uid, ok := middleware.UserIDFromContext(c.Context)
	if !ok {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	userID := engine.ParseUserID(uid)

	rawID := c.PathParam("id")
	id, err := engine.ParseInsightID(rawID)
	if err != nil {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"id"}}
	}

	if err := h.repo.MarkInsightRead(c.Context, userID, id); err != nil {
		if err == repository.ErrNotFound {
			return nil, gofrhttp.ErrorEntityNotFound{Name: "insight", Value: id.String()}
		}
		return nil, err
	}

	if h.cache != nil {
		h.cache.InvalidateUser(c.Context, userID)
	}

	return map[string]any{"id": id.String(), "is_read": true}, nil
}
