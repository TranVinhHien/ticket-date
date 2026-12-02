package providers

import (
	"context"
	"errors"
	"net/http"
	"time"
)

var (
	ErrProviderNotRegistered = errors.New("payment provider adapter is not registered")
	ErrWebhookUnauthorized   = errors.New("webhook authentication failed")
	ErrWebhookInvalidPayload = errors.New("invalid webhook payload")
)

// CreatePaymentInput contains the normalized order data passed to any payment provider.
type CreatePaymentInput struct {
	OrderID     string
	PaymentCode string
	Amount      int64
	Currency    string
	Description string
	ExpiredAt   *time.Time
}

// CreatePaymentOutput contains the normalized checkout result returned by a payment provider.
type CreatePaymentOutput struct {
	ProviderTransactionID *string
	CheckoutURL           string
	Metadata              map[string]string
}

// WebhookEvent represents a normalized inbound payment notification from any provider.
type WebhookEvent struct {
	ProviderEventID       string
	EventType             string
	IsInbound             bool
	PaymentCode           string
	SubAccount            string
	MaskedAccount         string
	Amount                int64
	ReferenceCode         string
	ProviderTransactionID string
	OccurredAt            time.Time
	RawPayload            []byte
}

// ReconcileTransaction represents a normalized transaction fetched from a provider's API.
type ReconcileTransaction struct {
	APITransactionID string
	IsInbound        bool
	PaymentCode      string
	SubAccount       string
	MaskedAccount    string
	Amount           int64
	ReferenceNumber  string
	OccurredAt       time.Time
}

// PaymentProvider defines the standard contract that every payment provider adapter must implement.
// Adding a new provider in the future only requires implementing this interface and registering it in NewDefaultRegistry.
type PaymentProvider interface {
	// Code returns the unique provider code matching payment_providers.code (e.g. "sepay", "vnpay", "momo").
	Code() string

	// CreatePayment generates the checkout URL or VietQR image URL for an order.
	CreatePayment(ctx context.Context, input CreatePaymentInput) (*CreatePaymentOutput, error)

	// ParseAndVerifyWebhook authenticates the raw HTTP webhook request and normalizes it.
	ParseAndVerifyWebhook(headers http.Header, rawBody []byte) (*WebhookEvent, error)

	// BuildWebhookResponse builds the provider-specific HTTP status code and JSON body.
	BuildWebhookResponse(accepted bool, reason string) (statusCode int, body any)

	// Reconcile fetches new transactions since cursor (optional for providers that do not support pull reconciliation).
	Reconcile(ctx context.Context, sinceID string, from *time.Time) (txs []ReconcileTransaction, nextCursor string, err error)
}
