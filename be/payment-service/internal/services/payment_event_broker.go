package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// PaymentStatusEvent represents a realtime payment status update pushed to clients via SSE.
type PaymentStatusEvent struct {
	Event                string     `json:"event"`
	PaymentTransactionID uuid.UUID  `json:"payment_transaction_id"`
	OrderID              uuid.UUID  `json:"order_id"`
	UserID               uuid.UUID  `json:"user_id"`
	Status               string     `json:"status"`
	PaymentCode          string     `json:"payment_code,omitempty"`
	ReferenceCode        string     `json:"reference_code,omitempty"`
	PaidAmount           int64      `json:"paid_amount,omitempty"`
	PaidAt               *time.Time `json:"paid_at,omitempty"`
}

// PaymentEventBroker publishes and subscribes to per-order payment status events.
type PaymentEventBroker interface {
	Publish(ctx context.Context, evt PaymentStatusEvent) error
	Subscribe(ctx context.Context, orderID uuid.UUID) (<-chan PaymentStatusEvent, func(), error)
}

type redisPaymentEventBroker struct {
	rdb *redis.Client
}

// NewRedisPaymentEventBroker creates a Redis Pub/Sub backed PaymentEventBroker.
func NewRedisPaymentEventBroker(rdb *redis.Client) PaymentEventBroker {
	return &redisPaymentEventBroker{rdb: rdb}
}

func paymentOrderChannel(orderID uuid.UUID) string {
	return fmt.Sprintf("payment:order:%s:events", orderID.String())
}

func (b *redisPaymentEventBroker) Publish(ctx context.Context, evt PaymentStatusEvent) error {
	if b == nil || b.rdb == nil {
		return nil
	}
	payload, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	return b.rdb.Publish(ctx, paymentOrderChannel(evt.OrderID), payload).Err()
}

func (b *redisPaymentEventBroker) Subscribe(ctx context.Context, orderID uuid.UUID) (<-chan PaymentStatusEvent, func(), error) {
	ch := make(chan PaymentStatusEvent, 8)
	if b == nil || b.rdb == nil {
		close(ch)
		return ch, func() {}, nil
	}

	pubsub := b.rdb.Subscribe(ctx, paymentOrderChannel(orderID))
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		close(ch)
		return nil, func() {}, err
	}

	msgCh := pubsub.Channel()
	go func() {
		defer close(ch)
		defer func() { _ = pubsub.Close() }()

		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgCh:
				if !ok {
					return
				}
				var evt PaymentStatusEvent
				if err := json.Unmarshal([]byte(msg.Payload), &evt); err != nil {
					continue
				}
				select {
				case ch <- evt:
				default:
				}
			}
		}
	}()

	cleanup := func() {
		_ = pubsub.Close()
	}
	return ch, cleanup, nil
}
