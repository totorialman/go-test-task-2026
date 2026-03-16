package storage

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/satori/uuid"

	walletError "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/errors/wallet"
)

type Storage struct {
	pool *pgxpool.Pool
}

func NewStorage(pool *pgxpool.Pool) *Storage {
	return &Storage{pool: pool}
}

func (s *Storage) CreateUserWithWallet(ctx context.Context, user User, wallet Wallet) error {
	logger := slog.With("func", "CreateUserWithWallet", "login", user.Login)

	insertUser := `INSERT INTO users (id, login, email, password_hash) VALUES ($1, $2, $3, $4)`

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		logger.Error("begin transaction failed", "error", err)
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, insertUser, user.ID, user.Login, user.Email, user.PasswordHash)
	if err != nil {
		logger.Error("insert user failed", "error", err)
		return fmt.Errorf("insert user: %w", err)
	}

	insertWallet := `INSERT INTO wallets (id, user_id) VALUES ($1, $2)`
	_, err = tx.Exec(ctx, insertWallet, wallet.ID, wallet.UserID)
	if err != nil {
		logger.Error("insert wallet failed", "error", err)
		return fmt.Errorf("insert wallet: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		logger.Error("commit transaction failed", "error", err)
		return fmt.Errorf("commit tx: %w", err)
	}

	logger.Info("user and wallet created successfully")
	return nil
}

func (s *Storage) GetUserByLogin(ctx context.Context, login string) (User, error) {
	selectUserLogin := `SELECT id, login, email, password_hash FROM users WHERE login = $1`

	var user User
	err := s.pool.QueryRow(ctx, selectUserLogin, login).Scan(
		&user.ID, &user.Login, &user.Email, &user.PasswordHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, nil
	}
	if err != nil {
		slog.ErrorContext(ctx, "get user by login failed", "error", err, "login", login)
		return User{}, err
	}
	return user, nil
}

func (s *Storage) GetUserByEmail(ctx context.Context, email string) (User, error) {
	selectUserEmail := `SELECT id FROM users WHERE email = $1`

	var id uuid.UUID
	err := s.pool.QueryRow(ctx, selectUserEmail, email).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, nil
	}
	if err != nil {
		slog.ErrorContext(ctx, "get user by email failed", "error", err, "email", email)
		return User{}, err
	}
	return User{ID: id}, nil
}

func (s *Storage) GetWalletByUserID(ctx context.Context, userID uuid.UUID) (Wallet, error) {
	selectWallet := `SELECT id, user_id, usd_balance, rub_balance, eur_balance FROM wallets WHERE user_id = $1`

	var wallet Wallet
	err := s.pool.QueryRow(ctx, selectWallet, userID).Scan(
		&wallet.ID, &wallet.UserID, &wallet.USDBalance, &wallet.RUBBalance, &wallet.EURBalance,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Wallet{}, nil
	}
	if err != nil {
		slog.ErrorContext(ctx, "get wallet failed", "error", err, "user_id", userID)
		return Wallet{}, err
	}
	return wallet, nil
}

func (s *Storage) Deposit(ctx context.Context, userID uuid.UUID, amount float64, currency string) (Wallet, error) {
	depositWallet := `UPDATE wallets SET %s = %s + $1, updated_at = NOW() WHERE user_id = $2 RETURNING usd_balance, rub_balance, eur_balance`

	col := currencyColumn(currency)
	if col == "" {
		return Wallet{}, fmt.Errorf("invalid currency: %s", currency)
	}

	query := fmt.Sprintf(depositWallet, col, col)

	var wallet Wallet
	err := s.pool.QueryRow(ctx, query, amount, userID).Scan(
		&wallet.USDBalance, &wallet.RUBBalance, &wallet.EURBalance,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Wallet{}, fmt.Errorf("wallet not found")
	}
	if err != nil {
		slog.ErrorContext(ctx, "deposit failed", "error", err, "user_id", userID, "amount", amount)
		return Wallet{}, err
	}

	wallet.UserID = userID
	slog.InfoContext(ctx, "deposit successful", "user_id", userID, "amount", amount, "currency", currency)
	return wallet, nil
}

func (s *Storage) Withdraw(ctx context.Context, userID uuid.UUID, amount float64, currency string) (Wallet, error) {
	withdrawWallet := `UPDATE wallets SET %s = %s - $1, updated_at = NOW() WHERE user_id = $2 AND %s >= $1 RETURNING usd_balance, rub_balance, eur_balance`

	col := currencyColumn(currency)
	if col == "" {
		return Wallet{}, fmt.Errorf("invalid currency: %s", currency)
	}

	query := fmt.Sprintf(withdrawWallet, col, col, col)

	var wallet Wallet
	err := s.pool.QueryRow(ctx, query, amount, userID).Scan(
		&wallet.USDBalance, &wallet.RUBBalance, &wallet.EURBalance,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Wallet{}, walletError.ErrInsufficientFunds
	}
	if err != nil {
		slog.ErrorContext(ctx, "withdraw failed", "error", err, "user_id", userID, "amount", amount)
		return Wallet{}, err
	}

	wallet.UserID = userID
	slog.InfoContext(ctx, "withdraw successful", "user_id", userID, "amount", amount, "currency", currency)
	return wallet, nil
}

func (s *Storage) Exchange(ctx context.Context, userID uuid.UUID, from, to string, amount, rate float64) (Wallet, error) {
	selectWalletForUpdate := `SELECT usd_balance, rub_balance, eur_balance FROM wallets WHERE user_id = $1 FOR UPDATE`

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Wallet{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var wallet Wallet
	err = tx.QueryRow(ctx, selectWalletForUpdate, userID).Scan(
		&wallet.USDBalance, &wallet.RUBBalance, &wallet.EURBalance,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Wallet{}, fmt.Errorf("wallet not found")
		}
		return Wallet{}, fmt.Errorf("select wallet: %w", err)
	}

	fromBal, _ := wallet.GetBalance(from)
	if fromBal < amount {
		return Wallet{}, walletError.ErrInsufficientFunds
	}

	wallet.SetBalance(from, fromBal-amount)
	toBal, _ := wallet.GetBalance(to)
	wallet.SetBalance(to, toBal+amount*rate)

	updateWallet := `UPDATE wallets SET usd_balance = $1, rub_balance = $2, eur_balance = $3, updated_at = NOW() WHERE user_id = $4`
	_, err = tx.Exec(ctx, updateWallet,
		wallet.USDBalance, wallet.RUBBalance, wallet.EURBalance, userID,
	)
	if err != nil {
		return Wallet{}, fmt.Errorf("update wallet: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Wallet{}, fmt.Errorf("commit tx: %w", err)
	}

	wallet.UserID = userID
	slog.InfoContext(ctx, "exchange successful", "user_id", userID, "from", from, "to", to, "amount", amount, "rate", rate)
	return wallet, nil
}

func currencyColumn(currency string) string {
	switch currency {
	case "USD":
		return "usd_balance"
	case "RUB":
		return "rub_balance"
	case "EUR":
		return "eur_balance"
	default:
		return ""
	}
}

