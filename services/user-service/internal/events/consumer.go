package events

import (
	"context"
	"errors"

	userv1 "github.com/ashutoshkumar/crypto-app/services/user-service/internal/gen/proto/user/v1"
	"google.golang.org/protobuf/proto"
)

var ErrConsumerNotConfigured = errors.New("event consumer is not configured")

type MessageConsumer interface {
	Subscribe(ctx context.Context, topic string, handler func(context.Context, []byte) error) error
}

type UserRegisteredHandler func(context.Context, *userv1.UserRegisteredEvent) error
type UserLoggedInHandler func(context.Context, *userv1.UserLoggedInEvent) error
type UserProfileUpdatedHandler func(context.Context, *userv1.UserProfileUpdatedEvent) error

type ProtoEventConsumer struct {
	consumer MessageConsumer
}

func NewProtoEventConsumer(consumer MessageConsumer) *ProtoEventConsumer {
	return &ProtoEventConsumer{consumer: consumer}
}

func (c *ProtoEventConsumer) SubscribeUserRegistered(ctx context.Context, handler UserRegisteredHandler) error {
	if c == nil || c.consumer == nil {
		return ErrConsumerNotConfigured
	}

	return c.consumer.Subscribe(ctx, TopicUserRegistered, func(ctx context.Context, payload []byte) error {
		event := &userv1.UserRegisteredEvent{}
		if err := proto.Unmarshal(payload, event); err != nil {
			return err
		}

		return handler(ctx, event)
	})
}

func (c *ProtoEventConsumer) SubscribeUserLoggedIn(ctx context.Context, handler UserLoggedInHandler) error {
	if c == nil || c.consumer == nil {
		return ErrConsumerNotConfigured
	}

	return c.consumer.Subscribe(ctx, TopicUserLoggedIn, func(ctx context.Context, payload []byte) error {
		event := &userv1.UserLoggedInEvent{}
		if err := proto.Unmarshal(payload, event); err != nil {
			return err
		}

		return handler(ctx, event)
	})
}

func (c *ProtoEventConsumer) SubscribeUserProfileUpdated(ctx context.Context, handler UserProfileUpdatedHandler) error {
	if c == nil || c.consumer == nil {
		return ErrConsumerNotConfigured
	}

	return c.consumer.Subscribe(ctx, TopicUserProfileUpdated, func(ctx context.Context, payload []byte) error {
		event := &userv1.UserProfileUpdatedEvent{}
		if err := proto.Unmarshal(payload, event); err != nil {
			return err
		}

		return handler(ctx, event)
	})
}
