package cron

import (
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/providers"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/repository"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/services"
)

// NewConfiguredManager builds a cron Manager and registers all payment-service cron jobs.
func NewConfiguredManager(
	cfg config.CronConfig,
	repo repository.PaymentRepository,
	registry *providers.Registry,
	webhookService services.WebhookService,
) (*Manager, error) {
	manager := NewManager()

	if cfg.Reconciliation.Enabled {
		if err := manager.Register(NewReconciliationJob(
			cfg.Reconciliation.Interval,
			"sepay",
			repo,
			registry,
			webhookService,
		)); err != nil {
			return nil, err
		}
	}

	return manager, nil
}
