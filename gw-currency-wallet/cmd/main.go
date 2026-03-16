package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/cache"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/config"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/grpc_client"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/handler"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/middleware"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/service"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/storage"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/kafka"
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

	grpcCl, err := grpc_client.NewClient(cfg.GRPCPort)
	if err != nil {
		slog.Error("grpc client connection failed", "error", err)
		os.Exit(1)
	}
	defer grpcCl.Close()

	var kafkaProd kafka.Producer
	if cfg.KafkaEnabled {  
		kafkaProd = kafka.NewProducer(
			[]string{cfg.KafkaBrokers},  
			cfg.KafkaTopic,              
			logger,
		)
		defer kafkaProd.Close()
		slog.Info("Kafka producer initialized", "topic", cfg.KafkaTopic)
	}

	ratesCache := cache.NewRatesCache(int(cfg.CacheTTL))

	storage := storage.NewStorage(dbPool)
	service := service.NewService(storage, grpcCl, ratesCache, kafkaProd)
	handler := handler.NewHandler(service)

	router := setupRouter(handler, cfg.JWTSecret)

	if err := runServer(ctx, router, cfg.Port); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func setupRouter(h *handler.Handler, jwtSecret string) *mux.Router {
	router := mux.NewRouter()

	api := router.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/register", h.Register).Methods("POST")
	api.HandleFunc("/login", h.Login).Methods("POST")

	protected := api.NewRoute().Subrouter()
	protected.Use(middleware.AuthMiddleware(jwtSecret))

	protected.HandleFunc("/balance", h.GetBalance).Methods("GET")
	protected.HandleFunc("/wallet/deposit", h.Deposit).Methods("POST")
	protected.HandleFunc("/wallet/withdraw", h.Withdraw).Methods("POST")
	protected.HandleFunc("/exchange/rates", h.GetExchangeRates).Methods("GET")
	protected.HandleFunc("/exchange", h.Exchange).Methods("POST")

	return router
}

func runServer(ctx context.Context, handler http.Handler, port string) error {
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Starting server on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server stopped with error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down service-courier")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	log.Println("Server exited gracefully")
	return nil
}
