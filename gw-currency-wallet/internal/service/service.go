package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt"
	"github.com/satori/uuid"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/cache"
	walletError "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/errors/wallet"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/grpc_client"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/kafka"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/pkg/models"
	"golang.org/x/crypto/argon2"
)

const (
	supportedCurrencies = "USD,RUB,EUR"
	minLoginLength      = 3
	maxLoginLength      = 20
	minPassLength       = 8
	maxPassLength       = 100
	allowedLoginChars   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"
)

type Service struct {
	storage storage
	grpcCl  grpc_client.Client
	cache   *cache.RatesCache
	kafkaProducer kafka.Producer
}

func NewService(storage storage, grpcCl grpc_client.Client, cache *cache.RatesCache, kafkaProducer kafka.Producer) *Service {
	return &Service{
		storage: storage,
		grpcCl:  grpcCl,
		cache:   cache,
		kafkaProducer: kafkaProducer,
	}
}

func (s *Service) Register(ctx context.Context, login, email, password string) (User, error) {
	logger := slog.With("func", "Register", "login", login)

	if !validLogin(login) || !validPassword(password) || !validEmail(email) {
		logger.Warn("invalid input")
		return User{}, walletError.ErrInvalidInput
	}

	if exists, _ := s.storage.GetUserByLogin(ctx, login); exists.Login != "" {
		return User{}, walletError.ErrUserExists
	}
	if exists, _ := s.storage.GetUserByEmail(ctx, email); exists.Login != "" {
		return User{}, walletError.ErrUserExists
	}

	salt := make([]byte, 8)
	if _, err := rand.Read(salt); err != nil {
		logger.Error("failed to generate salt", "error", err)
		return User{}, fmt.Errorf("generate salt: %w", err)
	}

	domainUser := newUserWithPassword(login, email, password, salt)
	storageUser := domainUser.toStorage()
	storageWallet := Wallet{ID: uuid.NewV4(), UserID: domainUser.ID}.toStorage()

	if err := s.storage.CreateUserWithWallet(ctx, storageUser, storageWallet); err != nil {
		logger.Error("create failed", "error", err)
		return User{}, err
	}

	logger.Info("user registered successfully")
	return domainUser, nil
}

func (s *Service) Login(ctx context.Context, login, password string) (string, error) {
	logger := slog.With("func", "Login", "login", login)

	storageUser, err := s.storage.GetUserByLogin(ctx, login)
	if err != nil || storageUser.Login == "" {
		logger.Warn("invalid credentials")
		return "", walletError.ErrInvalidCredentials
	}

	if !checkPassword(storageUser.PasswordHash, password) {
		logger.Warn("invalid credentials")
		return "", walletError.ErrInvalidCredentials
	}

	token, err := generateToken(storageUser.Login, storageUser.ID, os.Getenv("JWT_SECRET"))
	if err != nil {
		logger.Error("generate token failed", "error", err)
		return "", err
	}

	logger.Info("login successful")
	return token, nil
}

func (s *Service) GetBalance(ctx context.Context, userID string) (Wallet, error) {
	id, err := uuid.FromString(userID)
	if err != nil {
		return Wallet{}, fmt.Errorf("invalid user id: %w", err)
	}

	storageWallet, err := s.storage.GetWalletByUserID(ctx, id)
	if err != nil || storageWallet.ID == uuid.Nil {
		return Wallet{}, fmt.Errorf("wallet not found: %w", err)
	}

	domainWallet := fromStorageWallet(storageWallet)
	return domainWallet, nil
}

func (s *Service) Deposit(ctx context.Context, userID string, amount float64, currency string) (Wallet, error) {
	if !isValidCurrency(currency) || amount <= 0 {
		return Wallet{}, walletError.ErrInvalidAmount
	}

	id, err := uuid.FromString(userID)
	if err != nil {
		return Wallet{}, fmt.Errorf("invalid user id: %w", err)
	}

	storageWallet, err := s.storage.Deposit(ctx, id, amount, currency)
	if err != nil {
		return Wallet{}, err
	}

	domainWallet := fromStorageWallet(storageWallet)
	return domainWallet, nil
}

