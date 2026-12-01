package cron

import (
	commonKafka "github.com/TranVinhHien/ticket-date/be/common/kafka"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/repository"
)

// NewConfiguredManager builds a cron Manager and registers all payment-service cron jobs.
// Add new Job registrations here as new background jobs are introduced.
func NewConfiguredManager(
	_ config.CronConfig,
	_ repository.PaymentRepository,
	_ commonKafka.Producer,
) (*Manager, error) {
	manager := NewManager()
	return manager, nil
}
