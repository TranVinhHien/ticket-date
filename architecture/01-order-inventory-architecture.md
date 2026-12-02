# Order & Inventory Architecture (Saga + Outbox + Idempotency Key)

This document describes the end-to-end architecture from the moment a user submits an order creation request until `inventory-service` reserves (or fails to reserve) stock and updates `order-service`.

---

## 1. Overall Sequence Diagram

![Order & Inventory Architecture](./diagrams/order-inventory-architecture.svg)

<details>
<summary>Mermaid Source</summary>

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant OrderSvc as order-service
    participant OrderDB as PostgreSQL (order)
    participant EventGRPC as event-service (gRPC)
    participant InvSvc as inventory-service
    participant InvStore as Redis / DB (inventory)
    participant Kafka as Kafka

    User->>OrderSvc: POST /api/v1/orders (items, idempotency_key)
    OrderSvc->>OrderDB: AcquireOrderIdempotencyKey (TTL 24h)
    OrderSvc->>EventGRPC: GetTicketTypes(ticket_type_ids)
    EventGRPC-->>OrderSvc: TicketTypeDetail (price, currency, sku)
    OrderSvc->>InvSvc: gRPC DeductStock(items)
    InvSvc->>InvStore: Atomic deduct stock on Redis (sync DB if miss)
    InvSvc-->>OrderSvc: DeductStockResponse (success=true)
    OrderSvc->>OrderDB: Tx: INSERT orders(PENDING) + order_items + outbox_event(status=0)
    alt DB Transaction OK
        OrderSvc-->>User: 201 Created (status=PENDING)
    else DB Transaction Failed
        OrderSvc->>InvSvc: Compensate: RestoreStock + DeleteOrderIdempotencyKey
    end
    OrderSvc->>OrderDB: OutboxRelayJob: ClaimPendingOutboxEvents (SKIP LOCKED, 0 -> 1)
    OrderSvc->>Kafka: Publish order.events (OrderCreated) & MarkOutboxEventSuccess (status=2)
    Kafka-->>InvSvc: Consume order.events (OrderCreated)
    InvSvc->>InvStore: TryAcquireIdempotencyKey ("OrderCreated:" + order_id)
    InvSvc->>InvStore: Tx: HOLD inventory + INSERT outbox_event (reserved / fail)
    InvSvc->>Kafka: OutboxRelayJob: Publish inventory.reserved / reservation_fail
    Kafka-->>OrderSvc: Consume inventory.reserved / inventory.reservation_fail
    OrderSvc->>OrderDB: MarkOrderReserved (PENDING -> RESERVED) / MarkOrderFailed (FAILED)
