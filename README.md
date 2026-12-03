# Ticket-Date — High-Concurrency Event Ticketing Platform

**Ticket-Date** is a distributed event ticketing system engineered for **high-concurrency ticket booking**, **zero-oversell inventory guarantees**, and **real-time bank-transfer payments**. Built with **Go microservices**, **PostgreSQL**, **Redis**, **Apache Kafka**, **gRPC**, and an **Angular 22** frontend.

---

## Tech Stack

| Layer | Technologies |
| :--- | :--- |
| **Backend** | Go, Gin, gRPC + Protocol Buffers, GORM / `pgx` + `sqlc` |
| **Frontend** | Angular 22 (Standalone Components, Signals, SSR), Tailwind CSS v4, RxJS |
| **Data & Messaging** | PostgreSQL 16 (database-per-service), Redis 7, Apache Kafka 3.9 (KRaft) |
| **Payments** | SePay VietQR, HMAC-SHA256 Webhooks, Server-Sent Events (SSE), API v2 Reconciliation |
| **Infrastructure & QA** | Docker & Docker Compose, Grafana k6, Bruno API Collection |

---

## Key Engineering Highlights

- **Zero-Oversell Stock Deduction**: Atomic Redis stock deduction (`inventory:available:<id>`) with distributed-lock cache warming prevents overselling and cache stampedes under burst traffic.
- **Saga + Transactional Outbox**: `order-service` and `inventory-service` coordinate via PostgreSQL `outbox_event` (`SELECT ... FOR UPDATE SKIP LOCKED` relay) and Kafka, with automatic gRPC `RestoreStock` compensation on DB failure.
- **Multi-Layer Idempotency**: 24-hour order idempotency keys, 7-day inventory consumer deduplication, and `ON CONFLICT DO NOTHING` webhook deduplication prevent duplicate orders or double charges.
- **Pluggable Payment Gateway**: `PaymentProvider` adapter + registry pattern (`SePay` default) with fail-closed HMAC-SHA256 webhook verification, real-time SSE status streaming, and periodic API v2 reconciliation.

---

## Overall Deployment Architecture

The platform runs as **6 Go backend services** behind an API Gateway plus an **Angular web client**, backed by **5 isolated PostgreSQL databases**, **Redis**, and **Kafka** on a shared Docker bridge network (`ticket-net`).

```mermaid
flowchart LR
    Client["web-client (Angular 22 :4200)"] --> GW["gateway (:8000)"]
    GW --> UserSvc["user-service (:8080)"]
    GW --> EventSvc["event-service (:8081 / gRPC :50051)"]
    GW --> InvSvc["inventory-service (:8082 / gRPC :50052)"]
    GW --> OrderSvc["order-service (:8083 / gRPC :50053)"]
    GW --> PaySvc["payment-service (:8084 / gRPC :50054)"]

    OrderSvc -. gRPC .-> EventSvc
    OrderSvc -. gRPC .-> InvSvc
    PaySvc -. gRPC .-> OrderSvc

    OrderSvc <--> Kafka["Apache Kafka (KRaft :9092)"]
    InvSvc <--> Kafka
    PaySvc --> Kafka

    EventSvc --> Redis["Redis 7 (:6379)"]
    InvSvc --> Redis
    OrderSvc --> Redis

    UserSvc --> DB1[("PostgreSQL: user")]
    EventSvc --> DB2[("PostgreSQL: ticket")]
    InvSvc --> DB3[("PostgreSQL: inventory")]
    OrderSvc --> DB4[("PostgreSQL: order")]
    PaySvc --> DB5[("PostgreSQL: payment")]

    SePay["SePay Gateway & Webhooks"] <--> PaySvc
```

| Service | Directory | HTTP | gRPC | Database | Role |
| :--- | :--- | :---: | :---: | :--- | :--- |
| **Gateway** | `be/gateway` | `8000` | - | - | JWT auth, RBAC (`permissions.json`), reverse proxy |
| **User Service** | `be/user-service` | `8080` | - | `user` | Authentication, user profiles, S3 uploads |
| **Event Service** | `be/event-service` | `8081` | `50051` | `ticket` | Organizers, venues, events, ticket types |
| **Inventory Service** | `be/inventory-service` | `8082` | `50052` | `inventory` | Redis atomic deduction, DB stock hold, outbox |
| **Order Service** | `be/order-service` | `8083` | `50053` | `order` | Order orchestration, idempotency, saga state |
| **Payment Service** | `be/payment-service` | `8084` | `50054` | `payment` | VietQR checkout, webhooks, SSE, reconciliation |
| **Web Client** | `web-client` | `4200` | - | - | Customer UI (Angular 22 + Tailwind CSS) |

