package storage_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/satori/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/storage"
	walletError "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/errors/wallet"
)

func startTestPostgres(ctx context.Context) (*postgres.PostgresContainer, string, error) {
	pgContainer, err := postgres.Run(ctx,
		"postgres:15-alpine",
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("test_user"),
		postgres.WithPassword("test_pass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, "", fmt.Errorf("start postgres container: %w", err)
	}

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, "", fmt.Errorf("get connection string: %w", err)
	}

	return pgContainer, connStr, nil
}

func newTestStorage(t *testing.T, ctx context.Context) (*storage.Storage, *postgres.PostgresContainer, func()) {
	pgContainer, connStr, err := startTestPostgres(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
		CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
		
		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			login VARCHAR(50) UNIQUE NOT NULL,
			email VARCHAR(100) UNIQUE NOT NULL,
			password_hash BYTEA NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
		
		CREATE TABLE IF NOT EXISTS wallets (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			usd_balance DECIMAL(15,2) DEFAULT 0.00,
			rub_balance DECIMAL(15,2) DEFAULT 0.00,
			eur_balance DECIMAL(15,2) DEFAULT 0.00,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			UNIQUE(user_id)
		);
	`)
	require.NoError(t, err)

	stor := storage.NewStorage(pool)

	cleanup := func() {
		pool.Close()
		if err := pgContainer.Terminate(ctx); err != nil {
			t.Logf("failed to terminate postgres container: %v", err)
		}
	}

	return stor, pgContainer, cleanup
}

func depositInitialBalance(t *testing.T, ctx context.Context, stor *storage.Storage, userID uuid.UUID, amount float64, currency string) {
	t.Helper()
	_, err := stor.Deposit(ctx, userID, amount, currency)
	require.NoError(t, err, "failed to deposit initial balance")
}

func TestStorage_CreateUserWithWallet(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") == "" {
		t.Skip("set RUN_INTEGRATION=1 to run integration tests")
	}

	ctx := context.Background()
	stor, _, cleanup := newTestStorage(t, ctx)
	defer cleanup()

	tests := []struct {
		name        string
		user        storage.User
		wallet      storage.Wallet
		expectedErr bool
		checkFunc   func(t *testing.T, stor *storage.Storage, user storage.User)
	}{
		{
			name: "success create user and wallet",
			user: storage.User{
				ID:           uuid.NewV4(),
				Login:        "testuser",
				Email:        "test@example.com",
				PasswordHash: []byte("hashed_password"),
			},
			wallet: storage.Wallet{
				ID:         uuid.NewV4(),
				UserID:     uuid.Nil, 
				USDBalance: 0,
				RUBBalance: 0,
				EURBalance: 0,
			},
			expectedErr: false,
			checkFunc: func(t *testing.T, stor *storage.Storage, user storage.User) {
				foundUser, err := stor.GetUserByLogin(ctx, "testuser")
				assert.NoError(t, err)
				assert.Equal(t, "testuser", foundUser.Login)
				assert.Equal(t, "test@example.com", foundUser.Email)

				foundWallet, err := stor.GetWalletByUserID(ctx, user.ID)
				assert.NoError(t, err)
				assert.Equal(t, user.ID, foundWallet.UserID)
				assert.Equal(t, 0.0, foundWallet.USDBalance)
				assert.Equal(t, 0.0, foundWallet.RUBBalance)
				assert.Equal(t, 0.0, foundWallet.EURBalance)
			},
		},
		{
			name: "duplicate login",
			user: storage.User{
				ID:           uuid.NewV4(),
				Login:        "duplicate",
				Email:        "first@example.com",
				PasswordHash: []byte("hash1"),
			},
			wallet:      storage.Wallet{ID: uuid.NewV4()},
			expectedErr: false, 
			checkFunc: func(t *testing.T, stor *storage.Storage, user storage.User) {
				dupUser := storage.User{
					ID:           uuid.NewV4(),
					Login:        "duplicate", 
					Email:        "second@example.com",
					PasswordHash: []byte("hash2"),
				}
				err := stor.CreateUserWithWallet(ctx, dupUser, storage.Wallet{ID: uuid.NewV4()})
				assert.Error(t, err) 
			},
		},
		{
			name: "duplicate email",
			user: storage.User{
				ID:           uuid.NewV4(),
				Login:        "unique1",
				Email:        "same@example.com",
				PasswordHash: []byte("hash1"),
			},
			wallet:      storage.Wallet{ID: uuid.NewV4()},
			expectedErr: false,
			checkFunc: func(t *testing.T, stor *storage.Storage, user storage.User) {
				dupUser := storage.User{
					ID:           uuid.NewV4(),
					Login:        "unique2",
					Email:        "same@example.com", 
					PasswordHash: []byte("hash2"),
				}
				err := stor.CreateUserWithWallet(ctx, dupUser, storage.Wallet{ID: uuid.NewV4()})
				assert.Error(t, err) 
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wallet.UserID = tt.user.ID

			err := stor.CreateUserWithWallet(ctx, tt.user, tt.wallet)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.checkFunc != nil {
					tt.checkFunc(t, stor, tt.user)
				}
			}
		})
	}
}

func TestStorage_GetUserByLogin(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") == "" {
		t.Skip("set RUN_INTEGRATION=1 to run integration tests")
	}

	ctx := context.Background()
	stor, _, cleanup := newTestStorage(t, ctx)
	defer cleanup()

	testUser := storage.User{
		ID:           uuid.NewV4(),
		Login:        "findme",
		Email:        "find@example.com",
		PasswordHash: []byte("secret"),
	}
	testWallet := storage.Wallet{ID: uuid.NewV4(), UserID: testUser.ID}
	_ = stor.CreateUserWithWallet(ctx, testUser, testWallet)

	tests := []struct {
		name          string
		login         string
		expectedFound bool
		expectedLogin string
	}{
		{
			name:          "user found",
			login:         "findme",
			expectedFound: true,
			expectedLogin: "findme",
		},
		{
			name:          "user not found",
			login:         "nonexistent",
			expectedFound: false,
		},
		{
			name:          "case sensitive login",
			login:         "FINDME",
			expectedFound: false, 
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := stor.GetUserByLogin(ctx, tt.login)

			if tt.expectedFound {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedLogin, user.Login)
				assert.Equal(t, "find@example.com", user.Email)
				assert.Equal(t, []byte("secret"), user.PasswordHash)
			} else {
				assert.NoError(t, err) 
				assert.Equal(t, storage.User{}, user)
			}
		})
	}
}

func TestStorage_GetUserByEmail(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") == "" {
		t.Skip("set RUN_INTEGRATION=1 to run integration tests")
	}

	ctx := context.Background()
	stor, _, cleanup := newTestStorage(t, ctx)
	defer cleanup()

	testUser := storage.User{
		ID:           uuid.NewV4(),
		Login:        "emailtest",
		Email:        "email@example.com",
		PasswordHash: []byte("secret"),
	}
	testWallet := storage.Wallet{ID: uuid.NewV4(), UserID: testUser.ID}
	_ = stor.CreateUserWithWallet(ctx, testUser, testWallet)

	tests := []struct {
		name          string
		email         string
		expectedFound bool
	}{
		{
			name:          "email found",
			email:         "email@example.com",
			expectedFound: true,
		},
		{
			name:          "email not found",
			email:         "nope@example.com",
			expectedFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := stor.GetUserByEmail(ctx, tt.email)

			if tt.expectedFound {
				assert.NoError(t, err)
				assert.Equal(t, testUser.ID, user.ID)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, storage.User{}, user)
			}
		})
	}
}

func TestStorage_GetWalletByUserID(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") == "" {
		t.Skip("set RUN_INTEGRATION=1 to run integration tests")
	}

	ctx := context.Background()
	stor, _, cleanup := newTestStorage(t, ctx)
	defer cleanup()

	testUser := storage.User{
		ID:           uuid.NewV4(),
		Login:        "wallettest",
		Email:        "wallet@example.com",
		PasswordHash: []byte("secret"),
	}
	testWallet := storage.Wallet{
		ID:         uuid.NewV4(),
		UserID:     testUser.ID,
		USDBalance: 0, 
		RUBBalance: 0,
		EURBalance: 0,
	}
	_ = stor.CreateUserWithWallet(ctx, testUser, testWallet)

	depositInitialBalance(t, ctx, stor, testUser.ID, 100.50, "USD")
	depositInitialBalance(t, ctx, stor, testUser.ID, 5000.00, "RUB")
	depositInitialBalance(t, ctx, stor, testUser.ID, 75.25, "EUR")

	tests := []struct {
		name           string
		userID         uuid.UUID
		expectedFound  bool
		expectedUSD    float64
		expectedRUB    float64
		expectedEUR    float64
	}{
		{
			name:          "wallet found",
			userID:        testUser.ID,
			expectedFound: true,
			expectedUSD:   100.50,
			expectedRUB:   5000.00,
			expectedEUR:   75.25,
		},
		{
			name:          "wallet not found",
			userID:        uuid.NewV4(),
			expectedFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wallet, err := stor.GetWalletByUserID(ctx, tt.userID)

			if tt.expectedFound {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedUSD, wallet.USDBalance)
				assert.Equal(t, tt.expectedRUB, wallet.RUBBalance)
				assert.Equal(t, tt.expectedEUR, wallet.EURBalance)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, storage.Wallet{}, wallet)
			}
		})
	}
}


func TestStorage_Exchange(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") == "" {
		t.Skip("set RUN_INTEGRATION=1 to run integration tests")
	}

	ctx := context.Background()
	stor, _, cleanup := newTestStorage(t, ctx)
	defer cleanup()

	testUser := storage.User{
		ID:           uuid.NewV4(),
		Login:        "exchangetest",
		Email:        "exchange@example.com",
		PasswordHash: []byte("secret"),
	}
	testWallet := storage.Wallet{
		ID:         uuid.NewV4(),
		UserID:     testUser.ID,
		USDBalance: 0,
		RUBBalance: 0,
		EURBalance: 0,
	}
	_ = stor.CreateUserWithWallet(ctx, testUser, testWallet)

	depositInitialBalance(t, ctx, stor, testUser.ID, 1000.00, "USD")

	tests := []struct {
		name              string
		userID            uuid.UUID
		from              string
		to                string
		amount            float64
		rate              float64
		expectedErr       error
		expectedUSD       float64
		expectedEUR       float64
		expectedExchanged float64
	}{
		{
			name:              "success exchange USD to EUR",
			userID:            testUser.ID,
			from:              "USD",
			to:                "EUR",
			amount:            100.00,
			rate:              0.85,
			expectedUSD:       900.00, 
			expectedEUR:       85.00,  
			expectedExchanged: 85.00,
		},
		{
			name:        "insufficient funds for exchange",
			userID:      testUser.ID,
			from:        "USD",
			to:          "EUR",
			amount:      5000.00,
			rate:        0.85,
			expectedErr: walletError.ErrInsufficientFunds,
		},
		{
			name:        "invalid from currency",
			userID:      testUser.ID,
			from:        "BTC",
			to:          "EUR",
			amount:      10.00,
			rate:        1.0,
			expectedErr: fmt.Errorf("invalid currency"),
		},
		{
			name:        "wallet not found",
			userID:      uuid.NewV4(),
			from:        "USD",
			to:          "EUR",
			amount:      10.00,
			rate:        0.85,
			expectedErr: fmt.Errorf("wallet not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wallet, err := stor.Exchange(ctx, tt.userID, tt.from, tt.to, tt.amount, tt.rate)

			if tt.expectedErr != nil {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedUSD, wallet.USDBalance)
				assert.Equal(t, tt.expectedEUR, wallet.EURBalance)
			}
		})
	}
}

func TestStorage_CreateUserWithWallet_Atomicity(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") == "" {
		t.Skip("set RUN_INTEGRATION=1 to run integration tests")
	}

	ctx := context.Background()
	stor, _, cleanup := newTestStorage(t, ctx)
	defer cleanup()

	user := storage.User{
		ID:           uuid.NewV4(),
		Login:        "atomictest",
		Email:        "atomic@example.com",
		PasswordHash: []byte("secret"),
	}

	wallet := storage.Wallet{
		ID:     uuid.NewV4(),
		UserID: uuid.NewV4(), 
	}

	err := stor.CreateUserWithWallet(ctx, user, wallet)
	assert.Error(t, err) 

	foundUser, _ := stor.GetUserByLogin(ctx, "atomictest")
	assert.Equal(t, storage.User{}, foundUser)
}