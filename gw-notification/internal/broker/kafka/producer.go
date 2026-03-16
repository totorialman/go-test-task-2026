package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/segmentio/kafka-go"
	"github.com/totorialman/go-test-task-2026/gw-notification/pkg/models"
)

type Producer struct {
	writer *kafka.Writer
	logger *slog.Logger
	topic  string
}

func NewProducer(brokers, topic string, logger *slog.Logger) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers),
			Topic:        topic,
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireOne,
		},
		logger: logger,
		topic:  topic,
	}
}

func (p *Producer) SendLargeTransfer(ctx context.Context, notification *models.LargeTransferNotification) error {
	data, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("marshal notification: %w", err)
	}

	msg := kafka.Message{
		Key:   []byte(notification.UserID),
		Value: data,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("write message to Kafka: %w", err)
	}

	p.logger.Info("sent large transfer notification",
		"topic", p.topic,
		"event_id", notification.ID,
		"user_id", notification.UserID,
		"amount", notification.Amount,
	)

	return nil
}

func (p *Producer) Close() error {
	if p.writer != nil {
		return p.writer.Close()
	}
	return nil
}