---

## Order & Payment Architecture

### 1. Order & Inventory Saga
1. `POST /api/v1/orders` acquires a 24h `(user_id, idempotency_key)` lock, fetches authoritative pricing from `event-service` via gRPC, and atomically deducts stock in Redis via `inventory-service` gRPC.
2. `order-service` persists the `PENDING` order and an `outbox_event` in one DB transaction (compensating Redis stock if the commit fails).
3. `OutboxRelayJob` publishes `OrderCreated` to Kafka; `inventory-service` holds DB stock idempotently and emits `inventory.reserved` (or `inventory.reservation_fail`), transitioning the order to **`RESERVED`**.

> Deep dive: [Order & Inventory Architecture](./architecture/01-order-inventory-architecture.md)

### 2. Payment & Reconciliation Flow
1. `POST /api/v1/payments` fetches the authoritative order via `order-service` gRPC, validates `status == RESERVED` and expiration, generates a unique `payment_code` + VietQR URL, and persists an `EXECUTING` transaction.
2. Inbound `POST /api/v1/webhooks/sepay` requests are verified with fail-closed **HMAC-SHA256**, deduplicated in `payment_webhook_events`, and atomically confirmed (`SUCCESS`) only on exact amount and active window match.
3. `payment-service` publishes `PaymentSucceeded` to Kafka (`RESERVED` → **`PAID`**) and streams updates via **SSE**, backed by a periodic **API v2 ReconciliationJob**.

> Deep dive: [Payment & Third-Party Architecture](./architecture/02-payment-third-party-architecture.md)

---

## Performance Testing

The system was tested using [k6](https://k6.io/) to evaluate API performance and stability under concurrent ticket-booking workloads.

### Test scenario
- Browse events and retrieve ticket availability (`GET /events`, `GET/POST /inventories/stock`).
- Create orders and reserve ticket inventory (`POST /orders` across multiple ticket tiers).
- Simulate concurrent users accessing the full 10-step booking flow.

### Test environment
| Component | Configuration |
| :--- | :--- |
| Load testing | Grafana k6 |
| API | Go microservices |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| Environment | Local Docker |

### Performance results
| Metric | Result |
| :--- | :--- |
| Maximum VUs | `2,000` |
| Total requests | `362,110` |
| Throughput | `1,516.55 RPS` |
| Avg response time | `221.73 ms` |
| P90 response time | `577.41 ms` |
| P95 response time | `777.15 ms` |
| Failed requests | `0.00%` |

### Detailed report
[View Full k6 HTML Report](./k6/results/report-2026-12-03T13-51-04.html)

---

## Live Demo & Walkthrough

An end-to-end walkthrough of the running application (`http://localhost:4200/`)—covering event browsing, checkout, 5-second auto-redirect, `PENDING` auto-polling, SePay VietQR payment, and `PAID` ticket confirmation—is documented with screenshots:

👉 **[View End-to-End Demo Walkthrough](./docs/DEMO.md)**

---

## Quick Start

### 1. Start Infrastructure & Backend Services
```bash
# Start PostgreSQL, Redis, Kafka, and all 6 Go microservices
docker compose --profile infra up -d --build

# Create the remaining service databases (ticket is created by POSTGRES_DB)
docker exec -it ticket-postgres psql -U postgres -c "CREATE DATABASE \"user\";"
docker exec -it ticket-postgres psql -U postgres -c "CREATE DATABASE inventory;"
docker exec -it ticket-postgres psql -U postgres -c "CREATE DATABASE \"order\";"
docker exec -it ticket-postgres psql -U postgres -c "CREATE DATABASE payment;"
```
> Each service automatically runs its embedded SQL migrations on startup. Configuration files live in `./env/*.development.yaml`.

### 2. Start Frontend (`web-client`)
```bash
cd web-client
npm install
npm start
# App available at http://localhost:4200
```
