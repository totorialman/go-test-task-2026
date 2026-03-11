package grpc

import "context"

type rateStorage interface {
	GetRate(ctx context.Context, from, to string) (float32, error)
	GetAllRates(ctx context.Context) (map[string]float32, error)
}