```

</details>

---

## 2. Step-by-Step Component Breakdown

### Phase 1: Request Validation & `order_idempotency_keys` (`order-service`)
- **Endpoint**: `POST /api/v1/orders` → `orderService.CreateOrder` ([order_service.go](file:///c:/Users/ADMIN/project/ticket-date/be/order-service/internal/services/order_service.go)).
- **Input Validation**: Verifies `userID != uuid.Nil`, `len(req.Items) > 0`, `len(idempotency_key) <= max_idempotency_key_len` (default `64` chars, configured via `order.max_idempotency_key_len` in YAML), and merges duplicate `ticket_type_id` quantities.
- **Idempotency Layer 1 (`order_idempotency_keys`)**:
  - Table `order_idempotency_keys` ([002_add_order_idempotency_keys.sql](file:///c:/Users/ADMIN/project/ticket-date/be/order-service/internal/database/migrations/002_add_order_idempotency_keys.sql)) uses primary key `(user_id, key)` with `expires_at` (default `24h`, configured via `order.idempotency_ttl`).
  - `AcquireOrderIdempotencyKey` ([order.sql](file:///c:/Users/ADMIN/project/ticket-date/be/order-service/internal/database/queries/order.sql)):
    - If absent or expired (`expires_at <= NOW()`) → `INSERT ... ON CONFLICT DO UPDATE` acquires the lock (`acquired = TRUE`).
    - If active (`acquired = FALSE`) → `GetOrderByID` replays the existing order instead of creating a duplicate; if the original request has not committed yet, returns `ErrOrderInProgress`.

### Phase 2: Authoritative Ticket Pricing & Fast Redis Stock Deduction (gRPC)
1. **Fetch Ticket Details from `event-service`**: Calls gRPC `GetTicketTypes` to retrieve authoritative `Price`, `Currency`, `Sku`, and `Name`, computing `totalAmount` strictly server-side.
2. **Deduct Stock via `InventoryService.DeductStock` (gRPC)**:
   - `order-service` sends `DeductItem`s to `inventory-service`.
   - `inventory-service` performs an **atomic deduction on Redis** (`inventory:available:<ticket_type_id>`). On cache miss, `initializeMissingStock` acquires distributed locks, batch-queries PostgreSQL, and populates Redis using `SetIntNX` to prevent cache stampede.
   - Insufficient stock returns gRPC `InsufficientStock` immediately, aborting order creation.

### Phase 3: Local DB Transaction + Transactional Outbox (`order-service`)
Within a **single PostgreSQL transaction** (`s.repo.ExecTx`):
1. `CreateOrder`: Inserts into `orders` with `status = 'PENDING'` and `expires_at = NOW() + order_validity` (default `15m`, configured via `order.order_validity`).
2. `CreateOrderItem`: Inserts line items into `order_items`.
3. `CreateOutboxEvent`: Inserts into `outbox_event` ([001_init_order.sql](file:///c:/Users/ADMIN/project/ticket-date/be/order-service/internal/database/migrations/001_init_order.sql), [003_update_outbox_event.sql](file:///c:/Users/ADMIN/project/ticket-date/be/order-service/internal/database/migrations/003_update_outbox_event.sql)):
   - `aggregate_id = order.ID.String()`
   - `event_type = "order.events"` (`events.TopicOrderEvents`)
   - `payload = JSON(OrderResponse)`
   - `status = 0` (`PENDING`)

**Compensating Transaction on Failure**:
- If the DB transaction fails after `DeductStock` succeeded:
  - `compensateDeductedStock`: Calls gRPC `InventoryService.RestoreStock` (using `context.WithoutCancel` with timeout `order.compensate_ttl`, default `5s`) to restore Redis stock.
  - `releaseIdempotencyKey`: Deletes the row from `order_idempotency_keys` so the user can retry with the same key.

### Phase 4: `OutboxRelayJob` Publishing to Kafka (`order-service`)
- [outbox_relay_job.go](file:///c:/Users/ADMIN/project/ticket-date/be/order-service/internal/cron/outbox_relay_job.go) runs periodically (configured via `cron.outbox_relay.interval`, default `2s` in `app.development.yaml`):
  1. `RecoverStaleSendingOutboxEvents`: Recovers rows stuck in `1 (SENDING)` for more than `120s` (e.g., due to worker crash) back to `0 (PENDING)`, or `3 (FAILED)` after `3` retries.
  2. `ClaimPendingOutboxEvents`: Uses `SELECT ... FOR UPDATE SKIP LOCKED` to claim a batch of `status = 0` rows and mark them `1 (SENDING)` safely across concurrent instances.
  3. Publishes to Kafka topic `order.events` keyed by `aggregate_id` (`order_id`), then calls `MarkOutboxEventSuccess` (`status = 2`). On Kafka errors, `MarkOutboxEventRetryOrFailed` retries up to 3 times before marking `3 (FAILED)`.

### Phase 5: `inventory-service` Processing `OrderCreated` & Replying via Outbox
- Consumer [order_created_consumer.go](file:///c:/Users/ADMIN/project/ticket-date/be/inventory-service/internal/consumers/order_created_consumer.go) consumes `order.events` and invokes `inventoryService.HandleOrderCreated` ([inventory_service.go](file:///c:/Users/ADMIN/project/ticket-date/be/inventory-service/internal/services/inventory_service.go)):
- **Idempotency Layer 2 (`idempotency_key` in `inventory-service`)**:
  - Inside the `inventory-service` DB transaction, calls `TryAcquireIdempotencyKey` with `token = "OrderCreated:" + order_id` (TTL 7 days).
  - On `pgx.ErrNoRows` (duplicate Kafka delivery), skips processing idempotently.
- **Database Stock Hold & Reply Outbox**:
  - Sorts `ticket_type_id`s deterministically before `HoldTicketInventoryStockBatch` to prevent deadlocks.
  - Records `inventory_transactions` (`TransactionType = "HOLD"`) + `inventory_transaction_items`.
  - On success: Inserts `inventory.reserved` (`events.EventInventoryReserved`) into `inventory-service`'s `outbox_event`.
  - On `ErrInsufficientInventory` or final Kafka retry failure: `RecordOrderReservationFailed` inserts `inventory.reservation_fail` (`events.EventInventoryReservationFailed`) into `outbox_event`.
- `inventory-service`'s `OutboxRelayJob` ([outbox_relay_job.go](file:///c:/Users/ADMIN/project/ticket-date/be/inventory-service/internal/cron/outbox_relay_job.go)) relays those events to Kafka.

### Phase 6: `order-service` Finalizing `RESERVED` or `FAILED`
- Consumer [inventory_consumer.go](file:///c:/Users/ADMIN/project/ticket-date/be/order-service/internal/consumers/inventory_consumer.go) listens to `inventory.reserved` and `inventory.reservation_fail`:
  - `inventory.reserved` → `HandleInventoryReserved` runs `MarkOrderReserved` (`UPDATE orders SET status = 'RESERVED' WHERE id = $1 AND status = 'PENDING'`). Only `RESERVED` orders are eligible for payment.
  - `inventory.reservation_fail` → `HandleInventoryReservationFailed` runs `MarkOrderFailed` (`UPDATE orders SET status = 'FAILED', message = $2 WHERE id = $1 AND status = 'PENDING'`).
