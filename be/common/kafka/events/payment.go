package events

import (
	"time"

	"github.com/google/uuid"
)

const (
	TopicPaymentEvents = "payment.events"
)

// PaymentSucceededPayload is published by payment-service when a payment is confirmed.
type PaymentSucceededPayload struct {
	PaymentTransactionID uuid.UUID `json:"payment_transaction_id"`
	OrderID              uuid.UUID `json:"order_id"`
	UserID               uuid.UUID `json:"user_id"`
	ProviderCode         string    `json:"provider_code"`
	PaymentCode          string    `json:"payment_code"`
	Amount               int64     `json:"amount"`
	Currency             string    `json:"currency"`
	ReferenceCode        string    `json:"reference_code,omitempty"`
	PaidAt               time.Time `json:"paid_at"`
}
