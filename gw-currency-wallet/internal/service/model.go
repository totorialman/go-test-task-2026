package service

import "github.com/satori/uuid"

type User struct {
	ID           uuid.UUID
	Login        string
	Email        string
	PasswordHash []byte
}

type Wallet struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	USDBalance float64
	RUBBalance float64
	EURBalance float64
}

type ExchangeResult struct {
	ExchangedAmount float64
	NewBalance      map[string]float64
}

func (w *Wallet) GetBalance(currency string) (float64, bool) {
	switch currency {
	case "USD":
		return w.USDBalance, true
	case "RUB":
		return w.RUBBalance, true
	case "EUR":
		return w.EURBalance, true
	default:
		return 0, false
	}
}

func (w *Wallet) SetBalance(currency string, amount float64) bool {
	switch currency {
	case "USD":
		w.USDBalance = amount
	case "RUB":
		w.RUBBalance = amount
	case "EUR":
		w.EURBalance = amount
	default:
		return false
	}
	return true
}

func (w *Wallet) ToMap() map[string]float64 {
	return map[string]float64{
		"USD": w.USDBalance,
		"RUB": w.RUBBalance,
		"EUR": w.EURBalance,
	}
}