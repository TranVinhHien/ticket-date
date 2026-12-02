# Payment & Third-Party Integration Architecture (`payment-service`)

This document describes the architecture for payment processing and third-party gateway integration (default: **SePay Webhooks + VietQR + API v2 Reconciliation**) using a **Provider Adapter + Registry** pattern, enabling new gateways (VNPay, MoMo, ZaloPay, etc.) to be added without modifying core service logic.

---

## 1. Overall Sequence Diagram

![Payment & Third-Party Integration Architecture](./diagrams/payment-architecture.svg)

<details>
<summary>Mermaid Source</summary>

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant PaymentAPI as payment-service (HTTP)
    participant OrderGRPC as order-service (gRPC)
    participant SePayAdapter as SePayProvider (Adapter)
    participant DB as PostgreSQL (payment)
    participant SePay as SePay Server
    participant Kafka as Kafka (payment.events)

    User->>PaymentAPI: POST /api/v1/payments (order_id, provider_id, idempotency_key)
    PaymentAPI->>OrderGRPC: GetOrderByID(order_id)
    OrderGRPC-->>PaymentAPI: Full Order (user_id, total_amount, status, expires_at, items...)
    PaymentAPI->>PaymentAPI: Validate owner, status == RESERVED, not expired
    PaymentAPI->>SePayAdapter: CreatePayment(payment_code, total_amount)
    SePayAdapter-->>PaymentAPI: VietQR URL
    PaymentAPI->>DB: INSERT payment_transactions (status=EXECUTING, payment_code, amount)
    PaymentAPI-->>User: 201 Created (checkout_url = VietQR URL, payment_code)

    User->>SePay: Bank transfer via VietQR (memo contains payment_code)
    SePay->>PaymentAPI: POST /api/v1/webhooks/sepay (rawBody + X-SePay-Signature)
    PaymentAPI->>SePayAdapter: ParseAndVerifyWebhook(headers, rawBody)
    PaymentAPI->>DB: INSERT payment_webhook_events ON CONFLICT DO NOTHING
    alt Duplicate event (retry / replay)
        PaymentAPI-->>SePay: 200 {"success": <previous_verdict>}
    else New event
        PaymentAPI->>DB: UPDATE payment_transactions SET status='SUCCESS' WHERE payment_code=? AND status IN ('NOT_STARTED','EXECUTING') AND amount=? AND (expired_at IS NULL OR expired_at > NOW())
        alt RowsAffected == 1
            PaymentAPI->>Kafka: Publish PaymentSucceeded
            PaymentAPI-->>SePay: 200 {"success": true}
        else Wrong amount / expired / not found
            PaymentAPI-->>SePay: 200 {"success": false}
        end
    end
```

</details>

---

## 2. Multi-Provider Design (Provider Adapter + Registry)

All gateway-specific logic is decoupled from core services via `internal/providers/`:

- **`PaymentProvider` interface** ([provider.go](file:///c:/Users/ADMIN/project/ticket-date/be/payment-service/internal/providers/provider.go)):
  1. `Code() string`: Unique identifier matching `payment_providers.code` (e.g., `"sepay"`).
  2. `CreatePayment(ctx, CreatePaymentInput) (*CreatePaymentOutput, error)`: Generates a checkout URL or dynamic VietQR image URL.
  3. `ParseAndVerifyWebhook(headers, rawBody) (*WebhookEvent, error)`: Authenticates the raw HTTP payload and normalizes it into a common `WebhookEvent`.
  4. `BuildWebhookResponse(accepted, reason) (statusCode, body)`: Builds the provider-specific HTTP response (SePay: `200 {"success": true/false}`).
  5. `Reconcile(ctx, sinceID, from) ([]ReconcileTransaction, nextCursor, error)`: Pulls missed transactions from the provider's API.
- **`Registry` & `NewDefaultRegistry`** ([registry.go](file:///c:/Users/ADMIN/project/ticket-date/be/payment-service/internal/providers/registry.go)):
  - Serves as the **single centralized registration point**. Adding a new provider requires implementing `PaymentProvider` in a new file and adding one `reg.Register(...)` line in `NewDefaultRegistry`.

---

## 3. Component & Flow Details

### A. Payment Initialization & Internal gRPC Order Lookup
- **Endpoint**: `POST /api/v1/payments` ([payment_transaction.go](file:///c:/Users/ADMIN/project/ticket-date/be/payment-service/internal/handlers/payment_transaction.go)) → `PaymentTransactionService.CreatePaymentTransaction` ([payment_transaction_service.go](file:///c:/Users/ADMIN/project/ticket-date/be/payment-service/internal/services/payment_transaction_service.go)).
- **Zero Client Trust for Amounts**: `CreatePaymentTransactionRequest` accepts only `order_id`, `provider_id`, and `idempotency_key`.
- **gRPC `OrderService.GetOrderByID`** ([order_service.proto](file:///c:/Users/ADMIN/project/ticket-date/be/common/grpc/proto/order/order_service.proto), [grpc_order_handler.go](file:///c:/Users/ADMIN/project/ticket-date/be/order-service/internal/handlers/grpc_order_handler.go)):
  - Returns the full `Order` and its `OrderItem`s.
  - `payment-service` validates `order.UserId == userID`, `order.Status == "RESERVED"`, `order.ExpiresAt` is in the future, and `order.TotalAmount > 0`.
- **`payment_code` & VietQR Generation**:
  - Allocates a short, unique `payment_code` matching SePay's payment code structure (`pay_code_prefix` + `pay_code_random_len` alphanumeric chars, default `TD` + 8 = 10 chars), retrying on `UNIQUE` collisions.
  - Calls `SePayProvider.CreatePayment` to build the VietQR URL (`https://vietqr.app/img?acc=...&bank=...&amount=...&des=...&template=compact`) and persists `payment_transactions` with `status = 'EXECUTING'` and `expired_at = order.ExpiresAt`.

