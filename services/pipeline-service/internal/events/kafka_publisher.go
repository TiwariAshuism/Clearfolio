package events

import (
	"context"
	"time"
	"strings"

	"github.com/segmentio/kafka-go"
)

// KafkaWriterPublisher publishes messages using segmentio/kafka-go (Kafka API compatible with Redpanda).
type KafkaWriterPublisher struct {
	w *kafka.Writer
}

// NewKafkaWriterPublisher returns nil when brokers is empty.
func NewKafkaWriterPublisher(brokers []string) *KafkaWriterPublisher {
	if len(brokers) == 0 {
		return nil
	}

	return &KafkaWriterPublisher{
		w: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Balancer:     &kafka.LeastBytes{},
			BatchTimeout: 200 * time.Millisecond,
			BatchSize:    100,
			RequiredAcks: kafka.RequireOne,
			MaxAttempts:  3,
			WriteTimeout: 5 * time.Second,
			ReadTimeout:  5 * time.Second,
		},
	}
}

// ParseBrokers splits a comma-separated broker list from environment variables.
func ParseBrokers(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (k *KafkaWriterPublisher) Close() error {
	if k == nil || k.w == nil {
		return nil
	}
	return k.w.Close()
}

func (k *KafkaWriterPublisher) Publish(ctx context.Context, topic string, key string, payload []byte) error {
	if k == nil || k.w == nil {
		return ErrPublisherNotConfigured
	}

	return k.w.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: payload,
	})
}

