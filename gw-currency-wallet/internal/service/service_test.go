package service_test

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/satori/uuid"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/argon2"

	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/cache"
	walletError "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/errors/wallet"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/service"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/storage"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/pkg/mocks"
)

func mustParseUUID(s string) uuid.UUID {
	id, err := uuid.FromString(s)
	if err != nil {
		panic(err)
	}
	return id
}

func newTestService(ctrl *gomock.Controller) (*service.Service, *mocks.Mockstorage, *mocks.MockClient, *cache.RatesCache, *mocks.MockProducer) {
	mockStorage := mocks.NewMockstorage(ctrl)
	mockGrpc := mocks.NewMockClient(ctrl)
	mockKafka := mocks.NewMockProducer(ctrl)
	ratesCache := cache.NewRatesCache(300)

	svc := service.NewService(mockStorage, mockGrpc, ratesCache, mockKafka)
	return svc, mockStorage, mockGrpc, ratesCache, mockKafka
}

func HashPasswordForTest(salt []byte, plainPassword string) []byte {
	hashedPass := argon2.IDKey([]byte(plainPassword), salt, 1, 64*1024, 4, 32)
	return append(salt, hashedPass...)
}

func TestService_Register(t *testing.T) {
	tests := []struct {
		name        string
		login       string
		email       string
		password    string
		mockSetup   func(storage *mocks.Mockstorage)
		expectedErr error
		checkUser   func(t *testing.T, user service.User)
	}{
		{
			name:     "success registration",
			login:    "testuser",
			email:    "test@example.com",
			password: "Passw0rd123",
			mockSetup: func(s *mocks.Mockstorage) {
				s.EXPECT().GetUserByLogin(gomock.Any(), "testuser").Return(storage.User{}, nil)
				s.EXPECT().GetUserByEmail(gomock.Any(), "test@example.com").Return(storage.User{}, nil)
				s.EXPECT().CreateUserWithWallet(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
			},
			expectedErr: nil,
			checkUser: func(t *testing.T, user service.User) {
				assert.Equal(t, "testuser", user.Login)
				assert.Equal(t, "test@example.com", user.Email)
				assert.NotEmpty(t, user.PasswordHash)
				assert.NotEqual(t, uuid.Nil, user.ID)
			},
		},
		{
			name:        "invalid login too short",
			login:       "ab",
			email:       "test@example.com",
			password:    "Passw0rd123",
			expectedErr: walletError.ErrInvalidInput,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "invalid login too long",
			login:       "this_login_is_way_too_long_and_should_be_rejected_by_validation",
			email:       "test@example.com",
			password:    "Passw0rd123",
			expectedErr: walletError.ErrInvalidInput,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "invalid login with special chars",
			login:       "user@name!",
			email:       "test@example.com",
			password:    "Passw0rd123",
			expectedErr: walletError.ErrInvalidInput,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "invalid password too short",
			login:       "testuser",
			email:       "test@example.com",
			password:    "123",
			expectedErr: walletError.ErrInvalidInput,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "invalid password no uppercase",
			login:       "testuser",
			email:       "test@example.com",
			password:    "password123",
			expectedErr: walletError.ErrInvalidInput,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "invalid password no lowercase",
			login:       "testuser",
			email:       "test@example.com",
			password:    "PASSWORD123",
			expectedErr: walletError.ErrInvalidInput,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "invalid password no digit",
			login:       "testuser",
			email:       "test@example.com",
			password:    "Password",
			expectedErr: walletError.ErrInvalidInput,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "invalid email format",
			login:       "testuser",
			email:       "invalid-email",
			password:    "Passw0rd123",
			expectedErr: walletError.ErrInvalidInput,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "user already exists by login",
			login:       "existing",
			email:       "new@example.com",
			password:    "Passw0rd123",
			expectedErr: walletError.ErrUserExists,
			mockSetup: func(s *mocks.Mockstorage) {
				s.EXPECT().GetUserByLogin(gomock.Any(), "existing").Return(
					storage.User{Login: "existing"}, nil,
				)
			},
		},
		{
			name:        "user already exists by email",
			login:       "newuser",
			email:       "existing@example.com",
			password:    "Passw0rd123",
			expectedErr: walletError.ErrUserExists,
			mockSetup: func(s *mocks.Mockstorage) {
				s.EXPECT().GetUserByLogin(gomock.Any(), "newuser").Return(storage.User{}, nil)
				s.EXPECT().GetUserByEmail(gomock.Any(), "existing@example.com").Return(
					storage.User{Login: "other"}, nil,
				)
			},
		},
		{
			name:        "storage error on create",
			login:       "testuser",
			email:       "test@example.com",
			password:    "Passw0rd123",
			expectedErr: errors.New("db error"),
			mockSetup: func(s *mocks.Mockstorage) {
				s.EXPECT().GetUserByLogin(gomock.Any(), "testuser").Return(storage.User{}, nil)
				s.EXPECT().GetUserByEmail(gomock.Any(), "test@example.com").Return(storage.User{}, nil)
				s.EXPECT().CreateUserWithWallet(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("db error"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			svc, mockStorage, _, _, _ := newTestService(ctrl)
			tt.mockSetup(mockStorage)

			user, err := svc.Register(context.Background(), tt.login, tt.email, tt.password)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
			} else {
				assert.NoError(t, err)
				if tt.checkUser != nil {
					tt.checkUser(t, user)
				}
			}
		})
	}
}

func TestService_Login(t *testing.T) {
	salt := make([]byte, 8)
	_, _ = rand.Read(salt)
	validHash := HashPasswordForTest(salt, "Passw0rd123") 

	tests := []struct {
		name        string
		login       string
		password    string
		mockSetup   func(storage *mocks.Mockstorage)
		expectedErr error
		expectToken bool
	}{
		{
			name:        "success login",
			login:       "testuser",
			password:    "Passw0rd123",
			expectToken: true,
			mockSetup: func(s *mocks.Mockstorage) {
				s.EXPECT().GetUserByLogin(gomock.Any(), "testuser").Return(
					storage.User{
						Login:        "testuser",
						PasswordHash: validHash,
					}, nil,
				)
			},
		},
		{
			name:        "user not found",
			login:       "nouser",
			password:    "Passw0rd123",
			expectedErr: walletError.ErrInvalidCredentials,
			mockSetup: func(s *mocks.Mockstorage) {
				s.EXPECT().GetUserByLogin(gomock.Any(), "nouser").Return(storage.User{}, nil)
			},
		},
		{
			name:        "storage error",
			login:       "testuser",
			password:    "Passw0rd123",
			expectedErr: walletError.ErrInvalidCredentials,
			mockSetup: func(s *mocks.Mockstorage) {
				s.EXPECT().GetUserByLogin(gomock.Any(), "testuser").Return(storage.User{}, errors.New("db error"))
			},
		},
		{
			name:        "wrong password - hash mismatch",
			login:       "testuser",
			password:    "WrongPass",
			expectedErr: walletError.ErrInvalidCredentials,
			mockSetup: func(s *mocks.Mockstorage) {
				s.EXPECT().GetUserByLogin(gomock.Any(), "testuser").Return(
					storage.User{
						Login:        "testuser",
						PasswordHash: validHash,
					}, nil,
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			t.Setenv("JWT_SECRET", "test-secret")

			svc, mockStorage, _, _, _ := newTestService(ctrl)
			tt.mockSetup(mockStorage)

			token, err := svc.Login(context.Background(), tt.login, tt.password)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				if tt.expectToken {
					assert.NotEmpty(t, token)
				}
			}
		})
	}
}

func TestService_GetBalance(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		mockSetup      func(storage *mocks.Mockstorage)
		expectedErr    bool
		expectedWallet service.Wallet
	}{
		{
			name:   "success get balance",
			userID: "550e8400-e29b-41d4-a716-446655440000",
			mockSetup: func(s *mocks.Mockstorage) {
				userID := mustParseUUID("550e8400-e29b-41d4-a716-446655440000")
				s.EXPECT().GetWalletByUserID(gomock.Any(), userID).Return(
					storage.Wallet{
						ID:         uuid.NewV4(),
						UserID:     userID,
						USDBalance: 100.50,
						RUBBalance: 5000.00,
						EURBalance: 75.25,
					}, nil,
				)
			},
			expectedWallet: service.Wallet{
				USDBalance: 100.50,
				RUBBalance: 5000.00,
				EURBalance: 75.25,
			},
		},
		{
			name:        "invalid uuid format",
			userID:      "not-a-uuid",
			expectedErr: true,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:   "wallet not found - empty result",
			userID: "550e8400-e29b-41d4-a716-446655440000",
			mockSetup: func(s *mocks.Mockstorage) {
				userID := mustParseUUID("550e8400-e29b-41d4-a716-446655440000")
				s.EXPECT().GetWalletByUserID(gomock.Any(), userID).Return(storage.Wallet{}, nil)
			},
			expectedErr: true,
		},
		{
			name:   "storage error",
			userID: "550e8400-e29b-41d4-a716-446655440000",
			mockSetup: func(s *mocks.Mockstorage) {
				userID := mustParseUUID("550e8400-e29b-41d4-a716-446655440000")
				s.EXPECT().GetWalletByUserID(gomock.Any(), userID).Return(storage.Wallet{}, errors.New("db error"))
			},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			svc, mockStorage, _, _, _ := newTestService(ctrl)
			tt.mockSetup(mockStorage)

			wallet, err := svc.GetBalance(context.Background(), tt.userID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedWallet.USDBalance, wallet.USDBalance)
				assert.Equal(t, tt.expectedWallet.RUBBalance, wallet.RUBBalance)
				assert.Equal(t, tt.expectedWallet.EURBalance, wallet.EURBalance)
			}
		})
	}
}

