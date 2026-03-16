package models

import (
	"time"
	"github.com/google/uuid"
)

type LargeTransferNotification struct {
	ID              string    `json:"id" bson:"id"`             
	UserID          string    `json:"user_id" bson:"user_id"`
	FromCurrency    string    `json:"from_currency" bson:"from_currency"`
	ToCurrency      string    `json:"to_currency" bson:"to_currency"`
	Amount          float64   `json:"amount" bson:"amount"`
	ExchangedAmount float64   `json:"exchanged_amount" bson:"exchanged_amount"`
	Rate            float64   `json:"rate" bson:"rate"`
	Timestamp       time.Time `json:"timestamp" bson:"timestamp"`
	EventType       string    `json:"event_type" bson:"event_type"`
	Threshold       float64   `json:"threshold" bson:"threshold"`
}

func NewLargeTransferNotification(userID, from, to string, amount, exchanged, rate float64) LargeTransferNotification {
	return LargeTransferNotification{
		ID:              uuid.New().String(),  
		UserID:          userID,
		FromCurrency:    from,
		ToCurrency:      to,
		Amount:          amount,
		ExchangedAmount: exchanged,
		Rate:            rate,
		Timestamp:       time.Now().UTC(),
		EventType:       "large_transfer",
		Threshold:       30000,
		
	}
}