package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/totorialman/go-test-task-2026/gw-notification/internal/broker/kafka"
	"github.com/totorialman/go-test-task-2026/gw-notification/internal/config"
	"github.com/totorialman/go-test-task-2026/gw-notification/internal/logger"
	"github.com/totorialman/go-test-task-2026/gw-notification/internal/storage/mongo"
)

func main() {
	appLogger, err := logger.InitLogger("gw-notification")
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}

	cfg, err := config.NewConfig()
	if err != nil {
		appLogger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	appLogger.Info("configuration loaded successfully",
		"app_name", cfg.AppName,
		"log_level", cfg.LogLevel,
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	storage, err := mongo.NewMongoRepository(cfg)
	if err != nil {
		appLogger.Error("failed to connect to MongoDB", "error", err)
		os.Exit(1)
	}
	defer storage.Close()

	appLogger.Info("successfully connected to MongoDB",
		"database", cfg.MongoDB,
		"collection", cfg.MongoCollection,
	)

	consumer := kafka.NewConsumer(cfg, appLogger, storage)

	appLogger.Info("starting service",
		"kafka_topic", cfg.KafkaTopic,
		"kafka_brokers", cfg.KafkaBrokers,
	)

	if err := consumer.Start(); err != nil {
		appLogger.Error("consumer error", "error", err)
		os.Exit(1)
	}

	<-ctx.Done()
	appLogger.Info("shutting down service...")

	if err := consumer.Close(); err != nil {
		appLogger.Error("error closing consumer", "error", err)
	}

	appLogger.Info("service stopped gracefully")
}