func TestService_Deposit(t *testing.T) {
	tests := []struct {
		name        string
		userID      string
		amount      float64
		currency    string
		mockSetup   func(storage *mocks.Mockstorage)
		expectedErr error
		expectedUSD float64
	}{
		{
			name:        "success deposit USD",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      100.00,
			currency:    "USD",
			expectedUSD: 100.00,
			mockSetup: func(s *mocks.Mockstorage) {
				userID := mustParseUUID("550e8400-e29b-41d4-a716-446655440000")
				s.EXPECT().Deposit(gomock.Any(), userID, 100.00, "USD").Return(
					storage.Wallet{USDBalance: 100.00, RUBBalance: 0, EURBalance: 0}, nil,
				)
			},
		},
		{
			name:        "success deposit RUB",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      5000.00,
			currency:    "RUB",
			expectedUSD: 0,
			mockSetup: func(s *mocks.Mockstorage) {
				userID := mustParseUUID("550e8400-e29b-41d4-a716-446655440000")
				s.EXPECT().Deposit(gomock.Any(), userID, 5000.00, "RUB").Return(
					storage.Wallet{USDBalance: 0, RUBBalance: 5000.00, EURBalance: 0}, nil,
				)
			},
		},
		{
			name:        "invalid currency",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      100.00,
			currency:    "BTC",
			expectedErr: walletError.ErrInvalidAmount,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "negative amount",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      -50.00,
			currency:    "USD",
			expectedErr: walletError.ErrInvalidAmount,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "zero amount",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      0,
			currency:    "USD",
			expectedErr: walletError.ErrInvalidAmount,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "invalid uuid",
			userID:      "bad-uuid",
			amount:      100.00,
			currency:    "USD",
			expectedErr: walletError.ErrInvalidAmount,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "storage error",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      100.00,
			currency:    "USD",
			expectedErr: errors.New("db error"),
			mockSetup: func(s *mocks.Mockstorage) {
				userID := mustParseUUID("550e8400-e29b-41d4-a716-446655440000")
				s.EXPECT().Deposit(gomock.Any(), userID, 100.00, "USD").Return(
					storage.Wallet{}, errors.New("db error"),
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			svc, mockStorage, _, _, _ := newTestService(ctrl)
			tt.mockSetup(mockStorage)

			wallet, err := svc.Deposit(context.Background(), tt.userID, tt.amount, tt.currency)

			if tt.expectedErr != nil {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedUSD, wallet.USDBalance)
			}
		})
	}
}

