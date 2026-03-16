package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"

	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/handler"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/middleware"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/service"
	walletError "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/errors/wallet"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/pkg/mocks"
)

func newTestRequest(method, url string, body interface{}) *http.Request {
	var buf *bytes.Buffer
	if body != nil {
		data, _ := json.Marshal(body)
		buf = bytes.NewBuffer(data)
	} else {
		buf = bytes.NewBuffer(nil)
	}
	req := httptest.NewRequest(method, url, buf)
	req.Header.Set("Content-Type", "application/json")
	return req
}

func addAuthContext(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, middleware.UserIDKey, userID)
}

func readJSONResponse(w *httptest.ResponseRecorder, target interface{}) error {
	return json.NewDecoder(w.Body).Decode(target)
}


func TestHandler_Register(t *testing.T) {
	tests := []struct {
		name           string
		reqBody        handler.UserRegisterReq
		mockSetup      func(m *mocks.Mockservice)
		expectedStatus int
		expectedBody   map[string]string
	}{
		{
			name: "success registration",
			reqBody: handler.UserRegisterReq{
				Username: "testuser",
				Password: "Passw0rd123",
				Email:    "test@example.com",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Register(gomock.Any(), "testuser", "test@example.com", "Passw0rd123").
					Return(service.User{}, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedBody:   map[string]string{"message": "User registered successfully"},
		},
		{
			name: "invalid json body",
			reqBody: handler.UserRegisterReq{
				Username: "", 
			},
			mockSetup:      func(m *mocks.Mockservice) {},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   map[string]string{"error": "Invalid request body"},
		},
		{
			name: "user already exists",
			reqBody: handler.UserRegisterReq{
				Username: "existing",
				Password: "Passw0rd123",
				Email:    "exist@example.com",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Register(gomock.Any(), "existing", "exist@example.com", "Passw0rd123").
					Return(service.User{}, walletError.ErrUserExists)
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   map[string]string{"error": "Username or email already exists"},
		},
		{
			name: "invalid input",
			reqBody: handler.UserRegisterReq{
				Username: "ab", 
				Password: "123",
				Email:    "invalid",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Register(gomock.Any(), "ab", "invalid", "123").
					Return(service.User{}, walletError.ErrInvalidInput)
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   map[string]string{"error": "Invalid username, password or email"},
		},
		{
			name: "internal server error",
			reqBody: handler.UserRegisterReq{
				Username: "testuser",
				Password: "Passw0rd123",
				Email:    "test@example.com",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Register(gomock.Any(), "testuser", "test@example.com", "Passw0rd123").
					Return(service.User{}, errors.New("db error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   map[string]string{"error": "Registration failed"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			Mockservice := mocks.NewMockservice(ctrl)
			tt.mockSetup(Mockservice)

			h := handler.NewHandler(Mockservice)
			router := mux.NewRouter()
			router.HandleFunc("/api/v1/register", h.Register).Methods("POST")

			if tt.name == "invalid json body" {
				req := httptest.NewRequest("POST", "/api/v1/register", bytes.NewBuffer([]byte(`{invalid json}`)))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				assert.Equal(t, http.StatusBadRequest, w.Code)
				var resp map[string]string
				readJSONResponse(w, &resp)
				assert.Equal(t, "Invalid request body", resp["error"])
				return
			}

			req := newTestRequest("POST", "/api/v1/register", tt.reqBody)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			var resp map[string]string
			readJSONResponse(w, &resp)
			assert.Equal(t, tt.expectedBody, resp)
		})
	}
}

func TestHandler_Login(t *testing.T) {
	tests := []struct {
		name           string
		reqBody        handler.UserLoginReq
		mockSetup      func(m *mocks.Mockservice)
		expectedStatus int
		expectedBody   map[string]string
	}{
		{
			name: "success login",
			reqBody: handler.UserLoginReq{
				Username: "testuser",
				Password: "Passw0rd123",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Login(gomock.Any(), "testuser", "Passw0rd123").
					Return("jwt.token.here", nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   map[string]string{"token": "jwt.token.here"},
		},
		{
			name: "invalid credentials",
			reqBody: handler.UserLoginReq{
				Username: "testuser",
				Password: "wrongpass",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Login(gomock.Any(), "testuser", "wrongpass").
					Return("", walletError.ErrInvalidCredentials)
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   map[string]string{"error": "Invalid username or password"},
		},
		{
			name: "internal server error",
			reqBody: handler.UserLoginReq{
				Username: "testuser",
				Password: "Passw0rd123",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Login(gomock.Any(), "testuser", "Passw0rd123").
					Return("", errors.New("db error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   map[string]string{"error": "Login failed"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			Mockservice := mocks.NewMockservice(ctrl)
			tt.mockSetup(Mockservice)

			h := handler.NewHandler(Mockservice)
			router := mux.NewRouter()
			router.HandleFunc("/api/v1/login", h.Login).Methods("POST")

			req := newTestRequest("POST", "/api/v1/login", tt.reqBody)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			var resp map[string]string
			readJSONResponse(w, &resp)
			assert.Equal(t, tt.expectedBody, resp)
		})
	}
}

func TestHandler_GetBalance(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		mockSetup      func(m *mocks.Mockservice)
		expectedStatus int
		expectedBody   handler.BalanceResponse
	}{
		{
			name:   "success get balance",
			userID: "user-123",
			mockSetup: func(m *mocks.Mockservice) {
				wallet := service.Wallet{
					USDBalance: 100.50,
					RUBBalance: 5000.00,
					EURBalance: 75.25,
				}
				m.EXPECT().
					GetBalance(gomock.Any(), "user-123").
					Return(wallet, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: handler.BalanceResponse{
				Balance: map[string]float64{
					"USD": 100.50,
					"RUB": 5000.00,
					"EUR": 75.25,
				},
			},
		},
		{
			name:   "service error",
			userID: "user-123",
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					GetBalance(gomock.Any(), "user-123").
					Return(service.Wallet{}, errors.New("not found"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   handler.BalanceResponse{}, 
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			Mockservice := mocks.NewMockservice(ctrl)
			tt.mockSetup(Mockservice)

			h := handler.NewHandler(Mockservice)
			router := mux.NewRouter()
			router.HandleFunc("/api/v1/balance", h.GetBalance).Methods("GET")

			req := httptest.NewRequest("GET", "/api/v1/balance", nil)
			req = req.WithContext(addAuthContext(req.Context(), tt.userID))
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var resp handler.BalanceResponse
				readJSONResponse(w, &resp)
				assert.Equal(t, tt.expectedBody, resp)
			} else {
				var errResp map[string]string
				readJSONResponse(w, &errResp)
				assert.Equal(t, "Failed to get balance", errResp["error"])
			}
		})
	}
}

func TestHandler_Deposit(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		reqBody        handler.WalletOperationReq
		mockSetup      func(m *mocks.Mockservice)
		expectedStatus int
		checkBody      func(t *testing.T, w *httptest.ResponseRecorder)
	}{
		{
			name:   "success deposit",
			userID: "user-123",
			reqBody: handler.WalletOperationReq{
				Amount:   100.00,
				Currency: "USD",
			},
			mockSetup: func(m *mocks.Mockservice) {
				wallet := service.Wallet{USDBalance: 200.00, RUBBalance: 0, EURBalance: 0}
				m.EXPECT().
					Deposit(gomock.Any(), "user-123", 100.00, "USD").
					Return(wallet, nil)
			},
			expectedStatus: http.StatusOK,
			checkBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp handler.OperationSuccessResponse
				readJSONResponse(w, &resp)
				assert.Equal(t, "Account topped up successfully", resp.Message)
				assert.Equal(t, 200.00, resp.NewBalance["USD"])
			},
		},
		{
			name:   "invalid currency",
			userID: "user-123",
			reqBody: handler.WalletOperationReq{
				Amount:   100.00,
				Currency: "BTC",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Deposit(gomock.Any(), "user-123", 100.00, "BTC").
					Return(service.Wallet{}, walletError.ErrInvalidCurrency)
			},
			expectedStatus: http.StatusBadRequest,
			checkBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				readJSONResponse(w, &resp)
				assert.Equal(t, "Invalid amount or currency", resp["error"])
			},
		},
		{
			name:   "invalid amount",
			userID: "user-123",
			reqBody: handler.WalletOperationReq{
				Amount:   -10.00,
				Currency: "USD",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Deposit(gomock.Any(), "user-123", -10.00, "USD").
					Return(service.Wallet{}, walletError.ErrInvalidAmount)
			},
			expectedStatus: http.StatusBadRequest,
			checkBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				readJSONResponse(w, &resp)
				assert.Equal(t, "Invalid amount or currency", resp["error"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			Mockservice := mocks.NewMockservice(ctrl)
			tt.mockSetup(Mockservice)

			h := handler.NewHandler(Mockservice)
			router := mux.NewRouter()
			router.HandleFunc("/api/v1/wallet/deposit", h.Deposit).Methods("POST")

			req := newTestRequest("POST", "/api/v1/wallet/deposit", tt.reqBody)
			req = req.WithContext(addAuthContext(req.Context(), tt.userID))
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.checkBody(t, w)
		})
	}
}

func TestHandler_Withdraw(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		reqBody        handler.WalletOperationReq
		mockSetup      func(m *mocks.Mockservice)
		expectedStatus int
		checkBody      func(t *testing.T, w *httptest.ResponseRecorder)
	}{
		{
			name:   "success withdraw",
			userID: "user-123",
			reqBody: handler.WalletOperationReq{
				Amount:   50.00,
				Currency: "USD",
			},
			mockSetup: func(m *mocks.Mockservice) {
				wallet := service.Wallet{USDBalance: 50.00, RUBBalance: 0, EURBalance: 0}
				m.EXPECT().
					Withdraw(gomock.Any(), "user-123", 50.00, "USD").
					Return(wallet, nil)
			},
			expectedStatus: http.StatusOK,
			checkBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp handler.OperationSuccessResponse
				readJSONResponse(w, &resp)
				assert.Equal(t, "Withdrawal successful", resp.Message)
			},
		},
		{
			name:   "insufficient funds",
			userID: "user-123",
			reqBody: handler.WalletOperationReq{
				Amount:   1000.00,
				Currency: "USD",
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Withdraw(gomock.Any(), "user-123", 1000.00, "USD").
					Return(service.Wallet{}, walletError.ErrInsufficientFunds)
			},
			expectedStatus: http.StatusBadRequest,
			checkBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				readJSONResponse(w, &resp)
				assert.Equal(t, "Insufficient funds or invalid amount", resp["error"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			Mockservice := mocks.NewMockservice(ctrl)
			tt.mockSetup(Mockservice)

			h := handler.NewHandler(Mockservice)
			router := mux.NewRouter()
			router.HandleFunc("/api/v1/wallet/withdraw", h.Withdraw).Methods("POST")

			req := newTestRequest("POST", "/api/v1/wallet/withdraw", tt.reqBody)
			req = req.WithContext(addAuthContext(req.Context(), tt.userID))
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.checkBody(t, w)
		})
	}
}

func TestHandler_GetExchangeRates(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(m *mocks.Mockservice)
		expectedStatus int
		expectedBody   handler.ExchangeRateResponse
	}{
		{
			name: "success get rates",
			mockSetup: func(m *mocks.Mockservice) {
				rates := map[string]float64{
					"USD": 1.0,
					"EUR": 0.85,
					"RUB": 75.5,
				}
				m.EXPECT().
					GetExchangeRates(gomock.Any()).
					Return(rates, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: handler.ExchangeRateResponse{
				Rates: map[string]float64{
					"USD": 1.0,
					"EUR": 0.85,
					"RUB": 75.5,
				},
			},
		},
		{
			name: "service error",
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					GetExchangeRates(gomock.Any()).
					Return(nil, errors.New("grpc error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   handler.ExchangeRateResponse{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			Mockservice := mocks.NewMockservice(ctrl)
			tt.mockSetup(Mockservice)

			h := handler.NewHandler(Mockservice)
			router := mux.NewRouter()
			router.HandleFunc("/api/v1/exchange/rates", h.GetExchangeRates).Methods("GET")

			req := httptest.NewRequest("GET", "/api/v1/exchange/rates", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var resp handler.ExchangeRateResponse
				readJSONResponse(w, &resp)
				assert.Equal(t, tt.expectedBody, resp)
			} else {
				var errResp map[string]string
				readJSONResponse(w, &errResp)
				assert.Equal(t, "Failed to retrieve exchange rates", errResp["error"])
			}
		})
	}
}

func TestHandler_Exchange(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		reqBody        handler.ExchangeReq
		mockSetup      func(m *mocks.Mockservice)
		expectedStatus int
		checkBody      func(t *testing.T, w *httptest.ResponseRecorder)
	}{
		{
			name:   "success exchange",
			userID: "user-123",
			reqBody: handler.ExchangeReq{
				FromCurrency: "USD",
				ToCurrency:   "EUR",
				Amount:       100.00,
			},
			mockSetup: func(m *mocks.Mockservice) {
				result := service.ExchangeResult{
					ExchangedAmount: 85.00,
					NewBalance: map[string]float64{
						"USD": 0,
						"EUR": 85.00,
						"RUB": 0,
					},
				}
				m.EXPECT().
					Exchange(gomock.Any(), "user-123", "USD", "EUR", 100.00).
					Return(result, nil)
			},
			expectedStatus: http.StatusOK,
			checkBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp handler.ExchangeSuccessResponse
				readJSONResponse(w, &resp)
				assert.Equal(t, "Exchange successful", resp.Message)
				assert.Equal(t, 85.00, resp.ExchangedAmount)
				assert.Equal(t, 85.00, resp.NewBalance["EUR"])
			},
		},
		{
			name:   "insufficient funds",
			userID: "user-123",
			reqBody: handler.ExchangeReq{
				FromCurrency: "USD",
				ToCurrency:   "EUR",
				Amount:       10000.00,
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Exchange(gomock.Any(), "user-123", "USD", "EUR", 10000.00).
					Return(service.ExchangeResult{}, walletError.ErrInsufficientFunds)
			},
			expectedStatus: http.StatusBadRequest,
			checkBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				readJSONResponse(w, &resp)
				assert.Equal(t, "Insufficient funds or invalid currencies", resp["error"])
			},
		},
		{
			name:   "invalid currency",
			userID: "user-123",
			reqBody: handler.ExchangeReq{
				FromCurrency: "BTC",
				ToCurrency:   "EUR",
				Amount:       1.00,
			},
			mockSetup: func(m *mocks.Mockservice) {
				m.EXPECT().
					Exchange(gomock.Any(), "user-123", "BTC", "EUR", 1.00).
					Return(service.ExchangeResult{}, walletError.ErrInvalidCurrency)
			},
			expectedStatus: http.StatusBadRequest,
			checkBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]string
				readJSONResponse(w, &resp)
				assert.Equal(t, "Insufficient funds or invalid currencies", resp["error"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			Mockservice := mocks.NewMockservice(ctrl)
			tt.mockSetup(Mockservice)

			h := handler.NewHandler(Mockservice)
			router := mux.NewRouter()
			router.HandleFunc("/api/v1/exchange", h.Exchange).Methods("POST")

			req := newTestRequest("POST", "/api/v1/exchange", tt.reqBody)
			req = req.WithContext(addAuthContext(req.Context(), tt.userID))
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.checkBody(t, w)
		})
	}
}
