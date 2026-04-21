package consumer

import (
	"context"
	"errors"

	"github.com/segmentio/kafka-go"
)

type Publisher interface {
	Publish(ctx context.Context, topic string, key string, payload []byte) error
	Close() error
}

type KafkaPublisher struct {
	w *kafka.Writer
}

func NewKafkaPublisher(brokers []string) *KafkaPublisher {
	if len(brokers) == 0 {
		return nil
	}
	return &KafkaPublisher{
		w: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (k *KafkaPublisher) Close() error {
	if k == nil || k.w == nil {
		return nil
	}
	return k.w.Close()
}

func (k *KafkaPublisher) Publish(ctx context.Context, topic string, key string, payload []byte) error {
	if k == nil || k.w == nil {
		return ErrPublisherNotConfigured
	}
	return k.w.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: payload,
	})
}

var ErrPublisherNotConfigured = errors.New("publisher not configured")

