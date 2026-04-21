package scheduler

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/service"
)

type Scheduler struct {
	svc *service.Service
	log *slog.Logger
}

func New(svc *service.Service, log *slog.Logger) *Scheduler {
	return &Scheduler{svc: svc, log: log}
}

func parseCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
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

func (s *Scheduler) Run(ctx context.Context, topAssetsCSV string, topEvery time.Duration, otherAssetsCSV string, otherEvery time.Duration) {
	topAssets := parseCSV(topAssetsCSV)
	otherAssets := parseCSV(otherAssetsCSV)

	if len(topAssets) > 0 && topEvery > 0 {
		go s.loop(ctx, "top", topAssets, topEvery)
	}
	if len(otherAssets) > 0 && otherEvery > 0 {
		go s.loop(ctx, "other", otherAssets, otherEvery)
	}
}

func (s *Scheduler) loop(ctx context.Context, name string, assets []string, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()

	s.refreshOnce(ctx, name, assets)

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.refreshOnce(ctx, name, assets)
		}
	}
}

func (s *Scheduler) refreshOnce(ctx context.Context, name string, assets []string) {
	for _, a := range assets {
		c, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := s.svc.FetchAndCache(c, a)
		cancel()
		if err != nil {
			s.log.Debug("scheduled refresh failed", "set", name, "asset", a, "err", err)
		}
	}
}

