package events

import (
	"context"
	"encoding/json"
	"errors"
)

const (
	TopicTransactionProcessed = "transaction.processed.v1"
	TopicPipelineFailed       = "pipeline.failed.v1"
)

var ErrPublisherNotConfigured = errors.New("event publisher is not configured")

type MessagePublisher interface {
	Publish(ctx context.Context, topic string, key string, payload []byte) error
}

type JSONEventPublisher struct {
	publisher MessagePublisher
}

func NewJSONEventPublisher(publisher MessagePublisher) *JSONEventPublisher {
	return &JSONEventPublisher{publisher: publisher}
}

func (p *JSONEventPublisher) PublishTransactionProcessed(ctx context.Context, key string, payload any) error {
	if p == nil || p.publisher == nil {
		return ErrPublisherNotConfigured
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return p.publisher.Publish(ctx, TopicTransactionProcessed, key, b)
}

func (p *JSONEventPublisher) PublishPipelineFailed(ctx context.Context, key string, payload any) error {
	if p == nil || p.publisher == nil {
		return ErrPublisherNotConfigured
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return p.publisher.Publish(ctx, TopicPipelineFailed, key, b)
}

