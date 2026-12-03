package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	commonKafka "github.com/TranVinhHien/ticket-date/be/common/kafka"
	"github.com/TranVinhHien/ticket-date/be/common/kafka/events"
	commonlogger "github.com/TranVinhHien/ticket-date/be/common/logger"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database/db"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers/dto"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/logging"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/providers"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type WebhookService interface {
	ProcessWebhook(ctx context.Context, providerCode string, headers http.Header, rawBody []byte) (int, any, error)
	ConfirmInboundTransfer(ctx context.Context, provider db.PaymentProvider, paymentCode string, providerTxID string, refCode string, amount int64, paidAt time.Time) (accepted bool, txID *uuid.UUID, reason string, err error)
	SetEventBroker(broker PaymentEventBroker)
}

type webhookService struct {
	repo          repository.PaymentRepository
	registry      *providers.Registry
	kafkaProducer commonKafka.Producer
	eventBroker   PaymentEventBroker
}

func (s *webhookService) SetEventBroker(broker PaymentEventBroker) {
	s.eventBroker = broker
}

func NewWebhookService(
	repo repository.PaymentRepository,
	registry *providers.Registry,
	kafkaProducer commonKafka.Producer,
) WebhookService {
	return &webhookService{
		repo:          repo,
		registry:      registry,
		kafkaProducer: kafkaProducer,
	}
}

func (s *webhookService) ProcessWebhook(
	ctx context.Context,
	providerCode string,
	headers http.Header,
	rawBody []byte,
) (int, any, error) {
	if s.registry == nil {
		return http.StatusInternalServerError, map[string]string{"error": "provider registry unavailable"}, providers.ErrProviderNotRegistered
	}

	adapter, err := s.registry.Get(providerCode)
	if err != nil {
		return http.StatusNotFound, map[string]string{"error": "unknown payment provider"}, err
	}

	event, err := adapter.ParseAndVerifyWebhook(headers, rawBody)
	if err != nil {
		if errors.Is(err, providers.ErrWebhookUnauthorized) {
			return http.StatusUnauthorized, map[string]string{"error": "unauthorized"}, err
		}
		return http.StatusBadRequest, map[string]string{"error": "invalid payload"}, err
	}

	provider, err := s.repo.Queries().GetPaymentProviderByCode(ctx, adapter.Code())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return http.StatusNotFound, map[string]string{"error": "provider not configured"}, err
		}
		return http.StatusInternalServerError, map[string]string{"error": "internal error"}, err
	}

	// Store raw payload & dedupe by (provider_id, provider_event_id) BEFORE processing
	eventID := event.ProviderEventID
	inserted, err := s.repo.Queries().InsertWebhookEventIgnoreConflict(ctx, db.InsertWebhookEventIgnoreConflictParams{
		ProviderID:      provider.ID,
		ProviderEventID: &eventID,
		EventType:       event.EventType,
		Payload:         event.RawPayload,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Duplicate event: replay the exact verdict stored on the first delivery
			existing, getErr := s.repo.Queries().GetWebhookEventByProviderEventID(ctx, db.GetWebhookEventByProviderEventIDParams{
				ProviderID:      provider.ID,
				ProviderEventID: &eventID,
			})
			if getErr != nil {
				return http.StatusInternalServerError, map[string]string{"error": "internal error"}, getErr
			}
			verdict := false
			if existing.Verdict != nil {
				verdict = *existing.Verdict
			}
			reason := ""
			if existing.ErrorReason != nil {
				reason = *existing.ErrorReason
			}
			statusCode, body := adapter.BuildWebhookResponse(verdict, reason)
			return statusCode, body, nil
		}
		// DB error before storing event -> 5xx so SePay retries
		return http.StatusInternalServerError, map[string]string{"error": "internal error"}, err
	}

	// Safe audit log (no memo/content, no holder name, masked account only)
	logging.L().Audit(ctx, commonlogger.AuditLogParams{
		ActorID:    provider.Code,
		Action:     "WEBHOOK_RECEIVED",
		Resource:   "payment_webhook",
		ResourceID: event.ProviderEventID,
		Outcome:    "RECEIVED",
		Message:    "Payment webhook received",
		Metadata: commonlogger.Fields{
			"provider":     provider.Code,
			"payment_code": event.PaymentCode,
			"amount":       event.Amount,
			"account":      event.MaskedAccount,
			"inbound":      event.IsInbound,
		},
	})

	var (
		accepted bool
		txID     *uuid.UUID
		reason   string
	)

	if !event.IsInbound {
		reason = "ignored non-inbound transfer"
	} else {
		accepted, txID, reason, err = s.ConfirmInboundTransfer(
			ctx,
			provider,
			event.PaymentCode,
			event.ProviderTransactionID,
			event.ReferenceCode,
			event.Amount,
			event.OccurredAt,
		)
		if err != nil {
			// Transient error after insert: mark FAILED or keep pending, return 5xx if DB failure
			errStr := err.Error()
			f := false
			_, _ = s.repo.Queries().UpdateWebhookEventVerdict(ctx, db.UpdateWebhookEventVerdictParams{
				ID:                   inserted.ID,
				PaymentTransactionID: txID,
				ProcessingStatus:     "FAILED",
				Verdict:              &f,
				ErrorReason:          &errStr,
			})
			return http.StatusInternalServerError, map[string]string{"error": "internal error"}, err
		}
	}

	var reasonPtr *string
	if reason != "" {
		reasonPtr = &reason
	}
	_, _ = s.repo.Queries().UpdateWebhookEventVerdict(ctx, db.UpdateWebhookEventVerdictParams{
		ID:                   inserted.ID,
		PaymentTransactionID: txID,
		ProcessingStatus:     "PROCESSED",
		Verdict:              &accepted,
		ErrorReason:          reasonPtr,
	})

	statusCode, body := adapter.BuildWebhookResponse(accepted, reason)
	return statusCode, body, nil
}

