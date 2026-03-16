package config

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const DefaultGRPCPort = "50051"
const DefaultPort = ":8080"

type Config struct {
	GRPCPort        string
	PostgresDSN     string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	JWTSecret       string
	Port            string
	CacheTTL        int32
	KafkaEnabled    bool
	KafkaBrokers    string
	KafkaTopic      string
}

func GetEnvAsInt(name string, defaultValue int) (int, error) {
	valStr := os.Getenv(name)
	if valStr == "" {
		return defaultValue, nil
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return 0, fmt.Errorf("variable %s must be an integer, got '%s': %w", name, valStr, err)
	}

	return val, nil
}

func Load() (*Config, error) {
	portGRPC := os.Getenv("GRPC_PORT")
	if portGRPC == "" {
		portGRPC = DefaultGRPCPort
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = DefaultPort
	}

	KafkaBrokers := os.Getenv("KAFKA_BROKERS")
	if KafkaBrokers == "" {
		KafkaBrokers = "localhost:9092"
	}

	KafkaTopic := os.Getenv("KAFKA_TOPIC")
	if KafkaTopic == "" {
		KafkaTopic = "large-transfers"
	}

	MaxConns, err := GetEnvAsInt("MAX_CONNS", 100)
	if err != nil {
		return nil, err
	}

	MinConns, err := GetEnvAsInt("MIN_CONNS", 2)
	if err != nil {
		return nil, err
	}

	MaxConnLifetime, err := GetEnvAsInt("MAX_CONN_LIFETIME", 1)
	if err != nil {
		return nil, err
	}

	MaxConnIdleTime, err := GetEnvAsInt("MAX_CONN_IDLE_TIME", 30)
	if err != nil {
		return nil, err
	}

	CacheTTL, err := GetEnvAsInt("CACHE_TTL_SECONDS", 300)
	if err != nil {
		return nil, err
	}
	return &Config{
		GRPCPort:        portGRPC,
		PostgresDSN:     os.Getenv("POSTGRES_DSN"),
		MaxConns:        int32(MaxConns),
		MinConns:        int32(MinConns),
		MaxConnLifetime: time.Duration(MaxConnLifetime) * time.Hour,
		MaxConnIdleTime: time.Duration(MaxConnIdleTime) * time.Minute,
		JWTSecret:       os.Getenv("JWT_SECRET"),
		Port:            port,
		CacheTTL:        int32(CacheTTL),
		KafkaEnabled:    getBoolEnv("KAFKA_ENABLED", false),
		KafkaBrokers:    KafkaBrokers,
		KafkaTopic:      KafkaTopic,
	}, nil
}

func MustInitDB(ctx context.Context, logger *slog.Logger) *pgxpool.Pool {
	config, err := Load()
	if err != nil {
		logger.Error("failed to load DB config:", "error", err)
		os.Exit(1)
	}

	logger.Info("Using Postgres DSN", "dsn", config.PostgresDSN)
	cfg, err := pgxpool.ParseConfig(config.PostgresDSN)
	if err != nil {
		logger.Error("failed to parse DB config:", "error", err)
		os.Exit(1)
	}

	cfg.MaxConns = config.MaxConns
	cfg.MinConns = config.MinConns
	cfg.MaxConnLifetime = config.MaxConnLifetime
	cfg.MaxConnIdleTime = config.MaxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		logger.Error("failed to create DB pool:", "error", err)
		os.Exit(1)
	}

	for i := range 50 {
		select {
		case <-ctx.Done():
			logger.Error("DB init cancelled:", "error", ctx.Err())
			os.Exit(1)
		default:
		}

		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := pool.Ping(pingCtx)
		cancel()

		if err == nil {
			logger.Info("DB connection established", "error", err)
			return pool
		}

		logger.Warn("DB not ready, retrying", "attempt", i+1, "error", err)
		time.Sleep(2 * time.Second)
	}

	logger.Error("DB connection failed after retries")
	os.Exit(1)

	return nil
}

func getBoolEnv(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		return v == "true" || v == "1" || v == "yes"
	}
	return fallback
}
