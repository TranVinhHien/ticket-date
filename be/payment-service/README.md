# Payment Service

`payment-service` handles payment transaction initialization, checkout/VietQR URL generation, inbound webhook verification and processing (default provider: **SePay**), periodic reconciliation, and publishing payment confirmation events to `order-service` via Kafka.

---

## 1. Architecture & End-to-End Payment Flow

![Overall Architecture](./docs/payment-architecture.svg)

<details>
<summary>Mermaid Source (for GitHub / Mermaid-enabled viewers)</summary>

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

## 2. Multi-Provider Design (Provider Adapter Pattern)

All provider-specific logic is isolated from core business logic through the `PaymentProvider` interface (`internal/providers/provider.go`) and `Registry` (`internal/providers/registry.go`):

- **`PaymentProvider` interface**: Standardizes 5 operations for every payment gateway:
  - `Code()`: Unique identifier matching `payment_providers.code` (e.g., `sepay`, `vnpay`, `momo`).
  - `CreatePayment(...)`: Generates a checkout URL or dynamic VietQR image URL.
  - `ParseAndVerifyWebhook(headers, rawBody)`: Authenticates the raw HTTP payload and normalizes it into a common `WebhookEvent`.
  - `BuildWebhookResponse(accepted, reason)`: Builds the provider-specific HTTP status code and JSON body (SePay: `200 {"success": true/false}`).
  - `Reconcile(...)`: Pulls missed transactions from the provider's API (when supported).
- **`NewDefaultRegistry(cfg)`** (`internal/providers/registry.go`): Single centralized registration point.

### Adding a New Payment Provider
1. Create a new adapter file under `internal/providers/` (e.g., `vnpay.go`) implementing `PaymentProvider`.
2. Register it in `NewDefaultRegistry` (`internal/providers/registry.go`) with `reg.Register(NewVNPayProvider(...))`.
3. Add the provider's YAML configuration in `app.development.yaml` / `app.example.yaml` and insert its row in the `payment_providers` table.

No changes are required in `PaymentTransactionService`, `WebhookService`, `WebhookHandler`, or the database schema.

---

## 3. Business & Security Rules

1. **Authoritative Order Lookup via Internal gRPC**: `CreatePaymentTransaction` accepts only `order_id`, `provider_id`, and `idempotency_key` from the client. Amount, currency, ownership (`user_id`), status (`RESERVED`), and expiration (`expires_at`) are fetched from `order-service` via `OrderService.GetOrderByID`.
2. **Exact Amount Matching (`amount == transferAmount`)**: A payment transitions to `SUCCESS` only when the transferred amount matches `payment_transactions.amount` exactly.
3. **No Reactivation of Cancelled/Expired Orders**: Transfers arriving after `expired_at` or when the transaction is no longer `NOT_STARTED`/`EXECUTING` are recorded for manual review/refund and return `200 {"success": false}`.
4. **Fail-Closed Webhook Authentication**: `SePayProvider.ParseAndVerifyWebhook` computes HMAC-SHA256 over `{X-SePay-Timestamp}.{rawBody}` and verifies `X-SePay-Signature` in constant time. An empty `webhook_secret` or timestamp skew exceeding `webhook_max_skew` (default `5m`) rejects all requests (`401`).
5. **Idempotency & Concurrency Safety**:
   - Webhooks are deduplicated by `(provider_id, provider_event_id)` in `payment_webhook_events`; retries/replays return the exact `verdict` stored on first processing.
   - The reconciliation cron (`internal/cron/reconciliation_job.go`) uses `reconciliation_cursors` and `processed_reconciliation_transactions` to deduplicate API v2 UUIDs separately from integer webhook IDs.
   - `payment_transactions` is updated atomically via conditional `UPDATE`, ensuring concurrent deliveries trigger fulfilment/Kafka at most once.
6. **Personal Data Protection**: Application logs record only `event_id`, `payment_code`, `amount`, `status`, and masked account numbers (last 4 digits). Transfer memos (`content`), sender names, signatures, and API keys are never logged.

---

## 4. Configuration (`.yaml` Only)

All configuration is managed via `app.development.yaml` (or `app.example.yaml`). **Do not use `.env` files.**

```yaml
grpc_client:
  order_host: "localhost"
  order_port: 50053

cron:
  enabled: false
  reconciliation:
    enabled: false
    interval: "15m"

sepay:
  env: "sandbox"
  api_base_url: "https://userapi-sandbox.sepay.vn/v2"
  api_key: ""                              # Required only if cron.reconciliation.enabled is true
  webhook_secret: ""                       # Required: HMAC-SHA256 secret matching SePay webhook --secret
  bank_code: ""                            # Required: Receiving bank code (e.g. "ACB", "MB") from `sepay bank-account list`
  account_number: ""                       # Required: Receiving bank account number from `sepay bank-account list`
  pay_code_prefix: "TD"                    # Must match SePay Payment Code structure prefix
  pay_code_random_len: 8                   # Random suffix length (TD + 8 chars = 10 chars)
  vietqr_base_url: "https://vietqr.app/img"
  vietqr_template: "compact"
  bank_memo_prefix: ""                     # Leave empty unless required by bank (e.g. "SEVQR" for personal VietinBank)
  webhook_max_skew: "5m"                   # Max allowed X-SePay-Timestamp drift
```

