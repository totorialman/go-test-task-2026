package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/totorialman/go-test-task-2026/gw-notification/internal/config"
	"github.com/totorialman/go-test-task-2026/gw-notification/internal/storage"
	"github.com/totorialman/go-test-task-2026/gw-notification/pkg/models"
)

type Consumer struct {
	reader  *kafka.Reader
	logger  *slog.Logger
	storage storage.Repository
	topic   string
	groupID string
}

func NewConsumer(cfg *config.Config, logger *slog.Logger, storage storage.Repository) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:  []string{cfg.KafkaBrokers},
			Topic:    cfg.KafkaTopic,
			GroupID:  cfg.KafkaGroupID,
			MinBytes: 10e3, 
			MaxBytes: 10e6, 
			MaxWait:  10 * time.Second,
		}),
		logger:  logger,
		storage: storage,
		topic:   cfg.KafkaTopic,
		groupID: cfg.KafkaGroupID,
	}
}

func (c *Consumer) Start() error {
	c.logger.Info("starting Kafka consumer",
		"topic", c.topic,
		"group_id", c.groupID,
		"brokers", c.reader.Config().Brokers,
	)

	ctx := context.Background()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-signals:
			c.logger.Info("shutdown signal received")
			return c.Close()
		default:
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				c.logger.Error("error reading message from Kafka", "error", err)
				time.Sleep(1 * time.Second)
				continue
			}

			c.processMessage(ctx, msg)
		}
	}
}

func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) {
	logger := c.logger.With(
		slog.String("topic", msg.Topic),
		slog.Int("partition", msg.Partition),
		slog.Int64("offset", msg.Offset),
	)

	var notification models.LargeTransferNotification
	if err := json.Unmarshal(msg.Value, &notification); err != nil {
		logger.Error("error unmarshaling notification", "error", err)
		c.commitMessage(ctx, msg) 
		return
	}

	logger = logger.With(
		slog.String("event_id", notification.ID),
		slog.String("user_id", notification.UserID),
		slog.Float64("amount", notification.Amount),
	)

	if err := c.storage.SaveNotification(ctx, &notification); err != nil {
		logger.Error("error saving notification to MongoDB", "error", err)
		return
	}

	logger.Info("successfully processed notification")

	c.commitMessage(ctx, msg)
}

func (c *Consumer) commitMessage(ctx context.Context, msg kafka.Message) {
	if err := c.reader.CommitMessages(ctx, msg); err != nil {
		c.logger.Error("error committing message", "error", err, "offset", msg.Offset)
	}
}

func (c *Consumer) Close() error {
	c.logger.Info("closing Kafka consumer")
	if c.reader != nil {
		return c.reader.Close()
	}
	return nil
}
