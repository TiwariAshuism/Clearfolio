package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/metrics"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/repository"
)

type OutboxPublisher struct {
	repo      *repository.Repository
	publisher *events.KafkaWriterPublisher
	log       *slog.Logger
	interval  time.Duration
	batchSize int32
	metrics   *metrics.OutboxMetrics
}

func NewOutboxPublisher(repo *repository.Repository, publisher *events.KafkaWriterPublisher, interval time.Duration, batchSize int, m *metrics.OutboxMetrics) *OutboxPublisher {
	if batchSize <= 0 {
		batchSize = 50
	}
	if interval <= 0 {
		interval = 2 * time.Second
	}
	return &OutboxPublisher{
		repo:      repo,
		publisher: publisher,
		log:       slog.Default(),
		interval:  interval,
		batchSize: int32(batchSize),
		metrics:   m,
	}
}

func (o *OutboxPublisher) Run(ctx context.Context) {
	t := time.NewTicker(o.interval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			o.drainOnce(ctx)
		}
	}
}

func (o *OutboxPublisher) drainOnce(ctx context.Context) {
	items, err := o.repo.ListPendingOutbox(ctx, o.batchSize)
	if err != nil {
		o.log.Warn("outbox list failed", "err", err)
		return
	}
	if o.metrics != nil {
		o.metrics.Pending.Set(float64(len(items)))
	}

	for _, it := range items {
		err := o.publisher.Publish(ctx, it.Topic, it.MessageKey, it.Payload)
		if err != nil {
			if errors.Is(err, events.ErrPublisherNotConfigured) {
				o.repo.MarkOutboxFailed(ctx, it.ID, err.Error())
				return
			}
			_ = o.repo.MarkOutboxFailed(ctx, it.ID, err.Error())
			if o.metrics != nil {
				o.metrics.Failed.WithLabelValues(it.Topic).Inc()
			}
			continue
		}
		_ = o.repo.MarkOutboxPublished(ctx, it.ID)
		if o.metrics != nil {
			o.metrics.Published.WithLabelValues(it.Topic).Inc()
		}
	}
}

