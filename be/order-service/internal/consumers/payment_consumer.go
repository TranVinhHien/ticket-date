package consumers

import (
	"context"
	"fmt"
	"log"

	commonKafka "github.com/TranVinhHien/ticket-date/be/common/kafka"
	"github.com/TranVinhHien/ticket-date/be/common/kafka/events"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/services"
)

// RegisterPaymentEventHandlers registers payment-related Kafka event handlers on the shared consumer.
func RegisterPaymentEventHandlers(consumer commonKafka.Consumer, orderService services.OrderService) {
	if consumer == nil || orderService == nil {
		return
	}
	consumer.RegisterHandler(events.TopicPaymentEvents, NewPaymentSucceededHandler(orderService))
}

// NewPaymentSucceededHandler processes PaymentSucceeded events from payment-service.
func NewPaymentSucceededHandler(orderService services.OrderService) commonKafka.HandlerFunc {
	return func(ctx context.Context, env *commonKafka.EventEnvelope) error {
		payload, err := commonKafka.DecodeData[events.PaymentSucceededPayload](env)
		if err != nil {
			return fmt.Errorf("decode PaymentSucceeded payload: %w", err)
		}

		log.Printf("[PaymentConsumer] Processing %s event_id=%s order_id=%s",
			events.TopicPaymentEvents, env.EventID, payload.OrderID)

		if err := orderService.HandlePaymentSucceeded(ctx, env.EventID, payload); err != nil {
			return fmt.Errorf("handle %s order_id=%s: %w", events.TopicPaymentEvents, payload.OrderID, err)
		}

		return nil
	}
}
