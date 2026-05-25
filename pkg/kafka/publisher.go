package kafka

import (
	"context"
	"log"
	"strings"

	"github.com/segmentio/kafka-go"
)

type Publisher interface {
	Publish(ctx context.Context, topic string, key string, value []byte) error
	Close() error
}

type WriterPublisher struct {
	writer *kafka.Writer
}

func NewWriterPublisher(brokers string) Publisher {
	addrs := splitBrokers(brokers)
	return &WriterPublisher{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(addrs...),
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (p *WriterPublisher) Publish(ctx context.Context, topic string, key string, value []byte) error {
	return p.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: value,
	})
}

func (p *WriterPublisher) Close() error {
	return p.writer.Close()
}

type NoopPublisher struct{}

func (NoopPublisher) Publish(context.Context, string, string, []byte) error { return nil }
func (NoopPublisher) Close() error                                          { return nil }

func NewPublisherFromEnv(brokers string, enabled bool) Publisher {
	if !enabled || brokers == "" {
		log.Println("kafka publisher disabled")
		return NoopPublisher{}
	}
	log.Printf("kafka publisher enabled, brokers=%s", brokers)
	return NewWriterPublisher(brokers)
}

func splitBrokers(brokers string) []string {
	parts := strings.Split(brokers, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