func (s *Service) Withdraw(ctx context.Context, userID string, amount float64, currency string) (Wallet, error) {
	if !isValidCurrency(currency) || amount <= 0 {
		return Wallet{}, walletError.ErrInvalidAmount
	}

	id, err := uuid.FromString(userID)
	if err != nil {
		return Wallet{}, fmt.Errorf("invalid user id: %w", err)
	}

	storageWallet, err := s.storage.Withdraw(ctx, id, amount, currency)
	if err != nil {
		return Wallet{}, err
	}

	domainWallet := fromStorageWallet(storageWallet)
	return domainWallet, nil
}

func (s *Service) GetExchangeRates(ctx context.Context) (map[string]float64, error) {
	if rates, ok := s.cache.Get(); ok {
		return rates, nil
	}

	rates, err := s.grpcCl.GetRates(ctx)
	if err != nil {
		return nil, err
	}

	s.cache.Set(rates)
	return rates, nil
}

func (s *Service) Exchange(ctx context.Context, userID, from, to string, amount float64) (ExchangeResult, error) {
	if !isValidCurrency(from) || !isValidCurrency(to) || amount <= 0 {
		return ExchangeResult{}, walletError.ErrInvalidInput
	}

	id, err := uuid.FromString(userID)
	if err != nil {
		return ExchangeResult{}, fmt.Errorf("invalid user id: %w", err)
	}

	var rate float64
	if s.cache.IsFresh() {
		if rates, ok := s.cache.Get(); ok {
			if r, ok := rates[to]; ok && from == "RUB" {
				rate = r
			} else {
				fromR, fromOk := rates[from]
				toR, toOk := rates[to]
				if fromOk && toOk && fromR > 0 {
					rate = toR / fromR
				}
			}
		}
	}
	if rate == 0 {
		r, err := s.grpcCl.GetRate(ctx, from, to)
		if err != nil {
			return ExchangeResult{}, walletError.ErrExchangeFailed
		}
		rate = r
		if allRates, err := s.grpcCl.GetRates(ctx); err == nil {
			s.cache.Set(allRates)
		}
	}

	exchanged := amount * rate

	storageWallet, err := s.storage.Exchange(ctx, id, from, to, amount, rate)
	if err != nil {
		if errors.Is(err, walletError.ErrInsufficientFunds) {
			return ExchangeResult{}, walletError.ErrInsufficientFunds
		}
		return ExchangeResult{}, err
	}

	domainWallet := fromStorageWallet(storageWallet)

	result := ExchangeResult{
		ExchangedAmount: exchanged,
		NewBalance:      domainWallet.ToMap(),
	}

	if exchanged >= 30000 && s.kafkaProducer != nil {
		notif := models.NewLargeTransferNotification(userID, from, to, amount, exchanged, rate)
		
		go func() {
			if err := s.kafkaProducer.SendLargeTransfer(context.Background(), notif); err != nil {
				slog.Error("failed to send large transfer notification to Kafka", 
					"error", err, 
					"user_id", userID, 
					"amount", amount,
				)
			}
		}()
	}


	return result, nil
}

func HashPassword(salt []byte, plainPassword string) []byte {
	hashedPass := argon2.IDKey([]byte(plainPassword), salt, 1, 64*1024, 4, 32)
	return append(salt, hashedPass...)
}

func checkPassword(passHash []byte, plainPassword string) bool {
	salt := make([]byte, 8)
	copy(salt, passHash[:8])
	userPassHash := HashPassword(salt, plainPassword)
	return bytes.Equal(userPassHash, passHash)
}

func validLogin(login string) bool {
	if len(login) < minLoginLength || len(login) > maxLoginLength {
		return false
	}
	for _, c := range login {
		if !strings.ContainsRune(allowedLoginChars, c) {
			return false
		}
	}
	return true
}

func validPassword(password string) bool {
	if len(password) < minPassLength || len(password) > maxPassLength {
		return false
	}
	var up, low, digit bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			up = true
		case unicode.IsLower(c):
			low = true
		case unicode.IsDigit(c):
			digit = true
		}
	}
	return up && low && digit
}

func validEmail(email string) bool {
	return strings.Contains(email, "@") && len(email) <= 100
}

func isValidCurrency(cur string) bool {
	return strings.Contains(supportedCurrencies, cur)
}

func generateToken(login string, id uuid.UUID, secret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"login": login,
		"id":    id.String(),
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	})
	return token.SignedString([]byte(secret))
}
