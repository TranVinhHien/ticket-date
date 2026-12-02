# `ticket-date` System Architecture

This directory contains technical architecture documentation for the core flows of the `ticket-date` ticketing system, derived directly from the source code of `order-service`, `inventory-service`, `payment-service`, `event-service`, and `be/common`.

## Architecture Documents

1. [**Order & Inventory Architecture (Saga + Outbox + Idempotency Key)**](./01-order-inventory-architecture.md)
   - Details the end-to-end flow from order creation (`POST /api/v1/orders`), `order_idempotency_keys` deduplication, fetching authoritative ticket prices from `event-service` via gRPC, fast atomic stock deduction on Redis via `inventory-service` gRPC (`DeductStock`), persisting `orders` + `order_items` + `outbox_event` in a single DB transaction (with `RestoreStock` compensation on failure), `OutboxRelayJob` Kafka publishing, `inventory-service` async `OrderCreated` processing with `idempotency_key` + `HOLD` stock, and updating the order status to `RESERVED` / `FAILED`.
2. [**Payment & Third-Party Integration Architecture (SePay + Provider Adapter)**](./02-payment-third-party-architecture.md)
   - Details the `PaymentProvider` Adapter + `Registry` pattern (for adding new gateways with minimal effort), internal gRPC `OrderService.GetOrderByID` lookup, dynamic VietQR generation, fail-closed HMAC-SHA256 webhook verification, `payment_webhook_events` deduplication, atomic status transitions (`amount == transferAmount`, no reactivation of cancelled/expired orders), periodic reconciliation cron (`ReconciliationJob`), and publishing `PaymentSucceeded` to `order-service` via Kafka.

## Diagrams

- [order-inventory-architecture.svg](./diagrams/order-inventory-architecture.svg)
- [payment-architecture.svg](./diagrams/payment-architecture.svg)
