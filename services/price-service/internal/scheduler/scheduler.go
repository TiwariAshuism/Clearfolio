package scheduler

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/service"
)

type Scheduler struct {
	svc *service.Service
	log *slog.Logger

	mu        sync.Mutex
	baseCtx   context.Context
	cancelTop context.CancelFunc
	cancelOther context.CancelFunc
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
	s.mu.Lock()
	s.baseCtx = ctx
	s.mu.Unlock()
	s.Update(topAssetsCSV, topEvery, otherAssetsCSV, otherEvery)
}

// Update replaces the currently running scheduler loops (if any) with the new configuration.
// Passing an empty asset set or non-positive interval disables that loop.
func (s *Scheduler) Update(topAssetsCSV string, topEvery time.Duration, otherAssetsCSV string, otherEvery time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cancelTop != nil {
		s.cancelTop()
		s.cancelTop = nil
	}
	if s.cancelOther != nil {
		s.cancelOther()
		s.cancelOther = nil
	}

	if s.baseCtx == nil {
		s.baseCtx = context.Background()
	}

	topAssets := parseCSV(topAssetsCSV)
	otherAssets := parseCSV(otherAssetsCSV)

	if len(topAssets) > 0 && topEvery > 0 {
		topCtx, cancel := context.WithCancel(s.baseCtx)
		s.cancelTop = cancel
		go s.loop(topCtx, "top", topAssets, topEvery)
	}
	if len(otherAssets) > 0 && otherEvery > 0 {
		otherCtx, cancel := context.WithCancel(s.baseCtx)
		s.cancelOther = cancel
		go s.loop(otherCtx, "other", otherAssets, otherEvery)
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
		start := time.Now()
		err := s.svc.FetchAndCache(c, a)
		latency := time.Since(start)
		cancel()
		if err != nil {
			s.log.Debug(
				"scheduled refresh failed",
				"set", name,
				"asset", a,
				"latency_ms", latency.Milliseconds(),
				"err", err,
			)
			continue
		}
		s.log.Debug(
			"scheduled refresh ok",
			"set", name,
			"asset", a,
			"latency_ms", latency.Milliseconds(),
		)
	}
}

