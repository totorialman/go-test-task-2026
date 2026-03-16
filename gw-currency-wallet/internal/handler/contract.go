//go:generate mockgen -source=contract.go -destination=../../pkg/mocks/service_mock.go -package=mocks
package handler

import (
	"context"

	services "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/service"
)

type service interface {
	Register(ctx context.Context, login, email, password string) (services.User, error)
	Login(ctx context.Context, login, password string) (string, error)
	GetBalance(ctx context.Context, userID string) (services.Wallet, error)
	Deposit(ctx context.Context, userID string, amount float64, currency string) (services.Wallet, error)
	Withdraw(ctx context.Context, userID string, amount float64, currency string) (services.Wallet, error)
	GetExchangeRates(ctx context.Context) (map[string]float64, error)
	Exchange(ctx context.Context, userID string, from, to string, amount float64) (services.ExchangeResult, error)
}
