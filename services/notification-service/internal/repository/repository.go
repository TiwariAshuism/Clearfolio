package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Repository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

// InboxTryInsert inserts an inbox row; returns false if already exists.
func (r *Repository) InboxTryInsert(
	ctx context.Context,
	tx pgx.Tx,
	topic string,
	partition int,
	offset int64,
	messageKey *string,
	payload []byte,
) (bool, error) {
	now := time.Now().UTC()

	var mk interface{} = nil
	if messageKey != nil && *messageKey != "" {
		mk = *messageKey
	}

	ct, err := tx.Exec(ctx, `
		INSERT INTO notification_inbox (
			topic, partition, message_offset, msg_key, msg_value, created_at
		) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (topic, partition, message_offset) DO NOTHING
	`, topic, partition, offset, mk, payload, now)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() == 1, nil
}

func (r *Repository) InboxMarkProcessed(
	ctx context.Context,
	tx pgx.Tx,
	topic string,
	partition int,
	offset int64,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE notification_inbox
		SET processed = TRUE, processed_at = $4, error_msg = NULL
		WHERE topic = $1 AND partition = $2 AND message_offset = $3
	`, topic, partition, offset, time.Now().UTC())
	return err
}

func (r *Repository) InboxMarkFailed(
	ctx context.Context,
	tx pgx.Tx,
	topic string,
	partition int,
	offset int64,
	errMsg string,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE notification_inbox
		SET processed = TRUE, failed = TRUE, processed_at = $4, error_msg = $5
		WHERE topic = $1 AND partition = $2 AND message_offset = $3
	`, topic, partition, offset, time.Now().UTC(), errMsg)
	return err
}

func (r *Repository) OutboxEnqueue(ctx context.Context, tx pgx.Tx, topic string, messageKey *string, payload []byte) error {
	now := time.Now().UTC()
	var mk interface{} = nil
	if messageKey != nil && *messageKey != "" {
		mk = *messageKey
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO notification_event_outbox (id, topic, message_key, payload, created_at)
		VALUES ($1, $2, $3, $4::jsonb, $5)
	`, uuid.New(), topic, mk, payload, now)
	return err
}

type OutboxRow struct {
	ID         uuid.UUID
	Topic      string
	MessageKey *string
	Payload    []byte
}

func (r *Repository) OutboxFetchUnpublished(ctx context.Context, limit int) ([]OutboxRow, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, topic, message_key, payload::text
		FROM notification_event_outbox
		WHERE published_at IS NULL
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []OutboxRow
	for rows.Next() {
		var row OutboxRow
		var payloadText string
		if err := rows.Scan(&row.ID, &row.Topic, &row.MessageKey, &payloadText); err != nil {
			return nil, err
		}
		row.Payload = []byte(payloadText)
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repository) OutboxMarkPublished(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE notification_event_outbox
		SET published_at = $2, last_error = NULL
		WHERE id = $1
	`, id, time.Now().UTC())
	return err
}

func (r *Repository) OutboxMarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE notification_event_outbox
		SET publish_attempts = publish_attempts + 1,
		    last_error = $2
		WHERE id = $1
	`, id, errMsg)
	return err
}

type ScheduleRow struct {
	ID      uuid.UUID
	UserID  string
	Type    string
	Payload []byte
	SendAt  time.Time
}

func (r *Repository) ScheduleEnqueueOrCoalesce(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	typ string,
	dedupKey *string,
	payload any,
	sendAt time.Time,
) error {
	now := time.Now().UTC()
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	// Coalesce by (user_id, dedup_key, type, send_at date-hour bucket) for MVP.
	// If no dedup key, always insert.
	if dedupKey == nil || *dedupKey == "" {
		_, err := tx.Exec(ctx, `
			INSERT INTO notification_schedule (id, user_id, dedup_key, type, payload, send_at, status, created_at, updated_at)
			VALUES ($1, $2, NULL, $3, $4::jsonb, $5, 'queued', $6, $6)
		`, uuid.New(), userID, typ, b, sendAt.UTC(), now)
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO notification_schedule (id, user_id, dedup_key, type, payload, send_at, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, 'queued', $7, $7)
		ON CONFLICT DO NOTHING
	`, uuid.New(), userID, *dedupKey, typ, b, sendAt.UTC(), now)
	if err == nil {
		return nil
	}
	// If the table doesn't have a suitable unique constraint, we just enqueue.
	_, err2 := tx.Exec(ctx, `
		INSERT INTO notification_schedule (id, user_id, dedup_key, type, payload, send_at, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, 'queued', $7, $7)
	`, uuid.New(), userID, *dedupKey, typ, b, sendAt.UTC(), now)
	return err2
}

