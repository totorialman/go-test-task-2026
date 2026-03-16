//go:generate mockgen -source=producer.go -destination=../../pkg/mocks/producer_mock.go -package=mocks
package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/segmentio/kafka-go"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/pkg/models"
)

type Producer interface {
	SendLargeTransfer(ctx context.Context, notif models.LargeTransferNotification) error
	Close() error
}

type producer struct {
	writer *kafka.Writer
	topic  string
	logger *slog.Logger
}

func NewProducer(brokers []string, topic string, logger *slog.Logger) Producer {
	return &producer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireOne,
		},
		topic:  topic,
		logger: logger,
	}
}

func (p *producer) SendLargeTransfer(ctx context.Context, notif models.LargeTransferNotification) error {
	data, err := json.Marshal(notif)
	if err != nil {
		return fmt.Errorf("marshal notification: %w", err)
	}

	msg := kafka.Message{
		Key:   []byte(notif.UserID), 
		Value: data,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("write to kafka: %w", err)
	}

	p.logger.Info("large transfer notification sent to Kafka",
		"topic", p.topic,
		"notification_id", notif.ID,
		"user_id", notif.UserID,
		"amount", notif.Amount,
	)
	return nil
}

func (p *producer) Close() error {
	if p.writer != nil {
		return p.writer.Close()
	}
	return nil
}