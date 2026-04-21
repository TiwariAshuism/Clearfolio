package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/repository/pipelinesql"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
	q    *pipelinesql.Queries
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, q: pipelinesql.New(pool)}
}

func (r *Repository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

func (r *Repository) ProcessedExists(ctx context.Context, tx pgx.Tx, referenceID string) (bool, error) {
	return r.q.WithTx(tx).ProcessedExists(ctx, referenceID)
}

func (r *Repository) GetProcessedPayloadHash(ctx context.Context, tx pgx.Tx, referenceID string) (string, error) {
	return r.q.WithTx(tx).GetProcessedPayloadHash(ctx, referenceID)
}

func (r *Repository) MarkProcessed(ctx context.Context, tx pgx.Tx, referenceID, userID, source, payloadHash string) error {
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	return r.q.WithTx(tx).MarkProcessed(ctx, pipelinesql.MarkProcessedParams{
		ReferenceID: referenceID,
		UserID:      userID,
		Source:      source,
		ProcessedAt: now,
		PayloadHash: payloadHash,
	})
}

func (r *Repository) AddOutbox(ctx context.Context, tx pgx.Tx, topic, key string, payload []byte) (uuid.UUID, error) {
	id := uuid.New()
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}

	if err := r.q.WithTx(tx).AddOutbox(ctx, pipelinesql.AddOutboxParams{
		ID:         uuidToPgUUID(id),
		Topic:      topic,
		MessageKey: key,
		Payload:    payload,
		CreatedAt:  now,
	}); err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}

type PendingOutboxItem struct {
	ID         uuid.UUID
	Topic      string
	MessageKey string
	Payload    []byte
}

func (r *Repository) ListPendingOutbox(ctx context.Context, limit int32) ([]PendingOutboxItem, error) {
	rows, err := r.q.ListPendingOutbox(ctx, limit)
	if err != nil {
		return nil, err
	}

	out := make([]PendingOutboxItem, 0, len(rows))
	for _, row := range rows {
		payload := row.Payload
		out = append(out, PendingOutboxItem{
			ID:         pgUUIDToUUID(row.ID),
			Topic:      row.Topic,
			MessageKey: row.MessageKey,
			Payload:    payload,
		})
	}

	return out, nil
}

func (r *Repository) MarkOutboxPublished(ctx context.Context, id uuid.UUID) error {
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	return r.q.MarkOutboxPublished(ctx, pipelinesql.MarkOutboxPublishedParams{
		PublishedAt: now,
		ID:          uuidToPgUUID(id),
	})
}

func (r *Repository) MarkOutboxFailed(ctx context.Context, id uuid.UUID, msg string) error {
	last := pgtype.Text{String: msg, Valid: true}
	return r.q.MarkOutboxFailed(ctx, pipelinesql.MarkOutboxFailedParams{
		LastError: last,
		ID:        uuidToPgUUID(id),
	})
}

func (r *Repository) AddFailure(ctx context.Context, referenceID *string, userID *string, source, stage string, errMsg string, payload any) error {
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	id := uuid.New()

	ref := pgtype.Text{}
	if referenceID != nil && *referenceID != "" {
		ref = pgtype.Text{String: *referenceID, Valid: true}
	}
	uid := pgtype.Text{}
	if userID != nil && *userID != "" {
		uid = pgtype.Text{String: *userID, Valid: true}
	}

	var b []byte
	if payload != nil {
		b, _ = json.Marshal(payload)
	}

	return r.q.AddFailure(ctx, pipelinesql.AddFailureParams{
		ID:          uuidToPgUUID(id),
		ReferenceID: ref,
		UserID:      uid,
		Source:      source,
		Stage:       stage,
		Error:       errMsg,
		Payload:     b,
		CreatedAt:   now,
	})
}

func (r *Repository) AddRawRecord(ctx context.Context, tx pgx.Tx, referenceID string, userID *string, source string, payload any) error {
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	id := uuid.New()

	uid := pgtype.Text{}
	if userID != nil && *userID != "" {
		uid = pgtype.Text{String: *userID, Valid: true}
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO pipeline_raw_records (
			id, reference_id, user_id, source, payload, received_at
		) VALUES ($1, $2, $3, $4, $5::jsonb, $6)
		ON CONFLICT (reference_id, source) DO NOTHING
	`, uuidToPgUUID(id), referenceID, uid, source, b, now)
	return err
}

func uuidToPgUUID(id uuid.UUID) pgtype.UUID {
	var out pgtype.UUID
	copy(out.Bytes[:], id[:])
	out.Valid = true
	return out
}

func pgUUIDToUUID(id pgtype.UUID) uuid.UUID {
	if !id.Valid {
		return uuid.UUID{}
	}
	return uuid.UUID(id.Bytes)
}

