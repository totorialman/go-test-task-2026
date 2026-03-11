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

type Config struct {
	GRPCPort        string
	PostgresDSN     string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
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
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = DefaultGRPCPort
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

	return &Config{
		GRPCPort:        port,
		PostgresDSN:     os.Getenv("POSTGRES_DSN"),
		MaxConns:        int32(MaxConns),
		MinConns:        int32(MinConns),
		MaxConnLifetime: time.Duration(MaxConnLifetime) * time.Hour,
		MaxConnIdleTime: time.Duration(MaxConnIdleTime) * time.Minute,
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
