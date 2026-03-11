package main

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/totorialman/go-test-task-2026/gw-exchanger/internal/config"
	grpcHandler "github.com/totorialman/go-test-task-2026/gw-exchanger/internal/grpc"
	"github.com/totorialman/go-test-task-2026/gw-exchanger/internal/storages/postgres"
	pb "github.com/totorialman/go-test-task-2026/proto-exchange/exchange"
	"google.golang.org/grpc"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:     slog.LevelDebug,
			AddSource: true,
		}),
	)

	configPath := flag.String("c", "config.env", "config file")
	flag.Parse()

	if err := godotenv.Load(*configPath); err != nil {
		if os.Getenv("POSTGRES_DSN") == "" {
			log.Fatalf(
				"Config file '%s' not found and POSTGRES_DSN is not set. Please create config file or set env vars.",
				*configPath,
			)
		}
	}

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load DB config:", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dbPool := config.MustInitDB(ctx, logger)
	defer dbPool.Close()

	logger.Info("starting exchanger")

	storage := postgres.NewStorage(dbPool)
	handler := grpcHandler.NewHandler(storage, logger)

	grpcServer := grpc.NewServer()
	pb.RegisterExchangeServiceServer(grpcServer, handler)

	listener, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		logger.Error("failse to listen on port", "port", cfg.GRPCPort)
		os.Exit(1)
	}

	go func() {
		logger.Info("starting gRPC server", "port", cfg.GRPCPort)
		if err := grpcServer.Serve(listener); err != nil {
			logger.Error("gRPC server stopped unexpectedly", "error", err)
		}
	}()

	<-ctx.Done()

	logger.Info("shutdown signal received, stopping gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcServer.GracefulStop()

	select {
	case <-shutdownCtx.Done():
		logger.Warn("graceful shutdown took too long, forcing exit")
	default:
		logger.Info("gRPC server stopped successfully")
	}
}