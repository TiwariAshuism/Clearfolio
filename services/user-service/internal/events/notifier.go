package events

import (
	"context"
	"errors"
	"log/slog"

	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/model"
)

// UserEventNotifier publishes domain lifecycle events. Use NoopUserEvents in tests or when Kafka is disabled.
type UserEventNotifier interface {
	PublishUserRegistered(ctx context.Context, u *model.User)
	PublishUserLoggedIn(ctx context.Context, userID uint64, atUnix int64)
	PublishProfileUpdated(ctx context.Context, u *model.User)
}

// NoopUserEvents discards all notifications.
type NoopUserEvents struct{}

func (NoopUserEvents) PublishUserRegistered(context.Context, *model.User) {}

func (NoopUserEvents) PublishUserLoggedIn(context.Context, uint64, int64) {}

func (NoopUserEvents) PublishProfileUpdated(context.Context, *model.User) {}

// ProtoNotifier wraps ProtoEventPublisher with best-effort delivery and structured logging.
type ProtoNotifier struct {
	pub *ProtoEventPublisher
	log *slog.Logger
}

func NewProtoNotifier(pub *ProtoEventPublisher, log *slog.Logger) UserEventNotifier {
	if log == nil {
		log = slog.Default()
	}
	return &ProtoNotifier{pub: pub, log: log}
}

func (n *ProtoNotifier) PublishUserRegistered(ctx context.Context, u *model.User) {
	if n.pub == nil {
		return
	}
	publishBestEffort(n.log, "user_registered", func() error {
		return n.pub.PublishUserRegistered(ctx, ProtoUserRegistered(u))
	})
}

func (n *ProtoNotifier) PublishUserLoggedIn(ctx context.Context, userID uint64, atUnix int64) {
	if n.pub == nil {
		return
	}
	publishBestEffort(n.log, "user_logged_in", func() error {
		return n.pub.PublishUserLoggedIn(ctx, ProtoUserLoggedIn(userID, atUnix))
	})
}

func (n *ProtoNotifier) PublishProfileUpdated(ctx context.Context, u *model.User) {
	if n.pub == nil {
		return
	}
	publishBestEffort(n.log, "profile_updated", func() error {
		return n.pub.PublishUserProfileUpdated(ctx, ProtoUserProfileUpdated(u))
	})
}

func publishBestEffort(log *slog.Logger, event string, fn func() error) {
	if err := fn(); err != nil && !errors.Is(err, ErrPublisherNotConfigured) {
		log.Warn("event publish failed", "event", event, "err", err)
	}
}
