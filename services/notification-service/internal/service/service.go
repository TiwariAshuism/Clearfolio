package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/abtest"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/engine"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/provider"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	repo   *repository.Repository
	engine *engine.DecisionEngine
	abtest *abtest.ABTestEngine
	prov   provider.Provider
	pub    events.Publisher
	log    *slog.Logger
}

func NewService(
	repo *repository.Repository,
	engine *engine.DecisionEngine,
	abtest *abtest.ABTestEngine,
	prov provider.Provider,
	pub events.Publisher,
	log *slog.Logger,
) *Service {
	return &Service{
		repo:   repo,
		engine: engine,
		abtest: abtest,
		prov:   prov,
		pub:    pub,
		log:    log,
	}
}

func (s *Service) ProcessInsight(ctx context.Context, tx pgx.Tx, insight *model.Insight) error {
	// 1. Decision Engine Check
	shouldNotify, reason, err := s.engine.ShouldNotify(ctx, tx, insight)
	if err != nil {
		return err
	}
	if !shouldNotify {
		s.log.Info("notification skipped", "user_id", insight.UserID, "reason", reason, "insight_id", insight.ID)
		return nil
	}

	// 2. A/B Testing Assignment (choose active experiment if any).
	experimentID, err := s.repo.SelectActiveExperimentID(ctx, tx, insight.Type)
	if err != nil {
		return err
	}
	var variant string
	if experimentID != "" {
		variant, err = s.abtest.AssignVariant(ctx, tx, insight.UserID, experimentID)
	} else {
		variant = "control"
	}
	if err != nil {
		s.log.Warn("failed to assign variant", "err", err)
		variant = "control"
	}

	// 3. Message Generation
	title, body := s.abtest.GetMessageForVariant(insight, variant)

	// 4. Create Notification
	n := &model.Notification{
		UserID:       insight.UserID,
		Title:        title,
		Body:         body,
		Type:         insight.Type,
		Status:       model.StatusQueued,
		ExperimentID: func() *string { if experimentID == "" { return nil }; return &experimentID }(),
		Variant:      func() *string { if variant == "" { return nil }; return &variant }(),
		DedupKey:     &insight.DedupKey,
	}

	if err := s.repo.InsertNotification(ctx, tx, n); err != nil {
		return err
	}

	s.log.Info("notification queued", "user_id", n.UserID, "id", n.ID)

	// 5. Scheduling decision (immediate vs 7 PM batch/digest).
	sendAt := s.engine.SendAt(insight)
	if sendAt.After(time.Now().UTC()) {
		return s.repo.ScheduleEnqueueOrCoalesce(ctx, tx, n.UserID, n.Type, n.DedupKey, n, sendAt)
	}

	// Immediate: send async, mark status, enqueue event.
	go s.sendNotification(context.Background(), n)

	return nil
}

func (s *Service) sendNotification(ctx context.Context, n *model.Notification) {
	if err := s.prov.Send(ctx, n.UserID, n.Title, n.Body); err != nil {
		s.log.Error("push send failed", "err", err, "id", n.ID)
		_ = s.repo.UpdateNotificationStatus(ctx, n.ID, model.StatusFailed)
		return
	}

	if err := s.repo.UpdateNotificationStatus(ctx, n.ID, model.StatusSent); err != nil {
		s.log.Error("failed to update notification status", "err", err, "id", n.ID)
		return
	}

	// Produce notification.sent via outbox.
	ev := map[string]any{
		"type":            "notification.sent",
		"notification_id": n.ID.String(),
		"user_id":         n.UserID,
		"created_at":      time.Now().UTC().Format(time.RFC3339Nano),
	}
	b, _ := json.Marshal(ev)
	key := n.UserID + ":" + n.ID.String()
	dbtx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return
	}
	defer func() { _ = dbtx.Rollback(ctx) }()
	_ = s.repo.OutboxEnqueue(ctx, dbtx, "notification.sent", &key, b)
	_ = dbtx.Commit(ctx)
}

func (s *Service) ListNotificationsForUser(
	ctx context.Context,
	jwtUserID uint64,
	limit int,
) ([]model.Notification, error) {
	userID := fmt.Sprintf("%d", jwtUserID)
	return s.repo.ListNotificationsForUser(ctx, userID, limit)
}

func (s *Service) TrackOpen(ctx context.Context, jwtUserID uint64, notificationID string) error {
	uid, err := uuid.Parse(notificationID)
	if err != nil {
		return err
	}
	userID := fmt.Sprintf("%d", jwtUserID)
	if err := s.repo.UpdateNotificationStatusForUser(ctx, userID, uid, model.StatusOpened); err != nil {
		return err
	}
	return s.enqueueInteraction(ctx, "notification.opened", uid)
}

func (s *Service) TrackClick(ctx context.Context, jwtUserID uint64, notificationID string) error {
	uid, err := uuid.Parse(notificationID)
	if err != nil {
		return err
	}
	userID := fmt.Sprintf("%d", jwtUserID)
	if err := s.repo.UpdateNotificationStatusForUser(ctx, userID, uid, model.StatusClicked); err != nil {
		return err
	}
	return s.enqueueInteraction(ctx, "notification.clicked", uid)
}

func (s *Service) enqueueInteraction(ctx context.Context, topic string, id uuid.UUID) error {
	ev := map[string]any{
		"type":            topic,
		"notification_id": id.String(),
		"created_at":      time.Now().UTC().Format(time.RFC3339Nano),
	}
	b, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	key := id.String()
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := s.repo.OutboxEnqueue(ctx, tx, topic, &key, b); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
