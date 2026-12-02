package cron

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database/db"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/providers"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/repository"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/services"
	"github.com/jackc/pgx/v5"
)

type ReconciliationJob struct {
	interval       time.Duration
	providerCode   string
	repo           repository.PaymentRepository
	registry       *providers.Registry
	webhookService services.WebhookService
}

func NewReconciliationJob(
	interval time.Duration,
	providerCode string,
	repo repository.PaymentRepository,
	registry *providers.Registry,
	webhookService services.WebhookService,
) *ReconciliationJob {
	if interval <= 0 {
		interval = 15 * time.Minute
	}
	return &ReconciliationJob{
		interval:       interval,
		providerCode:   providerCode,
		repo:           repo,
		registry:       registry,
		webhookService: webhookService,
	}
}

func (j *ReconciliationJob) Name() string {
	return "payment_reconciliation_" + j.providerCode
}

func (j *ReconciliationJob) Interval() time.Duration {
	return j.interval
}

func (j *ReconciliationJob) Run(ctx context.Context) error {
	if j.registry == nil || j.webhookService == nil {
		return nil
	}

	adapter, err := j.registry.Get(j.providerCode)
	if err != nil {
		return err
	}

	provider, err := j.repo.Queries().GetPaymentProviderByCode(ctx, adapter.Code())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	if !provider.IsActive {
		return nil
	}

	var cursor string
	curRow, err := j.repo.Queries().GetReconciliationCursor(ctx, provider.ID)
	if err == nil {
		cursor = curRow.LastSinceID
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	from := time.Now().Add(-24 * time.Hour)
	txs, nextCursor, err := adapter.Reconcile(ctx, cursor, &from)
	if err != nil {
		return err
	}

	for _, tx := range txs {
		if !tx.IsInbound || tx.APITransactionID == "" {
			continue
		}
		affected, insErr := j.repo.Queries().InsertProcessedReconciliationTxIgnoreConflict(ctx, db.InsertProcessedReconciliationTxIgnoreConflictParams{
			ProviderID:       provider.ID,
			ApiTransactionID: tx.APITransactionID,
		})
		if insErr != nil {
			log.Printf("[Reconciliation] Insert processed tx failed provider=%s api_tx_id=%s: %v",
				provider.Code, tx.APITransactionID, insErr)
			continue
		}
		if affected == 0 {
			continue
		}

		accepted, _, reason, confErr := j.webhookService.ConfirmInboundTransfer(
			ctx,
			provider,
			tx.PaymentCode,
			tx.APITransactionID,
			tx.ReferenceNumber,
			tx.Amount,
			tx.OccurredAt,
		)
		if confErr != nil {
			log.Printf("[Reconciliation] Confirm failed provider=%s api_tx_id=%s: %v",
				provider.Code, tx.APITransactionID, confErr)
			continue
		}
		log.Printf("[Reconciliation] Processed provider=%s api_tx_id=%s payment_code=%s accepted=%v reason=%q",
			provider.Code, tx.APITransactionID, tx.PaymentCode, accepted, reason)
	}

	if nextCursor != "" && nextCursor != cursor {
		if err := j.repo.Queries().UpsertReconciliationCursor(ctx, db.UpsertReconciliationCursorParams{
			ProviderID:  provider.ID,
			LastSinceID: nextCursor,
		}); err != nil {
			return err
		}
	}

	return nil
}
