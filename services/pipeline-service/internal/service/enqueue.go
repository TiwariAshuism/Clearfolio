package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/repository"
	"github.com/jackc/pgx/v5"
)

func EnqueueTransaction(ctx context.Context, repo *repository.Repository, eventPub *events.JSONEventPublisher, tx model.NormalizedTransaction) (string, error) {
	payload, err := json.Marshal(tx)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(payload)
	hash := hex.EncodeToString(sum[:])

	dbtx, err := repo.BeginTx(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = dbtx.Rollback(ctx) }()

	exists, err := repo.ProcessedExists(ctx, dbtx, tx.ID)
	if err != nil {
		return "", err
	}
	if exists {
		prev, err := repo.GetProcessedPayloadHash(ctx, dbtx, tx.ID)
		if err != nil {
			_ = repo.AddFailure(ctx, &tx.ID, &tx.UserID, tx.Source, "dedup", err.Error(), tx)
			return "", err
		}
		if prev != hash {
			_ = repo.AddFailure(ctx, &tx.ID, &tx.UserID, tx.Source, "dedup", "reference id conflict", tx)
			_ = addFailureEventToOutbox(ctx, repo, dbtx, tx.ID, tx.UserID, tx.Source, "dedup", "reference id conflict", tx)
			return "conflict", nil
		}
		return "duplicate", nil
	}

	if err := repo.MarkProcessed(ctx, dbtx, tx.ID, tx.UserID, tx.Source, hash); err != nil {
		_ = repo.AddFailure(ctx, &tx.ID, &tx.UserID, tx.Source, "dedup", err.Error(), tx)
		_ = addFailureEventToOutbox(ctx, repo, dbtx, tx.ID, tx.UserID, tx.Source, "dedup", err.Error(), tx)
		return "", err
	}

	if _, err := repo.AddOutbox(ctx, dbtx, events.TopicTransactionProcessed, tx.ID, payload); err != nil {
		_ = repo.AddFailure(ctx, &tx.ID, &tx.UserID, tx.Source, "outbox", err.Error(), tx)
		_ = addFailureEventToOutbox(ctx, repo, dbtx, tx.ID, tx.UserID, tx.Source, "outbox", err.Error(), tx)
		return "", err
	}

	if err := dbtx.Commit(ctx); err != nil {
		return "", err
	}

	// Best-effort immediate publish too (outbox worker will retry anyway).
	if eventPub != nil {
		_ = eventPub.PublishTransactionProcessed(ctx, tx.ID, tx)
	}

	return "queued", nil
}

type pipelineFailedPayload struct {
	ReferenceID string `json:"reference_id"`
	UserID      string `json:"user_id"`
	Source      string `json:"source"`
	Stage       string `json:"stage"`
	Error       string `json:"error"`
	Payload     any    `json:"payload"`
}

func addFailureEventToOutbox(ctx context.Context, repo *repository.Repository, tx pgx.Tx, referenceID, userID, source, stage, errMsg string, payload any) error {
	b, err := json.Marshal(pipelineFailedPayload{
		ReferenceID: referenceID,
		UserID:      userID,
		Source:      source,
		Stage:       stage,
		Error:       errMsg,
		Payload:     payload,
	})
	if err != nil {
		return err
	}
	_, _ = repo.AddOutbox(ctx, tx, events.TopicPipelineFailed, referenceID, b)
	return nil
}