func (r *Repository) ScheduleFetchDue(ctx context.Context, limit int) ([]ScheduleRow, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, type, payload::text, send_at
		FROM notification_schedule
		WHERE status = 'queued' AND send_at <= now()
		ORDER BY send_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ScheduleRow
	for rows.Next() {
		var rrow ScheduleRow
		var payloadText string
		if err := rows.Scan(&rrow.ID, &rrow.UserID, &rrow.Type, &payloadText, &rrow.SendAt); err != nil {
			return nil, err
		}
		rrow.Payload = []byte(payloadText)
		out = append(out, rrow)
	}
	return out, rows.Err()
}

func (r *Repository) ScheduleMarkSent(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE notification_schedule
		SET status = 'sent', updated_at = $2
		WHERE id = $1
	`, id, time.Now().UTC())
	return err
}

func (r *Repository) ScheduleMarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE notification_schedule
		SET status = 'failed', updated_at = $2
		WHERE id = $1
	`, id, time.Now().UTC())
	_ = errMsg
	return err
}

func (r *Repository) InsertNotification(ctx context.Context, tx pgx.Tx, n *model.Notification) error {
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now().UTC()
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO notifications (
			id, user_id, title, body, type, status, experiment_id, variant, dedup_key, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, n.ID, n.UserID, n.Title, n.Body, n.Type, n.Status, n.ExperimentID, n.Variant, n.DedupKey, n.Metadata, n.CreatedAt)
	return err
}

func (r *Repository) GetAssignment(ctx context.Context, userID, experimentID string) (*model.Assignment, error) {
	var a model.Assignment
	err := r.pool.QueryRow(ctx, `
		SELECT user_id, experiment_id, variant, assigned_at
		FROM user_experiment_assignments
		WHERE user_id = $1 AND experiment_id = $2
	`, userID, experimentID).Scan(&a.UserID, &a.ExperimentID, &a.Variant, &a.AssignedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *Repository) InsertAssignment(ctx context.Context, tx pgx.Tx, a *model.Assignment) error {
	if a.AssignedAt.IsZero() {
		a.AssignedAt = time.Now().UTC()
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO user_experiment_assignments (user_id, experiment_id, variant, assigned_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, experiment_id) DO NOTHING
	`, a.UserID, a.ExperimentID, a.Variant, a.AssignedAt)
	return err
}

func (r *Repository) GetActiveExperiment(ctx context.Context, experimentID string) (*model.Experiment, error) {
	var e model.Experiment
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, status, variants, start_date, end_date, target_metric, created_at
		FROM experiments
		WHERE id = $1 AND status = 'active' AND start_date <= now() AND (end_date IS NULL OR end_date > now())
	`, experimentID).Scan(&e.ID, &e.Name, &e.Status, &e.Variants, &e.StartDate, &e.EndDate, &e.TargetMetric, &e.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &e, nil
}

// SelectActiveExperimentID picks an active experiment for an insight type.
// MVP: return the first active experiment, otherwise empty.
func (r *Repository) SelectActiveExperimentID(ctx context.Context, tx pgx.Tx, insightType string) (string, error) {
	_ = tx
	_ = insightType
	var id string
	err := r.pool.QueryRow(ctx, `
		SELECT id
		FROM experiments
		WHERE status = 'active'
		  AND start_date <= now()
		  AND (end_date IS NULL OR end_date > now())
		ORDER BY created_at DESC
		LIMIT 1
	`).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return id, nil
}

func (r *Repository) DedupExists(ctx context.Context, tx pgx.Tx, dedupKey string, window time.Duration) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM notifications
			WHERE dedup_key = $1 AND created_at >= (now() - $2::interval)
		)
	`, dedupKey, window.String()).Scan(&exists)
	return exists, err
}

func (r *Repository) CountNotificationsToday(ctx context.Context, tx pgx.Tx, userID string) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM notifications
		WHERE user_id = $1 AND created_at >= date_trunc('day', now())
	`, userID).Scan(&count)
	return count, err
}