---

## 5. A-to-Z Local Setup & Testing Guide (SePay Sandbox)

### Step 1: Install & Login to `sepay` CLI
```powershell
npm install -g sepay-cli
sepay login
```

### Step 2: Provision SePay Sandbox Resources
1. Initialize a starter sandbox bank account:
   ```powershell
   sepay sandbox init --yes
   ```
2. List your sandbox bank accounts to get **`BANK`** (`bank_code`), **`ACCOUNT`** (`account_number`), and **`ID`** (`<ba-xid>`):
   ```powershell
   sepay bank-account list
   ```
   Example output:
   ```text
   ID                                    BANK  ACCOUNT     HOLDER     LABEL    CONNECTION  ACCUMULATED  ACTIVE
   01a635d4-ee30-11f1-8895-0afffe87053b  ACB   0000000001  DO MINH C  sandbox  api         0            yes
   ```
   *(Note: This is **your business's receiving bank account**, not the customer's account.)*

3. Ensure your SePay **Test mode** payment code structure matches prefix `TD` + 8 alphanumeric characters (10 chars total):
   ```powershell
   sepay paycode list
   ```
   *(Or configure it in `my.sepay.vn` → **Test mode** → **Công ty → Cấu hình chung → Cấu trúc mã thanh toán**).*

4. Create a local-listen webhook with **HMAC-SHA256** authentication and **payment verification** (`--verify-payment`) enabled:
   ```powershell
   sepay webhook create --listen-only --bank-mode all --event-type in --auth-type hmac --verify-payment --secret "your-hmac-secret"
   ```

5. *(Optional, for testing the reconciliation cron)* Create a sandbox API key (copy it immediately; it is shown in full only once):
   ```powershell
   sepay apikey create --name "payment-service"
   ```

### Step 3: Update `app.development.yaml`
Fill `bank_code`, `account_number` (from Step 2.2), `webhook_secret` (from Step 2.4), and optionally `api_key` (from Step 2.5) in `be/payment-service/app.development.yaml`.

### Step 4: Start Services & Local Webhook Forwarding
1. Start `order-service` (HTTP `:8083`, gRPC `:50053`) and `payment-service` (HTTP `:8084`).
2. Ensure the `payment_providers` table has an active row for `SEPAY` (e.g., `POST /api/v1/payment-providers` with `{"code": "sepay", "name": "SePay VietQR"}`).
3. In a dedicated terminal, start forwarding sandbox webhooks to your local `payment-service`:
   ```powershell
   sepay webhook listen --forward http://localhost:8084/api/v1/webhooks/sepay
   ```
   Wait until you see `✓ Listening for sandbox events → http://localhost:8084/api/v1/webhooks/sepay`.

### Step 5: Create a Payment & Simulate a Bank Transfer
1. Create a `RESERVED` order in `order-service`, then call `POST /api/v1/payments` with `order_id` and `provider_id`. Note the returned **`payment_code`** (e.g., `TDZ8BY4X6P`) and **`amount`** (e.g., `8000000`).
2. Simulate an inbound bank transfer into your receiving account (`<ba-xid>` from Step 2.2):
   ```powershell
   sepay sandbox simulate payment_in --bank-account 01a635d4-ee30-11f1-8895-0afffe87053b --amount 8000000 --code TDZ8BY4X6P
   ```
3. Verify the result:
   - `sepay webhook listen` prints HTTP `200` and `{"success": true}`.
   - `payment_transactions.status` becomes `SUCCESS`; `orders.status` becomes `PAID`.
   - To inspect or replay deliveries:
     ```powershell
     sepay webhook logs --since 1h
     sepay webhook replay <transaction-xid> --webhook <webhook-xid>
     ```

### Step 6: Run Automated Unit Tests
```powershell
cd be/payment-service
go test ./internal/providers/... ./internal/services/... ./internal/cron/...
go build ./...
```

---

## 6. Production Go-Live Checklist
1. Link your real receiving bank account on `my.sepay.vn`.
2. Recreate the exact payment code structure (`TD` + 8 alphanumeric chars) in Production (**Công ty → Cấu hình chung → Cấu trúc mã thanh toán**).
3. Deploy `payment-service` behind a public **HTTPS** endpoint.
4. Create the Production webhook on `my.sepay.vn` pointing to `https://<your-domain>/api/v1/webhooks/sepay` with **Tiền vào**, **Dùng để xác thực thanh toán** enabled, **HMAC-SHA256** authentication, and code filters turned **off** (so transfers with typos are still captured for review).
5. Generate a Production API key in `my.sepay.vn` (**Cài đặt công ty → API Keys**) and enable `cron.reconciliation` in your production YAML config.
6. Enable **Tự động gửi lại khi server trả lỗi** and **Bật cảnh báo khi webhook gặp lỗi liên tiếp** on `my.sepay.vn`, then verify with one small real transfer end-to-end.
