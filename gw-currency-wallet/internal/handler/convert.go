package handler

import (
	services "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/service"
)

func toDomainRegisterReq(req UserRegisterReq) (login, email, password string) {
	return req.Username, req.Email, req.Password
}

func toDomainLoginReq(req UserLoginReq) (login, password string) {
	return req.Username, req.Password
}

func toDomainWalletOpReq(req WalletOperationReq) (amount float64, currency string) {
	return req.Amount, req.Currency
}

func toDomainExchangeReq(req ExchangeReq) (from, to string, amount float64) {
	return req.FromCurrency, req.ToCurrency, req.Amount
}

func toBalanceResponse(wallet services.Wallet) BalanceResponse {
	return BalanceResponse{Balance: wallet.ToMap()}
}

func toExchangeResponse(result services.ExchangeResult) ExchangeSuccessResponse {
	return ExchangeSuccessResponse{
		Message:         "Exchange successful",
		ExchangedAmount: result.ExchangedAmount,
		NewBalance:      result.NewBalance,
	}
}

func toOperationResponse(message string, wallet services.Wallet) OperationSuccessResponse {
	return OperationSuccessResponse{
		Message:    message,
		NewBalance: wallet.ToMap(),
	}
}