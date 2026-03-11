package grpc

import (
	"context"
	"log/slog"

	pb "github.com/totorialman/go-test-task-2026/proto-exchange/exchange"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	pb.UnimplementedExchangeServiceServer

	storage rateStorage
	logger  *slog.Logger
}

func NewHandler(storage rateStorage, logger *slog.Logger) *Handler {
	return &Handler{
		storage: storage,
		logger:  logger,
	}
}

func (h *Handler) GetExchangeRateForCurrency(ctx context.Context, req *pb.CurrencyRequest) (*pb.ExchangeRateResponse, error) {
	h.logger.Debug("handler GetExchangeRateForCurrency request",
		"from", req.FromCurrency, "to", req.ToCurrency)

	if req.FromCurrency == "" || req.ToCurrency == "" {
		h.logger.Error("currency codes cannot be empty")
		return nil, status.Error(codes.InvalidArgument, "currency codes cannot be empty")
	}

	rate, err := h.storage.GetRate(ctx, req.FromCurrency, req.ToCurrency)
	if err != nil {
		h.logger.Error("failed to get rate", "from", req.FromCurrency, "to", req.ToCurrency, "err", err)
		return nil, status.Error(codes.NotFound, "exchange rate not found")
	}

	return &pb.ExchangeRateResponse{
		FromCurrency: req.FromCurrency,
		ToCurrency:   req.ToCurrency,
		Rate:         float32(rate),
	}, nil
}

func (h *Handler) GetExchangeRates(ctx context.Context, req *pb.Empty) (*pb.ExchangeRatesResponse, error) {
	h.logger.Debug("handler GetExchangeRates request")

	rates, err := h.storage.GetAllRates(ctx)
	if err != nil {
		h.logger.Error("failed to get all rates", "err", err)
		return nil, status.Error(codes.Internal, "failed to get all rates")
	}

	return &pb.ExchangeRatesResponse{
		Rates: rates,
	}, nil
}
