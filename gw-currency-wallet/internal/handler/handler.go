package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/middleware"
	"github.com/totorialman/go-test-task-2026/gw-currency-wallet/pkg/utils"
	walletError "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/errors/wallet"
	"github.com/gorilla/mux"
)

type Handler struct {
	service service
}

func NewHandler(service service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *mux.Router, jwtSecret string) {
	api := router.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/register", h.Register).Methods("POST")
	api.HandleFunc("/login", h.Login).Methods("POST")

	protected := api.NewRoute().Subrouter()
	protected.Use(middleware.AuthMiddleware(jwtSecret))

	protected.HandleFunc("/balance", h.GetBalance).Methods("GET")
	protected.HandleFunc("/wallet/deposit", h.Deposit).Methods("POST")
	protected.HandleFunc("/wallet/withdraw", h.Withdraw).Methods("POST")
	protected.HandleFunc("/exchange/rates", h.GetExchangeRates).Methods("GET")
	protected.HandleFunc("/exchange", h.Exchange).Methods("POST")
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req UserRegisterReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	login, email, password := toDomainRegisterReq(req)
	_, err := h.service.Register(r.Context(), login, email, password)
	if err != nil {
		switch err {
		case walletError.ErrUserExists:
			utils.SendError(w, "Username or email already exists", http.StatusBadRequest)
		case walletError.ErrInvalidInput:
			utils.SendError(w, "Invalid username, password or email", http.StatusBadRequest)
		default:
			slog.ErrorContext(r.Context(), "register failed", "error", err)
			utils.SendError(w, "Registration failed", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req UserLoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	login, password := toDomainLoginReq(req)
	token, err := h.service.Login(r.Context(), login, password)
	if err != nil {
		switch err {
		case walletError.ErrInvalidCredentials:
			utils.SendError(w, "Invalid username or password", http.StatusUnauthorized)
		default:
			slog.ErrorContext(r.Context(), "login failed", "error", err)
			utils.SendError(w, "Login failed", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserIDFromContext(r.Context())

	wallet, err := h.service.GetBalance(r.Context(), userID)
	if err != nil {
		slog.ErrorContext(r.Context(), "get balance failed", "error", err, "user_id", userID)
		utils.SendError(w, "Failed to get balance", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(toBalanceResponse(wallet))
}

func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserIDFromContext(r.Context())

	var req WalletOperationReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	amount, currency := toDomainWalletOpReq(req)
	wallet, err := h.service.Deposit(r.Context(), userID, amount, currency)
	if err != nil {
		switch err {
		case walletError.ErrInvalidCurrency, walletError.ErrInvalidAmount:
			utils.SendError(w, "Invalid amount or currency", http.StatusBadRequest)
		default:
			slog.ErrorContext(r.Context(), "deposit failed", "error", err, "user_id", userID)
			utils.SendError(w, "Deposit failed", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(toOperationResponse("Account topped up successfully", wallet))
}

func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserIDFromContext(r.Context())

	var req WalletOperationReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	amount, currency := toDomainWalletOpReq(req)
	wallet, err := h.service.Withdraw(r.Context(), userID, amount, currency)
	if err != nil {
		switch err {
		case walletError.ErrInvalidCurrency, walletError.ErrInvalidAmount, walletError.ErrInsufficientFunds:
			utils.SendError(w, "Insufficient funds or invalid amount", http.StatusBadRequest)
		default:
			slog.ErrorContext(r.Context(), "withdraw failed", "error", err, "user_id", userID)
			utils.SendError(w, "Withdrawal failed", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(toOperationResponse("Withdrawal successful", wallet))
}

func (h *Handler) GetExchangeRates(w http.ResponseWriter, r *http.Request) {
	rates, err := h.service.GetExchangeRates(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "get exchange rates failed", "error", err)
		utils.SendError(w, "Failed to retrieve exchange rates", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ExchangeRateResponse{Rates: rates})
}

func (h *Handler) Exchange(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserIDFromContext(r.Context())

	var req ExchangeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	from, to, amount := toDomainExchangeReq(req)
	result, err := h.service.Exchange(r.Context(), userID, from, to, amount)
	if err != nil {
		switch err {
		case walletError.ErrInvalidCurrency, walletError.ErrInvalidAmount, walletError.ErrInsufficientFunds:
			utils.SendError(w, "Insufficient funds or invalid currencies", http.StatusBadRequest)
		default:
			slog.ErrorContext(r.Context(), "exchange failed", "error", err, "user_id", userID)
			utils.SendError(w, "Exchange failed", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(toExchangeResponse(result))
}