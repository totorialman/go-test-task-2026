package models

import (
	"time"
)

type LargeTransferNotification struct {
	ID              string    `json:"id" bson:"event_id"` 
	UserID          string    `json:"user_id" bson:"user_id"`
	FromCurrency    string    `json:"from_currency" bson:"from_currency"`
	ToCurrency      string    `json:"to_currency" bson:"to_currency"`
	Amount          float64   `json:"amount" bson:"amount"`
	ExchangedAmount float64   `json:"exchanged_amount" bson:"exchanged_amount"`
	Rate            float64   `json:"rate" bson:"rate"`
	Timestamp       time.Time `json:"timestamp" bson:"timestamp"`
	EventType       string    `json:"event_type" bson:"event_type"`
	Threshold       float64   `json:"threshold" bson:"threshold"`
	ProcessedAt     time.Time `json:"processed_at" bson:"processed_at"`
	Status          string    `json:"status" bson:"status"`
}

func NewLargeTransferNotification() *LargeTransferNotification {
	return &LargeTransferNotification{
		Status:      "pending",
		ProcessedAt: time.Now().UTC(),
	}
}

func (n *LargeTransferNotification) MarkAsProcessed() {
	n.Status = "processed"
	n.ProcessedAt = time.Now().UTC()
}

func (n *LargeTransferNotification) MarkAsFailed() {
	n.Status = "failed"
	n.ProcessedAt = time.Now().UTC()
}