// ConfirmInboundTransfer atomically transitions a matching payment transaction to SUCCESS
// when amount == transferAmount and the transaction is not cancelled or expired.
func (s *webhookService) ConfirmInboundTransfer(
	ctx context.Context,
	provider db.PaymentProvider,
	paymentCode string,
	providerTxID string,
	refCode string,
	amount int64,
	paidAt time.Time,
) (bool, *uuid.UUID, string, error) {
	code := strings.TrimSpace(paymentCode)
	if code == "" {
		return false, nil, "empty payment code", nil
	}
	if amount <= 0 {
		return false, nil, "invalid transfer amount", nil
	}

	var provTxPtr *string
	if strings.TrimSpace(providerTxID) != "" {
		v := strings.TrimSpace(providerTxID)
		provTxPtr = &v
	}
	var refPtr *string
	if strings.TrimSpace(refCode) != "" {
		v := strings.TrimSpace(refCode)
		refPtr = &v
	}
	if paidAt.IsZero() {
		paidAt = time.Now().UTC()
	}

	updated, err := s.repo.Queries().MarkPaymentTransactionSuccessAtomic(ctx, db.MarkPaymentTransactionSuccessAtomicParams{
		PaymentCode:           code,
		ProviderTransactionID: provTxPtr,
		ReferenceCode:         refPtr,
		PaidAmount:            amount,
		PaidAt:                &paidAt,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Inspect why it didn't match for auditability (never reopen cancelled/expired or mismatch amount)
			existing, lookupErr := s.repo.Queries().GetPaymentTransactionByPaymentCode(ctx, code)
			if lookupErr != nil {
				if errors.Is(lookupErr, pgx.ErrNoRows) {
					return false, nil, "unmatched payment code", nil
				}
				return false, nil, "", lookupErr
			}
			if existing.Status == dto.PaymentStatusSuccess {
				return false, &existing.ID, "order already paid", nil
			}
			if existing.Status == dto.PaymentStatusFailed || (existing.ExpiredAt != nil && !existing.ExpiredAt.After(time.Now())) {
				return false, &existing.ID, "payment cancelled or expired", nil
			}
			if existing.Amount != amount {
				return false, &existing.ID, fmt.Sprintf("amount mismatch: expected=%d got=%d", existing.Amount, amount), nil
			}
			return false, &existing.ID, "not in payable state", nil
		}
		return false, nil, "", err
	}

	// Publish PaymentSucceeded event to Kafka so order-service marks the order PAID
	if s.kafkaProducer != nil {
		env, envErr := commonKafka.NewEnvelope(
			events.TopicPaymentEvents,
			"payment-service",
			updated.OrderID.String(),
			events.PaymentSucceededPayload{
				PaymentTransactionID: updated.ID,
				OrderID:              updated.OrderID,
				UserID:               updated.UserID,
				ProviderCode:         provider.Code,
				PaymentCode:          code,
				Amount:               updated.Amount,
				Currency:             strings.TrimSpace(updated.Currency),
				ReferenceCode:        refCode,
				PaidAt:               paidAt,
			},
		)
		if envErr == nil {
			if pubErr := s.kafkaProducer.Publish(context.Background(), events.TopicPaymentEvents, updated.OrderID.String(), env); pubErr != nil {
				logging.L().Warn(ctx, "Failed to publish PaymentSucceeded event", commonlogger.Fields{
					"order_id": updated.OrderID.String(),
					"error":    pubErr.Error(),
				})
			} else {
				logging.L().BusinessEvent(ctx, "PAYMENT_SUCCEEDED", "Payment confirmed and event published", commonlogger.Fields{
					"order_id":     updated.OrderID.String(),
					"payment_code": code,
					"amount":       updated.Amount,
					"provider":     provider.Code,
				})
			}
		}
	}

	// Publish realtime payment event via Redis Pub/Sub for SSE clients
	if s.eventBroker != nil {
		if pubErr := s.eventBroker.Publish(ctx, PaymentStatusEvent{
			Event:                "payment.succeeded",
			PaymentTransactionID: updated.ID,
			OrderID:              updated.OrderID,
			UserID:               updated.UserID,
			Status:               dto.PaymentStatusSuccess,
			PaymentCode:          code,
			ReferenceCode:        refCode,
			PaidAmount:           amount,
			PaidAt:               &paidAt,
		}); pubErr != nil {
			logging.L().Warn(ctx, "Failed to publish realtime payment event", commonlogger.Fields{
				"order_id": updated.OrderID.String(),
				"error":    pubErr.Error(),
			})
		}
	}

	return true, &updated.ID, "", nil
}
