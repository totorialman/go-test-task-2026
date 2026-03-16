//go:generate mockgen -source=client.go -destination=../../pkg/mocks/client_mock.go -package=mocks
package grpc_client

import (
	"context"
	"fmt"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	exchange "github.com/totorialman/go-test-task-2026/proto-exchange/exchange"
)

type Client interface {
	GetRates(ctx context.Context) (map[string]float64, error)
	GetRate(ctx context.Context, from, to string) (float64, error)
	Close() error
}

type client struct {
	conn   *grpc.ClientConn
	client exchange.ExchangeServiceClient
	addr   string
}

func NewClient(addr string) (Client, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create grpc client: %w", err)
	}

	slog.Info("grpc client connected", "addr", addr)

	return &client{
		conn:   conn,
		client: exchange.NewExchangeServiceClient(conn),
		addr:   addr,
	}, nil
}

func (c *client) GetRates(ctx context.Context) (map[string]float64, error) {
	resp, err := c.client.GetExchangeRates(ctx, &exchange.Empty{})
	if err != nil {
		slog.ErrorContext(ctx, "grpc GetExchangeRates failed", "error", err)
		return nil, fmt.Errorf("get rates: %w", err)
	}

	rates := make(map[string]float64, len(resp.Rates))
	for k, v := range resp.Rates {
		rates[k] = float64(v)
	}

	return rates, nil
}

func (c *client) GetRate(ctx context.Context, from, to string) (float64, error) {
	resp, err := c.client.GetExchangeRateForCurrency(ctx, &exchange.CurrencyRequest{
		FromCurrency: from,
		ToCurrency:   to,
	})
	if err != nil {
		slog.ErrorContext(ctx, "grpc GetExchangeRateForCurrency failed", "error", err)
		return 0, fmt.Errorf("get rate: %w", err)
	}
	return float64(resp.Rate), nil
}

func (c *client) Close() error {
	if c.conn != nil {
		slog.Info("closing grpc connection", "addr", c.addr)
		return c.conn.Close()
	}
	return nil
}