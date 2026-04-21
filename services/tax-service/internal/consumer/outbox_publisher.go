package consumer

import (
	"context"
	"log/slog"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
)

// RunOutboxPublisher continuously publishes unpublished outbox messages.
func RunOutboxPublisher(
	ctx context.Context,
	repo *repository.TaxRepository,
	pub Publisher,
	log *slog.Logger,
) {
	if log == nil {
		log = slog.Default()
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rows, err := repo.OutboxFetchUnpublished(ctx, 100)
			if err != nil {
				log.Warn("outbox fetch failed", "err", err)
				continue
			}

			for _, r := range rows {
				key := ""
				if r.MessageKey != nil {
					key = *r.MessageKey
				}
				if err := pub.Publish(ctx, r.Topic, key, r.Payload); err != nil {
					_ = repo.OutboxMarkFailed(ctx, r.ID, err.Error())
					continue
				}
				_ = repo.OutboxMarkPublished(ctx, r.ID)
			}
		}
	}
}

