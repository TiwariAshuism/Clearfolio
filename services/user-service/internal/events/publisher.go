package events

import (
	"context"
	"errors"
	"fmt"

	userv1 "github.com/ashutoshkumar/crypto-app/services/user-service/internal/gen/proto/user/v1"
	"google.golang.org/protobuf/proto"
)

const (
	TopicUserRegistered     = "user.registered.v1"
	TopicUserLoggedIn       = "user.logged_in.v1"
	TopicUserProfileUpdated = "user.profile_updated.v1"
)

var ErrPublisherNotConfigured = errors.New("event publisher is not configured")

type MessagePublisher interface {
	Publish(ctx context.Context, topic string, key string, payload []byte) error
}

type ProtoEventPublisher struct {
	publisher MessagePublisher
}

func NewProtoEventPublisher(publisher MessagePublisher) *ProtoEventPublisher {
	return &ProtoEventPublisher{publisher: publisher}
}

func (p *ProtoEventPublisher) PublishUserRegistered(ctx context.Context, event *userv1.UserRegisteredEvent) error {
	return p.publish(ctx, TopicUserRegistered, fmt.Sprintf("%d", event.GetUserId()), event)
}

func (p *ProtoEventPublisher) PublishUserLoggedIn(ctx context.Context, event *userv1.UserLoggedInEvent) error {
	return p.publish(ctx, TopicUserLoggedIn, fmt.Sprintf("%d", event.GetUserId()), event)
}

func (p *ProtoEventPublisher) PublishUserProfileUpdated(ctx context.Context, event *userv1.UserProfileUpdatedEvent) error {
	return p.publish(ctx, TopicUserProfileUpdated, fmt.Sprintf("%d", event.GetUserId()), event)
}

func (p *ProtoEventPublisher) publish(ctx context.Context, topic, key string, msg proto.Message) error {
	if p == nil || p.publisher == nil {
		return ErrPublisherNotConfigured
	}

	payload, err := proto.Marshal(msg)
	if err != nil {
		return err
	}

	return p.publisher.Publish(ctx, topic, key, payload)
}