func TestService_Withdraw(t *testing.T) {
	tests := []struct {
		name        string
		userID      string
		amount      float64
		currency    string
		mockSetup   func(storage *mocks.Mockstorage)
		expectedErr error
	}{
		{
			name:     "success withdraw",
			userID:   "550e8400-e29b-41d4-a716-446655440000",
			amount:   50.00,
			currency: "USD",
			mockSetup: func(s *mocks.Mockstorage) {
				userID := mustParseUUID("550e8400-e29b-41d4-a716-446655440000")
				s.EXPECT().Withdraw(gomock.Any(), userID, 50.00, "USD").Return(
					storage.Wallet{USDBalance: 50.00}, nil,
				)
			},
		},
		{
			name:        "insufficient funds",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      1000.00,
			currency:    "USD",
			expectedErr: walletError.ErrInsufficientFunds,
			mockSetup: func(s *mocks.Mockstorage) {
				userID := mustParseUUID("550e8400-e29b-41d4-a716-446655440000")
				s.EXPECT().Withdraw(gomock.Any(), userID, 1000.00, "USD").Return(
					storage.Wallet{}, walletError.ErrInsufficientFunds,
				)
			},
		},
		{
			name:        "invalid currency",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      50.00,
			currency:    "BTC",
			expectedErr: walletError.ErrInvalidAmount,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "negative amount",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      -10.00,
			currency:    "USD",
			expectedErr: walletError.ErrInvalidAmount,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
		{
			name:        "zero amount",
			userID:      "550e8400-e29b-41d4-a716-446655440000",
			amount:      0,
			currency:    "USD",
			expectedErr: walletError.ErrInvalidAmount,
			mockSetup:   func(s *mocks.Mockstorage) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			svc, mockStorage, _, _, _ := newTestService(ctrl)
			tt.mockSetup(mockStorage)

			_, err := svc.Withdraw(context.Background(), tt.userID, tt.amount, tt.currency)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestService_GetExchangeRates(t *testing.T) {
	tests := []struct {
		name          string
		cachePreload  map[string]float64
		mockSetup     func(grpc *mocks.MockClient, cache *cache.RatesCache)
		expectedErr   bool
		expectedRates map[string]float64
	}{
		{
			name: "return from fresh cache",
			cachePreload: map[string]float64{
				"USD": 1.0,
				"EUR": 0.85,
				"RUB": 75.0,
			},
			expectedRates: map[string]float64{
				"USD": 1.0,
				"EUR": 0.85,
				"RUB": 75.0,
			},
			mockSetup: func(g *mocks.MockClient, c *cache.RatesCache) {
			},
		},
		{
			name:         "fetch from gRPC when cache empty",
			cachePreload: nil,
			expectedRates: map[string]float64{
				"USD": 1.0,
				"EUR": 0.90,
				"RUB": 80.0,
			},
			mockSetup: func(g *mocks.MockClient, c *cache.RatesCache) {
				g.EXPECT().GetRates(gomock.Any()).Return(
					map[string]float64{"USD": 1.0, "EUR": 0.90, "RUB": 80.0}, nil,
				)
			},
		},
		{
			name:         "gRPC error",
			cachePreload: nil,
			expectedErr:  true,
			mockSetup: func(g *mocks.MockClient, c *cache.RatesCache) {
				g.EXPECT().GetRates(gomock.Any()).Return(nil, errors.New("grpc error"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			svc, _, mockGrpc, ratesCache, _ := newTestService(ctrl)

			if tt.cachePreload != nil {
				ratesCache.Set(tt.cachePreload)
			}

			tt.mockSetup(mockGrpc, ratesCache)

			rates, err := svc.GetExchangeRates(context.Background())

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedRates, rates)
			}
		})
	}
}
