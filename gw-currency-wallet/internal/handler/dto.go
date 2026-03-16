package handler

type UserRegisterReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type UserLoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type WalletOperationReq struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type ExchangeReq struct {
	FromCurrency string  `json:"from_currency"`
	ToCurrency   string  `json:"to_currency"`
	Amount       float64 `json:"amount"`
}

type BalanceResponse struct {
	Balance map[string]float64 `json:"balance"`
}

type ExchangeRateResponse struct {
	Rates map[string]float64 `json:"rates"`
}

type ExchangeSuccessResponse struct {
	Message         string             `json:"message"`
	ExchangedAmount float64            `json:"exchanged_amount"`
	NewBalance      map[string]float64 `json:"new_balance"`
}

type OperationSuccessResponse struct {
	Message    string             `json:"message"`
	NewBalance map[string]float64 `json:"new_balance"`
}

type RegisterResponse struct {
	Message string `json:"message"`
	UserID  string `json:"user_id"`
}

type LoginResponse struct {
	Token string `json:"token"`
}