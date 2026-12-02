package dto

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	PaymentStatusNotStarted = "NOT_STARTED"
	PaymentStatusExecuting  = "EXECUTING"
	PaymentStatusSuccess    = "SUCCESS"
	PaymentStatusFailed     = "FAILED"
)

var (
	ErrInvalidUserID           = errors.New("invalid user id")
	ErrInvalidOrderID          = errors.New("invalid order id")
	ErrInvalidProviderID       = errors.New("invalid provider id")
	ErrInvalidAmount           = errors.New("amount must be greater than 0")
	ErrInvalidIdempotencyKey   = errors.New("idempotency_key is required")
	ErrProviderInactive        = errors.New("payment provider is not active")
	ErrPaymentNotFound         = errors.New("payment transaction not found")
	ErrPaymentAlreadyExists    = errors.New("payment transaction already exists for this order")
	ErrPaymentForbidden        = errors.New("you do not have permission to access this payment transaction")
	ErrOrderNotFound           = errors.New("order not found")
	ErrOrderNotPayable         = errors.New("order is not in a payable state")
	ErrOrderExpired            = errors.New("order has expired")
	ErrOrderServiceUnavailable = errors.New("order service is unavailable")
)

type CreatePaymentTransactionRequest struct {
	OrderID        uuid.UUID `json:"order_id" binding:"required"`
	ProviderID     uuid.UUID `json:"provider_id" binding:"required"`
	IdempotencyKey string    `json:"idempotency_key"`
}

type PaymentTransactionResponse struct {
	ID                    uuid.UUID  `json:"id"`
	OrderID               uuid.UUID  `json:"order_id"`
	UserID                uuid.UUID  `json:"user_id"`
	ProviderID            uuid.UUID  `json:"provider_id"`
	Amount                int64      `json:"amount"`
	Currency              string     `json:"currency"`
	Status                string     `json:"status"`
	PaymentCode           *string    `json:"payment_code,omitempty"`
	ProviderTransactionID *string    `json:"provider_transaction_id,omitempty"`
	CheckoutURL           *string    `json:"checkout_url,omitempty"`
	ReferenceCode         *string    `json:"reference_code,omitempty"`
	PaidAmount            int64      `json:"paid_amount"`
	PaidAt                *time.Time `json:"paid_at,omitempty"`
	ExpiredAt             *time.Time `json:"expired_at,omitempty"`
	IdempotencyKey        string     `json:"idempotency_key"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}
