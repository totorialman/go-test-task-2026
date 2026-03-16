//go:generate mockgen -source=contract.go -destination=../../pkg/mocks/storage_mock.go -package=mocks
package service

import (
	"context"

	"github.com/satori/uuid"

	modelDB "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/storage"
)

type storage interface {
	CreateUserWithWallet(ctx context.Context, user modelDB.User, wallet modelDB.Wallet) error
	GetUserByLogin(ctx context.Context, login string) (modelDB.User, error)
	GetUserByEmail(ctx context.Context, email string) (modelDB.User, error)
	GetWalletByUserID(ctx context.Context, userID uuid.UUID) (modelDB.Wallet, error)
	Deposit(ctx context.Context, userID uuid.UUID, amount float64, currency string) (modelDB.Wallet, error)
	Withdraw(ctx context.Context, userID uuid.UUID, amount float64, currency string) (modelDB.Wallet, error)
	Exchange(ctx context.Context, userID uuid.UUID, from, to string, amount, rate float64) (modelDB.Wallet, error)
}