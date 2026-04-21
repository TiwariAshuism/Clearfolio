package service

import (
	"context"
	"encoding/json"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/repository"
)

type PipelineFailedEvent struct {
	ReferenceID string `json:"reference_id,omitempty"`
	UserID      string `json:"user_id,omitempty"`
	Source      string `json:"source"`
	Stage       string `json:"stage"`
	Error       string `json:"error"`
	Payload     any    `json:"payload,omitempty"`
}

// EnqueuePipelineFailed emits pipeline.failed.v1 via outbox (durable).
func EnqueuePipelineFailed(ctx context.Context, repo *repository.Repository, key string, event PipelineFailedEvent) error {
	b, err := json.Marshal(event)
	if err != nil {
		return err
	}

	tx, err := repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := repo.AddOutbox(ctx, tx, events.TopicPipelineFailed, key, b); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