### B. Webhook Ingestion & Deduplication (`ProcessWebhook`)
- **Public Route**: `POST /api/v1/webhooks/:providerCode` is registered **before** `GatewayAuthMiddleware` in [router.go](file:///c:/Users/ADMIN/project/ticket-date/be/payment-service/internal/router/router.go).
- **Fail-Closed Verification** ([sepay.go](file:///c:/Users/ADMIN/project/ticket-date/be/payment-service/internal/providers/sepay.go)):
  - Empty `sepay.webhook_secret` rejects all requests (`401`).
  - Validates `X-SePay-Timestamp` within `webhook_max_skew` (default `5m`).
  - Computes HMAC-SHA256 over `{X-SePay-Timestamp}.{rawBody}` and compares in constant time (`hmac.Equal`) against `X-SePay-Signature`.
- **Webhook Deduplication** ([webhook_service.go](file:///c:/Users/ADMIN/project/ticket-date/be/payment-service/internal/services/webhook_service.go)):
  - Inserts raw payload into `payment_webhook_events` via `INSERT ... ON CONFLICT (provider_id, provider_event_id) DO NOTHING`.
  - Duplicate deliveries (retries/replays) return the exact `verdict` (`200 {"success": <previous_verdict>}`) stored on first processing.

### C. Atomic Payment Confirmation (`ConfirmInboundTransfer`) & Kafka
- Executes `MarkPaymentTransactionSuccessAtomic`:
  ```sql
  UPDATE payment_transactions
  SET status = 'SUCCESS', provider_transaction_id = $2, reference_code = $3, paid_amount = $4, paid_at = $5, updated_at = NOW()
  WHERE LOWER(payment_code) = LOWER($1)
    AND status IN ('NOT_STARTED', 'EXECUTING')
    AND amount = $4
    AND (expired_at IS NULL OR expired_at > NOW())
  ```
- **Business Policies**:
  - Exact amount match (`amount == transferAmount`).
  - Cancelled (`FAILED`) or expired (`expired_at <= NOW()`) payments are never reactivated; they are logged as unmatched and return `200 {"success": false}`.
- **Order Sync via Kafka**: When `RowsAffected == 1`, publishes `PaymentSucceeded` to Kafka topic `payment.events` ([payment.go](file:///c:/Users/ADMIN/project/ticket-date/be/common/kafka/events/payment.go)). `order-service`'s [payment_consumer.go](file:///c:/Users/ADMIN/project/ticket-date/be/order-service/internal/consumers/payment_consumer.go) consumes it and calls `MarkOrderPaid` (`RESERVED -> PAID`).

### D. Periodic Reconciliation (`ReconciliationJob`)
- [reconciliation_job.go](file:///c:/Users/ADMIN/project/ticket-date/be/payment-service/internal/cron/reconciliation_job.go) runs periodically (default `15m` when `cron.enabled` and `cron.reconciliation.enabled` are `true`):
  - Uses `reconciliation_cursors` (`last_since_id`) to pull new transactions from SePay API v2 (`GET /v2/transactions?since_id=...` with `Authorization: Bearer <api_key>`).
  - Uses `processed_reconciliation_transactions` (`provider_id`, `api_transaction_id` UNIQUE) to deduplicate API v2 UUIDs separately from integer webhook IDs.
  - Invokes the same `ConfirmInboundTransfer` transition as webhooks to recover any missed deliveries.