func (r *Repository) CountNotificationsWeekly(ctx context.Context, tx pgx.Tx, userID string) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM notifications
		WHERE user_id = $1 AND created_at >= (now() - interval '7 days')
	`, userID).Scan(&count)
	return count, err
}

// ListNotificationsForUser returns recent notifications for inbox UI.
func (r *Repository) ListNotificationsForUser(
	ctx context.Context,
	userID string,
	limit int,
) ([]model.Notification, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, title, body, type, status, experiment_id, variant, dedup_key,
		       metadata, created_at, sent_at, opened_at, clicked_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Notification
	for rows.Next() {
		var n model.Notification
		var experimentID, variant, dedupKey *string
		var metaBytes []byte
		if err := rows.Scan(
			&n.ID,
			&n.UserID,
			&n.Title,
			&n.Body,
			&n.Type,
			&n.Status,
			&experimentID,
			&variant,
			&dedupKey,
			&metaBytes,
			&n.CreatedAt,
			&n.SentAt,
			&n.OpenedAt,
			&n.ClickedAt,
		); err != nil {
			return nil, err
		}
		n.ExperimentID = experimentID
		n.Variant = variant
		n.DedupKey = dedupKey
		if len(metaBytes) > 0 {
			_ = json.Unmarshal(metaBytes, &n.Metadata)
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *Repository) UpdateNotificationStatus(ctx context.Context, id uuid.UUID, status model.NotificationStatus) error {
	now := time.Now().UTC()
	var query string
	switch status {
	case model.StatusSent:
		query = `UPDATE notifications SET status = $1, sent_at = $2 WHERE id = $3`
	case model.StatusOpened:
		query = `UPDATE notifications SET status = $1, opened_at = $2 WHERE id = $3`
	case model.StatusClicked:
		query = `UPDATE notifications SET status = $1, clicked_at = $2 WHERE id = $3`
	default:
		query = `UPDATE notifications SET status = $1 WHERE id = $2`
		_, err := r.pool.Exec(ctx, query, status, id)
		return err
	}
	_, err := r.pool.Exec(ctx, query, status, now, id)
	return err
}

// UpdateNotificationStatusForUser sets status only if the row belongs to userID.
func (r *Repository) UpdateNotificationStatusForUser(
	ctx context.Context,
	userID string,
	id uuid.UUID,
	status model.NotificationStatus,
) error {
	now := time.Now().UTC()
	var ct pgconn.CommandTag
	var err error
	switch status {
	case model.StatusOpened:
		ct, err = r.pool.Exec(ctx, `
			UPDATE notifications SET status = $1, opened_at = $2
			WHERE id = $3 AND user_id = $4
		`, status, now, id, userID)
	case model.StatusClicked:
		ct, err = r.pool.Exec(ctx, `
			UPDATE notifications SET status = $1, clicked_at = $2
			WHERE id = $3 AND user_id = $4
		`, status, now, id, userID)
	default:
		ct, err = r.pool.Exec(ctx, `
			UPDATE notifications SET status = $1 WHERE id = $2 AND user_id = $3
		`, status, id, userID)
	}
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
