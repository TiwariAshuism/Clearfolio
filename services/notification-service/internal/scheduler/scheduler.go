package scheduler

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/provider"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/repository"
)

type Scheduler struct {
	repo *repository.Repository
	prov provider.Provider
	log  *slog.Logger
}

func New(repo *repository.Repository, prov provider.Provider, log *slog.Logger) *Scheduler {
	if log == nil {
		log = slog.Default()
	}
	return &Scheduler{repo: repo, prov: prov, log: log}
}

// Run polls due scheduled notifications and sends them.
func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rows, err := s.repo.ScheduleFetchDue(ctx, 100)
			if err != nil {
				s.log.Warn("schedule fetch failed", "err", err)
				continue
			}
			for _, r := range rows {
				var n model.Notification
				if err := json.Unmarshal(r.Payload, &n); err != nil {
					_ = s.repo.ScheduleMarkFailed(ctx, r.ID, "invalid_payload")
					continue
				}
				if err := s.prov.Send(ctx, n.UserID, n.Title, n.Body); err != nil {
					_ = s.repo.ScheduleMarkFailed(ctx, r.ID, err.Error())
					continue
				}
				_ = s.repo.ScheduleMarkSent(ctx, r.ID)
			}
		}
	}
}

